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

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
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
