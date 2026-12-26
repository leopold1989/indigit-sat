package thermal

import (
	"fmt"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// SteadyNodesArrayBody 在帆板到本体导热为正时求解。
// 导热为 0 的路径不进入这里，仍走 SteadyNodesN。
// bodyRadiator 为 0 时，散热面留在本体节点，与导热关闭时的吸收和 εA 划分相同，只是帆板与本体按 Q = G (T_array - T_body) 耦合。
// bodyRadiator 为正时，解三个节点：帆板、本体、散热面。两条线性导体是 Q = G_ab (T_array - T_body) 与 Q = G_br (T_body - T_radiator)。
// 没有视角系数，也没有辐射导体。包络是各样本温度的最低和最高。
// 一个样本得不到正的有限温度时不进入包络，也不写成 0 K。
func SteadyNodesArrayBody(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string, arrayBody, bodyRadiator float64) (Nodes, error) {
	if !umath.Finite(arrayBody) || arrayBody <= 0 {
		return Nodes{}, fmt.Errorf("帆板到本体的导热必须是正数；0 走原来的求解")
	}
	if bodyRadiator != 0 && (!umath.Finite(bodyRadiator) || bodyRadiator < 0) {
		return Nodes{}, fmt.Errorf("本体到散热面的导热必须是有限的非负数")
	}
	return steadyCoupled(surfaces, est, solar, albedo, earthIR, busLoad, samples, pointing, arrayBody, bodyRadiator)
}

// CoupledArraySampleTemperatures 给出每个样本上、常效率残差下的耦合帆板节点温度。
// 导热为 0 时不调用它。调用方在系数为 0 时也不读取温度。
// 修正后的效率不写回这里的热残差。
func CoupledArraySampleTemperatures(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string, arrayBody, bodyRadiator float64) ([]SampleTemperature, error) {
	if !umath.Finite(arrayBody) || arrayBody <= 0 {
		return nil, fmt.Errorf("帆板到本体的导热必须是正数；0 走原来的帆板温度")
	}
	if bodyRadiator != 0 && (!umath.Finite(bodyRadiator) || bodyRadiator < 0) {
		return nil, fmt.Errorf("本体到散热面的导热必须是有限的非负数")
	}
	if samples < 1 {
		return nil, fmt.Errorf("样本数必须为正")
	}
	if err := prepareCoupled(surfaces, pointing); err != nil {
		return nil, err
	}
	out := make([]SampleTemperature, samples)
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		sample, err := coupledAt(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing, arrayBody, bodyRadiator)
		if err != nil {
			return nil, err
		}
		if !sample.arrayOK {
			continue
		}
		out[i] = SampleTemperature{K: sample.arrayK, Present: true}
	}
	return out, nil
}
