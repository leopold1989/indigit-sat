package application

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

const (
	SweepParamAltitudeM           = "altitude_m"
	SweepParamLTANHours           = "ltan_hours"
	SweepParamBatteryCapacityJ    = "battery_capacity_j"
	SweepParamArrayCellEfficiency = "array_cell_efficiency"
	SweepParamSunlitLoadW         = "sunlit_load_w"
	SweepParamEclipseLoadW        = "eclipse_load_w"
	MaxSweepPoints                = 50
	sweepHeadline                 = "indigit-sat sweep"
	celsiusOffsetK                = 273.15
)

// SweepParamNames 是 sat sweep --param 接受的全部参数名，顺序固定。
var SweepParamNames = []string{
	SweepParamAltitudeM,
	SweepParamLTANHours,
	SweepParamBatteryCapacityJ,
	SweepParamArrayCellEfficiency,
	SweepParamSunlitLoadW,
	SweepParamEclipseLoadW,
}

// SweepParams 是一次一维扫频的输入。
// 每个采样点克隆 Scheme，只改 Param 指定的那一项，不改源文件。
type SweepParams struct {
	Scheme       core.Scheme
	SourceSHA256 string
	Param        string
	From         float64
	To           float64
	Step         float64
}

// SweepPoint 是一个采样点上已经由 Run 发表的核心量。
// 格子是六位小数或 missing。开尔文包络只抄已发表值。
// temp_min_c 与 temp_max_c 由已发表的开尔文包络换算为摄氏度。
type SweepPoint struct {
	Index                         int    `json:"index"`
	ParamValue                    string `json:"param_value"`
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

// SweepReport 是一维参数扫频的可存档报告。
// 数值只抄各点 Run 已经发表的结果，不另写求解器。
type SweepReport struct {
	Headline               string        `json:"headline"`
	ModelID                string        `json:"model_id"`
	ScientificStatus       string        `json:"scientific_status"`
	OutputMarking          string        `json:"output_marking"`
	NodeKind               string        `json:"node_kind"`
	BaselineName           string        `json:"baseline_name"`
	BaselineID             string        `json:"baseline_id"`
	BaselineFrozenIdentity string        `json:"baseline_frozen_identity"`
	BaselineSourceSHA256   string        `json:"baseline_source_sha256"`
	Param                  string        `json:"param"`
	From                   string        `json:"from"`
	To                     string        `json:"to"`
	Step                   string        `json:"step"`
	PointCount             int           `json:"point_count"`
	Points                 []SweepPoint  `json:"points"`
	Honesty                ReportHonesty `json:"honesty"`
	Notes                  []string      `json:"notes"`
}

// RunSweep 沿单个参数扫过一份冻结方案。
// 每个采样点都走现有 Run 与内核端口。任一点失败都不返回半份报告。
func RunSweep(params SweepParams) (SweepReport, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return SweepReport{}, err
	}
	return RunSweepWithPorts(params, ports)
}

// RunSweepWithPorts 用调用方给出的内核端口做一维扫频。
// 每个采样点先校验，再走与 RunWithPorts 相同的估算路径。任一点失败都不返回半份报告。
func RunSweepWithPorts(params SweepParams, ports Ports) (SweepReport, error) {
	if err := requireSourceSHA256(params.SourceSHA256); err != nil {
		return SweepReport{}, err
	}
	if err := requirePorts(ports); err != nil {
		return SweepReport{}, err
	}
	if err := validateSweepParams(params); err != nil {
		return SweepReport{}, err
	}
	if err := core.Validate(params.Scheme); err != nil {
		return SweepReport{}, err
	}
	baseline, err := RunWithPorts(params.Scheme, params.SourceSHA256, ports)
	if err != nil {
		return SweepReport{}, err
	}
	values, err := sweepGrid(params.From, params.To, params.Step)
	if err != nil {
		return SweepReport{}, err
	}
	points := make([]SweepPoint, 0, len(values))
	for i, value := range values {
		derived := cloneScheme(params.Scheme)
		if err := applySweepValue(&derived, params.Param, value); err != nil {
			return SweepReport{}, err
		}
		if err := core.Validate(derived); err != nil {
			return SweepReport{}, fmt.Errorf("采样点 %s=%s 未通过方案校验: %w", params.Param, cell(true, value), err)
		}
		hash, err := CanonicalSource(derived)
		if err != nil {
			return SweepReport{}, err
		}
		result, err := runAccepted(derived, hash, ports)
		if err != nil {
			return SweepReport{}, fmt.Errorf("采样点 %s=%s 估算未完成: %w", params.Param, cell(true, value), err)
		}
		point, err := sweepPointFromResult(i, value, result)
		if err != nil {
			return SweepReport{}, err
		}
		points = append(points, point)
	}
	return SweepReport{
		Headline:               sweepHeadline,
		ModelID:                baseline.ModelID,
		ScientificStatus:       core.ScientificStatusUnverified,
		OutputMarking:          core.OutputMarkingSimulated,
		NodeKind:               baseline.NodeKind,
		BaselineName:           params.Scheme.Name,
		BaselineID:             params.Scheme.ID,
		BaselineFrozenIdentity: prefixedSHA256(baseline.FrozenIdentity),
		BaselineSourceSHA256:   prefixedSHA256(params.SourceSHA256),
		Param:                  params.Param,
		From:                   cell(true, params.From),
		To:                     cell(true, params.To),
		Step:                   cell(true, params.Step),
		PointCount:             len(points),
		Points:                 points,
		Honesty:                defaultReportHonesty("计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些数字不是测量，也不是独立验证参考。缺失保持缺失。每个采样点只改指定参数，并走现有 Run。温度由已发表的开尔文包络换算为摄氏度；任一端缺失则该端保持 missing。"),
		Notes: []string{
			"这是一维参数扫频，不是单因素对照，也不是方案差值。",
			"基线方案文件不被改写。每个采样点克隆输入方案，只改指定参数。",
			"光照、地影、发电、功率裕度和地影结论只抄该点 Run 已经发表的量。",
		},
	}, nil
}

