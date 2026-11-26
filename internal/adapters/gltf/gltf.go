// Package gltf 把已校验方案写成 glTF 2.0。
//
// 网格是显示副本。权威几何仍是带单位的方案参数。
// 顶点用 float32，只为了让以后的 Three.js 能加载；这不是第二套几何合同。
package gltf

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// BodyToGLTF 把本体坐标换成 glTF 的 Y 轴向上。
// 本体 +Z 是假定天底，所以 glTF +Y 取本体天顶，也就是 −Z。
// glTF (x, y, z) = (body x, −body z, body y)。
func BodyToGLTF(v umath.Vec3) [3]float64 {
	return [3]float64{v.X, -v.Z, v.Y}
}

// Bytes 生成确定性的 glTF JSON。同一方案两次调用得到相同字节。
func Bytes(s core.Scheme) ([]byte, string, error) {
	if err := core.Validate(s); err != nil {
		return nil, "", err
	}
	identity, _, err := core.Identity(s)
	if err != nil {
		return nil, "", err
	}
	model, err := geometry.Build(s)
	if err != nil {
		return nil, "", err
	}
	doc, err := buildDoc(s, identity, model)
	if err != nil {
		return nil, "", err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), identity, nil
}

// WriteFile 先在内存里完成 glTF，再原子替换目标文件。
// 校验或生成失败时不创建目标文件。
func WriteFile(s core.Scheme, path string) (string, int, error) {
	data, identity, err := Bytes(s)
	if err != nil {
		return "", 0, err
	}
	if err := writeAtomic(path, data); err != nil {
		return "", 0, err
	}
	return identity, len(data), nil
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("目录不存在: %s", dir)
	}
	f, err := os.CreateTemp(dir, ".indigit-sat-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	done := false
	defer func() {
		if !done {
			_ = os.Remove(name)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	done = true
	return nil
}

type fileExtras struct {
	ScientificStatus  string `json:"scientific_status"`
	OutputMarking     string `json:"output_marking"`
	GeometryAuthority string `json:"geometry_authority"`
	SchemeID          string `json:"scheme_id"`
	FrozenIdentity    string `json:"frozen_identity"`
	Units             string `json:"units"`
	PositionEncoding  string `json:"position_encoding"`
	BodyFrame         string `json:"body_frame"`
	GltfAxisMap       string `json:"gltf_axis_map"`
	DisplayColorNote  string `json:"display_color_note"`
	ModelID           string `json:"model_id"`
}

func newExtras(schemeID, identity string) fileExtras {
	return fileExtras{
		ScientificStatus:  core.ScientificStatusUnverified,
		OutputMarking:     core.OutputMarkingSimulated,
		GeometryAuthority: "parametric_scheme",
		SchemeID:          schemeID,
		FrozenIdentity:    "sha256:" + identity,
		Units:             "m",
		PositionEncoding:  "float32",
		BodyFrame:         "+X along-track assumed, +Y orbit normal assumed, +Z nadir assumed",
		GltfAxisMap:       "gltf_xyz = (body_x, -body_z, body_y)",
		DisplayColorNote:  "baseColorFactor 只用于显示，不是太阳吸收率或发射率",
		ModelID:           core.GltfModelID,
	}
}

type asset struct {
	Version   string     `json:"version"`
	Generator string     `json:"generator"`
	Extras    fileExtras `json:"extras"`
}

type scene struct {
	Nodes []int `json:"nodes"`
}

type node struct {
	Name     string      `json:"name"`
	Mesh     *int        `json:"mesh,omitempty"`
	Children []int       `json:"children,omitempty"`
	Extras   *fileExtras `json:"extras,omitempty"`
}

type primitive struct {
	Attributes map[string]int `json:"attributes"`
	Indices    int            `json:"indices"`
	Material   int            `json:"material"`
	Mode       int            `json:"mode"`
	Extras     any            `json:"extras"`
}

type mesh struct {
	Name       string      `json:"name"`
	Primitives []primitive `json:"primitives"`
}

type pbr struct {
	BaseColorFactor [4]float64 `json:"baseColorFactor"`
	MetallicFactor  float64    `json:"metallicFactor"`
	RoughnessFactor float64    `json:"roughnessFactor"`
}

type materialDoc struct {
	Name        string         `json:"name"`
	DoubleSided bool           `json:"doubleSided"`
	PBR         pbr            `json:"pbrMetallicRoughness"`
	Extras      materialExtras `json:"extras"`
}

type materialExtras struct {
	Note string `json:"note"`
}

type accessor struct {
	BufferView    int       `json:"bufferView"`
	ByteOffset    int       `json:"byteOffset"`
	ComponentType int       `json:"componentType"`
	Count         int       `json:"count"`
	Type          string    `json:"type"`
	Min           []float64 `json:"min,omitempty"`
	Max           []float64 `json:"max,omitempty"`
}

type bufferView struct {
	Buffer     int `json:"buffer"`
	ByteOffset int `json:"byteOffset"`
	ByteLength int `json:"byteLength"`
	Target     int `json:"target"`
}

type buffer struct {
	URI        string `json:"uri"`
	ByteLength int    `json:"byteLength"`
}

type doc struct {
	Asset       asset         `json:"asset"`
	Scene       int           `json:"scene"`
	Scenes      []scene       `json:"scenes"`
	Nodes       []node        `json:"nodes"`
	Meshes      []mesh        `json:"meshes"`
	Materials   []materialDoc `json:"materials"`
	Accessors   []accessor    `json:"accessors"`
	BufferViews []bufferView  `json:"bufferViews"`
	Buffers     []buffer      `json:"buffers"`
}

type faceExtra struct {
	Name             string     `json:"name"`
	AreaM2           float64    `json:"area_m2"`
	NormalBody       [3]float64 `json:"normal_body"`
	SolarAbsorptance float64    `json:"solar_absorptance"`
	IREmissivity     float64    `json:"ir_emissivity"`
	ThermalRole      string     `json:"thermal_role"`
}

type bodyExtra struct {
	Role             string      `json:"role"`
	Name             string      `json:"name"`
	AreaM2           float64     `json:"area_m2"`
	AreaNote         string      `json:"area_note"`
	Faces            []faceExtra `json:"faces"`
	ScientificStatus string      `json:"scientific_status"`
	OutputMarking    string      `json:"output_marking"`
}

type panelExtra struct {
	Role             string     `json:"role"`
	Name             string     `json:"name"`
	AreaM2           float64    `json:"area_m2"`
	AreaNote         string     `json:"area_note"`
	NormalBody       [3]float64 `json:"normal_body"`
	SolarAbsorptance float64    `json:"solar_absorptance"`
	IREmissivity     float64    `json:"ir_emissivity"`
	CellEfficiency   *float64   `json:"cell_efficiency,omitempty"`
	PackingFactor    *float64   `json:"packing_factor,omitempty"`
	ScientificStatus string     `json:"scientific_status"`
	OutputMarking    string     `json:"output_marking"`
}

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
		extra.CellEfficiency = &eff
		extra.PackingFactor = &pack
	}
	return extra
}

