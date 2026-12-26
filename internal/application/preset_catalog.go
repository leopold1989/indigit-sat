package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const presetCatalogHeadline = "indigit-sat list-presets"

const presetCatalogHonestyNote = "本命令仅展示内置静态预设方案元数据与冻结身份，未运行仿真求解。这些元数据不是测量，也不是独立验证参考。这不是科学验收。"

// PresetCatalogEntry 是一套内置预设的只读索引行。
// MassKg 在方案未发表 launch.mass_kg 时保持 missing。
type PresetCatalogEntry struct {
	PresetID       string  `json:"preset_id"`
	SchemeID       string  `json:"scheme_id"`
	Name           string  `json:"name"`
	AltitudeM      float64 `json:"altitude_m"`
	LTANHours      float64 `json:"ltan_h"`
	MassKg         string  `json:"mass_kg"`
	SourceSHA256   string  `json:"source_sha256"`
	FrozenIdentity string  `json:"frozen_identity"`
}

// PresetCatalogReport 是内置预设方案的只读索引与冻结身份列表。
// 不含时间戳、主机名。不执行仿真，也不改写任何文件。
type PresetCatalogReport struct {
	Command string               `json:"command"`
	Count   int                  `json:"count"`
	Presets []PresetCatalogEntry `json:"presets"`
	Honesty ReportHonesty        `json:"honesty"`
}

// BuildPresetCatalog 按固定顺序遍历嵌入的六套预设，构造只读索引。
// 复用 schemejson.Decode、core.Validate、core.Identity 与源字节 SHA-256。
// 不跑物理求解，不改写任何文件。失败时不返回半份报告。
func BuildPresetCatalog() (PresetCatalogReport, error) {
	ids := schemes.PresetIDs()
	entries := make([]PresetCatalogEntry, 0, len(ids))
	for _, id := range ids {
		entry, err := buildPresetCatalogEntry(id)
		if err != nil {
			return PresetCatalogReport{}, err
		}
		entries = append(entries, entry)
	}
	return PresetCatalogReport{
		Command: presetCatalogHeadline,
		Count:   len(entries),
		Presets: entries,
		Honesty: defaultReportHonesty(presetCatalogHonestyNote),
	}, nil
}

// FormatPresetCatalogReport 按格式写出预设索引。未知格式拒绝。空格式视为 text。
func FormatPresetCatalogReport(report PresetCatalogReport, format string) (string, error) {
	switch format {
	case ReportFormatText, "":
		return FormatPresetCatalogReportText(report), nil
	case ReportFormatMarkdown:
		return FormatPresetCatalogReportMarkdown(report), nil
	case ReportFormatJSON:
		return FormatPresetCatalogReportJSON(report)
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 text、markdown 或 json"}
	}
}

