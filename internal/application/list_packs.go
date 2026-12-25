package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/packs"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const packPresetCatalogHeadline = "indigit-sat list-packs"

const packPresetCatalogHonestyNote = "本命令仅展示内置权衡资料包模板的结构摘要与 SHA-256 身份，未运行仿真求解。这些元数据不是测量，也不是独立验证参考。这不是科学验收。"

// PackPresetEntry 是一套内置资料包模板的只读索引行。
// CompareA / CompareB 取 sat init-pack 改写后的 preset:<id>；模板未写对照时保持 missing。
type PackPresetEntry struct {
	ID                 string `json:"id"`
	Title              string `json:"title"`
	SourceSHA256       string `json:"source_sha256"`
	InitSpecSHA256     string `json:"init_spec_sha256"`
	CompareA           string `json:"compare_a"`
	CompareB           string `json:"compare_b"`
	BatchCount         int    `json:"batch_count"`
	SweepCount         int    `json:"sweep_count"`
	SweepGridCount     int    `json:"sweep_grid_count"`
	SchemeSummaryCount int    `json:"scheme_summary_count"`
	SchemeDiffCount    int    `json:"scheme_diff_count"`
}

// PackPresetCatalogReport 是内置资料包模板的只读索引。
// 诚实边界字段写在顶层。不含时间戳、主机名。不执行仿真，也不改写任何文件。
type PackPresetCatalogReport struct {
	Command          string            `json:"command"`
	Count            int               `json:"count"`
	Packs            []PackPresetEntry `json:"packs"`
	OutputMarking    string            `json:"output_marking"`
	ScientificStatus string            `json:"scientific_status"`
	SatReq007        string            `json:"sat_req_007"`
	StageF           string            `json:"stage_f"`
	HonestyNote      string            `json:"honesty_note"`
}

// ListPackPresets 按固定顺序遍历嵌入的资料包模板，构造只读索引。
// source_sha256 是嵌入规范原文的 SHA-256。
// init_spec_sha256 复用 GenerateInitTradePack，与 sat init-pack 写出文件的 source_sha256 一致。
// 不跑物理求解，不改写任何文件。失败时不返回半份报告。
func ListPackPresets() (PackPresetCatalogReport, error) {
	ids := packs.PresetIDs()
	entries := make([]PackPresetEntry, 0, len(ids))
	for _, id := range ids {
		entry, err := buildPackPresetEntry(id)
		if err != nil {
			return PackPresetCatalogReport{}, err
		}
		entries = append(entries, entry)
	}
	honesty := defaultReportHonesty(packPresetCatalogHonestyNote)
	return PackPresetCatalogReport{
		Command:          packPresetCatalogHeadline,
		Count:            len(entries),
		Packs:            entries,
		OutputMarking:    honesty.OutputMarking,
		ScientificStatus: honesty.ScientificStatus,
		SatReq007:        honesty.SatReq007,
		StageF:           honesty.StageF,
		HonestyNote:      honesty.Note,
	}, nil
}

// FormatPackPresets 按格式写出资料包模板索引。未知格式拒绝。空格式视为 text。
// md 与 markdown 写出同一份 Markdown。
func FormatPackPresets(report PackPresetCatalogReport, format string) (string, error) {
	switch format {
	case ReportFormatText, "":
		return FormatPackPresetsText(report), nil
	case ReportFormatMarkdown, ReportFormatMD:
		return FormatPackPresetsMarkdown(report), nil
	case ReportFormatJSON:
		return FormatPackPresetsJSON(report)
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 text、markdown、md 或 json"}
	}
}

