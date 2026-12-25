package core

import (
	"math"
	"strings"
	"unicode"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// InputError 是入口拒绝。调用方不应再写出网格或差值。
type InputError struct {
	Path   string
	Reason string
}

func (e *InputError) Error() string {
	return e.Path + ": " + e.Reason
}

func reject(path, reason string) error {
	return &InputError{Path: path, Reason: reason}
}

var faceOrder = []string{"+X", "-X", "+Y", "-Y", "+Z", "-Z"}

// Validate 检查单位、来源和本切片允许的取值。
// 通过只表示输入完整，不表示模型已核对。
func Validate(s Scheme) error {
	if s.Schema != SchemaV0 {
		return reject("schema", "必须是 "+SchemaV0)
	}
	if err := requireToken("id", s.ID); err != nil {
		return err
	}
	if strings.TrimSpace(s.Name) == "" {
		return reject("name", "不能为空")
	}
	if strings.TrimSpace(s.Note) == "" {
		return reject("note", "不能为空")
	}
	if s.ScientificStatus != ScientificStatusUnverified {
		return reject("scientific_status", "本切片只接受 unverified")
	}
	if s.OutputMarking != OutputMarkingSimulated {
		return reject("output_marking", "计算输出的标记必须是 simulated")
	}
	if err := validateOrbit(s.Orbit); err != nil {
		return err
	}
	if err := validateLaunch(s.Launch); err != nil {
		return err
	}
	if err := validateAssumptions(s.Assumptions, len(s.Radiators)); err != nil {
		return err
	}
	if err := validateBody(s.Body); err != nil {
		return err
	}
	names := make([]string, 0, len(s.Body.Faces)+len(s.SolarArrays)+len(s.Radiators))
	for _, face := range s.Body.Faces {
		for _, existing := range names {
			if existing == face.Name {
				return reject("body.faces", "名称重复: "+face.Name)
			}
		}
		names = append(names, face.Name)
	}
	for i, array := range s.SolarArrays {
		path := indexPath("solar_arrays", i)
		if err := validatePanelLengths(path, array.LengthUnit, array.WidthM, array.HeightM, array.ThicknessM, array.NormalBody, array.CenterBodyM); err != nil {
			return err
		}
		if err := unitInterval(path+".solar_absorptance", array.SolarAbsorptance); err != nil {
			return err
		}
		if err := unitInterval(path+".ir_emissivity", array.IREmissivity); err != nil {
			return err
		}
		if err := unitInterval(path+".cell_efficiency", array.CellEfficiency); err != nil {
			return err
		}
		if err := efficiencyTemperatureCoeff(path+".efficiency_temperature_coeff_per_k", array.EfficiencyTemperatureCoeffPerK); err != nil {
			return err
		}
		if i > 0 && array.EfficiencyTemperatureCoeffPerK != s.SolarArrays[0].EfficiencyTemperatureCoeffPerK {
			return reject("solar_arrays.efficiency_temperature_coeff_per_k", "两翼必须相同")
		}
		if err := openUnitInterval(path+".packing_factor", array.PackingFactor); err != nil {
			return err
		}
		if err := openUnitInterval(path+".substrate_solar_absorptance", array.SubstrateSolarAbsorptance); err != nil {
			return err
		}
		if err := requireSource(path+".source", array.Source); err != nil {
			return err
		}
		if err := uniqueName(&names, path+".name", array.Name); err != nil {
			return err
		}
	}
	for i, rad := range s.Radiators {
		path := indexPath("radiators", i)
		if err := validatePanelLengths(path, rad.LengthUnit, rad.WidthM, rad.HeightM, rad.ThicknessM, rad.NormalBody, rad.CenterBodyM); err != nil {
			return err
		}
		if err := unitInterval(path+".solar_absorptance", rad.SolarAbsorptance); err != nil {
			return err
		}
		if err := openUnitInterval(path+".ir_emissivity", rad.IREmissivity); err != nil {
			return err
		}
		if err := requireSource(path+".source", rad.Source); err != nil {
			return err
		}
		if err := uniqueName(&names, path+".name", rad.Name); err != nil {
			return err
		}
	}
	return nil
}

func validateOrbit(o Orbit) error {
	if err := quantity("orbit.altitude_m", o.AltitudeM, "m"); err != nil {
		return err
	}
	if o.AltitudeM.Value <= 0 {
		return reject("orbit.altitude_m.value", "必须大于 0")
	}
	n := o.NodalLocalTimeH
	if n.Unit != "h" {
		return reject("orbit.nodal_local_time_h.unit", "必须是 h")
	}
	if err := requireSource("orbit.nodal_local_time_h.source", n.Source); err != nil {
		return err
	}
	if n.NodeKind != NodeKindLTAN {
		return reject("orbit.nodal_local_time_h.node_kind", "第一切片只能是 ltan（升交点地方时 LTAN）。LTDN 不是方案输入，pending 不再接受")
	}
	if strings.TrimSpace(n.Note) == "" {
		return reject("orbit.nodal_local_time_h.note", "不能为空")
	}
	if !umath.Finite(n.Value) || n.Value < 0 || n.Value >= 24 {
		return reject("orbit.nodal_local_time_h.value", "必须在 [0, 24) 小时")
	}
	return nil
}

func validateLaunch(launch *LaunchConstraint) error {
	if launch == nil {
		return nil
	}
	if strings.TrimSpace(launch.Note) == "" {
		return reject("launch.note", "不能为空")
	}
	if err := quantity("launch.mass_kg", launch.MassKg, "kg"); err != nil {
		return err
	}
	if launch.MassKg.Value <= 0 {
		return reject("launch.mass_kg.value", "必须大于 0")
	}
	env := launch.EnvelopeM
	if env.Unit != "m" {
		return reject("launch.envelope_m.unit", "必须是 m")
	}
	if err := requireSource("launch.envelope_m.source", env.Source); err != nil {
		return err
	}
	if strings.TrimSpace(env.Note) == "" {
		return reject("launch.envelope_m.note", "不能为空")
	}
	if !umath.Finite(env.X) || !umath.Finite(env.Y) || !umath.Finite(env.Z) || env.X <= 0 || env.Y <= 0 || env.Z <= 0 {
		return reject("launch.envelope_m", "三条边必须是大于 0 的有限长度")
	}
	inj := launch.Injection
	if strings.TrimSpace(inj.Note) == "" {
		return reject("launch.injection.note", "不能为空")
	}
	if err := quantity("launch.injection.altitude_m", inj.AltitudeM, "m"); err != nil {
		return err
	}
	if inj.AltitudeM.Value <= 0 {
		return reject("launch.injection.altitude_m.value", "必须大于 0")
	}
	n := inj.NodalLocalTimeH
	if n.Unit != "h" {
		return reject("launch.injection.nodal_local_time_h.unit", "必须是 h")
	}
	if err := requireSource("launch.injection.nodal_local_time_h.source", n.Source); err != nil {
		return err
	}
	if n.NodeKind != NodeKindLTAN {
		return reject("launch.injection.nodal_local_time_h.node_kind", "第一切片只能是 ltan（升交点地方时 LTAN）。LTDN 不是入轨约束输入")
	}
	if strings.TrimSpace(n.Note) == "" {
		return reject("launch.injection.nodal_local_time_h.note", "不能为空")
	}
	if !umath.Finite(n.Value) || n.Value < 0 || n.Value >= 24 {
		return reject("launch.injection.nodal_local_time_h.value", "必须在 [0, 24) 小时")
	}
	return nil
}

func validateAssumptions(a Assumptions, radiatorCount int) error {
	if strings.TrimSpace(a.Note) == "" {
		return reject("assumptions.note", "不能为空")
	}
	if a.Attitude != AttitudeNadirBodyAxes {
		return reject("assumptions.attitude", "本切片只接受 nadir_body_axes")
	}
	if err := validateAttitudeMode(a.AttitudeMode); err != nil {
		return err
	}
	if err := validateArrayPointing(a.ArrayPointing); err != nil {
		return err
	}
	checks := []struct {
		path string
		q    Quantity
		unit string
	}{
		{"assumptions.earth_radius_m", a.EarthRadiusM, "m"},
		{"assumptions.mu_m3_s2", a.MuM3S2, "m3/s2"},
		{"assumptions.j2", a.J2, "1"},
		{"assumptions.sun_sync_period_s", a.SunSyncPeriodS, "s"},
		{"assumptions.solar_constant_w_m2", a.SolarConstantWM2, "W/m2"},
		{"assumptions.solar_declination_rad", a.SolarDeclinationRad, "rad"},
		{"assumptions.albedo", a.Albedo, "1"},
		{"assumptions.earth_ir_w_m2", a.EarthIRWM2, "W/m2"},
	}
	for _, c := range checks {
		if err := quantity(c.path, c.q, c.unit); err != nil {
			return err
		}
	}
	if a.EarthRadiusM.Value <= 0 || a.MuM3S2.Value <= 0 || a.J2.Value <= 0 || a.SunSyncPeriodS.Value <= 0 || a.SolarConstantWM2.Value <= 0 {
		return reject("assumptions", "地球半径、引力参数、J2、太阳同步周期和太阳常数必须大于 0")
	}
	if a.SolarDeclinationRad.Value < -math.Pi/2 || a.SolarDeclinationRad.Value > math.Pi/2 {
		return reject("assumptions.solar_declination_rad.value", "必须在 [-pi/2, pi/2]")
	}
	if a.Albedo.Value < 0 || a.Albedo.Value > 1 {
		return reject("assumptions.albedo.value", "必须在 [0, 1]")
	}
	if a.EarthIRWM2.Value < 0 {
		return reject("assumptions.earth_ir_w_m2.value", "不能为负")
	}
	if err := validateIntervalLoad("assumptions.sunlit_load_w", a.SunlitLoadW.Value, a.SunlitLoadW.Unit, a.SunlitLoadW.Source, a.SunlitLoadW.Note); err != nil {
		return err
	}
	if err := validateIntervalLoad("assumptions.eclipse_load_w", a.EclipseLoadW.Value, a.EclipseLoadW.Unit, a.EclipseLoadW.Source, a.EclipseLoadW.Note); err != nil {
		return err
	}
	if err := iamB0(a.IamB0); err != nil {
		return err
	}
	if err := lineLossFraction(a.LineLossFraction); err != nil {
		return err
	}
	if err := eolDegradation(a.EOLDegradation); err != nil {
		return err
	}
	if err := designMarginFraction(a.DesignMarginFraction); err != nil {
		return err
	}
	if err := bodyRadiatorConductance(a.BodyRadiatorConductanceWPerK); err != nil {
		return err
	}
	if err := arrayBodyConductance(a.ArrayBodyConductanceWPerK); err != nil {
		return err
	}
	if err := validateConductanceNetwork(a, radiatorCount); err != nil {
		return err
	}
	return validateBattery(a.Battery)
}

func validateConductanceNetwork(a Assumptions, radiatorCount int) error {
	if a.ConductanceNetwork == nil {
		return nil
	}
	if strings.TrimSpace(a.ConductanceNetwork.Note) == "" {
		return reject("assumptions.conductance_network.note", "不能为空")
	}
	if len(a.ConductanceNetwork.Couplings) == 0 {
		return reject("assumptions.conductance_network.couplings", "没有正的导热时不要写这一对象")
	}
	_, _, arrayRadiator, err := EffectiveConductances(a)
	if err != nil {
		return err
	}
	touchesRadiator := arrayRadiator > 0
	for _, c := range a.ConductanceNetwork.Couplings {
		from, to, ok := canonicalEndpoints(c.From, c.To)
		if ok && (from == NodeRadiator || to == NodeRadiator) && c.ConductanceWPerK > 0 {
			touchesRadiator = true
		}
	}
	if touchesRadiator && radiatorCount == 0 {
		return reject("assumptions.conductance_network", "没有散热面，不能发表到散热面的导热")
	}
	return nil
}

func validateIntervalLoad(path string, value float64, unit, source, note string) error {
	if err := quantity(path, Quantity{Value: value, Unit: unit, Source: source}, "W"); err != nil {
		return err
	}
	if value < 0 {
		return reject(path+".value", "不能为负")
	}
	if strings.TrimSpace(note) == "" {
		return reject(path+".note", "不能为空")
	}
	return nil
}

func validateBattery(b Battery) error {
	if err := quantity("assumptions.battery.energy_capacity_j", b.EnergyCapacityJ, "J"); err != nil {
		return err
	}
	if b.EnergyCapacityJ.Value < 0 {
		return reject("assumptions.battery.energy_capacity_j.value", "不能为负")
	}
	if err := quantity("assumptions.battery.usable_fraction", b.UsableFraction, "1"); err != nil {
		return err
	}
	if err := openUnitInterval("assumptions.battery.usable_fraction.value", b.UsableFraction.Value); err != nil {
		return err
	}
	if err := quantity("assumptions.battery.charge_discharge_efficiency", b.ChargeDischargeEfficiency, "1"); err != nil {
		return err
	}
	if err := openUnitInterval("assumptions.battery.charge_discharge_efficiency.value", b.ChargeDischargeEfficiency.Value); err != nil {
		return err
	}
	if strings.TrimSpace(b.Note) == "" {
		return reject("assumptions.battery.note", "不能为空")
	}
	return nil
}

func validateAttitudeMode(m AttitudeMode) error {
	switch m.Mode {
	case AttitudeModeNadirPointing, AttitudeModeVelocityRollToZenith:
	default:
		return reject("assumptions.attitude_mode.mode", "只能是 nadir_pointing 或 velocity_roll_to_zenith")
	}
	if err := requireSource("assumptions.attitude_mode.source", m.Source); err != nil {
		return err
	}
	if strings.TrimSpace(m.Note) == "" {
		return reject("assumptions.attitude_mode.note", "不能为空")
	}
	return nil
}

func validateArrayPointing(m ArrayPointing) error {
	switch m.Mode {
	case ArrayPointingBodyFixed, ArrayPointingSunFacing:
	default:
		return reject("assumptions.array_pointing.mode", "只能是 body_fixed 或 sun_facing")
	}
	if err := requireSource("assumptions.array_pointing.source", m.Source); err != nil {
		return err
	}
	if strings.TrimSpace(m.Note) == "" {
		return reject("assumptions.array_pointing.note", "不能为空")
	}
	return nil
}

func validateBody(b Body) error {
	if b.SizeM.Unit != "m" {
		return reject("body.size_m.unit", "必须是 m")
	}
	if err := requireSource("body.size_m.source", b.SizeM.Source); err != nil {
		return err
	}
	if !umath.Finite(b.SizeM.X) || !umath.Finite(b.SizeM.Y) || !umath.Finite(b.SizeM.Z) || b.SizeM.X <= 0 || b.SizeM.Y <= 0 || b.SizeM.Z <= 0 {
		return reject("body.size_m", "x、y、z 必须是大于 0 的有限数，单位 m")
	}
	if len(b.Faces) != len(faceOrder) {
		return reject("body.faces", "必须正好有 +X -X +Y -Y +Z -Z 六个面")
	}
	for i, face := range b.Faces {
		path := indexPath("body.faces", i)
		ok := false
		for _, name := range faceOrder {
			if face.Name == name {
				ok = true
				break
			}
		}
		if !ok {
			return reject(path+".name", "面名必须是 +X、-X、+Y、-Y、+Z 或 -Z")
		}
		for j := 0; j < i; j++ {
			if b.Faces[j].Name == face.Name {
				return reject(path+".name", "面名重复")
			}
		}
		if err := unitInterval(path+".solar_absorptance", face.SolarAbsorptance); err != nil {
			return err
		}
		if err := unitInterval(path+".ir_emissivity", face.IREmissivity); err != nil {
			return err
		}
		if face.ThermalRole != ThermalExposed && face.ThermalRole != ThermalOccluded {
			return reject(path+".thermal_role", "必须是 exposed 或 occluded")
		}
		if err := requireSource(path+".source", face.Source); err != nil {
			return err
		}
	}
	return nil
}

func validatePanelLengths(path, unit string, width, height, thickness float64, normal, center [3]float64) error {
	if unit != "m" {
		return reject(path+".length_unit", "必须是 m")
	}
	if !positiveFinite(width) || !positiveFinite(height) || !positiveFinite(thickness) {
		return reject(path, "宽、高、厚必须是大于 0 的有限数，单位 m")
	}
	n := umath.Vec3{X: normal[0], Y: normal[1], Z: normal[2]}
	if !n.Finite() {
		return reject(path+".normal_body", "法向必须是有限数")
	}
	length := n.Len()
	if math.Abs(length-1) > 1e-6 {
		return reject(path+".normal_body", "法向必须已经是单位向量，本切片不另行归一化")
	}
	c := umath.Vec3{X: center[0], Y: center[1], Z: center[2]}
	if !c.Finite() {
		return reject(path+".center_body_m", "中心坐标必须是有限数，单位 m")
	}
	return nil
}

func uniqueName(names *[]string, path, name string) error {
	if strings.TrimSpace(name) == "" {
		return reject(path, "不能为空")
	}
	for _, existing := range *names {
		if existing == name {
			return reject(path, "名称与已有表面重复: "+name)
		}
	}
	*names = append(*names, name)
	return nil
}

func quantity(path string, q Quantity, unit string) error {
	if q.Unit != unit {
		return reject(path+".unit", "必须是 "+unit)
	}
	if !umath.Finite(q.Value) {
		return reject(path+".value", "必须是有限数")
	}
	return requireSource(path+".source", q.Source)
}

func requireSource(path, source string) error {
	switch source {
	case SourceOfficialSpec, SourceMeasured, SourceCalibrated, SourceEstimated, SourceAssumed:
		return nil
	default:
		return reject(path, "来源必须是 official_spec、measured、calibrated、estimated 或 assumed")
	}
}

func requireToken(path, value string) error {
	if value == "" || strings.TrimSpace(value) != value {
		return reject(path, "不能为空，也不能带首尾空白")
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return reject(path, "不能含有控制字符")
		}
	}
	return nil
}

