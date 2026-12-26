package core

import (
	"math"
	"testing"
)

func TestValidateRejectsTopLevelContractBreaks(t *testing.T) {
	s := exampleScheme(t)
	if err := Validate(s); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		mutate   func(*Scheme)
		wantPath string
	}{
		{name: "schema", mutate: func(s *Scheme) { s.Schema = "indigit-sat.scheme/v1" }, wantPath: "schema"},
		{name: "empty id", mutate: func(s *Scheme) { s.ID = "" }, wantPath: "id"},
		{name: "padded id", mutate: func(s *Scheme) { s.ID = " scheme-a" }, wantPath: "id"},
		{name: "control id", mutate: func(s *Scheme) { s.ID = "scheme-a\n" }, wantPath: "id"},
		{name: "empty name", mutate: func(s *Scheme) { s.Name = "  " }, wantPath: "name"},
		{name: "empty note", mutate: func(s *Scheme) { s.Note = "" }, wantPath: "note"},
		{name: "zero altitude", mutate: func(s *Scheme) { s.Orbit.AltitudeM.Value = 0 }, wantPath: "orbit.altitude_m.value"},
		{name: "negative altitude", mutate: func(s *Scheme) { s.Orbit.AltitudeM.Value = -1 }, wantPath: "orbit.altitude_m.value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := exampleScheme(t)
			tc.mutate(&got)
			assertRejectPath(t, Validate(got), tc.wantPath)
		})
	}
}

func TestValidateLaunchRejectsIncompletePublishedConstraint(t *testing.T) {
	base, err := decodeForTest(t, readExample(t, "../../configs/schemes/scheme-launch-match.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(base); err != nil {
		t.Fatal(err)
	}
	if base.Launch == nil || base.Launch.MassKg.Value != 8 || base.Launch.EnvelopeM.X != 0.3 {
		t.Fatalf("发射约束 = %+v", base.Launch)
	}

	cases := []struct {
		name     string
		mutate   func(*LaunchConstraint)
		wantPath string
	}{
		{name: "empty note", mutate: func(l *LaunchConstraint) { l.Note = " " }, wantPath: "launch.note"},
		{name: "envelope unit", mutate: func(l *LaunchConstraint) { l.EnvelopeM.Unit = "km" }, wantPath: "launch.envelope_m.unit"},
		{name: "envelope source", mutate: func(l *LaunchConstraint) { l.EnvelopeM.Source = "simulated" }, wantPath: "launch.envelope_m.source"},
		{name: "envelope note", mutate: func(l *LaunchConstraint) { l.EnvelopeM.Note = "" }, wantPath: "launch.envelope_m.note"},
		{name: "envelope nan", mutate: func(l *LaunchConstraint) { l.EnvelopeM.Y = math.NaN() }, wantPath: "launch.envelope_m"},
		{name: "injection note", mutate: func(l *LaunchConstraint) { l.Injection.Note = "\t" }, wantPath: "launch.injection.note"},
		{name: "injection altitude unit", mutate: func(l *LaunchConstraint) { l.Injection.AltitudeM.Unit = "km" }, wantPath: "launch.injection.altitude_m.unit"},
		{name: "injection altitude zero", mutate: func(l *LaunchConstraint) { l.Injection.AltitudeM.Value = 0 }, wantPath: "launch.injection.altitude_m.value"},
		{name: "injection ltan 24", mutate: func(l *LaunchConstraint) { l.Injection.NodalLocalTimeH.Value = 24 }, wantPath: "launch.injection.nodal_local_time_h.value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeForTest(t, readExample(t, "../../configs/schemes/scheme-launch-match.json"))
			if err != nil {
				t.Fatal(err)
			}
			tc.mutate(got.Launch)
			assertRejectPath(t, Validate(got), tc.wantPath)
		})
	}
}

