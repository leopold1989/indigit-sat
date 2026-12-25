package thermal

import (
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/kernel"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestSteadyNodesEnvelopeDelegatesToTheExistingSolvers(t *testing.T) {
	var port NodeEnvelope = SteadyNodesEnvelope{}
	if port.ID() != kernel.ThermalEnvelopeID || port.Role() != kernel.RoleAuthoritative {
		t.Fatalf("身份 %s %s", port.ID(), port.Role())
	}
	if err := kernel.RequireAuthoritative(port, kernel.ThermalEnvelopeID); err != nil {
		t.Fatal(err)
	}
	surfaces := []geometry.Surface{
		{Name: "body", Role: geometry.RoleBody, ThermalRole: core.ThermalExposed, Area: 1, IREmissivity: 1, Normal: umath.Vec3{Y: 1}},
		{Name: "rad", Role: geometry.RoleRadiator, Area: 1, IREmissivity: 1, Normal: umath.Vec3{Y: 1}},
		{
			Name: "array", Role: geometry.RoleSolarArray, GeneratesPower: true,
			Area: 1, IREmissivity: 1, SolarAbsorptance: 0.9, CellEfficiency: 0.3, PackingFactor: 1,
			SubstrateSolarAbsorptance: 0.4, Normal: umath.Vec3{Y: 1},
		},
	}
	base := Request{
		Surfaces: surfaces,
		Estimate: environment.Estimate{},
		Solar:    1361,
		BusLoad:  30,
		Samples:  4,
		Pointing: core.ArrayPointingBodyFixed,
	}
	got, err := port.Steady(base)
	if err != nil {
		t.Fatal(err)
	}
	want, err := SteadyNodesN(base.Surfaces, base.Estimate, base.Solar, base.Albedo, base.EarthIR, base.BusLoad, base.Samples, base.Pointing, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("孤立节点端口 %+v，函数 %+v", got, want)
	}
	samples, err := port.ArraySamples(base)
	if err != nil {
		t.Fatal(err)
	}
	wantSamples, err := ArraySampleTemperatures(base.Surfaces, base.Estimate, base.Solar, base.Albedo, base.EarthIR, base.BusLoad, base.Samples, base.Pointing)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != len(wantSamples) {
		t.Fatalf("样本数 %d %d", len(samples), len(wantSamples))
	}
	for i := range samples {
		if samples[i] != wantSamples[i] {
			t.Fatalf("样本 %d 端口 %+v，函数 %+v", i, samples[i], wantSamples[i])
		}
	}
	coupled := base
	coupled.ArrayBodyWPerK = 0.05
	coupled.BodyRadiatorWPerK = 2
	gotCoupled, err := port.Steady(coupled)
	if err != nil {
		t.Fatal(err)
	}
	wantCoupled, err := SteadyNodesArrayBody(coupled.Surfaces, coupled.Estimate, coupled.Solar, coupled.Albedo, coupled.EarthIR, coupled.BusLoad, coupled.Samples, coupled.Pointing, coupled.ArrayBodyWPerK, coupled.BodyRadiatorWPerK)
	if err != nil {
		t.Fatal(err)
	}
	if gotCoupled != wantCoupled {
		t.Fatalf("耦合端口 %+v，函数 %+v", gotCoupled, wantCoupled)
	}
	gotArray, err := port.ArraySamples(coupled)
	if err != nil {
		t.Fatal(err)
	}
	wantArray, err := CoupledArraySampleTemperatures(coupled.Surfaces, coupled.Estimate, coupled.Solar, coupled.Albedo, coupled.EarthIR, coupled.BusLoad, coupled.Samples, coupled.Pointing, coupled.ArrayBodyWPerK, coupled.BodyRadiatorWPerK)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotArray) != len(wantArray) {
		t.Fatalf("耦合样本数 %d %d", len(gotArray), len(wantArray))
	}
	for i := range gotArray {
		if gotArray[i] != wantArray[i] {
			t.Fatalf("耦合样本 %d 端口 %+v，函数 %+v", i, gotArray[i], wantArray[i])
		}
	}
	network := coupled
	network.ArrayRadiatorWPerK = 0.04
	gotNetwork, err := port.Steady(network)
	if err != nil {
		t.Fatal(err)
	}
	wantNetwork, err := SteadyNetwork(network.Surfaces, network.Estimate, network.Solar, network.Albedo, network.EarthIR, network.BusLoad, network.Samples, network.Pointing, network.ArrayBodyWPerK, network.BodyRadiatorWPerK, network.ArrayRadiatorWPerK)
	if err != nil {
		t.Fatal(err)
	}
	if gotNetwork != wantNetwork {
		t.Fatalf("网络端口 %+v，函数 %+v", gotNetwork, wantNetwork)
	}
	gotNetworkArray, err := port.ArraySamples(network)
	if err != nil {
		t.Fatal(err)
	}
	wantNetworkArray, err := NetworkArraySampleTemperatures(network.Surfaces, network.Estimate, network.Solar, network.Albedo, network.EarthIR, network.BusLoad, network.Samples, network.Pointing, network.ArrayBodyWPerK, network.BodyRadiatorWPerK, network.ArrayRadiatorWPerK)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotNetworkArray) != len(wantNetworkArray) {
		t.Fatalf("网络样本数 %d %d", len(gotNetworkArray), len(wantNetworkArray))
	}
	for i := range gotNetworkArray {
		if gotNetworkArray[i] != wantNetworkArray[i] {
			t.Fatalf("网络样本 %d 端口 %+v，函数 %+v", i, gotNetworkArray[i], wantNetworkArray[i])
		}
	}
}
