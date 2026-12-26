package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReferenceEclipseCLI(t *testing.T) {
	reference := "../../configs/reference/orekit-eclipse-umbra.json"
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"reference-eclipse",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--reference", reference,
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat reference-eclipse",
		"frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"published_eclipse_duration_s: 0.000000",
		"reference_eclipse_duration_s: 0.000000",
		"difference_reference_minus_published_s: 0.000000",
		"unchanged_quantities: none",
		"temperature: not_in_this_report",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	stdout.Reset()
	code = Execute([]string{
		"reference-eclipse",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--reference", reference,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text = stdout.String()
	for _, want := range []string{
		"published_eclipse_duration_s: 2062.580341",
		"reference_eclipse_duration_s: 2053.227009",
		"difference_reference_minus_published_s: -9.353332",
		"setup_check_role: not_published",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"compare", "--a", "../../configs/schemes/scheme-a.json", "--b", "../../configs/schemes/scheme-b.json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatal(stderr.String())
	}
	if strings.Contains(stdout.String(), "reference_only") || strings.Contains(stdout.String(), "conical_umbra") {
		t.Fatal("默认对照不该出现参考标记")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"reference-eclipse",
		"--scheme", "../../configs/schemes/scheme-solar-declination.json",
		"--reference", reference,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("赤纬不同的方案应被拒绝，stdout=%q stderr=%s", stdout.String(), stderr.String())
	}

	body, err := os.ReadFile(reference)
	if err != nil {
		t.Fatal(err)
	}
	body[20] ^= 0x01
	tampered := filepath.Join(t.TempDir(), "tampered.json")
	if err := os.WriteFile(tampered, body, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"reference-eclipse",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--reference", tampered,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("改过的夹具应被拒绝，stdout=%q stderr=%s", stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"reference-eclipse", "--scheme", "../../configs/schemes/scheme-a.json"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参考路径应退出 2，code=%d stdout=%q", code, stdout.String())
	}
}

func TestReferenceEclipseCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	reference := "../../configs/reference/orekit-eclipse-umbra.json"
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{"reference-eclipse", "--scheme", path, "--reference", reference}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{"reference-eclipse", "--preset", id, "--reference", reference}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s --preset 退出码 %d 应与 --scheme 的 %d 一致", id, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset stdout 应与 --scheme 磁盘文件逐字节一致", id)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s --preset stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", id, fileErr.String(), presetErr.String())
		}
		switch id {
		case "scheme-a", "scheme-b":
			if fileCode != 0 || fileErr.Len() != 0 {
				t.Fatalf("%s 应成功 exit %d\n%s", id, fileCode, fileErr.String())
			}
			for _, want := range []string{"simulated", "unverified", "role: reference_only", "energy_ledger: not_rewritten"} {
				if !strings.Contains(fileOut.String(), want) {
					t.Fatalf("%s 缺少 %q\n%s", id, want, fileOut.String())
				}
			}
		default:
			if fileCode == 0 || fileOut.Len() != 0 || !strings.Contains(fileErr.String(), "拒绝输入") || !strings.Contains(fileErr.String(), "这份参考夹具没有这一条轨道的记录") {
				t.Fatalf("%s 拒绝输出不对 stdout=%q stderr=%q", id, fileOut.String(), fileErr.String())
			}
		}
	}

	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	referencePath, err := filepath.Abs(reference)
	if err != nil {
		t.Fatal(err)
	}

	var baselineAOut, baselineAErr bytes.Buffer
	if code := Execute([]string{"reference-eclipse", "--scheme", schemeAPath, "--reference", referencePath}, &baselineAOut, &baselineAErr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineAErr.String())
	}
	var baselineBOut, baselineBErr bytes.Buffer
	if code := Execute([]string{"reference-eclipse", "--scheme", schemeBPath, "--reference", referencePath}, &baselineBOut, &baselineBErr); code != 0 {
		t.Fatalf("方案 B 基线 exit %d\n%s", code, baselineBErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"reference-eclipse", "--preset", "scheme-a", "--reference", referencePath}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 --preset scheme-a exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineAOut.String() {
		t.Fatal("跨目录 --preset scheme-a 输出应与 --scheme 方案 A 基线逐字节一致")
	}
	for _, want := range []string{"simulated", "unverified", "published_eclipse_duration_s: 0.000000"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("跨目录方案 A 缺少 %q", want)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"reference-eclipse", "--preset", "scheme-b", "--reference", referencePath}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 --preset scheme-b exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineBOut.String() {
		t.Fatal("跨目录 --preset scheme-b 输出应与 --scheme 方案 B 基线逐字节一致")
	}
	for _, want := range []string{"simulated", "unverified", "difference_reference_minus_published_s: -9.353332"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("跨目录方案 B 缺少 %q", want)
		}
	}
}

func TestReferenceEclipseCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	reference := "../../configs/reference/orekit-eclipse-umbra.json"
	cases := [][]string{
		{"reference-eclipse", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--reference", reference, "--out", out},
		{"reference-eclipse", "--reference", reference, "--out", out},
		{"reference-eclipse", "--preset", "scheme-unknown", "--reference", reference, "--out", out},
		{"reference-eclipse", "--preset", "a", "--reference", reference, "--out", out},
		{"reference-eclipse", "--preset", "", "--reference", reference, "--out", out},
		{"reference-eclipse", "--preset", "scheme-a", "--out", out},
		{"reference-eclipse", "--preset", "scheme-a", "--reference", reference, "extra", "--out", out},
		{"reference-eclipse", "--scheme", "../../configs/schemes/scheme-a.json", "--reference", reference, "--unknown", "--out", out},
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

	kept := filepath.Join(dir, "kept.txt")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"reference-eclipse", "--preset", "scheme-unknown", "--reference", reference, "--out", kept}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知预设应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("未知预设改写了已有 --out")
	}

	var unknownOut, unknownErr bytes.Buffer
	if code := Execute([]string{"reference-eclipse", "--preset", "scheme-unknown", "--reference", reference}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"reference-eclipse", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("reference-eclipse --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("reference-eclipse --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestLaunchConstraintCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-match.json"}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "injection_consistency: consistent") || !strings.Contains(stdout.String(), "mass_source: assumed") {
		t.Fatalf("一致报告不对\n%s", stdout.String())
	}
	stdout.Reset()
	code = Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-mismatch.json"}, &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), "injection_consistency: inconsistent") || !strings.Contains(stdout.String(), "scheme_altitude_m: 500000.000000") {
		t.Fatalf("不一致报告不对 exit %d\n%s", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-a.json"}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("没有发射约束的方案应被拒绝，stdout=%q stderr=%s", stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	code = Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-a.json", "--out", out}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("拒绝后仍写出了结果 code=%d", code)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"launch-constraint"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺方案路径应退出 2，code=%d stdout=%q", code, stdout.String())
	}
}

func TestLaunchConstraintCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{"launch-constraint", "--scheme", path}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{"launch-constraint", "--preset", id}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s --preset 退出码 %d 应与 --scheme 的 %d 一致", id, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset stdout 应与 --scheme 磁盘文件逐字节一致", id)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s --preset stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", id, fileErr.String(), presetErr.String())
		}
		if fileCode == 0 {
			t.Fatalf("%s 当前没有发射约束，不应成功", id)
		}
		if fileOut.Len() != 0 || !strings.Contains(fileErr.String(), "拒绝输入") || !strings.Contains(fileErr.String(), "方案没有已发表的发射约束") {
			t.Fatalf("%s 拒绝输出不对 stdout=%q stderr=%q", id, fileOut.String(), fileErr.String())
		}
	}

	var matchOut, matchErr bytes.Buffer
	if code := Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-match.json"}, &matchOut, &matchErr); code != 0 {
		t.Fatalf("一致方案 exit %d\n%s", code, matchErr.String())
	}
	for _, want := range []string{"simulated", "unverified", "injection_consistency: consistent", "这不是火箭飞行，也不是运载选型。"} {
		if !strings.Contains(matchOut.String(), want) {
			t.Fatalf("一致方案缺少 %q", want)
		}
	}

	var baselineOut, baselineErr bytes.Buffer
	baselineCode := Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-a.json"}, &baselineOut, &baselineErr)
	if baselineCode == 0 {
		t.Fatal("方案 A 没有发射约束，应拒绝")
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"launch-constraint", "--preset", "scheme-a"}, &stdout, &stderr)
	if code != baselineCode {
		t.Fatalf("跨目录 --preset exit %d 应与方案 A 基线 %d 一致\n%s", code, baselineCode, stderr.String())
	}
	if stdout.String() != baselineOut.String() {
		t.Fatal("跨目录 --preset stdout 应与方案 A 基线逐字节一致")
	}
	if stderr.String() != baselineErr.String() {
		t.Fatalf("跨目录 --preset stderr 应与方案 A 基线逐字节一致\nbaseline=%q\ngot=%q", baselineErr.String(), stderr.String())
	}

	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"launch-constraint", "--preset", "scheme-a", "--out", out}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("拒绝后仍写出了结果 code=%d", code)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}
}

func TestLaunchConstraintCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-match.json", "--preset", "scheme-a", "--out", out},
		{"launch-constraint", "--out", out},
		{"launch-constraint", "--preset", "scheme-unknown", "--out", out},
		{"launch-constraint", "--preset", "a", "--out", out},
		{"launch-constraint", "--preset", "", "--out", out},
		{"launch-constraint", "--preset", "scheme-a", "extra", "--out", out},
		{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-match.json", "--unknown", "--out", out},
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

	var unknownOut, unknownErr bytes.Buffer
	if code := Execute([]string{"launch-constraint", "--preset", "scheme-unknown"}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code := Execute([]string{"launch-constraint", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("launch-constraint --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("launch-constraint --help 未同步预设标志:\n%s", helpOut.String())
	}
}
