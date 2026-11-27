package power

import (
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestEOLScalesGenerationAndRejectsUnequalWings(t *testing.T) {
	base := []geometry.Surface{{
		Name:           "zenith",
		Role:           geometry.RoleSolarArray,
		Area:           1,
		Normal:         umath.Vec3{Z: -1},
		CellEfficiency: 1,
		PackingFactor:  1,
		GeneratesPower: true,
	}}
	off := OrbitAverageWatts(base, environment.Estimate{}, 1000, core.ArrayPointingBodyFixed)
	on := []geometry.Surface{base[0]}
	on[0].EOLDegradation = 0.03
	got := OrbitAverageWatts(on, environment.Estimate{}, 1000, core.ArrayPointingBodyFixed)
	want := off * (1 - 0.03)
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("寿命末期后的平均 = %g，期望 %g", got, want)
	}
	if off == got {
		t.Fatal("0.03 没有改变发电")
	}
	eta, err := EffectiveCellEfficiency(0.3, 0)
	if err != nil || eta != 0.3 {
		t.Fatalf("分数为 0 时效率 = %g %v", eta, err)
	}
	eta, err = EffectiveCellEfficiency(0.3, 0.03)
	if err != nil || eta != 0.3*(1-0.03) {
		t.Fatalf("有效效率 = %g %v", eta, err)
	}
	unequal := []geometry.Surface{on[0], on[0]}
	unequal[1].EOLDegradation = 0.1
	if _, err := OrbitAverageWattsN(unequal, environment.Estimate{}, 1000, 4, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("两翼寿命末期退化分数不同却被接受")
	}
}

func TestDesignMarginScalesAfterLineLoss(t *testing.T) {
	base := []geometry.Surface{{
		Name:           "zenith",
		Role:           geometry.RoleSolarArray,
		Area:           1,
		Normal:         umath.Vec3{Z: -1},
		CellEfficiency: 1,
		PackingFactor:  1,
		GeneratesPower: true,
	}}
	off := OrbitAverageWatts(base, environment.Estimate{}, 1000, core.ArrayPointingBodyFixed)
	on := []geometry.Surface{base[0]}
	on[0].DesignMarginFraction = 0.03
	got := OrbitAverageWatts(on, environment.Estimate{}, 1000, core.ArrayPointingBodyFixed)
	want := off * (1 - 0.03)
	if got != want {
		t.Fatalf("设计裕度后的平均 = %g，期望 %g", got, want)
	}
	if off == got {
		t.Fatal("0.03 没有改变发电")
	}
	both := []geometry.Surface{base[0]}
	both[0].LineLossFraction = 0.05
	both[0].DesignMarginFraction = 0.03
	gotBoth := OrbitAverageWatts(both, environment.Estimate{}, 1000, core.ArrayPointingBodyFixed)
	wantBoth := off * (1 - 0.05) * (1 - 0.03)
	if gotBoth != wantBoth {
		t.Fatalf("线损后再计裕度 = %g，期望 %g", gotBoth, wantBoth)
	}
	unequal := []geometry.Surface{on[0], on[0]}
	unequal[1].DesignMarginFraction = 0.1
	if _, err := OrbitAverageWattsN(unequal, environment.Estimate{}, 1000, 4, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("两翼设计裕度分数不同却被接受")
	}
}

func TestLineLossScalesDeliveredAverage(t *testing.T) {
	base := []geometry.Surface{{
		Name:           "zenith",
		Role:           geometry.RoleSolarArray,
		Area:           1,
		Normal:         umath.Vec3{Z: -1},
		CellEfficiency: 1,
		PackingFactor:  1,
		GeneratesPower: true,
	}}
	off := OrbitAverageWatts(base, environment.Estimate{}, 1000, core.ArrayPointingBodyFixed)
	on := []geometry.Surface{base[0]}
	on[0].LineLossFraction = 0.05
	got := OrbitAverageWatts(on, environment.Estimate{}, 1000, core.ArrayPointingBodyFixed)
	want := off * 0.95
	if got != want {
		t.Fatalf("线损后的平均 = %g，期望 %g", got, want)
	}
	if off == got {
		t.Fatalf("0.05 没有改变发电")
	}
	unequal := []geometry.Surface{on[0], on[0]}
	unequal[1].LineLossFraction = 0.1
	if _, err := OrbitAverageWattsN(unequal, environment.Estimate{}, 1000, 4, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("两翼线损分数不同却被接受")
	}
}

