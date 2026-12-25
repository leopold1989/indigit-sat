package application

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

// BatteryUsableFractionPath 是一次地影可用比例的授权路径。changed_inputs 只列出这一项。
// 无量纲，来源 assumed，范围 (0, 1]。它已经把容量读成可用能量。
const BatteryUsableFractionPath = "assumptions.battery.usable_fraction.value"

// BatteryChargeDischargeEfficiencyPath 是一次地影充放电效率的授权路径。changed_inputs 只列出这一项。
// 无量纲，来源 assumed，范围 (0, 1]。默认 1。现有账只有可用能量这一处可以乘入它。
const BatteryChargeDischargeEfficiencyPath = "assumptions.battery.charge_discharge_efficiency.value"

var factorPaths = map[string]string{
	FactorAltitude:                         "orbit.altitude_m.value",
	FactorLTAN:                             "orbit.nodal_local_time_h.value",
	FactorAttitude:                         "assumptions.attitude_mode.mode",
	FactorArrayPointing:                    "assumptions.array_pointing.mode",
	FactorBatteryCapacity:                  "assumptions.battery.energy_capacity_j.value",
	FactorBatteryUsableFraction:            BatteryUsableFractionPath,
	FactorBatteryChargeDischargeEfficiency: BatteryChargeDischargeEfficiencyPath,
	FactorRadiatorArea:                     "radiators[0].width_m",
	FactorRadiatorEmissivity:               RadiatorEmissivityPath,
	FactorRadiatorSolarAbsorptance:         RadiatorSolarAbsorptancePath,
	FactorArrayArea:                        ArrayWidthPath,
	FactorArrayCellEfficiency:              ArrayCellEfficiencyPath,
	FactorArrayEfficiencyTemperatureCoeff:  ArrayEfficiencyTemperatureCoeffPath,
	FactorArrayPackingFactor:               ArrayPackingFactorPath,
	FactorIAM:                              IamB0Path,
	FactorEOL:                              EOLDegradationPath,
	FactorLineLoss:                         LineLossFractionPath,
	FactorDesignMargin:                     DesignMarginFractionPath,
	FactorBodyRadiatorConductance:          BodyRadiatorConductancePath,
	FactorArrayBodyConductance:             ArrayBodyConductancePath,
	FactorArraySolarAbsorptance:            ArraySolarAbsorptancePath,
	FactorArraySubstrateSolarAbsorptance:   ArraySubstrateSolarAbsorptancePath,
	FactorArrayIREmissivity:                ArrayIREmissivityPath,
	FactorBodySolarAbsorptance:             BodySolarAbsorptancePath,
	FactorBodyIREmissivity:                 BodyIREmissivityPath,
	FactorEclipseLoad:                      EclipseLoadPath,
	FactorSunlitLoad:                       SunlitLoadPath,
	FactorSolarDeclination:                 SolarDeclinationPath,
	FactorAlbedo:                           AlbedoPath,
	FactorEarthIR:                          EarthIRPath,
}

func factorPath(factor string) string {
	return factorPaths[factor]
}
