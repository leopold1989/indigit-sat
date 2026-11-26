package imaging

import (
	"math"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

// 轨道几何帧 F 只服务这一次访问演示。原点在球地球中心。
// +X 从地心指向 ψ = 0 的卫星。+Z 是天底指向时本体 +Y，也就是合同里的轨道法向。
// +Y = +Z × +X。这不是 GCRF、ITRF 或地固坐标，也没有历元。
//
// 合同里的本体 +X 是假定沿迹轴。ψ 增大时，卫星位置的导数与这个 +X 相反。
// 采样仍用环境包的 ψ，不另定义轨道角。

func satPosition(psi, semiMajor float64) umath.Vec3 {
	return umath.Vec3{X: semiMajor * math.Cos(psi), Y: semiMajor * math.Sin(psi)}
}

// nadirBasis 是天底指向时，本体轴在帧 F 里的方向。
// +X 沿迹，+Y 轨道法向，+Z 天底。
func nadirBasis(psi float64) (x, y, z umath.Vec3) {
	c := math.Cos(psi)
	s := math.Sin(psi)
	x = umath.Vec3{X: s, Y: -c}
	y = umath.Vec3{Z: 1}
	z = umath.Vec3{X: -c, Y: -s}
	return x, y, z
}

func nadirToF(psi float64, v umath.Vec3) umath.Vec3 {
	x, y, z := nadirBasis(psi)
	return x.Scale(v.X).Add(y.Scale(v.Y)).Add(z.Scale(v.Z))
}

func fToNadir(psi float64, v umath.Vec3) umath.Vec3 {
	x, y, z := nadirBasis(psi)
	return umath.Vec3{X: v.Dot(x), Y: v.Dot(y), Z: v.Dot(z)}
}

// sunFixed 是环境包的太阳方向写到帧 F。它不随 ψ 改变。
func sunFixed(beta float64) umath.Vec3 {
	return umath.Vec3{X: math.Cos(beta), Z: math.Sin(beta)}
}

func targetHat(psi, cross float64) umath.Vec3 {
	return umath.Vec3{
		X: math.Cos(cross) * math.Cos(psi),
		Y: math.Cos(cross) * math.Sin(psi),
		Z: math.Sin(cross),
	}
}

// gimbalBoresight 是相机视线在本体坐标里的方向。
// 沿迹角 ga 绕本体 +Y，跨轨角 gc 绕本体 +X。视线从本体 +Z 偏开。
// 正的 ga 把视线偏向本体 +X。正的 gc 把视线偏向本体 −Y。
// 这不是本体旋转。
func gimbalBoresight(along, cross float64) umath.Vec3 {
	cg := math.Cos(cross)
	return umath.Vec3{
		X: math.Sin(along) * cg,
		Y: -math.Sin(cross),
		Z: math.Cos(along) * cg,
	}
}

// splitLook 把目标方向拆成本体旋转和万向架角。
// 万向架先吃掉限度内的角，剩下的才由本体补足。
// u 是视线在天底坐标里的单位向量。
func splitLook(u umath.Vec3, limitAlong, limitCross float64) (along, cross float64, body Quat, saturated bool, ok bool) {
	u, unit := u.Normalize()
	if !unit || u.Z <= 0 {
		return 0, 0, Quat{}, false, false
	}
	crossIdeal := -math.Asin(clamp(u.Y, -1, 1))
	alongIdeal := math.Atan2(u.X, u.Z)
	along = clamp(alongIdeal, -limitAlong, limitAlong)
	cross = clamp(crossIdeal, -limitCross, limitCross)
	saturated = math.Abs(alongIdeal) > limitAlong+1e-12 || math.Abs(crossIdeal) > limitCross+1e-12
	b := gimbalBoresight(along, cross)
	body, ok = fromVectors(b, u)
	if !ok {
		return 0, 0, Quat{}, false, false
	}
	return along, cross, body, saturated, true
}

func cruiseQuat(mode string) (Quat, bool) {
	switch mode {
	case "nadir_pointing":
		return quatIdentity(), true
	case "velocity_roll_to_zenith":
		// 绕本体 +X 的 −π/2：(x, y, z) → (x, z, −y)。
		s := -math.Sqrt2 / 2
		c := math.Sqrt2 / 2
		return Quat{X: s, W: c}, true
	default:
		return Quat{}, false
	}
}

func intersectSphere(origin, dir umath.Vec3, radius float64) (umath.Vec3, bool) {
	d, ok := dir.Normalize()
	if !ok || radius <= 0 {
		return umath.Vec3{}, false
	}
	b := origin.Dot(d)
	c := origin.Dot(origin) - radius*radius
	disc := b*b - c
	if disc < 0 || !umath.Finite(disc) {
		return umath.Vec3{}, false
	}
	root := math.Sqrt(disc)
	k := -b - root
	if k <= 1e-4 {
		k = -b + root
	}
	if k <= 1e-4 || !umath.Finite(k) {
		return umath.Vec3{}, false
	}
	return origin.Add(d.Scale(k)), true
}

func tangentBasis(dir umath.Vec3) (e1, e2 umath.Vec3, ok bool) {
	d, unit := dir.Normalize()
	if !unit {
		return umath.Vec3{}, umath.Vec3{}, false
	}
	ref := umath.Vec3{Z: 1}
	if math.Abs(d.Dot(ref)) > 0.9 {
		ref = umath.Vec3{X: 1}
	}
	e1, ok = ref.Cross(d).Normalize()
	if !ok {
		return umath.Vec3{}, umath.Vec3{}, false
	}
	e2, ok = d.Cross(e1).Normalize()
	return e1, e2, ok
}

func psiAtTime(t, period float64) float64 {
	return -math.Pi + t/period*(2*math.Pi)
}

func timeAtPsi(psi, period float64) float64 {
	return (psi + math.Pi) * period / (2 * math.Pi)
}

// sunAt 复用环境包的太阳方向，保证和日照估算是同一个向量。
func sunAt(beta, psi float64) umath.Vec3 {
	return environment.SunDirection(beta, psi)
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func vec3(v umath.Vec3) [3]float64 {
	return [3]float64{v.X, v.Y, v.Z}
}
