package application

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	tradePackSummaryHeadline = "indigit-sat show-pack"
	tradePackSHA256PrefixLen = 12

	TradePackKindCompare       = "compare"
	TradePackKindBatchCompare  = "batch_compare"
	TradePackKindSweep         = "sweep"
	TradePackKindSweepGrid     = "sweep_grid"
	TradePackKindSchemeSummary = "scheme_summary"
	TradePackKindSchemeDiff    = "scheme_diff"
	TradePackKindReadme        = "readme"
	TradePackKindManifest      = "manifest"
	TradePackKindOther         = "other"

	tradePackSummaryHonestyNote = "本命令仅展示静态清单摘要，完整性与磁盘哈希校验请运行 sat verify-pack。计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些摘要不是测量，也不是独立验证参考。这不是科学验收。"
)

// TradePackSummaryKindCount 是按产物类别汇总的只读计数。
type TradePackSummaryKindCount struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
	Bytes int    `json:"bytes"`
}

// TradePackSummaryArtifact 是资料包产物索引的一行。
// JSON 保留完整 SHA-256；文本与 Markdown 只展示前缀。
type TradePackSummaryArtifact struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// TradePackSummary 是一份离线权衡资料包的只读静态清单摘要。
// 不含时间戳、主机名或绝对磁盘路径。不核验磁盘哈希。
type TradePackSummary struct {
	Command       string                      `json:"command"`
	PackName      string                      `json:"pack_name"`
	SpecSHA256    string                      `json:"spec_sha256"`
	ArtifactCount int                         `json:"artifact_count"`
	TotalBytes    int                         `json:"total_bytes"`
	KindCounts    []TradePackSummaryKindCount `json:"kind_counts"`
	Schemes       []TradePackScheme           `json:"schemes"`
	Artifacts     []TradePackSummaryArtifact  `json:"artifacts"`
	Honesty       ReportHonesty               `json:"honesty"`
}

// BuildTradePackSummary 只读解析资料包目录中的 manifest.json，构造静态摘要。
// 严格拒绝缺失目录、畸形 JSON、绝对路径、路径穿越与空字段。
// 不核验磁盘产物哈希，不写入、修改或删除 dir 下的任何文件。
func BuildTradePackSummary(dir string) (TradePackSummary, error) {
	if strings.TrimSpace(dir) == "" {
		return TradePackSummary{}, &core.InputError{Path: "dir", Reason: "目录不能为空"}
	}
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return TradePackSummary{}, &core.InputError{Path: "dir", Reason: "目录不存在"}
		}
		return TradePackSummary{}, &core.InputError{Path: "dir", Reason: "无法读取目录"}
	}
	if !info.IsDir() {
		return TradePackSummary{}, &core.InputError{Path: "dir", Reason: "路径不是目录"}
	}

	manifestPath := filepath.Join(dir, tradePackManifestName)
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			return TradePackSummary{}, &core.InputError{Path: "manifest.json", Reason: "缺少 manifest.json"}
		}
		return TradePackSummary{}, &core.InputError{Path: "manifest.json", Reason: "无法读取 manifest.json"}
	}
	manifest, err := parseTradePackManifest(raw)
	if err != nil {
		return TradePackSummary{}, &core.InputError{Path: "manifest.json", Reason: err.Error()}
	}
	if err := validateTradePackSchemes("manifest", manifest.Schemes); err != nil {
		return TradePackSummary{}, err
	}

	artifacts := make([]TradePackSummaryArtifact, 0, len(manifest.Artifacts)+1)
	seen := map[string]bool{}
	totalBytes := 0
	kindBytes := map[string]int{}
	kindCount := map[string]int{}

	add := func(path, sha string, bytes int) error {
		if err := validateTradePackVerifyPath(path); err != nil {
			return &core.InputError{Path: "manifest.json", Reason: err.Error()}
		}
		canon := canonicalTradePackRel(path)
		if canon == "" {
			return &core.InputError{Path: "manifest.json", Reason: "路径不能为空"}
		}
		if seen[canon] {
			return &core.InputError{Path: "manifest.json", Reason: "清单内文件名重复: " + canon}
		}
		seen[canon] = true
		if bytes < 0 {
			return &core.InputError{Path: "manifest.json", Reason: "字节数不能为负: " + canon}
		}
		if strings.TrimSpace(sha) == "" {
			return &core.InputError{Path: "manifest.json", Reason: "SHA-256 不能为空: " + canon}
		}
		kind := tradePackArtifactKind(canon)
		artifacts = append(artifacts, TradePackSummaryArtifact{
			Path:   canon,
			Kind:   kind,
			Bytes:  bytes,
			SHA256: sha,
		})
		totalBytes += bytes
		kindBytes[kind] += bytes
		kindCount[kind]++
		return nil
	}

	for i, artifact := range manifest.Artifacts {
		if strings.TrimSpace(artifact.Name) == "" {
			return TradePackSummary{}, &core.InputError{
				Path:   fmt.Sprintf("manifest.artifacts[%d].name", i),
				Reason: "不能为空",
			}
		}
		if err := add(artifact.Name, artifact.SHA256, artifact.Bytes); err != nil {
			return TradePackSummary{}, err
		}
	}
	if err := add(tradePackManifestName, prefixedSHA256(core.HashBytes(raw)), len(raw)); err != nil {
		return TradePackSummary{}, err
	}

	sort.SliceStable(artifacts, func(i, j int) bool {
		return artifacts[i].Path < artifacts[j].Path
	})

	kinds := make([]string, 0, len(kindCount))
	for kind := range kindCount {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	kindCounts := make([]TradePackSummaryKindCount, 0, len(kinds))
	for _, kind := range kinds {
		kindCounts = append(kindCounts, TradePackSummaryKindCount{
			Kind:  kind,
			Count: kindCount[kind],
			Bytes: kindBytes[kind],
		})
	}

	schemes := append([]TradePackScheme(nil), manifest.Schemes...)
	if schemes == nil {
		schemes = []TradePackScheme{}
	}

	return TradePackSummary{
		Command:       tradePackSummaryHeadline,
		PackName:      manifest.Title,
		SpecSHA256:    manifest.SpecSHA256,
		ArtifactCount: len(artifacts),
		TotalBytes:    totalBytes,
		KindCounts:    kindCounts,
		Schemes:       schemes,
		Artifacts:     artifacts,
		Honesty:       defaultReportHonesty(tradePackSummaryHonestyNote),
	}, nil
}

