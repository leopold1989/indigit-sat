package application

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/gltf"
)

func TestExportGLTFFromSourceFourPresetsMatchDiskFiles(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	dir := t.TempDir()
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		fileScheme, fileHash := load(t, path)
		wantPath := filepath.Join(dir, id+"-file.gltf")
		wantIdentity, wantBytes, err := gltf.WriteFile(fileScheme, wantPath)
		if err != nil {
			t.Fatalf("%s 磁盘 gltf.WriteFile: %v", id, err)
		}
		want, err := os.ReadFile(wantPath)
		if err != nil {
			t.Fatal(err)
		}

		presetPath := filepath.Join(dir, id+"-preset.gltf")
		got, err := ExportGLTFFromSource(SchemeSource{Preset: id}, presetPath)
		if err != nil {
			t.Fatalf("%s 预设 ExportGLTFFromSource: %v", id, err)
		}
		gotBytes, err := os.ReadFile(presetPath)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want, gotBytes) {
			t.Fatalf("%s 预设导出应与磁盘文件导出逐字节一致", id)
		}
		if got.SchemeID != id || got.FrozenIdentity != wantIdentity || got.SourceSHA256 != fileHash || got.Bytes != wantBytes {
			t.Fatalf("%s 预设摘要 = %+v", id, got)
		}
		assertExportGLTFHonesty(t, got)

		fromFilePath := filepath.Join(dir, id+"-from-file.gltf")
		fromFile, err := ExportGLTFFromSource(SchemeSource{Path: path}, fromFilePath)
		if err != nil {
			t.Fatalf("%s 路径 ExportGLTFFromSource: %v", id, err)
		}
		fromFileBytes, err := os.ReadFile(fromFilePath)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want, fromFileBytes) {
			t.Fatalf("%s 路径导出应与 gltf.WriteFile 逐字节一致", id)
		}
		if fromFile.FrozenIdentity != wantIdentity || fromFile.SourceSHA256 != fileHash {
			t.Fatalf("%s 路径摘要身份或源哈希不一致", id)
		}
		assertExportGLTFHonesty(t, fromFile)
	}
}

func TestExportGLTFFromSourcePresetIndependentOfWorkingDirectory(t *testing.T) {
	t.Chdir("/tmp")
	dir := t.TempDir()
	out := filepath.Join(dir, "scheme-a.gltf")
	got, err := ExportGLTFFromSource(SchemeSource{Preset: "scheme-a"}, out)
	if err != nil {
		t.Fatal(err)
	}
	if got.SchemeID != "scheme-a" || got.FrozenIdentity != schemeAIdentity {
		t.Fatalf("工作目录变化后导出基线 = %s %s", got.SchemeID, got.FrozenIdentity)
	}
	assertExportGLTFHonesty(t, got)

	sixUOut := filepath.Join(dir, "scheme-6u-am.gltf")
	sixU, err := ExportGLTFFromSource(SchemeSource{Preset: "scheme-6u-am"}, sixUOut)
	if err != nil {
		t.Fatal(err)
	}
	if sixU.SchemeID != "scheme-6u-am" {
		t.Fatalf("工作目录变化后 6U 方案编号 = %s", sixU.SchemeID)
	}
	assertExportGLTFHonesty(t, sixU)
}

func TestExportGLTFFromSourceRejectsUnknownAndExclusiveWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.gltf")
	cases := []SchemeSource{
		{Preset: "scheme-unknown"},
		{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"},
		{},
		{Preset: "a"},
		{Preset: ""},
		{Preset: "   "},
		{Preset: "../scheme-a"},
		{Preset: "scheme-a/../../etc/passwd"},
		{Preset: `..\scheme-a`},
	}
	for _, source := range cases {
		if _, err := ExportGLTFFromSource(source, out); err == nil {
			t.Fatalf("%+v 应拒绝", source)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%+v 失败时不应写出 glTF", source)
		}
	}
	if _, err := ExportGLTFFromSource(SchemeSource{Preset: "scheme-a"}, ""); err == nil {
		t.Fatal("空输出路径应拒绝")
	}
	if _, err := ExportGLTFFromSource(SchemeSource{Preset: "scheme-a"}, "   "); err == nil {
		t.Fatal("空白输出路径应拒绝")
	}
}

func assertExportGLTFHonesty(t *testing.T, result ExportGLTFResult) {
	t.Helper()
	if result.OutputMarking != "simulated" || result.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %s / %s", result.OutputMarking, result.ScientificStatus)
	}
	if result.GeometryAuthority != "parametric_scheme" {
		t.Fatalf("几何权威 = %s", result.GeometryAuthority)
	}
	raw, err := os.ReadFile(result.OutputPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{`"output_marking": "simulated"`, `"scientific_status": "unverified"`, `"geometry_authority": "parametric_scheme"`} {
		if !bytes.Contains(raw, []byte(want)) {
			t.Fatalf("glTF 缺少 %q\n%s", want, text)
		}
	}
}
