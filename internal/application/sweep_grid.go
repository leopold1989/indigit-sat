package application

import (
	"github.com/leopold1989/indigit-sat/internal/core"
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
	Limits       SweepLimits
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
	Index  int    `json:"index"`
	XIndex int    `json:"x_index"`
	YIndex int    `json:"y_index"`
	XValue string `json:"x_value"`
	YValue string `json:"y_value"`
	sweepPublishedMetrics
}

// SweepGridReport 是二维参数权衡网格的可存档报告。
// 数值只抄各点 Run 已经发表的结果，不另写求解器。
type SweepGridReport struct {
	Screening              *SweepScreening  `json:"screening,omitempty"`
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
	screening, err := params.Limits.start()
	if err != nil {
		return SweepGridReport{}, err
	}
	baseline, err := beginSweepBaseline(params.Scheme, params.SourceSHA256, ports, func() error {
		return validateSweepGridParams(params)
	})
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
			label := params.XParam + "=" + cell(true, xValue) + " " + params.YParam + "=" + cell(true, yValue)
			result, err := runDerivedSweepPoint(params.Scheme, ports, func(derived *core.Scheme) error {
				if err := applySweepValue(derived, params.XParam, xValue); err != nil {
					return err
				}
				return applySweepValue(derived, params.YParam, yValue)
			}, "网格点 "+label+" 未通过方案校验", "网格点 "+label+" 估算未完成")
			if err != nil {
				return SweepGridReport{}, err
			}
			point, err := sweepGridPointFromResult(index, xIndex, yIndex, xValue, yValue, result)
			if err != nil {
				return SweepGridReport{}, err
			}
			if err := screening.assess(&point.sweepPublishedMetrics); err != nil {
				return SweepGridReport{}, err
			}
			points = append(points, point)
			index++
		}
	}
	return SweepGridReport{
		Screening:              screening,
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
