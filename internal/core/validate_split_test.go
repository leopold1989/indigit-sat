package core

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func assertRejectPath(t *testing.T, err error, wantPath string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want reject at %q", wantPath)
	}
	var input *InputError
	if !errors.As(err, &input) {
		t.Fatalf("got %T %v, want *InputError", err, err)
	}
	if input.Path != wantPath {
		t.Fatalf("path = %q, want %q (reason %q)", input.Path, wantPath, input.Reason)
	}
}

func exampleAssumptions(t *testing.T) Assumptions {
	t.Helper()
	return exampleScheme(t).Assumptions
}

func TestValidateAssumptionsBoundaries(t *testing.T) {
	t.Parallel()
	radiators := 1
	base := exampleAssumptions(t)
	if err := validateAssumptions(base, radiators); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		mutate   func(*Assumptions)
		wantPath string
	}{
		{
			name:     "empty note",
			mutate:   func(a *Assumptions) { a.Note = "  " },
			wantPath: "assumptions.note",
		},
		{
			name:     "wrong attitude token",
			mutate:   func(a *Assumptions) { a.Attitude = "earth_fixed" },
			wantPath: "assumptions.attitude",
		},
		{
			name: "non-positive earth radius",
			mutate: func(a *Assumptions) {
				a.EarthRadiusM.Value = 0
			},
			wantPath: "assumptions",
		},
		{
			name: "solar declination above pi/2",
			mutate: func(a *Assumptions) {
				a.SolarDeclinationRad.Value = math.Pi
			},
			wantPath: "assumptions.solar_declination_rad.value",
		},
		{
			name: "albedo above one",
			mutate: func(a *Assumptions) {
				a.Albedo.Value = 1.01
			},
			wantPath: "assumptions.albedo.value",
		},
		{
			name: "negative earth ir",
			mutate: func(a *Assumptions) {
				a.EarthIRWM2.Value = -0.1
			},
			wantPath: "assumptions.earth_ir_w_m2.value",
		},
		{
			name: "line loss at one",
			mutate: func(a *Assumptions) {
				a.LineLossFraction = 1
			},
			wantPath: "assumptions.line_loss_fraction",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := exampleAssumptions(t)
			tc.mutate(&a)
			assertRejectPath(t, validateAssumptions(a, radiators), tc.wantPath)
		})
	}
}

func TestValidateConductanceNetworkBoundaries(t *testing.T) {
	t.Parallel()
	net := exampleAssumptions(t)
	net.ConductanceNetwork = &ConductanceNetwork{
		Note: "假定线性导热网络，只用于边界单测。",
		Couplings: []ConductanceCoupling{
			{From: "array", To: "radiator", ConductanceWPerK: 0.04},
		},
	}

	if err := validateConductanceNetwork(net, 1); err != nil {
		t.Fatal(err)
	}
	if err := validateConductanceNetwork(Assumptions{}, 0); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		a        Assumptions
		rads     int
		wantPath string
	}{
		{
			name: "empty note",
			a: Assumptions{
				ConductanceNetwork: &ConductanceNetwork{
					Note: " ",
					Couplings: []ConductanceCoupling{
						{From: "body", To: "array", ConductanceWPerK: 0.1},
					},
				},
			},
			rads:     1,
			wantPath: "assumptions.conductance_network.note",
		},
		{
			name: "empty couplings",
			a: Assumptions{
				ConductanceNetwork: &ConductanceNetwork{
					Note:      "没有正的导热时不要写这一对象。",
					Couplings: nil,
				},
			},
			rads:     1,
			wantPath: "assumptions.conductance_network.couplings",
		},
		{
			name:     "radiator coupling without radiator surfaces",
			a:        net,
			rads:     0,
			wantPath: "assumptions.conductance_network",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertRejectPath(t, validateConductanceNetwork(tc.a, tc.rads), tc.wantPath)
		})
	}
}

