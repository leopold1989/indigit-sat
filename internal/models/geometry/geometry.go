// Package geometry 从冻结方案生成表面和网格。
//
// 权威几何是方案里的尺寸、法向、面积和光学热属性。
// 本包的网格只服务导出，不反过来当输入。
package geometry

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

const (
	RoleBody       = "body"
	RoleSolarArray = "solar_array"
	RoleRadiator   = "radiator"
)

// Surface 是估算用的单面。面积来自参数，不来自三角形求和。
type Surface struct {
	Name                           string
	Role                           string
	Area                           float64
	Normal                         umath.Vec3
	SolarAbsorptance               float64
	IREmissivity                   float64
	ThermalRole                    string
	CellEfficiency                 float64
	EfficiencyTemperatureCoeffPerK float64
	IamB0                          float64
	LineLossFraction               float64
	EOLDegradation                 float64
	DesignMarginFraction           float64
	PackingFactor                  float64
	SubstrateSolarAbsorptance      float64
	GeneratesPower                 bool
}

// FaceRecord 保留本体每个面的参数，供导出元数据使用。
type FaceRecord struct {
	Name             string
	Area             float64
	Normal           umath.Vec3
	SolarAbsorptance float64
	IREmissivity     float64
	ThermalRole      string
}

// Mesh 使用本体坐标，单位 m。显示坐标的轴变换留在 glTF 适配层。
type Mesh struct {
	Name                      string
	Role                      string
	Positions                 []umath.Vec3
	Normals                   []umath.Vec3
	Indices                   []uint32
	Area                      float64
	Normal                    umath.Vec3
	SolarAbsorptance          float64
	IREmissivity              float64
	CellEfficiency            float64
	PackingFactor             float64
	SubstrateSolarAbsorptance float64
	ThermalRole               string
	Faces                     []FaceRecord
}

// Model 是一份方案的表面和网格。两者都从同一套参数来。
type Model struct {
	Surfaces []Surface
	Meshes   []Mesh
}

var faceOrder = []string{"+X", "-X", "+Y", "-Y", "+Z", "-Z"}

// Build 读取本体、帆板和散热面。方案应先通过 core.Validate。
func Build(s core.Scheme) (Model, error) {
	faces := map[string]core.BodyFace{}
	for _, face := range s.Body.Faces {
		faces[face.Name] = face
	}
	var model Model
	body, bodySurfaces, err := bodyMesh(s.Body, faces)
	if err != nil {
		return Model{}, err
	}
	model.Meshes = append(model.Meshes, body)
	model.Surfaces = append(model.Surfaces, bodySurfaces...)
	for i, array := range s.SolarArrays {
		mesh, surface, err := panelMesh(array.Name, RoleSolarArray, array.WidthM, array.HeightM, array.ThicknessM, array.NormalBody, array.CenterBodyM, array.SolarAbsorptance, array.IREmissivity)
		if err != nil {
			return Model{}, fmt.Errorf("solar_arrays[%d]: %w", i, err)
		}
		mesh.CellEfficiency = array.CellEfficiency
		mesh.PackingFactor = array.PackingFactor
		mesh.SubstrateSolarAbsorptance = array.SubstrateSolarAbsorptance
		surface.CellEfficiency = array.CellEfficiency
		surface.EfficiencyTemperatureCoeffPerK = array.EfficiencyTemperatureCoeffPerK
		surface.IamB0 = s.Assumptions.IamB0
		surface.LineLossFraction = s.Assumptions.LineLossFraction
		surface.EOLDegradation = s.Assumptions.EOLDegradation
		surface.DesignMarginFraction = s.Assumptions.DesignMarginFraction
		surface.PackingFactor = array.PackingFactor
		surface.SubstrateSolarAbsorptance = array.SubstrateSolarAbsorptance
		surface.GeneratesPower = true
		model.Meshes = append(model.Meshes, mesh)
		model.Surfaces = append(model.Surfaces, surface)
	}
	for i, rad := range s.Radiators {
		mesh, surface, err := panelMesh(rad.Name, RoleRadiator, rad.WidthM, rad.HeightM, rad.ThicknessM, rad.NormalBody, rad.CenterBodyM, rad.SolarAbsorptance, rad.IREmissivity)
		if err != nil {
			return Model{}, fmt.Errorf("radiators[%d]: %w", i, err)
		}
		model.Meshes = append(model.Meshes, mesh)
		model.Surfaces = append(model.Surfaces, surface)
	}
	return model, nil
}

