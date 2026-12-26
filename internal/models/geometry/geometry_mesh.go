package geometry

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func faceByName(faces []core.BodyFace, name string) (core.BodyFace, bool) {
	var found core.BodyFace
	ok := false
	for _, face := range faces {
		if face.Name == name {
			found = face
			ok = true
		}
	}
	return found, ok
}

func bodySurfaces(body core.Body) ([]Surface, error) {
	surfaces := make([]Surface, 0, len(faceOrder))
	for _, name := range faceOrder {
		face, ok := faceByName(body.Faces, name)
		if !ok {
			return nil, fmt.Errorf("body.faces 缺少 %s", name)
		}
		normal, area := bodyFace(name, body.SizeM)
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
	return surfaces, nil
}

func bodyMesh(body core.Body) (Mesh, []Surface, error) {
	surfaces, err := bodySurfaces(body)
	if err != nil {
		return Mesh{}, nil, err
	}
	mesh := Mesh{
		Name:  "body",
		Role:  RoleBody,
		Faces: make([]FaceRecord, 0, len(surfaces)),
	}
	hx, hy, hz := body.SizeM.X/2, body.SizeM.Y/2, body.SizeM.Z/2
	box := orientedBox(umath.Vec3{}, umath.Vec3{X: 1}, umath.Vec3{Y: 1}, umath.Vec3{Z: 1}, hx, hy, hz)
	mesh.Positions = box.pos
	mesh.Normals = box.nrm
	mesh.Indices = box.idx
	for _, surface := range surfaces {
		mesh.Area += surface.Area
		mesh.Faces = append(mesh.Faces, FaceRecord{
			Name:             surface.Name,
			Area:             surface.Area,
			Normal:           surface.Normal,
			SolarAbsorptance: surface.SolarAbsorptance,
			IREmissivity:     surface.IREmissivity,
			ThermalRole:      surface.ThermalRole,
		})
	}
	return mesh, surfaces, nil
}

func applyArraySurface(surface *Surface, s core.Scheme, array core.SolarArray) {
	surface.CellEfficiency = array.CellEfficiency
	surface.EfficiencyTemperatureCoeffPerK = array.EfficiencyTemperatureCoeffPerK
	surface.IamB0 = s.Assumptions.IamB0
	surface.LineLossFraction = s.Assumptions.LineLossFraction
	surface.EOLDegradation = s.Assumptions.EOLDegradation
	surface.DesignMarginFraction = s.Assumptions.DesignMarginFraction
	surface.PackingFactor = array.PackingFactor
	surface.SubstrateSolarAbsorptance = array.SubstrateSolarAbsorptance
	surface.GeneratesPower = true
}

func panelSurface(name, role string, width, height float64, normal [3]float64, absorptance, emissivity float64) (Surface, error) {
	n := umath.Vec3{X: normal[0], Y: normal[1], Z: normal[2]}
	if _, _, err := panelAxes(n); err != nil {
		return Surface{}, err
	}
	return Surface{
		Name:             name,
		Role:             role,
		Area:             width * height,
		Normal:           n,
		SolarAbsorptance: absorptance,
		IREmissivity:     emissivity,
		ThermalRole:      core.ThermalExposed,
	}, nil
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
	surface, err := panelSurface(name, role, width, height, normal, absorptance, emissivity)
	if err != nil {
		return Mesh{}, Surface{}, err
	}
	n := surface.Normal
	u, v, err := panelAxes(n)
	if err != nil {
		return Mesh{}, Surface{}, err
	}
	c := umath.Vec3{X: center[0], Y: center[1], Z: center[2]}
	box := orientedBox(c, u, v, n, width/2, height/2, thickness/2)
	mesh := Mesh{
		Name:             name,
		Role:             role,
		Positions:        box.pos,
		Normals:          box.nrm,
		Indices:          box.idx,
		Area:             surface.Area,
		Normal:           n,
		SolarAbsorptance: absorptance,
		IREmissivity:     emissivity,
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
