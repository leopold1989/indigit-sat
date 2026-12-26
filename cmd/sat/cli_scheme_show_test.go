package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShowSchemeCLIFileAndPresetModes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("方案 A 文件模式 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"方案摘要与冻结身份卡",
		"scheme-a",
		"方案 A",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"仅展示静态方案输入参数",
		"未运行仿真求解",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("方案 A stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("方案 B JSON exit %d\n%s", code, stderr.String())
	}
	var fileReport map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &fileReport); err != nil {
		t.Fatal(err)
	}
	if fileReport["scheme_id"] != "scheme-b" {
		t.Fatalf("方案 B scheme_id = %#v", fileReport["scheme_id"])
	}
	if fileReport["frozen_identity"] != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("方案 B 冻结身份 = %#v", fileReport["frozen_identity"])
	}

	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am", "scheme-3u-dd", "scheme-3u-am"}
	for _, preset := range presets {
		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{"show-scheme", "--preset", preset, "--format", "json"}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("preset %s exit %d\n%s", preset, code, stderr.String())
		}
		var presetReport map[string]any
		if err := json.Unmarshal(stdout.Bytes(), &presetReport); err != nil {
			t.Fatal(err)
		}
		if presetReport["scheme_id"] != preset || presetReport["source"] != preset || presetReport["source_kind"] != "preset" {
			t.Fatalf("preset %s JSON = %#v", preset, presetReport)
		}

		fileOut, fileErr := bytes.Buffer{}, bytes.Buffer{}
		code = Execute([]string{
			"show-scheme",
			"--scheme", "../../configs/schemes/" + preset + ".json",
			"--format", "json",
		}, &fileOut, &fileErr)
		if code != 0 {
			t.Fatalf("磁盘 %s exit %d\n%s", preset, code, fileErr.String())
		}
		var diskReport map[string]any
		if err := json.Unmarshal(fileOut.Bytes(), &diskReport); err != nil {
			t.Fatal(err)
		}
		if presetReport["source_sha256"] != diskReport["source_sha256"] {
			t.Fatalf("preset %s 源哈希 %v 与磁盘 %v 不一致", preset, presetReport["source_sha256"], diskReport["source_sha256"])
		}
		if presetReport["frozen_identity"] != diskReport["frozen_identity"] {
			t.Fatalf("preset %s 冻结身份 %v 与磁盘 %v 不一致", preset, presetReport["frozen_identity"], diskReport["frozen_identity"])
		}
	}
}

func TestShowSchemeCLIRejectsBadFlagsAndInvalidSchemes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"show-scheme"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--preset", "scheme-a",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("同时传入 --scheme 与 --preset 应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-scheme", "--preset", "scheme-unknown"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知 preset 应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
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
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"extra",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-scheme", "--scheme", missing}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("缺失文件应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	invalid := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-scheme", "--scheme", invalid}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("非法 JSON 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestShowSchemeCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "show.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"show-scheme",
		"--preset", "scheme-a",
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
		"show-scheme",
		"--scheme", filepath.Join(dir, "missing.json"),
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

func TestListPresetsCLIFormatsAndIdentities(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"list-presets"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("默认 text exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"内置预设方案索引",
		"scheme-a",
		"scheme-b",
		"scheme-6u-dd",
		"scheme-6u-am",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"总质量: missing",
		"仅展示内置静态预设方案元数据与冻结身份",
		"未运行仿真求解",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("默认 text 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-presets", "--format", "markdown"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, stderr.String())
	}
	md := stdout.String()
	if !strings.Contains(md, "# 内置预设方案索引") || !strings.Contains(md, "| preset_id |") {
		t.Fatalf("markdown 索引表不完整\n%s", md)
	}
	if !strings.Contains(md, "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") {
		t.Fatalf("markdown 缺少方案 A 冻结身份\n%s", md)
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-presets", "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	presets, ok := report["presets"].([]any)
	if !ok || len(presets) != 6 {
		t.Fatalf("json presets = %#v", report["presets"])
	}
	first, _ := presets[0].(map[string]any)
	second, _ := presets[1].(map[string]any)
	if first["preset_id"] != "scheme-a" || first["frozen_identity"] != "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("json 第一条 = %#v", first)
	}
	if second["preset_id"] != "scheme-b" || second["frozen_identity"] != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("json 第二条 = %#v", second)
	}
}

func TestListPresetsCLIRejectsBadFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"list-presets", "--format", "csv"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "text、markdown 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-presets", "extra"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}
}

func TestListPresetsCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "presets.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"list-presets",
		"--format", "markdown",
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

	failOut := filepath.Join(dir, "fail.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"list-presets",
		"--format", "xml",
		"--out", failOut,
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("失败时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
	if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
		t.Fatalf("失败时残留临时文件: %v", leftover)
	}
}

func TestRunCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am", "scheme-3u-dd", "scheme-3u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		if code := Execute([]string{"run", "--scheme", path}, &fileOut, &fileErr); code != 0 {
			t.Fatalf("%s --scheme exit %d\n%s", id, code, fileErr.String())
		}
		var presetOut, presetErr bytes.Buffer
		if code := Execute([]string{"run", "--preset", id}, &presetOut, &presetErr); code != 0 {
			t.Fatalf("%s --preset exit %d\n%s", id, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset 文本应与 --scheme 磁盘文件逐字节一致", id)
		}
		for _, want := range []string{"simulated", "unverified"} {
			if !strings.Contains(presetOut.String(), want) {
				t.Fatalf("%s --preset 缺少 %q", id, want)
			}
		}
	}

	var baselineOut, baselineErr bytes.Buffer
	if code := Execute([]string{"run", "--scheme", "../../configs/schemes/scheme-a.json"}, &baselineOut, &baselineErr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"run", "--preset", "scheme-a"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --preset exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineOut.String() {
		t.Fatal("跨目录 --preset 文本应与方案 A 基线逐字节一致")
	}

	out := filepath.Join(t.TempDir(), "run-preset.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"run", "--preset", "scheme-a", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--preset --out 文件与 stdout 不一致")
	}
}

func TestRunCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"run", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", out},
		{"run", "--out", out},
		{"run", "--preset", "scheme-unknown", "--out", out},
		{"run", "--preset", "a", "--out", out},
		{"run", "--preset", "", "--out", out},
		{"run", "--preset", "scheme-a", "extra", "--out", out},
		{"run", "--scheme", "../../configs/schemes/scheme-a.json", "--unknown", "--out", out},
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
	code := Execute([]string{"run", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("run --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("run --help 未同步预设标志:\n%s", helpOut.String())
	}
}
