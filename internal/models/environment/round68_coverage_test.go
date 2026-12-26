package environment

import (
	"math"
	"strings"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestBetaFromLTANKeepsTerminatorInsideClampAndRejectsNonFiniteSine(t *testing.T) {
	over, err := betaFromLTAN(0.10471975511965977, 1.4660765716752369, 18)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(over-math.Pi/2) > 1e-12 {
		t.Fatalf("晨昏附近的 beta = %g", over)
	}

	nanBeta, err := betaFromLTAN(math.NaN(), 0, 12)
	if err != nil || !math.IsNaN(nanBeta) {
		t.Fatalf("非有限倾角的正弦比较不会触发夹紧或超界拒绝: %g %v", nanBeta, err)
	}
	infBeta, err := betaFromLTAN(math.Inf(1), 0, 12)
	if err != nil || !math.IsNaN(infBeta) {
		t.Fatalf("无穷倾角应得到非有限 beta 且不走超界拒绝: %g %v", infBeta, err)
	}

	base := Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     12,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	}
	if _, err := Evaluate(base); err != nil {
		t.Fatal(err)
	}
	if _, err := OrbitNoon(base); err != nil {
		t.Fatal(err)
	}
}

func TestOrbitNoonAcceptsOffNominalFiniteLocalTimes(t *testing.T) {
	in := Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     1e6,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0.4,
	}
	est, err := Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	sample, err := OrbitNoon(in)
	if err != nil {
		t.Fatal(err)
	}
	if !sample.PositionM.Finite() || math.Abs(sample.PositionM.Len()-est.SemiMajorAxisM) > 1e-6 {
		t.Fatalf("有限地方时的轨道正午 = %+v", sample)
	}
}

func TestEarthBlocksSegmentRejectsZeroLengthAfterFiniteOutsidePoints(t *testing.T) {
	const radius = 6378137.0
	outside := umath.Vec3{X: radius + 500000}
	if _, err := EarthBlocksSegment(outside, outside, radius); err == nil || !strings.Contains(err.Error(), "两点距离不是有限正数") {
		t.Fatalf("重合的球外点应拒绝, err=%v", err)
	}
	near := umath.Vec3{X: radius + 500000, Y: 1e-320}
	if _, err := EarthBlocksSegment(outside, near, radius); err == nil || !strings.Contains(err.Error(), "有限数") {
		t.Fatalf("过短弦的球交判别式应拒绝, err=%v", err)
	}
}

func TestSampleGridHashesEveryPositiveCountWithoutPartialGrid(t *testing.T) {
	grid, err := SampleGrid(RefinementSamplesPerOrbit)
	if err != nil {
		t.Fatal(err)
	}
	if grid.Count != RefinementSamplesPerOrbit || len(grid.Times) != RefinementSamplesPerOrbit {
		t.Fatalf("细化网格 = %+v", grid)
	}
	if grid.Times[0] != PsiAt(0, RefinementSamplesPerOrbit) || grid.SHA256 == "" {
		t.Fatalf("细化网格缺少首样本或哈希: %+v", grid)
	}
	again, err := SampleGrid(RefinementSamplesPerOrbit)
	if err != nil || again.SHA256 != grid.SHA256 {
		t.Fatalf("同一网格两次哈希应相同: %s %s %v", grid.SHA256, again.SHA256, err)
	}
}
