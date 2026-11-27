package thermal

import (
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestCoupledRadiatorConservesHeatAndOmitsZeroKelvin(t *testing.T) {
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
	isolated, err := SteadyNodesN(surfaces, est, 0, 0, 0, 100, 1, core.ArrayPointingBodyFixed, 0)
	if err != nil {
		t.Fatal(err)
	}
	if isolated.RadiatorNode || isolated.Radiator.LowPresent {
		t.Fatal("导热为 0 时不应拆出散热节点")
	}
	split, err := SteadyNodesN(surfaces, est, 0, 0, 0, 100, 1, core.ArrayPointingBodyFixed, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !split.RadiatorNode || !split.Body.LowPresent || !split.Radiator.LowPresent {
		t.Fatal("正导热应同时给出本体节点和散热节点")
	}
	if split.Array.LowK != isolated.Array.LowK || split.Array.HighK != isolated.Array.HighK || split.Array.LowPresent != isolated.Array.LowPresent {
		t.Fatal("帆板包络应与孤立求解相同")
	}
	qBody, qRad, err := heatSplit(surfaces, est, 0, 0, 0, 0, 100, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	tb, tr := split.Body.LowK, split.Radiator.LowK
	leftBody := stefanBoltzmann*1*math.Pow(tb, 4) + 2*(tb-tr)
	leftRad := stefanBoltzmann*1*math.Pow(tr, 4) + 2*(tr-tb)
	if math.Abs(leftBody-qBody) > 1e-8 || math.Abs(leftRad-qRad) > 1e-8 {
		t.Fatalf("热平衡残差 %g %g，热流 %g %g", leftBody, leftRad, qBody, qRad)
	}
	if math.Abs((leftBody+leftRad)-(qBody+qRad)) > 1e-8 {
		t.Fatal("导热没有在两节点之间抵消")
	}
	wide, err := SteadyNodesN(surfaces, est, 0, 0, 0, 100, 1, core.ArrayPointingBodyFixed, 20)
	if err != nil {
		t.Fatal(err)
	}
	combined := math.Pow(100/(stefanBoltzmann*2), 0.25)
	near := math.Abs(wide.Body.LowK - wide.Radiator.LowK)
	splitGap := math.Abs(tb - tr)
	if near >= splitGap || math.Abs((wide.Body.LowK+wide.Radiator.LowK)/2-combined) > 0.2 {
		t.Fatalf("加大导热应让两节点靠近合并温度 %g，G=2 相差 %g，G=20 为 %g %g", combined, splitGap, wide.Body.LowK, wide.Radiator.LowK)
	}
	cold, err := SteadyNodesN(surfaces, est, 0, 0, 0, 0, 1, core.ArrayPointingBodyFixed, 2)
	if err != nil {
		t.Fatal(err)
	}
	if cold.Body.LowPresent || cold.Radiator.LowPresent || cold.Body.LowK != 0 || cold.Radiator.LowK != 0 {
		t.Fatal("非正热流应保持缺失，不写成 0 K")
	}
	if !cold.RadiatorNode {
		t.Fatal("导热为正时即使温度缺失也仍是散热节点路径")
	}
}