func TestValidateBodyAndPanelBoundaries(t *testing.T) {
	s := exampleScheme(t)
	if len(s.Body.Faces) != 6 || len(s.SolarArrays) != 2 || len(s.Radiators) != 1 {
		t.Fatalf("方案 A 表面数 body=%d arrays=%d radiators=%d", len(s.Body.Faces), len(s.SolarArrays), len(s.Radiators))
	}

	cases := []struct {
		name     string
		mutate   func(*Scheme)
		wantPath string
	}{
		{name: "body unit", mutate: func(s *Scheme) { s.Body.SizeM.Unit = "km" }, wantPath: "body.size_m.unit"},
		{name: "body source", mutate: func(s *Scheme) { s.Body.SizeM.Source = "simulated" }, wantPath: "body.size_m.source"},
		{name: "body size zero", mutate: func(s *Scheme) { s.Body.SizeM.X = 0 }, wantPath: "body.size_m"},
		{name: "five faces", mutate: func(s *Scheme) { s.Body.Faces = s.Body.Faces[:5] }, wantPath: "body.faces"},
		{name: "bad face name", mutate: func(s *Scheme) { s.Body.Faces[0].Name = "+Q" }, wantPath: "body.faces[0].name"},
		{name: "duplicate face", mutate: func(s *Scheme) { s.Body.Faces[1].Name = s.Body.Faces[0].Name }, wantPath: "body.faces[1].name"},
		{name: "face absorptance", mutate: func(s *Scheme) { s.Body.Faces[0].SolarAbsorptance = 1.1 }, wantPath: "body.faces[0].solar_absorptance"},
		{name: "face emissivity", mutate: func(s *Scheme) { s.Body.Faces[2].IREmissivity = -0.1 }, wantPath: "body.faces[2].ir_emissivity"},
		{name: "thermal role", mutate: func(s *Scheme) { s.Body.Faces[0].ThermalRole = "internal" }, wantPath: "body.faces[0].thermal_role"},
		{name: "face source", mutate: func(s *Scheme) { s.Body.Faces[0].Source = "simulated" }, wantPath: "body.faces[0].source"},
		{name: "array unit", mutate: func(s *Scheme) { s.SolarArrays[0].LengthUnit = "km" }, wantPath: "solar_arrays[0].length_unit"},
		{name: "array width", mutate: func(s *Scheme) { s.SolarArrays[0].WidthM = 0 }, wantPath: "solar_arrays[0]"},
		{name: "array nan normal", mutate: func(s *Scheme) { s.SolarArrays[0].NormalBody = [3]float64{math.NaN(), 0, 0} }, wantPath: "solar_arrays[0].normal_body"},
		{name: "array inf center", mutate: func(s *Scheme) { s.SolarArrays[1].CenterBodyM = [3]float64{0, math.Inf(1), 0} }, wantPath: "solar_arrays[1].center_body_m"},
		{name: "array absorptance", mutate: func(s *Scheme) { s.SolarArrays[0].SolarAbsorptance = 1.2 }, wantPath: "solar_arrays[0].solar_absorptance"},
		{name: "array packing zero", mutate: func(s *Scheme) { s.SolarArrays[0].PackingFactor = 0 }, wantPath: "solar_arrays[0].packing_factor"},
		{name: "array source", mutate: func(s *Scheme) { s.SolarArrays[0].Source = "simulated" }, wantPath: "solar_arrays[0].source"},
		{name: "array name empty", mutate: func(s *Scheme) { s.SolarArrays[0].Name = " " }, wantPath: "solar_arrays[0].name"},
		{name: "array name collides with face", mutate: func(s *Scheme) { s.SolarArrays[0].Name = "+Y" }, wantPath: "solar_arrays[0].name"},
		{name: "wing coeff mismatch", mutate: func(s *Scheme) {
			s.SolarArrays[0].EfficiencyTemperatureCoeffPerK = -0.005
			s.SolarArrays[1].EfficiencyTemperatureCoeffPerK = -0.004
		}, wantPath: "solar_arrays.efficiency_temperature_coeff_per_k"},
		{name: "radiator unit", mutate: func(s *Scheme) { s.Radiators[0].LengthUnit = "mm" }, wantPath: "radiators[0].length_unit"},
		{name: "radiator emissivity zero", mutate: func(s *Scheme) { s.Radiators[0].IREmissivity = 0 }, wantPath: "radiators[0].ir_emissivity"},
		{name: "radiator source", mutate: func(s *Scheme) { s.Radiators[0].Source = "simulated" }, wantPath: "radiators[0].source"},
		{name: "radiator name collides", mutate: func(s *Scheme) { s.Radiators[0].Name = "wing_pos_y" }, wantPath: "radiators[0].name"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := exampleScheme(t)
			tc.mutate(&got)
			assertRejectPath(t, Validate(got), tc.wantPath)
		})
	}

	ok := exampleScheme(t)
	ok.SolarArrays[0].EfficiencyTemperatureCoeffPerK = EfficiencyTemperatureCoeffMinPerK
	ok.SolarArrays[1].EfficiencyTemperatureCoeffPerK = EfficiencyTemperatureCoeffMinPerK
	if err := Validate(ok); err != nil {
		t.Fatal(err)
	}
}

