package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffSchemeCLIIdenticalAndPresetPairs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("同方案 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{"identical: true", "变更条目数: 0", "scheme-a", "simulated", "unverified", "not_satisfied", "not_met", "未运行仿真求解"} {
		if !strings.Contains(text, want) {
			t.Fatalf("同方案 stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("A vs B exit %d\n%s", code, stderr.String())
	}
	text = stdout.String()
	for _, want := range []string{"scheme-a", "scheme-b", "orbit.altitude_m.value", "identical: false", "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92", "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"} {
		if !strings.Contains(text, want) {
			t.Fatalf("A vs B stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-6u-dd.json",
		"--head", "../../configs/schemes/scheme-6u-am.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("6U exit %d\n%s", code, stderr.String())
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report["identical"] != false {
		t.Fatalf("6U JSON identical = %#v", report["identical"])
	}
	if !strings.Contains(stdout.String(), "orbit.nodal_local_time_h.value") {
		t.Fatalf("6U JSON 未点名 LTAN: %s", stdout.String())
	}
}

func TestDiffSchemeCLIRejectsBadFlagsAndInvalidSchemes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"diff-scheme"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"diff-scheme", "--base", "../../configs/schemes/scheme-a.json"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺 --head 应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--format", "csv",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "markdown 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"extra",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", missing,
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("缺失文件应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	invalid := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", invalid,
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("非法 JSON 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	unknown := filepath.Join(dir, "unknown.json")
	mutated := bytes.Replace(raw, []byte(`"id": "scheme-a"`), []byte(`"id": "scheme-a", "unknown_field": 1`), 1)
	if bytes.Equal(raw, mutated) {
		t.Fatal("未能写入未知字段")
	}
	if err := os.WriteFile(unknown, mutated, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", unknown,
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("未知字段应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestDiffSchemeCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "diff.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("--out 文件与 stdout 不一致")
	}

	failOut := filepath.Join(dir, "fail.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", filepath.Join(dir, "missing.json"),
		"--head", "../../configs/schemes/scheme-a.json",
		"--out", failOut,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("失败时应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
	if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
		t.Fatalf("失败时残留临时文件: %v", leftover)
	}
}

func TestDiffSchemeCLIPresetPairsAndFileMix(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-6u-dd",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对预设 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"preset:scheme-a",
		"preset:scheme-6u-dd",
		"scheme-a",
		"scheme-6u-dd",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
		"未运行仿真求解",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设对预设 stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head", "../../configs/schemes/scheme-a.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对本地文件 exit %d\n%s", code, stderr.String())
	}
	var mixed map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &mixed); err != nil {
		t.Fatal(err)
	}
	base, _ := mixed["base"].(map[string]any)
	head, _ := mixed["head"].(map[string]any)
	if base["path"] != "preset:scheme-a" {
		t.Fatalf("基线来源 = %#v", base["path"])
	}
	if head["path"] != "../../configs/schemes/scheme-a.json" {
		t.Fatalf("对照路径 = %#v", head["path"])
	}
	if mixed["identical"] != true {
		t.Fatalf("同一方案预设与文件应 identical，得到 %#v", mixed["identical"])
	}
}

func TestDiffSchemeCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	cases := [][]string{
		{"diff-scheme", "--base", "../../configs/schemes/scheme-a.json", "--base-preset", "scheme-a", "--head", "../../configs/schemes/scheme-b.json", "--out", out},
		{"diff-scheme", "--base", "../../configs/schemes/scheme-a.json", "--head", "../../configs/schemes/scheme-b.json", "--head-preset", "scheme-b", "--out", out},
		{"diff-scheme", "--base-preset", "scheme-a", "--out", out},
		{"diff-scheme", "--head-preset", "scheme-b", "--out", out},
		{"diff-scheme", "--base-preset", "scheme-unknown", "--head-preset", "scheme-a", "--out", out},
		{"diff-scheme", "--base-preset", "a", "--head-preset", "scheme-b", "--out", out},
		{"diff-scheme", "--base-preset", "", "--head-preset", "scheme-b", "--out", out},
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
}

func TestDiffSchemeCLIPathModeByteCompatible(t *testing.T) {
	var mdOut, mdErr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
	}, &mdOut, &mdErr)
	if code != 0 {
		t.Fatalf("路径模式 markdown exit %d\n%s", code, mdErr.String())
	}
	if !strings.Contains(mdOut.String(), "- 基线路径: `../../configs/schemes/scheme-a.json`") {
		t.Fatalf("路径模式应保留原路径标签:\n%s", mdOut.String())
	}
	if strings.Contains(mdOut.String(), "preset:") {
		t.Fatal("路径模式不应写入 preset: 标签")
	}

	var jsOut, jsErr bytes.Buffer
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &jsOut, &jsErr)
	if code != 0 {
		t.Fatalf("路径模式 json exit %d\n%s", code, jsErr.String())
	}
	if !strings.Contains(jsOut.String(), `"path": "../../configs/schemes/scheme-a.json"`) {
		t.Fatalf("路径模式 JSON 应保留原路径:\n%s", jsOut.String())
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"diff-scheme", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("--help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--base-preset") || !strings.Contains(helpOut.String(), "--head-preset") {
		t.Fatalf("--help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestDiffSchemeCLIPresetOutWrites(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "preset-diff.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("预设 --out 文件与 stdout 不一致")
	}
}
