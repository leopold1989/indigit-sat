package gltf

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestExportIsDeterministic(t *testing.T) {
	s := loadScheme(t, "../../../configs/schemes/scheme-a.json")
	a, id1, err := Bytes(s)
	if err != nil {
		t.Fatal(err)
	}
	b, id2, err := Bytes(s)
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 || !bytes.Equal(a, b) {
		t.Fatal("同一冻结方案的 glTF 应该相同")
	}
	want, _, err := core.Identity(s)
	if err != nil {
		t.Fatal(err)
	}
	if id1 != want {
		t.Fatalf("导出身份 %s，方案身份 %s", id1, want)
	}
}

func TestGLTFCarriesUnverifiedMarking(t *testing.T) {
	s := loadScheme(t, "../../../configs/schemes/scheme-a.json")
	data, _, err := Bytes(s)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	asset := doc["asset"].(map[string]any)
	if asset["version"] != "2.0" {
		t.Fatalf("version = %v", asset["version"])
	}
	extras := asset["extras"].(map[string]any)
	if extras["scientific_status"] != "unverified" || extras["output_marking"] != "simulated" {
		t.Fatalf("元数据 = %#v", extras)
	}
	if extras["geometry_authority"] != "parametric_scheme" {
		t.Fatalf("几何权威 = %v", extras["geometry_authority"])
	}
	buf0 := doc["buffers"].([]any)[0].(map[string]any)
	uri := buf0["uri"].(string)
	payload, err := base64.StdEncoding.DecodeString(uri[len("data:application/octet-stream;base64,"):])
	if err != nil {
		t.Fatal(err)
	}
	if float64(len(payload)) != buf0["byteLength"].(float64) {
		t.Fatalf("byteLength %v，实际 %d", buf0["byteLength"], len(payload))
	}
	model, err := geometry.Build(s)
	if err != nil {
		t.Fatal(err)
	}
	want := BodyToGLTF(model.Meshes[0].Positions[0])
	got := readVec3(t, payload, 0)
	for i := 0; i < 3; i++ {
		if math.Abs(float64(got[i])-float64(float32(want[i]))) > 1e-6 {
			t.Fatalf("顶点 %d: %v，想要 %v", i, got, want)
		}
	}
}

func TestAxisMapPutsZenithUp(t *testing.T) {
	nadir := BodyToGLTF(umath.Vec3{Z: 1})
	zenith := BodyToGLTF(umath.Vec3{Z: -1})
	if nadir[1] >= 0 || zenith[1] <= 0 {
		t.Fatalf("天底 %v，天顶 %v", nadir, zenith)
	}
	orbitNormal := BodyToGLTF(umath.Vec3{Y: 1})
	if orbitNormal[2] != 1 {
		t.Fatalf("本体 +Y 应映射到 glTF +Z，得到 %v", orbitNormal)
	}
}

func TestWriteFileReplacesOnlyAfterSuccess(t *testing.T) {
	dir := t.TempDir()
	out := dir + "/scheme-a.gltf"
	s := loadScheme(t, "../../../configs/schemes/scheme-a.json")
	s.Orbit.NodalLocalTimeH.NodeKind = "ltdn"
	if _, _, err := WriteFile(s, out); err == nil {
		t.Fatal("LTDN 应被拒绝")
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝输入后不应留下 glTF")
	}
	s = loadScheme(t, "../../../configs/schemes/scheme-a.json")
	if _, _, err := WriteFile(s, out); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := WriteFile(s, out); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("两次导出的文件字节不同")
	}
}

func readVec3(t *testing.T, payload []byte, offset int) [3]float32 {
	t.Helper()
	var out [3]float32
	for i := 0; i < 3; i++ {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(payload[offset+i*4:]))
	}
	return out
}

func loadScheme(t *testing.T, path string) core.Scheme {
	t.Helper()
	s, _, err := schemejson.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
