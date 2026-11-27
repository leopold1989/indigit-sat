// Package thermal 计算单节点稳态温度包络。
//
// 这不是热有限元，也不是两节点。向外辐射是暴露本体面、帆板和散热面的 εAσT^4，
// 用同一个节点温度。遮挡本体面不吸收，也不发射。帆板只用方案里已有的一面平面面积。
// 地球红外吸收借用热发射率，并且只用朝向天底的分量。这些选择都未验证。
package thermal

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// stefanBoltzmann 是 CODATA 2018 的常用值，单位 W/(m²K⁴)。
// 用它算出的温度仍然是 simulated，不是热试验。
const stefanBoltzmann = 5.670374419e-8

// Envelope 是采样热流的最低和最高稳态温度，不是瞬态过程。
type Envelope struct {
	LowK        float64
	HighK       float64
	LowPresent  bool
	HighPresent bool
}

// SteadyEnvelope 在发表用的固定轨道样本上取吸收热流的最小和最大，再换成单节点平衡温度。
// 热流不是正数，或没有暴露面的发射面积时，对应温度保持缺失。
func SteadyEnvelope(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, pointing string) Envelope {
	out, err := SteadyEnvelopeN(surfaces, est, solar, albedo, earthIR, busLoad, environment.SamplesPerOrbit, pointing)
	if err != nil {
		return Envelope{}
	}
	return out
}

// SteadyEnvelopeN 用调用方给出的一轨样本数做同一包络。
// pointing 选择发电表面的入射法向。本体面和散热面不因这个词改指向。
func SteadyEnvelopeN(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string) (Envelope, error) {
	if samples < 1 {
		return Envelope{}, fmt.Errorf("样本数必须为正")
	}
	if _, err := arraypoint.IncidenceNormal(pointing, true, umath.Vec3{Y: 1}, environment.SunDirection(0, 0)); err != nil {
		return Envelope{}, err
	}
	epsA := 0.0
	for _, surface := range surfaces {
		if emitsInfrared(surface) {
			epsA += surface.Area * surface.IREmissivity
		}
	}
	var out Envelope
	if epsA <= 0 {
		return out, nil
	}
	minQ := math.Inf(1)
	maxQ := math.Inf(-1)
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		q, err := heatAt(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing)
		if err != nil {
			return Envelope{}, err
		}
		if q < minQ {
			minQ = q
		}
		if q > maxQ {
			maxQ = q
		}
	}
	scale := stefanBoltzmann * epsA
	if minQ > 0 {
		low := math.Pow(minQ/scale, 0.25)
		if umath.Finite(low) {
			out.LowK = low
			out.LowPresent = true
		}
	}
	if maxQ > 0 {
		high := math.Pow(maxQ/scale, 0.25)
		if umath.Finite(high) {
			out.HighK = high
			out.HighPresent = true
		}
	}
	return out, nil
}

func heatAt(surfaces []geometry.Surface, est environment.Estimate, psi, solar, albedo, earthIR, busLoad float64, pointing string) (float64, error) {
	sun := environment.SunDirection(est.BetaRad, psi)
	eclipse := environment.InEclipse(psi, est.EclipseHalfAngleRad)
	q := busLoad
	for _, surface := range surfaces {
		if surface.Role == geometry.RoleBody && surface.ThermalRole == core.ThermalOccluded {
			continue
		}
		normal, err := arraypoint.IncidenceNormal(pointing, surface.GeneratesPower, surface.Normal, sun)
		if err != nil {
			return 0, err
		}
		cos := normal.Dot(sun)
		if cos < 0 {
			cos = 0
		}
		nadir := normal.Z
		if nadir < 0 {
			nadir = 0
		}
		if !eclipse {
			if surface.GeneratesPower {
				// 直射残差按装填因子拆成电池区与基板区。
				// 电池区 α_sc*(1-η)*F_p，基板区 α_k*(1-F_p)。
				// 发电模型仍是 η*F_p*入射，不乘 α_sc，所以这里不是功率账瓦特的补数。
				// 反照仍用整面 α_sc，不拆分，也不乘 (1-η)。
				cell := surface.SolarAbsorptance * (1 - surface.CellEfficiency) * surface.PackingFactor
				substrate := surface.SubstrateSolarAbsorptance * (1 - surface.PackingFactor)
				q += solar * surface.Area * (cell + substrate) * cos
			} else {
				q += solar * surface.Area * surface.SolarAbsorptance * cos
			}
			q += albedo * solar * surface.Area * surface.SolarAbsorptance * nadir
		}
		q += earthIR * surface.Area * surface.IREmissivity * nadir
	}
	return q, nil
}

// emitsInfrared 判断这一面是否把 εAσT^4 计入同一个节点。
// 遮挡面已经不进入吸收，发射也跳过，避免遮挡面只排热、不吸热。
// 帆板和散热面各只有方案里的一面平面面积，不另加背面。
func emitsInfrared(surface geometry.Surface) bool {
	if surface.ThermalRole == core.ThermalOccluded {
		return false
	}
	switch surface.Role {
	case geometry.RoleBody, geometry.RoleSolarArray, geometry.RoleRadiator:
		return true
	default:
		return false
	}
}
