// Package gltf 把已校验方案写成 glTF 2.0。
//
// 网格是显示副本。权威几何仍是带单位的方案参数。
// 顶点用 float32，只为了让以后的 Three.js 能加载；这不是第二套几何合同。
package gltf

import (
	"bytes"
	"encoding/json"

	"github.com/leopold1989/indigit-sat/internal/adapters/atomicfile"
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
	if err := atomicfile.Write(path, data); err != nil {
		return "", 0, err
	}
	return identity, len(data), nil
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
	Role                      string     `json:"role"`
	Name                      string     `json:"name"`
	AreaM2                    float64    `json:"area_m2"`
	AreaNote                  string     `json:"area_note"`
	NormalBody                [3]float64 `json:"normal_body"`
	SolarAbsorptance          float64    `json:"solar_absorptance"`
	IREmissivity              float64    `json:"ir_emissivity"`
	CellEfficiency            *float64   `json:"cell_efficiency,omitempty"`
	PackingFactor             *float64   `json:"packing_factor,omitempty"`
	SubstrateSolarAbsorptance *float64   `json:"substrate_solar_absorptance,omitempty"`
	ScientificStatus          string     `json:"scientific_status"`
	OutputMarking             string     `json:"output_marking"`
}
