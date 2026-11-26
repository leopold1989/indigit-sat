package power

import (
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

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
