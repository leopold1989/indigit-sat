package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportCLIWritesDeterministicFile(t *testing.T) {
	dir := t.TempDir()
	out := dir + "/a.gltf"
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"export-gltf",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	if !strings.Contains(text, "output_marking: simulated") || !strings.Contains(text, "scientific_status: unverified") {
		t.Fatalf("导出说明缺少标记\n%s", text)
	}
	first, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if code := Execute([]string{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--out", out}, &stdout, &stderr); code != 0 {
		t.Fatal(stderr.String())
	}
	second, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("命令行两次导出的字节不同")
	}
}

func TestRejectedExportLeavesNoFile(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	bad := dir + "/bad.json"
	out := dir + "/bad.gltf"
	replaced := strings.Replace(string(raw), `"unit": "m"`, `"unit": "km"`, 1)
	if err := os.WriteFile(bad, []byte(replaced), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"export-gltf", "--scheme", bad, "--out", out}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("错误单位应失败")
	}
	if stdout.Len() != 0 {
		t.Fatalf("失败时不应有 stdout: %s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后不应写出 glTF")
	}
}

func TestExportOntoDirectoryLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.Mkdir(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--out", blocked}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("导出到目录应失败")
	}
	if stdout.Len() != 0 {
		t.Fatalf("失败时不应有 stdout: %s", stdout.String())
	}
	info, err := os.Stat(blocked)
	if err != nil || !info.IsDir() {
		t.Fatal("原目录应保持为目录")
	}
	if temps := leftoverTemps(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func TestExportGLTFCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	dir := t.TempDir()
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		fileOut := filepath.Join(dir, id+"-file.gltf")
		presetOut := filepath.Join(dir, id+"-preset.gltf")
		var fileStdout, fileStderr bytes.Buffer
		if code := Execute([]string{"export-gltf", "--scheme", path, "--out", fileOut}, &fileStdout, &fileStderr); code != 0 {
			t.Fatalf("%s --scheme exit %d\n%s", id, code, fileStderr.String())
		}
		var presetStdout, presetStderr bytes.Buffer
		if code := Execute([]string{"export-gltf", "--preset", id, "--out", presetOut}, &presetStdout, &presetStderr); code != 0 {
			t.Fatalf("%s --preset exit %d\n%s", id, code, presetStderr.String())
		}
		fileBytes, err := os.ReadFile(fileOut)
		if err != nil {
			t.Fatal(err)
		}
		presetBytes, err := os.ReadFile(presetOut)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(fileBytes, presetBytes) {
			t.Fatalf("%s --preset glTF 应与 --scheme 磁盘文件逐字节一致", id)
		}
		for _, want := range []string{"simulated", "unverified", "parametric_scheme"} {
			if !strings.Contains(presetStdout.String(), want) {
				t.Fatalf("%s --preset 缺少 %q", id, want)
			}
		}
	}

	baselineOut := filepath.Join(dir, "scheme-a-baseline.gltf")
	var baselineStdout, baselineStderr bytes.Buffer
	if code := Execute([]string{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--out", baselineOut}, &baselineStdout, &baselineStderr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineStderr.String())
	}
	baselineBytes, err := os.ReadFile(baselineOut)
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir("/tmp")
	tmpOut := filepath.Join(t.TempDir(), "scheme-a-tmp.gltf")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"export-gltf", "--preset", "scheme-a", "--out", tmpOut}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --preset exit %d\n%s", code, stderr.String())
	}
	tmpBytes, err := os.ReadFile(tmpOut)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(tmpBytes, baselineBytes) {
		t.Fatal("跨目录 --preset glTF 应与方案 A 基线逐字节一致")
	}
}

func TestExportGLTFCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.gltf")
	cases := [][]string{
		{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", out},
		{"export-gltf", "--out", out},
		{"export-gltf", "--preset", "scheme-unknown", "--out", out},
		{"export-gltf", "--preset", "a", "--out", out},
		{"export-gltf", "--preset", "", "--out", out},
		{"export-gltf", "--preset", "   ", "--out", out},
		{"export-gltf", "--preset", "../scheme-a", "--out", out},
		{"export-gltf", "--preset", "scheme-a/../../etc/passwd", "--out", out},
		{"export-gltf", "--preset", "scheme-a"},
		{"export-gltf", "--preset", "scheme-a", "extra", "--out", out},
		{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--unknown", "--out", out},
	}
	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		code := Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%v 应退出 2，code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%v 失败时不应写出 --out", args)
		}
	}

	var helpOut, helpErr bytes.Buffer
	code := Execute([]string{"export-gltf", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("export-gltf --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("export-gltf --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestExportGLTFCLISchemePathByteIdenticalToBaseline(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "scheme-a.gltf")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"export-gltf",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../workbench/public/fixtures/scheme-a.gltf")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("既有 --scheme 导出应与已发表 scheme-a.gltf 夹具逐字节一致")
	}
	text := stdout.String()
	for _, wantLine := range []string{
		"indigit-sat export-gltf",
		"scientific_status: unverified",
		"output_marking: simulated",
		"geometry_authority: parametric_scheme",
		"scheme_id: scheme-a",
	} {
		if !strings.Contains(text, wantLine) {
			t.Fatalf("stdout 缺少 %q\n%s", wantLine, text)
		}
	}
}