// FormatPackPresetsText 写出确定性中文清单。末尾保留换行。
func FormatPackPresetsText(report PackPresetCatalogReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "内置权衡资料包模板索引\n")
	fmt.Fprintf(&b, "命令: %s\n", report.Command)
	fmt.Fprintf(&b, "模板数量: %d\n", report.Count)
	fmt.Fprintf(&b, "\n")
	for i, entry := range report.Packs {
		fmt.Fprintf(&b, "%d. id: %s\n", i+1, emptyAsMissing(entry.ID))
		fmt.Fprintf(&b, "   title: %s\n", emptyAsMissing(entry.Title))
		fmt.Fprintf(&b, "   source_sha256: %s\n", emptyAsMissing(entry.SourceSHA256))
		fmt.Fprintf(&b, "   init_spec_sha256: %s\n", emptyAsMissing(entry.InitSpecSHA256))
		fmt.Fprintf(&b, "   compare_a: %s\n", emptyAsMissing(entry.CompareA))
		fmt.Fprintf(&b, "   compare_b: %s\n", emptyAsMissing(entry.CompareB))
		fmt.Fprintf(&b, "   batch_count: %d\n", entry.BatchCount)
		fmt.Fprintf(&b, "   sweep_count: %d\n", entry.SweepCount)
		fmt.Fprintf(&b, "   sweep_grid_count: %d\n", entry.SweepGridCount)
		fmt.Fprintf(&b, "   scheme_summary_count: %d\n", entry.SchemeSummaryCount)
		fmt.Fprintf(&b, "   scheme_diff_count: %d\n", entry.SchemeDiffCount)
		if i < len(report.Packs)-1 {
			fmt.Fprintf(&b, "\n")
		}
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "output_marking: %s\n", report.OutputMarking)
	fmt.Fprintf(&b, "scientific_status: %s\n", report.ScientificStatus)
	fmt.Fprintf(&b, "SAT-REQ-007: %s\n", report.SatReq007)
	fmt.Fprintf(&b, "Stage F: %s\n", report.StageF)
	fmt.Fprintf(&b, "%s\n", report.HonestyNote)
	fmt.Fprintf(&b, "本报告仅展示内置权衡资料包模板的结构摘要与 SHA-256 身份，不含时间戳或主机名。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatPackPresetsMarkdown 写出确定性中文 Markdown 工程索引表。末尾保留换行。
func FormatPackPresetsMarkdown(report PackPresetCatalogReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 内置权衡资料包模板索引\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", report.Command)
	fmt.Fprintf(&b, "- 模板数量: %d\n", report.Count)
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, ReportHonesty{
		OutputMarking:    report.OutputMarking,
		ScientificStatus: report.ScientificStatus,
		SatReq007:        report.SatReq007,
		StageF:           report.StageF,
		Note:             report.HonestyNote,
	})
	fmt.Fprintf(&b, "\n## 模板索引\n\n")
	fmt.Fprintf(&b, "| id | title | source_sha256 | init_spec_sha256 | compare_a | compare_b | batch_count | sweep_count | sweep_grid_count | scheme_summary_count | scheme_diff_count |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, entry := range report.Packs {
		fmt.Fprintf(&b, "| `%s` | %s | `%s` | `%s` | `%s` | `%s` | %d | %d | %d | %d | %d |\n",
			markdownTableCell(emptyAsMissing(entry.ID)),
			markdownTableCell(emptyAsMissing(entry.Title)),
			markdownTableCell(emptyAsMissing(entry.SourceSHA256)),
			markdownTableCell(emptyAsMissing(entry.InitSpecSHA256)),
			markdownTableCell(emptyAsMissing(entry.CompareA)),
			markdownTableCell(emptyAsMissing(entry.CompareB)),
			entry.BatchCount,
			entry.SweepCount,
			entry.SweepGridCount,
			entry.SchemeSummaryCount,
			entry.SchemeDiffCount,
		)
	}
	fmt.Fprintf(&b, "\n本报告仅展示内置权衡资料包模板的结构摘要与 SHA-256 身份，不含时间戳或主机名。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatPackPresetsJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatPackPresetsJSON(report PackPresetCatalogReport) (string, error) {
	return encodeReportJSON(report)
}

func buildPackPresetEntry(id string) (PackPresetEntry, error) {
	raw, err := packs.PresetBytes(id)
	if err != nil {
		return PackPresetEntry{}, err
	}
	generated, err := GenerateInitTradePack(InitTradePackRequest{From: id})
	if err != nil {
		return PackPresetEntry{}, err
	}
	spec, err := ParseTradePackSpec(generated.JSON)
	if err != nil {
		return PackPresetEntry{}, err
	}
	compareA := reportMissing
	compareB := reportMissing
	if spec.Compare != nil {
		compareA = spec.Compare.A
		compareB = spec.Compare.B
	}
	return PackPresetEntry{
		ID:                 id,
		Title:              spec.Title,
		SourceSHA256:       prefixedSHA256(core.HashBytes(raw)),
		InitSpecSHA256:     generated.SourceSHA256,
		CompareA:           compareA,
		CompareB:           compareB,
		BatchCount:         len(spec.BatchCompare),
		SweepCount:         len(spec.Sweeps),
		SweepGridCount:     len(spec.SweepGrids),
		SchemeSummaryCount: len(spec.SchemeSummaries),
		SchemeDiffCount:    len(spec.SchemeDiffs),
	}, nil
}
