package application

import (
	"fmt"
	"math"
	"slices"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// 这些名字只用于发表门槛。顺序不进入命令行；命令行里的 unchanged_quantities 仍按各因素自己的候选名单排列。
var (
	generationAndMargin = []string{"array_generation_w", "power_margin_w"}
	eclipseJouleNames   = []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"}
	orbitContextNames   = []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"}
	opticalStayNames    = []string{
		"array_generation_w",
		"generated_power_w",
		"power_margin_w",
		"eclipse_load_energy_j",
		"eclipse_generation_energy_j",
		"battery_usable_energy_j",
		"eclipse_energy_margin_j",
	}
)

func requireReadableMove(cmp Comparison, names []string, minimum float64, what string) error {
	for _, name := range names {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < minimum {
			return fmt.Errorf("%s没有让 %s 出现可读差值", what, name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	return nil
}

func requireZeroListed(cmp Comparison, names []string, what string) error {
	for _, name := range names {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("%s不应改变 %s", what, name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	return nil
}

func forbidListed(cmp Comparison, names []string) error {
	for _, name := range names {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

func wattsWithArrayAccounted(cmp Comparison, what, bodyWhat string, forbidOrbit bool) error {
	if err := requireReadableMove(cmp, generationAndMargin, readableWatt, what); err != nil {
		return err
	}
	if err := requireZeroListed(cmp, eclipseJouleNames, what); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), bodyWhat); err != nil {
		return err
	}
	if err := accountEnds(cmp, ledger.ArrayTemperatureNames()); err != nil {
		return err
	}
	if forbidOrbit {
		return forbidListed(cmp, orbitContextNames)
	}
	return nil
}

func wattsWithBothNodesFixed(cmp Comparison, what string) error {
	if err := requireReadableMove(cmp, generationAndMargin, readableWatt, what); err != nil {
		return err
	}
	if err := requireZeroListed(cmp, eclipseJouleNames, what); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), what); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), what); err != nil {
		return err
	}
	return forbidListed(cmp, orbitContextNames)
}

func arrayCellEfficiencyMoved(cmp Comparison) error {
	return wattsWithArrayAccounted(cmp, "电池效率", "这一因素", false)
}

func arrayPackingFactorMoved(cmp Comparison) error {
	return wattsWithArrayAccounted(cmp, "装填因子", "这一因素", false)
}

func iamMoved(cmp Comparison) error {
	return wattsWithArrayAccounted(cmp, "入射角修正", "入射角修正", true)
}

func eolMoved(cmp Comparison) error {
	return wattsWithArrayAccounted(cmp, "寿命末期退化", "寿命末期退化", true)
}

func lineLossMoved(cmp Comparison) error {
	return wattsWithBothNodesFixed(cmp, "线损")
}

func designMarginMoved(cmp Comparison) error {
	return wattsWithBothNodesFixed(cmp, "设计裕度")
}

func arrayEfficiencyTemperatureCoeffMoved(cmp Comparison) error {
	return wattsWithBothNodesFixed(cmp, "效率温度系数")
}

func bodyRadiatorConductanceMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.BodyTemperatureNames(), "本体到散热面导热"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "本体到散热面导热"); err != nil {
		return err
	}
	if err := requireZeroListed(cmp, opticalStayNames, "本体到散热面导热"); err != nil {
		return err
	}
	for _, name := range ledger.RadiatorTemperatureNames() {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !view.found {
			return fmt.Errorf("缺少 %s", name)
		}
		if view.aPresent == view.bPresent || view.diffPresent {
			return fmt.Errorf("%s 应只在导热为正的一侧有温度，且差值缺失", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 不是两侧都有的温度，却被写成不变", name)
		}
	}
	return forbidListed(cmp, orbitContextNames)
}

func arrayBodyConductanceMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.BodyTemperatureNames(), "帆板到本体导热"); err != nil {
		return err
	}
	if err := requireBothEndsMoved(cmp, ledger.ArrayTemperatureNames(), "帆板到本体导热"); err != nil {
		return err
	}
	if err := requireZeroListed(cmp, opticalStayNames, "帆板到本体导热"); err != nil {
		return err
	}
	for _, name := range ledger.RadiatorTemperatureNames() {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if view.found {
			return fmt.Errorf("%s 不应出现：这一因素不拆出散热节点", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 被写成不变", name)
		}
	}
	return forbidListed(cmp, orbitContextNames)
}

