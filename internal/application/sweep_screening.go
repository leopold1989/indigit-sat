package application

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// SweepLimits 仅筛选已发表的采样点。nil 表示不检查该项，零是有效阈值。
type SweepLimits struct {
	MinPowerMarginW *float64 `json:"min_power_margin_w,omitempty"`
	MinTempC        *float64 `json:"min_temp_c,omitempty"`
	MaxTempC        *float64 `json:"max_temp_c,omitempty"`
}

type SweepConstraint struct {
	Metric    string  `json:"metric"`
	Operator  string  `json:"operator"`
	Threshold float64 `json:"threshold"`
	Unit      string  `json:"unit"`
}

type SweepScreening struct {
	Constraints []SweepConstraint `json:"constraints"`
	Pass        int               `json:"pass"`
	Fail        int               `json:"fail"`
	Unknown     int               `json:"unknown"`
}

type SweepCheck struct {
	Metric string `json:"metric"`
	Status string `json:"status"`
}

type SweepVerdict struct {
	Status string       `json:"status"`
	Checks []SweepCheck `json:"checks"`
}

const (
	screenPass    = "pass"
	screenFail    = "fail"
	screenUnknown = "unknown"
)

func (limits SweepLimits) start() (*SweepScreening, error) {
	var result SweepScreening
	for _, spec := range []struct {
		value                  *float64
		flag, metric, op, unit string
	}{
		{limits.MinPowerMarginW, "min-power-margin-w", "power_margin_w", ">=", "W"},
		{limits.MinTempC, "min-temp-c", "temp_min_c", ">=", "°C"},
		{limits.MaxTempC, "max-temp-c", "temp_max_c", "<=", "°C"},
	} {
		if spec.value == nil {
			continue
		}
		if err := requireFiniteInput(spec.flag, *spec.value); err != nil {
			return nil, err
		}
		result.Constraints = append(result.Constraints, SweepConstraint{spec.metric, spec.op, *spec.value, spec.unit})
	}
	if len(result.Constraints) == 0 {
		return nil, nil
	}
	if limits.MinTempC != nil && limits.MaxTempC != nil && *limits.MinTempC > *limits.MaxTempC {
		return nil, &core.InputError{Path: "min-temp-c", Reason: "不得高于 max-temp-c"}
	}
	return &result, nil
}

// 判定使用报告的六位小数文本，保证临界点能从导出值复查。
// 任意确定的违反优先于其他约束的缺失。未指定约束的量不参与判定。
func (s *SweepScreening) assess(point *sweepPublishedMetrics) error {
	if s == nil {
		return nil
	}
	verdict := &SweepVerdict{Status: screenPass}
	for _, constraint := range s.Constraints {
		var raw string
		switch constraint.Metric {
		case "power_margin_w":
			raw = point.PowerMarginW
		case "temp_min_c":
			raw = point.TempMinC
		case "temp_max_c":
			raw = point.TempMaxC
		default:
			return fmt.Errorf("未知筛选指标 %q", constraint.Metric)
		}
		status := screenPass
		if raw == reportMissing {
			status = screenUnknown
			if verdict.Status == screenPass {
				verdict.Status = screenUnknown
			}
		} else {
			value, err := strconv.ParseFloat(raw, 64)
			if err != nil || !umath.Finite(value) {
				return fmt.Errorf("筛选指标 %s 无效: %q", constraint.Metric, raw)
			}
			if (constraint.Operator == ">=" && value < constraint.Threshold) || (constraint.Operator == "<=" && value > constraint.Threshold) {
				status = screenFail
				verdict.Status = screenFail
			}
		}
		verdict.Checks = append(verdict.Checks, SweepCheck{constraint.Metric, status})
	}
	switch verdict.Status {
	case screenPass:
		s.Pass++
	case screenFail:
		s.Fail++
	case screenUnknown:
		s.Unknown++
	}
	point.Screening = verdict
	return nil
}

// compare-report 允许导入扫频 JSON。只复查已发表数值与条件的一致性，不重跑方案。
func validateSweepScreening(report SweepReport) error {
	s := report.Screening
	if s == nil {
		for _, p := range report.Points {
			if p.Screening != nil {
				return sweepFieldError("screening", "缺少筛选条件")
			}
		}
		return nil
	}
	var limits SweepLimits
	for _, c := range s.Constraints {
		switch c.Metric {
		case "power_margin_w":
			limits.MinPowerMarginW = &c.Threshold
		case "temp_min_c":
			limits.MinTempC = &c.Threshold
		case "temp_max_c":
			limits.MaxTempC = &c.Threshold
		}
	}
	expected, err := limits.start()
	if err != nil || expected == nil || !slices.Equal(expected.Constraints, s.Constraints) {
		return sweepFieldError("screening.constraints", "条件、单位或顺序无效")
	}
	for _, p := range report.Points {
		actual := p.Screening
		if err := expected.assess(&p.sweepPublishedMetrics); err != nil || actual == nil || actual.Status != p.Screening.Status || !slices.Equal(actual.Checks, p.Screening.Checks) {
			return sweepFieldError(fmt.Sprintf("points[%d].screening", p.Index), "判定与已发表指标不一致")
		}
	}
	if expected.Pass != s.Pass || expected.Fail != s.Fail || expected.Unknown != s.Unknown {
		return sweepFieldError("screening", "分类计数与点集不一致")
	}
	return nil
}