// FormatPresetCatalogReportText 写出确定性中文清单。末尾保留换行。
func FormatPresetCatalogReportText(report PresetCatalogReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "内置预设方案索引\n")
	fmt.Fprintf(&b, "命令: %s\n", report.Command)
	fmt.Fprintf(&b, "预设数量: %d\n", report.Count)
	fmt.Fprintf(&b, "\n")
	for i, entry := range report.Presets {
		fmt.Fprintf(&b, "%d. preset_id: %s\n", i+1, emptyAsMissing(entry.PresetID))
		fmt.Fprintf(&b, "   scheme_id: %s\n", emptyAsMissing(entry.SchemeID))
		fmt.Fprintf(&b, "   名称: %s\n", emptyAsMissing(entry.Name))
		fmt.Fprintf(&b, "   轨道高度: %s m\n", formatSchemeNumber(entry.AltitudeM))
		fmt.Fprintf(&b, "   升交点地方时 LTAN: %s h\n", formatSchemeNumber(entry.LTANHours))
		fmt.Fprintf(&b, "   总质量: %s\n", presetCatalogMassText(entry.MassKg))
		fmt.Fprintf(&b, "   source_sha256: %s\n", emptyAsMissing(entry.SourceSHA256))
		fmt.Fprintf(&b, "   frozen_identity: %s\n", emptyAsMissing(entry.FrozenIdentity))
		if i < len(report.Presets)-1 {
			fmt.Fprintf(&b, "\n")
		}
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "output_marking: %s\n", report.Honesty.OutputMarking)
	fmt.Fprintf(&b, "scientific_status: %s\n", report.Honesty.ScientificStatus)
	fmt.Fprintf(&b, "SAT-REQ-007: %s\n", report.Honesty.SatReq007)
	fmt.Fprintf(&b, "Stage F: %s\n", report.Honesty.StageF)
	fmt.Fprintf(&b, "%s\n", report.Honesty.Note)
	fmt.Fprintf(&b, "本报告仅展示内置静态预设方案元数据与冻结身份，不含时间戳或主机名。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatPresetCatalogReportMarkdown 写出确定性中文 Markdown 工程索引表。末尾保留换行。
func FormatPresetCatalogReportMarkdown(report PresetCatalogReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 内置预设方案索引\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", report.Command)
	fmt.Fprintf(&b, "- 预设数量: %d\n", report.Count)
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, report.Honesty)
	fmt.Fprintf(&b, "\n## 预设索引\n\n")
	fmt.Fprintf(&b, "| preset_id | scheme_id | 名称 | 轨道高度 (m) | 升交点地方时 LTAN (h) | 总质量 (kg) | source_sha256 | frozen_identity |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|---|---|\n")
	for _, entry := range report.Presets {
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | %s | %s | `%s` | `%s` |\n",
			markdownTableCell(emptyAsMissing(entry.PresetID)),
			markdownTableCell(emptyAsMissing(entry.SchemeID)),
			markdownTableCell(emptyAsMissing(entry.Name)),
			markdownTableCell(formatSchemeNumber(entry.AltitudeM)),
			markdownTableCell(formatSchemeNumber(entry.LTANHours)),
			markdownTableCell(emptyAsMissing(entry.MassKg)),
			markdownTableCell(emptyAsMissing(entry.SourceSHA256)),
			markdownTableCell(emptyAsMissing(entry.FrozenIdentity)),
		)
	}
	fmt.Fprintf(&b, "\n本报告仅展示内置静态预设方案元数据与冻结身份，不含时间戳或主机名。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatPresetCatalogReportJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatPresetCatalogReportJSON(report PresetCatalogReport) (string, error) {
	return encodeReportJSON(report)
}

func buildPresetCatalogEntry(id string) (PresetCatalogEntry, error) {
	raw, err := schemes.PresetBytes(id)
	if err != nil {
		return PresetCatalogEntry{}, err
	}
	scheme, err := schemejson.Decode(raw)
	if err != nil {
		return PresetCatalogEntry{}, err
	}
	if err := core.Validate(scheme); err != nil {
		return PresetCatalogEntry{}, err
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		return PresetCatalogEntry{}, &core.InputError{Path: id, Reason: "无法计算冻结身份"}
	}
	return PresetCatalogEntry{
		PresetID:       id,
		SchemeID:       scheme.ID,
		Name:           scheme.Name,
		AltitudeM:      scheme.Orbit.AltitudeM.Value,
		LTANHours:      scheme.Orbit.NodalLocalTimeH.Value,
		MassKg:         presetCatalogMassKg(scheme),
		SourceSHA256:   prefixedSHA256(core.HashBytes(raw)),
		FrozenIdentity: prefixedSHA256(identity),
	}, nil
}

func presetCatalogMassKg(scheme core.Scheme) string {
	if scheme.Launch == nil {
		return reportMissing
	}
	return formatSchemeNumber(scheme.Launch.MassKg.Value)
}

func presetCatalogMassText(mass string) string {
	value := emptyAsMissing(mass)
	if value == reportMissing {
		return reportMissing
	}
	return value + " kg"
}
