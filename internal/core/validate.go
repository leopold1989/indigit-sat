package core

import (
	"math"
	"strings"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// InputError 是入口拒绝。调用方不应再写出网格或差值。
type InputError struct {
	Path   string
	Reason string
}

func (e *InputError) Error() string {
	return e.Path + ": " + e.Reason
}

func reject(path, reason string) error {
	return &InputError{Path: path, Reason: reason}
}

// Validate 检查单位、来源和本切片允许的取值。
// 通过只表示输入完整，不表示模型已核对。
func Validate(s Scheme) error {
	if s.Schema != SchemaV0 {
		return reject("schema", "必须是 "+SchemaV0)
	}
	if err := requireToken("id", s.ID); err != nil {
		return err
	}
	if strings.TrimSpace(s.Name) == "" {
		return reject("name", "不能为空")
	}
	if strings.TrimSpace(s.Note) == "" {
		return reject("note", "不能为空")
	}
	if s.ScientificStatus != ScientificStatusUnverified {
		return reject("scientific_status", "本切片只接受 unverified")
	}
	if s.OutputMarking != OutputMarkingSimulated {
		return reject("output_marking", "计算输出的标记必须是 simulated")
	}
	if err := validateOrbit(s.Orbit); err != nil {
		return err
	}
	if err := validateLaunch(s.Launch); err != nil {
		return err
	}
	if err := validateAssumptions(s.Assumptions, len(s.Radiators)); err != nil {
		return err
	}
	if err := validateBody(s.Body); err != nil {
		return err
	}
	names := make([]string, 0, len(s.Body.Faces)+len(s.SolarArrays)+len(s.Radiators))
	for _, face := range s.Body.Faces {
		for _, existing := range names {
			if existing == face.Name {
				return reject("body.faces", "名称重复: "+face.Name)
			}
		}
		names = append(names, face.Name)
	}
	for i, array := range s.SolarArrays {
		path := indexPath("solar_arrays", i)
		if err := validatePanelLengths(path, array.LengthUnit, array.WidthM, array.HeightM, array.ThicknessM, array.NormalBody, array.CenterBodyM); err != nil {
			return err
		}
		if err := unitInterval(path+".solar_absorptance", array.SolarAbsorptance); err != nil {
			return err
		}
		if err := unitInterval(path+".ir_emissivity", array.IREmissivity); err != nil {
			return err
		}
		if err := unitInterval(path+".cell_efficiency", array.CellEfficiency); err != nil {
			return err
		}
		if err := efficiencyTemperatureCoeff(path+".efficiency_temperature_coeff_per_k", array.EfficiencyTemperatureCoeffPerK); err != nil {
			return err
		}
		if i > 0 && array.EfficiencyTemperatureCoeffPerK != s.SolarArrays[0].EfficiencyTemperatureCoeffPerK {
			return reject("solar_arrays.efficiency_temperature_coeff_per_k", "两翼必须相同")
		}
		if err := openUnitInterval(path+".packing_factor", array.PackingFactor); err != nil {
			return err
		}
		if err := openUnitInterval(path+".substrate_solar_absorptance", array.SubstrateSolarAbsorptance); err != nil {
			return err
		}
		if err := requireSource(path+".source", array.Source); err != nil {
			return err
		}
		if err := uniqueName(&names, path+".name", array.Name); err != nil {
			return err
		}
	}
	for i, rad := range s.Radiators {
		path := indexPath("radiators", i)
		if err := validatePanelLengths(path, rad.LengthUnit, rad.WidthM, rad.HeightM, rad.ThicknessM, rad.NormalBody, rad.CenterBodyM); err != nil {
			return err
		}
		if err := unitInterval(path+".solar_absorptance", rad.SolarAbsorptance); err != nil {
			return err
		}
		if err := openUnitInterval(path+".ir_emissivity", rad.IREmissivity); err != nil {
			return err
		}
		if err := requireSource(path+".source", rad.Source); err != nil {
			return err
		}
		if err := uniqueName(&names, path+".name", rad.Name); err != nil {
			return err
		}
	}
	return nil
}

func validateOrbit(o Orbit) error {
	if err := quantity("orbit.altitude_m", o.AltitudeM, "m"); err != nil {
		return err
	}
	if o.AltitudeM.Value <= 0 {
		return reject("orbit.altitude_m.value", "必须大于 0")
	}
	return validateNodalLocalTimeH(
		"orbit.nodal_local_time_h",
		o.NodalLocalTimeH,
		"第一切片只能是 ltan（升交点地方时 LTAN）。LTDN 不是方案输入，pending 不再接受",
	)
}

func validateLaunch(launch *LaunchConstraint) error {
	if launch == nil {
		return nil
	}
	if strings.TrimSpace(launch.Note) == "" {
		return reject("launch.note", "不能为空")
	}
	if err := quantity("launch.mass_kg", launch.MassKg, "kg"); err != nil {
		return err
	}
	if launch.MassKg.Value <= 0 {
		return reject("launch.mass_kg.value", "必须大于 0")
	}
	env := launch.EnvelopeM
	if env.Unit != "m" {
		return reject("launch.envelope_m.unit", "必须是 m")
	}
	if err := requireSource("launch.envelope_m.source", env.Source); err != nil {
		return err
	}
	if strings.TrimSpace(env.Note) == "" {
		return reject("launch.envelope_m.note", "不能为空")
	}
	if !umath.Finite(env.X) || !umath.Finite(env.Y) || !umath.Finite(env.Z) || env.X <= 0 || env.Y <= 0 || env.Z <= 0 {
		return reject("launch.envelope_m", "三条边必须是大于 0 的有限长度")
	}
	inj := launch.Injection
	if strings.TrimSpace(inj.Note) == "" {
		return reject("launch.injection.note", "不能为空")
	}
	if err := quantity("launch.injection.altitude_m", inj.AltitudeM, "m"); err != nil {
		return err
	}
	if inj.AltitudeM.Value <= 0 {
		return reject("launch.injection.altitude_m.value", "必须大于 0")
	}
	return validateNodalLocalTimeH(
		"launch.injection.nodal_local_time_h",
		inj.NodalLocalTimeH,
		"第一切片只能是 ltan（升交点地方时 LTAN）。LTDN 不是入轨约束输入",
	)
}

func validateBody(b Body) error {
	if b.SizeM.Unit != "m" {
		return reject("body.size_m.unit", "必须是 m")
	}
	if err := requireSource("body.size_m.source", b.SizeM.Source); err != nil {
		return err
	}
	if !umath.Finite(b.SizeM.X) || !umath.Finite(b.SizeM.Y) || !umath.Finite(b.SizeM.Z) || b.SizeM.X <= 0 || b.SizeM.Y <= 0 || b.SizeM.Z <= 0 {
		return reject("body.size_m", "x、y、z 必须是大于 0 的有限数，单位 m")
	}
	if len(b.Faces) != len(faceOrder) {
		return reject("body.faces", "必须正好有 +X -X +Y -Y +Z -Z 六个面")
	}
	for i, face := range b.Faces {
		path := indexPath("body.faces", i)
		ok := false
		for _, name := range faceOrder {
			if face.Name == name {
				ok = true
				break
			}
		}
		if !ok {
			return reject(path+".name", "面名必须是 +X、-X、+Y、-Y、+Z 或 -Z")
		}
		for j := 0; j < i; j++ {
			if b.Faces[j].Name == face.Name {
				return reject(path+".name", "面名重复")
			}
		}
		if err := unitInterval(path+".solar_absorptance", face.SolarAbsorptance); err != nil {
			return err
		}
		if err := unitInterval(path+".ir_emissivity", face.IREmissivity); err != nil {
			return err
		}
		if face.ThermalRole != ThermalExposed && face.ThermalRole != ThermalOccluded {
			return reject(path+".thermal_role", "必须是 exposed 或 occluded")
		}
		if err := requireSource(path+".source", face.Source); err != nil {
			return err
		}
	}
	return nil
}

func validatePanelLengths(path, unit string, width, height, thickness float64, normal, center [3]float64) error {
	if unit != "m" {
		return reject(path+".length_unit", "必须是 m")
	}
	if !positiveFinite(width) || !positiveFinite(height) || !positiveFinite(thickness) {
		return reject(path, "宽、高、厚必须是大于 0 的有限数，单位 m")
	}
	n := umath.Vec3{X: normal[0], Y: normal[1], Z: normal[2]}
	if !n.Finite() {
		return reject(path+".normal_body", "法向必须是有限数")
	}
	length := n.Len()
	if math.Abs(length-1) > 1e-6 {
		return reject(path+".normal_body", "法向必须已经是单位向量，本切片不另行归一化")
	}
	c := umath.Vec3{X: center[0], Y: center[1], Z: center[2]}
	if !c.Finite() {
		return reject(path+".center_body_m", "中心坐标必须是有限数，单位 m")
	}
	return nil
}