func unitInterval(path string, v float64) error {
	if !umath.Finite(v) || v < 0 || v > 1 {
		return reject(path, "必须在 [0, 1]")
	}
	return nil
}

func iamB0(v float64) error {
	if !umath.Finite(v) || v < 0 || v > IamB0Max {
		return reject("assumptions.iam_b0", "必须在 [0, 5]。0 表示不再乘入射角修正")
	}
	return nil
}

func lineLossFraction(v float64) error {
	if !umath.Finite(v) || v < 0 || v >= 1 {
		return reject("assumptions.line_loss_fraction", "必须在 [0, 1)。0 表示不另计线损")
	}
	return nil
}

func eolDegradation(v float64) error {
	if !umath.Finite(v) || v < 0 || v >= 1 {
		return reject("assumptions.eol_degradation", "必须在 [0, 1)。0 表示仍用寿初电池效率")
	}
	return nil
}

func designMarginFraction(v float64) error {
	if !umath.Finite(v) || v < 0 || v >= 1 {
		return reject("assumptions.design_margin_fraction", "必须在 [0, 1)。0 表示不另计设计裕度")
	}
	return nil
}

func bodyRadiatorConductance(v float64) error {
	if !umath.Finite(v) || v < 0 || v > BodyRadiatorConductanceMaxWPerK {
		return reject("assumptions.body_radiator_conductance_w_per_k", "必须在 [0, 20]，单位 W/K。0 表示散热面仍留在本体节点")
	}
	return nil
}

func arrayBodyConductance(v float64) error {
	if !umath.Finite(v) || v < 0 || v > ArrayBodyConductanceMaxWPerK {
		return reject("assumptions.array_body_conductance_w_per_k", "必须在 [0, 20]，单位 W/K。0 表示帆板节点仍不与本体交换热量")
	}
	return nil
}

func efficiencyTemperatureCoeff(path string, v float64) error {
	if !umath.Finite(v) || v < EfficiencyTemperatureCoeffMinPerK || v > EfficiencyTemperatureCoeffMaxPerK {
		return reject(path, "必须在 [-0.006, 0]，单位 1/K。0 是常效率路径")
	}
	return nil
}

func openUnitInterval(path string, v float64) error {
	if !umath.Finite(v) || v <= 0 || v > 1 {
		return reject(path, "必须在 (0, 1]")
	}
	return nil
}

func positiveFinite(v float64) bool { return umath.Finite(v) && v > 0 }

func indexPath(prefix string, i int) string {
	return prefix + "[" + itoa(i) + "]"
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [16]byte
	n := len(b)
	for i > 0 {
		n--
		b[n] = byte('0' + i%10)
		i /= 10
	}
	return string(b[n:])
}
