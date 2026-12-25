package application

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

const (
	MinSweepGridSteps  = 2
	MaxSweepGridSteps  = 11
	MaxSweepGridPoints = 64
	sweepGridHeadline  = "indigit-sat sweep-grid"
)

// SweepGridParams 是一次二维参数网格的输入。
// 每个网格点克隆 Scheme，只改 XParam 与 YParam 两项，不改源文件。
type SweepGridParams struct {
	Scheme       core.Scheme
	SourceSHA256 string
	XParam       string
	XMin         float64
	XMax         float64
	XSteps       int
	YParam       string
	YMin         float64
	YMax         float64
	YSteps       int
}

// SweepGridPoint 是一个 (x, y) 网格点上已经由 Run 发表的核心量。
// 格子是六位小数或 missing。开尔文包络只抄已发表值。
// temp_min_c 与 temp_max_c 由已发表的开尔文包络换算为摄氏度。
type SweepGridPoint struct {
	Index                         int    `json:"index"`
	XIndex                        int    `json:"x_index"`
	YIndex                        int    `json:"y_index"`
	XValue                        string `json:"x_value"`
	YValue                        string `json:"y_value"`
	FrozenIdentity                string `json:"frozen_identity"`
	IlluminationSunlitFraction    string `json:"illumination_sunlit_fraction"`
	EclipseDurationS              string `json:"eclipse_duration_s"`
	ArrayGenerationW              string `json:"array_generation_w"`
	BusLoadW                      string `json:"bus_load_w"`
	PowerMarginW                  string `json:"power_margin_w"`
	TempMinC                      string `json:"temp_min_c"`
	TempMaxC                      string `json:"temp_max_c"`
	BodyTemperatureEnvelopeLowK   string `json:"body_temperature_envelope_low_k"`
	BodyTemperatureEnvelopeHighK  string `json:"body_temperature_envelope_high_k"`
	ArrayTemperatureEnvelopeLowK  string `json:"array_temperature_envelope_low_k"`
	ArrayTemperatureEnvelopeHighK string `json:"array_temperature_envelope_high_k"`
	EclipseEnergyVerdict          string `json:"eclipse_energy_verdict"`
}

// SweepGridReport 是二维参数权衡网格的可存档报告。
// 数值只抄各点 Run 已经发表的结果，不另写求解器。
type SweepGridReport struct {
	Headline               string           `json:"headline"`
	ModelID                string           `json:"model_id"`
	ScientificStatus       string           `json:"scientific_status"`
	OutputMarking          string           `json:"output_marking"`
	NodeKind               string           `json:"node_kind"`
	BaselineName           string           `json:"baseline_name"`
	BaselineID             string           `json:"baseline_id"`
	BaselineFrozenIdentity string           `json:"baseline_frozen_identity"`
	BaselineSourceSHA256   string           `json:"baseline_source_sha256"`
	XParam                 string           `json:"x_param"`
	XMin                   string           `json:"x_min"`
	XMax                   string           `json:"x_max"`
	XSteps                 int              `json:"x_steps"`
	YParam                 string           `json:"y_param"`
	YMin                   string           `json:"y_min"`
	YMax                   string           `json:"y_max"`
	YSteps                 int              `json:"y_steps"`
	PointCount             int              `json:"point_count"`
	XValues                []string         `json:"x_values"`
	YValues                []string         `json:"y_values"`
	Points                 []SweepGridPoint `json:"points"`
	Honesty                ReportHonesty    `json:"honesty"`
	Notes                  []string         `json:"notes"`
}

// RunSweepGrid 在两个不同参数上扫过一份冻结方案的二维网格。
// 每个网格点都走现有 Run 与内核端口。任一点失败都不返回半份报告。
func RunSweepGrid(params SweepGridParams) (SweepGridReport, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return SweepGridReport{}, err
	}
	return RunSweepGridWithPorts(params, ports)
}

