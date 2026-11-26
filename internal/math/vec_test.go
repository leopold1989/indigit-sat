package umath

import (
	"math"
	"testing"
)

func TestCrossRightHanded(t *testing.T) {
	x := Vec3{1, 0, 0}
	y := Vec3{0, 1, 0}
	z := x.Cross(y)
	if z.X != 0 || z.Y != 0 || z.Z != 1 {
		t.Fatalf("X × Y = %+v，想要 +Z", z)
	}
}

func TestNormalizeRejectsZero(t *testing.T) {
	if _, ok := (Vec3{}).Normalize(); ok {
		t.Fatal("零向量不应被归一化")
	}
}

func TestFiniteRejectsNaN(t *testing.T) {
	if Finite(0) != true {
		t.Fatal("0 应是有限数")
	}
	if (Vec3{X: nan()}).Finite() {
		t.Fatal("含 NaN 的向量不是有限的")
	}
}

func nan() float64 { return math.NaN() }