func TestValidateIntervalLoadBoundaries(t *testing.T) {
	t.Parallel()
	const path = "assumptions.sunlit_load_w"
	ok := func(value float64) error {
		return validateIntervalLoad(path, value, "W", SourceAssumed, "日照区间负载说明。")
	}
	if err := ok(0); err != nil {
		t.Fatal(err)
	}
	if err := ok(42); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		value    float64
		unit     string
		source   string
		note     string
		wantPath string
	}{
		{name: "wrong unit", value: 1, unit: "kW", source: SourceAssumed, note: "n", wantPath: path + ".unit"},
		{name: "negative value", value: -0.1, unit: "W", source: SourceAssumed, note: "n", wantPath: path + ".value"},
		{name: "bad source", value: 1, unit: "W", source: "simulated", note: "n", wantPath: path + ".source"},
		{name: "empty note", value: 1, unit: "W", source: SourceAssumed, note: "  ", wantPath: path + ".note"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertRejectPath(t, validateIntervalLoad(path, tc.value, tc.unit, tc.source, tc.note), tc.wantPath)
		})
	}
}

func TestValidateBatteryBoundaries(t *testing.T) {
	t.Parallel()
	base := exampleAssumptions(t).Battery
	if err := validateBattery(base); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		mutate   func(*Battery)
		wantPath string
	}{
		{
			name: "capacity unit",
			mutate: func(b *Battery) {
				b.EnergyCapacityJ.Unit = "Wh"
			},
			wantPath: "assumptions.battery.energy_capacity_j.unit",
		},
		{
			name: "negative capacity",
			mutate: func(b *Battery) {
				b.EnergyCapacityJ.Value = -1
			},
			wantPath: "assumptions.battery.energy_capacity_j.value",
		},
		{
			name: "usable fraction zero",
			mutate: func(b *Battery) {
				b.UsableFraction.Value = 0
			},
			wantPath: "assumptions.battery.usable_fraction.value",
		},
		{
			name: "charge efficiency zero",
			mutate: func(b *Battery) {
				b.ChargeDischargeEfficiency.Value = 0
			},
			wantPath: "assumptions.battery.charge_discharge_efficiency.value",
		},
		{
			name: "empty note",
			mutate: func(b *Battery) {
				b.Note = ""
			},
			wantPath: "assumptions.battery.note",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b := base
			tc.mutate(&b)
			assertRejectPath(t, validateBattery(b), tc.wantPath)
		})
	}
}

func TestValidateAttitudeModeBoundaries(t *testing.T) {
	t.Parallel()
	base := exampleAssumptions(t).AttitudeMode
	if err := validateAttitudeMode(base); err != nil {
		t.Fatal(err)
	}
	if err := validateAttitudeMode(AttitudeMode{Mode: AttitudeModeVelocityRollToZenith, Source: SourceAssumed, Note: "说明"}); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		mode     AttitudeMode
		wantPath string
	}{
		{
			name:     "unknown mode",
			mode:     AttitudeMode{Mode: "controlled", Source: SourceAssumed, Note: "说明"},
			wantPath: "assumptions.attitude_mode.mode",
		},
		{
			name:     "bad source",
			mode:     AttitudeMode{Mode: AttitudeModeNadirPointing, Source: "simulated", Note: "说明"},
			wantPath: "assumptions.attitude_mode.source",
		},
		{
			name:     "empty note",
			mode:     AttitudeMode{Mode: AttitudeModeNadirPointing, Source: SourceAssumed, Note: " "},
			wantPath: "assumptions.attitude_mode.note",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertRejectPath(t, validateAttitudeMode(tc.mode), tc.wantPath)
		})
	}
}

func TestValidateArrayPointingBoundaries(t *testing.T) {
	t.Parallel()
	base := exampleAssumptions(t).ArrayPointing
	if err := validateArrayPointing(base); err != nil {
		t.Fatal(err)
	}
	if err := validateArrayPointing(ArrayPointing{Mode: ArrayPointingSunFacing, Source: SourceAssumed, Note: "说明"}); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		mode     ArrayPointing
		wantPath string
	}{
		{
			name:     "unknown mode",
			mode:     ArrayPointing{Mode: "tracking_law", Source: SourceAssumed, Note: "说明"},
			wantPath: "assumptions.array_pointing.mode",
		},
		{
			name:     "bad source",
			mode:     ArrayPointing{Mode: ArrayPointingBodyFixed, Source: "simulated", Note: "说明"},
			wantPath: "assumptions.array_pointing.source",
		},
		{
			name:     "empty note",
			mode:     ArrayPointing{Mode: ArrayPointingBodyFixed, Source: SourceAssumed, Note: "\t"},
			wantPath: "assumptions.array_pointing.note",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertRejectPath(t, validateArrayPointing(tc.mode), tc.wantPath)
		})
	}
}

