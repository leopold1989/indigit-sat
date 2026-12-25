package application

import (
	"fmt"
	"sort"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	packDiffHeadline    = "indigit-sat pack-diff"
	packDiffHonestyNote = "本命令只读对比两份已生成权衡资料包目录的清单元数据与产物清单差异，未运行仿真求解。这些差异不是测量，也不是独立验证参考。这不是科学验收。"
)

// TradePackDiffEntry 是一份产物相对路径上的只读对照行。
// 缺侧的字节数为 0，缺侧的 SHA-256 为空字符串。
type TradePackDiffEntry struct {
	Path       string `json:"path"`
	Status     string `json:"status"`
	ABytes     int    `json:"a_bytes"`
	BBytes     int    `json:"b_bytes"`
	DeltaBytes int    `json:"delta_bytes"`
	ASHA256    string `json:"a_sha256"`
	BSHA256    string `json:"b_sha256"`
}

// TradePackDiffReport 是两份离线权衡资料包目录的只读清单差异。
// 诚实边界字段写在顶层。不含时间戳、主机名或绝对磁盘路径。
type TradePackDiffReport struct {
	Command          string               `json:"command"`
	ATitle           string               `json:"a_title"`
	BTitle           string               `json:"b_title"`
	ASpecSHA256      string               `json:"a_spec_sha256"`
	BSpecSHA256      string               `json:"b_spec_sha256"`
	AManifestSHA256  string               `json:"a_manifest_sha256"`
	BManifestSHA256  string               `json:"b_manifest_sha256"`
	AArtifactCount   int                  `json:"a_artifact_count"`
	BArtifactCount   int                  `json:"b_artifact_count"`
	AddedCount       int                  `json:"added_count"`
	RemovedCount     int                  `json:"removed_count"`
	ChangedCount     int                  `json:"changed_count"`
	UnchangedCount   int                  `json:"unchanged_count"`
	ATotalBytes      int                  `json:"a_total_bytes"`
	BTotalBytes      int                  `json:"b_total_bytes"`
	DeltaBytes       int                  `json:"delta_bytes"`
	Identical        bool                 `json:"identical"`
	Entries          []TradePackDiffEntry `json:"entries"`
	OutputMarking    string               `json:"output_marking"`
	ScientificStatus string               `json:"scientific_status"`
	SatReq007        string               `json:"sat_req_007"`
	StageF           string               `json:"stage_f"`
	HonestyNote      string               `json:"honesty_note"`
}

type loadedPackDiffSide struct {
	title          string
	specSHA256     string
	manifestSHA256 string
	artifacts      map[string]packDiffArtifact
	totalBytes     int
}

type packDiffArtifact struct {
	path   string
	bytes  int
	sha256 string
}

// DiffTradePacks 只读读取两份资料包目录中的 manifest.json，按产物相对路径对比。
// 目录不存在、缺少 manifest.json 或 JSON 非法时返回可读中文 InputError。
// 产物清单含清单登记项与 manifest.json 自身，与 show-pack 的产物计数一致。
// 不核验磁盘产物哈希，不写入、修改或删除任一目录内的文件。
func DiffTradePacks(dirA, dirB string) (TradePackDiffReport, error) {
	sideA, err := loadPackDiffSide(dirA, "a")
	if err != nil {
		return TradePackDiffReport{}, err
	}
	sideB, err := loadPackDiffSide(dirB, "b")
	if err != nil {
		return TradePackDiffReport{}, err
	}
	return buildTradePackDiffReport(sideA, sideB), nil
}

// FormatTradePackDiff 按格式写出资料包目录差异。未知格式拒绝。空格式视为 text。
// md 与 markdown 写出同一份 Markdown。
func FormatTradePackDiff(report TradePackDiffReport, format string) (string, error) {
	switch format {
	case ReportFormatText, "":
		return FormatTradePackDiffText(report), nil
	case ReportFormatMarkdown, ReportFormatMD:
		return FormatTradePackDiffMarkdown(report), nil
	case ReportFormatJSON:
		return FormatTradePackDiffJSON(report)
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 text、markdown、md 或 json"}
	}
}

