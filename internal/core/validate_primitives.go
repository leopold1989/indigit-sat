package core

import (
	"strings"
	"unicode"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

var faceOrder = []string{"+X", "-X", "+Y", "-Y", "+Z", "-Z"}

func validateNodalLocalTimeH(base string, n NodalLocalTime, nodeKindReason string) error {
	if n.Unit != "h" {
		return reject(base+".unit", "必须是 h")
	}
	if err := requireSource(base+".source", n.Source); err != nil {
		return err
	}
	if n.NodeKind != NodeKindLTAN {
		return reject(base+".node_kind", nodeKindReason)
	}
	if strings.TrimSpace(n.Note) == "" {
		return reject(base+".note", "不能为空")
	}
	if !umath.Finite(n.Value) || n.Value < 0 || n.Value >= 24 {
		return reject(base+".value", "必须在 [0, 24) 小时")
	}
	return nil
}

func uniqueName(names *[]string, path, name string) error {
	if strings.TrimSpace(name) == "" {
		return reject(path, "不能为空")
	}
	for _, existing := range *names {
		if existing == name {
			return reject(path, "名称与已有表面重复: "+name)
		}
	}
	*names = append(*names, name)
	return nil
}

func quantity(path string, q Quantity, unit string) error {
	if q.Unit != unit {
		return reject(path+".unit", "必须是 "+unit)
	}
	if !umath.Finite(q.Value) {
		return reject(path+".value", "必须是有限数")
	}
	return requireSource(path+".source", q.Source)
}

func requireSource(path, source string) error {
	switch source {
	case SourceOfficialSpec, SourceMeasured, SourceCalibrated, SourceEstimated, SourceAssumed:
		return nil
	default:
		return reject(path, "来源必须是 official_spec、measured、calibrated、estimated 或 assumed")
	}
}

func requireToken(path, value string) error {
	if value == "" || strings.TrimSpace(value) != value {
		return reject(path, "不能为空，也不能带首尾空白")
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return reject(path, "不能含有控制字符")
		}
	}
	return nil
}

func unitInterval(path string, v float64) error {
	if !umath.Finite(v) || v < 0 || v > 1 {
		return reject(path, "必须在 [0, 1]")
	}
	return nil
}

func iamB0(v float64) error {
	if !umath.Finite(v) || v < 0 || v > IamB0Max {
		return reject("assumptions.iam_b0", "必须在 [0, 5]。0 表示不再乘入射角修正")
	}
	return nil
}

func lineLossFraction(v float64) error {
	if !umath.Finite(v) || v < 0 || v >= 1 {
		return reject("assumptions.line_loss_fraction", "必须在 [0, 1)。0 表示不另计线损")
	}
	return nil
}

func eolDegradation(v float64) error {
	if !umath.Finite(v) || v < 0 || v >= 1 {
		return reject("assumptions.eol_degradation", "必须在 [0, 1)。0 表示仍用寿初电池效率")
	}
	return nil
}

func designMarginFraction(v float64) error {
	if !umath.Finite(v) || v < 0 || v >= 1 {
		return reject("assumptions.design_margin_fraction", "必须在 [0, 1)。0 表示不另计设计裕度")
	}
	return nil
}

func bodyRadiatorConductance(v float64) error {
	if !umath.Finite(v) || v < 0 || v > BodyRadiatorConductanceMaxWPerK {
		return reject("assumptions.body_radiator_conductance_w_per_k", "必须在 [0, 20]，单位 W/K。0 表示散热面仍留在本体节点")
	}
	return nil
}

func arrayBodyConductance(v float64) error {
	if !umath.Finite(v) || v < 0 || v > ArrayBodyConductanceMaxWPerK {
		return reject("assumptions.array_body_conductance_w_per_k", "必须在 [0, 20]，单位 W/K。0 表示帆板节点仍不与本体交换热量")
	}
	return nil
}

func efficiencyTemperatureCoeff(path string, v float64) error {
	if !umath.Finite(v) || v < EfficiencyTemperatureCoeffMinPerK || v > EfficiencyTemperatureCoeffMaxPerK {
		return reject(path, "必须在 [-0.006, 0]，单位 1/K。0 是常效率路径")
	}
	return nil
}

func openUnitInterval(path string, v float64) error {
	if !umath.Finite(v) || v <= 0 || v > 1 {
		return reject(path, "必须在 (0, 1]")
	}
	return nil
}

func positiveFinite(v float64) bool { return umath.Finite(v) && v > 0 }

func indexPath(prefix string, i int) string {
	return prefix + "[" + itoa(i) + "]"
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [16]byte
	n := len(b)
	for i > 0 {
		n--
		b[n] = byte('0' + i%10)
		i /= 10
	}
	return string(b[n:])
}