func validateSweepParams(params SweepParams) error {
	if !supportedSweepParam(params.Param) {
		return &core.InputError{Path: "param", Reason: "只能是 " + strings.Join(SweepParamNames, "、")}
	}
	if !umath.Finite(params.From) {
		return &core.InputError{Path: "from", Reason: "必须是有限数"}
	}
	if !umath.Finite(params.To) {
		return &core.InputError{Path: "to", Reason: "必须是有限数"}
	}
	if !umath.Finite(params.Step) {
		return &core.InputError{Path: "step", Reason: "必须是有限数"}
	}
	if params.Step <= 0 {
		return &core.InputError{Path: "step", Reason: "必须大于 0"}
	}
	if params.From > params.To {
		return &core.InputError{Path: "from", Reason: "必须小于或等于 to"}
	}
	return nil
}

func sweepGrid(from, to, step float64) ([]float64, error) {
	span := to - from
	if !umath.Finite(span) {
		return nil, &core.InputError{Path: "to", Reason: "与 from 的差必须是有限数"}
	}
	steps := math.Floor(span/step + 1e-12)
	if !umath.Finite(steps) || steps < 0 {
		return nil, &core.InputError{Path: "step", Reason: "无法由 from、to 和 step 得到采样点"}
	}
	n := int(steps) + 1
	if n > MaxSweepPoints {
		return nil, &core.InputError{Path: "step", Reason: fmt.Sprintf("采样点数 %d 超过上限 %d", n, MaxSweepPoints)}
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		value := from + float64(i)*step
		if i == n-1 && math.Abs(value-to) <= 1e-9*math.Max(1, math.Abs(to)) {
			value = to
		}
		if !umath.Finite(value) {
			return nil, &core.InputError{Path: "step", Reason: "采样点不是有限数"}
		}
		out[i] = value
	}
	return out, nil
}

func supportedSweepParam(param string) bool {
	for _, name := range SweepParamNames {
		if param == name {
			return true
		}
	}
	return false
}

func applySweepValue(s *core.Scheme, param string, value float64) error {
	if !umath.Finite(value) {
		return &core.InputError{Path: param, Reason: "必须是有限数"}
	}
	switch param {
	case SweepParamAltitudeM:
		s.Orbit.AltitudeM.Value = value
		return nil
	case SweepParamLTANHours:
		s.Orbit.NodalLocalTimeH.Value = value
		return nil
	case SweepParamBatteryCapacityJ:
		s.Assumptions.Battery.EnergyCapacityJ.Value = value
		return nil
	case SweepParamArrayCellEfficiency:
		if len(s.SolarArrays) == 0 {
			return &core.InputError{Path: "solar_arrays", Reason: "没有发电表面，不能改共同电池效率"}
		}
		for i := range s.SolarArrays {
			s.SolarArrays[i].CellEfficiency = value
		}
		return nil
	case SweepParamSunlitLoadW:
		s.Assumptions.SunlitLoadW.Value = value
		return nil
	case SweepParamEclipseLoadW:
		s.Assumptions.EclipseLoadW.Value = value
		return nil
	default:
		return &core.InputError{Path: "param", Reason: "只能是 " + strings.Join(SweepParamNames, "、")}
	}
}

