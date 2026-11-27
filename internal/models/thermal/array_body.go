package thermal

import (
	"fmt"
	"math"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/power"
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

type coupledSample struct {
	arrayK   float64
	bodyK    float64
	radK     float64
	arrayOK  bool
	bodyOK   bool
	radOK    bool
	radiator bool
}

func prepareCoupled(surfaces []geometry.Surface, pointing string) error {
	if _, err := arraypoint.IncidenceNormal(pointing, true, umath.Vec3{Y: 1}, environment.SunDirection(0, 0)); err != nil {
		return err
	}
	if _, err := power.SharedIamB0(surfaces); err != nil {
		return err
	}
	if _, err := power.SharedEOLDegradation(surfaces); err != nil {
		return err
	}
	return nil
}

func steadyCoupled(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string, arrayBody, bodyRadiator float64) (Nodes, error) {
	if samples < 1 {
		return Nodes{}, fmt.Errorf("样本数必须为正")
	}
	if err := prepareCoupled(surfaces, pointing); err != nil {
		return Nodes{}, err
	}
	out := Nodes{RadiatorNode: bodyRadiator > 0}
	minBody := math.Inf(1)
	maxBody := math.Inf(-1)
	minArray := math.Inf(1)
	maxArray := math.Inf(-1)
	minRad := math.Inf(1)
	maxRad := math.Inf(-1)
	bodyCount := 0
	arrayCount := 0
	radCount := 0
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		sample, err := coupledAt(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing, arrayBody, bodyRadiator)
		if err != nil {
			return Nodes{}, err
		}
		if sample.bodyOK {
			if sample.bodyK < minBody {
				minBody = sample.bodyK
			}
			if sample.bodyK > maxBody {
				maxBody = sample.bodyK
			}
			bodyCount++
		}
		if sample.arrayOK {
			if sample.arrayK < minArray {
				minArray = sample.arrayK
			}
			if sample.arrayK > maxArray {
				maxArray = sample.arrayK
			}
			arrayCount++
		}
		if sample.radOK {
			if sample.radK < minRad {
				minRad = sample.radK
			}
			if sample.radK > maxRad {
				maxRad = sample.radK
			}
			radCount++
		}
	}
	if bodyCount > 0 && umath.Finite(minBody) && umath.Finite(maxBody) {
		out.Body.LowK = minBody
		out.Body.HighK = maxBody
		out.Body.LowPresent = true
		out.Body.HighPresent = true
	}
	if arrayCount > 0 && umath.Finite(minArray) && umath.Finite(maxArray) {
		out.Array.LowK = minArray
		out.Array.HighK = maxArray
		out.Array.LowPresent = true
		out.Array.HighPresent = true
	}
	if radCount > 0 && umath.Finite(minRad) && umath.Finite(maxRad) {
		out.Radiator.LowK = minRad
		out.Radiator.HighK = maxRad
		out.Radiator.LowPresent = true
		out.Radiator.HighPresent = true
	}
	return out, nil
}

// coupledAt 解一个 ψ。常效率残差，不读取效率温度系数。
// bodyRadiator 为 0 时散热面的吸收和 εA 留在本体节点。
func coupledAt(surfaces []geometry.Surface, est environment.Estimate, psi, solar, albedo, earthIR, busLoad float64, pointing string, arrayBody, bodyRadiator float64) (coupledSample, error) {
	arrayEps := emittingArea(surfaces, true)
	if bodyRadiator == 0 {
		bodyQ, arrayQ, err := heatAt(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing)
		if err != nil {
			return coupledSample{}, err
		}
		bodyEps := emittingArea(surfaces, false)
		ta, tb, ok := coupledTemperatures(arrayEps, bodyEps, arrayQ, bodyQ, arrayBody)
		if !ok {
			return coupledSample{}, nil
		}
		return coupledSample{arrayK: ta, bodyK: tb, arrayOK: true, bodyOK: true}, nil
	}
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
	bodyEps := emittingAreaRole(surfaces, geometry.RoleBody)
	radEps := emittingAreaRole(surfaces, geometry.RoleRadiator)
	ta, tb, tr, ok := threeTemperatures(arrayEps, bodyEps, radEps, arrayQ, bodyOnly, radQ, arrayBody, bodyRadiator)
	if !ok {
		return coupledSample{radiator: true}, nil
	}
	return coupledSample{arrayK: ta, bodyK: tb, radK: tr, arrayOK: true, bodyOK: true, radOK: true, radiator: true}, nil
}

// threeTemperatures 解三个节点的稳态。
// σ εA_a T_a^4 + G_ab (T_a - T_b) = Q_a
// σ εA_b T_b^4 + G_ab (T_b - T_a) + G_br (T_b - T_r) = Q_b
// σ εA_r T_r^4 + G_br (T_r - T_b) = Q_r
// 三条相加后两条导热都抵消。
func threeTemperatures(epsArray, epsBody, epsRad, qArray, qBody, qRad, arrayBody, bodyRadiator float64) (float64, float64, float64, bool) {
	if epsArray <= 0 || epsBody <= 0 || epsRad <= 0 || arrayBody <= 0 || bodyRadiator <= 0 {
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
	ta := start
	tb := start
	tr := start
	for step := 0; step < 40; step++ {
		fa := stefanBoltzmann*epsArray*math.Pow(ta, 4) + arrayBody*(ta-tb) - qArray
		fb := stefanBoltzmann*epsBody*math.Pow(tb, 4) + arrayBody*(tb-ta) + bodyRadiator*(tb-tr) - qBody
		fr := stefanBoltzmann*epsRad*math.Pow(tr, 4) + bodyRadiator*(tr-tb) - qRad
		var jac [3][3]float64
		jac[0][0] = 4*stefanBoltzmann*epsArray*math.Pow(ta, 3) + arrayBody
		jac[0][1] = -arrayBody
		jac[1][0] = -arrayBody
		jac[1][1] = 4*stefanBoltzmann*epsBody*math.Pow(tb, 3) + arrayBody + bodyRadiator
		jac[1][2] = -bodyRadiator
		jac[2][1] = -bodyRadiator
		jac[2][2] = 4*stefanBoltzmann*epsRad*math.Pow(tr, 3) + bodyRadiator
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

func solveLinear3(jac [3][3]float64, rhs [3]float64) (float64, float64, float64, bool) {
	var a [3][4]float64
	for i := 0; i < 3; i++ {
		for k := 0; k < 3; k++ {
			a[i][k] = jac[i][k]
		}
		a[i][3] = rhs[i]
	}
	for col := 0; col < 3; col++ {
		pivot := col
		best := math.Abs(a[col][col])
		for row := col + 1; row < 3; row++ {
			if math.Abs(a[row][col]) > best {
				best = math.Abs(a[row][col])
				pivot = row
			}
		}
		if best == 0 || !umath.Finite(best) {
			return 0, 0, 0, false
		}
		if pivot != col {
			a[col], a[pivot] = a[pivot], a[col]
		}
		div := a[col][col]
		for k := col; k < 4; k++ {
			a[col][k] /= div
		}
		for row := 0; row < 3; row++ {
			if row == col {
				continue
			}
			factor := a[row][col]
			for k := col; k < 4; k++ {
				a[row][k] -= factor * a[col][k]
			}
		}
	}
	if !umath.Finite(a[0][3]) || !umath.Finite(a[1][3]) || !umath.Finite(a[2][3]) {
		return 0, 0, 0, false
	}
	return a[0][3], a[1][3], a[2][3], true
}