// FormatTradePackDiffText 写出确定性中文清单。末尾保留换行。
func FormatTradePackDiffText(report TradePackDiffReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "权衡资料包目录差异\n")
	fmt.Fprintf(&b, "命令: %s\n", report.Command)
	fmt.Fprintf(&b, "a_title: %s\n", emptyAsMissing(report.ATitle))
	fmt.Fprintf(&b, "b_title: %s\n", emptyAsMissing(report.BTitle))
	fmt.Fprintf(&b, "a_spec_sha256: %s\n", emptyAsMissing(report.ASpecSHA256))
	fmt.Fprintf(&b, "b_spec_sha256: %s\n", emptyAsMissing(report.BSpecSHA256))
	fmt.Fprintf(&b, "a_manifest_sha256: %s\n", emptyAsMissing(report.AManifestSHA256))
	fmt.Fprintf(&b, "b_manifest_sha256: %s\n", emptyAsMissing(report.BManifestSHA256))
	fmt.Fprintf(&b, "a_artifact_count: %d\n", report.AArtifactCount)
	fmt.Fprintf(&b, "b_artifact_count: %d\n", report.BArtifactCount)
	fmt.Fprintf(&b, "added_count: %d\n", report.AddedCount)
	fmt.Fprintf(&b, "removed_count: %d\n", report.RemovedCount)
	fmt.Fprintf(&b, "changed_count: %d\n", report.ChangedCount)
	fmt.Fprintf(&b, "unchanged_count: %d\n", report.UnchangedCount)
	fmt.Fprintf(&b, "a_total_bytes: %d\n", report.ATotalBytes)
	fmt.Fprintf(&b, "b_total_bytes: %d\n", report.BTotalBytes)
	fmt.Fprintf(&b, "delta_bytes: %d\n", report.DeltaBytes)
	fmt.Fprintf(&b, "identical: %t\n", report.Identical)
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "产物差异\n")
	for i, entry := range report.Entries {
		fmt.Fprintf(&b, "%d. path: %s\n", i+1, emptyAsMissing(entry.Path))
		fmt.Fprintf(&b, "   status: %s\n", emptyAsMissing(entry.Status))
		fmt.Fprintf(&b, "   a_bytes: %s\n", packDiffBytesText(entry.Status, entry.ABytes, true))
		fmt.Fprintf(&b, "   b_bytes: %s\n", packDiffBytesText(entry.Status, entry.BBytes, false))
		fmt.Fprintf(&b, "   delta_bytes: %d\n", entry.DeltaBytes)
		fmt.Fprintf(&b, "   a_sha256: %s\n", emptyAsMissing(entry.ASHA256))
		fmt.Fprintf(&b, "   b_sha256: %s\n", emptyAsMissing(entry.BSHA256))
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "output_marking: %s\n", report.OutputMarking)
	fmt.Fprintf(&b, "scientific_status: %s\n", report.ScientificStatus)
	fmt.Fprintf(&b, "SAT-REQ-007: %s\n", report.SatReq007)
	fmt.Fprintf(&b, "Stage F: %s\n", report.StageF)
	fmt.Fprintf(&b, "%s\n", report.HonestyNote)
	fmt.Fprintf(&b, "本报告只记录清单元数据、相对路径与产物清单差异，不含时间戳、主机名或绝对磁盘路径。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatTradePackDiffMarkdown 写出确定性中文 Markdown。末尾保留换行。
func FormatTradePackDiffMarkdown(report TradePackDiffReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 权衡资料包目录差异\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", report.Command)
	writeMarkdownQuotedField(&b, "- a_title: ", emptyAsMissing(report.ATitle))
	writeMarkdownQuotedField(&b, "- b_title: ", emptyAsMissing(report.BTitle))
	writeMarkdownQuotedField(&b, "- a_spec_sha256: ", emptyAsMissing(report.ASpecSHA256))
	writeMarkdownQuotedField(&b, "- b_spec_sha256: ", emptyAsMissing(report.BSpecSHA256))
	writeMarkdownQuotedField(&b, "- a_manifest_sha256: ", emptyAsMissing(report.AManifestSHA256))
	writeMarkdownQuotedField(&b, "- b_manifest_sha256: ", emptyAsMissing(report.BManifestSHA256))
	fmt.Fprintf(&b, "- a_artifact_count: %d\n", report.AArtifactCount)
	fmt.Fprintf(&b, "- b_artifact_count: %d\n", report.BArtifactCount)
	fmt.Fprintf(&b, "- added_count: %d\n", report.AddedCount)
	fmt.Fprintf(&b, "- removed_count: %d\n", report.RemovedCount)
	fmt.Fprintf(&b, "- changed_count: %d\n", report.ChangedCount)
	fmt.Fprintf(&b, "- unchanged_count: %d\n", report.UnchangedCount)
	fmt.Fprintf(&b, "- a_total_bytes: %d\n", report.ATotalBytes)
	fmt.Fprintf(&b, "- b_total_bytes: %d\n", report.BTotalBytes)
	fmt.Fprintf(&b, "- delta_bytes: %d\n", report.DeltaBytes)
	fmt.Fprintf(&b, "- identical: %t\n", report.Identical)
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, ReportHonesty{
		OutputMarking:    report.OutputMarking,
		ScientificStatus: report.ScientificStatus,
		SatReq007:        report.SatReq007,
		StageF:           report.StageF,
		Note:             report.HonestyNote,
	})
	fmt.Fprintf(&b, "\n## 产物差异\n\n")
	fmt.Fprintf(&b, "| 路径 | 状态 | a_bytes | b_bytes | delta_bytes | a_sha256 | b_sha256 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|---|\n")
	for _, entry := range report.Entries {
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | %d | `%s` | `%s` |\n",
			markdownTableCell(emptyAsMissing(entry.Path)),
			markdownTableCell(emptyAsMissing(entry.Status)),
			packDiffBytesText(entry.Status, entry.ABytes, true),
			packDiffBytesText(entry.Status, entry.BBytes, false),
			entry.DeltaBytes,
			markdownTableCell(emptyAsMissing(entry.ASHA256)),
			markdownTableCell(emptyAsMissing(entry.BSHA256)),
		)
	}
	fmt.Fprintf(&b, "\n本报告只记录清单元数据、相对路径与产物清单差异，不含时间戳、主机名或绝对磁盘路径。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatTradePackDiffJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatTradePackDiffJSON(report TradePackDiffReport) (string, error) {
	return encodeReportJSON(report)
}

