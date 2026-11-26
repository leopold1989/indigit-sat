// Package umath 放在目录 internal/math。包名不用 math，以免和标准库相撞。
// 这里只有第一切片用到的向量和有限性检查，不是轨道力学库。
package umath

import "math"

// Vec3 是本体坐标系中的三维向量。调用方负责说明单位。
type Vec3 struct {
	X float64
	Y float64
	Z float64
}

func (v Vec3) Add(o Vec3) Vec3 { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }

func (v Vec3) Sub(o Vec3) Vec3 { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }

func (v Vec3) Scale(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }

func (v Vec3) Dot(o Vec3) float64 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		v.Y*o.Z - v.Z*o.Y,
		v.Z*o.X - v.X*o.Z,
		v.X*o.Y - v.Y*o.X,
	}
}

func (v Vec3) Len() float64 { return math.Hypot(v.X, math.Hypot(v.Y, v.Z)) }

func (v Vec3) Finite() bool { return Finite(v.X) && Finite(v.Y) && Finite(v.Z) }

func Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Normalize 在零长度时返回 false，不改写成一个任意方向。
func (v Vec3) Normalize() (Vec3, bool) {
	n := v.Len()
	if n == 0 || !Finite(n) {
		return Vec3{}, false
	}
	return v.Scale(1 / n), true
}
