package thermal

import (
	"fmt"
	"math"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// SteadyNetwork 求解已发表的线性导热网络。
// arrayRadiator 必须为正。0 仍走原来的单项导热路径，不进入这里。
// 节点只有帆板、本体，以及因为这条网络而拆出的散热面。
// 导体是 Q = G (T_i - T_j)。没有视角系数，也没有辐射导体。
// 包络是各样本温度的最低和最高。一个样本得不到正的有限温度时不进入包络，也不写成 0 K。
func SteadyNetwork(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string, arrayBody, bodyRadiator, arrayRadiator float64) (Nodes, error) {
	if !umath.Finite(arrayRadiator) || arrayRadiator <= 0 {
		return Nodes{}, fmt.Errorf("帆板到散热面的导热必须是正数；0 走原来的求解")
	}
	if err := finiteConductance(arrayBody, bodyRadiator); err != nil {
		return Nodes{}, err
	}
	if samples < 1 {
		return Nodes{}, fmt.Errorf("样本数必须为正")
	}
	if err := prepareCoupled(surfaces, pointing); err != nil {
		return Nodes{}, err
	}
	out := Nodes{RadiatorNode: true}
	minBody, maxBody := math.Inf(1), math.Inf(-1)
	minArray, maxArray := math.Inf(1), math.Inf(-1)
	minRad, maxRad := math.Inf(1), math.Inf(-1)
	bodyCount, arrayCount, radCount := 0, 0, 0
	for i := 0; i < samples; i++ {
		sample, err := networkAt(surfaces, est, environment.PsiAt(i, samples), solar, albedo, earthIR, busLoad, pointing, arrayBody, bodyRadiator, arrayRadiator)
		if err != nil {
			return Nodes{}, err
		}
		if sample.bodyOK {
			minBody, maxBody = track(minBody, maxBody, sample.bodyK)
			bodyCount++
		}
		if sample.arrayOK {
			minArray, maxArray = track(minArray, maxArray, sample.arrayK)
			arrayCount++
		}
		if sample.radOK {
			minRad, maxRad = track(minRad, maxRad, sample.radK)
			radCount++
		}
	}
	if bodyCount > 0 && umath.Finite(minBody) && umath.Finite(maxBody) {
		out.Body.LowK, out.Body.HighK = minBody, maxBody
		out.Body.LowPresent, out.Body.HighPresent = true, true
	}
	if arrayCount > 0 && umath.Finite(minArray) && umath.Finite(maxArray) {
		out.Array.LowK, out.Array.HighK = minArray, maxArray
		out.Array.LowPresent, out.Array.HighPresent = true, true
	}
	if radCount > 0 && umath.Finite(minRad) && umath.Finite(maxRad) {
		out.Radiator.LowK, out.Radiator.HighK = minRad, maxRad
		out.Radiator.LowPresent, out.Radiator.HighPresent = true, true
	}
	return out, nil
}

// NetworkArraySampleTemperatures 给出网络求解后每个样本的帆板节点温度。
// 常效率残差不读取效率温度系数。修正后的效率不写回这里。
func NetworkArraySampleTemperatures(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string, arrayBody, bodyRadiator, arrayRadiator float64) ([]SampleTemperature, error) {
	if !umath.Finite(arrayRadiator) || arrayRadiator <= 0 {
		return nil, fmt.Errorf("帆板到散热面的导热必须是正数；0 走原来的帆板温度")
	}
	if err := finiteConductance(arrayBody, bodyRadiator); err != nil {
		return nil, err
	}
	if samples < 1 {
		return nil, fmt.Errorf("样本数必须为正")
	}
	if err := prepareCoupled(surfaces, pointing); err != nil {
		return nil, err
	}
	out := make([]SampleTemperature, samples)
	for i := 0; i < samples; i++ {
		sample, err := networkAt(surfaces, est, environment.PsiAt(i, samples), solar, albedo, earthIR, busLoad, pointing, arrayBody, bodyRadiator, arrayRadiator)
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

func finiteConductance(arrayBody, bodyRadiator float64) error {
	if !umath.Finite(arrayBody) || arrayBody < 0 || !umath.Finite(bodyRadiator) || bodyRadiator < 0 {
		return fmt.Errorf("已发表导热必须是有限的非负数")
	}
	return nil
}

func track(minK, maxK, value float64) (float64, float64) {
	if value < minK {
		minK = value
	}
	if value > maxK {
		maxK = value
	}
	return minK, maxK
}

func networkAt(surfaces []geometry.Surface, est environment.Estimate, psi, solar, albedo, earthIR, busLoad float64, pointing string, arrayBody, bodyRadiator, arrayRadiator float64) (coupledSample, error) {
	bodyCombined, arrayQ, err := heatAt(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing)
	if err != nil {
		return coupledSample{}, err
	}
	bodyOnly, radQ, err := heatSplit(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing)
	if err != nil {
		return coupledSample{}, err
	}
	if math.Abs((bodyOnly+radQ)-bodyCombined) > 1e-9 {
		return coupledSample{}, fmt.Errorf("散热面拆分后的本体热流与合并热流不一致")
	}
	arrayEps := emittingArea(surfaces, true)
	bodyEps := emittingAreaRole(surfaces, geometry.RoleBody)
	radEps := emittingAreaRole(surfaces, geometry.RoleRadiator)
	if arrayBody == 0 && bodyRadiator == 0 {
		return decoupledBody(arrayEps, bodyEps, radEps, arrayQ, bodyOnly, radQ, arrayRadiator), nil
	}
	ta, tb, tr, ok := networkTemperatures(arrayEps, bodyEps, radEps, arrayQ, bodyOnly, radQ, arrayBody, bodyRadiator, arrayRadiator)
	if !ok {
		return coupledSample{radiator: true}, nil
	}
	return coupledSample{arrayK: ta, bodyK: tb, radK: tr, arrayOK: true, bodyOK: true, radOK: true, radiator: true}, nil
}

// decoupledBody 只在帆板到散热面这一条导体为正、另外两条为 0 时使用。
// 本体节点不再含散热面，并且不与另外两个节点交换热量。
func decoupledBody(epsArray, epsBody, epsRad, qArray, qBody, qRad, arrayRadiator float64) coupledSample {
	out := coupledSample{radiator: true}
	if ta, tr, ok := coupledTemperatures(epsArray, epsRad, qArray, qRad, arrayRadiator); ok {
		out.arrayK, out.radK = ta, tr
		out.arrayOK, out.radOK = true, true
	}
	if epsBody > 0 && qBody > 0 {
		tb := math.Pow(qBody/(stefanBoltzmann*epsBody), 0.25)
		if umath.Finite(tb) && tb > 0 {
			out.bodyK = tb
			out.bodyOK = true
		}
	}
	return out
}

// networkTemperatures 解三个已授权节点。
// σ εA_a T_a^4 + G_ab (T_a - T_b) + G_ar (T_a - T_r) = Q_a
// σ εA_b T_b^4 + G_ab (T_b - T_a) + G_br (T_b - T_r) = Q_b
// σ εA_r T_r^4 + G_ar (T_r - T_a) + G_br (T_r - T_b) = Q_r
// 三条相加后三条导热都抵消。G_ar 必须为正。
func networkTemperatures(epsArray, epsBody, epsRad, qArray, qBody, qRad, arrayBody, bodyRadiator, arrayRadiator float64) (float64, float64, float64, bool) {
	if epsArray <= 0 || epsBody <= 0 || epsRad <= 0 || arrayRadiator <= 0 || arrayBody < 0 || bodyRadiator < 0 {
		return 0, 0, 0, false
	}
	qTot := qArray + qBody + qRad
	if !umath.Finite(qTot) || qTot <= 0 {
		return 0, 0, 0, false
	}
	start := math.Pow(qTot/(stefanBoltzmann*(epsArray+epsBody+epsRad)), 0.25)
	if !umath.Finite(start) || start <= 0 {
		return 0, 0, 0, false
	}
	ta, tb, tr := start, start, start
	for step := 0; step < 40; step++ {
		fa := stefanBoltzmann*epsArray*math.Pow(ta, 4) + arrayBody*(ta-tb) + arrayRadiator*(ta-tr) - qArray
		fb := stefanBoltzmann*epsBody*math.Pow(tb, 4) + arrayBody*(tb-ta) + bodyRadiator*(tb-tr) - qBody
		fr := stefanBoltzmann*epsRad*math.Pow(tr, 4) + arrayRadiator*(tr-ta) + bodyRadiator*(tr-tb) - qRad
		var jac [3][3]float64
		jac[0][0] = 4*stefanBoltzmann*epsArray*math.Pow(ta, 3) + arrayBody + arrayRadiator
		jac[0][1] = -arrayBody
		jac[0][2] = -arrayRadiator
		jac[1][0] = -arrayBody
		jac[1][1] = 4*stefanBoltzmann*epsBody*math.Pow(tb, 3) + arrayBody + bodyRadiator
		jac[1][2] = -bodyRadiator
		jac[2][0] = -arrayRadiator
		jac[2][1] = -bodyRadiator
		jac[2][2] = 4*stefanBoltzmann*epsRad*math.Pow(tr, 3) + arrayRadiator + bodyRadiator
		dta, dtb, dtr, ok := solveLinear3(jac, [3]float64{-fa, -fb, -fr})
		if !ok {
			return 0, 0, 0, false
		}
		ta += dta
		tb += dtb
		tr += dtr
		if !umath.Finite(ta) || !umath.Finite(tb) || !umath.Finite(tr) || ta <= 0 || tb <= 0 || tr <= 0 {
			return 0, 0, 0, false
		}
		if math.Abs(dta) < 1e-12 && math.Abs(dtb) < 1e-12 && math.Abs(dtr) < 1e-12 {
			return ta, tb, tr, true
		}
	}
	return 0, 0, 0, false
}
