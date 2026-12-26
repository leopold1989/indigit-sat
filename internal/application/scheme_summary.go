package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const schemeSummaryHeadline = "indigit-sat show-scheme"

const schemeSummaryHonestyNote = "本命令仅展示静态方案输入参数，未运行仿真求解。这些参数不是测量，也不是独立验证参考。这不是科学验收。"

const (
	schemeSummarySourceFile   = "file"
	schemeSummarySourcePreset = "preset"
)

// SchemeSummaryField 是方案卡上的一项静态输入。Value 是确定性文本；缺省保持 missing。
type SchemeSummaryField struct {
	Path  string `json:"path"`
	Label string `json:"label"`
	Value string `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

// SchemeSummaryGroup 按工程领域分组列出关键参数。
type SchemeSummaryGroup struct {
	ID     string               `json:"id"`
	Title  string               `json:"title"`
	Fields []SchemeSummaryField `json:"fields"`
}

// SchemeSummaryReport 是一份方案的只读摘要与冻结身份卡。
// 不含时间戳、主机名。不执行仿真，也不改写源文件。
type SchemeSummaryReport struct {
	Command        string               `json:"command"`
	SourceKind     string               `json:"source_kind"`
	Source         string               `json:"source"`
	SchemeID       string               `json:"scheme_id"`
	Name           string               `json:"name"`
	Note           string               `json:"note"`
	SourceSHA256   string               `json:"source_sha256"`
	FrozenIdentity string               `json:"frozen_identity"`
	Groups         []SchemeSummaryGroup `json:"groups"`
	Honesty        ReportHonesty        `json:"honesty"`
}

// SupportedShowSchemePresets 列出 --preset 接受的规范名。
func SupportedShowSchemePresets() []string {
	return schemes.PresetIDs()
}

// ResolveShowSchemePreset 把 --preset 收成规范预设名。空值拒绝。不接受不带 scheme- 前缀的别名。
func ResolveShowSchemePreset(preset string) (string, error) {
	value := strings.TrimSpace(preset)
	if value == "" {
		return "", &core.InputError{Path: "preset", Reason: "不能为空"}
	}
	for _, id := range schemes.PresetIDs() {
		if value == id {
			return id, nil
		}
	}
	return "", &core.InputError{
		Path:   "preset",
		Reason: "只能是 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am",
	}
}

// BuildSchemeSummaryFromFile 只读读取一份方案 JSON，构造摘要与冻结身份卡。
// 复用 schemejson.Decode、core.Validate、core.Identity 与源字节 SHA-256。
// 不跑物理求解，不改写任何文件。失败时不返回半份报告。
func BuildSchemeSummaryFromFile(path string) (SchemeSummaryReport, error) {
	raw, err := readSchemeJSONFile(path, "scheme")
	if err != nil {
		return SchemeSummaryReport{}, err
	}
	return buildSchemeSummary(schemeSummarySourceFile, path, raw)
}

// BuildSchemeSummaryFromPreset 只读读取内置嵌入预设，构造摘要与冻结身份卡。
// 预设名必须是 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am。
func BuildSchemeSummaryFromPreset(preset string) (SchemeSummaryReport, error) {
	id, err := ResolveShowSchemePreset(preset)
	if err != nil {
		return SchemeSummaryReport{}, err
	}
	raw, err := schemes.PresetBytes(id)
	if err != nil {
		return SchemeSummaryReport{}, err
	}
	return buildSchemeSummary(schemeSummarySourcePreset, id, raw)
}

// FormatSchemeSummaryReport 按格式写出方案卡。未知格式拒绝。空格式视为 markdown。
func FormatSchemeSummaryReport(report SchemeSummaryReport, format string) (string, error) {
	return formatMarkdownJSONReport(format, func() string {
		return FormatSchemeSummaryReportMarkdown(report)
	}, func() (string, error) {
		return FormatSchemeSummaryReportJSON(report)
	})
}

// FormatSchemeSummaryReportMarkdown 写出确定性中文工程方案卡。不作主观评价。末尾保留换行。
func FormatSchemeSummaryReportMarkdown(report SchemeSummaryReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 方案摘要与冻结身份卡\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", report.Command)
	writeMarkdownQuotedField(&b, "- 来源种类: ", emptyAsMissing(report.SourceKind))
	writeMarkdownQuotedField(&b, "- 来源: ", emptyAsMissing(report.Source))
	writeMarkdownQuotedField(&b, "- scheme_id: ", emptyAsMissing(report.SchemeID))
	fmt.Fprintf(&b, "- 名称: %s\n", emptyAsMissing(report.Name))
	fmt.Fprintf(&b, "- 说明: %s\n", emptyAsMissing(report.Note))
	writeMarkdownQuotedField(&b, "- source_sha256: ", emptyAsMissing(report.SourceSHA256))
	writeMarkdownQuotedField(&b, "- frozen_identity: ", emptyAsMissing(report.FrozenIdentity))
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, report.Honesty)

	for _, group := range report.Groups {
		fmt.Fprintf(&b, "\n## %s\n\n", group.Title)
		if len(group.Fields) == 0 {
			fmt.Fprintf(&b, "- 无\n")
			continue
		}
		fmt.Fprintf(&b, "| 路径 | 项目 | 值 |\n")
		fmt.Fprintf(&b, "|---|---|---|\n")
		for _, field := range group.Fields {
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n",
				markdownTableCell(field.Path),
				markdownTableCell(field.Label),
				markdownTableCell(schemeSummaryDisplayValue(field)),
			)
		}
	}
	fmt.Fprintf(&b, "\n本报告仅展示静态方案输入参数，不含时间戳或主机名。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatSchemeSummaryReportJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatSchemeSummaryReportJSON(report SchemeSummaryReport) (string, error) {
	return encodeReportJSON(report)
}

func buildSchemeSummary(kind, source string, raw []byte) (SchemeSummaryReport, error) {
	scheme, err := schemejson.Decode(raw)
	if err != nil {
		return SchemeSummaryReport{}, err
	}
	if err := core.Validate(scheme); err != nil {
		return SchemeSummaryReport{}, err
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		return SchemeSummaryReport{}, &core.InputError{Path: "scheme", Reason: "无法计算冻结身份"}
	}
	return SchemeSummaryReport{
		Command:        schemeSummaryHeadline,
		SourceKind:     kind,
		Source:         source,
		SchemeID:       scheme.ID,
		Name:           scheme.Name,
		Note:           scheme.Note,
		SourceSHA256:   prefixedSHA256(core.HashBytes(raw)),
		FrozenIdentity: prefixedSHA256(identity),
		Groups:         summarizeSchemeGroups(scheme),
		Honesty:        defaultReportHonesty(schemeSummaryHonestyNote),
	}, nil
}
