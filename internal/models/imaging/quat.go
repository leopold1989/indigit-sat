package imaging

import (
	"math"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// Quat 是单位四元数。它只用来在假定时长里插值本体姿态。
// 不是控制力矩，也不是六自由度积分。
type Quat struct {
	X float64
	Y float64
	Z float64
	W float64
}

func quatIdentity() Quat { return Quat{W: 1} }

func (q Quat) normalize() (Quat, bool) {
	n := math.Hypot(math.Hypot(q.X, q.Y), math.Hypot(q.Z, q.W))
	if n == 0 || !umath.Finite(n) {
		return Quat{}, false
	}
	return Quat{X: q.X / n, Y: q.Y / n, Z: q.Z / n, W: q.W / n}, true
}

func (q Quat) inverse() Quat {
	return Quat{X: -q.X, Y: -q.Y, Z: -q.Z, W: q.W}
}

func (q Quat) mul(r Quat) Quat {
	return Quat{
		X: q.W*r.X + q.X*r.W + q.Y*r.Z - q.Z*r.Y,
		Y: q.W*r.Y - q.X*r.Z + q.Y*r.W + q.Z*r.X,
		Z: q.W*r.Z + q.X*r.Y - q.Y*r.X + q.Z*r.W,
		W: q.W*r.W - q.X*r.X - q.Y*r.Y - q.Z*r.Z,
	}
}

// rotate 把本体向量转到当前姿态下的 nadir 分量。
func (q Quat) rotate(v umath.Vec3) umath.Vec3 {
	qv := umath.Vec3{X: q.X, Y: q.Y, Z: q.Z}
	t := qv.Cross(v).Scale(2)
	return v.Add(t.Scale(q.W)).Add(qv.Cross(t))
}

// angle 是相对单位四元数的转角，单位 rad。
func (q Quat) angle() float64 {
	w := q.W
	if w < 0 {
		w = -w
	}
	if w > 1 {
		w = 1
	}
	return 2 * math.Acos(w)
}

// fromVectors 是把 from 转到 to 的最小旋转。两者都要是非零向量。
func fromVectors(from, to umath.Vec3) (Quat, bool) {
	a, okA := from.Normalize()
	b, okB := to.Normalize()
	if !okA || !okB {
		return Quat{}, false
	}
	d := a.Dot(b)
	if d > 1-1e-12 {
		return quatIdentity(), true
	}
	if d < -1+1e-12 {
		axis := umath.Vec3{X: 1}.Cross(a)
		if axis.Len() < 1e-8 {
			axis = umath.Vec3{Y: 1}.Cross(a)
		}
		axis, ok := axis.Normalize()
		if !ok {
			return Quat{}, false
		}
		return Quat{X: axis.X, Y: axis.Y, Z: axis.Z, W: 0}, true
	}
	c := a.Cross(b)
	q, ok := (Quat{X: c.X, Y: c.Y, Z: c.Z, W: 1 + d}).normalize()
	if !ok {
		return Quat{}, false
	}
	return q, true
}

// slerp 在假定时长上连接两个姿态。t 限制在 [0, 1]。走短弧。
func slerp(a, b Quat, t float64) (Quat, bool) {
	if t <= 0 {
		return a, true
	}
	if t >= 1 {
		return b, true
	}
	dot := a.X*b.X + a.Y*b.Y + a.Z*b.Z + a.W*b.W
	if dot < 0 {
		b = Quat{X: -b.X, Y: -b.Y, Z: -b.Z, W: -b.W}
		dot = -dot
	}
	if dot > 0.9995 {
		q, ok := (Quat{
			X: a.X + t*(b.X-a.X),
			Y: a.Y + t*(b.Y-a.Y),
			Z: a.Z + t*(b.Z-a.Z),
			W: a.W + t*(b.W-a.W),
		}).normalize()
		return q, ok
	}
	theta := math.Acos(clamp(dot, -1, 1))
	s := math.Sin(theta)
	if s == 0 || !umath.Finite(s) {
		return a, false
	}
	w1 := math.Sin((1-t)*theta) / s
	w2 := math.Sin(t*theta) / s
	q, ok := (Quat{
		X: a.X*w1 + b.X*w2,
		Y: a.Y*w1 + b.Y*w2,
		Z: a.Z*w1 + b.Z*w2,
		W: a.W*w1 + b.W*w2,
	}).normalize()
	return q, ok
}
