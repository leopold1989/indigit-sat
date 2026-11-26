// Package thermal 计算单节点稳态温度包络。
//
// 这不是热有限元。散热只计辐射器的 εAσT^4，本体和帆板的红外辐射不计入。
// 因此温度会偏高。地球红外吸收借用热发射率，并且只用朝向天底的分量。
// 这些选择都未验证。
package thermal

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// stefanBoltzmann 是 CODATA 2018 的常用值，单位 W/(m²K⁴)。
// 用它算出的温度仍然是 simulated，不是热试验。
const stefanBoltzmann = 5.670374419e-8

// Envelope 是采样热流的最低和最高稳态温度，不是瞬态过程。
type Envelope struct {
	LowK             float64
	HighK            float64
	LowPresent       bool
	HighPresent      bool
	ClampedArrayHeat bool
}

// SteadyEnvelope 在发表用的固定轨道样本上取吸收热流的最小和最大，再换成辐射器平衡温度。
// 热流不是正数，或没有辐射器发射面积时，对应温度保持缺失。
func SteadyEnvelope(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64) Envelope {
	out, err := SteadyEnvelopeN(surfaces, est, solar, albedo, earthIR, busLoad, environment.SamplesPerOrbit)
	if err != nil {
		return Envelope{}
	}
	return out
}

// SteadyEnvelopeN 用调用方给出的一轨样本数做同一包络。
func SteadyEnvelopeN(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int) (Envelope, error) {
	if samples < 1 {
		return Envelope{}, fmt.Errorf("样本数必须为正")
	}
	epsA := 0.0
	for _, surface := range surfaces {
		if surface.Role == geometry.RoleRadiator {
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
		q, clamped := heatAt(surfaces, est, psi, solar, albedo, earthIR, busLoad)
		if clamped {
			out.ClampedArrayHeat = true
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

func heatAt(surfaces []geometry.Surface, est environment.Estimate, psi, solar, albedo, earthIR, busLoad float64) (float64, bool) {
	sun := environment.SunDirection(est.BetaRad, psi)
	eclipse := environment.InEclipse(psi, est.EclipseHalfAngleRad)
	q := busLoad
	clamped := false
	for _, surface := range surfaces {
		if surface.Role == geometry.RoleBody && surface.ThermalRole == core.ThermalOccluded {
			continue
		}
		cos := surface.Normal.Dot(sun)
		if cos < 0 {
			cos = 0
		}
		nadir := surface.Normal.Z
		if nadir < 0 {
			nadir = 0
		}
		if !eclipse {
			absorbed := solar * surface.Area * surface.SolarAbsorptance * cos
			if surface.GeneratesPower {
				electric := solar * surface.Area * surface.CellEfficiency * surface.PackingFactor * cos
				residual := absorbed - electric
				if residual < 0 {
					residual = 0
					clamped = true
				}
				q += residual
			} else {
				q += absorbed
			}
			q += albedo * solar * surface.Area * surface.SolarAbsorptance * nadir
		}
		q += earthIR * surface.Area * surface.IREmissivity * nadir
	}
	return q, clamped
}
