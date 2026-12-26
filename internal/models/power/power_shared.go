package power

import (
	"errors"
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// SharedLineLossFraction 读取各发电表面共同的线损分数。
// 没有发电表面时返回 0。两翼数值不同则拒绝。0 表示不另计线损。
func SharedLineLossFraction(surfaces []geometry.Surface) (float64, error) {
	return sharedGenerating(surfaces, func(s geometry.Surface) float64 { return s.LineLossFraction }, "各发电表面的线损分数不相同", func(v float64) bool { return finiteHalfOpen(v, 0, 1) }, "线损分数超出 [0, 1)")
}

// SharedEOLDegradation 读取各发电表面共同的寿命末期退化分数。
// 没有发电表面时返回 0。两翼数值不同则拒绝。0 表示仍用寿初电池效率。
func SharedEOLDegradation(surfaces []geometry.Surface) (float64, error) {
	return sharedGenerating(surfaces, func(s geometry.Surface) float64 { return s.EOLDegradation }, "各发电表面的寿命末期退化分数不相同", func(v float64) bool { return finiteHalfOpen(v, 0, 1) }, "寿命末期退化分数超出 [0, 1)")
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
	return scaleOneMinus(value, eol, "寿命末期退化分数超出 [0, 1)", "寿命末期退化后的量不是有限数", true)
}

// SharedIamB0 读取各发电表面共同的入射角修正系数。
// 没有发电表面时返回 0。两翼数值不同则拒绝。0 表示在入射余弦之外不再乘修正。
func SharedIamB0(surfaces []geometry.Surface) (float64, error) {
	return sharedGenerating(surfaces, func(s geometry.Surface) float64 { return s.IamB0 }, "各发电表面的入射角修正系数不相同", func(v float64) bool { return finiteClosed(v, 0, core.IamB0Max) }, "入射角修正系数超出 [0, 5]")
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
	return sharedGenerating(surfaces, func(s geometry.Surface) float64 { return s.DesignMarginFraction }, "各发电表面的设计裕度分数不相同", func(v float64) bool { return finiteHalfOpen(v, 0, 1) }, "设计裕度分数超出 [0, 1)")
}

// applyDesignMargin 把已经算好的电功率乘 (1 − 设计裕度分数)。
// 分数为 0 时原样返回，不另做一次乘法。这是规划降额，不是热项。
func applyDesignMargin(watts, frac float64) (float64, error) {
	return scaleOneMinus(watts, frac, "设计裕度分数超出 [0, 1)", "设计裕度后的发电不是有限数", true)
}

// deliverWatts 把已经算好的电功率乘 (1 − 线损分数)。
// 分数为 0 时原样返回，不另做一次乘法。
func deliverWatts(watts, frac float64) (float64, error) {
	return scaleOneMinus(watts, frac, "", "线损后的发电不是有限数", false)
}

func sharedGenerating(surfaces []geometry.Surface, pick func(geometry.Surface) float64, mismatch string, accept func(float64) bool, rejected string) (float64, error) {
	seen := false
	value := 0.0
	for _, surface := range surfaces {
		if !surface.GeneratesPower {
			continue
		}
		got := pick(surface)
		if !seen {
			value = got
			seen = true
			continue
		}
		if got != value {
			return 0, errors.New(mismatch)
		}
	}
	if !accept(value) {
		return 0, errors.New(rejected)
	}
	return value, nil
}

func finiteHalfOpen(v, min, max float64) bool {
	return umath.Finite(v) && v >= min && v < max
}

func finiteClosed(v, min, max float64) bool {
	return umath.Finite(v) && v >= min && v <= max
}

// scaleOneMinus 在 frac 为 0 时原样返回，不再乘一次。
// recheck 为真时，非零分数必须落在 [0, 1)。deliverWatts 不再复查范围。
func scaleOneMinus(value, frac float64, rejected, notFinite string, recheck bool) (float64, error) {
	if frac == 0 {
		return value, nil
	}
	if recheck && !finiteHalfOpen(frac, 0, 1) {
		return 0, errors.New(rejected)
	}
	got := value * (1 - frac)
	if !umath.Finite(got) {
		return 0, errors.New(notFinite)
	}
	return got, nil
}