func TestValidateOptionalAssumptionRanges(t *testing.T) {
	ok := exampleScheme(t)
	ok.Assumptions.IamB0 = IamB0Max
	ok.Assumptions.EOLDegradation = 0.03
	ok.Assumptions.DesignMarginFraction = 0.03
	ok.Assumptions.BodyRadiatorConductanceWPerK = BodyRadiatorConductanceMaxWPerK
	ok.Assumptions.ArrayBodyConductanceWPerK = ArrayBodyConductanceMaxWPerK
	if err := Validate(ok); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		mutate   func(*Scheme)
		wantPath string
	}{
		{name: "iam above max", mutate: func(s *Scheme) { s.Assumptions.IamB0 = IamB0Max + 0.1 }, wantPath: "assumptions.iam_b0"},
		{name: "iam nan", mutate: func(s *Scheme) { s.Assumptions.IamB0 = math.NaN() }, wantPath: "assumptions.iam_b0"},
		{name: "eol at one", mutate: func(s *Scheme) { s.Assumptions.EOLDegradation = 1 }, wantPath: "assumptions.eol_degradation"},
		{name: "design margin negative", mutate: func(s *Scheme) { s.Assumptions.DesignMarginFraction = -0.01 }, wantPath: "assumptions.design_margin_fraction"},
		{name: "body radiator above max", mutate: func(s *Scheme) { s.Assumptions.BodyRadiatorConductanceWPerK = BodyRadiatorConductanceMaxWPerK + 0.1 }, wantPath: "assumptions.body_radiator_conductance_w_per_k"},
		{name: "array body negative", mutate: func(s *Scheme) { s.Assumptions.ArrayBodyConductanceWPerK = -0.01 }, wantPath: "assumptions.array_body_conductance_w_per_k"},
		{name: "coeff below min", mutate: func(s *Scheme) {
			s.SolarArrays[0].EfficiencyTemperatureCoeffPerK = EfficiencyTemperatureCoeffMinPerK - 0.001
			s.SolarArrays[1].EfficiencyTemperatureCoeffPerK = EfficiencyTemperatureCoeffMinPerK - 0.001
		}, wantPath: "solar_arrays[0].efficiency_temperature_coeff_per_k"},
		{name: "earth radius unit", mutate: func(s *Scheme) { s.Assumptions.EarthRadiusM.Unit = "km" }, wantPath: "assumptions.earth_radius_m.unit"},
		{name: "declination below -pi/2", mutate: func(s *Scheme) { s.Assumptions.SolarDeclinationRad.Value = -math.Pi }, wantPath: "assumptions.solar_declination_rad.value"},
		{name: "sunlit load unit", mutate: func(s *Scheme) { s.Assumptions.SunlitLoadW.Unit = "kW" }, wantPath: "assumptions.sunlit_load_w.unit"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := exampleScheme(t)
			tc.mutate(&got)
			assertRejectPath(t, Validate(got), tc.wantPath)
		})
	}

	assertRejectPath(t, iamB0(-0.1), "assumptions.iam_b0")
	assertRejectPath(t, eolDegradation(math.Inf(1)), "assumptions.eol_degradation")
	assertRejectPath(t, designMarginFraction(1), "assumptions.design_margin_fraction")
	assertRejectPath(t, bodyRadiatorConductance(math.NaN()), "assumptions.body_radiator_conductance_w_per_k")
	assertRejectPath(t, arrayBodyConductance(21), "assumptions.array_body_conductance_w_per_k")
	assertRejectPath(t, efficiencyTemperatureCoeff("solar_arrays[0].efficiency_temperature_coeff_per_k", 0.001), "solar_arrays[0].efficiency_temperature_coeff_per_k")
	if err := iamB0(0); err != nil {
		t.Fatal(err)
	}
	if err := requireToken("id", "scheme-a"); err != nil {
		t.Fatal(err)
	}
}
