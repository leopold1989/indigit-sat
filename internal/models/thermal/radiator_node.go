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

// steadyRadiatorNode 把散热面从本体节点拆出来。
// 本体节点只拥有暴露本体面，并继续接收合成后的 bus_load_w。
// 散热节点拥有全部散热面。两者用 Q = G (T_body - T_radiator) 耦合，G 的单位是 W/K。
// 没有视角系数，也没有辐射导体。帆板热流不在这里求解。
// 包络是各样本温度的最低和最高，不是先取热流极值再做一次平衡。
// 一个样本的两节点吸收之和不是正数，或任一侧没有发射面积，或迭代没有得到正的有限温度时，该样本不进入包络，也不写成 0 K。
func steadyRadiatorNode(surfaces []geometry.Surface, est environment.Estimate, solar, albedo, earthIR, busLoad float64, samples int, pointing string, conductance float64) (Nodes, error) {
	if samples < 1 {
		return Nodes{}, fmt.Errorf("样本数必须为正")
	}
	if _, err := arraypoint.IncidenceNormal(pointing, true, umath.Vec3{Y: 1}, environment.SunDirection(0, 0)); err != nil {
		return Nodes{}, err
	}
	if _, err := power.SharedIamB0(surfaces); err != nil {
		return Nodes{}, err
	}
	if _, err := power.SharedEOLDegradation(surfaces); err != nil {
		return Nodes{}, err
	}
	bodyEps := emittingAreaRole(surfaces, geometry.RoleBody)
	radEps := emittingAreaRole(surfaces, geometry.RoleRadiator)
	out := Nodes{RadiatorNode: true}
	minBody := math.Inf(1)
	maxBody := math.Inf(-1)
	minRad := math.Inf(1)
	maxRad := math.Inf(-1)
	bodyCount := 0
	radCount := 0
	for i := 0; i < samples; i++ {
		psi := environment.PsiAt(i, samples)
		bodyQ, radQ, err := heatSplit(surfaces, est, psi, solar, albedo, earthIR, busLoad, pointing)
		if err != nil {
			return Nodes{}, err
		}
		bodyT, radT, ok := coupledTemperatures(bodyEps, radEps, bodyQ, radQ, conductance)
		if !ok {
			continue
		}
		if bodyT < minBody {
			minBody = bodyT
		}
		if bodyT > maxBody {
			maxBody = bodyT
		}
		if radT < minRad {
			minRad = radT
		}
		if radT > maxRad {
			maxRad = radT
		}
		bodyCount++
		radCount++
	}
	if bodyCount > 0 && umath.Finite(minBody) && umath.Finite(maxBody) {
		out.Body.LowK = minBody
		out.Body.HighK = maxBody
		out.Body.LowPresent = true
		out.Body.HighPresent = true
	}
	if radCount > 0 && umath.Finite(minRad) && umath.Finite(maxRad) {
		out.Radiator.LowK = minRad
		out.Radiator.HighK = maxRad
		out.Radiator.LowPresent = true
		out.Radiator.HighPresent = true
	}
	return out, nil
}

// coupledTemperatures 解两个节点的稳态。
// σ εA_b T_b^4 + G (T_b - T_r) = Q_b
// σ εA_r T_r^4 + G (T_r - T_b) = Q_r
// 相加后导热抵消，发出的热等于两节点吸收之和。
func coupledTemperatures(epsBody, epsRad, qBody, qRad, conductance float64) (float64, float64, bool) {
	if epsBody <= 0 || epsRad <= 0 || conductance <= 0 {
		return 0, 0, false
	}
	qTot := qBody + qRad
	if !umath.Finite(qTot) || qTot <= 0 {
		return 0, 0, false
	}
	start := math.Pow(qTot/(stefanBoltzmann*(epsBody+epsRad)), 0.25)
	if !umath.Finite(start) || start <= 0 {
		return 0, 0, false
	}
	tb := start
	tr := start
	for step := 0; step < 40; step++ {
		fb := stefanBoltzmann*epsBody*math.Pow(tb, 4) + conductance*(tb-tr) - qBody
		fr := stefanBoltzmann*epsRad*math.Pow(tr, 4) + conductance*(tr-tb) - qRad
		jbb := 4*stefanBoltzmann*epsBody*math.Pow(tb, 3) + conductance
		jbr := -conductance
		jrb := -conductance
		jrr := 4*stefanBoltzmann*epsRad*math.Pow(tr, 3) + conductance
		det := jbb*jrr - jbr*jrb
		if !umath.Finite(det) || det == 0 || !umath.Finite(fb) || !umath.Finite(fr) {
			return 0, 0, false
		}
		dtb := (-fb*jrr + jbr*fr) / det
		dtr := (-jbb*fr + fb*jrb) / det
		tb += dtb
		tr += dtr
		if !umath.Finite(tb) || !umath.Finite(tr) || tb <= 0 || tr <= 0 {
			return 0, 0, false
		}
		if math.Abs(dtb) < 1e-12 && math.Abs(dtr) < 1e-12 {
			return tb, tr, true
		}
	}
	return 0, 0, false
}

func emittingAreaRole(surfaces []geometry.Surface, role string) float64 {
	epsA := 0.0
	for _, surface := range surfaces {
		if !emitsInfrared(surface) || surface.Role != role {
			continue
		}
		epsA += surface.Area * surface.IREmissivity
	}
	return epsA
}

// heatSplit 与 heatAt 使用同一套吸收，只把散热面从本体热流里分开。
// 合成后的 bus_load_w 仍只加在本体上。遮挡本体面仍跳过。
func heatSplit(surfaces []geometry.Surface, est environment.Estimate, psi, solar, albedo, earthIR, busLoad float64, pointing string) (float64, float64, error) {
	if _, err := power.SharedIamB0(surfaces); err != nil {
		return 0, 0, err
	}
	if _, err := power.SharedEOLDegradation(surfaces); err != nil {
		return 0, 0, err
	}
	sun := environment.SunDirection(est.BetaRad, psi)
	eclipse := environment.InEclipse(psi, est.EclipseHalfAngleRad)
	bodyQ := busLoad
	radQ := 0.0
	for _, surface := range surfaces {
		if surface.Role == geometry.RoleBody && surface.ThermalRole == core.ThermalOccluded {
			continue
		}
		normal, err := arraypoint.IncidenceNormal(pointing, surface.GeneratesPower, surface.Normal, sun)
		if err != nil {
			return 0, 0, err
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
				eta, err := power.EffectiveCellEfficiency(surface.CellEfficiency, surface.EOLDegradation)
				if err != nil {
					return 0, 0, err
				}
				cell := surface.SolarAbsorptance * (1 - eta) * surface.PackingFactor
				substrate := surface.SubstrateSolarAbsorptance * (1 - surface.PackingFactor)
				beam := cos
				if cos > 0 && surface.IamB0 != 0 {
					scale, err := power.IncidenceScale(cos, surface.IamB0)
					if err != nil {
						return 0, 0, err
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
		case geometry.RoleBody:
			bodyQ += absorbed
		case geometry.RoleRadiator:
			radQ += absorbed
		default:
			return 0, 0, fmt.Errorf("表面 %s 的角色不能进入热节点", surface.Name)
		}
	}
	return bodyQ, radQ, nil
}
