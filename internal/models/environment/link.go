package environment

import (
	"errors"
	"math"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// NoonSample 是一颗星在自己轨道正午的位置。
// 它使用已经发表的圆轨道和升交点地方时角度，不是星历，也没有历元。
type NoonSample struct {
	PositionM      umath.Vec3
	SemiMajorAxisM float64
	InclinationRad float64
}

// OrbitNoon 把方案轨道放到球地球中心的轨道正午。
//
// 半长轴和倾角来自 Evaluate。升交点相对太阳的角度沿用 betaFromLTAN：
// Ω−α = (LTAN − 12) × π/12。这里把太阳赤经取成 0，所以 Ω 等于这个角度。
// 这不是历元，也不是 GCRF 或地固坐标。
// 轨道法向是这个角度的右手补全：N = (sin i sin Ω, −sin i cos Ω, cos i)。
// 太阳方向是 (cos δ, 0, sin δ)。N 与太阳的点积必须等于已经发表的 sin β，
// 否则拒绝，不另造一个太阳方向。
// 轨道正午是太阳在轨道面上的投影。ψ = 0 就在这个方向上，位置长度是半长轴。
// 投影消失时正午没有定义，本函数拒绝，不挑一个任意方向。
func OrbitNoon(in Inputs) (NoonSample, error) {
	est, err := Evaluate(in)
	if err != nil {
		return NoonSample{}, err
	}
	omega := (in.NodalLocalTimeH - 12) * math.Pi / 12
	si := math.Sin(est.InclinationRad)
	ci := math.Cos(est.InclinationRad)
	so := math.Sin(omega)
	co := math.Cos(omega)
	normal := umath.Vec3{X: si * so, Y: -si * co, Z: ci}
	if !normal.Finite() || math.Abs(normal.Len()-1) > 1e-8 {
		return NoonSample{}, errors.New("轨道法向不是单位向量")
	}
	sun := umath.Vec3{X: math.Cos(in.SolarDeclinationRad), Z: math.Sin(in.SolarDeclinationRad)}
	sinBeta := sun.Dot(normal)
	if !umath.Finite(sinBeta) || math.Abs(sinBeta-math.Sin(est.BetaRad)) > 1e-8 {
		return NoonSample{}, errors.New("轨道正午与已发表的 beta 不一致")
	}
	projected := sun.Sub(normal.Scale(sinBeta))
	if projected.Len() < 1e-8 {
		return NoonSample{}, errors.New("太阳与轨道面的夹角使轨道正午没有定义")
	}
	noon, ok := projected.Normalize()
	if !ok {
		return NoonSample{}, errors.New("轨道正午方向没有单位向量")
	}
	position := noon.Scale(est.SemiMajorAxisM)
	if !position.Finite() {
		return NoonSample{}, errors.New("轨道正午位置不是有限数")
	}
	return NoonSample{
		PositionM:      position,
		SemiMajorAxisM: est.SemiMajorAxisM,
		InclinationRad: est.InclinationRad,
	}, nil
}

// EarthBlocksSegment 判断从 from 到 to 的线段是否在到达对方之前碰到球地球。
// 二次式与成像访问里的球地球射线相同。两点都必须在球外。
// 相交参数落在线段内部时返回 true。擦边也算挡住。没有相交时返回 false。
func EarthBlocksSegment(from, to umath.Vec3, radius float64) (bool, error) {
	if radius <= 0 || !umath.Finite(radius) {
		return false, errors.New("地球半径不是有限正数")
	}
	if !from.Finite() || !to.Finite() {
		return false, errors.New("位置不是有限数")
	}
	if from.Len() <= radius || to.Len() <= radius {
		return false, errors.New("轨道半径没有留在球地球外面")
	}
	delta := to.Sub(from)
	dist := delta.Len()
	if dist == 0 || !umath.Finite(dist) {
		return false, errors.New("两点距离不是有限正数")
	}
	dir, ok := delta.Normalize()
	if !ok {
		return false, errors.New("视线方向没有单位向量")
	}
	b := from.Dot(dir)
	c := from.Dot(from) - radius*radius
	disc := b*b - c
	if !umath.Finite(disc) {
		return false, errors.New("球地球相交没有得到有限数")
	}
	if disc < 0 {
		return false, nil
	}
	root := math.Sqrt(disc)
	for _, k := range []float64{-b - root, -b + root} {
		if umath.Finite(k) && k > 1e-4 && k < dist-1e-4 {
			return true, nil
		}
	}
	return false, nil
}
