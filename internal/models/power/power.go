// Package power 计算轨道平均发电。
//
// 这是未验证估算。裕度不含蓄电池，不能说明地影期间能否供电。
package power

import (
	"fmt"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// OrbitAverageWatts 对发表用的固定样本取轨道平均。地影样本的发电为 0。
// 只统计 GeneratesPower 的表面，并且只使用其法向一侧。
// pointing 是冻结的帆板指向词。body_fixed 使用已经写进假定 nadir_body_axes 的存储法向。
func OrbitAverageWatts(surfaces []geometry.Surface, est environment.Estimate, solarConstant float64, pointing string) float64 {
	got, err := OrbitAverageWattsN(surfaces, est, solarConstant, environment.SamplesPerOrbit, pointing)
	if err != nil {
		return 0
	}
	return got
}

// OrbitAverageWattsN 用调用方给出的一轨样本数做同一平均。
// samples 小于 1 时返回错误，不把空样本当成 0 瓦的已接受结果。
func OrbitAverageWattsN(surfaces []geometry.Surface, est environment.Estimate, solarConstant float64, samples int, pointing string) (float64, error) {
	if samples < 1 {
		return 0, fmt.Errorf("样本数必须为正")
	}
	if _, err := arraypoint.IncidenceNormal(pointing, true, umath.Vec3{Y: 1}, environment.SunDirection(0, 0)); err != nil {
		return 0, err
	}
	sum := 0.0
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		if environment.InEclipse(psi, est.EclipseHalfAngleRad) {
			continue
		}
		sun := environment.SunDirection(est.BetaRad, psi)
		for _, surface := range surfaces {
			if !surface.GeneratesPower {
				continue
			}
			normal, err := arraypoint.IncidenceNormal(pointing, true, surface.Normal, sun)
			if err != nil {
				return 0, err
			}
			cos := normal.Dot(sun)
			if cos <= 0 {
				continue
			}
			sum += solarConstant * surface.Area * surface.CellEfficiency * surface.PackingFactor * cos
		}
	}
	return sum / float64(samples), nil
}
