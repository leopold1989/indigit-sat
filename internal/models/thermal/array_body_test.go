package thermal

import (
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestArrayBodyCouplingConservesHeatAndKeepsRadiatorOnTheBody(t *testing.T) {
	body := geometry.Surface{
		Name: "body", Role: geometry.RoleBody, ThermalRole: core.ThermalExposed,
		Area: 1, IREmissivity: 1, Normal: umath.Vec3{Y: 1},
	}
	radiator := geometry.Surface{
		Name: "rad", Role: geometry.RoleRadiator,
		Area: 1, IREmissivity: 1, Normal: umath.Vec3{Y: 1},
	}
	array := geometry.Surface{
		Name: "array", Role: geometry.RoleSolarArray, GeneratesPower: true,
		Area: 1, IREmissivity: 1, SolarAbsorptance: 0.9, CellEfficiency: 0.3, PackingFactor: 1,
		SubstrateSolarAbsorptance: 0.4, Normal: umath.Vec3{Y: 1},
	}
	surfaces := []geometry.Surface{body, radiator, array}
	est := environment.Estimate{}
	if _, err := SteadyNodesArrayBody(surfaces, est, 0, 0, 0, 100, 1, core.ArrayPointingBodyFixed, 0, 0); err == nil {
		t.Fatal("导热为 0 不应进入帆板到本体求解")
	}
	coupled, err := SteadyNodesArrayBody(surfaces, est, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, 0)
	if err != nil {
		t.Fatal(err)
	}
	if coupled.RadiatorNode || coupled.Radiator.LowPresent {
		t.Fatal("只开帆板到本体导热时，散热面应留在本体节点")
	}
	if !coupled.Array.LowPresent || !coupled.Body.LowPresent {
		t.Fatal("正导热应同时给出帆板节点和本体节点")
	}
	isolated, err := SteadyNodesN(surfaces, est, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0)
	if err != nil {
		t.Fatal(err)
	}
	if coupled.Array.LowK == isolated.Array.LowK && coupled.Body.LowK == isolated.Body.LowK {
		t.Fatal("正导热不应与孤立节点温度完全相同")
	}
	bodyQ, arrayQ, err := heatAt(surfaces, est, 0, 1361, 0, 0, 30, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	ta, tb := coupled.Array.LowK, coupled.Body.LowK
	arrayEps := emittingArea(surfaces, true)
	bodyEps := emittingArea(surfaces, false)
	leftArray := stefanBoltzmann*arrayEps*math.Pow(ta, 4) + 0.05*(ta-tb)
	leftBody := stefanBoltzmann*bodyEps*math.Pow(tb, 4) + 0.05*(tb-ta)
	if math.Abs(leftArray-arrayQ) > 1e-8 || math.Abs(leftBody-bodyQ) > 1e-8 {
		t.Fatalf("热平衡残差 %g %g，热流 %g %g", leftArray, leftBody, arrayQ, bodyQ)
	}
	cold, err := SteadyNodesArrayBody(surfaces, est, 0, 0, 0, 0, 1, core.ArrayPointingBodyFixed, 0.05, 0)
	if err != nil {
		t.Fatal(err)
	}
	if cold.RadiatorNode || cold.Array.LowPresent || cold.Body.LowPresent || cold.Array.LowK != 0 || cold.Body.LowK != 0 {
		t.Fatal("非正热流应保持缺失，不写成 0 K")
	}
}

func TestThreeNodeConductorsConserveHeat(t *testing.T) {
	body := geometry.Surface{
		Name: "body", Role: geometry.RoleBody, ThermalRole: core.ThermalExposed,
		Area: 1, IREmissivity: 1, Normal: umath.Vec3{Y: 1},
	}
	radiator := geometry.Surface{
		Name: "rad", Role: geometry.RoleRadiator,
		Area: 1, IREmissivity: 1, Normal: umath.Vec3{Z: 1},
	}
	array := geometry.Surface{
		Name: "array", Role: geometry.RoleSolarArray, GeneratesPower: true,
		Area: 1, IREmissivity: 1, SolarAbsorptance: 0.9, CellEfficiency: 0.3, PackingFactor: 1,
		SubstrateSolarAbsorptance: 0.4, Normal: umath.Vec3{Y: 1},
	}
	surfaces := []geometry.Surface{body, radiator, array}
	est := environment.Estimate{}
	split, err := SteadyNodesArrayBody(surfaces, est, 1361, 0, 0, 40, 1, core.ArrayPointingBodyFixed, 0.05, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !split.RadiatorNode || !split.Array.LowPresent || !split.Body.LowPresent || !split.Radiator.LowPresent {
		t.Fatal("两条导热都为正时应同时给出三个节点")
	}
	arrayOnly, err := SteadyNodesArrayBody(surfaces, est, 1361, 0, 0, 40, 1, core.ArrayPointingBodyFixed, 0.05, 0)
	if err != nil {
		t.Fatal(err)
	}
	if split.Array.LowK == arrayOnly.Array.LowK && split.Body.LowK == arrayOnly.Body.LowK {
		t.Fatal("打开本体到散热面导热后，三节点温度不应与散热面留在本体时相同")
	}
	bodyCombined, arrayQ, err := heatAt(surfaces, est, 0, 1361, 0, 0, 40, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	bodyQ, radQ, err := heatSplit(surfaces, est, 0, 1361, 0, 0, 40, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs((bodyQ+radQ)-bodyCombined) > 1e-9 {
		t.Fatalf("热流拆分 %g + %g != %g", bodyQ, radQ, bodyCombined)
	}
	ta, tb, tr := split.Array.LowK, split.Body.LowK, split.Radiator.LowK
	epsA := emittingArea(surfaces, true)
	epsB := emittingAreaRole(surfaces, geometry.RoleBody)
	epsR := emittingAreaRole(surfaces, geometry.RoleRadiator)
	leftA := stefanBoltzmann*epsA*math.Pow(ta, 4) + 0.05*(ta-tb)
	leftB := stefanBoltzmann*epsB*math.Pow(tb, 4) + 0.05*(tb-ta) + 2*(tb-tr)
	leftR := stefanBoltzmann*epsR*math.Pow(tr, 4) + 2*(tr-tb)
	if math.Abs(leftA-arrayQ) > 1e-8 || math.Abs(leftB-bodyQ) > 1e-8 || math.Abs(leftR-radQ) > 1e-8 {
		t.Fatalf("三节点残差 %g %g %g，热流 %g %g %g", leftA, leftB, leftR, arrayQ, bodyQ, radQ)
	}
	if math.Abs((leftA+leftB+leftR)-(arrayQ+bodyQ+radQ)) > 1e-8 {
		t.Fatal("两条导热没有在三个节点之间抵消")
	}
}