func sweepPointFromResult(index int, paramValue float64, result Result) (SweepPoint, error) {
	published, err := extractPublishedRunQuantities(result)
	if err != nil {
		return SweepPoint{}, err
	}
	tempMin, tempMax := envelopeCelsius(result)
	return SweepPoint{
		Index:                         index,
		ParamValue:                    cell(true, paramValue),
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

// envelopeCelsius 把已发表的开尔文包络换成摄氏度。
// 任一低值缺失时 temp_min_c 保持 missing；任一高值缺失时 temp_max_c 保持 missing。
func envelopeCelsius(result Result) (string, string) {
	var lows [3]string
	var highs [3]string
	lows[0] = ledger.NameBodyTemperatureLow
	lows[1] = ledger.NameArrayTemperatureLow
	highs[0] = ledger.NameBodyTemperatureHigh
	highs[1] = ledger.NameArrayTemperatureHigh
	n := 2
	if hasMarked(result.Values, ledger.NameRadiatorTemperatureLow) || hasMarked(result.Values, ledger.NameRadiatorTemperatureHigh) {
		lows[2] = ledger.NameRadiatorTemperatureLow
		highs[2] = ledger.NameRadiatorTemperatureHigh
		n = 3
	}
	return boundCelsius(result.Values, lows[:n], true), boundCelsius(result.Values, highs[:n], false)
}

func hasMarked(rows []Marked, name string) bool {
	for _, row := range rows {
		if row.Name == name {
			return true
		}
	}
	return false
}

func boundCelsius(rows []Marked, names []string, takeMin bool) string {
	var chosen float64
	seen := false
	for _, name := range names {
		value, present, found := sweepMarkedValue(rows, name)
		if !found || !present {
			return reportMissing
		}
		celsius := value - celsiusOffsetK
		if !umath.Finite(celsius) {
			return reportMissing
		}
		if !seen {
			chosen = celsius
			seen = true
			continue
		}
		if takeMin && celsius < chosen {
			chosen = celsius
		}
		if !takeMin && celsius > chosen {
			chosen = celsius
		}
	}
	if !seen {
		return reportMissing
	}
	return cell(true, chosen)
}

func sweepMarkedValue(rows []Marked, name string) (float64, bool, bool) {
	for _, row := range rows {
		if row.Name == name {
			return row.Value, row.Present, true
		}
	}
	return 0, false, false
}

// FormatSweepReport 按格式写出扫频报告。未知格式拒绝。
func FormatSweepReport(report SweepReport, format string) (string, error) {
	switch format {
	case ReportFormatMarkdown, "":
		return FormatSweepReportMarkdown(report), nil
	case ReportFormatJSON:
		return FormatSweepReportJSON(report)
	case ReportFormatCSV:
		return FormatSweepReportCSV(report)
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 markdown、json 或 csv"}
	}
}

// FormatSweepReportMarkdown 写出简洁的中文工程表。
func FormatSweepReportMarkdown(report SweepReport) string {
	var b strings.Builder
	b.Grow(768 + 192*len(report.Points) + len(report.Honesty.Note))
	b.WriteString("# 参数扫频报告\n\n")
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
	writeNotesMarkdown(&b, "扫频说明", report.Notes)
	return b.String()
}

// FormatSweepReportCSV 用标准库 encoding/csv 写出扫频表。
// 每一行都带诚实列，缺值保持 missing。
func FormatSweepReportCSV(report SweepReport) (string, error) {
	header := []string{
		"param_name",
		"param_value",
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
		row[0] = report.Param
		row[1] = point.ParamValue
		row[2] = point.FrozenIdentity
		row[3] = point.IlluminationSunlitFraction
		row[4] = point.EclipseDurationS
		row[5] = point.ArrayGenerationW
		row[6] = point.BusLoadW
		row[7] = point.PowerMarginW
		row[8] = point.EclipseEnergyVerdict
		row[9] = point.BodyTemperatureEnvelopeLowK
		row[10] = point.BodyTemperatureEnvelopeHighK
		row[11] = point.ArrayTemperatureEnvelopeLowK
		row[12] = point.ArrayTemperatureEnvelopeHighK
		row[13] = report.Honesty.OutputMarking
		row[14] = report.Honesty.ScientificStatus
		row[15] = report.Honesty.SatReq007
		row[16] = report.Honesty.StageF
	})
}

// FormatSweepReportJSON 写出确定性 JSON。字段顺序由结构体决定。
func FormatSweepReportJSON(report SweepReport) (string, error) {
	return encodeReportJSONCap(report, 20*1024)
}