// RunSweepGridWithPorts 用调用方给出的内核端口做二维参数网格。
// 每个网格点先校验，再走与 RunWithPorts 相同的估算路径。任一点失败都不返回半份报告。
func RunSweepGridWithPorts(params SweepGridParams, ports Ports) (SweepGridReport, error) {
	if err := requireSourceSHA256(params.SourceSHA256); err != nil {
		return SweepGridReport{}, err
	}
	if err := requirePorts(ports); err != nil {
		return SweepGridReport{}, err
	}
	if err := validateSweepGridParams(params); err != nil {
		return SweepGridReport{}, err
	}
	if err := core.Validate(params.Scheme); err != nil {
		return SweepGridReport{}, err
	}
	baseline, err := RunWithPorts(params.Scheme, params.SourceSHA256, ports)
	if err != nil {
		return SweepGridReport{}, err
	}
	xValues, err := sweepGridAxisValues(params.XMin, params.XMax, params.XSteps, "x")
	if err != nil {
		return SweepGridReport{}, err
	}
	yValues, err := sweepGridAxisValues(params.YMin, params.YMax, params.YSteps, "y")
	if err != nil {
		return SweepGridReport{}, err
	}
	points := make([]SweepGridPoint, 0, len(xValues)*len(yValues))
	index := 0
	for yIndex, yValue := range yValues {
		for xIndex, xValue := range xValues {
			derived := cloneScheme(params.Scheme)
			if err := applySweepValue(&derived, params.XParam, xValue); err != nil {
				return SweepGridReport{}, err
			}
			if err := applySweepValue(&derived, params.YParam, yValue); err != nil {
				return SweepGridReport{}, err
			}
			if err := core.Validate(derived); err != nil {
				return SweepGridReport{}, fmt.Errorf("网格点 %s=%s %s=%s 未通过方案校验: %w", params.XParam, cell(true, xValue), params.YParam, cell(true, yValue), err)
			}
			hash, err := CanonicalSource(derived)
			if err != nil {
				return SweepGridReport{}, err
			}
			result, err := runAccepted(derived, hash, ports)
			if err != nil {
				return SweepGridReport{}, fmt.Errorf("网格点 %s=%s %s=%s 估算未完成: %w", params.XParam, cell(true, xValue), params.YParam, cell(true, yValue), err)
			}
			point, err := sweepGridPointFromResult(index, xIndex, yIndex, xValue, yValue, result)
			if err != nil {
				return SweepGridReport{}, err
			}
			points = append(points, point)
			index++
		}
	}
	return SweepGridReport{
		Headline:               sweepGridHeadline,
		ModelID:                baseline.ModelID,
		ScientificStatus:       core.ScientificStatusUnverified,
		OutputMarking:          core.OutputMarkingSimulated,
		NodeKind:               baseline.NodeKind,
		BaselineName:           params.Scheme.Name,
		BaselineID:             params.Scheme.ID,
		BaselineFrozenIdentity: prefixedSHA256(baseline.FrozenIdentity),
		BaselineSourceSHA256:   prefixedSHA256(params.SourceSHA256),
		XParam:                 params.XParam,
		XMin:                   cell(true, params.XMin),
		XMax:                   cell(true, params.XMax),
		XSteps:                 params.XSteps,
		YParam:                 params.YParam,
		YMin:                   cell(true, params.YMin),
		YMax:                   cell(true, params.YMax),
		YSteps:                 params.YSteps,
		PointCount:             len(points),
		XValues:                formatSweepGridAxis(xValues),
		YValues:                formatSweepGridAxis(yValues),
		Points:                 points,
		Honesty:                defaultReportHonesty(reportHonestyLead + "这些数字不是测量，也不是独立验证参考。缺失保持缺失。每个网格点只改两轴指定参数，并走现有 Run。温度由已发表的开尔文包络换算为摄氏度；任一端缺失则该端保持 missing。"),
		Notes: []string{
			"这是二维参数权衡网格，不是单因素对照，也不是方案差值。",
			"基线方案文件不被改写。每个网格点克隆输入方案，只改两轴指定参数。",
			"光照、地影、发电、功率裕度和地影结论只抄该点 Run 已经发表的量。",
		},
	}, nil
}

