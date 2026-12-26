package application

import (
	"strconv"
	"strings"
)

// FormatSweepReport 按格式写出扫频报告。未知格式拒绝。
func FormatSweepReport(report SweepReport, format string) (string, error) {
	return formatTabularReport(format, func() string {
		return FormatSweepReportMarkdown(report)
	}, func() (string, error) {
		return FormatSweepReportJSON(report)
	}, func() (string, error) {
		return FormatSweepReportCSV(report)
	})
}

// FormatSweepReportMarkdown 写出简洁的中文工程表。
func FormatSweepReportMarkdown(report SweepReport) string {
	var b strings.Builder
	b.Grow(768 + 192*len(report.Points) + len(report.Honesty.Note))
	b.WriteString("# 参数扫频报告\n\n")
	writeSweepBaselineMarkdown(&b, report.Headline, report.ModelID, report.ScientificStatus, report.OutputMarking, report.NodeKind, report.BaselineName, report.BaselineID, report.BaselineFrozenIdentity, report.BaselineSourceSHA256)
	writeMarkdownQuotedField(&b, "- 扫频参数: ", report.Param)
	b.WriteString("- 范围: ")
	b.WriteString(report.From)
	b.WriteString(" 到 ")
	b.WriteString(report.To)
	b.WriteString("，步长 ")
	b.WriteString(report.Step)
	b.WriteString("\n- 采样点数: ")
	b.WriteString(strconv.Itoa(report.PointCount))
	b.WriteString("\n\n## 扫频表\n\n| # | `")
	b.WriteString(report.Param)
	b.WriteString("` | 日照分数 | 地影时长 s | 发电 W | 功率裕度 W | 最低温度 °C | 最高温度 °C | 地影结论 |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, point := range report.Points {
		b.WriteString("| ")
		b.WriteString(strconv.Itoa(point.Index))
		b.WriteString(" | ")
		b.WriteString(point.ParamValue)
		writeSweepMarkdownMetricCells(&b, point.sweepPublishedMetrics)
	}
	b.WriteString("\n")

	report.Screening.writeMarkdown(&b, len(report.Points), func(i int) (int, *SweepVerdict) { return report.Points[i].Index, report.Points[i].Screening })
	writeHonestyMarkdown(&b, report.Honesty)
	writeNotesMarkdown(&b, "扫频说明", report.Notes)
	return b.String()
}

// FormatSweepReportCSV 用标准库 encoding/csv 写出扫频表。
// 每一行都带诚实列，缺值保持 missing。
func FormatSweepReportCSV(report SweepReport) (string, error) {
	return writeReportCSVRows(report.Screening.csvHeader(appendCSVHeader([]string{"param_name", "param_value"})), len(report.Points), func(i int, row []string) {
		point := report.Points[i]
		row[0] = report.Param
		row[1] = point.ParamValue
		fillSweepPublishedCSV(row, 2, point.sweepPublishedMetrics, report.Honesty)
		report.Screening.fillCSV(row, point.Index, point.sweepPublishedMetrics)
	})
}

// FormatSweepReportJSON 写出确定性 JSON。字段顺序由结构体决定。
func FormatSweepReportJSON(report SweepReport) (string, error) {
	return encodeReportJSONCap(report, 20*1024)
}
