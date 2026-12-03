// Package thermal 计算稳态热节点的温度包络。
//
// 默认路径是两个稳态节点。帆板节点拥有帆板平面，本体节点拥有暴露本体面和散热面。
// 这两个节点不交换热量：没有导热，也不算视角系数。
// 可选的本体到散热面导热大于 0 时，散热面成为第三个节点，只与本体节点做假定的线性导热。
// 帆板节点在两条路径上都不交换热量。这不是内外结构那一对节点，也不是多层隔热网络，也不是飞行预测，也不是 Thermal Desktop。
// 遮挡本体面不吸收，也不发射。帆板只用方案里已有的一面平面面积。
// 地球红外吸收借用热发射率，并且只用朝向天底的分量。合成后的 bus_load_w 只加在本体节点上。
// 这些选择都未验证。
package thermal

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/power"
)

// stefanBoltzmann 是 CODATA 2018 的常用值，单位 W/(m²K⁴)。
// 用它算出的温度仍然是 simulated，不是热试验。
const stefanBoltzmann = 5.670374419e-8

// Envelope 是一个节点上采样热流的最低和最高稳态温度，不是瞬态过程。
type Envelope struct {
	LowK        float64
	HighK       float64
	LowPresent  bool
	HighPresent bool
}

// Nodes 是帆板节点和本体节点。RadiatorNode 为 false 时，散热面仍在本体节点里，Radiator 不是温度。
// RadiatorNode 为 true 时，散热面是第三个稳态节点，只通过假定线性导热与本体节点耦合。
type Nodes struct {
	Body         Envelope
	Array        Envelope
	Radiator     Envelope
	RadiatorNode bool
}

// SteadyNodes 在发表用的固定轨道样本上，分别为两个节点取吸收热流的最小和最大，再换成该节点的平衡温度。
// 某一节点的热流不是正数，或该节点没有发射面积时，对应温度保持缺失。
func SteadyNodes(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, pointing string) Nodes {
	out, err := SteadyNodesN(surfaces, est, solar, albedo, earthIR, busLoad, environment.SamplesPerOrbit, pointing, 0)
	if err != nil {
		return Nodes{}
	}
	return out
}

// SteadyNodesN 用调用方给出的一轨样本数做包络。
// pointing 选择发电表面的入射法向。本体面和散热面不因这个词改指向。
// conductance 单位 W/K。0 走原来的两个节点：散热面留在本体节点，函数体与这一可选路径加入之前相同。
// 正数把散热面拆成第三个节点。帆板包络仍取自 0 导热的那一次，不因这一项改变。
func SteadyNodesN(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string, conductance float64) (Nodes, error) {
	isolated, err := steadyIsolated(surfaces, est, solar, albedo, earthIR, busLoad, samples, pointing)
	if err != nil || conductance == 0 {
		return isolated, err
	}
	if !umath.Finite(conductance) || conductance < 0 {
		return Nodes{}, fmt.Errorf("本体到散热面的导热必须是有限的非负数")
	}
	split, err := steadyRadiatorNode(surfaces, est, solar, albedo, earthIR, busLoad, samples, pointing, conductance)
	if err != nil {
		return Nodes{}, err
	}
	split.Array = isolated.Array
	return split, nil
}

// steadyIsolated 是默认的两个稳态节点。散热面的吸收和 εA 留在本体节点。
func steadyIsolated(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string) (Nodes, error) {
	if samples < 1 {
		return Nodes{}, fmt.Errorf("样本数必须为正")
	}
	if _, err := arraypoint.IncidenceNormal(pointing, true, umath.Vec3{Y: 1}, environment.SunDirection(0, 0)); err != nil {
		return Nodes{}, err
	}
	bodyEps := emittingArea(surfaces, false)
	arrayEps := emittingArea(surfaces, true)
	minBody := math.Inf(1)
	maxBody := math.Inf(-1)
	minArray := math.Inf(1)
	maxArray := math.Inf(-1)
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		bodyQ, arrayQ, err := heatAt(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing)
		if err != nil {
			return Nodes{}, err
		}
		if bodyQ < minBody {
			minBody = bodyQ
		}
		if bodyQ > maxBody {
			maxBody = bodyQ
		}
		if arrayQ < minArray {
			minArray = arrayQ
		}
		if arrayQ > maxArray {
			maxArray = arrayQ
		}
	}
	return Nodes{
		Body:  balance(bodyEps, minBody, maxBody),
		Array: balance(arrayEps, minArray, maxArray),
	}, nil
}

// SampleTemperature 是一个 ψ 上的帆板节点温度。
// Present 为 false 时 K 不是温度，调用方不得把它写成 0 K。
// 它来自常效率残差，不读取可选的效率温度系数。
type SampleTemperature struct {
	K       float64
	Present bool
}

