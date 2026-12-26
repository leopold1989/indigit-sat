package application

import (
	"fmt"
	"strconv"
	"strings"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// AttachCompareReportSweeps 把已经校验的扫频报告按传入顺序挂到对照简报上。
// 空切片保持 Sweeps 为 nil，JSON 与 Markdown 与未传扫频时一致。
func AttachCompareReportSweeps(report CompareReport, sweeps []SweepReport) (CompareReport, error) {
	if len(sweeps) == 0 {
		report.Sweeps = nil
		return report, nil
	}
	summaries := make([]CompareSweepSummary, 0, len(sweeps))
	for i, sweep := range sweeps {
		if err := validateSweepReportJSON(sweep); err != nil {
			return CompareReport{}, fmt.Errorf("第 %d 份扫频: %w", i+1, err)
		}
		summaries = append(summaries, summarizeSweepReport(sweep))
	}
	report.Sweeps = summaries
	return report, nil
}

func summarizeSweepReport(sweep SweepReport) CompareSweepSummary {
	points := append([]SweepPoint{}, sweep.Points...)
	metrics := make([]CompareSweepMetricRange, 0, len(compareSweepMetricSpecs)+1)
	metrics = append(metrics, missingSweepMetricRange("orbit_period_s", "s", len(points)))
	for _, spec := range compareSweepMetricSpecs {
		metrics = append(metrics, summarizeSweepMetric(spec, points))
	}
	return CompareSweepSummary{
		Screening:              sweep.Screening,
		Param:                  sweep.Param,
		From:                   sweep.From,
		To:                     sweep.To,
		Step:                   sweep.Step,
		PointCount:             sweep.PointCount,
		BaselineName:           sweep.BaselineName,
		BaselineID:             sweep.BaselineID,
		BaselineFrozenIdentity: sweep.BaselineFrozenIdentity,
		BaselineSourceSHA256:   sweep.BaselineSourceSHA256,
		OrbitPeriodS:           reportMissing,
		Metrics:                metrics,
		Points:                 points,
		Honesty:                sweep.Honesty,
	}
}

func missingSweepMetricRange(name, unit string, pointCount int) CompareSweepMetricRange {
	return CompareSweepMetricRange{
		Name:         name,
		Unit:         unit,
		First:        reportMissing,
		Last:         reportMissing,
		Min:          reportMissing,
		Max:          reportMissing,
		MissingCount: pointCount,
	}
}

func summarizeSweepMetric(spec compareSweepMetricSpec, points []SweepPoint) CompareSweepMetricRange {
	first := spec.cell(points[0])
	last := spec.cell(points[len(points)-1])
	missing := 0
	var minValue, maxValue float64
	seen := false
	for _, point := range points {
		published := spec.cell(point)
		if published == reportMissing {
			missing++
			continue
		}
		n, err := strconv.ParseFloat(published, 64)
		if err != nil || !umath.Finite(n) {
			missing++
			continue
		}
		if !seen {
			minValue = n
			maxValue = n
			seen = true
			continue
		}
		if n < minValue {
			minValue = n
		}
		if n > maxValue {
			maxValue = n
		}
	}
	minCell := reportMissing
	maxCell := reportMissing
	if seen {
		minCell = cell(true, minValue)
		maxCell = cell(true, maxValue)
	}
	return CompareSweepMetricRange{
		Name:         spec.name,
		Unit:         spec.unit,
		First:        first,
		Last:         last,
		Min:          minCell,
		Max:          maxCell,
		MissingCount: missing,
	}
}

func writeCompareSweepAppendix(b *strings.Builder, sweeps []CompareSweepSummary) {
	fmt.Fprintf(b, "\n## 附：参数扫频摘要\n\n")
	fmt.Fprintf(b, "本节只抄已经写出的扫频 JSON，不重算、不排名、不涂通过或失败。缺值保持 missing。扫频 JSON 未发表轨道周期，该项保持 missing。\n\n")
	for i, sweep := range sweeps {
		fmt.Fprintf(b, "### 扫频 %d: `%s`\n\n", i+1, sweep.Param)
		fmt.Fprintf(b, "- 扫描参数: `%s`\n", sweep.Param)
		fmt.Fprintf(b, "- 点数: %d\n", sweep.PointCount)
		fmt.Fprintf(b, "- 源方案: `%s`（`%s`）\n", sweep.BaselineName, sweep.BaselineID)
		fmt.Fprintf(b, "- 源方案 ID: `%s`\n", sweep.BaselineID)
		fmt.Fprintf(b, "- 源方案 SHA-256: `%s`\n", sweep.BaselineSourceSHA256)
		fmt.Fprintf(b, "- 源方案冻结身份: `%s`\n", sweep.BaselineFrozenIdentity)
		fmt.Fprintf(b, "- 范围: %s 到 %s，步长 %s\n", sweep.From, sweep.To, sweep.Step)
		fmt.Fprintf(b, "- 轨道周期: %s\n", sweep.OrbitPeriodS)
		fmt.Fprintf(b, "- 输出标记: `%s`\n", sweep.Honesty.OutputMarking)
		fmt.Fprintf(b, "- 科学状态: `%s`\n", sweep.Honesty.ScientificStatus)
		fmt.Fprintf(b, "- SAT-REQ-007: %s\n", sweep.Honesty.SatReq007)
		fmt.Fprintf(b, "- Stage F: %s\n\n", sweep.Honesty.StageF)

		fmt.Fprintf(b, "| 量 | 单位 | 首点 | 末点 | 最小 | 最大 | 缺失点数 |\n")
		fmt.Fprintf(b, "|---|---|---|---|---|---|---|\n")
		for _, metric := range sweep.Metrics {
			fmt.Fprintf(b, "| `%s` | %s | %s | %s | %s | %s | %d |\n",
				metric.Name, metric.Unit, metric.First, metric.Last, metric.Min, metric.Max, metric.MissingCount)
		}
		fmt.Fprintf(b, "\n")

		fmt.Fprintf(b, "| # | `%s` | 日照分数 | 地影时长 s | 发电 W | 功率裕度 W | 最低温度 °C | 最高温度 °C | 地影结论 |\n", sweep.Param)
		fmt.Fprintf(b, "|---|---|---|---|---|---|---|---|---|\n")
		for _, point := range sweep.Points {
			fmt.Fprintf(b, "| %d | %s | %s | %s | %s | %s | %s | %s | %s |\n",
				point.Index,
				point.ParamValue,
				point.IlluminationSunlitFraction,
				point.EclipseDurationS,
				point.ArrayGenerationW,
				point.PowerMarginW,
				point.TempMinC,
				point.TempMaxC,
				point.EclipseEnergyVerdict,
			)
		}
		fmt.Fprintf(b, "\n")
		sweep.Screening.writeMarkdown(b, len(sweep.Points), func(i int) (int, *SweepVerdict) { return sweep.Points[i].Index, sweep.Points[i].Screening })
	}
}