func TestValidateNodalLocalTimeHBoundaries(t *testing.T) {
	t.Parallel()
	const basePath = "orbit.nodal_local_time_h"
	const kindReason = "测试：只能是 ltan"
	ok := NodalLocalTime{
		Value:    6,
		Unit:     "h",
		Source:   SourceAssumed,
		NodeKind: NodeKindLTAN,
		Note:     "升交点地方时。",
	}
	if err := validateNodalLocalTimeH(basePath, ok, kindReason); err != nil {
		t.Fatal(err)
	}
	for _, value := range []float64{0, 23.999} {
		n := ok
		n.Value = value
		if err := validateNodalLocalTimeH(basePath, n, kindReason); err != nil {
			t.Fatalf("value %g: %v", value, err)
		}
	}

	cases := []struct {
		name     string
		n        NodalLocalTime
		wantPath string
	}{
		{
			name:     "wrong unit",
			n:        NodalLocalTime{Value: 6, Unit: "s", Source: SourceAssumed, NodeKind: NodeKindLTAN, Note: "n"},
			wantPath: basePath + ".unit",
		},
		{
			name:     "wrong node kind",
			n:        NodalLocalTime{Value: 6, Unit: "h", Source: SourceAssumed, NodeKind: "ltdn", Note: "n"},
			wantPath: basePath + ".node_kind",
		},
		{
			name:     "empty note",
			n:        NodalLocalTime{Value: 6, Unit: "h", Source: SourceAssumed, NodeKind: NodeKindLTAN, Note: ""},
			wantPath: basePath + ".note",
		},
		{
			name:     "negative value",
			n:        NodalLocalTime{Value: -0.1, Unit: "h", Source: SourceAssumed, NodeKind: NodeKindLTAN, Note: "n"},
			wantPath: basePath + ".value",
		},
		{
			name:     "value at 24",
			n:        NodalLocalTime{Value: 24, Unit: "h", Source: SourceAssumed, NodeKind: NodeKindLTAN, Note: "n"},
			wantPath: basePath + ".value",
		},
		{
			name:     "bad source",
			n:        NodalLocalTime{Value: 6, Unit: "h", Source: "simulated", NodeKind: NodeKindLTAN, Note: "n"},
			wantPath: basePath + ".source",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertRejectPath(t, validateNodalLocalTimeH(basePath, tc.n, kindReason), tc.wantPath)
		})
	}
}

func TestFaceOrderAndValidatePrimitives(t *testing.T) {
	t.Parallel()
	if len(faceOrder) != 6 {
		t.Fatalf("faceOrder len = %d", len(faceOrder))
	}
	for i, name := range faceOrder {
		if !strings.HasPrefix(name, "+") && !strings.HasPrefix(name, "-") {
			t.Fatalf("faceOrder[%d] = %q", i, name)
		}
	}

	names := []string{"wing_pos_y"}
	if err := uniqueName(&names, "radiators[0].name", "radiator_nadir"); err != nil {
		t.Fatal(err)
	}
	if err := uniqueName(&names, "radiators[1].name", "wing_pos_y"); err == nil {
		t.Fatal("duplicate name should be rejected")
	}
	assertRejectPath(t, uniqueName(&names, "solar_arrays[0].name", "  "), "solar_arrays[0].name")

	q := Quantity{Value: 1, Unit: "m", Source: SourceAssumed}
	if err := quantity("orbit.altitude_m", q, "m"); err != nil {
		t.Fatal(err)
	}
	assertRejectPath(t, quantity("orbit.altitude_m", Quantity{Value: 1, Unit: "km", Source: SourceAssumed}, "m"), "orbit.altitude_m.unit")
	assertRejectPath(t, quantity("orbit.altitude_m", Quantity{Value: math.NaN(), Unit: "m", Source: SourceAssumed}, "m"), "orbit.altitude_m.value")
	assertRejectPath(t, requireSource("orbit.altitude_m.source", "measured-ish"), "orbit.altitude_m.source")
	assertRejectPath(t, requireToken("id", " scheme-a"), "id")
	assertRejectPath(t, unitInterval("face.solar_absorptance", 1.1), "face.solar_absorptance")
	if err := unitInterval("face.solar_absorptance", 1); err != nil {
		t.Fatal(err)
	}
	assertRejectPath(t, openUnitInterval("assumptions.battery.usable_fraction.value", 0), "assumptions.battery.usable_fraction.value")
	if err := openUnitInterval("assumptions.battery.usable_fraction.value", 1); err != nil {
		t.Fatal(err)
	}
}
