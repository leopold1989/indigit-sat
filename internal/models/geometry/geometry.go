// Package geometry 从冻结方案生成表面和网格。
//
// 权威几何是方案里的尺寸、法向、面积和光学热属性。
// 本包的网格只服务导出，不反过来当输入。
package geometry

import (
	"fmt"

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

// Surfaces 读取估算用表面。方案应先通过 core.Validate。
// 发表估算只需要表面，不构造显示网格。帆板和散热面仍检查能否由法向建立切向。
func Surfaces(s core.Scheme) ([]Surface, error) {
	body, err := bodySurfaces(s.Body)
	if err != nil {
		return nil, err
	}
	surfaces := make([]Surface, 0, len(body)+len(s.SolarArrays)+len(s.Radiators))
	surfaces = append(surfaces, body...)
	for i, array := range s.SolarArrays {
		surface, err := panelSurface(array.Name, RoleSolarArray, array.WidthM, array.HeightM, array.NormalBody, array.SolarAbsorptance, array.IREmissivity)
		if err != nil {
			return nil, fmt.Errorf("solar_arrays[%d]: %w", i, err)
		}
		applyArraySurface(&surface, s, array)
		surfaces = append(surfaces, surface)
	}
	for i, rad := range s.Radiators {
		surface, err := panelSurface(rad.Name, RoleRadiator, rad.WidthM, rad.HeightM, rad.NormalBody, rad.SolarAbsorptance, rad.IREmissivity)
		if err != nil {
			return nil, fmt.Errorf("radiators[%d]: %w", i, err)
		}
		surfaces = append(surfaces, surface)
	}
	return surfaces, nil
}

// Build 读取本体、帆板和散热面。方案应先通过 core.Validate。
func Build(s core.Scheme) (Model, error) {
	var model Model
	body, surfaces, err := bodyMesh(s.Body)
	if err != nil {
		return Model{}, err
	}
	model.Meshes = append(model.Meshes, body)
	model.Surfaces = append(model.Surfaces, surfaces...)
	for i, array := range s.SolarArrays {
		mesh, surface, err := panelMesh(array.Name, RoleSolarArray, array.WidthM, array.HeightM, array.ThicknessM, array.NormalBody, array.CenterBodyM, array.SolarAbsorptance, array.IREmissivity)
		if err != nil {
			return Model{}, fmt.Errorf("solar_arrays[%d]: %w", i, err)
		}
		mesh.CellEfficiency = array.CellEfficiency
		mesh.PackingFactor = array.PackingFactor
		mesh.SubstrateSolarAbsorptance = array.SubstrateSolarAbsorptance
		applyArraySurface(&surface, s, array)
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
