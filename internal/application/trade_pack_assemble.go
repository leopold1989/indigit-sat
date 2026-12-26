package application

import (
	"fmt"
	"strings"
)

func assembleTradePack(spec TradePackSpec, raw []byte, schemes []TradePackScheme, subFiles []TradePackFile) (TradePack, error) {
	honesty := defaultReportHonesty(reportHonestyLead + "这些数字不是测量，也不是独立验证参考。资料包只复用已经发表的" + tradePackHonestyReuse(spec) + "，不另写求解器。这不是科学验收。")
	subArtifacts := artifactsFromFiles(subFiles)
	readme := formatTradePackReadme(spec.Title, schemes, subArtifacts, honesty)
	readmeFile := TradePackFile{Name: tradePackReadmeName, Bytes: []byte(readme)}
	_, specSHA := tradePackContentDigest(raw)
	manifest := TradePackManifest{
		Title:      spec.Title,
		SpecSHA256: specSHA,
		Schemes:    schemes,
		Artifacts:  append(append([]TradePackArtifact{}, subArtifacts...), artifactFromFile(readmeFile)),
		Honesty:    honesty,
	}
	manifestJSON, err := encodeReportJSON(manifest)
	if err != nil {
		return TradePack{}, err
	}
	files := append(append([]TradePackFile{}, subFiles...), readmeFile, TradePackFile{Name: tradePackManifestName, Bytes: []byte(manifestJSON)})
	return TradePack{Title: spec.Title, Manifest: manifest, Files: files, Readme: readme, Honesty: honesty}, nil
}

func tradePackHonestyReuse(spec TradePackSpec) string {
	if spec.SchemeSummaries == nil && spec.SchemeDiffs == nil {
		if spec.SweepGrids != nil {
			return "对照、权衡表、扫频和二维网格"
		}
		return "对照、权衡表和扫频"
	}
	parts := make([]string, 0, 6)
	if spec.Compare != nil {
		parts = append(parts, "对照")
	}
	if spec.BatchCompare != nil {
		parts = append(parts, "权衡表")
	}
	if spec.Sweeps != nil {
		parts = append(parts, "扫频")
	}
	if spec.SweepGrids != nil {
		parts = append(parts, "二维网格")
	}
	if spec.SchemeSummaries != nil {
		parts = append(parts, "方案摘要")
	}
	if spec.SchemeDiffs != nil {
		parts = append(parts, "方案参数差异")
	}
	return joinTradePackHonestyParts(parts)
}

func joinTradePackHonestyParts(parts []string) string {
	switch len(parts) {
	case 0:
		return "对照、权衡表和扫频"
	case 1:
		return parts[0]
	case 2:
		return parts[0] + "和" + parts[1]
	default:
		return strings.Join(parts[:len(parts)-1], "、") + "和" + parts[len(parts)-1]
	}
}

func tradePackMarkdownJSON(mdName, jsonName string, format func(string) (string, error)) ([]TradePackFile, error) {
	md, err := format(ReportFormatMarkdown)
	if err != nil {
		return nil, err
	}
	js, err := format(ReportFormatJSON)
	if err != nil {
		return nil, err
	}
	return []TradePackFile{
		{Name: mdName, Bytes: []byte(md)},
		{Name: jsonName, Bytes: []byte(js)},
	}, nil
}

func tradePackMarkdownJSONCSV(mdName, jsonName, csvName string, format func(string) (string, error)) ([]TradePackFile, error) {
	files, err := tradePackMarkdownJSON(mdName, jsonName, format)
	if err != nil {
		return nil, err
	}
	csvText, err := format(ReportFormatCSV)
	if err != nil {
		return nil, err
	}
	return append(files, TradePackFile{Name: csvName, Bytes: []byte(csvText)}), nil
}

func appendTradePackMarkdownJSON(files *[]TradePackFile, mdName, jsonName string, format func(string) (string, error)) error {
	formatted, err := tradePackMarkdownJSON(mdName, jsonName, format)
	if err != nil {
		return err
	}
	*files = append(*files, formatted...)
	return nil
}

func appendTradePackMarkdownJSONCSV(files *[]TradePackFile, mdName, jsonName, csvName string, format func(string) (string, error)) error {
	formatted, err := tradePackMarkdownJSONCSV(mdName, jsonName, csvName, format)
	if err != nil {
		return err
	}
	*files = append(*files, formatted...)
	return nil
}

func appendTradePackPrefixedJSON(files *[]TradePackFile, prefix, id string, format func(string) (string, error)) error {
	return appendTradePackMarkdownJSON(files, prefix+id+".md", prefix+id+".json", format)
}

func appendTradePackPrefixedCSV(files *[]TradePackFile, prefix, id string, format func(string) (string, error)) error {
	return appendTradePackMarkdownJSONCSV(files, prefix+id+".md", prefix+id+".json", prefix+id+".csv", format)
}

func artifactsFromFiles(files []TradePackFile) []TradePackArtifact {
	out := make([]TradePackArtifact, 0, len(files))
	for _, file := range files {
		out = append(out, artifactFromFile(file))
	}
	return out
}

func artifactFromFile(file TradePackFile) TradePackArtifact {
	nbytes, sha := tradePackContentDigest(file.Bytes)
	return TradePackArtifact{Name: file.Name, Bytes: nbytes, SHA256: sha}
}

func formatTradePackReadme(title string, schemes []TradePackScheme, artifacts []TradePackArtifact, honesty ReportHonesty) string {
	var b strings.Builder
	b.Grow(512 + 96*len(schemes) + 128*len(artifacts) + len(honesty.Note) + len(title))
	fmt.Fprintf(&b, "# %s\n\n", title)
	fmt.Fprintf(&b, "- 命令: `%s`\n", tradePackHeadline)
	fmt.Fprintf(&b, "- 机器可读清单: `%s`\n\n", tradePackManifestName)
	writeHonestyMarkdown(&b, honesty)
	fmt.Fprintf(&b, "\n## 参与方案冻结身份\n\n")
	writeMarkdownTableHead(&b, "方案编号", "冻结身份", "源 SHA-256")
	for _, scheme := range schemes {
		writeMarkdownTableRow(&b, tradePackMarkdownCode(scheme.SchemeID), tradePackMarkdownCode(scheme.FrozenIdentity), tradePackMarkdownCode(scheme.SourceSHA256))
	}
	fmt.Fprintf(&b, "\n## 产物清单\n\n")
	writeMarkdownTableHead(&b, "文件名", "字节数", "SHA-256")
	for _, artifact := range artifacts {
		writeMarkdownTableRow(&b, tradePackMarkdownCode(artifact.Name), fmt.Sprintf("%d", artifact.Bytes), tradePackMarkdownCode(artifact.SHA256))
	}
	fmt.Fprintf(&b, "\n`%s` 记录同一份产物清单，并带上 `%s` 自身的字节数与 SHA-256。清单不含时间戳或机器绝对路径。\n", tradePackManifestName, tradePackReadmeName)
	return b.String()
}