func bodyMesh(body core.Body, faces map[string]core.BodyFace) (Mesh, []Surface, error) {
	mesh := Mesh{
		Name: "body",
		Role: RoleBody,
	}
	var surfaces []Surface
	hx, hy, hz := body.SizeM.X/2, body.SizeM.Y/2, body.SizeM.Z/2
	box := orientedBox(umath.Vec3{}, umath.Vec3{X: 1}, umath.Vec3{Y: 1}, umath.Vec3{Z: 1}, hx, hy, hz)
	mesh.Positions = box.pos
	mesh.Normals = box.nrm
	mesh.Indices = box.idx
	for _, name := range faceOrder {
		face, ok := faces[name]
		if !ok {
			return Mesh{}, nil, fmt.Errorf("body.faces 缺少 %s", name)
		}
		normal, area := bodyFace(name, body.SizeM)
		mesh.Area += area
		mesh.Faces = append(mesh.Faces, FaceRecord{
			Name:             name,
			Area:             area,
			Normal:           normal,
			SolarAbsorptance: face.SolarAbsorptance,
			IREmissivity:     face.IREmissivity,
			ThermalRole:      face.ThermalRole,
		})
		surfaces = append(surfaces, Surface{
			Name:             name,
			Role:             RoleBody,
			Area:             area,
			Normal:           normal,
			SolarAbsorptance: face.SolarAbsorptance,
			IREmissivity:     face.IREmissivity,
			ThermalRole:      face.ThermalRole,
		})
	}
	return mesh, surfaces, nil
}

func bodyFace(name string, size core.SizeM) (umath.Vec3, float64) {
	switch name {
	case "+X":
		return umath.Vec3{X: 1}, size.Y * size.Z
	case "-X":
		return umath.Vec3{X: -1}, size.Y * size.Z
	case "+Y":
		return umath.Vec3{Y: 1}, size.X * size.Z
	case "-Y":
		return umath.Vec3{Y: -1}, size.X * size.Z
	case "+Z":
		return umath.Vec3{Z: 1}, size.X * size.Y
	default:
		return umath.Vec3{Z: -1}, size.X * size.Y
	}
}

func panelMesh(name, role string, width, height, thickness float64, normal, center [3]float64, absorptance, emissivity float64) (Mesh, Surface, error) {
	n := umath.Vec3{X: normal[0], Y: normal[1], Z: normal[2]}
	u, v, err := panelAxes(n)
	if err != nil {
		return Mesh{}, Surface{}, err
	}
	c := umath.Vec3{X: center[0], Y: center[1], Z: center[2]}
	box := orientedBox(c, u, v, n, width/2, height/2, thickness/2)
	area := width * height
	mesh := Mesh{
		Name:             name,
		Role:             role,
		Positions:        box.pos,
		Normals:          box.nrm,
		Indices:          box.idx,
		Area:             area,
		Normal:           n,
		SolarAbsorptance: absorptance,
		IREmissivity:     emissivity,
	}
	surface := Surface{
		Name:             name,
		Role:             role,
		Area:             area,
		Normal:           n,
		SolarAbsorptance: absorptance,
		IREmissivity:     emissivity,
		ThermalRole:      core.ThermalExposed,
	}
	return mesh, surface, nil
}

func panelAxes(normal umath.Vec3) (umath.Vec3, umath.Vec3, error) {
	ref := umath.Vec3{Z: 1}
	if math.Abs(normal.Dot(ref)) > 0.9 {
		ref = umath.Vec3{X: 1}
	}
	u, ok := ref.Cross(normal).Normalize()
	if !ok {
		return umath.Vec3{}, umath.Vec3{}, fmt.Errorf("无法由法向建立切向")
	}
	v := normal.Cross(u)
	return u, v, nil
}

type builtBox struct {
	pos []umath.Vec3
	nrm []umath.Vec3
	idx []uint32
}

func orientedBox(center, ax, ay, az umath.Vec3, hx, hy, hz float64) builtBox {
	type corner struct{ x, y, z float64 }
	type face struct {
		n umath.Vec3
		c [4]corner
	}
	faces := []face{
		{ax, [4]corner{{1, -1, -1}, {1, 1, -1}, {1, 1, 1}, {1, -1, 1}}},
		{ax.Scale(-1), [4]corner{{-1, -1, -1}, {-1, -1, 1}, {-1, 1, 1}, {-1, 1, -1}}},
		{ay, [4]corner{{-1, 1, -1}, {-1, 1, 1}, {1, 1, 1}, {1, 1, -1}}},
		{ay.Scale(-1), [4]corner{{-1, -1, -1}, {1, -1, -1}, {1, -1, 1}, {-1, -1, 1}}},
		{az, [4]corner{{-1, -1, 1}, {1, -1, 1}, {1, 1, 1}, {-1, 1, 1}}},
		{az.Scale(-1), [4]corner{{-1, -1, -1}, {-1, 1, -1}, {1, 1, -1}, {1, -1, -1}}},
	}
	var out builtBox
	for _, face := range faces {
		base := uint32(len(out.pos))
		for _, c := range face.c {
			p := center.Add(ax.Scale(c.x * hx)).Add(ay.Scale(c.y * hy)).Add(az.Scale(c.z * hz))
			out.pos = append(out.pos, p)
			out.nrm = append(out.nrm, face.n)
		}
		out.idx = append(out.idx, base, base+1, base+2, base, base+2, base+3)
	}
	return out
}
