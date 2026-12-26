package thermal

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/power"
)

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