func encodeVec(vs []umath.Vec3) ([]byte, []float64, []float64, error) {
	if len(vs) == 0 {
		return nil, nil, nil, fmt.Errorf("网格没有顶点")
	}
	data := make([]byte, 0, len(vs)*12)
	min := []float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	max := []float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, v := range vs {
		g := BodyToGLTF(v)
		for k := 0; k < 3; k++ {
			f := float64(float32(g[k]))
			if f < min[k] {
				min[k] = f
			}
			if f > max[k] {
				max[k] = f
			}
			var bits [4]byte
			binary.LittleEndian.PutUint32(bits[:], math.Float32bits(float32(f)))
			data = append(data, bits[:]...)
		}
	}
	return data, min, max, nil
}

func encodeIndex(idx []uint32, vertexCount int) ([]byte, error) {
	if len(idx) == 0 || len(idx)%3 != 0 {
		return nil, fmt.Errorf("索引不是三角形")
	}
	data := make([]byte, len(idx)*2)
	for i, v := range idx {
		if int(v) >= vertexCount || v > 65535 {
			return nil, fmt.Errorf("索引超出顶点")
		}
		binary.LittleEndian.PutUint16(data[i*2:], uint16(v))
	}
	return data, nil
}

func align4(b []byte) []byte {
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}
