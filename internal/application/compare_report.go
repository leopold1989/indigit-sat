package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

const compareSweepHeadline = "indigit-sat sweep"

// CompareSweepSummary 是对照简报里一份已发表扫频的只读摘要。
// 数值只抄扫频 JSON 已经写下的格子，不重算、不排名、不另作判定。
type CompareSweepSummary struct {
	Param                  string                    `json:"param"`
	From                   string                    `json:"from"`
	To                     string                    `json:"to"`
	Step                   string                    `json:"step"`
	PointCount             int                       `json:"point_count"`
	BaselineName           string                    `json:"baseline_name"`
	BaselineID             string                    `json:"baseline_id"`
	BaselineFrozenIdentity string                    `json:"baseline_frozen_identity"`
	BaselineSourceSHA256   string                    `json:"baseline_source_sha256"`
	OrbitPeriodS           string                    `json:"orbit_period_s"`
	Metrics                []CompareSweepMetricRange `json:"metrics"`
	Points                 []SweepPoint              `json:"points"`
	Honesty                ReportHonesty             `json:"honesty"`
}

// CompareSweepMetricRange 是一项已发表扫频量的首尾与极值。
// 首尾格子保持原文或 missing。最小/最大只从已给出的数值抄出；全部缺失时保持 missing。
type CompareSweepMetricRange struct {
	Name         string `json:"name"`
	Unit         string `json:"unit"`
	First        string `json:"first"`
	Last         string `json:"last"`
	Min          string `json:"min"`
	Max          string `json:"max"`
	MissingCount int    `json:"missing_count"`
}

type compareSweepMetricSpec struct {
	name string
	unit string
	cell func(SweepPoint) string
}

var compareSweepMetricSpecs = []compareSweepMetricSpec{
	{name: "illumination_sunlit_fraction", unit: "1", cell: func(p SweepPoint) string { return p.IlluminationSunlitFraction }},
	{name: "eclipse_duration_s", unit: "s", cell: func(p SweepPoint) string { return p.EclipseDurationS }},
	{name: "array_generation_w", unit: "W", cell: func(p SweepPoint) string { return p.ArrayGenerationW }},
	{name: "bus_load_w", unit: "W", cell: func(p SweepPoint) string { return p.BusLoadW }},
	{name: "power_margin_w", unit: "W", cell: func(p SweepPoint) string { return p.PowerMarginW }},
	{name: "temp_min_c", unit: "°C", cell: func(p SweepPoint) string { return p.TempMinC }},
	{name: "temp_max_c", unit: "°C", cell: func(p SweepPoint) string { return p.TempMaxC }},
	{name: "body_temperature_envelope_low_k", unit: "K", cell: func(p SweepPoint) string { return p.BodyTemperatureEnvelopeLowK }},
	{name: "body_temperature_envelope_high_k", unit: "K", cell: func(p SweepPoint) string { return p.BodyTemperatureEnvelopeHighK }},
	{name: "array_temperature_envelope_low_k", unit: "K", cell: func(p SweepPoint) string { return p.ArrayTemperatureEnvelopeLowK }},
	{name: "array_temperature_envelope_high_k", unit: "K", cell: func(p SweepPoint) string { return p.ArrayTemperatureEnvelopeHighK }},
}

// ParseSweepReportJSON 严格解析 sat sweep --format json 写出的扫频报告。
// 未知字段、多余内容、空点集或缺失必要字段都拒绝。不重算任何采样点。
func ParseSweepReportJSON(raw []byte) (SweepReport, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var report SweepReport
	if err := dec.Decode(&report); err != nil {
		return SweepReport{}, &core.InputError{Path: "sweep", Reason: "JSON 无法解析: " + err.Error()}
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return SweepReport{}, &core.InputError{Path: "sweep", Reason: "JSON 含有多余内容"}
	}
	if err := validateSweepReportJSON(report); err != nil {
		return SweepReport{}, err
	}
	return report, nil
}

