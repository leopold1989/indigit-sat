package imaging

import (
	"math"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestQuatNormalizeInverseMulAndAngle(t *testing.T) {
	if _, ok := (Quat{}).normalize(); ok {
		t.Fatal("zero quaternion should fail")
	}
	if _, ok := (Quat{W: math.Inf(1)}).normalize(); ok {
		t.Fatal("infinite quaternion should fail")
	}
	q, ok := (Quat{X: 0, Y: 0, Z: 0, W: 2}).normalize()
	if !ok || !almostEqual(q.W, 1, 1e-12) {
		t.Fatalf("scaled identity = %#v ok=%v", q, ok)
	}

	id := quatIdentity()
	if inv := id.inverse(); inv != id {
		t.Fatalf("identity inverse = %#v", inv)
	}
	half := Quat{Z: math.Sqrt2 / 2, W: math.Sqrt2 / 2}
	prod := half.mul(half.inverse())
	if math.Abs(prod.X) > 1e-12 || math.Abs(prod.Y) > 1e-12 || math.Abs(prod.Z) > 1e-12 || math.Abs(prod.W-1) > 1e-12 {
		t.Fatalf("q * q^{-1} = %#v", prod)
	}
	rotated := half.rotate(umath.Vec3{X: 1})
	if !vecAlmostEqual(rotated, umath.Vec3{Y: 1}, 1e-12) {
		t.Fatalf("90 deg about +Z: %v", rotated)
	}
	if !almostEqual(half.angle(), math.Pi/2, 1e-12) {
		t.Fatalf("angle = %g", half.angle())
	}
	neg := Quat{Z: -half.Z, W: -half.W}
	if !almostEqual(neg.angle(), math.Pi/2, 1e-12) {
		t.Fatalf("negative-hemisphere angle = %g", neg.angle())
	}
	over := Quat{W: 1.2}
	if !almostEqual(over.angle(), 0, 1e-12) {
		t.Fatalf("clamped W angle = %g", over.angle())
	}
}

func TestFromVectorsParallelOppositeAndZero(t *testing.T) {
	if _, ok := fromVectors(umath.Vec3{}, umath.Vec3{X: 1}); ok {
		t.Fatal("zero from-vector should fail")
	}
	if _, ok := fromVectors(umath.Vec3{Y: 1}, umath.Vec3{}); ok {
		t.Fatal("zero to-vector should fail")
	}
	q, ok := fromVectors(umath.Vec3{X: 1}, umath.Vec3{X: 2})
	if !ok || q.angle() > 1e-12 {
		t.Fatalf("parallel = %#v ok=%v", q, ok)
	}
	q, ok = fromVectors(umath.Vec3{X: 1}, umath.Vec3{X: -1})
	if !ok || !almostEqual(q.angle(), math.Pi, 1e-9) {
		t.Fatalf("opposite along X = %#v angle=%g ok=%v", q, q.angle(), ok)
	}
	got := q.rotate(umath.Vec3{X: 1})
	if !vecAlmostEqual(got, umath.Vec3{X: -1}, 1e-9) {
		t.Fatalf("180 deg rotation = %v", got)
	}
	q, ok = fromVectors(umath.Vec3{Y: 1}, umath.Vec3{Y: -1})
	if !ok || !almostEqual(q.angle(), math.Pi, 1e-9) {
		t.Fatalf("opposite along Y = %#v ok=%v", q, ok)
	}
	q, ok = fromVectors(umath.Vec3{X: 1}, umath.Vec3{Y: 1})
	if !ok {
		t.Fatal("quarter turn should succeed")
	}
	if !vecAlmostEqual(q.rotate(umath.Vec3{X: 1}), umath.Vec3{Y: 1}, 1e-12) {
		t.Fatalf("from +X to +Y rotated to %v", q.rotate(umath.Vec3{X: 1}))
	}
}

func TestSlerpEndpointsShortArcAndNearlyParallel(t *testing.T) {
	a := quatIdentity()
	b := Quat{Z: math.Sqrt2 / 2, W: math.Sqrt2 / 2}
	got, ok := slerp(a, b, 0)
	if !ok || got != a {
		t.Fatalf("t=0 = %#v ok=%v", got, ok)
	}
	got, ok = slerp(a, b, -0.2)
	if !ok || got != a {
		t.Fatalf("t<0 should clamp to start: %#v", got)
	}
	got, ok = slerp(a, b, 1)
	if !ok || got != b {
		t.Fatalf("t=1 = %#v ok=%v", got, ok)
	}
	got, ok = slerp(a, b, 1.4)
	if !ok || got != b {
		t.Fatalf("t>1 should clamp to end: %#v", got)
	}

	mid, ok := slerp(a, b, 0.5)
	if !ok {
		t.Fatal("mid slerp failed")
	}
	if !almostEqual(mid.angle(), math.Pi/4, 1e-9) {
		t.Fatalf("mid angle = %g", mid.angle())
	}
	if !vecAlmostEqual(mid.rotate(umath.Vec3{X: 1}), umath.Vec3{X: math.Sqrt2 / 2, Y: math.Sqrt2 / 2}, 1e-9) {
		t.Fatalf("mid rotation = %v", mid.rotate(umath.Vec3{X: 1}))
	}

	flipped := Quat{X: -b.X, Y: -b.Y, Z: -b.Z, W: -b.W}
	short, ok := slerp(a, flipped, 0.5)
	if !ok {
		t.Fatal("short-arc slerp failed")
	}
	if !almostEqual(short.angle(), mid.angle(), 1e-9) {
		t.Fatalf("short arc angle = %g want %g", short.angle(), mid.angle())
	}

	near := Quat{Z: 1e-4, W: 1}
	near, _ = near.normalize()
	nlerp, ok := slerp(a, near, 0.5)
	if !ok {
		t.Fatal("nearly parallel slerp failed")
	}
	if nlerp.angle() <= 0 || nlerp.angle() >= near.angle() {
		t.Fatalf("nlerp angle = %g near=%g", nlerp.angle(), near.angle())
	}
}
