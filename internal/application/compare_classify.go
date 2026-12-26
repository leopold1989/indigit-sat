package application

import (
	"slices"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func classify(a, b core.Scheme, changed []string) (string, string) {
	if len(changed) == 0 {
		return ClassNone, ""
	}
	if len(changed) == 1 && tradeInput(changed[0]) {
		return ClassSingleFactor, changed[0]
	}
	if sharedArrayWidthChange(a, b, changed) {
		return ClassSingleFactor, ArrayWidthPath
	}
	for _, item := range sharedArrayFactors {
		if sharedArrayFieldChange(a, b, changed, item.field, item.pick) {
			return ClassSingleFactor, item.path
		}
	}
	if sharedBodySolarAbsorptanceChange(a, b, changed) {
		return ClassSingleFactor, BodySolarAbsorptancePath
	}
	if sharedBodyIREmissivityChange(a, b, changed) {
		return ClassSingleFactor, BodyIREmissivityPath
	}
	return ClassScheme, ""
}

func sharedBodySolarAbsorptanceChange(a, b core.Scheme, changed []string) bool {
	return sharedBodyFaceChange(a, b, changed, func(face core.BodyFace) float64 { return face.SolarAbsorptance }, bodySolarAbsorptancePaths)
}

func sharedBodyIREmissivityChange(a, b core.Scheme, changed []string) bool {
	return sharedBodyFaceChange(a, b, changed, func(face core.BodyFace) float64 { return face.IREmissivity }, bodyIREmissivityPaths)
}

func sharedBodyFaceChange(a, b core.Scheme, changed []string, pick func(core.BodyFace) float64, paths func(int) []string) bool {
	n := len(a.Body.Faces)
	if n == 0 || n != len(b.Body.Faces) || !slices.Equal(changed, paths(n)) {
		return false
	}
	baseValue := pick(a.Body.Faces[0])
	otherValue := pick(b.Body.Faces[0])
	if baseValue == otherValue {
		return false
	}
	for i := range a.Body.Faces {
		if pick(a.Body.Faces[i]) != baseValue || pick(b.Body.Faces[i]) != otherValue {
			return false
		}
	}
	return true
}

type arrayShare struct {
	path  string
	field string
	pick  func(core.SolarArray) float64
}

// sharedArrayFactors 的顺序与原先逐个判断相同。各因素看的路径不同，只有一项能成立。
var sharedArrayFactors = []arrayShare{
	{ArrayCellEfficiencyPath, "cell_efficiency", func(a core.SolarArray) float64 { return a.CellEfficiency }},
	{ArrayEfficiencyTemperatureCoeffPath, "efficiency_temperature_coeff_per_k", func(a core.SolarArray) float64 { return a.EfficiencyTemperatureCoeffPerK }},
	{ArrayPackingFactorPath, "packing_factor", func(a core.SolarArray) float64 { return a.PackingFactor }},
	{ArraySolarAbsorptancePath, "solar_absorptance", func(a core.SolarArray) float64 { return a.SolarAbsorptance }},
	{ArraySubstrateSolarAbsorptancePath, "substrate_solar_absorptance", func(a core.SolarArray) float64 { return a.SubstrateSolarAbsorptance }},
	{ArrayIREmissivityPath, "ir_emissivity", func(a core.SolarArray) float64 { return a.IREmissivity }},
}

func sharedArrayFieldChange(a, b core.Scheme, changed []string, field string, pick func(core.SolarArray) float64) bool {
	n := len(a.SolarArrays)
	if n == 0 || n != len(b.SolarArrays) || !slices.Equal(changed, indexedPaths("solar_arrays[%d]."+field, n)) {
		return false
	}
	baseValue := pick(a.SolarArrays[0])
	otherValue := pick(b.SolarArrays[0])
	if baseValue == otherValue {
		return false
	}
	for i := range a.SolarArrays {
		if pick(a.SolarArrays[i]) != baseValue || pick(b.SolarArrays[i]) != otherValue {
			return false
		}
	}
	return true
}

// sharedArrayWidthChange 把各翼相同的 width_m 当成一个授权尺寸。
// 只改其中一翼，或两翼宽度变得不同，都不是这一因素。
func sharedArrayWidthChange(a, b core.Scheme, changed []string) bool {
	n := len(a.SolarArrays)
	if n == 0 || n != len(b.SolarArrays) || !slices.Equal(changed, arrayWidthPaths(n)) {
		return false
	}
	baseWidth := a.SolarArrays[0].WidthM
	otherWidth := b.SolarArrays[0].WidthM
	if baseWidth == otherWidth {
		return false
	}
	for i := range a.SolarArrays {
		if a.SolarArrays[i].WidthM != baseWidth || b.SolarArrays[i].WidthM != otherWidth {
			return false
		}
		if a.SolarArrays[i].HeightM != b.SolarArrays[i].HeightM {
			return false
		}
	}
	return true
}

func conductanceNetworkOnly(changed []string) bool {
	if len(changed) == 0 {
		return false
	}
	for _, path := range changed {
		if !strings.HasPrefix(path, "assumptions.conductance_network.") {
			return false
		}
	}
	return true
}

func tradeInput(path string) bool {
	return path == "orbit.altitude_m.value" || path == "orbit.nodal_local_time_h.value" || path == "assumptions.attitude_mode.mode" || path == "assumptions.array_pointing.mode" || path == "assumptions.battery.energy_capacity_j.value" || path == BatteryUsableFractionPath || path == BatteryChargeDischargeEfficiencyPath || path == "radiators[0].width_m" || path == RadiatorEmissivityPath || path == RadiatorSolarAbsorptancePath || path == EclipseLoadPath || path == SunlitLoadPath || path == SolarDeclinationPath || path == AlbedoPath || path == EarthIRPath || path == IamB0Path || path == EOLDegradationPath || path == LineLossFractionPath || path == DesignMarginFractionPath || path == BodyRadiatorConductancePath || path == ArrayBodyConductancePath
}

func compareNotes(class, factor string, changed, aNotes, bNotes []string) []string {
	alt, node := false, false
	for _, path := range changed {
		switch path {
		case "orbit.altitude_m.value":
			alt = true
		case "orbit.nodal_local_time_h.value":
			node = true
		}
	}
	var notes []string
	switch {
	case class == ClassNone:
		notes = append(notes, "没有可比较的物理输入差。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == "assumptions.attitude_mode.mode":
		notes = append(notes, "仅姿态模式发生变化，其余物理输入相同。帆板入射使用写进假定 nadir_body_axes 的法向。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == "assumptions.array_pointing.mode":
		notes = append(notes, "仅帆板指向发生变化，其余物理输入相同。发电使用姿态模式写进假定 nadir_body_axes 之后、再按帆板指向选出的法向。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == "assumptions.battery.energy_capacity_j.value":
		notes = append(notes, "仅蓄电池能量容量发生变化，其余物理输入相同。地影焦耳余量使用可用能量加地影发电再减地影负载抽取。这些焦耳数不进入 power_margin_w。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == BatteryUsableFractionPath:
		notes = append(notes, "仅蓄电池可用比例发生变化，其余物理输入相同。这一比例已经把假定容量读成可用能量，余量等于可用能量加地影发电再减地影负载抽取。这些焦耳数不进入 power_margin_w。发电、功率裕度和温度包络不使用这一比例。差值为 0 的发电、功率裕度、温度包络端、地影负载抽取和地影发电列在 unchanged_quantities，不是变化。可用能量和地影能量余量留在对照表。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这不是充放电效率，也不是电池 I-V 库，也不是多圈荷电状态。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == BatteryChargeDischargeEfficiencyPath:
		notes = append(notes, "仅蓄电池充放电效率发生变化，其余物理输入相同。现有单圈地影账只有可用能量这一处可以乘入效率：地影发电在当前模型里是 0 J，也没有日照充电能量项，所以充电与放电合成一个因素。可用能量等于假定容量乘可用比例再乘这一效率。余量等于可用能量加地影发电再减地影负载抽取。这些焦耳数不进入 power_margin_w。发电、功率裕度和温度包络不使用这一效率。差值为 0 的发电、功率裕度、温度包络端、地影负载抽取和地影发电列在 unchanged_quantities，不是变化。可用能量和地影能量余量留在对照表。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。绝对差至少 1 J 才发表，不用 1 W 或 1 K 当作门槛。这不是电池 I-V 库，也不是多圈荷电状态，也不是峰值负载时段。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == "radiators[0].width_m":
		notes = append(notes, "仅第一块散热面的宽度发生变化，高度不变，面积等于宽度乘高度。散热面属于本体节点，宽度只改变本体节点的发射面积。帆板节点不与本体节点交换热量，所以帆板温度不随这一宽度改变。差值为 0 的帆板温度列入不变的量。轨道平均发电 array_generation_w、功率裕度 power_margin_w 和地影焦耳项不随这一面积改变，差值为 0，不是变化。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == RadiatorEmissivityPath:
		notes = append(notes, "仅第一块散热面的红外发射率发生变化，其余物理输入相同。这一发射率同时用于该散热面的热辐射和地球红外吸收。地球红外吸收还乘该面朝向天底的分量；分量为 0 时，这块面自己的地球红外吸收不随发射率改变。温度包络是这两项一起算出的净结果。array_generation_w、generated_power_w、power_margin_w 和地影焦耳若差值为 0，列在 unchanged_quantities，不是变化；若有差值，按对照表读取。这仍是未验证估算。没有视角系数，也不是多节点热网络。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == RadiatorSolarAbsorptancePath:
		notes = append(notes, "仅第一块散热面的太阳吸收率发生变化，其余物理输入相同。这一吸收率只缩放该散热面的太阳直射吸收和反照吸收，不缩放地球红外吸收，也不进入帆板发电。反照吸收还乘该面朝向天底的分量；分量为 0 时，这块面自己的反照吸收不随吸收率改变。入射余弦为 0 的样本不因吸收率改变热流，所以温度包络可以只有低值或高值出现差值。array_generation_w、generated_power_w、power_margin_w 和地影焦耳若差值为 0，列在 unchanged_quantities，不是变化。差值为 0 的温度包络端也列入不变的量；有差值的一端留在对照表。这仍是未验证估算。没有视角系数，也不是多节点热网络，也不是涂覆库。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == AlbedoPath:
		notes = append(notes, "仅假定地球反照率发生变化，其余物理输入相同。这一反照率已经缩放进该面所在节点的稳态包络里各面在日照样本上的反照吸收，反照项还乘该面朝向天底的分量。默认 body_fixed 下帆板法向的天底分量为 0，所以这一反照进入本体节点，不进入帆板节点。它不进入帆板发电，也不改动日照分数与地影时长。入射余弦为 0 的样本不因反照率改变热流，所以温度包络可以只有低值或高值出现差值。array_generation_w、generated_power_w、power_margin_w 和地影焦耳若差值为 0，列在 unchanged_quantities，不是变化。差值为 0 的温度包络端也列入不变的量；有差值的一端留在对照表。两侧都缺失的温度端不写成不变。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这仍是未验证估算。没有视角系数库，也不是多节点热网络。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == EarthIRPath:
		notes = append(notes, "仅假定地球红外通量发生变化，其余物理输入相同。这一通量已经缩放进该面所在节点的稳态包络里各面的地球红外吸收，吸收项还乘该面的红外发射率和朝向天底的分量。默认 body_fixed 下帆板法向的天底分量为 0，所以这一通量进入本体节点，不进入帆板节点。它不进入帆板发电，也不改动日照分数与地影时长。地球红外吸收在日照与地影样本上都计入，所以温度包络可以只有低值或高值出现差值。array_generation_w、generated_power_w、power_margin_w 和地影焦耳若差值为 0，列在 unchanged_quantities，不是变化。差值为 0 的温度包络端也列入不变的量；有差值的一端留在对照表。两侧都缺失的温度端不写成不变。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这仍是未验证估算。没有视角系数库，也不是多节点热网络。")
	case class == ClassSingleFactor && factor == ArrayWidthPath:
		notes = append(notes, "仅发电表面共同的宽度发生变化，各翼宽度相同，高度不变，平面面积等于宽度乘高度。这一面积进入帆板发电，所以轨道平均发电 array_generation_w 与功率裕度 power_margin_w 出现差值。温度包络和地影焦耳若差值为 0，列在 unchanged_quantities，不是变化。这仍是未验证估算。")
	case class == ClassSingleFactor && factor == ArrayCellEfficiencyPath:
		notes = append(notes, "仅发电表面共同的电池效率发生变化，各翼效率相同。这一效率进入帆板发电，所以轨道平均发电 array_generation_w 与功率裕度 power_margin_w 出现差值。装填因子、太阳吸收率、宽度、高度和帆板指向保持不变。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。四项地影焦耳差值为 0，列在 unchanged_quantities。温度包络若差值为 0，列入不变的量；有差值则留在对照表。这不是温度相关效率，也不是电池曲线库。这仍是未验证估算。")
	case class == ClassSingleFactor && factor == ArrayEfficiencyTemperatureCoeffPath:
		notes = append(notes, "仅发电表面共同的效率温度系数发生变化，各翼数值相同。默认 0 仍是常效率，不读取温度。非零时发电使用 η = cell_efficiency × (1 + coeff × (T_array − 300 K))。这条线性关系是靠近 300 K 的一阶形式，不是飞行预测。T_array 是常效率残差下该 ψ 的帆板节点温度，不是本体节点温度。帆板到本体导热为 0 时，这个温度仍是孤立帆板节点。导热为正时，它是该样本上耦合后的帆板节点温度，不是孤立温度。修正仍不写回直射残差，也不再解一次温度。参考温度 300 K 和示例系数 -0.005 1/K 都是假定圆整值，不是数据表温度，也不是已接受的科学输入。-0.005 1/K 是偏陡的假定灵敏度，不是 30% 这一类电池的估计。直射残差仍用常效率，不把修正后的效率写回热账，也不再解一次温度。这是一次电修正，不是耦合迭代，也不是电池 I-V 库，也不是 DET 电压模型。离 300 K 大约 60 K 的结果只是线性外推，不确定度大，不是可靠的冷况增益。Gomez-San-Juan 等 IEEE TAES 2020 只作为流程边界：只随温度变化的效率对应固定最优电压；DET 还依赖蓄电池电压，需要 I-V 模型，本切片不建。文献数字不是输入。有数且差值为 0 的温度端列入不变的量。两侧都缺失的温度端不写成不变，也不写成 0 K。四项地影焦耳差值为 0。发电和功率裕度要出现至少 1 W 的差才发表。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。成像访问样本仍用常效率。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == IamB0Path:
		notes = append(notes, "仅可选入射角修正系数发生变化，其余物理输入相同。0 表示在已有入射余弦之外不再乘修正，发电与缺省相同。非零时，余弦为正的样本上修正等于 1 - iam_b0 * (1/cos - 1)；式子为负时取 0。它不替换余弦。同一修正乘在发电和帆板直射热残差已经使用的那一项直射上，所以帆板节点温度可以跟着变。反照、地球红外、本体面和散热面不乘这一修正。线损仍只缩放已经算出的电功率，不写回残差。效率温度系数的公式、范围和既有适用文字不改，修正仍不写回残差。地影样本仍是 0 W，所以地影焦耳不随它改变。差值为 0 的本体温度端和四项地影焦耳列在 unchanged_quantities。有差值的帆板温度端留在对照表。两侧都缺失的温度端不写成不变，也不写成 0 K。发电和功率裕度要出现至少 1 W 的差才发表。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这不是寿命末期退化，也不是设计裕度，也不是电池 I-V 库，也不是光学光线追踪。正入射时修正为 1，所以 sun_facing 的日照样本不因这一系数改变。NASA MSFC 立方星电源讲义只作为流程说明：入射角写在寿命末期、线损那一组和设计裕度之前。本因素只取入射角修正，不抄讲义里的百分数，也不取寿命末期或设计裕度。示例系数是假定圆整值，不是盖板测量，也不是已接受的科学输入。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == EOLDegradationPath:
		notes = append(notes, "仅可选寿命末期退化分数发生变化，其余物理输入相同。0 表示仍用寿初电池效率，发电与缺省相同。非零时有效电池效率等于 cell_efficiency 乘 (1 − eol_degradation)。发电使用这一有效效率。帆板直射热残差的电池区也使用同一有效效率，所以少转换的阳光留在残差里，帆板节点温度可以跟着变。基板区、反照、地球红外、本体面和散热面不乘这一分数。它排在入射余弦和可选入射角修正之后、线损之前。效率温度系数的公式、范围和既有适用文字不改，温度修正仍不写回残差；系数非零时公式仍从 cell_efficiency 出发，再乘 (1 − eol_degradation)，所读温度可以因残差里的有效效率而移动。线损仍只缩放已经算出的电功率，不写回残差。入射角修正的公式、范围和残差写回不改。地影样本仍是 0 W，所以地影焦耳不随它改变。差值为 0 的本体温度端和四项地影焦耳列在 unchanged_quantities。有差值的帆板温度端留在对照表。两侧都缺失的温度端不写成不变，也不写成 0 K。发电和功率裕度要出现至少 1 W 的差才发表。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这不是入射角，也不是设计裕度，也不是电池 I-V 库，也不是光学光线追踪。NASA MSFC 立方星电源讲义只作为流程说明：寿命末期写在入射角之后、线损那一组和设计裕度之前。本因素只取寿命末期退化，不抄讲义里的百分数，也不取设计裕度。示例分数是假定圆整值，不是讲义里的剩余 93%，也不是已接受的科学输入。讲义算例少掉的 7% 在方案 A 上高于 1 W，所以这个示例不是为了跨过门槛而故意加大的陡峭假设。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == LineLossFractionPath:
		notes = append(notes, "仅可选线损分数发生变化，其余物理输入相同。0 表示不另计线损，发电与缺省相同。非零时送到母线的电功率等于电池效率、装填因子、入射余弦和可选温度修正已经算出的电功率再乘 (1 − line_loss_fraction)。这一分数不写回直射热残差，温度包络不随它改变。地影样本仍是 0 W，所以地影焦耳不随它改变。差值为 0 的温度端和四项地影焦耳列在 unchanged_quantities。两侧都缺失的温度端不写成不变，也不写成 0 K。发电和功率裕度要出现至少 1 W 的差才发表。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这不是入射角，也不是寿命末期退化，也不是设计裕度，也不是 MPPT，也不是二极管压降，也不是线束电阻网络。NASA MSFC 立方星电源讲义只作为流程说明：线损写在入射角和寿命末期之后、设计裕度之前的一组里，并与 MPPT 和二极管合在一起。本因素只取线损这一项，不抄讲义里的百分数。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == ArrayBodyConductancePath:
		notes = append(notes, "仅可选帆板到本体导热发生变化，其余物理输入相同。0 或 JSON 缺省时帆板节点仍不与本体交换热量，本体到散热面的路径与原先相同。正数按 Q = G (T_array - T_body) 耦合，单位 W，G 的单位是 W/K。没有视角系数，也没有辐射导体。本体到散热面导热仍为 0 时，散热面留在本体节点，不另列 radiator_node。两条导热都为正时才解三个节点；这一单因素不同时改那一项。包络取各样本温度的最低和最高。本体节点和帆板节点的两端都要出现至少 1 K 的差才发表。差值为 0 的发电、功率裕度和地影焦耳列在 unchanged_quantities。两侧都缺失的温度端不写成不变，也不写成 0 K。只在一侧出现的节点不是 0 K，也不写入不变。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。示例 0.04 W/K 是偏陡的假定 what-if。Fernández-Soler 等 2023 把展开帆板铰链每处写成 0.0021 W/K，三处并列是 0.0063 W/K。0.0063 W/K 在方案 A 上四端都不到 1 K。同一文估计的导热索是展开帆板 0.2 W/K。0.2 W/K 在方案 A 上已经超过 5 K，所以 0.04 不是把示例抬到这条导热索。0.03 W/K 的本体高值差不到 1 K，所以 0.04 是四端都跨过 1 K 的最小 0.01 步。这些数不写入求解器。效率温度系数仍不写回直射残差；导热为正时，它读取的是该样本上耦合后的帆板节点温度，不是孤立帆板温度。这不是新的热电迭代，也不是 DET。方案 B 上同一 0.04 会让原本缺失的帆板低值出现一个很冷的数，那是不确定度大的外推，不是可靠的冷况预测，所以不改用方案 B，也不加大示例。这不是一般热网络，也不是 Thermal Desktop，也不是飞行预测。输出标记 simulated，科学状态 unverified。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == BodyRadiatorConductancePath:
		notes = append(notes, "仅可选本体到散热面导热发生变化，其余物理输入相同。0 或 JSON 缺省时散热面仍留在本体节点，两个节点不交换热量。正数把散热面拆成第三个稳态节点 radiator_node。本体节点只保留暴露本体面，并继续接收合成后的 bus_load_w。耦合是 Q = G (T_body - T_radiator)，单位 W，G 的单位是 W/K。没有视角系数，也没有节点之间的辐射导体。帆板节点仍不交换热量。包络取各样本温度的最低和最高。导热为正的一侧才有散热节点温度；另一侧缺失，不写成 0 K，也不写入 unchanged_quantities。本体节点两端都要出现至少 1 K 的差才发表。差值为 0 的发电、功率裕度、帆板温度和地影焦耳列在 unchanged_quantities。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。示例 1 W/K 是假定圆整值。Selvadurai 等 2022 表 6 把散热器到结构写成 1.5 W/K，作者把它归到航天器热控手册的螺栓界面表，不是本方案的测量，也不写入求解器。1.5 W/K 在方案 A 上已经超过 1 K，所以 1 不是为了跨过门槛而故意加大的陡峭假设。这不是 Thermal Desktop，也不是飞行预测。入射角、寿命末期、线损、设计裕度和效率温度系数仍不因这一项改写。输出标记 simulated，科学状态 unverified。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == DesignMarginFractionPath:
		notes = append(notes, "仅可选设计裕度分数发生变化，其余物理输入相同。0 表示不另计设计裕度，发电与缺省相同。非零时，线损已经缩放过的电功率再乘 (1 − design_margin_fraction)。这一分数是规划降额，不写回直射热残差，温度包络不随它改变。它排在线损之后。线损仍只缩放已经算出的电功率，不写回残差。寿命末期退化的公式、范围和残差写回不改。入射角修正的公式、范围和残差写回不改。效率温度系数的公式、范围和既有适用文字不改，修正仍不写回残差。地影样本仍是 0 W，所以地影焦耳不随它改变。差值为 0 的温度端和四项地影焦耳列在 unchanged_quantities。两侧都缺失的温度端不写成不变，也不写成 0 K。发电和功率裕度要出现至少 1 W 的差才发表。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这不是入射角，也不是寿命末期退化，也不是线损，也不是 MPPT，也不是二极管压降，也不是把负载加大，也不是把帆板面积加大。NASA MSFC 立方星电源讲义只作为流程说明：growth margin 与 designers margin 写在线损那一组之后。本因素只取设计裕度这一项降额，不抄讲义里的百分数，也不把面积或负载改成另一项因素。示例分数是假定圆整值。讲义量级的裕度在方案 A 上高于 1 W，所以这个示例不是为了跨过门槛而故意加大的陡峭假设。这仍是未验证估算。")
	case class == ClassSingleFactor && factor == ArrayPackingFactorPath:
		notes = append(notes, "仅发电表面共同的装填因子发生变化，各翼装填因子相同。这一装填因子进入帆板发电，所以轨道平均发电 array_generation_w 与功率裕度 power_margin_w 出现差值。电池效率、太阳吸收率、宽度、高度和帆板指向保持不变。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。四项地影焦耳差值为 0，列在 unchanged_quantities。温度包络若差值为 0，列入不变的量；有差值则留在对照表。这不是遮挡模型，也不是电池曲线库。这仍是未验证估算。")
	case class == ClassSingleFactor && factor == ArraySolarAbsorptancePath:
		notes = append(notes, "仅发电表面共同的太阳吸收率发生变化，各翼吸收率相同。这一吸收率是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照。直射残差按装填因子拆成电池区与基板区，不把吸收低于电转换的部分钳成 0。它不进入帆板发电。电池效率、装填因子、基板太阳吸收率、红外发射率、宽度、高度和帆板指向保持不变。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。差值为 0 的发电、功率裕度、温度包络端和地影焦耳列在 unchanged_quantities，不是变化。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这不是视角系数，也不是多节点热网络，也不是涂覆库。这仍是未验证估算。")
	case class == ClassSingleFactor && factor == ArrayIREmissivityPath:
		notes = append(notes, "仅发电表面共同的红外发射率发生变化，各翼数值相同。这一发射率进入该翼在帆板节点里的热辐射，也在天底分量不为 0 时进入地球红外吸收。发射使用已有的一面平面面积，不是背面发射率。本体节点不与帆板节点交换热量，所以本体温度不随这一发射率改变。它不进入帆板发电。电池效率、装填因子、太阳吸收率、基板太阳吸收率、宽度、高度和帆板指向保持不变。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。帆板节点温度包络两端都要出现至少 1 K 的差才发表。差值为 0 的发电、功率裕度、本体温度和地影焦耳列在 unchanged_quantities，不是变化。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。Totani 等 2014 只作为先做双节点再做多节点的流程参考，不是已接受的科学输入。这不是视角系数，也不是多节点热网络，也不是多层隔热网络。这仍是未验证估算。")
	case class == ClassSingleFactor && factor == BodySolarAbsorptancePath:
		notes = append(notes, "仅本体面共同的太阳吸收率发生变化，六个面数值相同。这一吸收率只缩放暴露本体面的太阳直射吸收和反照吸收，不进入红外发射，也不进入帆板发电。遮挡面的数值一起改变，使共享值保持一个数，但仍不进入吸收或发射。红外发射率和 thermal_role 保持不变。帆板节点不与本体节点交换热量，所以帆板温度不随这一吸收率改变。本体节点温度包络可以只有低值或高值出现差值。差值为 0 的发电、功率裕度、温度包络端和地影焦耳列在 unchanged_quantities，不是变化。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这不是视角系数，也不是多节点热网络，也不是涂覆库。这仍是未验证估算。")
	case class == ClassSingleFactor && factor == BodyIREmissivityPath:
		notes = append(notes, "仅本体面共同的红外发射率发生变化，六个面数值相同。暴露面的这一发射率同时用于本体节点的热辐射和地球红外吸收。遮挡面的数值一起改变，使共享值保持一个数，但仍不进入吸收或发射。太阳吸收率和 thermal_role 保持不变。它不进入帆板发电。帆板节点不与本体节点交换热量。本体节点温度包络两端都要出现至少 1 K 的差才发表。差值为 0 的发电、功率裕度、帆板温度和地影焦耳列在 unchanged_quantities，不是变化。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这不是视角系数，也不是多节点热网络，也不是多层隔热网络。这仍是未验证估算。")
	case class == ClassSingleFactor && factor == ArraySubstrateSolarAbsorptancePath:
		notes = append(notes, "仅发电表面共同的基板太阳吸收率发生变化，各翼数值相同。直射残差的基板区是 substrate_solar_absorptance 乘 (1-packing_factor)，电池区仍是 solar_absorptance 乘 (1-cell_efficiency) 乘 packing_factor。反照仍用整面 solar_absorptance，不拆分，也不乘 (1-cell_efficiency)。发电不乘太阳吸收率，所以这一字段不进入帆板发电，残差也不是功率账瓦特的补数。电池效率、装填因子、太阳吸收率、红外发射率、宽度、高度和帆板指向保持不变。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。温度包络两端都要出现至少 1 K 的差才发表；瓦特量若同时移动，绝对差也至少 1 W。差值为 0 的发电、功率裕度和地影焦耳列在 unchanged_quantities，不是变化。日照分数、地影时长、轨道高度和合成的 bus_load_w 即使差值为 0 也不改写成不变。这不是视角系数，也不是夹胶因子，也不是温度相关效率，也不是多节点热网络。文献只告知残差写法，不是已接受的科学输入。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == EclipseLoadPath:
		notes = append(notes, "仅地影区间负载发生变化，其余物理输入相同。地影负载抽取等于 assumptions.eclipse_load_w 乘几何地影时长，所以 eclipse_load_energy_j 与 eclipse_energy_margin_j 出现差值。这些焦耳数不进入 power_margin_w，也不使用日照负载。地影负载不是瓦特端口；它通过合成后的轨道平均 bus_load_w 改变 power_margin_w，温度包络也可能因此改变。array_generation_w 不随这一负载改变。差值为 0 的量列在 unchanged_quantities，不是变化；有差值的瓦特和温度留在对照表里。这不是充电控制器，也不是多圈荷电状态。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == SunlitLoadPath:
		notes = append(notes, "仅日照区间负载发生变化，其余物理输入相同。轨道平均 bus_load_w 由日照负载与地影负载按 illumination_sunlit_fraction 合成，所以 power_margin_w 出现差值。发电不随这一负载改变。地影焦耳只使用 eclipse_load_w，eclipse_load_energy_j 与 eclipse_energy_margin_j 差值为 0，列在 unchanged_quantities。温度包络若因合成后的平均负载进入电热残差而变化，按对照表读取；差值为 0 则列入不变的量。没有被点名且差值为 0 的量不改写成不变。这不是工作模式库，也不是负载调度器。这仍是未验证估算。")
	case class == ClassSingleFactor && len(changed) == 1 && changed[0] == SolarDeclinationPath:
		notes = append(notes, "仅太阳赤纬发生变化，其余物理输入相同。这一赤纬是 assumed，单位 rad，进入已有的 LTAN β 公式。它不是精密星历，不是带日期的季节模型，也不引入历元。日照分数、地影时长、轨道平均发电、功率裕度、合成后的 bus_load_w、地影焦耳和温度包络按实际差值读取。地影焦耳若因几何地影时长改变而改变，留在对照表。差值为 0 的发电、功率裕度、温度包络端和地影焦耳列在 unchanged_quantities，不是变化。日照分数、地影时长和轨道高度即使差值为 0 也不改写成不变。合成母线负载的公式不改。这仍是未验证估算。")
	case class == ClassSingleFactor:
		notes = append(notes, "仅有一项授权对照量发生变化，其余物理输入相同。这仍是未验证估算。")
	case conductanceNetworkOnly(changed):
		notes = append(notes, "已发表的线性导热网络发生变化，其余物理输入相同。这不是单因素，也不是第三十一个授权因素。节点只允许本体、帆板，以及方案里已经有散热面时的散热面。每条导体是 Q = G (T_i - T_j)，单位 W，G 的单位是 W/K，来源 assumed，范围 [0, 20]。没有视角系数，也没有辐射导体。缺省或全部为 0 时，两个稳态节点仍不交换热量，已有的两条单项导热仍按原先求解。正的帆板到散热面导热才进入这一网络求解。发电、功率裕度和地影焦耳若差值为 0，仍留在对照表，不改写成单因素的不变项。样本瓦特不写入轨道账。输出标记 simulated，科学状态 unverified。这不是任意 N 节点热网络，也不是 Thermal Desktop，也不是飞行预测。")
	case alt && node && len(changed) == 2:
		notes = append(notes, "高度与升交点地方时 LTAN 同时变化。差值是方案差值，不是单因素结论。")
	case alt && node:
		notes = append(notes, "高度与升交点地方时 LTAN 同时变化，并且还有其他输入变化。差值是方案差值，不是单因素结论。")
	default:
		notes = append(notes, "输入变化不只有一项轨道高度或升交点地方时 LTAN。差值作为方案差值。")
	}
	for _, note := range aNotes {
		notes = append(notes, "scheme_a: "+note)
	}
	for _, note := range bNotes {
		notes = append(notes, "scheme_b: "+note)
	}
	return notes
}
