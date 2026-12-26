package application

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func indexedPaths(format string, n int) []string {
	paths := make([]string, n)
	for i := range paths {
		paths[i] = fmt.Sprintf(format, i)
	}
	slices.Sort(paths)
	return paths
}

func arrayWidthPaths(n int) []string {
	return indexedPaths("solar_arrays[%d].width_m", n)
}

func arrayCellEfficiencyPaths(n int) []string {
	return indexedPaths("solar_arrays[%d].cell_efficiency", n)
}

func arrayEfficiencyTemperatureCoeffPaths(n int) []string {
	return indexedPaths("solar_arrays[%d].efficiency_temperature_coeff_per_k", n)
}

func arrayPackingFactorPaths(n int) []string {
	return indexedPaths("solar_arrays[%d].packing_factor", n)
}

func arraySolarAbsorptancePaths(n int) []string {
	return indexedPaths("solar_arrays[%d].solar_absorptance", n)
}

func arraySubstrateSolarAbsorptancePaths(n int) []string {
	return indexedPaths("solar_arrays[%d].substrate_solar_absorptance", n)
}

func arrayIREmissivityPaths(n int) []string {
	return indexedPaths("solar_arrays[%d].ir_emissivity", n)
}

// soleArrayField 确认 other 只改各翼共同的一个数值，其余几何和光学保持初态。
// 错误句与原先按因素手写的句子相同。
func soleArrayField(base, other core.Scheme, noun string, pick func(core.SolarArray) float64, assign func(*core.SolarArray, float64), extra func(float64) error) error {
	if len(base.SolarArrays) == 0 || len(other.SolarArrays) == 0 {
		return fmt.Errorf("没有发电表面，不能只改%s", noun)
	}
	if len(base.SolarArrays) != len(other.SolarArrays) {
		return fmt.Errorf("发电表面数量不一致，不能只改共同%s", noun)
	}
	baseValue := pick(base.SolarArrays[0])
	otherValue := pick(other.SolarArrays[0])
	if extra != nil {
		if err := extra(otherValue); err != nil {
			return err
		}
	}
	sawChange := false
	sawSame := false
	for i := range base.SolarArrays {
		left := base.SolarArrays[i]
		right := other.SolarArrays[i]
		if pick(left) != baseValue || pick(right) != otherValue {
			return fmt.Errorf("两翼%s不相同，不能改成两个独立数值", noun)
		}
		if pick(left) == pick(right) {
			sawSame = true
		} else {
			sawChange = true
		}
		assign(&right, pick(left))
		if left != right {
			return fmt.Errorf("除发电表面的共同%s外还有几何或光学差异，不能只改%s", noun, noun)
		}
	}
	if !sawChange {
		return fmt.Errorf("%s没有变化", noun)
	}
	if sawSame {
		return fmt.Errorf("各翼%s必须一起改变，不能只改其中一翼", noun)
	}
	return nil
}

func arrayCellEfficiencyFactor(base, other core.Scheme) error {
	return soleArrayField(base, other, "电池效率", func(a core.SolarArray) float64 { return a.CellEfficiency }, func(a *core.SolarArray, v float64) { a.CellEfficiency = v }, nil)
}

func arrayEfficiencyTemperatureCoeffFactor(base, other core.Scheme) error {
	return soleArrayField(base, other, "效率温度系数", func(a core.SolarArray) float64 { return a.EfficiencyTemperatureCoeffPerK }, func(a *core.SolarArray, v float64) { a.EfficiencyTemperatureCoeffPerK = v }, nil)
}

func arrayPackingFactorFactor(base, other core.Scheme) error {
	return soleArrayField(base, other, "装填因子", func(a core.SolarArray) float64 { return a.PackingFactor }, func(a *core.SolarArray, v float64) { a.PackingFactor = v }, nil)
}

func arraySolarAbsorptanceFactor(base, other core.Scheme) error {
	return soleArrayField(base, other, "太阳吸收率", func(a core.SolarArray) float64 { return a.SolarAbsorptance }, func(a *core.SolarArray, v float64) { a.SolarAbsorptance = v }, nil)
}

func arraySubstrateSolarAbsorptanceFactor(base, other core.Scheme) error {
	return soleArrayField(base, other, "基板太阳吸收率", func(a core.SolarArray) float64 { return a.SubstrateSolarAbsorptance }, func(a *core.SolarArray, v float64) { a.SubstrateSolarAbsorptance = v }, nil)
}

func arrayIREmissivityFactor(base, other core.Scheme) error {
	return soleArrayField(base, other, "红外发射率", func(a core.SolarArray) float64 { return a.IREmissivity }, func(a *core.SolarArray, v float64) { a.IREmissivity = v }, func(v float64) error {
		if v < 0 || v > 1 {
			return fmt.Errorf("帆板红外发射率必须在 [0, 1]")
		}
		return nil
	})
}

func scalarChanged(left, right float64, valid func(float64) bool, invalid, same string) error {
	if math.IsNaN(right) || math.IsInf(right, 0) || !valid(right) {
		return errors.New(invalid)
	}
	if left == right {
		return errors.New(same)
	}
	return nil
}

func iamFactor(base, other core.Scheme) error {
	return scalarChanged(base.Assumptions.IamB0, other.Assumptions.IamB0, func(v float64) bool {
		return v >= 0 && v <= core.IamB0Max
	}, "入射角修正系数必须在 [0, 5]", "入射角修正系数没有变化")
}

func eolFactor(base, other core.Scheme) error {
	return scalarChanged(base.Assumptions.EOLDegradation, other.Assumptions.EOLDegradation, func(v float64) bool {
		return v >= 0 && v < 1
	}, "寿命末期退化分数必须在 [0, 1)", "寿命末期退化分数没有变化")
}

func lineLossFactor(base, other core.Scheme) error {
	return scalarChanged(base.Assumptions.LineLossFraction, other.Assumptions.LineLossFraction, func(v float64) bool {
		return v >= 0 && v < 1
	}, "线损分数必须在 [0, 1)", "线损分数没有变化")
}

func designMarginFactor(base, other core.Scheme) error {
	return scalarChanged(base.Assumptions.DesignMarginFraction, other.Assumptions.DesignMarginFraction, func(v float64) bool {
		return v >= 0 && v < 1
	}, "设计裕度分数必须在 [0, 1)", "设计裕度分数没有变化")
}

func bodyRadiatorConductanceFactor(base, other core.Scheme) error {
	return scalarChanged(base.Assumptions.BodyRadiatorConductanceWPerK, other.Assumptions.BodyRadiatorConductanceWPerK, func(v float64) bool {
		return v >= 0 && v <= core.BodyRadiatorConductanceMaxWPerK
	}, "本体到散热面导热必须在 [0, 20]，单位 W/K", "本体到散热面导热没有变化")
}

func arrayBodyConductanceFactor(base, other core.Scheme) error {
	return scalarChanged(base.Assumptions.ArrayBodyConductanceWPerK, other.Assumptions.ArrayBodyConductanceWPerK, func(v float64) bool {
		return v >= 0 && v <= core.ArrayBodyConductanceMaxWPerK
	}, "帆板到本体导热必须在 [0, 20]，单位 W/K", "帆板到本体导热没有变化")
}