func loadPackDiffSide(dir, label string) (loadedPackDiffSide, error) {
	if err := requireExistingTradePackDir(dir, label); err != nil {
		return loadedPackDiffSide{}, err
	}
	raw, err := readTradePackManifestBytes(dir, label)
	if err != nil {
		return loadedPackDiffSide{}, err
	}
	manifest, err := parseTradePackManifestInput(raw, label+".manifest.json")
	if err != nil {
		return loadedPackDiffSide{}, err
	}

	artifacts := make(map[string]packDiffArtifact, len(manifest.Artifacts)+1)
	totalBytes := 0
	add := func(path, sha string, bytes int) error {
		if err := validateTradePackRelPath(path); err != nil {
			return &core.InputError{Path: label + ".manifest.json", Reason: err.Error()}
		}
		canon := canonicalTradePackRel(path)
		if canon == "" {
			return &core.InputError{Path: label + ".manifest.json", Reason: "路径不能为空"}
		}
		if _, exists := artifacts[canon]; exists {
			return &core.InputError{Path: label + ".manifest.json", Reason: "清单内文件名重复: " + canon}
		}
		if bytes < 0 {
			return &core.InputError{Path: label + ".manifest.json", Reason: "字节数不能为负: " + canon}
		}
		if strings.TrimSpace(sha) == "" {
			return &core.InputError{Path: label + ".manifest.json", Reason: "SHA-256 不能为空: " + canon}
		}
		artifacts[canon] = packDiffArtifact{path: canon, bytes: bytes, sha256: sha}
		totalBytes += bytes
		return nil
	}

	for i, artifact := range manifest.Artifacts {
		if strings.TrimSpace(artifact.Name) == "" {
			return loadedPackDiffSide{}, &core.InputError{
				Path:   fmt.Sprintf("%s.artifacts[%d].name", label, i),
				Reason: "不能为空",
			}
		}
		if err := add(artifact.Name, artifact.SHA256, artifact.Bytes); err != nil {
			return loadedPackDiffSide{}, err
		}
	}
	if err := add(tradePackManifestName, prefixedSHA256(core.HashBytes(raw)), len(raw)); err != nil {
		return loadedPackDiffSide{}, err
	}

	return loadedPackDiffSide{
		title:          manifest.Title,
		specSHA256:     manifest.SpecSHA256,
		manifestSHA256: prefixedSHA256(core.HashBytes(raw)),
		artifacts:      artifacts,
		totalBytes:     totalBytes,
	}, nil
}

