package gltf

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestEncodeVecRejectsEmptyAndMapsAxes(t *testing.T) {
	t.Parallel()
	if _, _, _, err := encodeVec(nil); err == nil || !strings.Contains(err.Error(), "网格没有顶点") {
		t.Fatalf("empty vertices error = %v", err)
	}
	data, min, max, err := encodeVec([]umath.Vec3{{X: 1, Y: 2, Z: 3}, {X: -4, Y: 0, Z: -1}})
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 24 {
		t.Fatalf("encoded bytes = %d", len(data))
	}
	got := [3]float32{
		math.Float32frombits(binary.LittleEndian.Uint32(data[0:4])),
		math.Float32frombits(binary.LittleEndian.Uint32(data[4:8])),
		math.Float32frombits(binary.LittleEndian.Uint32(data[8:12])),
	}
	want := BodyToGLTF(umath.Vec3{X: 1, Y: 2, Z: 3})
	for i := 0; i < 3; i++ {
		if got[i] != float32(want[i]) {
			t.Fatalf("vertex[%d] = %v, want %v", i, got[i], want[i])
		}
	}
	if min[0] != -4 || max[0] != 1 {
		t.Fatalf("x range min=%v max=%v", min, max)
	}
}

func TestEncodeIndexRejectsNonTrianglesAndOverflow(t *testing.T) {
	t.Parallel()
	if _, err := encodeIndex(nil, 3); err == nil || !strings.Contains(err.Error(), "索引不是三角形") {
		t.Fatalf("empty index error = %v", err)
	}
	if _, err := encodeIndex([]uint32{0, 1}, 3); err == nil || !strings.Contains(err.Error(), "索引不是三角形") {
		t.Fatalf("non-triangle error = %v", err)
	}
	if _, err := encodeIndex([]uint32{0, 1, 3}, 3); err == nil || !strings.Contains(err.Error(), "索引超出顶点") {
		t.Fatalf("overflow vertex error = %v", err)
	}
	if _, err := encodeIndex([]uint32{0, 1, 65536}, 70000); err == nil || !strings.Contains(err.Error(), "索引超出顶点") {
		t.Fatalf("uint16 overflow error = %v", err)
	}
	data, err := encodeIndex([]uint32{0, 1, 2}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 6 || binary.LittleEndian.Uint16(data[4:]) != 2 {
		t.Fatalf("encoded index = %v", data)
	}
}

func TestAlign4PadsToFourBytes(t *testing.T) {
	t.Parallel()
	if got := align4(nil); len(got) != 0 {
		t.Fatalf("nil align = %v", got)
	}
	if got := align4([]byte{1, 2, 3, 4}); !bytes.Equal(got, []byte{1, 2, 3, 4}) {
		t.Fatalf("already aligned = %v", got)
	}
	got := align4([]byte{1, 2, 3})
	if !bytes.Equal(got, []byte{1, 2, 3, 0}) {
		t.Fatalf("padded = %v", got)
	}
}

func TestMaterialIndexAndMeshExtrasRoles(t *testing.T) {
	t.Parallel()
	if materialIndex(geometry.RoleSolarArray) != 1 || materialIndex(geometry.RoleRadiator) != 2 || materialIndex(geometry.RoleBody) != 0 || materialIndex("unknown") != 0 {
		t.Fatal("materialIndex 角色映射变化")
	}
	body := meshExtras(geometry.Mesh{
		Role:  geometry.RoleBody,
		Name:  "body",
		Area:  1.5,
		Faces: []geometry.FaceRecord{{Name: "+X", Area: 0.2, Normal: umath.Vec3{X: 1}, SolarAbsorptance: 0.5, IREmissivity: 0.8, ThermalRole: "exposed"}},
	}).(bodyExtra)
	if body.Role != geometry.RoleBody || len(body.Faces) != 1 || body.ScientificStatus != "unverified" || body.OutputMarking != "simulated" {
		t.Fatalf("body extras = %#v", body)
	}
	panel := meshExtras(geometry.Mesh{
		Role:                      geometry.RoleSolarArray,
		Name:                      "array",
		Area:                      0.4,
		Normal:                    umath.Vec3{Y: 1},
		SolarAbsorptance:          0.92,
		IREmissivity:              0.85,
		CellEfficiency:            0.3,
		PackingFactor:             0.9,
		SubstrateSolarAbsorptance: 0.4,
	}).(panelExtra)
	if panel.CellEfficiency == nil || *panel.CellEfficiency != 0.3 || panel.PackingFactor == nil || panel.SubstrateSolarAbsorptance == nil {
		t.Fatalf("array extras = %#v", panel)
	}
	radiator := meshExtras(geometry.Mesh{Role: geometry.RoleRadiator, Name: "radiator"}).(panelExtra)
	if radiator.CellEfficiency != nil || radiator.PackingFactor != nil || radiator.SubstrateSolarAbsorptance != nil {
		t.Fatalf("radiator extras should omit array fields: %#v", radiator)
	}
}

func TestBuildDocRejectsEmptyMeshBuffers(t *testing.T) {
	t.Parallel()
	_, err := buildDoc(loadScheme(t, "../../../configs/schemes/scheme-a.json"), "deadbeef", geometry.Model{
		Meshes: []geometry.Mesh{{Name: "empty", Positions: nil, Normals: []umath.Vec3{{X: 1}}, Indices: []uint32{0, 1, 2}}},
	})
	if err == nil || !strings.Contains(err.Error(), "网格没有顶点") {
		t.Fatalf("empty mesh error = %v", err)
	}
}
