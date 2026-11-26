// Package power 计算轨道平均发电。
//
// 这是未验证估算。裕度不含蓄电池，不能说明地影期间能否供电。
package power

import (
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// OrbitAverageWatts 对固定样本取轨道平均。地影样本的发电为 0。
// 只统计 GeneratesPower 的表面，并且只使用其法向一侧。
func OrbitAverageWatts(surfaces []geometry.Surface, est environment.Estimate, solarConstant float64) float64 {
	if environment.SamplesPerOrbit <= 0 {
		return 0
	}
	sum := 0.0
	for i := 0; i < environment.SamplesPerOrbit; i++ {
		psi := environment.Psi(i)
		if environment.InEclipse(psi, est.EclipseHalfAngleRad) {
			continue
		}
		sun := environment.SunDirection(est.BetaRad, psi)
		for _, surface := range surfaces {
			if !surface.GeneratesPower {
				continue
			}
			cos := surface.Normal.Dot(sun)
			if cos <= 0 {
				continue
			}
			sum += solarConstant * surface.Area * surface.CellEfficiency * surface.PackingFactor * cos
		}
	}
	return sum / float64(environment.SamplesPerOrbit)
}
