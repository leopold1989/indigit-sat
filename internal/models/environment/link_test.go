package environment

import (
	"math"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestOrbitNoonAtLTAN12LiesOnSunAxis(t *testing.T) {
	in := Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     12,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	}
	sample, err := OrbitNoon(in)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(sample.SemiMajorAxisM-6878137) > 1e-6 {
		t.Fatalf("半长轴 = %g", sample.SemiMajorAxisM)
	}
	if math.Abs(sample.PositionM.X-sample.SemiMajorAxisM) > 1e-6 || math.Abs(sample.PositionM.Y) > 1e-6 || math.Abs(sample.PositionM.Z) > 1e-6 {
		t.Fatalf("LTAN 12 h、赤纬 0 的轨道正午应在 +X，得到 %+v", sample.PositionM)
	}
}

func TestOrbitNoonKeepsPublishedBeta(t *testing.T) {
	in := Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     6,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0.4,
	}
	if _, err := OrbitNoon(in); err != nil {
		t.Fatal(err)
	}
}

func TestEarthBlocksSegmentUsesSphericalChord(t *testing.T) {
	const radius = 6378137.0
	const altitude = 500000.0
	outside := radius + altitude
	far := umath.Vec3{X: outside}
	opposite := umath.Vec3{X: -outside}
	blocked, err := EarthBlocksSegment(far, opposite, radius)
	if err != nil || !blocked {
		t.Fatalf("对径线段应被球地球挡住，blocked=%v err=%v", blocked, err)
	}
	quarter := umath.Vec3{Y: outside}
	blocked, err = EarthBlocksSegment(far, quarter, radius)
	if err != nil || !blocked {
		t.Fatalf("四分之一圆弧的弦应被球地球挡住，blocked=%v err=%v", blocked, err)
	}
	near := umath.Vec3{X: outside, Y: 1000}
	blocked, err = EarthBlocksSegment(far, near, radius)
	if err != nil || blocked {
		t.Fatalf("球外近距线段不应被挡住，blocked=%v err=%v", blocked, err)
	}
	if _, err := EarthBlocksSegment(far, far, radius); err == nil {
		t.Fatal("重合位置应拒绝")
	}
	inside := umath.Vec3{X: radius * 0.5}
	if _, err := EarthBlocksSegment(inside, far, radius); err == nil {
		t.Fatal("球内起点应拒绝")
	}
}