func buildTradePackDiffReport(sideA, sideB loadedPackDiffSide) TradePackDiffReport {
	entries := diffPackDiffArtifacts(sideA.artifacts, sideB.artifacts)
	added, removed, changed, unchanged := 0, 0, 0, 0
	for _, entry := range entries {
		switch entry.Status {
		case TradePackDiffAdded:
			added++
		case TradePackDiffRemoved:
			removed++
		case TradePackDiffChanged:
			changed++
		case TradePackDiffUnchanged:
			unchanged++
		}
	}
	honesty := defaultReportHonesty(packDiffHonestyNote)
	identical := sideA.title == sideB.title &&
		sideA.specSHA256 == sideB.specSHA256 &&
		sideA.manifestSHA256 == sideB.manifestSHA256 &&
		added == 0 && removed == 0 && changed == 0 &&
		len(sideA.artifacts) == len(sideB.artifacts) &&
		sideA.totalBytes == sideB.totalBytes
	return TradePackDiffReport{
		Command:          packDiffHeadline,
		ATitle:           sideA.title,
		BTitle:           sideB.title,
		ASpecSHA256:      sideA.specSHA256,
		BSpecSHA256:      sideB.specSHA256,
		AManifestSHA256:  sideA.manifestSHA256,
		BManifestSHA256:  sideB.manifestSHA256,
		AArtifactCount:   len(sideA.artifacts),
		BArtifactCount:   len(sideB.artifacts),
		AddedCount:       added,
		RemovedCount:     removed,
		ChangedCount:     changed,
		UnchangedCount:   unchanged,
		ATotalBytes:      sideA.totalBytes,
		BTotalBytes:      sideB.totalBytes,
		DeltaBytes:       sideB.totalBytes - sideA.totalBytes,
		Identical:        identical,
		Entries:          entries,
		OutputMarking:    honesty.OutputMarking,
		ScientificStatus: honesty.ScientificStatus,
		SatReq007:        honesty.SatReq007,
		StageF:           honesty.StageF,
		HonestyNote:      honesty.Note,
	}
}

func diffPackDiffArtifacts(sideA, sideB map[string]packDiffArtifact) []TradePackDiffEntry {
	paths := map[string]bool{}
	for path := range sideA {
		paths[path] = true
	}
	for path := range sideB {
		paths[path] = true
	}
	ordered := make([]string, 0, len(paths))
	for path := range paths {
		ordered = append(ordered, path)
	}
	sort.Strings(ordered)

	out := make([]TradePackDiffEntry, 0, len(ordered))
	for _, path := range ordered {
		left, leftOK := sideA[path]
		right, rightOK := sideB[path]
		item := TradePackDiffEntry{Path: path}
		switch {
		case leftOK && rightOK:
			item.ABytes = left.bytes
			item.BBytes = right.bytes
			item.ASHA256 = left.sha256
			item.BSHA256 = right.sha256
			item.DeltaBytes = right.bytes - left.bytes
			if left.sha256 == right.sha256 && left.bytes == right.bytes {
				item.Status = TradePackDiffUnchanged
			} else {
				item.Status = TradePackDiffChanged
			}
		case leftOK:
			item.Status = TradePackDiffRemoved
			item.ABytes = left.bytes
			item.ASHA256 = left.sha256
			item.DeltaBytes = -left.bytes
		default:
			item.Status = TradePackDiffAdded
			item.BBytes = right.bytes
			item.BSHA256 = right.sha256
			item.DeltaBytes = right.bytes
		}
		out = append(out, item)
	}
	return out
}

func packDiffBytesText(status string, n int, aSide bool) string {
	if aSide && status == TradePackDiffAdded {
		return reportMissing
	}
	if !aSide && status == TradePackDiffRemoved {
		return reportMissing
	}
	return fmt.Sprintf("%d", n)
}
