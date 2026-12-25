package application

import (
	"fmt"
	"math"
	"slices"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// arraySolarAbsorptanceMoved 要求发电、功率裕度或温度包络某一端出现可读差，才发表这一单因素。
// 可读是指 array_generation_w 或 power_margin_w 的绝对差至少 1 W，或温度包络某一端的绝对差至少 1 K。
// 差值为 0 的发电、功率裕度、温度端和地影焦耳列入 unchanged_quantities。
// 日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
func arraySolarAbsorptanceMoved(cmp Comparison) error {
	readable := false
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok {
			return fmt.Errorf("缺少 %s", name)
		}
		if (name == "array_generation_w" || name == "power_margin_w") && math.Abs(diff) >= readableWatt {
			readable = true
		}
		if err := declinationListing(name, diff, cmp.UnchangedQuantities); err != nil {
			return err
		}
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "帆板太阳吸收率"); err != nil {
		return err
	}
	movedTemp, err := temperatureContribution(cmp, ledger.ArrayTemperatureNames())
	if err != nil {
		return err
	}
	if movedTemp {
		readable = true
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok {
			return fmt.Errorf("缺少 %s", name)
		}
		if err := declinationListing(name, diff, cmp.UnchangedQuantities); err != nil {
			return err
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	if !readable {
		return fmt.Errorf("帆板太阳吸收率没有让发电、功率裕度或温度包络出现可读差值")
	}
	return nil
}

// arraySubstrateSolarAbsorptanceMoved 要求温度包络两端都出现至少 1 K 的差，才发表这一单因素。
// 瓦特量若同时移动，绝对差也至少要 1 W；差值为 0 的发电、功率裕度和地影焦耳列入 unchanged_quantities。
// 日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
func arraySubstrateSolarAbsorptanceMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.ArrayTemperatureNames(), "基板太阳吸收率"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "基板太阳吸收率"); err != nil {
		return err
	}
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok {
			return fmt.Errorf("缺少 %s", name)
		}
		if err := declinationListing(name, diff, cmp.UnchangedQuantities); err != nil {
			return err
		}
		if diff != 0 && math.Abs(diff) < readableWatt {
			return fmt.Errorf("基板太阳吸收率让 %s 出现了不到 1 W 的差值", name)
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok {
			return fmt.Errorf("缺少 %s", name)
		}
		if err := declinationListing(name, diff, cmp.UnchangedQuantities); err != nil {
			return err
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// arrayIREmissivityMoved 要求温度包络两端都出现至少 1 K 的差，才发表这一单因素。
// 发电、功率裕度和地影焦耳差值为 0 时列入 unchanged_quantities。
// 日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
func arrayIREmissivityMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.ArrayTemperatureNames(), "帆板红外发射率"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "帆板红外发射率"); err != nil {
		return err
	}
	return opticalPowerStays(cmp)
}

func bodySolarAbsorptancePaths(n int) []string {
	return bodyFacePaths(n, "solar_absorptance")
}

func bodyIREmissivityPaths(n int) []string {
	return bodyFacePaths(n, "ir_emissivity")
}

func bodyFacePaths(n int, field string) []string {
	return indexedPaths("body.faces[%d]."+field, n)
}

// bodySolarAbsorptanceMoved 要求温度包络的低值或高值出现至少 1 K 的差，才发表这一单因素。
// 差值为 0 的温度端列入 unchanged_quantities。发电、功率裕度和地影焦耳必须保持不变。
func bodySolarAbsorptanceMoved(cmp Comparison) error {
	if err := requireEitherEndMoved(cmp, ledger.BodyTemperatureNames(), "本体太阳吸收率"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "本体太阳吸收率"); err != nil {
		return err
	}
	return opticalPowerStays(cmp)
}

// bodyIREmissivityMoved 要求本体节点温度包络两端都出现至少 1 K 的差，才发表这一单因素。
func bodyIREmissivityMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.BodyTemperatureNames(), "本体红外发射率"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "本体红外发射率"); err != nil {
		return err
	}
	return opticalPowerStays(cmp)
}

// opticalPowerStays 要求发电、功率裕度和地影焦耳差值为 0，并已列入不变的量。
// 日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
func opticalPowerStays(cmp Comparison) error {
	if err := requireZeroListed(cmp, opticalStayNames, "这一光学值"); err != nil {
		return err
	}
	return forbidListed(cmp, orbitContextNames)
}

func bodySolarAbsorptanceFactor(base, other core.Scheme) error {
	return bodyFaceOpticalFactor(base, other, func(face core.BodyFace) float64 { return face.SolarAbsorptance }, func(face *core.BodyFace, value float64) { face.SolarAbsorptance = value }, "太阳吸收率")
}

func bodyIREmissivityFactor(base, other core.Scheme) error {
	return bodyFaceOpticalFactor(base, other, func(face core.BodyFace) float64 { return face.IREmissivity }, func(face *core.BodyFace, value float64) { face.IREmissivity = value }, "红外发射率")
}

// bodyFaceOpticalFactor 确认 other 只提供六个本体面的同一个新光学值。
// 遮挡面的数值也一起改，使共享值保持一个数；热账仍跳过遮挡面。
func bodyFaceOpticalFactor(base, other core.Scheme, pick func(core.BodyFace) float64, assign func(*core.BodyFace, float64), label string) error {
	if len(base.Body.Faces) == 0 || len(other.Body.Faces) == 0 {
		return fmt.Errorf("没有本体面，不能只改%s", label)
	}
	if len(base.Body.Faces) != len(other.Body.Faces) {
		return fmt.Errorf("本体面数量不一致，不能只改共同%s", label)
	}
	baseValue := pick(base.Body.Faces[0])
	otherValue := pick(other.Body.Faces[0])
	if otherValue < 0 || otherValue > 1 {
		return fmt.Errorf("本体面%s必须在 [0, 1]", label)
	}
	sawChange := false
	sawSame := false
	for i := range base.Body.Faces {
		left := base.Body.Faces[i]
		right := other.Body.Faces[i]
		if pick(left) != baseValue || pick(right) != otherValue {
			return fmt.Errorf("各本体面%s不相同，不能改成多个独立数值", label)
		}
		if pick(left) == pick(right) {
			sawSame = true
		} else {
			sawChange = true
		}
		assign(&right, pick(left))
		if left != right {
			return fmt.Errorf("除本体面的共同%s外还有几何或光学差异，不能只改%s", label, label)
		}
	}
	if !sawChange {
		return fmt.Errorf("本体面%s没有变化", label)
	}
	if sawSame {
		return fmt.Errorf("各本体面%s必须一起改变，不能只改其中一面", label)
	}
	return nil
}
