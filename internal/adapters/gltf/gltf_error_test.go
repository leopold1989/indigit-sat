package gltf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestBytesRejectsInvalidScheme(t *testing.T) {
	t.Parallel()
	s := loadScheme(t, "../../../configs/schemes/scheme-a.json")
	s.Orbit.NodalLocalTimeH.NodeKind = "ltdn"
	if _, _, err := Bytes(s); err == nil {
		t.Fatal("LTDN 方案应拒绝生成 glTF")
	}
}

func TestWriteFileRejectsMissingParentDirectory(t *testing.T) {
	t.Parallel()
	s := loadScheme(t, "../../../configs/schemes/scheme-a.json")
	out := filepath.Join(t.TempDir(), "missing", "scheme-a.gltf")
	if _, _, err := WriteFile(s, out); err == nil {
		t.Fatal("父目录不存在时应拒绝写出")
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("写出失败后不应留下 glTF")
	}
}

func TestBuildDocRejectsEmptyNormalsAndBadIndices(t *testing.T) {
	t.Parallel()
	scheme := loadScheme(t, "../../../configs/schemes/scheme-a.json")
	_, err := buildDoc(scheme, "deadbeef", geometry.Model{
		Meshes: []geometry.Mesh{{
			Name:      "no-normals",
			Positions: []umath.Vec3{{X: 1}, {Y: 1}, {Z: 1}},
			Normals:   nil,
			Indices:   []uint32{0, 1, 2},
		}},
	})
	if err == nil || !strings.Contains(err.Error(), "网格没有顶点") {
		t.Fatalf("empty normals error = %v", err)
	}

	_, err = buildDoc(scheme, "deadbeef", geometry.Model{
		Meshes: []geometry.Mesh{{
			Name:      "bad-index",
			Positions: []umath.Vec3{{X: 1}, {Y: 1}, {Z: 1}},
			Normals:   []umath.Vec3{{X: 1}, {Y: 1}, {Z: 1}},
			Indices:   []uint32{0, 1, 3},
		}},
	})
	if err == nil || !strings.Contains(err.Error(), "索引超出顶点") {
		t.Fatalf("bad index error = %v", err)
	}

	_, err = buildDoc(scheme, "deadbeef", geometry.Model{
		Meshes: []geometry.Mesh{{
			Name:      "non-triangle",
			Positions: []umath.Vec3{{X: 1}, {Y: 1}, {Z: 1}},
			Normals:   []umath.Vec3{{X: 1}, {Y: 1}, {Z: 1}},
			Indices:   []uint32{0, 1},
		}},
	})
	if err == nil || !strings.Contains(err.Error(), "索引不是三角形") {
		t.Fatalf("non-triangle error = %v", err)
	}
}
