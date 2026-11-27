package power

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// AssumedEfficiencyReferenceK 是可选温度修正的参考温度，单位 K。
// 300 K 是假定的圆整值，不是电池数据表的参考温度，也不是从文献抄来的数。
const AssumedEfficiencyReferenceK = 300

// ArrayNodeSample 是常效率残差下、一个 ψ 上的帆板节点温度。
// Present 为 false 时 Kelvin 不得当成温度，也不得写成 0 K。
type ArrayNodeSample struct {
	Kelvin  float64
	Present bool
}

// SharedEfficiencyTemperatureCoeff 读取各发电表面共同的效率温度系数。
// 没有发电表面时返回 0。两翼数值不同则拒绝。
func SharedEfficiencyTemperatureCoeff(surfaces []geometry.Surface) (float64, error) {
	seen := false
	coeff := 0.0
	for _, surface := range surfaces {
		if !surface.GeneratesPower {
			continue
		}
		if !seen {
			coeff = surface.EfficiencyTemperatureCoeffPerK
			seen = true
			continue
		}
		if surface.EfficiencyTemperatureCoeffPerK != coeff {
			return 0, fmt.Errorf("各翼效率温度系数不相同")
		}
	}
	if !umath.Finite(coeff) || coeff < core.EfficiencyTemperatureCoeffMinPerK || coeff > core.EfficiencyTemperatureCoeffMaxPerK {
		return 0, fmt.Errorf("效率温度系数超出 [-0.006, 0]")
	}
	return coeff, nil
}

// EfficiencyAtArrayTemperature 把常效率改成相对温度修正。
// 系数为 0 时返回 cell，不读取温度。温度缺失时不把结果写成 0 K，也不改用本体温度。
// 修正后的效率必须留在 [0, 1]，超出则拒绝，不钳位。
func EfficiencyAtArrayTemperature(cell, coeff, tempK float64, tempPresent bool) (float64, error) {
	if coeff == 0 {
		return cell, nil
	}
	if !tempPresent || !umath.Finite(tempK) || tempK <= 0 {
		return 0, fmt.Errorf("帆板节点温度缺失，可选温度修正不适用，不把温度写成 0 K")
	}
	eta := cell * (1 + coeff*(tempK-AssumedEfficiencyReferenceK))
	if !umath.Finite(eta) || eta < 0 || eta > 1 {
		return 0, fmt.Errorf("温度修正后的电池效率超出 [0, 1]")
	}
	return eta, nil
}

// OrbitAverageCorrectedN 用常效率残差下的帆板节点温度做一次电修正。
// 系数为 0 时拒绝：常效率路径必须走 OrbitAverageWattsN，不读取温度。
// 地影样本和入射余弦不大于 0 的样本仍贡献 0 W，不要求该样本有温度。
// 日照且余弦为正、但帆板节点温度缺失时，整轨发电不适用，不发表用 0 K 算出的瓦特。
func OrbitAverageCorrectedN(surfaces []geometry.Surface, est environment.Estimate, solarConstant float64, samples int, pointing string, temps []ArrayNodeSample) (float64, error) {
	if err := validatePointing(pointing); err != nil {
		return 0, err
	}
	if samples < 1 {
		return 0, fmt.Errorf("样本数必须为正")
	}
	if len(temps) != samples {
		return 0, fmt.Errorf("帆板节点温度样本数与轨道样本数不一致")
	}
	coeff, err := SharedEfficiencyTemperatureCoeff(surfaces)
	if err != nil {
		return 0, err
	}
	if coeff == 0 {
		return 0, fmt.Errorf("常效率路径不读取帆板温度")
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
			watts, err := contributionCorrected(surface, sun, solarConstant, pointing, inEclipse, temps[i], coeff)
			if err != nil {
				return 0, err
			}
			sum += watts
		}
	}
	got := sum / float64(samples)
	if !umath.Finite(got) {
		return 0, fmt.Errorf("温度修正后的轨道平均发电不是有限数")
	}
	frac, margin, err := deliveryFractions(surfaces)
	if err != nil {
		return 0, err
	}
	return deliveredElectrical(got, frac, margin)
}

func contributionCorrected(surface geometry.Surface, sun umath.Vec3, solarConstant float64, pointing string, inEclipse bool, temp ArrayNodeSample, coeff float64) (float64, error) {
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
	if surface.EfficiencyTemperatureCoeffPerK != coeff {
		return 0, fmt.Errorf("发电表面的效率温度系数与共同值不一致")
	}
	eta, err := EfficiencyAtArrayTemperature(surface.CellEfficiency, coeff, temp.Kelvin, temp.Present)
	if err != nil {
		return 0, err
	}
	watts := solarConstant * surface.Area * eta * surface.PackingFactor * beam
	// 温度公式仍是 cell_efficiency * (1 + coeff*(T-300))。寿命末期只再乘 (1 − 分数)。
	return applyEOL(watts, surface.EOLDegradation)
}
