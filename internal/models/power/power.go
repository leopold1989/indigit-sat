// Package power 计算轨道平均发电，以及地影区间的发电能量。
//
// 轨道平均是未验证估算，单位 W。地影样本贡献 0 W。
// 地影发电能量是这些样本的平均功率乘几何地影时长，单位 J。
// 它不进入功率裕度，也不把轨道平均功率再写成整轨焦耳数。
package power

import (
	"fmt"
	"math"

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
	if err := validatePointing(pointing); err != nil {
		return 0, err
	}
	if samples < 1 {
		return 0, fmt.Errorf("样本数必须为正")
	}
	sum := 0.0
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		inEclipse := environment.InEclipse(psi, est.EclipseHalfAngleRad)
		var sun umath.Vec3
		if !inEclipse {
			sun = environment.SunDirection(est.BetaRad, psi)
		}
		for _, surface := range surfaces {
			watts, err := contributionW(surface, sun, solarConstant, pointing, inEclipse)
			if err != nil {
				return 0, err
			}
			sum += watts
		}
	}
	frac, err := SharedLineLossFraction(surfaces)
	if err != nil {
		return 0, err
	}
	return deliverWatts(sum/float64(samples), frac)
}

// EclipseGenerationEnergyJ 是几何地影区间上的发电能量，单位 J。
//
// 发表样本里，地影样本的功率使用与轨道平均相同的模型，当前为 0 W。
// 能量等于这些地影样本功率的平均乘 eclipseDurationS。时长为 0 时能量为 0。
// 几何地影里没有样本时，模型仍然没有地影内发电项，能量记 0。
// 这里不乘整轨周期，也不返回瓦特。
func EclipseGenerationEnergyJ(surfaces []geometry.Surface, est environment.Estimate, solarConstant float64, samples int, pointing string, eclipseDurationS float64) (float64, error) {
	if err := validatePointing(pointing); err != nil {
		return 0, err
	}
	if samples < 1 {
		return 0, fmt.Errorf("样本数必须为正")
	}
	if !umath.Finite(eclipseDurationS) || eclipseDurationS < 0 {
		return 0, fmt.Errorf("地影时长不是有限非负数")
	}
	frac, err := SharedLineLossFraction(surfaces)
	if err != nil {
		return 0, err
	}
	if eclipseDurationS == 0 {
		return 0, nil
	}
	sum := 0.0
	count := 0
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		if !environment.InEclipse(psi, est.EclipseHalfAngleRad) {
			continue
		}
		count++
		sun := environment.SunDirection(est.BetaRad, psi)
		for _, surface := range surfaces {
			watts, err := contributionW(surface, sun, solarConstant, pointing, true)
			if err != nil {
				return 0, err
			}
			sum += watts
		}
	}
	mean := 0.0
	if count > 0 {
		mean = sum / float64(count)
	}
	energy := mean * eclipseDurationS
	if !umath.Finite(energy) {
		return 0, fmt.Errorf("地影发电能量不是有限数")
	}
	return deliverWatts(energy, frac)
}

func validatePointing(pointing string) error {
	_, err := arraypoint.IncidenceNormal(pointing, true, umath.Vec3{Y: 1}, environment.SunDirection(0, 0))
	return err
}

// InstantWatts 是一个 ψ 上的发电，单位 W。
// 地影样本为 0。法向必须已经在假定的 nadir_body_axes 里。
// 万向架不进入这里：只有调用方旋转后的本体法向会改变 body_fixed 的入射。
func InstantWatts(surfaces []geometry.Surface, sun umath.Vec3, solarConstant float64, pointing string, inEclipse bool) (float64, error) {
	if err := validatePointing(pointing); err != nil {
		return 0, err
	}
	if !inEclipse && (!sun.Finite() || math.Abs(sun.Len()-1) > 1e-6) {
		return 0, fmt.Errorf("太阳方向不是单位向量")
	}
	sum := 0.0
	for _, surface := range surfaces {
		watts, err := contributionW(surface, sun, solarConstant, pointing, inEclipse)
		if err != nil {
			return 0, err
		}
		sum += watts
	}
	if !umath.Finite(sum) {
		return 0, fmt.Errorf("样本发电不是有限数")
	}
	frac, err := SharedLineLossFraction(surfaces)
	if err != nil {
		return 0, err
	}
	return deliverWatts(sum, frac)
}

// SharedLineLossFraction 读取各发电表面共同的线损分数。
// 没有发电表面时返回 0。两翼数值不同则拒绝。0 表示不另计线损。
func SharedLineLossFraction(surfaces []geometry.Surface) (float64, error) {
	seen := false
	frac := 0.0
	for _, surface := range surfaces {
		if !surface.GeneratesPower {
			continue
		}
		if !seen {
			frac = surface.LineLossFraction
			seen = true
			continue
		}
		if surface.LineLossFraction != frac {
			return 0, fmt.Errorf("各发电表面的线损分数不相同")
		}
	}
	if !umath.Finite(frac) || frac < 0 || frac >= 1 {
		return 0, fmt.Errorf("线损分数超出 [0, 1)")
	}
	return frac, nil
}

// deliverWatts 把已经算好的电功率乘 (1 − 线损分数)。
// 分数为 0 时原样返回，不另做一次乘法。
func deliverWatts(watts, frac float64) (float64, error) {
	if frac == 0 {
		return watts, nil
	}
	got := watts * (1 - frac)
	if !umath.Finite(got) {
		return 0, fmt.Errorf("线损后的发电不是有限数")
	}
	return got, nil
}

// contributionW 是一块表面在一个样本上的发电。地影样本贡献 0 W。
func contributionW(surface geometry.Surface, sun umath.Vec3, solarConstant float64, pointing string, inEclipse bool) (float64, error) {
	if !surface.GeneratesPower || inEclipse {
		return 0, nil
	}
	normal, err := arraypoint.IncidenceNormal(pointing, true, surface.Normal, sun)
	if err != nil {
		return 0, err
	}
	cos := normal.Dot(sun)
	if cos <= 0 {
		return 0, nil
	}
	return solarConstant * surface.Area * surface.CellEfficiency * surface.PackingFactor * cos, nil
}
