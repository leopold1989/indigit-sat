package imaging

import (
	"math"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

func TestSunDirectionIsFixedInFrame(t *testing.T) {
	beta := -0.4
	want := sunFixed(beta)
	for _, psi := range []float64{-2, -0.2, 0, 0.7, 1.85, 2.4} {
		got := nadirToF(psi, environment.SunDirection(beta, psi))
		if got.Sub(want).Len() > 1e-9 {
			t.Fatalf("ψ=%g 的太阳方向不是固定向量：%v，期望 %v", psi, got, want)
		}
	}
}

func TestCruiseRollMatchesAttitudeMode(t *testing.T) {
	q, ok := cruiseQuat("velocity_roll_to_zenith")
	if !ok {
		t.Fatal("缺少巡航四元数")
	}
	y := q.rotate(umath.Vec3{Y: 1})
	z := q.rotate(umath.Vec3{Z: 1})
	if y.Sub(umath.Vec3{Z: -1}).Len() > 1e-9 || z.Sub(umath.Vec3{Y: 1}).Len() > 1e-9 {
		t.Fatalf("绕 +X 的 −π/2 不对：+Y→%v，+Z→%v", y, z)
	}
}

func TestGimbalAloneIsNotBodyRotation(t *testing.T) {
	u := gimbalBoresight(0, -0.1)
	body := quatIdentity()
	mounted := body.rotate(umath.Vec3{Z: 1})
	if angleBetween(mounted, u) < 1e-6 {
		t.Fatal("万向架偏转不应等于本体 +Z")
	}
	if math.Abs(angleBetween(u, umath.Vec3{Z: 1})-0.1) > 1e-9 {
		t.Fatalf("跨轨万向架角 = %g", angleBetween(u, umath.Vec3{Z: 1}))
	}
}

func TestSplitClampsGimbalAndUsesBodyForTheRest(t *testing.T) {
	along, cross, body, saturated, ok := splitLook(umath.Vec3{Y: 0.45, Z: math.Sqrt(1 - 0.45*0.45)}, 0.2, 0.1)
	if !ok || !saturated {
		t.Fatal("超出限度的目标应拆开")
	}
	if math.Abs(cross) > 0.1+1e-12 || math.Abs(along) > 0.2+1e-12 {
		t.Fatalf("万向架超出限度：along %g cross %g", along, cross)
	}
	if math.Abs(math.Abs(cross)-0.1) > 1e-9 {
		t.Fatalf("跨轨万向架应顶在限度上，得到 %g", cross)
	}
	if body.angle() < 0.05 {
		t.Fatalf("本体没有补足剩下的角：%g", body.angle())
	}
	boresight := body.rotate(gimbalBoresight(along, cross))
	want := umath.Vec3{Y: 0.45, Z: math.Sqrt(1 - 0.45*0.45)}
	if angleBetween(boresight, want) > 1e-8 {
		t.Fatalf("合成视线没有对准目标：%g", angleBetween(boresight, want))
	}
	if angleBetween(body.rotate(umath.Vec3{Z: 1}), want) < 1e-3 {
		t.Fatal("本体 +Z 不该自己对准目标")
	}
}

func TestSplitInsideLimitsLeavesBodyAtCruise(t *testing.T) {
	u := gimbalBoresight(0.04, -0.03)
	_, _, body, saturated, ok := splitLook(u, 0.2, 0.2)
	if !ok || saturated {
		t.Fatal("限度内不应让万向架饱和")
	}
	if body.angle() > 1e-8 {
		t.Fatalf("限度内本体不应转动：%g", body.angle())
	}
}
