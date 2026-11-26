package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestCompareCLIMarksSimulated(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat compare",
		"scientific_status: unverified",
		"output_marking: simulated",
		"node_kind: ltan",
		"beta_mapping: ltan",
		"difference_class: scheme",
		"nodal_local_time_h\th\tltan\t",
		"scheme-a",
		"scheme-b",
		"simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatalf("对照输出不应再含 pending\n%s", text)
	}
}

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
