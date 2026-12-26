package environment

import (
	"math"
	"strings"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestOrbitNoonRejectsBrokenInputsAndUndefinedSunProjection(t *testing.T) {
	base := Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     12,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	}
	sample, err := OrbitNoon(base)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(sample.PositionM.Len()-sample.SemiMajorAxisM) > 1e-6 {
		t.Fatalf("轨道正午位置长度 = %g，半长轴 = %g", sample.PositionM.Len(), sample.SemiMajorAxisM)
	}

	broken := base
	broken.AltitudeM = 0
	if _, err := OrbitNoon(broken); err == nil || !strings.Contains(err.Error(), "轨道假设不完整") {
		t.Fatalf("不完整轨道应拒绝，得到 %v", err)
	}

	pole := base
	pole.NodalLocalTimeH = 18
	pole.SolarDeclinationRad = -0.129185526
	est, err := Evaluate(pole)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(math.Abs(est.BetaRad)-math.Pi/2) > 1e-6 {
		t.Fatalf("该假定赤纬应把 |beta| 推到 pi/2 附近，得到 %g", est.BetaRad)
	}
	if _, err := OrbitNoon(pole); err == nil || !strings.Contains(err.Error(), "轨道正午没有定义") {
		t.Fatalf("太阳沿轨道法向时正午应拒绝，得到 %v", err)
	}
}

func TestEarthBlocksSegmentRejectsNonFiniteAndMissesFarChord(t *testing.T) {
	const radius = 6378137.0
	outside := radius + 500000
	far := umath.Vec3{X: outside}
	opposite := umath.Vec3{X: -outside}

	if _, err := EarthBlocksSegment(far, opposite, 0); err == nil {
		t.Fatal("半径 0 应拒绝")
	}
	if _, err := EarthBlocksSegment(far, opposite, math.NaN()); err == nil {
		t.Fatal("NaN 半径应拒绝")
	}
	if _, err := EarthBlocksSegment(umath.Vec3{X: math.NaN()}, opposite, radius); err == nil {
		t.Fatal("非有限位置应拒绝")
	}
	if _, err := EarthBlocksSegment(umath.Vec3{X: radius}, opposite, radius); err == nil {
		t.Fatal("落在球面上的起点应拒绝")
	}

	sideA := umath.Vec3{X: outside, Y: 2.0e6}
	sideB := umath.Vec3{X: outside, Y: 2.0e6 + 1000}
	blocked, err := EarthBlocksSegment(sideA, sideB, radius)
	if err != nil || blocked {
		t.Fatalf("球外远侧短弦不应被挡住，blocked=%v err=%v", blocked, err)
	}

	blocked, err = EarthBlocksSegment(far, opposite, radius)
	if err != nil || !blocked {
		t.Fatalf("对径弦应被挡住，blocked=%v err=%v", blocked, err)
	}
}

func TestPsiAndSampledEclipseCountCylinderShadow(t *testing.T) {
	if Psi(0) != PsiAt(0, SamplesPerOrbit) {
		t.Fatal("Psi 应使用发表样本数")
	}
	if _, err := SampleGrid(0); err == nil {
		t.Fatal("样本数 0 应拒绝")
	}
	if _, err := SampledEclipseFraction(0.5, 0); err == nil {
		t.Fatal("采样地影的样本数 0 应拒绝")
	}

	noon := mustEval(t, 500000, 12)
	got, err := SampledEclipseFraction(noon.EclipseHalfAngleRad, SamplesPerOrbit)
	if err != nil {
		t.Fatal(err)
	}
	if got <= 0 || math.Abs(got-noon.EclipseFraction) > 0.01 {
		t.Fatalf("采样地影分数 %g 应接近圆柱公式 %g", got, noon.EclipseFraction)
	}
	zero, err := SampledEclipseFraction(0, SamplesPerOrbit)
	if err != nil || zero != 0 {
		t.Fatalf("没有半角时采样分数 = %g %v", zero, err)
	}

	grid, err := SampleGrid(1)
	if err != nil {
		t.Fatal(err)
	}
	if grid.Count != 1 || grid.Times[0] != PsiAt(0, 1) || grid.Span != "one_nodal_orbit" {
		t.Fatalf("单样本网格 = %+v", grid)
	}
}