func radiatorSolarAbsorptanceEnvelopeMoved(cmp Comparison) error {
	if err := requireEitherEndMoved(cmp, ledger.TemperatureNames(), "太阳吸收率"); err != nil {
		return err
	}
	if err := requireZeroListed(cmp, opticalStayNames, "太阳吸收率"); err != nil {
		return err
	}
	return forbidListed(cmp, orbitContextNames)
}

var derivedMulti = map[string]func(core.Scheme) []string{
	FactorArrayArea:                       func(base core.Scheme) []string { return arrayWidthPaths(len(base.SolarArrays)) },
	FactorArrayCellEfficiency:             func(base core.Scheme) []string { return arrayCellEfficiencyPaths(len(base.SolarArrays)) },
	FactorArrayEfficiencyTemperatureCoeff: func(base core.Scheme) []string { return arrayEfficiencyTemperatureCoeffPaths(len(base.SolarArrays)) },
	FactorArrayPackingFactor:              func(base core.Scheme) []string { return arrayPackingFactorPaths(len(base.SolarArrays)) },
	FactorArraySolarAbsorptance:           func(base core.Scheme) []string { return arraySolarAbsorptancePaths(len(base.SolarArrays)) },
	FactorArraySubstrateSolarAbsorptance:  func(base core.Scheme) []string { return arraySubstrateSolarAbsorptancePaths(len(base.SolarArrays)) },
	FactorArrayIREmissivity:               func(base core.Scheme) []string { return arrayIREmissivityPaths(len(base.SolarArrays)) },
	FactorBodySolarAbsorptance:            func(base core.Scheme) []string { return bodySolarAbsorptancePaths(len(base.Body.Faces)) },
	FactorBodyIREmissivity:                func(base core.Scheme) []string { return bodyIREmissivityPaths(len(base.Body.Faces)) },
}

func derivedMultiPaths(factor string, base core.Scheme) ([]string, bool) {
	paths, ok := derivedMulti[factor]
	if !ok {
		return nil, false
	}
	return paths(base), true
}

var derivedMoves = map[string]func(Comparison) error{
	FactorRadiatorArea:                     radiatorEnvelopeMoved,
	FactorRadiatorEmissivity:               radiatorEmissivityEnvelopeMoved,
	FactorRadiatorSolarAbsorptance:         radiatorSolarAbsorptanceEnvelopeMoved,
	FactorArrayArea:                        arrayGenerationMoved,
	FactorArrayCellEfficiency:              arrayCellEfficiencyMoved,
	FactorArrayEfficiencyTemperatureCoeff:  arrayEfficiencyTemperatureCoeffMoved,
	FactorArrayPackingFactor:               arrayPackingFactorMoved,
	FactorIAM:                              iamMoved,
	FactorEOL:                              eolMoved,
	FactorLineLoss:                         lineLossMoved,
	FactorDesignMargin:                     designMarginMoved,
	FactorBodyRadiatorConductance:          bodyRadiatorConductanceMoved,
	FactorArrayBodyConductance:             arrayBodyConductanceMoved,
	FactorArraySolarAbsorptance:            arraySolarAbsorptanceMoved,
	FactorArraySubstrateSolarAbsorptance:   arraySubstrateSolarAbsorptanceMoved,
	FactorArrayIREmissivity:                arrayIREmissivityMoved,
	FactorBodySolarAbsorptance:             bodySolarAbsorptanceMoved,
	FactorBodyIREmissivity:                 bodyIREmissivityMoved,
	FactorBatteryUsableFraction:            batteryUsableFractionMoved,
	FactorBatteryChargeDischargeEfficiency: batteryChargeDischargeEfficiencyMoved,
	FactorEclipseLoad:                      eclipseLoadJoulesMoved,
	FactorSunlitLoad:                       sunlitLoadMarginMoved,
	FactorSolarDeclination:                 solarDeclinationMoved,
	FactorAlbedo:                           albedoMoved,
	FactorEarthIR:                          earthIRMoved,
}

func derivedMoveCheck(factor string) func(Comparison) error {
	return derivedMoves[factor]
}
