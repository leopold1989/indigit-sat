package application

import (
	"fmt"
	"strconv"
	"strings"
)

// FormatBatchCompareReport 按格式写出多方案权衡报告。未知格式拒绝。
func FormatBatchCompareReport(report BatchCompareReport, format string) (string, error) {
	return formatTabularReport(format, func() string {
		return FormatBatchCompareReportMarkdown(report)
	}, func() (string, error) {
		return FormatBatchCompareReportJSON(report)
	}, func() (string, error) {
		return FormatBatchCompareReportCSV(report)
	})
}

// FormatBatchCompareReportMarkdown 写出简洁的中文工程表。
func FormatBatchCompareReportMarkdown(report BatchCompareReport) string {
	var b strings.Builder
	b.Grow(1024 + 256*len(report.Rows) + len(report.Honesty.Note))
	fmt.Fprintf(&b, "# 多方案权衡汇总\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", report.Headline)
	fmt.Fprintf(&b, "- 模型: `%s`\n", report.ModelID)
	fmt.Fprintf(&b, "- 科学状态: `%s`\n", report.ScientificStatus)
	fmt.Fprintf(&b, "- 输出标记: `%s`\n", report.OutputMarking)
	fmt.Fprintf(&b, "- 节点地方时: `%s`\n", report.NodeKind)
	fmt.Fprintf(&b, "- 方案数: %d\n\n", report.SchemeCount)

	fmt.Fprintf(&b, "## 方案身份\n\n")
	fmt.Fprintf(&b, "| # | 标签 | 方案编号 | 方案名称 | 冻结身份 | 源 SHA-256 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|\n")
	for _, row := range report.Rows {
		fmt.Fprintf(&b, "| %d | `%s` | `%s` | %s | `%s` | `%s` |\n",
			row.Index, row.Label, row.SchemeID, row.SchemeName, row.FrozenIdentity, row.SourceSHA256)
	}
	fmt.Fprintf(&b, "\n")

	fmt.Fprintf(&b, "## 权衡表\n\n")
	fmt.Fprintf(&b, "| # | 方案编号 | 高度 m | LTAN h | 日照分数 | 地影时长 s | 发电 W | 母线负载 W | 功率裕度 W | 地影结论 | 本体低 K | 本体高 K | 帆板低 K | 帆板高 K |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, row := range report.Rows {
		fmt.Fprintf(&b, "| %d | `%s` | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
			row.Index,
			row.SchemeID,
			row.AltitudeM,
			row.LTANHours,
			row.IlluminationSunlitFraction,
			row.EclipseDurationS,
			row.ArrayGenerationW,
			row.BusLoadW,
			row.PowerMarginW,
			row.EclipseVerdict,
			row.BodyTemperatureEnvelopeLowK,
			row.BodyTemperatureEnvelopeHighK,
			row.ArrayTemperatureEnvelopeLowK,
			row.ArrayTemperatureEnvelopeHighK,
		)
	}
	fmt.Fprintf(&b, "\n")

	writeHonestyMarkdown(&b, report.Honesty)
	writeNotesMarkdown(&b, "权衡说明", report.Notes)
	return b.String()
}

// FormatBatchCompareReportCSV 用标准库 encoding/csv 写出权衡表。
// 每一行都带诚实列，缺值保持 missing。
func FormatBatchCompareReportCSV(report BatchCompareReport) (string, error) {
	header := []string{
		"index",
		"label",
		"scheme_id",
		"scheme_name",
		"source_sha256",
		"frozen_identity",
		"altitude_m",
		"ltan_hours",
		"illumination_sunlit_fraction",
		"eclipse_duration_s",
		"array_generation_w",
		"bus_load_w",
		"power_margin_w",
		"eclipse_verdict",
		"body_temperature_envelope_low_k",
		"body_temperature_envelope_high_k",
		"array_temperature_envelope_low_k",
		"array_temperature_envelope_high_k",
		"output_marking",
		"scientific_status",
		"sat_req_007",
		"stage_f",
	}
	return writeReportCSVRows(header, len(report.Rows), func(i int, row []string) {
		item := report.Rows[i]
		row[0] = strconv.Itoa(item.Index)
		row[1] = item.Label
		row[2] = item.SchemeID
		row[3] = item.SchemeName
		row[4] = item.SourceSHA256
		row[5] = item.FrozenIdentity
		row[6] = item.AltitudeM
		row[7] = item.LTANHours
		row[8] = item.IlluminationSunlitFraction
		row[9] = item.EclipseDurationS
		row[10] = item.ArrayGenerationW
		row[11] = item.BusLoadW
		row[12] = item.PowerMarginW
		row[13] = item.EclipseVerdict
		row[14] = item.BodyTemperatureEnvelopeLowK
		row[15] = item.BodyTemperatureEnvelopeHighK
		row[16] = item.ArrayTemperatureEnvelopeLowK
		row[17] = item.ArrayTemperatureEnvelopeHighK
		writeHonestyCSV(row, 18, report.Honesty)
	})
}

// FormatBatchCompareReportJSON 写出确定性 JSON。字段顺序由结构体决定。
func FormatBatchCompareReportJSON(report BatchCompareReport) (string, error) {
	return encodeReportJSON(report)
}
