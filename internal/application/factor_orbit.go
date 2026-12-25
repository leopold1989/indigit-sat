package application

import (
	"fmt"
	"math"
	"slices"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// albedoFactor 确认 other 只提供新的假定地球反照率。
// 无量纲，来源类别必须与初态相同。轨道、光照、几何和光学属性保持初态。
func albedoFactor(base, other core.Scheme) error {
	if err := quantityValueChanged(base.Assumptions.Albedo, other.Assumptions.Albedo, "1", "反照率单位不一致，不能只改数值", "反照率的来源类别不一致，不能只改数值", "反照率没有变化"); err != nil {
		return err
	}
	if other.Assumptions.Albedo.Value <= 0 || other.Assumptions.Albedo.Value > 1 {
		return fmt.Errorf("反照率必须在 (0, 1]")
	}
	if base.Assumptions.EarthIRWM2 != other.Assumptions.EarthIRWM2 {
		return fmt.Errorf("地球红外通量不一致，不能只改反照率")
	}
	if base.Assumptions.SolarConstantWM2 != other.Assumptions.SolarConstantWM2 {
		return fmt.Errorf("太阳常数不一致，不能只改反照率")
	}
	return nil
}

// albedoMoved 要求温度包络的低值或高值出现可读差值，才发表这一单因素。
// 可读是指绝对差至少 1 K。差得不够时不发布这一单因素。
// 差值为 0 的温度端必须列入 unchanged_quantities。
// 发电、功率裕度和地影焦耳必须差值为 0，并已列入 unchanged_quantities。
func albedoMoved(cmp Comparison) error {
	return thermalOpticalMoved(cmp, "反照率")
}

// earthIRFactor 确认 other 只提供新的假定地球红外通量。
// 单位 W/m2，来源类别必须与初态相同，数值必须为正。轨道、光照、几何和光学属性保持初态。
func earthIRFactor(base, other core.Scheme) error {
	if err := quantityValueChanged(base.Assumptions.EarthIRWM2, other.Assumptions.EarthIRWM2, "W/m2", "地球红外通量单位不一致，不能只改数值", "地球红外通量的来源类别不一致，不能只改数值", "地球红外通量没有变化"); err != nil {
		return err
	}
	if other.Assumptions.EarthIRWM2.Value <= 0 {
		return fmt.Errorf("地球红外通量必须为正")
	}
	if base.Assumptions.Albedo != other.Assumptions.Albedo {
		return fmt.Errorf("反照率不一致，不能只改地球红外通量")
	}
	if base.Assumptions.SolarConstantWM2 != other.Assumptions.SolarConstantWM2 {
		return fmt.Errorf("太阳常数不一致，不能只改地球红外通量")
	}
	return nil
}

// earthIRMoved 要求温度包络的低值或高值出现可读差值，才发表这一单因素。
// 可读是指绝对差至少 1 K。差得不够时不发布这一单因素。
// 差值为 0 的温度端必须列入 unchanged_quantities。
// 发电、功率裕度和地影焦耳必须差值为 0，并已列入 unchanged_quantities。
func earthIRMoved(cmp Comparison) error {
	return thermalOpticalMoved(cmp, "地球红外通量")
}

// solarDeclinationFactor 确认 other 只提供新的太阳赤纬数值。
// 单位必须是 rad，来源类别必须与初态相同。这一赤纬不是精密星历，也不带历元。
func solarDeclinationFactor(base, other core.Scheme) error {
	return quantityValueChanged(base.Assumptions.SolarDeclinationRad, other.Assumptions.SolarDeclinationRad, "rad", "太阳赤纬单位不一致，不能只改数值", "太阳赤纬的来源类别不一致，不能只改数值", "太阳赤纬没有变化")
}

// solarDeclinationMoved 要求至少一类结果出现可读差，才发表这一单因素。
// 可读是指 array_generation_w 或 power_margin_w 的绝对差至少 1 W，
// 或温度包络某一端的绝对差至少 1 K，
// 或 illumination_sunlit_fraction、eclipse_duration_s 的差值不为 0。
// 差值为 0 的发电、功率裕度、温度端和地影焦耳列入 unchanged_quantities。
// 日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
func solarDeclinationMoved(cmp Comparison) error {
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
	movedTemp, err := temperatureContribution(cmp, ledger.TemperatureNames())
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
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok {
			return fmt.Errorf("缺少 %s", name)
		}
		if diff != 0 {
			readable = true
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	for _, name := range []string{"orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	if !readable {
		return fmt.Errorf("太阳赤纬没有让发电、功率裕度、温度包络、日照分数或地影时长出现可读差值")
	}
	return nil
}

func declinationListing(name string, diff float64, unchanged []string) error {
	listed := slices.Contains(unchanged, name)
	if diff == 0 && !listed {
		return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
	}
	if diff != 0 && listed {
		return fmt.Errorf("%s 有差值，却被写成不变", name)
	}
	return nil
}

func quantityValueChanged(left, right core.Quantity, wantUnit, unitErr, sourceErr, sameErr string) error {
	if wantUnit != "" && left.Unit != wantUnit {
		return fmt.Errorf("%s", unitErr)
	}
	if left.Unit != right.Unit {
		return fmt.Errorf("%s", unitErr)
	}
	if left.Source != right.Source {
		return fmt.Errorf("%s", sourceErr)
	}
	if left.Value == right.Value {
		return fmt.Errorf("%s", sameErr)
	}
	return nil
}

func thermalOpticalMoved(cmp Comparison, what string) error {
	if err := requireEitherEndMoved(cmp, ledger.TemperatureNames(), what); err != nil {
		return err
	}
	if err := requireZeroListed(cmp, opticalStayNames, what); err != nil {
		return err
	}
	return forbidListed(cmp, orbitContextNames)
}