func validateSweepGridParams(params SweepGridParams) error {
	if !supportedSweepParam(params.XParam) {
		return &core.InputError{Path: "x-param", Reason: "只能是 " + strings.Join(SweepParamNames, "、")}
	}
	if !supportedSweepParam(params.YParam) {
		return &core.InputError{Path: "y-param", Reason: "只能是 " + strings.Join(SweepParamNames, "、")}
	}
	if params.XParam == params.YParam {
		return &core.InputError{Path: "y-param", Reason: "两轴参数不能同名"}
	}
	if err := validateSweepGridAxis("x", params.XMin, params.XMax, params.XSteps); err != nil {
		return err
	}
	if err := validateSweepGridAxis("y", params.YMin, params.YMax, params.YSteps); err != nil {
		return err
	}
	total := params.XSteps * params.YSteps
	if total > MaxSweepGridPoints {
		return &core.InputError{Path: "x-steps", Reason: fmt.Sprintf("网格点数 %d 超过上限 %d", total, MaxSweepGridPoints)}
	}
	if err := validateSweepGridAxisBound(params.Scheme, params.XParam, params.XMin, "x-min"); err != nil {
		return err
	}
	if err := validateSweepGridAxisBound(params.Scheme, params.XParam, params.XMax, "x-max"); err != nil {
		return err
	}
	if err := validateSweepGridAxisBound(params.Scheme, params.YParam, params.YMin, "y-min"); err != nil {
		return err
	}
	if err := validateSweepGridAxisBound(params.Scheme, params.YParam, params.YMax, "y-max"); err != nil {
		return err
	}
	return nil
}

func validateSweepGridAxis(axis string, min, max float64, steps int) error {
	if !umath.Finite(min) {
		return &core.InputError{Path: axis + "-min", Reason: "必须是有限数"}
	}
	if !umath.Finite(max) {
		return &core.InputError{Path: axis + "-max", Reason: "必须是有限数"}
	}
	if min > max {
		return &core.InputError{Path: axis + "-min", Reason: "必须小于或等于 " + axis + "-max"}
	}
	if steps < MinSweepGridSteps || steps > MaxSweepGridSteps {
		return &core.InputError{Path: axis + "-steps", Reason: fmt.Sprintf("必须在 %d 到 %d 之间", MinSweepGridSteps, MaxSweepGridSteps)}
	}
	return nil
}

func validateSweepGridAxisBound(scheme core.Scheme, param string, value float64, path string) error {
	derived := cloneScheme(scheme)
	if err := applySweepValue(&derived, param, value); err != nil {
		return err
	}
	if err := core.Validate(derived); err != nil {
		var input *core.InputError
		if errors.As(err, &input) {
			return &core.InputError{Path: path, Reason: input.Reason}
		}
		return err
	}
	return nil
}

func sweepGridAxisValues(min, max float64, steps int, axis string) ([]float64, error) {
	if steps < MinSweepGridSteps {
		return nil, &core.InputError{Path: axis + "-steps", Reason: fmt.Sprintf("必须在 %d 到 %d 之间", MinSweepGridSteps, MaxSweepGridSteps)}
	}
	span := max - min
	if !umath.Finite(span) {
		return nil, &core.InputError{Path: axis + "-max", Reason: "与 " + axis + "-min 的差必须是有限数"}
	}
	out := make([]float64, steps)
	denom := float64(steps - 1)
	for i := 0; i < steps; i++ {
		value := min
		if i == steps-1 {
			value = max
		} else if i > 0 {
			value = min + span*float64(i)/denom
		}
		if !umath.Finite(value) {
			return nil, &core.InputError{Path: axis + "-steps", Reason: "采样点不是有限数"}
		}
		out[i] = value
	}
	return out, nil
}

func formatSweepGridAxis(values []float64) []string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = cell(true, value)
	}
	return out
}

func sweepGridPointFromResult(index, xIndex, yIndex int, xValue, yValue float64, result Result) (SweepGridPoint, error) {
	published, err := extractPublishedRunQuantities(result)
	if err != nil {
		return SweepGridPoint{}, err
	}
	tempMin, tempMax := envelopeCelsius(result)
	return SweepGridPoint{
		Index:                         index,
		XIndex:                        xIndex,
		YIndex:                        yIndex,
		XValue:                        cell(true, xValue),
		YValue:                        cell(true, yValue),
		FrozenIdentity:                prefixedSHA256(result.FrozenIdentity),
		IlluminationSunlitFraction:    published.IlluminationSunlitFraction,
		EclipseDurationS:              published.EclipseDurationS,
		ArrayGenerationW:              published.ArrayGenerationW,
		BusLoadW:                      published.BusLoadW,
		PowerMarginW:                  published.PowerMarginW,
		TempMinC:                      tempMin,
		TempMaxC:                      tempMax,
		BodyTemperatureEnvelopeLowK:   published.BodyTemperatureEnvelopeLowK,
		BodyTemperatureEnvelopeHighK:  published.BodyTemperatureEnvelopeHighK,
		ArrayTemperatureEnvelopeLowK:  published.ArrayTemperatureEnvelopeLowK,
		ArrayTemperatureEnvelopeHighK: published.ArrayTemperatureEnvelopeHighK,
		EclipseEnergyVerdict:          published.EclipseVerdict,
	}, nil
}

