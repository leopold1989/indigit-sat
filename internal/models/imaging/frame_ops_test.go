package imaging

import (
	"math"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

func TestSatPositionAndNadirRoundTrip(t *testing.T) {
	const a = 6978137.0
	for _, psi := range []float64{-math.Pi, -1.2, 0, 0.7, 1.85, math.Pi} {
		pos := satPosition(psi, a)
		if math.Abs(pos.Len()-a) > 1e-9 {
			t.Fatalf("ψ=%g radius = %g", psi, pos.Len())
		}
		if math.Abs(pos.Z) > 1e-12 {
			t.Fatalf("circular orbit left the XY plane: %v", pos)
		}
		x, y, z := nadirBasis(psi)
		if math.Abs(x.Len()-1) > 1e-12 || math.Abs(y.Len()-1) > 1e-12 || math.Abs(z.Len()-1) > 1e-12 {
			t.Fatalf("nadir basis not unit: %v %v %v", x, y, z)
		}
		if math.Abs(x.Dot(y)) > 1e-12 || math.Abs(y.Dot(z)) > 1e-12 || math.Abs(z.Dot(x)) > 1e-12 {
			t.Fatalf("nadir basis not orthogonal at ψ=%g", psi)
		}
		nadir, ok := pos.Scale(-1).Normalize()
		if !ok || !vecAlmostEqual(z, nadir, 1e-12) {
			t.Fatalf("nadir +Z should point to Earth: %v vs %v", z, pos)
		}
		body := umath.Vec3{X: 0.2, Y: -0.3, Z: 0.9}
		back := fToNadir(psi, nadirToF(psi, body))
		if !vecAlmostEqual(back, body, 1e-12) {
			t.Fatalf("nadir/F round trip ψ=%g: %v", psi, back)
		}
	}
}

func TestTargetHatAndTimePsiRoundTrip(t *testing.T) {
	hat := targetHat(0, 0)
	if !vecAlmostEqual(hat, umath.Vec3{X: 1}, 1e-12) {
		t.Fatalf("noon equator target = %v", hat)
	}
	cross := targetHat(1.85, 0.055)
	if math.Abs(cross.Len()-1) > 1e-12 {
		t.Fatalf("target hat length = %g", cross.Len())
	}
	if math.Abs(cross.Z-math.Sin(0.055)) > 1e-12 {
		t.Fatalf("cross-track Z = %g", cross.Z)
	}

	const period = 5801.231785927
	for _, psi := range []float64{-math.Pi, -0.4, 0, 1.85, math.Pi} {
		got := psiAtTime(timeAtPsi(psi, period), period)
		if math.Abs(got-psi) > 1e-12 {
			t.Fatalf("psi/time round trip %g -> %g", psi, got)
		}
	}
	if !almostEqual(psiAtTime(0, period), -math.Pi, 1e-12) {
		t.Fatalf("t=0 psi = %g", psiAtTime(0, period))
	}
	if !almostEqual(timeAtPsi(-math.Pi, period), 0, 1e-12) {
		t.Fatalf("psi=-π time = %g", timeAtPsi(-math.Pi, period))
	}
	if !almostEqual(psiAtTime(period, period), math.Pi, 1e-12) {
		t.Fatalf("t=period psi = %g", psiAtTime(period, period))
	}
}

func TestSunAtMatchesEnvironmentAndStaysFixedInF(t *testing.T) {
	beta := -0.388881832
	want := sunFixed(beta)
	for _, psi := range []float64{-2, 0, 1.85} {
		got := nadirToF(psi, sunAt(beta, psi))
		if !vecAlmostEqual(got, want, 1e-12) {
			t.Fatalf("sunAt ψ=%g -> %v want %v", psi, got, want)
		}
		if !vecAlmostEqual(sunAt(beta, psi), environment.SunDirection(beta, psi), 0) {
			t.Fatal("sunAt should reuse environment.SunDirection")
		}
	}
}

func TestSplitLookRejectsBehindAndZeroDirections(t *testing.T) {
	if _, _, _, _, ok := splitLook(umath.Vec3{}, 0.1, 0.1); ok {
		t.Fatal("zero look should fail")
	}
	if _, _, _, _, ok := splitLook(umath.Vec3{Z: -1}, 0.1, 0.1); ok {
		t.Fatal("look behind the body should fail")
	}
	if _, _, _, _, ok := splitLook(umath.Vec3{X: 1, Z: 0}, 0.1, 0.1); ok {
		t.Fatal("look in the body XY plane should fail")
	}
	along, cross, body, saturated, ok := splitLook(umath.Vec3{Z: 1}, 0.1, 0.1)
	if !ok || saturated || math.Abs(along) > 1e-12 || math.Abs(cross) > 1e-12 || body.angle() > 1e-12 {
		t.Fatalf("nadir look = along %g cross %g slew %g sat=%v ok=%v", along, cross, body.angle(), saturated, ok)
	}
}

func TestCruiseQuatAcceptsPublishedModesOnly(t *testing.T) {
	q, ok := cruiseQuat("nadir_pointing")
	if !ok || q.angle() > 1e-12 {
		t.Fatalf("nadir cruise = %#v ok=%v", q, ok)
	}
	if _, ok := cruiseQuat("controlled"); ok {
		t.Fatal("unknown mode should fail")
	}
}

func TestIntersectSphereHitsMissesAndRejects(t *testing.T) {
	origin := umath.Vec3{X: 7e6}
	radius := 6378137.0
	hit, ok := intersectSphere(origin, umath.Vec3{X: -1}, radius)
	if !ok {
		t.Fatal("nadir ray should hit Earth")
	}
	if math.Abs(hit.Len()-radius) > 1e-6 {
		t.Fatalf("hit radius = %g", hit.Len())
	}
	if hit.X <= 0 || hit.X >= origin.X {
		t.Fatalf("near hit = %v", hit)
	}

	if _, ok := intersectSphere(origin, umath.Vec3{}, radius); ok {
		t.Fatal("zero direction should miss")
	}
	if _, ok := intersectSphere(origin, umath.Vec3{X: -1}, 0); ok {
		t.Fatal("zero radius should miss")
	}
	if _, ok := intersectSphere(origin, umath.Vec3{X: 1}, radius); ok {
		t.Fatal("outward ray should miss")
	}
	if _, ok := intersectSphere(origin, umath.Vec3{Y: 1}, radius); ok {
		t.Fatal("grazing miss along +Y should miss")
	}

	inside := umath.Vec3{X: 1000}
	exit, ok := intersectSphere(inside, umath.Vec3{X: 1}, radius)
	if !ok {
		t.Fatal("origin inside the sphere should still find the exit hit")
	}
	if math.Abs(exit.Len()-radius) > 1e-6 {
		t.Fatalf("exit radius = %g", exit.Len())
	}

	// A ray that just clips the Earth is the imaging analogue of a grazing line of sight.
	tangent := umath.Vec3{X: -radius / origin.X, Y: math.Sqrt(1 - (radius/origin.X)*(radius/origin.X))}
	if _, ok := intersectSphere(origin, tangent, radius); !ok {
		t.Fatal("horizon tangent should still intersect")
	}
}

func TestTangentBasisHandlesAxialAndZeroDirections(t *testing.T) {
	if _, _, ok := tangentBasis(umath.Vec3{}); ok {
		t.Fatal("zero direction should fail")
	}
	e1, e2, ok := tangentBasis(umath.Vec3{Z: 1})
	if !ok {
		t.Fatal("axial +Z should still build a tangent basis")
	}
	if math.Abs(e1.Dot(umath.Vec3{Z: 1})) > 1e-12 || math.Abs(e2.Dot(umath.Vec3{Z: 1})) > 1e-12 {
		t.Fatalf("tangent not orthogonal to +Z: %v %v", e1, e2)
	}
	if math.Abs(e1.Dot(e2)) > 1e-12 {
		t.Fatalf("tangent axes not orthogonal: %g", e1.Dot(e2))
	}
	e1, e2, ok = tangentBasis(umath.Vec3{X: 1})
	if !ok || math.Abs(e1.Len()-1) > 1e-12 || math.Abs(e2.Len()-1) > 1e-12 {
		t.Fatalf("equatorial tangent = %v %v ok=%v", e1, e2, ok)
	}
}