func TestIncidenceScaleIsIdentityAtZeroAndAtNormal(t *testing.T) {
	scale, err := IncidenceScale(0.4, 0)
	if err != nil || scale != 1 {
		t.Fatalf("系数为 0 时修正 = %g %v", scale, err)
	}
	normal, err := IncidenceScale(1, 3)
	if err != nil || normal != 1 {
		t.Fatalf("正入射修正 = %g %v", normal, err)
	}
	got, err := IncidenceScale(0.8, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	want := 1 - 0.5*(1/0.8-1)
	if got != want {
		t.Fatalf("修正 = %g，期望 %g", got, want)
	}
	clamped, err := IncidenceScale(0.5, 3)
	if err != nil || clamped != 0 {
		t.Fatalf("负的式子应取 0，得到 %g %v", clamped, err)
	}
	base := []geometry.Surface{{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 1,
		Normal: umath.Vec3{Y: 1}, CellEfficiency: 1, PackingFactor: 1, GeneratesPower: true,
	}}
	off := OrbitAverageWatts(base, environment.Estimate{BetaRad: math.Pi / 2}, 1000, core.ArrayPointingBodyFixed)
	on := []geometry.Surface{base[0]}
	on[0].IamB0 = 3
	if OrbitAverageWatts(on, environment.Estimate{BetaRad: math.Pi / 2}, 1000, core.ArrayPointingBodyFixed) != off {
		t.Fatal("正入射时非零系数改变了纯余弦路径")
	}
	unequal := []geometry.Surface{on[0], on[0]}
	unequal[1].IamB0 = 1
	if _, err := OrbitAverageWattsN(unequal, environment.Estimate{}, 1000, 4, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("两翼入射角修正系数不同却被接受")
	}
}

func TestOrbitAverageMatchesCosineIntegral(t *testing.T) {
	// β=0 时，天顶法向的正余弦在全轨道上的平均是 1/π。这只检验采样，不是发电测量。
	surfaces := []geometry.Surface{{
		Name:           "zenith",
		Role:           geometry.RoleSolarArray,
		Area:           1,
		Normal:         umath.Vec3{Z: -1},
		CellEfficiency: 1,
		PackingFactor:  1,
		GeneratesPower: true,
	}}
	got := OrbitAverageWatts(surfaces, environment.Estimate{}, 1000, core.ArrayPointingBodyFixed)
	want := 1000 / math.Pi
	if math.Abs(got-want)/want > 1e-4 {
		t.Fatalf("平均功率 = %g，公式值 %g", got, want)
	}
}

func TestFinerGridCloserToCosineIntegral(t *testing.T) {
	surfaces := []geometry.Surface{{
		Name:           "zenith",
		Role:           geometry.RoleSolarArray,
		Area:           1,
		Normal:         umath.Vec3{Z: -1},
		CellEfficiency: 1,
		PackingFactor:  1,
		GeneratesPower: true,
	}}
	coarse, err := OrbitAverageWattsN(surfaces, environment.Estimate{}, 1000, environment.SamplesPerOrbit, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	fine, err := OrbitAverageWattsN(surfaces, environment.Estimate{}, 1000, environment.RefinementSamplesPerOrbit, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	want := 1000 / math.Pi
	if math.Abs(fine-want) >= math.Abs(coarse-want) {
		t.Fatalf("720 个样本没有比 360 个更接近公式值：粗 %g，细 %g，公式 %g", coarse, fine, want)
	}
}

func TestEclipseContributesNoPower(t *testing.T) {
	surfaces := []geometry.Surface{{
		Name:           "zenith",
		Role:           geometry.RoleSolarArray,
		Area:           1,
		Normal:         umath.Vec3{Z: -1},
		CellEfficiency: 1,
		PackingFactor:  1,
		GeneratesPower: true,
	}}
	got := OrbitAverageWatts(surfaces, environment.Estimate{EclipseHalfAngleRad: math.Pi}, 1000, core.ArrayPointingBodyFixed)
	if got != 0 {
		t.Fatalf("整轨地影时发电应为 0，得到 %g", got)
	}
	sunlit := OrbitAverageWatts(surfaces, environment.Estimate{EclipseHalfAngleRad: math.Pi}, 1000, core.ArrayPointingSunFacing)
	if sunlit != 0 {
		t.Fatalf("对日指向在整轨地影时发电应为 0，得到 %g", sunlit)
	}
}

func TestSunFacingRaisesGenerationWhenStoredNormalMissesTheSun(t *testing.T) {
	// β=0 时太阳在轨道平面内。本体 +Y 的存储法向与太阳点积为 0。
	// sun_facing 把发电法向换成太阳方向，日照样本上的余弦是 1。这不是测量。
	surfaces := []geometry.Surface{{
		Name:           "wing",
		Role:           geometry.RoleSolarArray,
		Area:           1,
		Normal:         umath.Vec3{Y: 1},
		CellEfficiency: 1,
		PackingFactor:  1,
		GeneratesPower: true,
	}}
	fixed, err := OrbitAverageWattsN(surfaces, environment.Estimate{}, 1000, environment.SamplesPerOrbit, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	aimed, err := OrbitAverageWattsN(surfaces, environment.Estimate{}, 1000, environment.SamplesPerOrbit, core.ArrayPointingSunFacing)
	if err != nil {
		t.Fatal(err)
	}
	if fixed != 0 {
		t.Fatalf("本体固定的 +Y 在 β=0 时发电应为 0，得到 %g", fixed)
	}
	if math.Abs(aimed-1000) > 1e-9 {
		t.Fatalf("对日平均功率 = %g，想要 1000", aimed)
	}
	if _, err := OrbitAverageWattsN(surfaces, environment.Estimate{}, 1000, environment.SamplesPerOrbit, "tracking_law"); err == nil {
		t.Fatal("未知指向应拒绝")
	}
}

func TestEclipseGenerationEnergyStaysZero(t *testing.T) {
	surfaces := []geometry.Surface{{
		Name:           "zenith",
		Role:           geometry.RoleSolarArray,
		Area:           1,
		Normal:         umath.Vec3{Z: -1},
		CellEfficiency: 1,
		PackingFactor:  1,
		GeneratesPower: true,
	}}
	full, err := EclipseGenerationEnergyJ(surfaces, environment.Estimate{EclipseHalfAngleRad: math.Pi}, 1361, environment.SamplesPerOrbit, core.ArrayPointingSunFacing, 1800)
	if err != nil {
		t.Fatal(err)
	}
	if full != 0 {
		t.Fatalf("整轨地影的发电能量应为 0 J，得到 %g", full)
	}
	none, err := EclipseGenerationEnergyJ(surfaces, environment.Estimate{}, 1361, environment.SamplesPerOrbit, core.ArrayPointingBodyFixed, 0)
	if err != nil {
		t.Fatal(err)
	}
	if none != 0 {
		t.Fatalf("没有地影时发电能量应为 0 J，得到 %g", none)
	}
	if _, err := EclipseGenerationEnergyJ(surfaces, environment.Estimate{}, 1361, 0, core.ArrayPointingBodyFixed, 10); err == nil {
		t.Fatal("空样本不应给出地影发电能量")
	}
}

func TestSolarAbsorptanceDoesNotChangeGeneration(t *testing.T) {
	base := geometry.Surface{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 0.12,
		Normal: umath.Vec3{Y: 1}, SolarAbsorptance: 0.92,
		CellEfficiency: 0.3, PackingFactor: 0.9, GeneratesPower: true,
	}
	other := base
	other.SolarAbsorptance = 0.6
	est := environment.Estimate{BetaRad: math.Pi / 2}
	left := OrbitAverageWatts([]geometry.Surface{base}, est, 1361, core.ArrayPointingBodyFixed)
	right := OrbitAverageWatts([]geometry.Surface{other}, est, 1361, core.ArrayPointingBodyFixed)
	want := 1361 * 0.12 * 0.3 * 0.9
	if math.Abs(left-want) > 1e-6 || left != right {
		t.Fatalf("发电 = %g %g，公式值 %g。太阳吸收率不应进入发电", left, right, want)
	}
}