// ArraySampleTemperatures 给出每个发表样本上、常效率残差下的帆板节点温度。
// 热流不是正数或没有发射面积时，该样本保持缺失。本体节点温度不在这里。
func ArraySampleTemperatures(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string) ([]SampleTemperature, error) {
	if samples < 1 {
		return nil, fmt.Errorf("样本数必须为正")
	}
	if _, err := arraypoint.IncidenceNormal(pointing, true, umath.Vec3{Y: 1}, environment.SunDirection(0, 0)); err != nil {
		return nil, err
	}
	arrayEps := emittingArea(surfaces, true)
	out := make([]SampleTemperature, samples)
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		_, arrayQ, err := heatAt(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing)
		if err != nil {
			return nil, err
		}
		if arrayEps <= 0 || arrayQ <= 0 {
			continue
		}
		kelvin := math.Pow(arrayQ/(stefanBoltzmann*arrayEps), 0.25)
		if !umath.Finite(kelvin) || kelvin <= 0 {
			continue
		}
		out[i] = SampleTemperature{K: kelvin, Present: true}
	}
	return out, nil
}

func balance(epsA, minQ, maxQ float64) Envelope {
	var out Envelope
	if epsA <= 0 {
		return out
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
	return out
}

func heatAt(surfaces []geometry.Surface, est environment.Estimate, psi, solar, albedo, earthIR, busLoad float64, pointing string) (float64, float64, error) {
	parts, err := absorbHeat(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing, func(name string) error {
		return fmt.Errorf("表面 %s 的角色不能进入两个热节点", name)
	})
	if err != nil {
		return 0, 0, err
	}
	return parts.body + parts.radiator, parts.array, nil
}

type absorbedHeat struct {
	body, array, radiator float64
}

func absorbHeat(surfaces []geometry.Surface, est environment.Estimate, psi, solar, albedo, earthIR, busLoad float64, pointing string, badRole func(string) error) (absorbedHeat, error) {
	if _, err := power.SharedIamB0(surfaces); err != nil {
		return absorbedHeat{}, err
	}
	if _, err := power.SharedEOLDegradation(surfaces); err != nil {
		return absorbedHeat{}, err
	}
	sun := environment.SunDirection(est.BetaRad, psi)
	eclipse := environment.InEclipse(psi, est.EclipseHalfAngleRad)
	out := absorbedHeat{body: busLoad}
	for _, surface := range surfaces {
		if surface.Role == geometry.RoleBody && surface.ThermalRole == core.ThermalOccluded {
			continue
		}
		normal, err := arraypoint.IncidenceNormal(pointing, surface.GeneratesPower, surface.Normal, sun)
		if err != nil {
			return absorbedHeat{}, err
		}
		cos := normal.Dot(sun)
		if cos < 0 {
			cos = 0
		}
		nadir := normal.Z
		if nadir < 0 {
			nadir = 0
		}
		absorbed := 0.0
		if !eclipse {
			if surface.GeneratesPower {
				// 直射残差按装填因子拆成电池区与基板区。
				// 电池区 α_sc*(1-η)*F_p，基板区 α_k*(1-F_p)。
				// 发电模型仍是 η*F_p*入射，不乘 α_sc，所以这里不是功率账瓦特的补数。
				// 反照仍用整面 α_sc，不拆分，也不乘 (1-η)。
				// 入射角修正乘在与发电相同的直射余弦上。系数为 0 时不另乘。
				// 寿命末期为 0 时电池区仍用 cell_efficiency。非零时改用同一有效效率。
				eta, err := power.EffectiveCellEfficiency(surface.CellEfficiency, surface.EOLDegradation)
				if err != nil {
					return absorbedHeat{}, err
				}
				cell := surface.SolarAbsorptance * (1 - eta) * surface.PackingFactor
				substrate := surface.SubstrateSolarAbsorptance * (1 - surface.PackingFactor)
				beam := cos
				if cos > 0 && surface.IamB0 != 0 {
					scale, err := power.IncidenceScale(cos, surface.IamB0)
					if err != nil {
						return absorbedHeat{}, err
					}
					beam = cos * scale
				}
				absorbed += solar * surface.Area * (cell + substrate) * beam
			} else {
				absorbed += solar * surface.Area * surface.SolarAbsorptance * cos
			}
			absorbed += albedo * solar * surface.Area * surface.SolarAbsorptance * nadir
		}
		absorbed += earthIR * surface.Area * surface.IREmissivity * nadir
		switch surface.Role {
		case geometry.RoleSolarArray:
			out.array += absorbed
		case geometry.RoleBody:
			out.body += absorbed
		case geometry.RoleRadiator:
			out.radiator += absorbed
		default:
			return absorbedHeat{}, badRole(surface.Name)
		}
	}
	return out, nil
}

// emitsInfrared 判断这一面是否把 εAσT^4 计入它所属的节点。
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

// emittingArea 是一个节点上 εA 的和。array 为 true 时只计帆板，否则计暴露本体面和散热面。
func emittingArea(surfaces []geometry.Surface, array bool) float64 {
	epsA := 0.0
	for _, surface := range surfaces {
		if !emitsInfrared(surface) {
			continue
		}
		owned := surface.Role == geometry.RoleSolarArray
		if owned != array {
			continue
		}
		epsA += surface.Area * surface.IREmissivity
	}
	return epsA
}
