package power

import (
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestEfficiencyUsesArrayTemperatureOnce(t *testing.T) {
	eta, err := EfficiencyAtArrayTemperature(0.3, -0.005, 305.188877, true)
	if err != nil {
		t.Fatal(err)
	}
	want := 0.3 * (1 + -0.005*(305.188877-AssumedEfficiencyReferenceK))
	if math.Abs(eta-want) > 1e-12 {
		t.Fatalf("效率 %g，期望 %g", eta, want)
	}
	constant, err := EfficiencyAtArrayTemperature(0.3, 0, 0, false)
	if err != nil || constant != 0.3 {
		t.Fatalf("常效率 %g %v", constant, err)
	}
	if _, err := EfficiencyAtArrayTemperature(0.3, -0.005, 0, false); err == nil {
		t.Fatal("温度缺失却给出了效率")
	}
	if _, err := EfficiencyAtArrayTemperature(0.3, -0.005, -1, true); err == nil {
		t.Fatal("非正温度却给出了效率")
	}
}

func TestCorrectedAverageRejectsMissingSunlitTemperature(t *testing.T) {
	surfaces := []geometry.Surface{{
		GeneratesPower:                 true,
		Area:                           0.12,
		CellEfficiency:                 0.3,
		PackingFactor:                  0.9,
		EfficiencyTemperatureCoeffPerK: -0.005,
	}}
	sunlit := environment.Estimate{}
	if _, err := OrbitAverageCorrectedN(surfaces, sunlit, 1361, 1, core.ArrayPointingSunFacing, []ArrayNodeSample{{Present: false}}); err == nil {
		t.Fatal("日照样本温度缺失却给出了轨道平均")
	}
	eclipse := environment.Estimate{EclipseHalfAngleRad: math.Pi + 1e-6}
	watts, err := OrbitAverageCorrectedN(surfaces, eclipse, 1361, 1, core.ArrayPointingSunFacing, []ArrayNodeSample{{Present: false}})
	if err != nil || watts != 0 {
		t.Fatalf("地影样本应为 0 W，得到 %g %v", watts, err)
	}
	constant := surfaces
	constant[0].EfficiencyTemperatureCoeffPerK = 0
	if _, err := OrbitAverageCorrectedN(constant, sunlit, 1361, 1, core.ArrayPointingSunFacing, []ArrayNodeSample{{Present: false}}); err == nil {
		t.Fatal("常效率路径不应走温度修正")
	}
}