// FormatTradePackSummaryReport 按格式写出资料包摘要。未知格式拒绝。空格式视为 text。
func FormatTradePackSummaryReport(summary TradePackSummary, format string) (string, error) {
	switch format {
	case ReportFormatText, "":
		return FormatTradePackSummaryReportText(summary), nil
	case ReportFormatMarkdown:
		return FormatTradePackSummaryReportMarkdown(summary), nil
	case ReportFormatJSON:
		return FormatTradePackSummaryReportJSON(summary)
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 text、markdown 或 json"}
	}
}

// FormatTradePackSummaryReportText 写出确定性中文文本。末尾保留换行。
func FormatTradePackSummaryReportText(summary TradePackSummary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "权衡资料包摘要\n")
	fmt.Fprintf(&b, "命令: %s\n", summary.Command)
	fmt.Fprintf(&b, "资料包: %s\n", emptyAsMissing(summary.PackName))
	fmt.Fprintf(&b, "spec_sha256: %s\n", emptyAsMissing(summary.SpecSHA256))
	fmt.Fprintf(&b, "产物数量: %d\n", summary.ArtifactCount)
	fmt.Fprintf(&b, "总字节数: %d\n", summary.TotalBytes)
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "按类别计数\n")
	for _, item := range summary.KindCounts {
		fmt.Fprintf(&b, "- %s: %d 份, %d 字节\n", item.Kind, item.Count, item.Bytes)
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "方案冻结身份\n")
	if len(summary.Schemes) == 0 {
		fmt.Fprintf(&b, "- missing\n")
	}
	for i, scheme := range summary.Schemes {
		fmt.Fprintf(&b, "%d. scheme_id: %s\n", i+1, emptyAsMissing(scheme.SchemeID))
		fmt.Fprintf(&b, "   frozen_identity: %s\n", emptyAsMissing(scheme.FrozenIdentity))
		fmt.Fprintf(&b, "   source_sha256: %s\n", emptyAsMissing(scheme.SourceSHA256))
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "产物索引\n")
	for i, artifact := range summary.Artifacts {
		fmt.Fprintf(&b, "%d. path: %s\n", i+1, emptyAsMissing(artifact.Path))
		fmt.Fprintf(&b, "   kind: %s\n", emptyAsMissing(artifact.Kind))
		fmt.Fprintf(&b, "   bytes: %d\n", artifact.Bytes)
		fmt.Fprintf(&b, "   sha256_prefix: %s\n", tradePackSHA256Prefix(artifact.SHA256))
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "output_marking: %s\n", summary.Honesty.OutputMarking)
	fmt.Fprintf(&b, "scientific_status: %s\n", summary.Honesty.ScientificStatus)
	fmt.Fprintf(&b, "SAT-REQ-007: %s\n", summary.Honesty.SatReq007)
	fmt.Fprintf(&b, "Stage F: %s\n", summary.Honesty.StageF)
	fmt.Fprintf(&b, "%s\n", summary.Honesty.Note)
	fmt.Fprintf(&b, "本报告只记录相对路径与清单元数据，不含时间戳、主机名或绝对磁盘路径。\n")
	fmt.Fprintf(&b, "本命令仅展示静态清单摘要。完整性与磁盘哈希校验请运行 sat verify-pack。这不是科学验收。\n")
	return b.String()
}

