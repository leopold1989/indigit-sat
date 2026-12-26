package application

import (
	"strconv"
	"strings"
)

// FormatSweepGridReport 按格式写出二维网格报告。未知格式拒绝。
func FormatSweepGridReport(report SweepGridReport, format string) (string, error) {
	return formatTabularReport(format, func() string {
		return FormatSweepGridReportMarkdown(report)
	}, func() (string, error) {
		return FormatSweepGridReportJSON(report)
	}, func() (string, error) {
		return FormatSweepGridReportCSV(report)
	})
}

// FormatSweepGridReportMarkdown 写出简洁的中文工程表。
func FormatSweepGridReportMarkdown(report SweepGridReport) string {
	var b strings.Builder
	b.Grow(1024 + 256*len(report.Points) + len(report.Honesty.Note))
	b.WriteString("# 二维参数权衡网格报告\n\n")
	writeSweepBaselineMarkdown(&b, report.Headline, report.ModelID, report.ScientificStatus, report.OutputMarking, report.NodeKind, report.BaselineName, report.BaselineID, report.BaselineFrozenIdentity, report.BaselineSourceSHA256)
	writeMarkdownQuotedField(&b, "- X 轴参数: ", report.XParam)
	b.WriteString("- X 轴范围: ")
	b.WriteString(report.XMin)
	b.WriteString(" 到 ")
	b.WriteString(report.XMax)
	b.WriteString("，步数 ")
	b.WriteString(strconv.Itoa(report.XSteps))
	b.WriteString("\n")
	writeMarkdownQuotedField(&b, "- Y 轴参数: ", report.YParam)
	b.WriteString("- Y 轴范围: ")
	b.WriteString(report.YMin)
	b.WriteString(" 到 ")
	b.WriteString(report.YMax)
	b.WriteString("，步数 ")
	b.WriteString(strconv.Itoa(report.YSteps))
	b.WriteString("\n- 网格点数: ")
	b.WriteString(strconv.Itoa(report.PointCount))
	b.WriteString("\n\n")

	writeSweepGridMarkdownMatrix(&b, report, "日照分数", func(p SweepGridPoint) string { return p.IlluminationSunlitFraction })
	writeSweepGridMarkdownMatrix(&b, report, "地影时长 s", func(p SweepGridPoint) string { return p.EclipseDurationS })
	writeSweepGridMarkdownMatrix(&b, report, "发电 W", func(p SweepGridPoint) string { return p.ArrayGenerationW })
	writeSweepGridMarkdownMatrix(&b, report, "功率裕度 W", func(p SweepGridPoint) string { return p.PowerMarginW })
	writeSweepGridMarkdownMatrix(&b, report, "最低温度 °C", func(p SweepGridPoint) string { return p.TempMinC })
	writeSweepGridMarkdownMatrix(&b, report, "最高温度 °C", func(p SweepGridPoint) string { return p.TempMaxC })
	writeSweepGridMarkdownMatrix(&b, report, "地影结论", func(p SweepGridPoint) string { return p.EclipseEnergyVerdict })

	b.WriteString("## 网格汇总表\n\n| # | `")
	b.WriteString(report.XParam)
	b.WriteString("` | `")
	b.WriteString(report.YParam)
	b.WriteString("` | 日照分数 | 地影时长 s | 发电 W | 功率裕度 W | 最低温度 °C | 最高温度 °C | 地影结论 |\n|---|---|---|---|---|---|---|---|---|---|\n")
	for _, point := range report.Points {
		b.WriteString("| ")
		b.WriteString(strconv.Itoa(point.Index))
		b.WriteString(" | ")
		b.WriteString(point.XValue)
		b.WriteString(" | ")
		b.WriteString(point.YValue)
		writeSweepMarkdownMetricCells(&b, point.sweepPublishedMetrics)
	}
	b.WriteString("\n")

	report.Screening.writeMarkdown(&b, len(report.Points), func(i int) (int, *SweepVerdict) { return report.Points[i].Index, report.Points[i].Screening })
	writeHonestyMarkdown(&b, report.Honesty)
	writeNotesMarkdown(&b, "网格说明", report.Notes)
	return b.String()
}

func writeSweepGridMarkdownMatrix(b *strings.Builder, report SweepGridReport, title string, cellValue func(SweepGridPoint) string) {
	b.WriteString("## ")
	b.WriteString(title)
	b.WriteString("\n\n| `")
	b.WriteString(report.YParam)
	b.WriteString("` \\ `")
	b.WriteString(report.XParam)
	b.WriteString("` |")
	for _, x := range report.XValues {
		b.WriteString(" ")
		b.WriteString(x)
		b.WriteString(" |")
	}
	b.WriteString("\n|---|")
	for range report.XValues {
		b.WriteString("---|")
	}
	b.WriteString("\n")
	xCount := len(report.XValues)
	for yIndex, y := range report.YValues {
		b.WriteString("| ")
		b.WriteString(y)
		b.WriteString(" |")
		for xIndex := 0; xIndex < xCount; xIndex++ {
			point := report.Points[yIndex*xCount+xIndex]
			b.WriteString(" ")
			b.WriteString(cellValue(point))
			b.WriteString(" |")
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
}

// FormatSweepGridReportCSV 用标准库 encoding/csv 写出网格表。
// 每一行是一个 (x, y) 网格点，并带诚实列，缺值保持 missing。
func FormatSweepGridReportCSV(report SweepGridReport) (string, error) {
	return writeReportCSVRows(report.Screening.csvHeader(appendCSVHeader([]string{"x_param", "x_value", "y_param", "y_value"})), len(report.Points), func(i int, row []string) {
		point := report.Points[i]
		row[0] = report.XParam
		row[1] = point.XValue
		row[2] = report.YParam
		row[3] = point.YValue
		fillSweepPublishedCSV(row, 4, point.sweepPublishedMetrics, report.Honesty)
		report.Screening.fillCSV(row, point.Index, point.sweepPublishedMetrics)
	})
}

// FormatSweepGridReportJSON 写出确定性 JSON。字段顺序由结构体决定。
func FormatSweepGridReportJSON(report SweepGridReport) (string, error) {
	return encodeReportJSONCap(report, 48*1024)
}