func validateSweepReportJSON(report SweepReport) error {
	if report.Headline != compareSweepHeadline {
		return sweepFieldError("headline", "必须是 indigit-sat sweep")
	}
	if strings.TrimSpace(report.ModelID) == "" {
		return sweepFieldError("model_id", "不能为空")
	}
	if report.ScientificStatus != core.ScientificStatusUnverified {
		return sweepFieldError("scientific_status", "必须是 unverified")
	}
	if report.OutputMarking != core.OutputMarkingSimulated {
		return sweepFieldError("output_marking", "必须是 simulated")
	}
	if report.NodeKind != "ltan" {
		return sweepFieldError("node_kind", "必须是 ltan")
	}
	if strings.TrimSpace(report.BaselineName) == "" {
		return sweepFieldError("baseline_name", "不能为空")
	}
	if strings.TrimSpace(report.BaselineID) == "" {
		return sweepFieldError("baseline_id", "不能为空")
	}
	if err := requirePrefixedSHA256("baseline_frozen_identity", report.BaselineFrozenIdentity); err != nil {
		return err
	}
	if err := requirePrefixedSHA256("baseline_source_sha256", report.BaselineSourceSHA256); err != nil {
		return err
	}
	if !supportedSweepParam(report.Param) {
		return sweepFieldError("param", "只能是 "+strings.Join(SweepParamNames, "、"))
	}
	if err := requirePublishedSweepCell("from", report.From); err != nil {
		return err
	}
	if err := requirePublishedSweepCell("to", report.To); err != nil {
		return err
	}
	if err := requirePublishedSweepCell("step", report.Step); err != nil {
		return err
	}
	if len(report.Points) == 0 {
		return sweepFieldError("points", "点集不能为空")
	}
	if report.PointCount != len(report.Points) {
		return sweepFieldError("point_count", "必须等于 points 的长度")
	}
	if report.PointCount > MaxSweepPoints {
		return sweepFieldError("point_count", fmt.Sprintf("超过上限 %d", MaxSweepPoints))
	}
	for i, point := range report.Points {
		if err := validateSweepPointJSON(i, point); err != nil {
			return err
		}
	}
	if err := validateSweepHonesty(report.Honesty); err != nil {
		return err
	}
	if report.Notes == nil {
		return sweepFieldError("notes", "不能缺失")
	}
	return nil
}

func validateSweepPointJSON(index int, point SweepPoint) error {
	path := fmt.Sprintf("points[%d]", index)
	if point.Index != index {
		return sweepFieldError(path+".index", "必须按采样顺序从 0 递增")
	}
	cells := []struct {
		name  string
		value string
	}{
		{"param_value", point.ParamValue},
		{"illumination_sunlit_fraction", point.IlluminationSunlitFraction},
		{"eclipse_duration_s", point.EclipseDurationS},
		{"array_generation_w", point.ArrayGenerationW},
		{"bus_load_w", point.BusLoadW},
		{"power_margin_w", point.PowerMarginW},
		{"temp_min_c", point.TempMinC},
		{"temp_max_c", point.TempMaxC},
		{"body_temperature_envelope_low_k", point.BodyTemperatureEnvelopeLowK},
		{"body_temperature_envelope_high_k", point.BodyTemperatureEnvelopeHighK},
		{"array_temperature_envelope_low_k", point.ArrayTemperatureEnvelopeLowK},
		{"array_temperature_envelope_high_k", point.ArrayTemperatureEnvelopeHighK},
	}
	if err := requirePrefixedSHA256(path+".frozen_identity", point.FrozenIdentity); err != nil {
		return err
	}
	for _, cell := range cells {
		if err := requirePublishedSweepCell(path+"."+cell.name, cell.value); err != nil {
			return err
		}
	}
	if strings.TrimSpace(point.EclipseEnergyVerdict) == "" {
		return sweepFieldError(path+".eclipse_energy_verdict", "不能为空")
	}
	if point.EclipseEnergyVerdict != reportMissing && point.EclipseEnergyVerdict != "carries" && point.EclipseEnergyVerdict != "deficit" {
		return sweepFieldError(path+".eclipse_energy_verdict", "只能是 carries、deficit 或 missing")
	}
	return nil
}

func validateSweepHonesty(honesty ReportHonesty) error {
	if honesty.OutputMarking != core.OutputMarkingSimulated {
		return sweepFieldError("honesty.output_marking", "必须是 simulated")
	}
	if honesty.ScientificStatus != core.ScientificStatusUnverified {
		return sweepFieldError("honesty.scientific_status", "必须是 unverified")
	}
	if honesty.SatReq007 != SatReq007NotSatisfied {
		return sweepFieldError("honesty.sat_req_007", "必须是 not_satisfied")
	}
	if honesty.StageF != StageFNotMet {
		return sweepFieldError("honesty.stage_f", "必须是 not_met")
	}
	if strings.TrimSpace(honesty.Note) == "" {
		return sweepFieldError("honesty.note", "不能为空")
	}
	return nil
}

func requirePrefixedSHA256(path, value string) error {
	if !strings.HasPrefix(value, "sha256:") {
		return sweepFieldError(path, "必须是 sha256: 加 64 位十六进制")
	}
	if !validSourceSHA256(strings.TrimPrefix(value, "sha256:")) {
		return sweepFieldError(path, "必须是 sha256: 加 64 位十六进制")
	}
	return nil
}

func requirePublishedSweepCell(path, value string) error {
	if strings.TrimSpace(value) == "" {
		return sweepFieldError(path, "不能为空")
	}
	if value == reportMissing {
		return nil
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || !umath.Finite(n) {
		return sweepFieldError(path, "必须是已发表数值或 missing")
	}
	return nil
}

func sweepFieldError(path, reason string) error {
	return &core.InputError{Path: path, Reason: reason}
}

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
	}
}
