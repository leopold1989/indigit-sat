package environment

import (
	"math"
	"strings"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestEvaluateRejectsNonFiniteDeclinationAndLTANWithoutPartialEstimate(t *testing.T) {
	base := Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     12,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	}
	cases := []struct {
		name string
		mut  func(*Inputs)
	}{
		{name: "nan declination", mut: func(in *Inputs) { in.SolarDeclinationRad = math.NaN() }},
		{name: "inf declination", mut: func(in *Inputs) { in.SolarDeclinationRad = math.Inf(1) }},
		{name: "nan ltan", mut: func(in *Inputs) { in.NodalLocalTimeH = math.NaN() }},
		{name: "inf ltan", mut: func(in *Inputs) { in.NodalLocalTimeH = math.Inf(-1) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			tc.mut(&in)
			got, err := Evaluate(in)
			if err == nil || !strings.Contains(err.Error(), "地影公式没有得到有限数") {
				t.Fatalf("Evaluate = %+v %v", got, err)
			}
			if got != (Estimate{}) {
				t.Fatalf("失败时不应带回半份估算: %+v", got)
			}
			if _, nerr := OrbitNoon(in); nerr == nil || !strings.Contains(nerr.Error(), "地影公式没有得到有限数") {
				t.Fatalf("OrbitNoon 应拒绝同一非有限输入, 得到 %v", nerr)
			}
			portGot, perr := CylindricalUmbra{}.Evaluate(in)
			if perr == nil || portGot != (Estimate{}) {
				t.Fatalf("光照端口应同样拒绝: %+v %v", portGot, perr)
			}
		})
	}
}

func TestEclipseFractionCoversPolarNightAndDegenerateFullUmbra(t *testing.T) {
	fraction, half, err := eclipseFraction(6378137, 500000, math.Pi/2+0.01)
	if err != nil || fraction != 0 || half != 0 {
		t.Fatalf("|beta|>pi/2 时圆柱本影应无地影: %g %g %v", fraction, half, err)
	}
	fraction, half, err = eclipseFraction(6378137, 500000, -math.Pi/2-0.01)
	if err != nil || fraction != 0 || half != 0 {
		t.Fatalf("负 beta 越过 -pi/2 也应无地影: %g %g %v", fraction, half, err)
	}

	fraction, half, err = eclipseFraction(0, -100, 0)
	if err != nil || fraction != 1 || math.Abs(half-math.Pi) > 1e-12 {
		t.Fatalf("退化半径应落到整轨本影: %g %g %v", fraction, half, err)
	}

	fraction, half, err = eclipseFraction(6378137, 500000, math.NaN())
	if err == nil || !strings.Contains(err.Error(), "有限数") {
		t.Fatalf("非有限 beta 应拒绝, 得到 %g %g %v", fraction, half, err)
	}

	noon := mustEval(t, 500000, 12)
	boundary := math.Pi - noon.EclipseHalfAngleRad
	if InEclipse(boundary-1e-6, noon.EclipseHalfAngleRad) {
		t.Fatal("地影边界内侧、仍在日照一侧的样本不应判为地影")
	}
	if !InEclipse(boundary+1e-6, noon.EclipseHalfAngleRad) {
		t.Fatal("越过地影边界的样本应判为地影")
	}
}

func TestEarthBlocksSegmentMissesRecedingAndTangentChordsOutsideTheSphere(t *testing.T) {
	const radius = 6378137.0
	outside := radius + 500000

	blocked, err := EarthBlocksSegment(umath.Vec3{X: outside}, umath.Vec3{X: outside + 2500}, radius)
	if err != nil || blocked {
		t.Fatalf("沿径向远离地球的弦不应被挡住, blocked=%v err=%v", blocked, err)
	}

	tangentA := umath.Vec3{X: radius, Y: 2 * radius}
	tangentB := umath.Vec3{X: radius, Y: 3 * radius}
	blocked, err = EarthBlocksSegment(tangentA, tangentB, radius)
	if err != nil || blocked {
		t.Fatalf("切线延长线上、切点之外的弦不应被挡住, blocked=%v err=%v", blocked, err)
	}

	limbFrom := umath.Vec3{X: -2 * radius, Y: radius - 1000}
	limbTo := umath.Vec3{X: 2 * radius, Y: radius - 1000}
	blocked, err = EarthBlocksSegment(limbFrom, limbTo, radius)
	if err != nil || !blocked {
		t.Fatalf("贴近球面内侧的弦应算挡住, blocked=%v err=%v", blocked, err)
	}

	if _, err := EarthBlocksSegment(umath.Vec3{X: 1e200}, umath.Vec3{X: 1e200, Y: 1e10}, radius); err == nil || !strings.Contains(err.Error(), "有限数") {
		t.Fatalf("溢出的球交判别式应拒绝, 得到 %v", err)
	}
	if _, err := EarthBlocksSegment(umath.Vec3{X: 1e200}, umath.Vec3{X: -1e200}, radius); err == nil || !strings.Contains(err.Error(), "有限数") {
		t.Fatalf("对径溢出位置应拒绝, 得到 %v", err)
	}

	insideTo := umath.Vec3{X: radius * 0.25}
	if _, err := EarthBlocksSegment(umath.Vec3{X: outside}, insideTo, radius); err == nil || !strings.Contains(err.Error(), "球地球外面") {
		t.Fatalf("终点落在球内应拒绝, 得到 %v", err)
	}
}

func TestSampleGridAndEclipseCountRejectNonPositiveSampleCounts(t *testing.T) {
	if _, err := SampleGrid(-3); err == nil || !strings.Contains(err.Error(), "样本数必须为正") {
		t.Fatalf("负样本数应拒绝, 得到 %v", err)
	}
	if _, err := SampledEclipseFraction(0.4, -1); err == nil || !strings.Contains(err.Error(), "样本数必须为正") {
		t.Fatalf("负采样数应拒绝, 得到 %v", err)
	}

	noon := mustEval(t, 500000, 12)
	all, err := SampledEclipseFraction(math.Pi, 8)
	if err != nil || all != 1 {
		t.Fatalf("半角 pi 应把全部样本计入地影, 得到 %g %v", all, err)
	}
	if noon.EclipseHalfAngleRad >= math.Pi {
		t.Fatalf("500 km 正午半角不应达到整轨: %g", noon.EclipseHalfAngleRad)
	}
}
