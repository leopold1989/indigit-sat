package application

import (
	"fmt"
	"sort"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const schemeDiffHeadline = "indigit-sat diff-scheme"

const schemeDiffHonestyNote = "本命令只对比静态方案输入 JSON 的参数字段，未运行仿真求解。这些核对不是测量，也不是独立验证参考。这不是科学验收。"

// SchemeDiffSide 是一侧方案的只读身份。Path 是调用方给出的路径标签，不是绝对磁盘路径的强制规范化。
type SchemeDiffSide struct {
	Path           string `json:"path"`
	SchemeID       string `json:"scheme_id"`
	SourceSHA256   string `json:"source_sha256"`
	FrozenIdentity string `json:"frozen_identity"`
}

// SchemeDiffEntry 是一条参数字段差异。Base 与 Head 是该路径上的确定性文本。
type SchemeDiffEntry struct {
	Path string `json:"path"`
	Base string `json:"base"`
	Head string `json:"head"`
}

// SchemeDiffReport 是两份合法方案 JSON 的只读参数差异。
// 不含时间戳、主机名。不执行仿真，也不改写源文件。
type SchemeDiffReport struct {
	Command     string            `json:"command"`
	Base        SchemeDiffSide    `json:"base"`
	Head        SchemeDiffSide    `json:"head"`
	Identical   bool              `json:"identical"`
	ChangeCount int               `json:"change_count"`
	Entries     []SchemeDiffEntry `json:"entries"`
	Honesty     ReportHonesty     `json:"honesty"`
}

type loadedSchemeDiffSide struct {
	side   SchemeDiffSide
	scheme core.Scheme
}

const schemeDiffPresetPathPrefix = "preset:"

// SchemeDiffSource 指定一侧方案来源。Path 与 Preset 必须二选一。
// Path 是调用方给出的文件路径标签；Preset 是内置预设规范名。
type SchemeDiffSource struct {
	Path   string
	Preset string
}

// SchemeDiffPresetPath 返回预设来源在差异报告里的路径标签，例如 preset:scheme-a。
func SchemeDiffPresetPath(id string) string {
	return schemeDiffPresetPathPrefix + id
}

// DiffSchemes 只读对比两份方案 JSON 的全部参数字段。
// 复用 schemejson.Decode、core.Validate、core.Identity 与源文件 SHA-256。
// 不跑物理求解，不改写任何文件。失败时不返回半份报告。
func DiffSchemes(basePath, headPath string) (SchemeDiffReport, error) {
	return DiffSchemeSources(
		SchemeDiffSource{Path: basePath},
		SchemeDiffSource{Path: headPath},
	)
}

// DiffSchemeSources 只读对比两侧方案来源。每一侧 Path 与 Preset 必须二选一。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。失败时不返回半份报告。
func DiffSchemeSources(base, head SchemeDiffSource) (SchemeDiffReport, error) {
	left, err := loadSchemeDiffSource("base", base)
	if err != nil {
		return SchemeDiffReport{}, err
	}
	right, err := loadSchemeDiffSource("head", head)
	if err != nil {
		return SchemeDiffReport{}, err
	}
	return buildSchemeDiffReport(left, right)
}

// FormatSchemeDiffReport 按格式写出差异报告。未知格式拒绝。空格式视为 markdown。
func FormatSchemeDiffReport(report SchemeDiffReport, format string) (string, error) {
	return formatMarkdownJSONReport(format, func() string {
		return FormatSchemeDiffReportMarkdown(report)
	}, func() (string, error) {
		return FormatSchemeDiffReportJSON(report)
	})
}

// FormatSchemeDiffReportMarkdown 写出确定性中文工程差异表。不作主观排名或优劣评判。末尾保留换行。
func FormatSchemeDiffReportMarkdown(report SchemeDiffReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 方案参数差异\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", report.Command)
	writeMarkdownQuotedField(&b, "- 基线路径: ", emptyAsMissing(report.Base.Path))
	writeMarkdownQuotedField(&b, "- 对照路径: ", emptyAsMissing(report.Head.Path))
	writeMarkdownQuotedField(&b, "- 基线 scheme_id: ", emptyAsMissing(report.Base.SchemeID))
	writeMarkdownQuotedField(&b, "- 对照 scheme_id: ", emptyAsMissing(report.Head.SchemeID))
	writeMarkdownQuotedField(&b, "- 基线 source_sha256: ", emptyAsMissing(report.Base.SourceSHA256))
	writeMarkdownQuotedField(&b, "- 对照 source_sha256: ", emptyAsMissing(report.Head.SourceSHA256))
	writeMarkdownQuotedField(&b, "- 基线 frozen_identity: ", emptyAsMissing(report.Base.FrozenIdentity))
	writeMarkdownQuotedField(&b, "- 对照 frozen_identity: ", emptyAsMissing(report.Head.FrozenIdentity))
	fmt.Fprintf(&b, "- identical: %s\n", schemeDiffBoolWord(report.Identical))
	fmt.Fprintf(&b, "- 变更条目数: %d\n\n", report.ChangeCount)

	writeHonestyMarkdown(&b, report.Honesty)

	fmt.Fprintf(&b, "\n## 参数差异\n\n")
	if len(report.Entries) == 0 {
		fmt.Fprintf(&b, "- 无\n")
	} else {
		fmt.Fprintf(&b, "| 路径 | 基线 | 对照 |\n")
		fmt.Fprintf(&b, "|---|---|---|\n")
		for _, entry := range report.Entries {
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n",
				markdownTableCell(entry.Path),
				markdownTableCell(entry.Base),
				markdownTableCell(entry.Head),
			)
		}
	}
	fmt.Fprintf(&b, "\n本报告只列出静态方案输入 JSON 的字段差异，不含时间戳或主机名。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatSchemeDiffReportJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatSchemeDiffReportJSON(report SchemeDiffReport) (string, error) {
	return encodeReportJSON(report)
}

func loadSchemeDiffSource(label string, source SchemeDiffSource) (loadedSchemeDiffSide, error) {
	preset := strings.TrimSpace(source.Preset)
	if preset != "" && strings.TrimSpace(source.Path) != "" {
		return loadedSchemeDiffSide{}, &core.InputError{Path: label, Reason: "必须二选一给出路径或预设"}
	}
	if preset != "" {
		return loadSchemeDiffSideFromPreset(label, preset)
	}
	return loadSchemeDiffSide(label, source.Path)
}

func loadSchemeDiffSideFromPreset(label, preset string) (loadedSchemeDiffSide, error) {
	id, err := ResolveShowSchemePreset(preset)
	if err != nil {
		return loadedSchemeDiffSide{}, err
	}
	raw, err := schemes.PresetBytes(id)
	if err != nil {
		return loadedSchemeDiffSide{}, err
	}
	return loadSchemeDiffSideBytes(label, SchemeDiffPresetPath(id), raw)
}

func loadSchemeDiffSide(label, path string) (loadedSchemeDiffSide, error) {
	raw, err := readSchemeJSONFile(path, label)
	if err != nil {
		return loadedSchemeDiffSide{}, err
	}
	return loadSchemeDiffSideBytes(label, path, raw)
}

func loadSchemeDiffSideBytes(label, path string, raw []byte) (loadedSchemeDiffSide, error) {
	scheme, err := schemejson.Decode(raw)
	if err != nil {
		return loadedSchemeDiffSide{}, err
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		return loadedSchemeDiffSide{}, &core.InputError{Path: label, Reason: "无法计算冻结身份"}
	}
	return loadedSchemeDiffSide{
		side: SchemeDiffSide{
			Path:           path,
			SchemeID:       scheme.ID,
			SourceSHA256:   prefixedSHA256(core.HashBytes(raw)),
			FrozenIdentity: prefixedSHA256(identity),
		},
		scheme: scheme,
	}, nil
}

func buildSchemeDiffReport(base, head loadedSchemeDiffSide) (SchemeDiffReport, error) {
	left, err := leaves(base.scheme)
	if err != nil {
		return SchemeDiffReport{}, err
	}
	right, err := leaves(head.scheme)
	if err != nil {
		return SchemeDiffReport{}, err
	}
	entries := diffSchemeLeaves(left, right)
	return SchemeDiffReport{
		Command:     schemeDiffHeadline,
		Base:        base.side,
		Head:        head.side,
		Identical:   len(entries) == 0,
		ChangeCount: len(entries),
		Entries:     entries,
		Honesty:     defaultReportHonesty(schemeDiffHonestyNote),
	}, nil
}

func diffSchemeLeaves(left, right map[string]string) []SchemeDiffEntry {
	keys := make([]string, 0, len(left)+len(right))
	seen := make(map[string]struct{}, len(left)+len(right))
	for key := range left {
		keys = append(keys, key)
		seen[key] = struct{}{}
	}
	for key := range right {
		if _, ok := seen[key]; ok {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	entries := make([]SchemeDiffEntry, 0)
	for _, key := range keys {
		baseValue, baseOK := left[key]
		headValue, headOK := right[key]
		if baseOK && headOK && baseValue == headValue {
			continue
		}
		entries = append(entries, SchemeDiffEntry{
			Path: key,
			Base: schemeDiffLeafValue(baseValue, baseOK),
			Head: schemeDiffLeafValue(headValue, headOK),
		})
	}
	return entries
}

func schemeDiffLeafValue(value string, present bool) string {
	if !present {
		return reportMissing
	}
	return value
}

func schemeDiffBoolWord(ok bool) string {
	if ok {
		return "true"
	}
	return "false"
}

func markdownTableCell(value string) string {
	if value == "" {
		return reportMissing
	}
	replaced := strings.ReplaceAll(value, "\n", " ")
	replaced = strings.ReplaceAll(replaced, "|", "\\|")
	return replaced
}
