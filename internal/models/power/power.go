// Package power 计算轨道平均发电，以及地影区间的发电能量。
//
// 轨道平均是未验证估算，单位 W。地影样本贡献 0 W。
// 地影发电能量是这些样本的平均功率乘几何地影时长，单位 J。
// 它不进入功率裕度，也不把轨道平均功率再写成整轨焦耳数。
package power

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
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
	if _, err := SharedIamB0(surfaces); err != nil {
		return 0, err
	}
	if _, err := SharedEOLDegradation(surfaces); err != nil {
		return 0, err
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
	frac, margin, err := deliveryFractions(surfaces)
	if err != nil {
		return 0, err
	}
	return deliveredElectrical(sum/float64(samples), frac, margin)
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
	if _, err := SharedIamB0(surfaces); err != nil {
		return 0, err
	}
	if _, err := SharedEOLDegradation(surfaces); err != nil {
		return 0, err
	}
	frac, margin, err := deliveryFractions(surfaces)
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
	return deliveredElectrical(energy, frac, margin)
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
	if _, err := SharedIamB0(surfaces); err != nil {
		return 0, err
	}
	if _, err := SharedEOLDegradation(surfaces); err != nil {
		return 0, err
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
	frac, margin, err := deliveryFractions(surfaces)
	if err != nil {
		return 0, err
	}
	return deliveredElectrical(sum, frac, margin)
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

// SharedEOLDegradation 读取各发电表面共同的寿命末期退化分数。
// 没有发电表面时返回 0。两翼数值不同则拒绝。0 表示仍用寿初电池效率。
func SharedEOLDegradation(surfaces []geometry.Surface) (float64, error) {
	seen := false
	eol := 0.0
	for _, surface := range surfaces {
		if !surface.GeneratesPower {
			continue
		}
		if !seen {
			eol = surface.EOLDegradation
			seen = true
			continue
		}
		if surface.EOLDegradation != eol {
			return 0, fmt.Errorf("各发电表面的寿命末期退化分数不相同")
		}
	}
	if !umath.Finite(eol) || eol < 0 || eol >= 1 {
		return 0, fmt.Errorf("寿命末期退化分数超出 [0, 1)")
	}
	return eol, nil
}

// EffectiveCellEfficiency 是寿命末期之后、用于发电和电池区直射残差的效率。
// eol 为 0 时原样返回 cell，不另做一次乘法。
// 非零时返回 cell * (1 - eol)。这是假定的标量，不是电池 I-V，也不是已接受的科学输入。
func EffectiveCellEfficiency(cell, eol float64) (float64, error) {
	if eol == 0 {
		return cell, nil
	}
	got, err := applyEOL(cell, eol)
	if err != nil {
		return 0, err
	}
	if !umath.Finite(got) || got < 0 || got > 1 {
		return 0, fmt.Errorf("寿命末期之后的电池效率超出 [0, 1]")
	}
	return got, nil
}

// applyEOL 把已经算好的量乘 (1 − 寿命末期退化分数)。
// 分数为 0 时原样返回，不另做一次乘法。
func applyEOL(value, eol float64) (float64, error) {
	if eol == 0 {
		return value, nil
	}
	if !umath.Finite(eol) || eol < 0 || eol >= 1 {
		return 0, fmt.Errorf("寿命末期退化分数超出 [0, 1)")
	}
	got := value * (1 - eol)
	if !umath.Finite(got) {
		return 0, fmt.Errorf("寿命末期退化后的量不是有限数")
	}
	return got, nil
}

// SharedIamB0 读取各发电表面共同的入射角修正系数。
// 没有发电表面时返回 0。两翼数值不同则拒绝。0 表示在入射余弦之外不再乘修正。
func SharedIamB0(surfaces []geometry.Surface) (float64, error) {
	seen := false
	b0 := 0.0
	for _, surface := range surfaces {
		if !surface.GeneratesPower {
			continue
		}
		if !seen {
			b0 = surface.IamB0
			seen = true
			continue
		}
		if surface.IamB0 != b0 {
			return 0, fmt.Errorf("各发电表面的入射角修正系数不相同")
		}
	}
	if !umath.Finite(b0) || b0 < 0 || b0 > core.IamB0Max {
		return 0, fmt.Errorf("入射角修正系数超出 [0, 5]")
	}
	return b0, nil
}

// IncidenceScale 是正入射余弦上的附加修正。
// b0 为 0 时返回 1，调用方继续使用原来的余弦，不再另做一次乘法。
// 非零时修正等于 1 - b0*(1/cos - 1)。式子为负时取 0，不把负透过率写进功率。
// 这是假定的单参数形式，不是盖板测量，也不是已接受的科学输入。
func IncidenceScale(cos, b0 float64) (float64, error) {
	if b0 == 0 {
		return 1, nil
	}
	if !umath.Finite(cos) || cos <= 0 {
		return 0, fmt.Errorf("入射角修正要求正的入射余弦")
	}
	if !umath.Finite(b0) || b0 < 0 || b0 > core.IamB0Max {
		return 0, fmt.Errorf("入射角修正系数超出 [0, 5]")
	}
	iam := 1 - b0*(1/cos-1)
	if !umath.Finite(iam) {
		return 0, fmt.Errorf("入射角修正不是有限数")
	}
	if iam < 0 {
		return 0, nil
	}
	return iam, nil
}

// directBeam 把已经为正的入射余弦乘上附加修正。
// 系数为 0 时原样返回余弦，不另做一次乘法。
func directBeam(cos, b0 float64) (float64, error) {
	if b0 == 0 {
		return cos, nil
	}
	scale, err := IncidenceScale(cos, b0)
	if err != nil {
		return 0, err
	}
	got := cos * scale
	if !umath.Finite(got) {
		return 0, fmt.Errorf("入射角修正后的直射因子不是有限数")
	}
	return got, nil
}

// deliveryFractions 读取各发电表面共同的线损分数和设计裕度分数。
func deliveryFractions(surfaces []geometry.Surface) (float64, float64, error) {
	frac, err := SharedLineLossFraction(surfaces)
	if err != nil {
		return 0, 0, err
	}
	margin, err := SharedDesignMarginFraction(surfaces)
	if err != nil {
		return 0, 0, err
	}
	return frac, margin, nil
}

// deliveredElectrical 先按线损缩放已经算好的电功率，再按设计裕度缩放。
// 任一分数为 0 时，那一次乘法不发生。设计裕度不写回热残差。
func deliveredElectrical(watts, lineLoss, margin float64) (float64, error) {
	afterLoss, err := deliverWatts(watts, lineLoss)
	if err != nil {
		return 0, err
	}
	return applyDesignMargin(afterLoss, margin)
}

// SharedDesignMarginFraction 读取各发电表面共同的设计裕度分数。
// 没有发电表面时返回 0。两翼数值不同则拒绝。0 表示不另计设计裕度。
func SharedDesignMarginFraction(surfaces []geometry.Surface) (float64, error) {
	seen := false
	frac := 0.0
	for _, surface := range surfaces {
		if !surface.GeneratesPower {
			continue
		}
		if !seen {
			frac = surface.DesignMarginFraction
			seen = true
			continue
		}
		if surface.DesignMarginFraction != frac {
			return 0, fmt.Errorf("各发电表面的设计裕度分数不相同")
		}
	}
	if !umath.Finite(frac) || frac < 0 || frac >= 1 {
		return 0, fmt.Errorf("设计裕度分数超出 [0, 1)")
	}
	return frac, nil
}

// applyDesignMargin 把已经算好的电功率乘 (1 − 设计裕度分数)。
// 分数为 0 时原样返回，不另做一次乘法。这是规划降额，不是热项。
func applyDesignMargin(watts, frac float64) (float64, error) {
	if frac == 0 {
		return watts, nil
	}
	if !umath.Finite(frac) || frac < 0 || frac >= 1 {
		return 0, fmt.Errorf("设计裕度分数超出 [0, 1)")
	}
	got := watts * (1 - frac)
	if !umath.Finite(got) {
		return 0, fmt.Errorf("设计裕度后的发电不是有限数")
	}
	return got, nil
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
	beam, err := directBeam(cos, surface.IamB0)
	if err != nil {
		return 0, err
	}
	eta, err := EffectiveCellEfficiency(surface.CellEfficiency, surface.EOLDegradation)
	if err != nil {
		return 0, err
	}
	return solarConstant * surface.Area * eta * surface.PackingFactor * beam, nil
}
