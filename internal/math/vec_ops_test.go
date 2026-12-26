package umath

import (
	"math"
	"testing"
)

func TestAddSubScaleDot(t *testing.T) {
	a := Vec3{1, 2, 3}
	b := Vec3{4, -5, 6}
	sum := a.Add(b)
	if sum != (Vec3{5, -3, 9}) {
		t.Fatalf("Add = %+v", sum)
	}
	diff := a.Sub(b)
	if diff != (Vec3{-3, 7, -3}) {
		t.Fatalf("Sub = %+v", diff)
	}
	if a.Add(Vec3{}) != a {
		t.Fatal("加零向量应保持原向量")
	}
	if a.Sub(a) != (Vec3{}) {
		t.Fatal("自减应为零向量")
	}
	if a.Scale(0) != (Vec3{}) {
		t.Fatal("乘 0 应为零向量")
	}
	if a.Scale(1) != a {
		t.Fatal("乘 1 应保持原向量")
	}
	if a.Scale(-1) != (Vec3{-1, -2, -3}) {
		t.Fatalf("乘 -1 = %+v", a.Scale(-1))
	}
	if a.Scale(2).Scale(0.5) != a {
		t.Fatal("缩放应可逆")
	}
	if got := a.Dot(b); got != 12 {
		t.Fatalf("Dot = %v，想要 12", got)
	}
	if a.Dot(b) != b.Dot(a) {
		t.Fatal("点积应对称")
	}
	x := Vec3{1, 0, 0}
	y := Vec3{0, 1, 0}
	if x.Dot(y) != 0 {
		t.Fatal("正交基点积应为 0")
	}
	if x.Dot(x) != 1 {
		t.Fatal("单位向量自点积应为 1")
	}
}

func TestCrossAnticommutativeAndParallel(t *testing.T) {
	a := Vec3{1, 2, 3}
	b := Vec3{-4, 5, -6}
	ab := a.Cross(b)
	ba := b.Cross(a)
	if ab != (Vec3{-ba.X, -ba.Y, -ba.Z}) {
		t.Fatalf("a×b = %+v，b×a = %+v", ab, ba)
	}
	if a.Cross(a) != (Vec3{}) {
		t.Fatal("平行向量叉乘应为零")
	}
	if a.Cross(a.Scale(3)) != (Vec3{}) {
		t.Fatal("共线向量叉乘应为零")
	}
	z := Vec3{1, 0, 0}.Cross(Vec3{0, 1, 0})
	if z != (Vec3{0, 0, 1}) {
		t.Fatalf("X × Y = %+v", z)
	}
	if z.Dot(Vec3{1, 0, 0}) != 0 || z.Dot(Vec3{0, 1, 0}) != 0 {
		t.Fatal("叉乘结果应同时垂直于两个输入")
	}
}

func TestLenZeroUnitAndHypot(t *testing.T) {
	if (Vec3{}).Len() != 0 {
		t.Fatal("零向量长度应为 0")
	}
	if (Vec3{1, 0, 0}).Len() != 1 {
		t.Fatal("单位轴长度应为 1")
	}
	got := (Vec3{3, 4, 12}).Len()
	if math.Abs(got-13) > 1e-12 {
		t.Fatalf("Len(3,4,12) = %v，想要 13", got)
	}
	if (Vec3{-3, -4, 0}).Len() != 5 {
		t.Fatalf("负分量长度 = %v", (Vec3{-3, -4, 0}).Len())
	}
}

func TestFiniteRejectsInfAndAcceptsZero(t *testing.T) {
	if !Finite(0) || !Finite(-1.5) || Finite(nan()) {
		t.Fatal("Finite 对 0 / 负数 / NaN 的判定不对")
	}
	if Finite(math.Inf(1)) || Finite(math.Inf(-1)) {
		t.Fatal("Inf 不是有限数")
	}
	if !(Vec3{0, 0, 0}).Finite() {
		t.Fatal("零向量应有限")
	}
	if (Vec3{Y: math.Inf(1)}).Finite() {
		t.Fatal("含 +Inf 的向量不是有限的")
	}
	if (Vec3{Z: math.Inf(-1)}).Finite() {
		t.Fatal("含 -Inf 的向量不是有限的")
	}
	if (Vec3{X: nan(), Y: 1, Z: 2}).Finite() {
		t.Fatal("含 NaN 的向量不是有限的")
	}
}

func TestNormalizeUnitZeroAndNonFinite(t *testing.T) {
	if _, ok := (Vec3{}).Normalize(); ok {
		t.Fatal("零向量不应被归一化")
	}
	if _, ok := (Vec3{X: math.Inf(1)}).Normalize(); ok {
		t.Fatal("非有限长度不应被归一化")
	}
	if _, ok := (Vec3{Y: nan()}).Normalize(); ok {
		t.Fatal("含 NaN 的向量不应被归一化")
	}
	unit, ok := (Vec3{0, 0, 5}).Normalize()
	if !ok {
		t.Fatal("非零向量应能归一化")
	}
	if unit != (Vec3{0, 0, 1}) {
		t.Fatalf("Normalize(0,0,5) = %+v", unit)
	}
	already, ok := (Vec3{0, 1, 0}).Normalize()
	if !ok || already != (Vec3{0, 1, 0}) {
		t.Fatalf("单位向量归一化 = %+v ok=%v", already, ok)
	}
	neg, ok := (Vec3{-3, 0, 0}).Normalize()
	if !ok || neg != (Vec3{-1, 0, 0}) {
		t.Fatalf("负方向归一化 = %+v ok=%v", neg, ok)
	}
	v := Vec3{3, 4, 12}
	n, ok := v.Normalize()
	if !ok {
		t.Fatal("Normalize 失败")
	}
	if math.Abs(n.Len()-1) > 1e-12 {
		t.Fatalf("归一化后长度 = %v", n.Len())
	}
	restored := n.Scale(v.Len())
	if math.Abs(restored.X-v.X) > 1e-12 || math.Abs(restored.Y-v.Y) > 1e-12 || math.Abs(restored.Z-v.Z) > 1e-12 {
		t.Fatalf("归一化再乘原长 = %+v，想要 %+v", restored, v)
	}
	again, ok := n.Normalize()
	if !ok || math.Abs(again.X-n.X) > 1e-15 || math.Abs(again.Y-n.Y) > 1e-15 || math.Abs(again.Z-n.Z) > 1e-15 {
		t.Fatalf("单位向量再次归一化应保持: %+v", again)
	}
}

func TestAddSubRoundTrip(t *testing.T) {
	a := Vec3{1.25, -2.5, 3.75}
	b := Vec3{-0.5, 4, -8}
	if a.Add(b).Sub(b) != a {
		t.Fatal("Add 后 Sub 应回到原向量")
	}
	if a.Sub(b).Add(b) != a {
		t.Fatal("Sub 后 Add 应回到原向量")
	}
}
