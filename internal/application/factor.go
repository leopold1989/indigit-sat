package application

import (
	"fmt"
	"math"
	"slices"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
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

// ArrayWidthPath 是发电表面共同宽度的授权路径。
// 默认方案有两翼，两翼的 width_m 必须相同。changed_inputs 仍列出每一翼的 width_m。
const ArrayWidthPath = "solar_arrays.width_m"

// ArrayCellEfficiencyPath 是发电表面共同电池效率的授权路径。
// 默认方案有两翼，两翼的 cell_efficiency 必须相同。changed_inputs 仍列出每一翼的 cell_efficiency。
const ArrayCellEfficiencyPath = "solar_arrays.cell_efficiency"

// ArrayEfficiencyTemperatureCoeffPath 是发电表面共同效率温度系数的授权路径。
// 单位 1/K。默认 0，表示常效率。两翼必须相同。changed_inputs 仍列出每一翼。
const ArrayEfficiencyTemperatureCoeffPath = "solar_arrays.efficiency_temperature_coeff_per_k"

// IamB0Path 是可选入射角修正系数的授权路径。changed_inputs 只列出这一项。
// 无量纲，来源 assumed，范围 [0, 5]。默认 0。0 不进入 JSON，也不进入冻结身份。
const IamB0Path = "assumptions.iam_b0"

// LineLossFractionPath 是可选线损分数的授权路径。changed_inputs 只列出这一项。
// 无量纲，来源 assumed，范围 [0, 1)。默认 0。0 不进入 JSON，也不进入冻结身份。
const LineLossFractionPath = "assumptions.line_loss_fraction"

// EOLDegradationPath 是可选寿命末期退化分数的授权路径。changed_inputs 只列出这一项。
// 无量纲，来源 assumed，范围 [0, 1)。默认 0。0 不进入 JSON，也不进入冻结身份。
const EOLDegradationPath = "assumptions.eol_degradation"

// DesignMarginFractionPath 是可选设计裕度分数的授权路径。changed_inputs 只列出这一项。
// 无量纲，来源 assumed，范围 [0, 1)。默认 0。0 不进入 JSON，也不进入冻结身份。
const DesignMarginFractionPath = "assumptions.design_margin_fraction"

// BodyRadiatorConductancePath 是可选本体到散热面导热的授权路径。changed_inputs 只列出这一项。
// 单位 W/K，来源 assumed，范围 [0, 20]。默认 0。0 不进入 JSON，也不进入冻结身份。
const BodyRadiatorConductancePath = "assumptions.body_radiator_conductance_w_per_k"

// ArrayBodyConductancePath 是可选帆板到本体导热的授权路径。changed_inputs 只列出这一项。
// 单位 W/K，来源 assumed，范围 [0, 20]。默认 0。0 不进入 JSON，也不进入冻结身份。
const ArrayBodyConductancePath = "assumptions.array_body_conductance_w_per_k"

// ArrayPackingFactorPath 是发电表面共同装填因子的授权路径。
// 默认方案有两翼，两翼的 packing_factor 必须相同。changed_inputs 仍列出每一翼的 packing_factor。
const ArrayPackingFactorPath = "solar_arrays.packing_factor"

// ArraySolarAbsorptancePath 是发电表面共同太阳吸收率的授权路径。
// 默认方案有两翼，两翼的 solar_absorptance 必须相同。changed_inputs 仍列出每一翼的 solar_absorptance。
const ArraySolarAbsorptancePath = "solar_arrays.solar_absorptance"

// ArraySubstrateSolarAbsorptancePath 是发电表面共同基板太阳吸收率的授权路径。
// 默认方案有两翼，两翼的 substrate_solar_absorptance 必须相同。changed_inputs 仍列出每一翼。
const ArraySubstrateSolarAbsorptancePath = "solar_arrays.substrate_solar_absorptance"

// ArrayIREmissivityPath 是发电表面共同红外发射率的授权路径。
// 默认方案有两翼，两翼的 ir_emissivity 必须相同。changed_inputs 仍列出每一翼的 ir_emissivity。
const ArrayIREmissivityPath = "solar_arrays.ir_emissivity"

// BodySolarAbsorptancePath 是本体面共同太阳吸收率的授权路径。
// 六个面必须相同。changed_inputs 仍列出每一个面的 solar_absorptance。
const BodySolarAbsorptancePath = "body.faces.solar_absorptance"

// BodyIREmissivityPath 是本体面共同红外发射率的授权路径。
// 六个面必须相同。changed_inputs 仍列出每一个面的 ir_emissivity。
const BodyIREmissivityPath = "body.faces.ir_emissivity"

// readableKelvin 是温度单因素可以发表前，温度包络某一端的绝对差至少要达到的开尔文数。
// radiator_area 与 radiator_emissivity 要求低值和高值都达到。radiator_solar_absorptance 要求低值或高值达到。
const readableKelvin = 1

// readableWatt 是 array_area、array_cell_efficiency、array_efficiency_temperature_coeff、array_packing_factor、iam、eol、line_loss 与 design_margin 可以发表前，发电和功率裕度绝对差至少要达到的瓦数。
// array_solar_absorptance 用同一瓦数，或温度端的 readableKelvin：发电、功率裕度或任一温度端有可读差才发表。
// array_substrate_solar_absorptance 要求温度包络两端都至少 1 K；瓦特量若同时移动，绝对差也至少 1 W。
// 这与 radiator_area 的 1 K 规则同一用意：差值得读，才发布这一单因素。
const readableWatt = 1

// RadiatorEmissivityPath 是第一块散热面红外发射率的授权路径。changed_inputs 只列出这一项。
const RadiatorEmissivityPath = "radiators[0].ir_emissivity"

// RadiatorSolarAbsorptancePath 是第一块散热面太阳吸收率的授权路径。changed_inputs 只列出这一项。
const RadiatorSolarAbsorptancePath = "radiators[0].solar_absorptance"

// EclipseLoadPath 是地影区间负载的授权路径。changed_inputs 只列出这一项。
const EclipseLoadPath = "assumptions.eclipse_load_w.value"

// SunlitLoadPath 是日照区间负载的授权路径。changed_inputs 只列出这一项。
const SunlitLoadPath = "assumptions.sunlit_load_w.value"

// SolarDeclinationPath 是太阳赤纬的授权路径。changed_inputs 只列出这一项。
// 单位 rad，来源 assumed。它进入已有的 LTAN β 公式，不是精密星历，也不是带历元的季节模型。
const SolarDeclinationPath = "assumptions.solar_declination_rad.value"

// AlbedoPath 是假定地球反照率的授权路径。changed_inputs 只列出这一项。
// 无量纲，来源 assumed，范围 (0, 1]。它已经缩放进该面所在节点的反照吸收项。
const AlbedoPath = "assumptions.albedo.value"

// EarthIRPath 是假定地球红外通量的授权路径。changed_inputs 只列出这一项。
// 单位 W/m2，来源 assumed，必须为正。它已经缩放进该面所在节点的地球红外吸收项。
const EarthIRPath = "assumptions.earth_ir_w_m2.value"

// readableJoule 是 eclipse_load 可以发表前，地影负载抽取和地影能量余量的绝对差至少要达到的焦耳数。
// battery_usable_fraction 用同一焦耳数：可用能量和地影能量余量的绝对差至少 1 J 才发表。
// 这一比例已经进入可用能量，不进入瓦特账或温度包络，所以不用 1 W 或 1 K 当作它的发表门槛。
// 这与 radiator_area 的 1 K、array_area 的 1 W 同一用意：差值得读，才发布这一单因素。
const readableJoule = 1

// BatteryUsableFractionPath 是一次地影可用比例的授权路径。changed_inputs 只列出这一项。
// 无量纲，来源 assumed，范围 (0, 1]。它已经把容量读成可用能量。
const BatteryUsableFractionPath = "assumptions.battery.usable_fraction.value"

// BatteryChargeDischargeEfficiencyPath 是一次地影充放电效率的授权路径。changed_inputs 只列出这一项。
// 无量纲，来源 assumed，范围 (0, 1]。默认 1。现有账只有可用能量这一处可以乘入它。
const BatteryChargeDischargeEfficiencyPath = "assumptions.battery.charge_discharge_efficiency.value"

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

// CompareDerived 只在结果确实是单因素时返回对照。
// 分类不对时返回零值，不带回已经拼了一半的差值。
func CompareDerived(baseScheme, otherScheme, derivedScheme core.Scheme, base, derived Result, factor string) (Comparison, error) {
	cmp, err := Compare(baseScheme, base, derivedScheme, derived)
	if err != nil {
		return Comparison{}, err
	}
	want := factorPath(factor)
	if factor == FactorArrayArea {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, arrayWidthPaths(len(baseScheme.SolarArrays))) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if factor == FactorArrayCellEfficiency {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, arrayCellEfficiencyPaths(len(baseScheme.SolarArrays))) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if factor == FactorArrayEfficiencyTemperatureCoeff {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, arrayEfficiencyTemperatureCoeffPaths(len(baseScheme.SolarArrays))) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if factor == FactorArrayPackingFactor {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, arrayPackingFactorPaths(len(baseScheme.SolarArrays))) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if factor == FactorArraySolarAbsorptance {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, arraySolarAbsorptancePaths(len(baseScheme.SolarArrays))) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if factor == FactorArraySubstrateSolarAbsorptance {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, arraySubstrateSolarAbsorptancePaths(len(baseScheme.SolarArrays))) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if factor == FactorArrayIREmissivity {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, arrayIREmissivityPaths(len(baseScheme.SolarArrays))) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if factor == FactorBodySolarAbsorptance {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, bodySolarAbsorptancePaths(len(baseScheme.Body.Faces))) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if factor == FactorBodyIREmissivity {
		if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || !slices.Equal(cmp.Changed, bodyIREmissivityPaths(len(baseScheme.Body.Faces))) {
			return Comparison{}, fmt.Errorf("派生对照不是单因素")
		}
	} else if cmp.Class != ClassSingleFactor || cmp.SingleFactor != want || len(cmp.Changed) != 1 || cmp.Changed[0] != want {
		return Comparison{}, fmt.Errorf("派生对照不是单因素")
	}
	if factor == FactorRadiatorArea {
		if err := radiatorEnvelopeMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorRadiatorEmissivity {
		if err := radiatorEmissivityEnvelopeMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorRadiatorSolarAbsorptance {
		if err := radiatorSolarAbsorptanceEnvelopeMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorArrayArea {
		if err := arrayGenerationMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorArrayCellEfficiency {
		if err := arrayCellEfficiencyMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorArrayEfficiencyTemperatureCoeff {
		if err := arrayEfficiencyTemperatureCoeffMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorArrayPackingFactor {
		if err := arrayPackingFactorMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorIAM {
		if err := iamMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorEOL {
		if err := eolMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorLineLoss {
		if err := lineLossMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorDesignMargin {
		if err := designMarginMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorBodyRadiatorConductance {
		if err := bodyRadiatorConductanceMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorArrayBodyConductance {
		if err := arrayBodyConductanceMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorArraySolarAbsorptance {
		if err := arraySolarAbsorptanceMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorArraySubstrateSolarAbsorptance {
		if err := arraySubstrateSolarAbsorptanceMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorArrayIREmissivity {
		if err := arrayIREmissivityMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorBodySolarAbsorptance {
		if err := bodySolarAbsorptanceMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorBodyIREmissivity {
		if err := bodyIREmissivityMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorBatteryUsableFraction {
		if err := batteryUsableFractionMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorBatteryChargeDischargeEfficiency {
		if err := batteryChargeDischargeEfficiencyMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorEclipseLoad {
		if err := eclipseLoadJoulesMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorSunlitLoad {
		if err := sunlitLoadMarginMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorSolarDeclination {
		if err := solarDeclinationMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorAlbedo {
		if err := albedoMoved(cmp); err != nil {
			return Comparison{}, err
		}
	}
	if factor == FactorEarthIR {
		if err := earthIRMoved(cmp); err != nil {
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

// radiatorEnvelopeMoved 要求温度包络的低值和高值都出现可读差值。
// 可读是指绝对差至少 1 K。差值为 0 时不发布这一单因素。
func radiatorEnvelopeMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.BodyTemperatureNames(), "散热面积"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "散热面积"); err != nil {
		return err
	}
	if len(cmp.UnchangedQuantities) == 0 {
		return fmt.Errorf("散热面积对照没有写明不变的发电、功率裕度和地影焦耳")
	}
	return nil
}

func factorPath(factor string) string {
	switch factor {
	case FactorAltitude:
		return "orbit.altitude_m.value"
	case FactorLTAN:
		return "orbit.nodal_local_time_h.value"
	case FactorAttitude:
		return "assumptions.attitude_mode.mode"
	case FactorArrayPointing:
		return "assumptions.array_pointing.mode"
	case FactorBatteryCapacity:
		return "assumptions.battery.energy_capacity_j.value"
	case FactorBatteryUsableFraction:
		return BatteryUsableFractionPath
	case FactorBatteryChargeDischargeEfficiency:
		return BatteryChargeDischargeEfficiencyPath
	case FactorRadiatorArea:
		return "radiators[0].width_m"
	case FactorRadiatorEmissivity:
		return RadiatorEmissivityPath
	case FactorRadiatorSolarAbsorptance:
		return RadiatorSolarAbsorptancePath
	case FactorArrayArea:
		return ArrayWidthPath
	case FactorArrayCellEfficiency:
		return ArrayCellEfficiencyPath
	case FactorArrayEfficiencyTemperatureCoeff:
		return ArrayEfficiencyTemperatureCoeffPath
	case FactorArrayPackingFactor:
		return ArrayPackingFactorPath
	case FactorIAM:
		return IamB0Path
	case FactorEOL:
		return EOLDegradationPath
	case FactorLineLoss:
		return LineLossFractionPath
	case FactorDesignMargin:
		return DesignMarginFractionPath
	case FactorBodyRadiatorConductance:
		return BodyRadiatorConductancePath
	case FactorArrayBodyConductance:
		return ArrayBodyConductancePath
	case FactorArraySolarAbsorptance:
		return ArraySolarAbsorptancePath
	case FactorArraySubstrateSolarAbsorptance:
		return ArraySubstrateSolarAbsorptancePath
	case FactorArrayIREmissivity:
		return ArrayIREmissivityPath
	case FactorBodySolarAbsorptance:
		return BodySolarAbsorptancePath
	case FactorBodyIREmissivity:
		return BodyIREmissivityPath
	case FactorEclipseLoad:
		return EclipseLoadPath
	case FactorSunlitLoad:
		return SunlitLoadPath
	case FactorSolarDeclination:
		return SolarDeclinationPath
	case FactorAlbedo:
		return AlbedoPath
	case FactorEarthIR:
		return EarthIRPath
	default:
		return ""
	}
}

// albedoFactor 确认 other 只提供新的假定地球反照率。
// 无量纲，来源类别必须与初态相同。轨道、光照、几何和光学属性保持初态。
func albedoFactor(base, other core.Scheme) error {
	left := base.Assumptions.Albedo
	right := other.Assumptions.Albedo
	if left.Unit != "1" || right.Unit != left.Unit {
		return fmt.Errorf("反照率单位不一致，不能只改数值")
	}
	if left.Source != right.Source {
		return fmt.Errorf("反照率的来源类别不一致，不能只改数值")
	}
	if left.Value == right.Value {
		return fmt.Errorf("反照率没有变化")
	}
	if right.Value <= 0 || right.Value > 1 {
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
	if err := requireEitherEndMoved(cmp, ledger.TemperatureNames(), "反照率"); err != nil {
		return err
	}
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("反照率不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// earthIRFactor 确认 other 只提供新的假定地球红外通量。
// 单位 W/m2，来源类别必须与初态相同，数值必须为正。轨道、光照、几何和光学属性保持初态。
func earthIRFactor(base, other core.Scheme) error {
	left := base.Assumptions.EarthIRWM2
	right := other.Assumptions.EarthIRWM2
	if left.Unit != "W/m2" || right.Unit != left.Unit {
		return fmt.Errorf("地球红外通量单位不一致，不能只改数值")
	}
	if left.Source != right.Source {
		return fmt.Errorf("地球红外通量的来源类别不一致，不能只改数值")
	}
	if left.Value == right.Value {
		return fmt.Errorf("地球红外通量没有变化")
	}
	if right.Value <= 0 {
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
	if err := requireEitherEndMoved(cmp, ledger.TemperatureNames(), "地球红外通量"); err != nil {
		return err
	}
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("地球红外通量不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// solarDeclinationFactor 确认 other 只提供新的太阳赤纬数值。
// 单位必须是 rad，来源类别必须与初态相同。这一赤纬不是精密星历，也不带历元。
func solarDeclinationFactor(base, other core.Scheme) error {
	left := base.Assumptions.SolarDeclinationRad
	right := other.Assumptions.SolarDeclinationRad
	if left.Unit != "rad" || right.Unit != left.Unit {
		return fmt.Errorf("太阳赤纬单位不一致，不能只改数值")
	}
	if left.Source != right.Source {
		return fmt.Errorf("太阳赤纬的来源类别不一致，不能只改数值")
	}
	if left.Value == right.Value {
		return fmt.Errorf("太阳赤纬没有变化")
	}
	return nil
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

// sunlitLoadFactor 确认 other 只提供新的日照区间负载数值。
// 单位和来源类别必须与初态相同。说明文字不参与分类。
func sunlitLoadFactor(base, other core.Scheme) error {
	left := base.Assumptions.SunlitLoadW
	right := other.Assumptions.SunlitLoadW
	if left.Unit != right.Unit {
		return fmt.Errorf("日照负载单位不一致，不能只改数值")
	}
	if left.Source != right.Source {
		return fmt.Errorf("日照负载的来源类别不一致，不能只改数值")
	}
	if left.Value == right.Value {
		return fmt.Errorf("日照区间负载没有变化")
	}
	return nil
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
	for _, name := range []string{"array_generation_w", "generated_power_w"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("日照负载不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("日照负载不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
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
	left := base.Assumptions.EclipseLoadW
	right := other.Assumptions.EclipseLoadW
	if left.Unit != right.Unit {
		return fmt.Errorf("地影负载单位不一致，不能只改数值")
	}
	if left.Source != right.Source {
		return fmt.Errorf("地影负载的来源类别不一致，不能只改数值")
	}
	if left.Value == right.Value {
		return fmt.Errorf("地影区间负载没有变化")
	}
	return nil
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
	leftCap := base.Assumptions.Battery.EnergyCapacityJ
	rightCap := other.Assumptions.Battery.EnergyCapacityJ
	if leftCap.Value != rightCap.Value || leftCap.Unit != rightCap.Unit || leftCap.Source != rightCap.Source {
		return fmt.Errorf("蓄电池容量不一致，不能只改可用比例")
	}
	if base.Assumptions.Battery.ChargeDischargeEfficiency != other.Assumptions.Battery.ChargeDischargeEfficiency {
		return fmt.Errorf("充放电效率不一致，不能只改可用比例")
	}
	left := base.Assumptions.Battery.UsableFraction
	right := other.Assumptions.Battery.UsableFraction
	if left.Unit != right.Unit {
		return fmt.Errorf("可用比例单位不一致，不能只改数值")
	}
	if left.Source != right.Source {
		return fmt.Errorf("可用比例的来源类别不一致，不能只改数值")
	}
	if left.Value == right.Value {
		return fmt.Errorf("可用比例没有变化")
	}
	return nil
}

// batteryChargeDischargeEfficiencyFactor 确认 other 只提供新的充放电效率。
// 单位和来源类别必须与初态相同。容量和可用比例的数值、单位和来源必须相同。
// 说明文字不参与分类。现有账只有可用能量这一处可以乘入这一效率。
func batteryChargeDischargeEfficiencyFactor(base, other core.Scheme) error {
	leftCap := base.Assumptions.Battery.EnergyCapacityJ
	rightCap := other.Assumptions.Battery.EnergyCapacityJ
	if leftCap.Value != rightCap.Value || leftCap.Unit != rightCap.Unit || leftCap.Source != rightCap.Source {
		return fmt.Errorf("蓄电池容量不一致，不能只改充放电效率")
	}
	leftFraction := base.Assumptions.Battery.UsableFraction
	rightFraction := other.Assumptions.Battery.UsableFraction
	if leftFraction.Value != rightFraction.Value || leftFraction.Unit != rightFraction.Unit || leftFraction.Source != rightFraction.Source {
		return fmt.Errorf("可用比例不一致，不能只改充放电效率")
	}
	left := base.Assumptions.Battery.ChargeDischargeEfficiency
	right := other.Assumptions.Battery.ChargeDischargeEfficiency
	if left.Unit != right.Unit {
		return fmt.Errorf("充放电效率单位不一致，不能只改数值")
	}
	if left.Source != right.Source {
		return fmt.Errorf("充放电效率的来源类别不一致，不能只改数值")
	}
	if left.Value == right.Value {
		return fmt.Errorf("充放电效率没有变化")
	}
	return nil
}

// batteryChargeDischargeEfficiencyMoved 要求可用能量和地影能量余量都出现至少 1 J 的绝对差。
// 这一效率已经把容量乘可用比例再乘效率，读成可用能量。它不进入瓦特账或温度包络。
// 不用 1 W 或 1 K 当作发表门槛。发电、功率裕度、温度包络、地影负载抽取和地影发电必须差值为 0，
// 并已列入 unchanged_quantities。日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
func batteryChargeDischargeEfficiencyMoved(cmp Comparison) error {
	for _, name := range []string{"battery_usable_energy_j", "eclipse_energy_margin_j"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableJoule {
			return fmt.Errorf("充放电效率没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{
		"array_generation_w",
		"generated_power_w",
		"power_margin_w",
		"eclipse_load_energy_j",
		"eclipse_generation_energy_j",
	} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("充放电效率不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.TemperatureNames(), "充放电效率"); err != nil {
		return err
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// batteryUsableFractionMoved 要求可用能量和地影能量余量都出现至少 1 J 的绝对差。
// 这一比例已经把容量读成可用能量，不进入瓦特账或温度包络。
// 发电、功率裕度、温度包络、地影负载抽取和地影发电必须差值为 0，并已列入 unchanged_quantities。
// 日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
// 瓦特绝对差不到 1 W、温度端绝对差不到 1 K 时，仍以焦耳差发表；差得不够的焦耳对照拒绝发表。
func batteryUsableFractionMoved(cmp Comparison) error {
	for _, name := range []string{"battery_usable_energy_j", "eclipse_energy_margin_j"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableJoule {
			return fmt.Errorf("可用比例没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{
		"array_generation_w",
		"generated_power_w",
		"power_margin_w",
		"eclipse_load_energy_j",
		"eclipse_generation_energy_j",
	} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("可用比例不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.TemperatureNames(), "可用比例"); err != nil {
		return err
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// arrayWidthPaths 是每一翼 width_m 的路径，按对照分类使用的顺序排列。
func arrayWidthPaths(n int) []string {
	paths := make([]string, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("solar_arrays[%d].width_m", i)
	}
	slices.Sort(paths)
	return paths
}

// arrayCellEfficiencyPaths 是每一翼 cell_efficiency 的路径，按对照分类使用的顺序排列。
func arrayCellEfficiencyPaths(n int) []string {
	paths := make([]string, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("solar_arrays[%d].cell_efficiency", i)
	}
	slices.Sort(paths)
	return paths
}

// arrayCellEfficiencyMoved 要求轨道平均发电和功率裕度都出现至少 1 W 的绝对差。
// 四项地影焦耳必须差值为 0，并已列入 unchanged_quantities。
// 温度包络差值为 0 时必须列入不变的量；有差值时留在对照表。
func arrayCellEfficiencyMoved(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableWatt {
			return fmt.Errorf("电池效率没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("电池效率不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "这一因素"); err != nil {
		return err
	}
	return accountEnds(cmp, ledger.ArrayTemperatureNames())
}

// arrayCellEfficiencyFactor 确认 other 只提供发电表面的新共同电池效率。
// 无量纲，来源类别必须与初态相同。两翼效率必须相同，不是两个独立数值。
// 装填因子、太阳吸收率、宽度、高度、厚度、法向和其余几何或光学属性保持初态。
func arrayCellEfficiencyFactor(base, other core.Scheme) error {
	if len(base.SolarArrays) == 0 || len(other.SolarArrays) == 0 {
		return fmt.Errorf("没有发电表面，不能只改电池效率")
	}
	if len(base.SolarArrays) != len(other.SolarArrays) {
		return fmt.Errorf("发电表面数量不一致，不能只改共同电池效率")
	}
	baseEfficiency := base.SolarArrays[0].CellEfficiency
	otherEfficiency := other.SolarArrays[0].CellEfficiency
	sawChange := false
	sawSame := false
	for i := range base.SolarArrays {
		left := base.SolarArrays[i]
		right := other.SolarArrays[i]
		if left.CellEfficiency != baseEfficiency || right.CellEfficiency != otherEfficiency {
			return fmt.Errorf("两翼电池效率不相同，不能改成两个独立数值")
		}
		if left.CellEfficiency == right.CellEfficiency {
			sawSame = true
		} else {
			sawChange = true
		}
		right.CellEfficiency = left.CellEfficiency
		if left != right {
			return fmt.Errorf("除发电表面的共同电池效率外还有几何或光学差异，不能只改电池效率")
		}
	}
	if !sawChange {
		return fmt.Errorf("电池效率没有变化")
	}
	if sawSame {
		return fmt.Errorf("各翼电池效率必须一起改变，不能只改其中一翼")
	}
	return nil
}

// arrayEfficiencyTemperatureCoeffPaths 是每一翼效率温度系数的路径，按对照分类使用的顺序排列。
func arrayEfficiencyTemperatureCoeffPaths(n int) []string {
	paths := make([]string, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("solar_arrays[%d].efficiency_temperature_coeff_per_k", i)
	}
	slices.Sort(paths)
	return paths
}

// iamMoved 要求轨道平均发电和功率裕度都出现至少 1 W 的绝对差。
// 帆板温度可以随直射残差移动。本体温度和四项地影焦耳保持不变。
// 两侧都缺失的温度端不写成不变。
func iamMoved(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableWatt {
			return fmt.Errorf("入射角修正没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("入射角修正不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "入射角修正"); err != nil {
		return err
	}
	if err := accountEnds(cmp, ledger.ArrayTemperatureNames()); err != nil {
		return err
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// iamFactor 确认 other 提供一个不同的入射角修正系数。
// 无量纲，来源 assumed，范围 [0, 5]。0 是关闭。
func iamFactor(base, other core.Scheme) error {
	left := base.Assumptions.IamB0
	right := other.Assumptions.IamB0
	if math.IsNaN(right) || math.IsInf(right, 0) || right < 0 || right > core.IamB0Max {
		return fmt.Errorf("入射角修正系数必须在 [0, 5]")
	}
	if left == right {
		return fmt.Errorf("入射角修正系数没有变化")
	}
	return nil
}

// eolMoved 要求轨道平均发电和功率裕度都出现至少 1 W 的绝对差。
// 帆板温度可以随电池区残差移动。本体温度和四项地影焦耳保持不变。
// 两侧都缺失的温度端不写成不变。
func eolMoved(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableWatt {
			return fmt.Errorf("寿命末期退化没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("寿命末期退化不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "寿命末期退化"); err != nil {
		return err
	}
	if err := accountEnds(cmp, ledger.ArrayTemperatureNames()); err != nil {
		return err
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// eolFactor 确认 other 提供一个不同的寿命末期退化分数。
// 无量纲，来源 assumed，范围 [0, 1)。0 是寿初。
func eolFactor(base, other core.Scheme) error {
	left := base.Assumptions.EOLDegradation
	right := other.Assumptions.EOLDegradation
	if math.IsNaN(right) || math.IsInf(right, 0) || right < 0 || right >= 1 {
		return fmt.Errorf("寿命末期退化分数必须在 [0, 1)")
	}
	if left == right {
		return fmt.Errorf("寿命末期退化分数没有变化")
	}
	return nil
}

// lineLossMoved 要求轨道平均发电和功率裕度都出现至少 1 W 的绝对差。
// 温度包络和四项地影焦耳保持不变。两侧都缺失的温度端不写成不变。
func lineLossMoved(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableWatt {
			return fmt.Errorf("线损没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("线损不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "线损"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "线损"); err != nil {
		return err
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// designMarginMoved 要求轨道平均发电和功率裕度都出现至少 1 W 的绝对差。
// 温度包络和四项地影焦耳保持不变。两侧都缺失的温度端不写成不变。
func designMarginMoved(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableWatt {
			return fmt.Errorf("设计裕度没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("设计裕度不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "设计裕度"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "设计裕度"); err != nil {
		return err
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// bodyRadiatorConductanceMoved 要求本体节点两端都至少差 1 K。
// 帆板节点、发电、功率裕度和地影焦耳保持不变。散热节点只在导热为正的一侧出现，不写成 0 K，也不写成不变。
func bodyRadiatorConductanceMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.BodyTemperatureNames(), "本体到散热面导热"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "本体到散热面导热"); err != nil {
		return err
	}
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("本体到散热面导热不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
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
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// bodyRadiatorConductanceFactor 确认 other 提供一个不同的本体到散热面导热。
// 单位 W/K，来源 assumed，范围 [0, 20]。0 是关闭。
// arrayBodyConductanceMoved 要求本体节点和帆板节点的两端都至少差 1 K。
// 发电、功率裕度和地影焦耳保持不变。这一因素不拆出散热节点。
func arrayBodyConductanceMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.BodyTemperatureNames(), "帆板到本体导热"); err != nil {
		return err
	}
	if err := requireBothEndsMoved(cmp, ledger.ArrayTemperatureNames(), "帆板到本体导热"); err != nil {
		return err
	}
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("帆板到本体导热不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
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
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// arrayBodyConductanceFactor 确认 other 提供一个不同的帆板到本体导热。
// 单位 W/K，来源 assumed，范围 [0, 20]。0 是关闭。
func arrayBodyConductanceFactor(base, other core.Scheme) error {
	left := base.Assumptions.ArrayBodyConductanceWPerK
	right := other.Assumptions.ArrayBodyConductanceWPerK
	if math.IsNaN(right) || math.IsInf(right, 0) || right < 0 || right > core.ArrayBodyConductanceMaxWPerK {
		return fmt.Errorf("帆板到本体导热必须在 [0, 20]，单位 W/K")
	}
	if left == right {
		return fmt.Errorf("帆板到本体导热没有变化")
	}
	return nil
}

func bodyRadiatorConductanceFactor(base, other core.Scheme) error {
	left := base.Assumptions.BodyRadiatorConductanceWPerK
	right := other.Assumptions.BodyRadiatorConductanceWPerK
	if math.IsNaN(right) || math.IsInf(right, 0) || right < 0 || right > core.BodyRadiatorConductanceMaxWPerK {
		return fmt.Errorf("本体到散热面导热必须在 [0, 20]，单位 W/K")
	}
	if left == right {
		return fmt.Errorf("本体到散热面导热没有变化")
	}
	return nil
}

// designMarginFactor 确认 other 提供一个不同的设计裕度分数。
// 无量纲，来源 assumed，范围 [0, 1)。0 是关闭。
func designMarginFactor(base, other core.Scheme) error {
	left := base.Assumptions.DesignMarginFraction
	right := other.Assumptions.DesignMarginFraction
	if math.IsNaN(right) || math.IsInf(right, 0) || right < 0 || right >= 1 {
		return fmt.Errorf("设计裕度分数必须在 [0, 1)")
	}
	if left == right {
		return fmt.Errorf("设计裕度分数没有变化")
	}
	return nil
}

// lineLossFactor 确认 other 提供一个不同的线损分数。
// 无量纲，来源 assumed，范围 [0, 1)。0 是关闭。
func lineLossFactor(base, other core.Scheme) error {
	left := base.Assumptions.LineLossFraction
	right := other.Assumptions.LineLossFraction
	if math.IsNaN(right) || math.IsInf(right, 0) || right < 0 || right >= 1 {
		return fmt.Errorf("线损分数必须在 [0, 1)")
	}
	if left == right {
		return fmt.Errorf("线损分数没有变化")
	}
	return nil
}

// arrayEfficiencyTemperatureCoeffMoved 要求轨道平均发电和功率裕度都出现至少 1 W 的绝对差。
// 温度包络应保持常效率残差的结果：有数且差值为 0 的端列入不变的量，两侧都缺失的端不写成不变。
// 四项地影焦耳差值为 0。日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
func arrayEfficiencyTemperatureCoeffMoved(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableWatt {
			return fmt.Errorf("效率温度系数没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("效率温度系数不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "效率温度系数"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "效率温度系数"); err != nil {
		return err
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// arrayEfficiencyTemperatureCoeffFactor 确认 other 只提供发电表面的新共同效率温度系数。
// 单位 1/K，范围 [-0.006, 0]，来源类别必须与初态相同。两翼必须相同。
func arrayEfficiencyTemperatureCoeffFactor(base, other core.Scheme) error {
	if len(base.SolarArrays) == 0 || len(other.SolarArrays) == 0 {
		return fmt.Errorf("没有发电表面，不能只改效率温度系数")
	}
	if len(base.SolarArrays) != len(other.SolarArrays) {
		return fmt.Errorf("发电表面数量不一致，不能只改共同效率温度系数")
	}
	baseCoeff := base.SolarArrays[0].EfficiencyTemperatureCoeffPerK
	otherCoeff := other.SolarArrays[0].EfficiencyTemperatureCoeffPerK
	sawChange := false
	sawSame := false
	for i := range base.SolarArrays {
		left := base.SolarArrays[i]
		right := other.SolarArrays[i]
		if left.EfficiencyTemperatureCoeffPerK != baseCoeff || right.EfficiencyTemperatureCoeffPerK != otherCoeff {
			return fmt.Errorf("两翼效率温度系数不相同，不能改成两个独立数值")
		}
		if left.EfficiencyTemperatureCoeffPerK == right.EfficiencyTemperatureCoeffPerK {
			sawSame = true
		} else {
			sawChange = true
		}
		right.EfficiencyTemperatureCoeffPerK = left.EfficiencyTemperatureCoeffPerK
		if left != right {
			return fmt.Errorf("除发电表面的共同效率温度系数外还有几何或光学差异，不能只改效率温度系数")
		}
	}
	if !sawChange {
		return fmt.Errorf("效率温度系数没有变化")
	}
	if sawSame {
		return fmt.Errorf("各翼效率温度系数必须一起改变，不能只改其中一翼")
	}
	return nil
}

// arrayPackingFactorPaths 是每一翼 packing_factor 的路径，按对照分类使用的顺序排列。
func arrayPackingFactorPaths(n int) []string {
	paths := make([]string, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("solar_arrays[%d].packing_factor", i)
	}
	slices.Sort(paths)
	return paths
}

// arrayPackingFactorMoved 要求轨道平均发电和功率裕度都出现至少 1 W 的绝对差。
// 四项地影焦耳必须差值为 0，并已列入 unchanged_quantities。
// 温度包络差值为 0 时必须列入不变的量；有差值时留在对照表。
func arrayPackingFactorMoved(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableWatt {
			return fmt.Errorf("装填因子没有让 %s 出现可读差值", name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("装填因子不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	if err := requireNodeStays(cmp, ledger.BodyTemperatureNames(), "这一因素"); err != nil {
		return err
	}
	return accountEnds(cmp, ledger.ArrayTemperatureNames())
}

// arrayPackingFactorFactor 确认 other 只提供发电表面的新共同装填因子。
// 无量纲，来源类别必须与初态相同。两翼装填因子必须相同，不是两个独立数值。
// 电池效率、太阳吸收率、宽度、高度、厚度、法向和其余几何或光学属性保持初态。
func arrayPackingFactorFactor(base, other core.Scheme) error {
	if len(base.SolarArrays) == 0 || len(other.SolarArrays) == 0 {
		return fmt.Errorf("没有发电表面，不能只改装填因子")
	}
	if len(base.SolarArrays) != len(other.SolarArrays) {
		return fmt.Errorf("发电表面数量不一致，不能只改共同装填因子")
	}
	basePacking := base.SolarArrays[0].PackingFactor
	otherPacking := other.SolarArrays[0].PackingFactor
	sawChange := false
	sawSame := false
	for i := range base.SolarArrays {
		left := base.SolarArrays[i]
		right := other.SolarArrays[i]
		if left.PackingFactor != basePacking || right.PackingFactor != otherPacking {
			return fmt.Errorf("两翼装填因子不相同，不能改成两个独立数值")
		}
		if left.PackingFactor == right.PackingFactor {
			sawSame = true
		} else {
			sawChange = true
		}
		right.PackingFactor = left.PackingFactor
		if left != right {
			return fmt.Errorf("除发电表面的共同装填因子外还有几何或光学差异，不能只改装填因子")
		}
	}
	if !sawChange {
		return fmt.Errorf("装填因子没有变化")
	}
	if sawSame {
		return fmt.Errorf("各翼装填因子必须一起改变，不能只改其中一翼")
	}
	return nil
}

// arraySolarAbsorptancePaths 是每一翼 solar_absorptance 的路径，按对照分类使用的顺序排列。
func arraySolarAbsorptancePaths(n int) []string {
	paths := make([]string, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("solar_arrays[%d].solar_absorptance", i)
	}
	slices.Sort(paths)
	return paths
}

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

// arraySolarAbsorptanceFactor 确认 other 只提供发电表面的新共同太阳吸收率。
// 无量纲，来源类别必须与初态相同。两翼吸收率必须相同，不是两个独立数值。
// 电池效率、装填因子、红外发射率、宽度、高度、厚度、法向和其余几何保持初态。
// 这一吸收率是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照，这里不另造热项。
func arraySolarAbsorptanceFactor(base, other core.Scheme) error {
	if len(base.SolarArrays) == 0 || len(other.SolarArrays) == 0 {
		return fmt.Errorf("没有发电表面，不能只改太阳吸收率")
	}
	if len(base.SolarArrays) != len(other.SolarArrays) {
		return fmt.Errorf("发电表面数量不一致，不能只改共同太阳吸收率")
	}
	baseAbsorptance := base.SolarArrays[0].SolarAbsorptance
	otherAbsorptance := other.SolarArrays[0].SolarAbsorptance
	sawChange := false
	sawSame := false
	for i := range base.SolarArrays {
		left := base.SolarArrays[i]
		right := other.SolarArrays[i]
		if left.SolarAbsorptance != baseAbsorptance || right.SolarAbsorptance != otherAbsorptance {
			return fmt.Errorf("两翼太阳吸收率不相同，不能改成两个独立数值")
		}
		if left.SolarAbsorptance == right.SolarAbsorptance {
			sawSame = true
		} else {
			sawChange = true
		}
		right.SolarAbsorptance = left.SolarAbsorptance
		if left != right {
			return fmt.Errorf("除发电表面的共同太阳吸收率外还有几何或光学差异，不能只改太阳吸收率")
		}
	}
	if !sawChange {
		return fmt.Errorf("太阳吸收率没有变化")
	}
	if sawSame {
		return fmt.Errorf("各翼太阳吸收率必须一起改变，不能只改其中一翼")
	}
	return nil
}

// arraySubstrateSolarAbsorptancePaths 是每一翼 substrate_solar_absorptance 的路径，按对照分类使用的顺序排列。
func arraySubstrateSolarAbsorptancePaths(n int) []string {
	paths := make([]string, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("solar_arrays[%d].substrate_solar_absorptance", i)
	}
	slices.Sort(paths)
	return paths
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
		listed := slices.Contains(cmp.UnchangedQuantities, name)
		if diff == 0 && !listed {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
		if diff != 0 && listed {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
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
		listed := slices.Contains(cmp.UnchangedQuantities, name)
		if diff == 0 && !listed {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
		if diff != 0 && listed {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// arraySubstrateSolarAbsorptanceFactor 确认 other 只提供发电表面的新共同基板太阳吸收率。
// 无量纲，来源类别必须与初态相同。两翼必须相同，不是两个独立数值。
// 电池效率、装填因子、太阳吸收率、红外发射率、宽度、高度、厚度、法向和其余几何保持初态。
func arraySubstrateSolarAbsorptanceFactor(base, other core.Scheme) error {
	if len(base.SolarArrays) == 0 || len(other.SolarArrays) == 0 {
		return fmt.Errorf("没有发电表面，不能只改基板太阳吸收率")
	}
	if len(base.SolarArrays) != len(other.SolarArrays) {
		return fmt.Errorf("发电表面数量不一致，不能只改共同基板太阳吸收率")
	}
	baseAbsorptance := base.SolarArrays[0].SubstrateSolarAbsorptance
	otherAbsorptance := other.SolarArrays[0].SubstrateSolarAbsorptance
	sawChange := false
	sawSame := false
	for i := range base.SolarArrays {
		left := base.SolarArrays[i]
		right := other.SolarArrays[i]
		if left.SubstrateSolarAbsorptance != baseAbsorptance || right.SubstrateSolarAbsorptance != otherAbsorptance {
			return fmt.Errorf("两翼基板太阳吸收率不相同，不能改成两个独立数值")
		}
		if left.SubstrateSolarAbsorptance == right.SubstrateSolarAbsorptance {
			sawSame = true
		} else {
			sawChange = true
		}
		right.SubstrateSolarAbsorptance = left.SubstrateSolarAbsorptance
		if left != right {
			return fmt.Errorf("除发电表面的共同基板太阳吸收率外还有几何或光学差异，不能只改基板太阳吸收率")
		}
	}
	if !sawChange {
		return fmt.Errorf("基板太阳吸收率没有变化")
	}
	if sawSame {
		return fmt.Errorf("各翼基板太阳吸收率必须一起改变，不能只改其中一翼")
	}
	return nil
}

// arrayGenerationMoved 要求轨道平均发电和功率裕度都出现可读差值。
// 可读是指绝对差至少 1 W。差得不够时不发布这一单因素。
func arrayGenerationMoved(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableWatt {
			return fmt.Errorf("帆板面积没有让 %s 出现可读差值", name)
		}
	}
	return nil
}

// arrayWidthFactor 确认 other 只提供发电表面的新共同宽度。
// 面积是 width_m 乘 height_m。高度保持初态。两翼宽度必须相同，不是两个独立尺寸。
func arrayWidthFactor(base, other core.Scheme) error {
	if len(base.SolarArrays) == 0 || len(other.SolarArrays) == 0 {
		return fmt.Errorf("没有发电表面，不能只改面积")
	}
	if len(base.SolarArrays) != len(other.SolarArrays) {
		return fmt.Errorf("发电表面数量不一致，不能只改共同宽度")
	}
	baseWidth := base.SolarArrays[0].WidthM
	otherWidth := other.SolarArrays[0].WidthM
	sawChange := false
	sawSame := false
	for i := range base.SolarArrays {
		left := base.SolarArrays[i]
		right := other.SolarArrays[i]
		if left.LengthUnit != right.LengthUnit {
			return fmt.Errorf("帆板长度单位不一致，不能只改宽度")
		}
		if left.HeightM != right.HeightM {
			return fmt.Errorf("帆板高度不一致，不能只改决定面积的宽度")
		}
		if left.Source != right.Source {
			return fmt.Errorf("帆板的来源类别不一致，不能只改宽度")
		}
		if left.WidthM != baseWidth || right.WidthM != otherWidth {
			return fmt.Errorf("两翼宽度不相同，不能改成两个独立尺寸")
		}
		if left.WidthM == right.WidthM {
			sawSame = true
		} else {
			sawChange = true
		}
		right.WidthM = left.WidthM
		if left != right {
			return fmt.Errorf("除发电表面的共同宽度外还有几何或光学差异，不能只改面积")
		}
	}
	if !sawChange {
		return fmt.Errorf("帆板宽度没有变化")
	}
	if sawSame {
		return fmt.Errorf("各翼宽度必须一起改变，不能只改其中一翼")
	}
	return nil
}

// radiatorEmissivityEnvelopeMoved 要求温度包络的低值和高值都出现可读差值。
// 可读是指绝对差至少 1 K，与 radiator_area 同一用意。差得不够时不发布这一单因素。
// 发电、功率裕度和地影焦耳若差值为 0，已经写在 unchanged_quantities；有差值的量留在对照表里。
func radiatorEmissivityEnvelopeMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.BodyTemperatureNames(), "散热发射率"); err != nil {
		return err
	}
	return requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "散热发射率")
}

// radiatorEmissivityFactor 确认 other 只提供第一块散热面的新红外发射率。
// 太阳吸收率、宽度、高度、法向和其余光学或几何属性必须与初态相同。
func radiatorEmissivityFactor(base, other core.Scheme) error {
	if len(base.Radiators) == 0 || len(other.Radiators) == 0 {
		return fmt.Errorf("没有散热面，不能只改红外发射率")
	}
	if len(base.Radiators) != len(other.Radiators) {
		return fmt.Errorf("散热面数量不一致，不能只改第一块的红外发射率")
	}
	for i := range base.Radiators {
		left := base.Radiators[i]
		right := other.Radiators[i]
		if i == 0 {
			if left.LengthUnit != right.LengthUnit {
				return fmt.Errorf("散热面长度单位不一致，不能只改红外发射率")
			}
			if left.WidthM != right.WidthM || left.HeightM != right.HeightM {
				return fmt.Errorf("散热面尺寸不一致，不能只改红外发射率")
			}
			if left.SolarAbsorptance != right.SolarAbsorptance {
				return fmt.Errorf("太阳吸收率不一致，不能只改红外发射率")
			}
			if left.NormalBody != right.NormalBody {
				return fmt.Errorf("散热面法向不一致，不能只改红外发射率")
			}
			if left.Source != right.Source {
				return fmt.Errorf("散热面的来源类别不一致，不能只改红外发射率")
			}
			if left.IREmissivity == right.IREmissivity {
				return fmt.Errorf("红外发射率没有变化")
			}
			right.IREmissivity = left.IREmissivity
		}
		if left != right {
			return fmt.Errorf("除第一块散热面的红外发射率外还有几何或光学差异，不能只改发射率")
		}
	}
	return nil
}

// radiatorSolarAbsorptanceEnvelopeMoved 要求温度包络的低值或高值出现可读差值。
// 可读是指绝对差至少 1 K。两端都达到更好，但入射余弦为 0 的冷端可以保持不变。
// 差得不够时不发布这一单因素。差值为 0 的温度端必须列入 unchanged_quantities。
// 发电、功率裕度和地影焦耳必须差值为 0，并已列入 unchanged_quantities。
func radiatorSolarAbsorptanceEnvelopeMoved(cmp Comparison) error {
	if err := requireEitherEndMoved(cmp, ledger.TemperatureNames(), "太阳吸收率"); err != nil {
		return err
	}
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		moved, present := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !present || moved != 0 {
			return fmt.Errorf("太阳吸收率不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
}

// radiatorSolarAbsorptanceFactor 确认 other 只提供第一块散热面的新太阳吸收率。
// 红外发射率、宽度、高度、法向和其余光学或几何属性必须与初态相同。
func radiatorSolarAbsorptanceFactor(base, other core.Scheme) error {
	if len(base.Radiators) == 0 || len(other.Radiators) == 0 {
		return fmt.Errorf("没有散热面，不能只改太阳吸收率")
	}
	if len(base.Radiators) != len(other.Radiators) {
		return fmt.Errorf("散热面数量不一致，不能只改第一块的太阳吸收率")
	}
	for i := range base.Radiators {
		left := base.Radiators[i]
		right := other.Radiators[i]
		if i == 0 {
			if left.LengthUnit != right.LengthUnit {
				return fmt.Errorf("散热面长度单位不一致，不能只改太阳吸收率")
			}
			if left.WidthM != right.WidthM || left.HeightM != right.HeightM {
				return fmt.Errorf("散热面尺寸不一致，不能只改太阳吸收率")
			}
			if left.IREmissivity != right.IREmissivity {
				return fmt.Errorf("红外发射率不一致，不能只改太阳吸收率")
			}
			if left.NormalBody != right.NormalBody {
				return fmt.Errorf("散热面法向不一致，不能只改太阳吸收率")
			}
			if left.Source != right.Source {
				return fmt.Errorf("散热面的来源类别不一致，不能只改太阳吸收率")
			}
			if left.SolarAbsorptance == right.SolarAbsorptance {
				return fmt.Errorf("太阳吸收率没有变化")
			}
			right.SolarAbsorptance = left.SolarAbsorptance
		}
		if left != right {
			return fmt.Errorf("除第一块散热面的太阳吸收率外还有几何或光学差异，不能只改吸收率")
		}
	}
	return nil
}

// radiatorWidthFactor 确认 other 只提供第一块散热面的新宽度。
// 面积是 width_m 乘 height_m。高度保持初态，所以这一宽度是改变面积所必需的那一个几何尺寸。
func radiatorWidthFactor(base, other core.Scheme) error {
	if len(base.Radiators) == 0 || len(other.Radiators) == 0 {
		return fmt.Errorf("没有散热面，不能只改面积")
	}
	if len(base.Radiators) != len(other.Radiators) {
		return fmt.Errorf("散热面数量不一致，不能只改第一块的宽度")
	}
	for i := range base.Radiators {
		left := base.Radiators[i]
		right := other.Radiators[i]
		if i == 0 {
			if left.LengthUnit != right.LengthUnit {
				return fmt.Errorf("散热面长度单位不一致，不能只改宽度")
			}
			if left.HeightM != right.HeightM {
				return fmt.Errorf("散热面高度不一致，不能只改决定面积的宽度")
			}
			if left.Source != right.Source {
				return fmt.Errorf("散热面的来源类别不一致，不能只改宽度")
			}
			if left.WidthM == right.WidthM {
				return fmt.Errorf("散热面宽度没有变化")
			}
			right.WidthM = left.WidthM
		}
		if left != right {
			return fmt.Errorf("除第一块散热面的宽度外还有几何或光学差异，不能只改面积")
		}
	}
	return nil
}

// arrayIREmissivityPaths 是每一翼 ir_emissivity 的路径，按对照分类使用的顺序排列。
func arrayIREmissivityPaths(n int) []string {
	paths := make([]string, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("solar_arrays[%d].ir_emissivity", i)
	}
	slices.Sort(paths)
	return paths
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

// arrayIREmissivityFactor 确认 other 只提供发电表面的新共同红外发射率。
// 无量纲，范围 [0, 1]，来源类别必须与初态相同。两翼必须相同。
// 这一发射率已经进入帆板节点的热辐射，这里不另造热项。
func arrayIREmissivityFactor(base, other core.Scheme) error {
	if len(base.SolarArrays) == 0 || len(other.SolarArrays) == 0 {
		return fmt.Errorf("没有发电表面，不能只改红外发射率")
	}
	if len(base.SolarArrays) != len(other.SolarArrays) {
		return fmt.Errorf("发电表面数量不一致，不能只改共同红外发射率")
	}
	baseValue := base.SolarArrays[0].IREmissivity
	otherValue := other.SolarArrays[0].IREmissivity
	if otherValue < 0 || otherValue > 1 {
		return fmt.Errorf("帆板红外发射率必须在 [0, 1]")
	}
	sawChange := false
	sawSame := false
	for i := range base.SolarArrays {
		left := base.SolarArrays[i]
		right := other.SolarArrays[i]
		if left.IREmissivity != baseValue || right.IREmissivity != otherValue {
			return fmt.Errorf("两翼红外发射率不相同，不能改成两个独立数值")
		}
		if left.IREmissivity == right.IREmissivity {
			sawSame = true
		} else {
			sawChange = true
		}
		right.IREmissivity = left.IREmissivity
		if left != right {
			return fmt.Errorf("除发电表面的共同红外发射率外还有几何或光学差异，不能只改红外发射率")
		}
	}
	if !sawChange {
		return fmt.Errorf("红外发射率没有变化")
	}
	if sawSame {
		return fmt.Errorf("各翼红外发射率必须一起改变，不能只改其中一翼")
	}
	return nil
}

func bodySolarAbsorptancePaths(n int) []string {
	return bodyFacePaths(n, "solar_absorptance")
}

func bodyIREmissivityPaths(n int) []string {
	return bodyFacePaths(n, "ir_emissivity")
}

func bodyFacePaths(n int, field string) []string {
	paths := make([]string, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("body.faces[%d].%s", i, field)
	}
	slices.Sort(paths)
	return paths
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

func accountEnds(cmp Comparison, names []string) error {
	for _, name := range names {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !view.found {
			return fmt.Errorf("缺少 %s", name)
		}
		listed := slices.Contains(cmp.UnchangedQuantities, name)
		if !view.diffPresent {
			if listed {
				return fmt.Errorf("%s 差值缺失，却被写成不变", name)
			}
			continue
		}
		if view.diff == 0 && !listed {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
		if view.diff != 0 && listed {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	return nil
}

func temperatureContribution(cmp Comparison, names []string) (bool, error) {
	if err := accountEnds(cmp, names); err != nil {
		return false, err
	}
	for _, name := range names {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if view.diffPresent && math.Abs(view.diff) >= readableKelvin {
			return true, nil
		}
	}
	return false, nil
}

func requireBothEndsMoved(cmp Comparison, names []string, what string) error {
	for _, name := range names {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !view.found || !view.diffPresent || math.Abs(view.diff) < readableKelvin {
			return fmt.Errorf("%s没有让 %s 出现至少 1 K 的差值", what, name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	return nil
}

func requireEitherEndMoved(cmp Comparison, names []string, what string) error {
	if err := accountEnds(cmp, names); err != nil {
		return err
	}
	moved, err := temperatureContribution(cmp, names)
	if err != nil {
		return err
	}
	if !moved {
		return fmt.Errorf("%s没有让温度包络出现可读差值", what)
	}
	return nil
}

func requireNodeStays(cmp Comparison, names []string, what string) error {
	for _, name := range names {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !view.found {
			return fmt.Errorf("缺少 %s", name)
		}
		listed := slices.Contains(cmp.UnchangedQuantities, name)
		if !view.aPresent && !view.bPresent {
			if listed {
				return fmt.Errorf("%s 两侧都缺失，却被写成不变", name)
			}
			continue
		}
		if !view.diffPresent || view.diff != 0 {
			return fmt.Errorf("%s不应改动 %s", what, name)
		}
		if !listed {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	return nil
}

// opticalPowerStays 要求发电、功率裕度和地影焦耳差值为 0，并已列入不变的量。
// 日照分数、地影时长、轨道高度和合成 bus_load_w 即使差值为 0 也不改写成不变。
func opticalPowerStays(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || diff != 0 {
			return fmt.Errorf("这一光学值不应改变 %s", name)
		}
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	return nil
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
