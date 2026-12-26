package power

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func zenithWing() geometry.Surface {
	return geometry.Surface{
		Name:           "zenith",
		Role:           geometry.RoleSolarArray,
		Area:           1,
		Normal:         umath.Vec3{Z: -1},
		CellEfficiency: 1,
		PackingFactor:  1,
		GeneratesPower: true,
	}
}

func TestApplicabilityKeepsSimulatedGenerationScope(t *testing.T) {
	text := Applicability()
	for _, want := range []string{
		"eclipse samples contribute 0 W",
		"sun-facing side only",
		"efficiency_temperature_coeff_per_k",
		"scientific status remains unverified",
		"not a DET voltage model",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("适用域缺少 %q", want)
		}
	}
	if strings.Contains(text, "SAT-REQ-007") {
		t.Fatal("适用域文字不应写成 SAT-REQ-007 已满足")
	}
}

func TestInstantWattsUsesIncidenceCosineAndZeroInEclipse(t *testing.T) {
	surfaces := []geometry.Surface{zenithWing()}
	noon := environment.SunDirection(0, 0)
	got, err := InstantWatts(surfaces, noon, 1000, core.ArrayPointingBodyFixed, false)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-1000) > 1e-9 {
		t.Fatalf("天顶帆板在轨道正午发电 = %g，想要 1000", got)
	}

	eclipse, err := InstantWatts(surfaces, noon, 1000, core.ArrayPointingBodyFixed, true)
	if err != nil || eclipse != 0 {
		t.Fatalf("地影样本发电 = %g %v", eclipse, err)
	}

	midnight := environment.SunDirection(0, math.Pi)
	back, err := InstantWatts(surfaces, midnight, 1000, core.ArrayPointingBodyFixed, false)
	if err != nil || back != 0 {
		t.Fatalf("背面入射发电 = %g %v", back, err)
	}

	aimed, err := InstantWatts(surfaces, environment.SunDirection(0, math.Pi/2), 1000, core.ArrayPointingSunFacing, false)
	if err != nil || math.Abs(aimed-1000) > 1e-9 {
		t.Fatalf("对日指向发电 = %g %v", aimed, err)
	}

	passive := zenithWing()
	passive.GeneratesPower = false
	mixed := []geometry.Surface{passive, zenithWing()}
	got, err = InstantWatts(mixed, noon, 1000, core.ArrayPointingBodyFixed, false)
	if err != nil || math.Abs(got-1000) > 1e-9 {
		t.Fatalf("非发电表面不应贡献瓦特: %g %v", got, err)
	}
}

func TestInstantWattsRejectsBrokenPointingSunAndSharedFactors(t *testing.T) {
	surfaces := []geometry.Surface{zenithWing()}
	noon := environment.SunDirection(0, 0)
	if _, err := InstantWatts(surfaces, noon, 1000, "tracking_law", false); err == nil {
		t.Fatal("未知指向应拒绝")
	}
	if _, err := InstantWatts(surfaces, umath.Vec3{Z: -2}, 1000, core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("非单位太阳方向应拒绝")
	}
	if _, err := InstantWatts(surfaces, umath.Vec3{X: math.NaN()}, 1000, core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("非有限太阳方向应拒绝")
	}

	unequalIAM := []geometry.Surface{zenithWing(), zenithWing()}
	unequalIAM[1].IamB0 = 1
	if _, err := InstantWatts(unequalIAM, noon, 1000, core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("两翼入射角修正系数不同应拒绝")
	}
	unequalEOL := []geometry.Surface{zenithWing(), zenithWing()}
	unequalEOL[1].EOLDegradation = 0.1
	if _, err := InstantWatts(unequalEOL, noon, 1000, core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("两翼寿命末期退化分数不同应拒绝")
	}
	if _, err := InstantWatts(surfaces, noon, math.Inf(1), core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("非有限太阳常数应拒绝")
	}
}

