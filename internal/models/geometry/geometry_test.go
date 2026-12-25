package geometry

import (
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestSurfacesMatchBuild(t *testing.T) {
	scheme := boxScheme()
	model, err := Build(scheme)
	if err != nil {
		t.Fatal(err)
	}
	surfaces, err := Surfaces(scheme)
	if err != nil {
		t.Fatal(err)
	}
	if len(surfaces) != len(model.Surfaces) {
		t.Fatalf("表面数 %d，Build 为 %d", len(surfaces), len(model.Surfaces))
	}
	for i := range surfaces {
		if surfaces[i] != model.Surfaces[i] {
			t.Fatalf("表面 %d 与 Build 不一致: %+v %+v", i, surfaces[i], model.Surfaces[i])
		}
	}
}

func TestParametricAreaIsNotMeshArea(t *testing.T) {
	model, err := Build(boxScheme())
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(model.Meshes[0].Area-52) > 1e-12 {
		t.Fatalf("本体面积 = %g，想要 52", model.Meshes[0].Area)
	}
	if math.Abs(model.Meshes[1].Area-10) > 1e-12 {
		t.Fatalf("帆板参数面积 = %g，想要宽乘高 10", model.Meshes[1].Area)
	}
	meshArea := 0.0
	for i := 0; i < len(model.Meshes[1].Indices); i += 3 {
		a := model.Meshes[1].Positions[model.Meshes[1].Indices[i]]
		b := model.Meshes[1].Positions[model.Meshes[1].Indices[i+1]]
		c := model.Meshes[1].Positions[model.Meshes[1].Indices[i+2]]
		meshArea += b.Add(a.Scale(-1)).Cross(c.Add(a.Scale(-1))).Len() / 2
	}
	if math.Abs(meshArea-10) < 1e-6 {
		t.Fatal("带厚度的网格表面积不应等于单面参数面积")
	}
}

func TestWindingFacesOutward(t *testing.T) {
	model, err := Build(boxScheme())
	if err != nil {
		t.Fatal(err)
	}
	for _, mesh := range model.Meshes {
		if len(mesh.Positions) != len(mesh.Normals) {
			t.Fatalf("%s 顶点与法向数量不同", mesh.Name)
		}
		for i := 0; i < len(mesh.Indices); i += 3 {
			a := mesh.Positions[mesh.Indices[i]]
			b := mesh.Positions[mesh.Indices[i+1]]
			c := mesh.Positions[mesh.Indices[i+2]]
			got := b.Add(a.Scale(-1)).Cross(c.Add(a.Scale(-1)))
			if got.Dot(mesh.Normals[mesh.Indices[i]]) <= 0 {
				t.Fatalf("%s 的三角形 %d 朝内", mesh.Name, i/3)
			}
		}
	}
}

func TestArrayExtentsFollowNormal(t *testing.T) {
	model, err := Build(boxScheme())
	if err != nil {
		t.Fatal(err)
	}
	wing := model.Meshes[1]
	minX, maxX := span(wing.Positions, 0)
	minY, maxY := span(wing.Positions, 1)
	minZ, maxZ := span(wing.Positions, 2)
	if math.Abs((maxX-minX)-2) > 1e-12 || math.Abs((maxZ-minZ)-5) > 1e-12 {
		t.Fatalf("帆板切向范围 x=%g z=%g", maxX-minX, maxZ-minZ)
	}
	if math.Abs((maxY-minY)-0.1) > 1e-12 {
		t.Fatalf("厚度应沿法向，得到 %g", maxY-minY)
	}
}

func span(vs []umath.Vec3, axis int) (float64, float64) {
	min, max := math.Inf(1), math.Inf(-1)
	for _, v := range vs {
		value := []float64{v.X, v.Y, v.Z}[axis]
		if value < min {
			min = value
		}
		if value > max {
			max = value
		}
	}
	return min, max
}

func boxScheme() core.Scheme {
	face := func(name, role string) core.BodyFace {
		return core.BodyFace{Name: name, SolarAbsorptance: 0.5, IREmissivity: 0.5, ThermalRole: role, Source: core.SourceAssumed}
	}
	return core.Scheme{
		Body: core.Body{
			SizeM: core.SizeM{X: 2, Y: 3, Z: 4, Unit: "m", Source: core.SourceAssumed},
			Faces: []core.BodyFace{
				face("+X", core.ThermalExposed),
				face("-X", core.ThermalExposed),
				face("+Y", core.ThermalExposed),
				face("-Y", core.ThermalExposed),
				face("+Z", core.ThermalExposed),
				face("-Z", core.ThermalOccluded),
			},
		},
		SolarArrays: []core.SolarArray{{
			Name:                      "wing",
			LengthUnit:                "m",
			WidthM:                    2,
			HeightM:                   5,
			ThicknessM:                0.1,
			NormalBody:                [3]float64{0, 1, 0},
			CenterBodyM:               [3]float64{0, 2, 0},
			SolarAbsorptance:          0.9,
			IREmissivity:              0.8,
			CellEfficiency:            0.3,
			PackingFactor:             0.9,
			SubstrateSolarAbsorptance: 0.4,
			Source:                    core.SourceAssumed,
		}},
		Radiators: []core.Radiator{{
			Name:             "rad",
			LengthUnit:       "m",
			WidthM:           1,
			HeightM:          1,
			ThicknessM:       0.1,
			NormalBody:       [3]float64{0, 0, -1},
			CenterBodyM:      [3]float64{0, 0, -3},
			SolarAbsorptance: 0.2,
			IREmissivity:     0.8,
			Source:           core.SourceAssumed,
		}},
	}
}