// FormatSweepGridReport 按格式写出二维网格报告。未知格式拒绝。
func FormatSweepGridReport(report SweepGridReport, format string) (string, error) {
	switch format {
	case ReportFormatMarkdown, "":
		return FormatSweepGridReportMarkdown(report), nil
	case ReportFormatJSON:
		return FormatSweepGridReportJSON(report)
	case ReportFormatCSV:
		return FormatSweepGridReportCSV(report)
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 markdown、json 或 csv"}
	}
}

// FormatSweepGridReportMarkdown 写出简洁的中文工程表。
func FormatSweepGridReportMarkdown(report SweepGridReport) string {
	var b strings.Builder
	b.Grow(1024 + 256*len(report.Points) + len(report.Honesty.Note))
	b.WriteString("# 二维参数权衡网格报告\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", report.Headline)
	writeMarkdownQuotedField(&b, "- 模型: ", report.ModelID)
	writeMarkdownQuotedField(&b, "- 科学状态: ", report.ScientificStatus)
	writeMarkdownQuotedField(&b, "- 输出标记: ", report.OutputMarking)
	writeMarkdownQuotedField(&b, "- 节点地方时: ", report.NodeKind)
	b.WriteString("- 基线方案: `")
	b.WriteString(report.BaselineName)
	b.WriteString("`（`")
	b.WriteString(report.BaselineID)
	b.WriteString("`）\n")
	writeMarkdownQuotedField(&b, "- 基线冻结身份: ", report.BaselineFrozenIdentity)
	writeMarkdownQuotedField(&b, "- 基线源 SHA-256: ", report.BaselineSourceSHA256)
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
		b.WriteString(" | ")
		b.WriteString(point.IlluminationSunlitFraction)
		b.WriteString(" | ")
		b.WriteString(point.EclipseDurationS)
		b.WriteString(" | ")
		b.WriteString(point.ArrayGenerationW)
		b.WriteString(" | ")
		b.WriteString(point.PowerMarginW)
		b.WriteString(" | ")
		b.WriteString(point.TempMinC)
		b.WriteString(" | ")
		b.WriteString(point.TempMaxC)
		b.WriteString(" | ")
		b.WriteString(point.EclipseEnergyVerdict)
		b.WriteString(" |\n")
	}
	b.WriteString("\n")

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
	header := []string{
		"x_param",
		"x_value",
		"y_param",
		"y_value",
		"frozen_identity",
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
	return writeReportCSVRows(header, len(report.Points), func(i int, row []string) {
		point := report.Points[i]
		row[0] = report.XParam
		row[1] = point.XValue
		row[2] = report.YParam
		row[3] = point.YValue
		row[4] = point.FrozenIdentity
		row[5] = point.IlluminationSunlitFraction
		row[6] = point.EclipseDurationS
		row[7] = point.ArrayGenerationW
		row[8] = point.BusLoadW
		row[9] = point.PowerMarginW
		row[10] = point.EclipseEnergyVerdict
		row[11] = point.BodyTemperatureEnvelopeLowK
		row[12] = point.BodyTemperatureEnvelopeHighK
		row[13] = point.ArrayTemperatureEnvelopeLowK
		row[14] = point.ArrayTemperatureEnvelopeHighK
		row[15] = report.Honesty.OutputMarking
		row[16] = report.Honesty.ScientificStatus
		row[17] = report.Honesty.SatReq007
		row[18] = report.Honesty.StageF
	})
}

// FormatSweepGridReportJSON 写出确定性 JSON。字段顺序由结构体决定。
func FormatSweepGridReportJSON(report SweepGridReport) (string, error) {
	return encodeReportJSONCap(report, 48*1024)
}
