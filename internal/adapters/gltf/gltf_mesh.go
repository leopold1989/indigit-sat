package gltf

import (
	"encoding/base64"
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func buildDoc(s core.Scheme, identity string, model geometry.Model) (doc, error) {
	extras := newExtras(s.ID, identity)
	var bin []byte
	var views []bufferView
	var accs []accessor
	add := func(data []byte, target, count, component int, typ string, min, max []float64) (int, error) {
		if len(data) == 0 {
			return 0, fmt.Errorf("空网格缓冲")
		}
		bin = align4(bin)
		off := len(bin)
		bin = append(bin, data...)
		views = append(views, bufferView{Buffer: 0, ByteOffset: off, ByteLength: len(data), Target: target})
		accs = append(accs, accessor{
			BufferView:    len(views) - 1,
			ByteOffset:    0,
			ComponentType: component,
			Count:         count,
			Type:          typ,
			Min:           min,
			Max:           max,
		})
		return len(accs) - 1, nil
	}

	meshes := make([]mesh, len(model.Meshes))
	for i, item := range model.Meshes {
		pos, pmin, pmax, err := encodeVec(item.Positions)
		if err != nil {
			return doc{}, err
		}
		nrm, _, _, err := encodeVec(item.Normals)
		if err != nil {
			return doc{}, err
		}
		idx, err := encodeIndex(item.Indices, len(item.Positions))
		if err != nil {
			return doc{}, err
		}
		posAcc, err := add(pos, 34962, len(item.Positions), 5126, "VEC3", pmin, pmax)
		if err != nil {
			return doc{}, err
		}
		nrmAcc, err := add(nrm, 34962, len(item.Normals), 5126, "VEC3", nil, nil)
		if err != nil {
			return doc{}, err
		}
		idxAcc, err := add(idx, 34963, len(item.Indices), 5123, "SCALAR", nil, nil)
		if err != nil {
			return doc{}, err
		}
		meshes[i] = mesh{
			Name: item.Name,
			Primitives: []primitive{{
				Attributes: map[string]int{"POSITION": posAcc, "NORMAL": nrmAcc},
				Indices:    idxAcc,
				Material:   materialIndex(item.Role),
				Mode:       4,
				Extras:     meshExtras(item),
			}},
		}
	}
	bin = align4(bin)

	nodes := make([]node, 1+len(meshes))
	children := make([]int, len(meshes))
	rootExtras := extras
	for i := range meshes {
		meshIndex := i
		children[i] = i + 1
		nodes[i+1] = node{Name: model.Meshes[i].Name, Mesh: &meshIndex}
	}
	nodes[0] = node{Name: s.ID, Children: children, Extras: &rootExtras}

	return doc{
		Asset:  asset{Version: "2.0", Generator: "indigit-sat", Extras: extras},
		Scene:  0,
		Scenes: []scene{{Nodes: []int{0}}},
		Nodes:  nodes,
		Meshes: meshes,
		Materials: []materialDoc{
			displayMaterial("body", [4]float64{0.55, 0.62, 0.68, 1}),
			displayMaterial("solar_array", [4]float64{0.08, 0.16, 0.38, 1}),
			displayMaterial("radiator", [4]float64{0.82, 0.84, 0.86, 1}),
		},
		Accessors:   accs,
		BufferViews: views,
		Buffers: []buffer{{
			URI:        "data:application/octet-stream;base64," + base64.StdEncoding.EncodeToString(bin),
			ByteLength: len(bin),
		}},
	}, nil
}

func displayMaterial(name string, color [4]float64) materialDoc {
	return materialDoc{
		Name:        name,
		DoubleSided: true,
		PBR: pbr{
			BaseColorFactor: color,
			MetallicFactor:  0,
			RoughnessFactor: 0.6,
		},
		Extras: materialExtras{Note: "baseColorFactor 只用于显示，不是太阳吸收率或发射率"},
	}
}

func materialIndex(role string) int {
	switch role {
	case geometry.RoleSolarArray:
		return 1
	case geometry.RoleRadiator:
		return 2
	default:
		return 0
	}
}

func meshExtras(item geometry.Mesh) any {
	if item.Role == geometry.RoleBody {
		faces := make([]faceExtra, len(item.Faces))
		for i, face := range item.Faces {
			faces[i] = faceExtra{
				Name:             face.Name,
				AreaM2:           face.Area,
				NormalBody:       [3]float64{face.Normal.X, face.Normal.Y, face.Normal.Z},
				SolarAbsorptance: face.SolarAbsorptance,
				IREmissivity:     face.IREmissivity,
				ThermalRole:      face.ThermalRole,
			}
		}
		return bodyExtra{
			Role:             item.Role,
			Name:             item.Name,
			AreaM2:           item.Area,
			AreaNote:         "面积由假定尺寸计算，不是测量，也不是三角形求和",
			Faces:            faces,
			ScientificStatus: core.ScientificStatusUnverified,
			OutputMarking:    core.OutputMarkingSimulated,
		}
	}
	extra := panelExtra{
		Role:             item.Role,
		Name:             item.Name,
		AreaM2:           item.Area,
		AreaNote:         "面积是宽乘高，不是测量。网格厚度只用于显示",
		NormalBody:       [3]float64{item.Normal.X, item.Normal.Y, item.Normal.Z},
		SolarAbsorptance: item.SolarAbsorptance,
		IREmissivity:     item.IREmissivity,
		ScientificStatus: core.ScientificStatusUnverified,
		OutputMarking:    core.OutputMarkingSimulated,
	}
	if item.Role == geometry.RoleSolarArray {
		eff := item.CellEfficiency
		pack := item.PackingFactor
		substrate := item.SubstrateSolarAbsorptance
		extra.CellEfficiency = &eff
		extra.PackingFactor = &pack
		extra.SubstrateSolarAbsorptance = &substrate
	}
	return extra
}
