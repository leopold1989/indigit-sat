package application

import (
	"fmt"
	"slices"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	FactorAltitude                         = "altitude"
	FactorLTAN                             = "ltan"
	FactorAttitude                         = "attitude"
	FactorArrayPointing                    = "array_pointing"
	FactorBatteryCapacity                  = "battery_capacity"
	FactorBatteryUsableFraction            = "battery_usable_fraction"
	FactorBatteryChargeDischargeEfficiency = "battery_charge_discharge_efficiency"
	FactorRadiatorArea                     = "radiator_area"
	FactorRadiatorEmissivity               = "radiator_emissivity"
	FactorRadiatorSolarAbsorptance         = "radiator_solar_absorptance"
	FactorArrayArea                        = "array_area"
	FactorArrayCellEfficiency              = "array_cell_efficiency"
	FactorArrayEfficiencyTemperatureCoeff  = "array_efficiency_temperature_coeff"
	FactorArrayPackingFactor               = "array_packing_factor"
	FactorIAM                              = "iam"
	FactorEOL                              = "eol"
	FactorLineLoss                         = "line_loss"
	FactorDesignMargin                     = "design_margin"
	FactorBodyRadiatorConductance          = "body_radiator_conductance"
	FactorArrayBodyConductance             = "array_body_conductance"
	FactorArraySolarAbsorptance            = "array_solar_absorptance"
	FactorArraySubstrateSolarAbsorptance   = "array_substrate_solar_absorptance"
	FactorArrayIREmissivity                = "array_ir_emissivity"
	FactorBodySolarAbsorptance             = "body_solar_absorptance"
	FactorBodyIREmissivity                 = "body_ir_emissivity"
	FactorEclipseLoad                      = "eclipse_load"
	FactorSunlitLoad                       = "sunlit_load"
	FactorSolarDeclination                 = "solar_declination"
	FactorAlbedo                           = "albedo"
	FactorEarthIR                          = "earth_ir"
)

// AuthorizedFactorNames 是当前授权的三十项单因素。
// 顺序与 compare-factor --factor 的登记一致。这不是第三十一项。
var AuthorizedFactorNames = []string{
	FactorAltitude,
	FactorLTAN,
	FactorAttitude,
	FactorArrayPointing,
	FactorBatteryCapacity,
	FactorBatteryUsableFraction,
	FactorBatteryChargeDischargeEfficiency,
	FactorRadiatorArea,
	FactorRadiatorEmissivity,
	FactorRadiatorSolarAbsorptance,
	FactorArrayArea,
	FactorArrayCellEfficiency,
	FactorArrayEfficiencyTemperatureCoeff,
	FactorArrayPackingFactor,
	FactorIAM,
	FactorEOL,
	FactorLineLoss,
	FactorDesignMargin,
	FactorBodyRadiatorConductance,
	FactorArrayBodyConductance,
	FactorArraySolarAbsorptance,
	FactorArraySubstrateSolarAbsorptance,
	FactorArrayIREmissivity,
	FactorBodySolarAbsorptance,
	FactorBodyIREmissivity,
	FactorEclipseLoad,
	FactorSunlitLoad,
	FactorSolarDeclination,
	FactorAlbedo,
	FactorEarthIR,
}

// CompareFactor 从两份方案派生单因素对照。
// 发表路径使用 DefaultPorts 的三份第一方内核。失败时不返回半份对照。
func CompareFactor(base, other core.Scheme, baseHash, factor string) (Comparison, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return Comparison{}, err
	}
	return CompareFactorWithPorts(base, other, baseHash, factor, ports)
}

// CompareFactorWithPorts 用调用方给出的内核端口做单因素对照。
// 它先派生方案，再对初态和派生方案走 RunWithPorts，最后走 CompareDerived。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份对照。
func CompareFactorWithPorts(base, other core.Scheme, baseHash, factor string, ports Ports) (Comparison, error) {
	if err := requirePorts(ports); err != nil {
		return Comparison{}, err
	}
	derived, err := DeriveSingleFactor(base, other, factor)
	if err != nil {
		return Comparison{}, err
	}
	derivedHash, err := CanonicalSource(derived)
	if err != nil {
		return Comparison{}, err
	}
	baseResult, err := RunWithPorts(base, baseHash, ports)
	if err != nil {
		return Comparison{}, err
	}
	derivedResult, err := RunWithPorts(derived, derivedHash, ports)
	if err != nil {
		return Comparison{}, err
	}
	return CompareDerived(base, other, derived, baseResult, derivedResult, factor)
}

// CompareDerived 只在结果确实是单因素时返回对照。
// 分类不对时返回零值，不带回已经拼了一半的差值。
func CompareDerived(baseScheme, otherScheme, derivedScheme core.Scheme, base, derived Result, factor string) (Comparison, error) {
	cmp, err := Compare(baseScheme, base, derivedScheme, derived)
	if err != nil {
		return Comparison{}, err
	}
	want := factorPath(factor)
	if paths, multi := derivedMultiPaths(factor, baseScheme); multi {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, paths) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || len(cmp.Changed) != 1 || cmp.Changed[0] != want {
		return Comparison{}, fmt.Errorf("派生对照不是单因素")
	}
	if check := derivedMoveCheck(factor); check != nil {
		if err := check(cmp); err != nil {
			return Comparison{}, err
		}
	}
	cmp.DerivedFactor = factor
	cmp.DerivedBase = baseScheme.ID
	cmp.DerivedOther = otherScheme.ID
	cmp.DerivedSource = "canonical_bytes"
	cmp.Notes = append(cmp.Notes, "这一对照从既有方案派生：初态是 "+baseScheme.ID+"，只改一项授权参数，采样时刻与两侧相同。取值来自 "+otherScheme.ID+"。")
	return cmp, nil
}

// CanonicalSource 是派生方案规范 JSON 的 SHA-256。
// 派生方案没有单独的源文件，这个哈希由规范字节算出。
func CanonicalSource(s core.Scheme) (string, error) {
	identity, canonical, err := core.Identity(s)
	if err != nil {
		return "", err
	}
	sum := core.HashBytes(canonical)
	if sum != identity {
		return "", fmt.Errorf("规范字节的哈希与冻结身份不一致")
	}
	return sum, nil
}
