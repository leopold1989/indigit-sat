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

// DeriveSingleFactor 复制 base，只改一项授权参数。
// 数值来自 other。单位、来源和其余物理输入保持 base。
// 方案编号、名称和说明会改写，但它们不参与单因素分类。
func DeriveSingleFactor(base, other core.Scheme, factor string) (core.Scheme, error) {
	derived := base
	switch factor {
	case FactorAltitude:
		if other.Orbit.AltitudeM.Unit != base.Orbit.AltitudeM.Unit {
			return core.Scheme{}, fmt.Errorf("高度单位不一致，不能只改数值")
		}
		if other.Orbit.AltitudeM.Value == base.Orbit.AltitudeM.Value {
			return core.Scheme{}, fmt.Errorf("轨道高度没有变化")
		}
		derived.Orbit.AltitudeM.Value = other.Orbit.AltitudeM.Value
	case FactorLTAN:
		if other.Orbit.NodalLocalTimeH.Unit != base.Orbit.NodalLocalTimeH.Unit || other.Orbit.NodalLocalTimeH.NodeKind != base.Orbit.NodalLocalTimeH.NodeKind {
			return core.Scheme{}, fmt.Errorf("升交点地方时的单位或 node_kind 不一致")
		}
		if other.Orbit.NodalLocalTimeH.Value == base.Orbit.NodalLocalTimeH.Value {
			return core.Scheme{}, fmt.Errorf("升交点地方时没有变化")
		}
		derived.Orbit.NodalLocalTimeH.Value = other.Orbit.NodalLocalTimeH.Value
	case FactorAttitude:
		if other.Assumptions.Attitude != base.Assumptions.Attitude {
			return core.Scheme{}, fmt.Errorf("本体坐标不一致，不能只改姿态模式")
		}
		if other.Assumptions.AttitudeMode.Source != base.Assumptions.AttitudeMode.Source {
			return core.Scheme{}, fmt.Errorf("姿态模式的来源类别不一致，不能只改模式词")
		}
		if other.Assumptions.AttitudeMode.Mode == base.Assumptions.AttitudeMode.Mode {
			return core.Scheme{}, fmt.Errorf("姿态模式没有变化")
		}
		derived.Assumptions.AttitudeMode.Mode = other.Assumptions.AttitudeMode.Mode
		derived.Assumptions.AttitudeMode.Note = other.Assumptions.AttitudeMode.Note
	case FactorArrayPointing:
		if other.Assumptions.Attitude != base.Assumptions.Attitude {
			return core.Scheme{}, fmt.Errorf("本体坐标不一致，不能只改帆板指向")
		}
		if other.Assumptions.AttitudeMode.Mode != base.Assumptions.AttitudeMode.Mode {
			return core.Scheme{}, fmt.Errorf("姿态模式不一致，不能只改帆板指向")
		}
		if other.Assumptions.ArrayPointing.Source != base.Assumptions.ArrayPointing.Source {
			return core.Scheme{}, fmt.Errorf("帆板指向的来源类别不一致，不能只改模式词")
		}
		if other.Assumptions.ArrayPointing.Mode == base.Assumptions.ArrayPointing.Mode {
			return core.Scheme{}, fmt.Errorf("帆板指向没有变化")
		}
		derived.Assumptions.ArrayPointing.Mode = other.Assumptions.ArrayPointing.Mode
		derived.Assumptions.ArrayPointing.Note = other.Assumptions.ArrayPointing.Note
	case FactorBatteryCapacity:
		if other.Assumptions.Battery.UsableFraction.Value != base.Assumptions.Battery.UsableFraction.Value || other.Assumptions.Battery.UsableFraction.Unit != base.Assumptions.Battery.UsableFraction.Unit || other.Assumptions.Battery.UsableFraction.Source != base.Assumptions.Battery.UsableFraction.Source {
			return core.Scheme{}, fmt.Errorf("可用比例不一致，不能只改蓄电池容量")
		}
		if other.Assumptions.Battery.ChargeDischargeEfficiency != base.Assumptions.Battery.ChargeDischargeEfficiency {
			return core.Scheme{}, fmt.Errorf("充放电效率不一致，不能只改蓄电池容量")
		}
		if other.Assumptions.Battery.EnergyCapacityJ.Unit != base.Assumptions.Battery.EnergyCapacityJ.Unit {
			return core.Scheme{}, fmt.Errorf("蓄电池容量单位不一致，不能只改数值")
		}
		if other.Assumptions.Battery.EnergyCapacityJ.Source != base.Assumptions.Battery.EnergyCapacityJ.Source {
			return core.Scheme{}, fmt.Errorf("蓄电池容量的来源类别不一致，不能只改数值")
		}
		if other.Assumptions.Battery.EnergyCapacityJ.Value == base.Assumptions.Battery.EnergyCapacityJ.Value {
			return core.Scheme{}, fmt.Errorf("蓄电池能量容量没有变化")
		}
		derived.Assumptions.Battery.EnergyCapacityJ.Value = other.Assumptions.Battery.EnergyCapacityJ.Value
		derived.Assumptions.Battery.Note = other.Assumptions.Battery.Note
	case FactorBatteryUsableFraction:
		if err := batteryUsableFractionFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.Battery.UsableFraction.Value = other.Assumptions.Battery.UsableFraction.Value
		derived.Assumptions.Battery.Note = other.Assumptions.Battery.Note
	case FactorBatteryChargeDischargeEfficiency:
		if err := batteryChargeDischargeEfficiencyFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.Battery.ChargeDischargeEfficiency.Value = other.Assumptions.Battery.ChargeDischargeEfficiency.Value
		derived.Assumptions.Battery.Note = other.Assumptions.Battery.Note
	case FactorRadiatorArea:
		if err := radiatorWidthFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Radiators = append([]core.Radiator(nil), base.Radiators...)
		derived.Radiators[0].WidthM = other.Radiators[0].WidthM
	case FactorRadiatorEmissivity:
		if err := radiatorEmissivityFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Radiators = append([]core.Radiator(nil), base.Radiators...)
		derived.Radiators[0].IREmissivity = other.Radiators[0].IREmissivity
	case FactorRadiatorSolarAbsorptance:
		if err := radiatorSolarAbsorptanceFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Radiators = append([]core.Radiator(nil), base.Radiators...)
		derived.Radiators[0].SolarAbsorptance = other.Radiators[0].SolarAbsorptance
	case FactorArrayArea:
		if err := arrayWidthFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.SolarArrays = append([]core.SolarArray(nil), base.SolarArrays...)
		for i := range derived.SolarArrays {
			derived.SolarArrays[i].WidthM = other.SolarArrays[i].WidthM
		}
	case FactorArrayCellEfficiency:
		if err := arrayCellEfficiencyFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.SolarArrays = append([]core.SolarArray(nil), base.SolarArrays...)
		for i := range derived.SolarArrays {
			derived.SolarArrays[i].CellEfficiency = other.SolarArrays[i].CellEfficiency
		}
	case FactorArrayEfficiencyTemperatureCoeff:
		if err := arrayEfficiencyTemperatureCoeffFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.SolarArrays = append([]core.SolarArray(nil), base.SolarArrays...)
		for i := range derived.SolarArrays {
			derived.SolarArrays[i].EfficiencyTemperatureCoeffPerK = other.SolarArrays[i].EfficiencyTemperatureCoeffPerK
		}
	case FactorArrayPackingFactor:
		if err := arrayPackingFactorFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.SolarArrays = append([]core.SolarArray(nil), base.SolarArrays...)
		for i := range derived.SolarArrays {
			derived.SolarArrays[i].PackingFactor = other.SolarArrays[i].PackingFactor
		}
	case FactorIAM:
		if err := iamFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.IamB0 = other.Assumptions.IamB0
	case FactorEOL:
		if err := eolFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.EOLDegradation = other.Assumptions.EOLDegradation
	case FactorLineLoss:
		if err := lineLossFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.LineLossFraction = other.Assumptions.LineLossFraction
	case FactorDesignMargin:
		if err := designMarginFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.DesignMarginFraction = other.Assumptions.DesignMarginFraction
	case FactorBodyRadiatorConductance:
		if err := bodyRadiatorConductanceFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.BodyRadiatorConductanceWPerK = other.Assumptions.BodyRadiatorConductanceWPerK
	case FactorArrayBodyConductance:
		if err := arrayBodyConductanceFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.ArrayBodyConductanceWPerK = other.Assumptions.ArrayBodyConductanceWPerK
	case FactorArraySolarAbsorptance:
		if err := arraySolarAbsorptanceFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.SolarArrays = append([]core.SolarArray(nil), base.SolarArrays...)
		for i := range derived.SolarArrays {
			derived.SolarArrays[i].SolarAbsorptance = other.SolarArrays[i].SolarAbsorptance
		}
	case FactorArraySubstrateSolarAbsorptance:
		if err := arraySubstrateSolarAbsorptanceFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.SolarArrays = append([]core.SolarArray(nil), base.SolarArrays...)
		for i := range derived.SolarArrays {
			derived.SolarArrays[i].SubstrateSolarAbsorptance = other.SolarArrays[i].SubstrateSolarAbsorptance
		}
	case FactorArrayIREmissivity:
		if err := arrayIREmissivityFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.SolarArrays = append([]core.SolarArray(nil), base.SolarArrays...)
		for i := range derived.SolarArrays {
			derived.SolarArrays[i].IREmissivity = other.SolarArrays[i].IREmissivity
		}
	case FactorBodySolarAbsorptance:
		if err := bodySolarAbsorptanceFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Body.Faces = append([]core.BodyFace(nil), base.Body.Faces...)
		for i := range derived.Body.Faces {
			derived.Body.Faces[i].SolarAbsorptance = other.Body.Faces[i].SolarAbsorptance
		}
	case FactorBodyIREmissivity:
		if err := bodyIREmissivityFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Body.Faces = append([]core.BodyFace(nil), base.Body.Faces...)
		for i := range derived.Body.Faces {
			derived.Body.Faces[i].IREmissivity = other.Body.Faces[i].IREmissivity
		}
	case FactorEclipseLoad:
		if err := eclipseLoadFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.EclipseLoadW.Value = other.Assumptions.EclipseLoadW.Value
		derived.Assumptions.EclipseLoadW.Note = other.Assumptions.EclipseLoadW.Note
	case FactorSunlitLoad:
		if err := sunlitLoadFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.SunlitLoadW.Value = other.Assumptions.SunlitLoadW.Value
		derived.Assumptions.SunlitLoadW.Note = other.Assumptions.SunlitLoadW.Note
	case FactorSolarDeclination:
		if err := solarDeclinationFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.SolarDeclinationRad.Value = other.Assumptions.SolarDeclinationRad.Value
	case FactorAlbedo:
		if err := albedoFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.Albedo.Value = other.Assumptions.Albedo.Value
	case FactorEarthIR:
		if err := earthIRFactor(base, other); err != nil {
			return core.Scheme{}, err
		}
		derived.Assumptions.EarthIRWM2.Value = other.Assumptions.EarthIRWM2.Value
	default:
		return core.Scheme{}, fmt.Errorf("授权参数只能是 altitude、ltan、attitude、array_pointing、battery_capacity、battery_usable_fraction、battery_charge_discharge_efficiency、radiator_area、radiator_emissivity、radiator_solar_absorptance、array_area、array_cell_efficiency、array_efficiency_temperature_coeff、array_packing_factor、iam、eol、line_loss、design_margin、body_radiator_conductance、array_body_conductance、array_solar_absorptance、array_substrate_solar_absorptance、array_ir_emissivity、body_solar_absorptance、body_ir_emissivity、eclipse_load、sunlit_load、solar_declination、albedo 或 earth_ir")
	}
	// 一致性记录属于源文件，不是派生方案的输入。留着它会把初态的记录拿去核对已经改过的合成结果。
	derived.Assumptions.RecordedBusLoadW = nil
	derived.ID = base.ID + "-" + factor
	derived.Name = base.Name + " / " + factor + " only"
	derived.Note = "从 " + base.ID + " 派生，只采用 " + other.ID + " 的一项授权参数 " + factor + "。其余物理输入保持 " + base.ID + "。这不是两个原方案直接对照的方案差值。"
	if err := core.Validate(derived); err != nil {
		return core.Scheme{}, err
	}
	return derived, nil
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
