package core

import (
	"math"
	"strings"
)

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
