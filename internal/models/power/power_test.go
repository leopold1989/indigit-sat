package power

import (
	"math"
	"testing"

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
	got := OrbitAverageWatts(surfaces, environment.Estimate{}, 1000)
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
	coarse, err := OrbitAverageWattsN(surfaces, environment.Estimate{}, 1000, environment.SamplesPerOrbit)
	if err != nil {
		t.Fatal(err)
	}
	fine, err := OrbitAverageWattsN(surfaces, environment.Estimate{}, 1000, environment.RefinementSamplesPerOrbit)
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
	got := OrbitAverageWatts(surfaces, environment.Estimate{EclipseHalfAngleRad: math.Pi}, 1000)
	if got != 0 {
		t.Fatalf("整轨地影时发电应为 0，得到 %g", got)
	}
}