// FormatTradePackSummaryReportMarkdown 写出确定性中文 Markdown。末尾保留换行。
func FormatTradePackSummaryReportMarkdown(summary TradePackSummary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 权衡资料包摘要\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", summary.Command)
	writeMarkdownQuotedField(&b, "- 资料包: ", emptyAsMissing(summary.PackName))
	writeMarkdownQuotedField(&b, "- spec_sha256: ", emptyAsMissing(summary.SpecSHA256))
	fmt.Fprintf(&b, "- 产物数量: %d\n", summary.ArtifactCount)
	fmt.Fprintf(&b, "- 总字节数: %d\n", summary.TotalBytes)
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, summary.Honesty)
	fmt.Fprintf(&b, "\n## 按类别计数\n\n")
	fmt.Fprintf(&b, "| 类别 | 数量 | 字节数 |\n")
	fmt.Fprintf(&b, "|---|---|---|\n")
	for _, item := range summary.KindCounts {
		fmt.Fprintf(&b, "| `%s` | %d | %d |\n",
			markdownTableCell(item.Kind),
			item.Count,
			item.Bytes,
		)
	}
	fmt.Fprintf(&b, "\n## 方案冻结身份\n\n")
	fmt.Fprintf(&b, "| 方案编号 | 冻结身份 | 源 SHA-256 |\n")
	fmt.Fprintf(&b, "|---|---|---|\n")
	if len(summary.Schemes) == 0 {
		fmt.Fprintf(&b, "| missing | missing | missing |\n")
	}
	for _, scheme := range summary.Schemes {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` |\n",
			markdownTableCell(emptyAsMissing(scheme.SchemeID)),
			markdownTableCell(emptyAsMissing(scheme.FrozenIdentity)),
			markdownTableCell(emptyAsMissing(scheme.SourceSHA256)),
		)
	}
	fmt.Fprintf(&b, "\n## 产物索引\n\n")
	fmt.Fprintf(&b, "| 相对路径 | 类别 | 字节数 | SHA-256 前缀 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|\n")
	for _, artifact := range summary.Artifacts {
		fmt.Fprintf(&b, "| `%s` | `%s` | %d | `%s` |\n",
			markdownTableCell(emptyAsMissing(artifact.Path)),
			markdownTableCell(emptyAsMissing(artifact.Kind)),
			artifact.Bytes,
			markdownTableCell(tradePackSHA256Prefix(artifact.SHA256)),
		)
	}
	fmt.Fprintf(&b, "\n本报告只记录相对路径与清单元数据，不含时间戳、主机名或绝对磁盘路径。\n")
	fmt.Fprintf(&b, "本命令仅展示静态清单摘要。完整性与磁盘哈希校验请运行 sat verify-pack。这不是科学验收。\n")
	return b.String()
}

// FormatTradePackSummaryReportJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatTradePackSummaryReportJSON(summary TradePackSummary) (string, error) {
	return encodeReportJSON(summary)
}

func tradePackArtifactKind(name string) string {
	switch {
	case name == tradePackReadmeName:
		return TradePackKindReadme
	case name == tradePackManifestName:
		return TradePackKindManifest
	case name == tradePackCompareMD || name == tradePackCompareJSON:
		return TradePackKindCompare
	case name == tradePackBatchMD || name == tradePackBatchJSON || name == tradePackBatchCSV:
		return TradePackKindBatchCompare
	case strings.HasPrefix(name, tradePackSweepGridFilePref):
		return TradePackKindSweepGrid
	case strings.HasPrefix(name, tradePackSweepFilePref):
		return TradePackKindSweep
	case strings.HasPrefix(name, tradePackSchemeSummaryPref):
		return TradePackKindSchemeSummary
	case strings.HasPrefix(name, tradePackSchemeDiffPref):
		return TradePackKindSchemeDiff
	default:
		return TradePackKindOther
	}
}

func tradePackSHA256Prefix(full string) string {
	trimmed := strings.TrimSpace(full)
	if trimmed == "" {
		return reportMissing
	}
	hex := strings.TrimPrefix(trimmed, "sha256:")
	if len(hex) > tradePackSHA256PrefixLen {
		hex = hex[:tradePackSHA256PrefixLen]
	}
	if strings.HasPrefix(trimmed, "sha256:") {
		return "sha256:" + hex
	}
	return hex
}
