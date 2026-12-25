package application

import (
	"fmt"
	"math"
	"slices"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// sunlitLoadFactor 确认 other 只提供新的日照区间负载数值。
// 单位和来源类别必须与初态相同。说明文字不参与分类。
func sunlitLoadFactor(base, other core.Scheme) error {
	return loadValueChanged(base.Assumptions.SunlitLoadW.Unit, base.Assumptions.SunlitLoadW.Source, base.Assumptions.SunlitLoadW.Value, other.Assumptions.SunlitLoadW.Unit, other.Assumptions.SunlitLoadW.Source, other.Assumptions.SunlitLoadW.Value, "日照负载单位不一致，不能只改数值", "日照负载的来源类别不一致，不能只改数值", "日照区间负载没有变化")
}

// sunlitLoadMarginMoved 要求功率裕度出现至少 1 W 的绝对差。
// 发电不得移动。地影负载抽取和地影能量余量必须差值为 0，并已列入 unchanged_quantities。
// 温度包络差值为 0 时必须列入不变的量；有差值时留在对照表。
// 没有列入候选的差值为 0 的量不得被改写成不变。
func sunlitLoadMarginMoved(cmp Comparison) error {
	diff, ok := quantityDiff("power_margin_w", cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
	if !ok || math.Abs(diff) < readableWatt {
		return fmt.Errorf("日照负载没有让 power_margin_w 出现可读差值")
	}
	if slices.Contains(cmp.UnchangedQuantities, "power_margin_w") {
		return fmt.Errorf("power_margin_w 有差值，却被写成不变")
	}
	if err := requireZeroListed(cmp, []string{"array_generation_w", "generated_power_w", "eclipse_load_energy_j", "eclipse_energy_margin_j"}, "日照负载"); err != nil {
		return err
	}
	if err := accountEnds(cmp, ledger.BodyTemperatureNames()); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "日照负载"); err != nil {
		return err
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "sunlit_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// eclipseLoadFactor 确认 other 只提供新的地影区间负载数值。
// 单位和来源类别必须与初态相同。说明文字不参与分类。
func eclipseLoadFactor(base, other core.Scheme) error {
	return loadValueChanged(base.Assumptions.EclipseLoadW.Unit, base.Assumptions.EclipseLoadW.Source, base.Assumptions.EclipseLoadW.Value, other.Assumptions.EclipseLoadW.Unit, other.Assumptions.EclipseLoadW.Source, other.Assumptions.EclipseLoadW.Value, "地影负载单位不一致，不能只改数值", "地影负载的来源类别不一致，不能只改数值", "地影区间负载没有变化")
}

// eclipseLoadJoulesMoved 要求初态地影时长大于 0，并且地影负载抽取和余量都出现可读差值。
// 可读是指绝对差至少 1 J。差得不够，或初态没有地影时，不发布这一单因素。
func eclipseLoadJoulesMoved(cmp Comparison) error {
	var duration float64
	found := false
	for _, row := range cmp.Rows {
		if row.Name == "eclipse_duration_s" && row.APresent {
			duration = row.A
			found = true
			break
		}
	}
	if !found || duration <= 0 {
		return fmt.Errorf("地影负载对照的初态地影时长必须大于 0")
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_energy_margin_j"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableJoule {
			return fmt.Errorf("地影负载没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "地影负载"); err != nil {
		return err
	}
	return nil
}

// batteryUsableFractionFactor 确认 other 只提供新的可用比例。
// 单位和来源类别必须与初态相同。容量的数值、单位和来源必须相同。
// 说明文字不参与分类。这一比例已经进入可用能量，这里不另造电池动力学。
func batteryUsableFractionFactor(base, other core.Scheme) error {
	if !sameQuantity(base.Assumptions.Battery.EnergyCapacityJ, other.Assumptions.Battery.EnergyCapacityJ) {
		return fmt.Errorf("蓄电池容量不一致，不能只改可用比例")
	}
	if base.Assumptions.Battery.ChargeDischargeEfficiency != other.Assumptions.Battery.ChargeDischargeEfficiency {
		return fmt.Errorf("充放电效率不一致，不能只改可用比例")
	}
	return quantityValueChanged(base.Assumptions.Battery.UsableFraction, other.Assumptions.Battery.UsableFraction, "", "可用比例单位不一致，不能只改数值", "可用比例的来源类别不一致，不能只改数值", "可用比例没有变化")
}

// batteryChargeDischargeEfficiencyFactor 确认 other 只提供新的充放电效率。
// 单位和来源类别必须与初态相同。容量和可用比例的数值、单位和来源必须相同。
// 说明文字不参与分类。现有账只有可用能量这一处可以乘入这一效率。
func batteryChargeDischargeEfficiencyFactor(base, other core.Scheme) error {
	if !sameQuantity(base.Assumptions.Battery.EnergyCapacityJ, other.Assumptions.Battery.EnergyCapacityJ) {
		return fmt.Errorf("蓄电池容量不一致，不能只改充放电效率")
	}
	if !sameQuantity(base.Assumptions.Battery.UsableFraction, other.Assumptions.Battery.UsableFraction) {
		return fmt.Errorf("可用比例不一致，不能只改充放电效率")
	}
	return quantityValueChanged(base.Assumptions.Battery.ChargeDischargeEfficiency, other.Assumptions.Battery.ChargeDischargeEfficiency, "", "充放电效率单位不一致，不能只改数值", "充放电效率的来源类别不一致，不能只改数值", "充放电效率没有变化")
}

// batteryChargeDischargeEfficiencyMoved 要求可用能量和地影能量余量都出现至少 1 J 的绝对差。
// 这一效率已经把容量乘可用比例再乘效率，读成可用能量。它不进入瓦特账或温度包络。
// 不用 1 W 或 1 K 当作发表门槛。发电、功率裕度、温度包络、地影负载抽取和地影发电必须差值为 0，
// 并已列入 unchanged_quantities。日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
func batteryChargeDischargeEfficiencyMoved(cmp Comparison) error {
	return batteryJoulesMoved(cmp, "充放电效率")
}

// batteryUsableFractionMoved 要求可用能量和地影能量余量都出现至少 1 J 的绝对差。
// 这一比例已经把容量读成可用能量，不进入瓦特账或温度包络。
// 发电、功率裕度、温度包络、地影负载抽取和地影发电必须差值为 0，并已列入 unchanged_quantities。
// 日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
// 瓦特绝对差不到 1 W、温度端绝对差不到 1 K 时，仍以焦耳差发表；差得不够的焦耳对照拒绝发表。
func batteryUsableFractionMoved(cmp Comparison) error {
	return batteryJoulesMoved(cmp, "可用比例")
}

func loadValueChanged(leftUnit, leftSource string, leftValue float64, rightUnit, rightSource string, rightValue float64, unitErr, sourceErr, sameErr string) error {
	if leftUnit != rightUnit {
		return fmt.Errorf("%s", unitErr)
	}
	if leftSource != rightSource {
		return fmt.Errorf("%s", sourceErr)
	}
	if leftValue == rightValue {
		return fmt.Errorf("%s", sameErr)
	}
	return nil
}

func sameQuantity(left, right core.Quantity) bool {
	return left.Value == right.Value && left.Unit == right.Unit && left.Source == right.Source
}

func batteryJoulesMoved(cmp Comparison, what string) error {
	if err := requireReadableMove(cmp, []string{"battery_usable_energy_j", "eclipse_energy_margin_j"}, readableJoule, what); err != nil {
		return err
	}
	if err := requireZeroListed(cmp, []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j"}, what); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.TemperatureNames(), what); err != nil {
		return err
	}
	return forbidListed(cmp, orbitContextNames)
}