func TestOrbitAverageAndEclipseEnergyRejectBrokenInputs(t *testing.T) {
	surfaces := []geometry.Surface{zenithWing()}
	if OrbitAverageWatts(surfaces, environment.Estimate{}, 1000, "tracking_law") != 0 {
		t.Fatal("发表平均在指向非法时应回到 0，不把错误写成已接受瓦特")
	}
	if _, err := OrbitAverageWattsN(surfaces, environment.Estimate{}, 1000, 0, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("空样本应拒绝")
	}
	unequal := []geometry.Surface{zenithWing(), zenithWing()}
	unequal[1].IamB0 = 2
	if _, err := OrbitAverageWattsN(unequal, environment.Estimate{}, 1000, 4, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("两翼 IAM 不同应拒绝")
	}

	if _, err := EclipseGenerationEnergyJ(surfaces, environment.Estimate{}, 1000, 4, "tracking_law", 10); err == nil {
		t.Fatal("未知指向不应给出地影发电能量")
	}
	if _, err := EclipseGenerationEnergyJ(surfaces, environment.Estimate{}, 1000, 4, core.ArrayPointingBodyFixed, math.NaN()); err == nil {
		t.Fatal("非有限地影时长应拒绝")
	}
	if _, err := EclipseGenerationEnergyJ(surfaces, environment.Estimate{}, 1000, 4, core.ArrayPointingBodyFixed, -1); err == nil {
		t.Fatal("负地影时长应拒绝")
	}
	unequalEOL := []geometry.Surface{zenithWing(), zenithWing()}
	unequalEOL[1].EOLDegradation = 0.2
	if _, err := EclipseGenerationEnergyJ(unequalEOL, environment.Estimate{EclipseHalfAngleRad: 1}, 1000, 8, core.ArrayPointingBodyFixed, 100); err == nil {
		t.Fatal("两翼寿命末期分数不同应拒绝")
	}

	noon := mustEvalEstimate(t, 12)
	energy, err := EclipseGenerationEnergyJ(surfaces, noon, 1361, environment.SamplesPerOrbit, core.ArrayPointingSunFacing, noon.EclipseFraction*noon.PeriodS)
	if err != nil {
		t.Fatal(err)
	}
	if energy != 0 {
		t.Fatalf("当前模型地影发电能量应为 0 J，得到 %g", energy)
	}
}

func TestSharedFactorsSkipPassiveSurfacesAndRejectOutOfRange(t *testing.T) {
	passive := zenithWing()
	passive.GeneratesPower = false
	passive.LineLossFraction = 0.9
	frac, err := SharedLineLossFraction([]geometry.Surface{passive})
	if err != nil || frac != 0 {
		t.Fatalf("没有发电表面时线损 = %g %v", frac, err)
	}
	bad := zenithWing()
	bad.LineLossFraction = 1
	if _, err := SharedLineLossFraction([]geometry.Surface{bad}); err == nil {
		t.Fatal("线损分数 1 应拒绝")
	}
	bad = zenithWing()
	bad.IamB0 = 5.1
	if _, err := SharedIamB0([]geometry.Surface{bad}); err == nil {
		t.Fatal("IAM 系数 5.1 应拒绝")
	}
	bad = zenithWing()
	bad.DesignMarginFraction = -0.1
	if _, err := SharedDesignMarginFraction([]geometry.Surface{bad}); err == nil {
		t.Fatal("负设计裕度应拒绝")
	}

	eta, err := EffectiveCellEfficiency(0.3, 0.03)
	if err != nil || math.Abs(eta-0.3*0.97) > 1e-15 {
		t.Fatalf("有效效率 = %g %v", eta, err)
	}
	if _, err := EffectiveCellEfficiency(1.2, 0.03); err == nil {
		t.Fatal("寿命末期之后效率超出 [0, 1] 应拒绝")
	}
	if _, err := EffectiveCellEfficiency(0.3, 1); err == nil {
		t.Fatal("寿命末期分数 1 应拒绝")
	}

	if _, err := IncidenceScale(0, 0.5); err == nil {
		t.Fatal("非正入射余弦不应做入射角修正")
	}
	if _, err := IncidenceScale(0.8, 5.1); err == nil {
		t.Fatal("超上界 IAM 系数应拒绝")
	}
	if _, err := IncidenceScale(math.NaN(), 0.5); err == nil {
		t.Fatal("非有限余弦应拒绝")
	}
	beam, err := directBeam(0.8, 0)
	if err != nil || beam != 0.8 {
		t.Fatalf("系数为 0 时直射因子 = %g %v", beam, err)
	}
	if _, err := directBeam(0.8, -0.1); err == nil {
		t.Fatal("负 IAM 系数应拒绝")
	}

	got, err := deliveredElectrical(100, 0.05, 0.03)
	if err != nil || math.Abs(got-100*0.95*0.97) > 1e-12 {
		t.Fatalf("线损后再计裕度 = %g %v", got, err)
	}
	if _, err := deliveredElectrical(100, 0, 1); err == nil {
		t.Fatal("设计裕度 1 应拒绝")
	}
	if _, err := scaleOneMinus(math.Inf(1), 0.05, "超出", "不是有限数", true); err == nil {
		t.Fatal("非有限缩放结果应拒绝")
	}
}

func mustEvalEstimate(t *testing.T, hour float64) environment.Estimate {
	t.Helper()
	est, err := environment.Evaluate(environment.Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     hour,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	return est
}
