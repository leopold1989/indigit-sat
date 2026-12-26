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

func TestCoverageCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--access", "../../configs/access/imaging-access-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--access", "../../configs/access/imaging-access-b.json",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat coverage\n",
		"same_target: true",
		"revisit_interval_s: missing",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
		"lighting_verdict: target_eclipse",
		"coverage: covered",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("覆盖报告缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "power_margin") {
		t.Fatal("覆盖报告进入了功率账")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"coverage",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--access", "../../configs/access/imaging-access-b.json",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("只有一份访问应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	code = Execute([]string{
		"coverage",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--access", "../../configs/access/imaging-access-b.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--access", "../../configs/access/imaging-access-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("方案与访问不一致时应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}
}

func TestCoverageCLIPresetMatchesSchemeFiles(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	accessA := "../../configs/access/imaging-access-a.json"
	accessB := "../../configs/access/imaging-access-b.json"

	var fileOut, fileErr bytes.Buffer
	fileCode := Execute([]string{
		"coverage",
		"--scheme", schemeA,
		"--access", accessA,
		"--scheme", schemeB,
		"--access", accessB,
	}, &fileOut, &fileErr)
	if fileCode != 0 || fileErr.Len() != 0 {
		t.Fatalf("磁盘覆盖 exit %d\n%s", fileCode, fileErr.String())
	}

	var presetOut, presetErr bytes.Buffer
	presetCode := Execute([]string{
		"coverage",
		"--preset", "scheme-a",
		"--access", accessA,
		"--preset", "scheme-b",
		"--access", accessB,
	}, &presetOut, &presetErr)
	if presetCode != fileCode {
		t.Fatalf("预设覆盖退出码 %d 应与 --scheme 的 %d 一致", presetCode, fileCode)
	}
	if fileOut.String() != presetOut.String() {
		t.Fatal("预设覆盖 stdout 应与 --scheme 磁盘文件逐字节一致")
	}
	if fileErr.String() != presetErr.String() {
		t.Fatalf("预设覆盖 stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", fileErr.String(), presetErr.String())
	}
	text := presetOut.String()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"revisit_interval_s: missing",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设覆盖缺少 %q\n%s", want, text)
		}
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/coverage.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != presetOut.String() {
		t.Fatal("预设覆盖应与已发表夹具逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-coverage.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-a",
		"--access", accessA,
		"--preset", "scheme-b",
		"--access", accessB,
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || string(body) != fileOut.String() {
		t.Fatal("预设 --out 应与 stdout 及磁盘 --scheme 输出逐字节一致")
	}
}

func TestCoverageCLIMixedPresetAndSchemeKeepsOrder(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	accessA := "../../configs/access/imaging-access-a.json"
	accessB := "../../configs/access/imaging-access-b.json"

	var mixedOut, mixedErr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-b",
		"--access", accessB,
		"--scheme", schemeA,
		"--access", accessA,
	}, &mixedOut, &mixedErr)
	if code != 0 {
		t.Fatalf("混排 exit %d\n%s", code, mixedErr.String())
	}

	var fileOut, fileErr bytes.Buffer
	code = Execute([]string{
		"coverage",
		"--scheme", schemeB,
		"--access", accessB,
		"--scheme", schemeA,
		"--access", accessA,
	}, &fileOut, &fileErr)
	if code != 0 {
		t.Fatalf("文件顺序 exit %d\n%s", code, fileErr.String())
	}
	if mixedOut.String() != fileOut.String() {
		t.Fatal("混排 --preset/--scheme 应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
	text := mixedOut.String()
	firstB := strings.Index(text, "scheme_id: scheme-b")
	firstA := strings.Index(text, "scheme_id: scheme-a")
	if firstB < 0 || firstA < 0 || firstB > firstA {
		t.Fatalf("混排覆盖未保持输入顺序\n%s", text)
	}

	var interleavedOut, interleavedErr bytes.Buffer
	code = Execute([]string{
		"coverage",
		"--access", accessB,
		"--preset", "scheme-b",
		"--access", accessA,
		"--scheme", schemeA,
	}, &interleavedOut, &interleavedErr)
	if code != 0 {
		t.Fatalf("交错 --access 混排 exit %d\n%s", code, interleavedErr.String())
	}
	if interleavedOut.String() != fileOut.String() {
		t.Fatal("第 n 个来源仍应配第 n 个 --access，即使 --access 与来源交错出现")
	}
}

func TestCoverageCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	accessAPath, err := filepath.Abs("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	accessBPath, err := filepath.Abs("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}

	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"coverage",
		"--scheme", schemeAPath,
		"--access", accessAPath,
		"--scheme", schemeBPath,
		"--access", accessBPath,
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线覆盖 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-a",
		"--access", accessAPath,
		"--preset", "scheme-b",
		"--access", accessBPath,
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨工作目录预设覆盖 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设覆盖应与 --scheme 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"coverage",
		"--preset", "scheme-6u-dd",
		"--access", accessAPath,
		"--preset", "scheme-b",
		"--access", accessBPath,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入: scheme_id: 与方案 id 不一致") {
		t.Fatalf("跨目录 6U 预设应保持 scheme_id 拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestCoverageCLIKeepsSixUAccessBindingAndDuplicateRejection(t *testing.T) {
	accessA := "../../configs/access/imaging-access-a.json"
	accessB := "../../configs/access/imaging-access-b.json"
	for _, id := range []string{"scheme-6u-dd", "scheme-6u-am"} {
		path := "../../configs/schemes/" + id + ".json"
		for _, access := range []string{accessA, accessB} {
			pairPreset := "scheme-b"
			pairAccess := accessB
			if access == accessB {
				pairPreset = "scheme-a"
				pairAccess = accessA
			}
			var fileOut, fileErr bytes.Buffer
			fileCode := Execute([]string{
				"coverage",
				"--scheme", path,
				"--access", access,
				"--scheme", "../../configs/schemes/" + pairPreset + ".json",
				"--access", pairAccess,
			}, &fileOut, &fileErr)
			var presetOut, presetErr bytes.Buffer
			presetCode := Execute([]string{
				"coverage",
				"--preset", id,
				"--access", access,
				"--preset", pairPreset,
				"--access", pairAccess,
			}, &presetOut, &presetErr)
			if fileCode != presetCode {
				t.Fatalf("%s 配 %s 退出码 %d 应与磁盘 JSON 的 %d 一致", id, access, presetCode, fileCode)
			}
			if fileOut.String() != presetOut.String() {
				t.Fatalf("%s 配 %s stdout 应与磁盘 JSON 逐字节一致", id, access)
			}
			if fileErr.String() != presetErr.String() {
				t.Fatalf("%s 配 %s stderr 应与磁盘 JSON 逐字节一致\nfile=%q\npreset=%q", id, access, fileErr.String(), presetErr.String())
			}
			if fileCode != 1 || fileOut.Len() != 0 || !strings.Contains(fileErr.String(), "拒绝输入: scheme_id: 与方案 id 不一致") {
				t.Fatalf("%s 配 %s 应保持 scheme_id 拒绝，code=%d stdout=%q stderr=%q", id, access, fileCode, fileOut.String(), fileErr.String())
			}
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-a",
		"--access", accessA,
		"--preset", "scheme-a",
		"--access", accessA,
		"--out", out,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "同一份覆盖报告里方案不能重复") {
		t.Fatalf("重复方案应保持既有拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("重复方案拒绝时不应写出 --out")
	}
}

func TestCoverageCLIRejectsPresetFlagErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	accessA := "../../configs/access/imaging-access-a.json"
	accessB := "../../configs/access/imaging-access-b.json"
	cases := [][]string{
		{"coverage", "--preset", "scheme-a", "--access", accessA, "--out", out},
		{"coverage", "--preset", "scheme-unknown", "--access", accessA, "--preset", "scheme-b", "--access", accessB, "--out", out},
		{"coverage", "--preset", "a", "--access", accessA, "--preset", "scheme-b", "--access", accessB, "--out", out},
		{"coverage", "--preset", "", "--access", accessA, "--preset", "scheme-b", "--access", accessB, "--out", out},
		{"coverage", "--preset", "scheme-a", "--preset", "scheme-b", "--out", out},
		{"coverage", "--preset", "scheme-a", "--access", accessA, "--preset", "scheme-b", "--out", out},
		{"coverage", "--preset", "scheme-a", "--access", accessA, "--access", accessB, "--out", out},
		{"coverage", "--scheme", "../../configs/schemes/scheme-a.json", "--access", accessA, "--preset", "scheme-b", "--access", accessB, "extra", "--out", out},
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
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-unknown",
		"--access", accessA,
		"--preset", "scheme-b",
		"--access", accessB,
		"--out", kept,
	}, &stdout, &stderr)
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
	if code := Execute([]string{
		"coverage",
		"--preset", "scheme-unknown",
		"--access", accessA,
		"--preset", "scheme-b",
		"--access", accessB,
	}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"coverage", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("coverage --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("coverage --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestISLCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat isl\n",
		"role: geometric_isl",
		"epoch: missing",
		"psi_source: assumed",
		"catalog: not_ingested",
		"next_pass: not_predicted",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
		"frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
		"range_m: 8903637.954640",
		"earth_occulted: true",
		"geometric_los: occulted",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("星间视线缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "power_margin") {
		t.Fatal("星间视线进入了功率账")
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/isl.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != text {
		t.Fatal("isl.txt 与 sat isl 原文不一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"isl", "--scheme", "../../configs/schemes/scheme-a.json"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("只有一份方案应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	code = Execute([]string{
		"isl",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/missing-scheme.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("缺文件时应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}
}

func TestISLCLIPresetMatchesSchemeFiles(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"

	var fileOut, fileErr bytes.Buffer
	fileCode := Execute([]string{
		"isl",
		"--scheme", schemeA,
		"--scheme", schemeB,
	}, &fileOut, &fileErr)
	if fileCode != 0 || fileErr.Len() != 0 {
		t.Fatalf("磁盘星间视线 exit %d\n%s", fileCode, fileErr.String())
	}

	var presetOut, presetErr bytes.Buffer
	presetCode := Execute([]string{
		"isl",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
	}, &presetOut, &presetErr)
	if presetCode != fileCode {
		t.Fatalf("预设星间视线退出码 %d 应与 --scheme 的 %d 一致", presetCode, fileCode)
	}
	if fileOut.String() != presetOut.String() {
		t.Fatal("预设星间视线 stdout 应与 --scheme 磁盘文件逐字节一致")
	}
	if fileErr.String() != presetErr.String() {
		t.Fatalf("预设星间视线 stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", fileErr.String(), presetErr.String())
	}
	text := presetOut.String()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"epoch: missing",
		"psi_source: assumed",
		"catalog: not_ingested",
		"next_pass: not_predicted",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
		"range_m: 8903637.954640",
		"geometric_los: occulted",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设星间视线缺少 %q\n%s", want, text)
		}
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/isl.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != presetOut.String() {
		t.Fatal("预设星间视线应与已发表夹具逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-isl.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || string(body) != fileOut.String() {
		t.Fatal("预设 --out 应与 stdout 及磁盘 --scheme 输出逐字节一致")
	}
}

func TestISLCLIMixedPresetAndSchemeKeepsOrder(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	schemeDD := "../../configs/schemes/scheme-6u-dd.json"

	var mixedOut, mixedErr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--preset", "scheme-b",
		"--scheme", schemeA,
	}, &mixedOut, &mixedErr)
	if code != 0 {
		t.Fatalf("混排 exit %d\n%s", code, mixedErr.String())
	}

	var fileOut, fileErr bytes.Buffer
	code = Execute([]string{
		"isl",
		"--scheme", schemeB,
		"--scheme", schemeA,
	}, &fileOut, &fileErr)
	if code != 0 {
		t.Fatalf("文件顺序 exit %d\n%s", code, fileErr.String())
	}
	if mixedOut.String() != fileOut.String() {
		t.Fatal("混排 --preset/--scheme 应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
	text := mixedOut.String()
	firstB := strings.Index(text, "scheme_id: scheme-b")
	firstA := strings.Index(text, "scheme_id: scheme-a")
	if firstB < 0 || firstA < 0 || firstB > firstA {
		t.Fatalf("混排星间视线未保持输入顺序\n%s", text)
	}

	var threeMixedOut, threeMixedErr bytes.Buffer
	code = Execute([]string{
		"isl",
		"--scheme", schemeA,
		"--preset", "scheme-b",
		"--scheme", schemeDD,
	}, &threeMixedOut, &threeMixedErr)
	if code != 0 {
		t.Fatalf("三份混排 exit %d\n%s", code, threeMixedErr.String())
	}
	var threeFileOut, threeFileErr bytes.Buffer
	code = Execute([]string{
		"isl",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--scheme", schemeDD,
	}, &threeFileOut, &threeFileErr)
	if code != 0 {
		t.Fatalf("三份磁盘 exit %d\n%s", code, threeFileErr.String())
	}
	if threeMixedOut.String() != threeFileOut.String() {
		t.Fatal("三份混排应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
}

func TestISLCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}

	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"isl",
		"--scheme", schemeAPath,
		"--scheme", schemeBPath,
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线星间视线 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨工作目录预设星间视线 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设星间视线应与 --scheme 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"isl",
		"--preset", "scheme-6u-dd",
		"--preset", "scheme-6u-am",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 6U 预设星间视线 exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "scheme_id: scheme-6u-dd") || !strings.Contains(stdout.String(), "scheme_id: scheme-6u-am") {
		t.Fatalf("跨目录 6U 预设星间视线缺少方案编号\n%s", stdout.String())
	}
}

func TestISLCLIKeepsSixUDiskMatchAndDuplicateRejection(t *testing.T) {
	pairs := [][2]string{
		{"scheme-a", "scheme-6u-dd"},
		{"scheme-6u-dd", "scheme-6u-am"},
		{"scheme-a", "scheme-6u-am"},
		{"scheme-b", "scheme-6u-dd"},
	}
	for _, pair := range pairs {
		left, right := pair[0], pair[1]
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{
			"isl",
			"--scheme", "../../configs/schemes/" + left + ".json",
			"--scheme", "../../configs/schemes/" + right + ".json",
		}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{
			"isl",
			"--preset", left,
			"--preset", right,
		}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s 配 %s 退出码 %d 应与磁盘 JSON 的 %d 一致", left, right, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s 配 %s stdout 应与磁盘 JSON 逐字节一致", left, right)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s 配 %s stderr 应与磁盘 JSON 逐字节一致\nfile=%q\npreset=%q", left, right, fileErr.String(), presetErr.String())
		}
		if fileCode != 0 || fileErr.Len() != 0 {
			t.Fatalf("%s 配 %s 应成功，code=%d stdout=%q stderr=%q", left, right, fileCode, fileOut.String(), fileErr.String())
		}
		if !strings.Contains(presetOut.String(), "scheme_id: "+left) || !strings.Contains(presetOut.String(), "scheme_id: "+right) {
			t.Fatalf("%s 配 %s 报告缺少方案编号\n%s", left, right, presetOut.String())
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--preset", "scheme-a",
		"--preset", "scheme-a",
		"--out", out,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入: scheme_id: 同一份星间视线报告里方案不能重复") {
		t.Fatalf("重复方案应保持既有拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("重复方案拒绝时不应写出 --out")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"isl",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || stderr.String() != "拒绝输入: scheme_id: 同一份星间视线报告里方案不能重复\n" {
		t.Fatalf("既有 --scheme 重复拒绝应保持原样，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestISLCLIRejectsPresetFlagErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"isl", "--preset", "scheme-a", "--out", out},
		{"isl", "--preset", "scheme-unknown", "--preset", "scheme-b", "--out", out},
		{"isl", "--preset", "a", "--preset", "scheme-b", "--out", out},
		{"isl", "--preset", "", "--preset", "scheme-b", "--out", out},
		{"isl", "--preset", "scheme-a", "--preset", "scheme-b", "--preset", "scheme-6u-dd", "--preset", "scheme-6u-am", "--out", out},
		{"isl", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-b", "extra", "--out", out},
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
	code := Execute([]string{
		"isl",
		"--preset", "scheme-unknown",
		"--preset", "scheme-b",
		"--out", kept,
	}, &stdout, &stderr)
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
	if code := Execute([]string{
		"isl",
		"--preset", "scheme-unknown",
		"--preset", "scheme-b",
	}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"isl", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("isl --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("isl --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestValidationRecordCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat validation-record\n",
		"role: validation_inventory",
		"sat_req_007: not_satisfied",
		"stage_f_exit: not_met",
		"accuracy_gate: pending_owner_and_domain_review",
		"literature_role: input",
		"calibration_set: none",
		"independent_validation_set: none",
		"reference_measurement: missing",
		"error: missing",
		"uncertainty: missing",
		"authorized_factors: unchanged",
		"energy_ledger: not_rewritten",
		"orbit_inputs: not_rewritten",
		"frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
		"array_temperature_envelope_low_k\tK\tmissing\tsimulated\tunverified\tmissing\tmissing\tmissing\tmissing\tmissing",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("验证清单缺少 %q", want)
		}
	}
	if strings.Contains(text, "measured") || strings.Contains(text, "2053.227009") || strings.Contains(text, "sat_req_007: satisfied") {
		t.Fatal("验证清单写成了测量、地影参考或已满足")
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/validation-record.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != text {
		t.Fatal("validation-record.txt 与 sat validation-record 原文不一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validation-record"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("没有方案应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	code = Execute([]string{
		"validation-record",
		"--scheme", "../../configs/schemes/missing-scheme.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("缺文件时应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}
}

func TestValidationRecordCLIPresetMatchesSchemeFiles(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"

	var fileOut, fileErr bytes.Buffer
	fileCode := Execute([]string{
		"validation-record",
		"--scheme", schemeA,
		"--scheme", schemeB,
	}, &fileOut, &fileErr)
	if fileCode != 0 || fileErr.Len() != 0 {
		t.Fatalf("磁盘验证台账 exit %d\n%s", fileCode, fileErr.String())
	}

	var presetOut, presetErr bytes.Buffer
	presetCode := Execute([]string{
		"validation-record",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
	}, &presetOut, &presetErr)
	if presetCode != fileCode {
		t.Fatalf("预设验证台账退出码 %d 应与 --scheme 的 %d 一致", presetCode, fileCode)
	}
	if fileOut.String() != presetOut.String() {
		t.Fatal("预设验证台账 stdout 应与 --scheme 磁盘文件逐字节一致")
	}
	if fileErr.String() != presetErr.String() {
		t.Fatalf("预设验证台账 stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", fileErr.String(), presetErr.String())
	}
	text := presetOut.String()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"sat_req_007: not_satisfied",
		"stage_f_exit: not_met",
		"reference_measurement: missing",
		"error: missing",
		"uncertainty: missing",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设验证台账缺少 %q\n%s", want, text)
		}
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/validation-record.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != presetOut.String() {
		t.Fatal("预设验证台账应与已发表夹具逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-validation-record.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || string(body) != fileOut.String() {
		t.Fatal("预设 --out 应与 stdout 及磁盘 --scheme 输出逐字节一致")
	}
}

func TestValidationRecordCLIMixedPresetAndSchemeKeepsOrder(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	schemeDD := "../../configs/schemes/scheme-6u-dd.json"

	var mixedOut, mixedErr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-b",
		"--scheme", schemeA,
	}, &mixedOut, &mixedErr)
	if code != 0 {
		t.Fatalf("混排 exit %d\n%s", code, mixedErr.String())
	}

	var fileOut, fileErr bytes.Buffer
	code = Execute([]string{
		"validation-record",
		"--scheme", schemeB,
		"--scheme", schemeA,
	}, &fileOut, &fileErr)
	if code != 0 {
		t.Fatalf("文件顺序 exit %d\n%s", code, fileErr.String())
	}
	if mixedOut.String() != fileOut.String() {
		t.Fatal("混排 --preset/--scheme 应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
	text := mixedOut.String()
	firstB := strings.Index(text, "scheme_id: scheme-b")
	firstA := strings.Index(text, "scheme_id: scheme-a")
	if firstB < 0 || firstA < 0 || firstB > firstA {
		t.Fatalf("混排验证台账未保持输入顺序\n%s", text)
	}

	var threeMixedOut, threeMixedErr bytes.Buffer
	code = Execute([]string{
		"validation-record",
		"--scheme", schemeA,
		"--preset", "scheme-b",
		"--scheme", schemeDD,
	}, &threeMixedOut, &threeMixedErr)
	if code != 0 {
		t.Fatalf("三份混排 exit %d\n%s", code, threeMixedErr.String())
	}
	var threeFileOut, threeFileErr bytes.Buffer
	code = Execute([]string{
		"validation-record",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--scheme", schemeDD,
	}, &threeFileOut, &threeFileErr)
	if code != 0 {
		t.Fatalf("三份磁盘 exit %d\n%s", code, threeFileErr.String())
	}
	if threeMixedOut.String() != threeFileOut.String() {
		t.Fatal("三份混排应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
}

func TestValidationRecordCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}

	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"validation-record",
		"--scheme", schemeAPath,
		"--scheme", schemeBPath,
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线验证台账 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨工作目录预设验证台账 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设验证台账应与 --scheme 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"validation-record",
		"--preset", "scheme-6u-dd",
		"--preset", "scheme-6u-am",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 6U 预设验证台账 exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "scheme_id: scheme-6u-dd") || !strings.Contains(stdout.String(), "scheme_id: scheme-6u-am") {
		t.Fatalf("跨目录 6U 预设验证台账缺少方案编号\n%s", stdout.String())
	}
}

func TestValidationRecordCLIKeepsSixUDiskMatchAndDuplicateRejection(t *testing.T) {
	cases := [][]string{
		{"scheme-6u-dd"},
		{"scheme-6u-am"},
		{"scheme-a", "scheme-6u-dd"},
		{"scheme-6u-dd", "scheme-6u-am"},
		{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"},
	}
	for _, ids := range cases {
		fileArgs := []string{"validation-record"}
		presetArgs := []string{"validation-record"}
		for _, id := range ids {
			fileArgs = append(fileArgs, "--scheme", "../../configs/schemes/"+id+".json")
			presetArgs = append(presetArgs, "--preset", id)
		}
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute(fileArgs, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute(presetArgs, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%v 退出码 %d 应与磁盘 JSON 的 %d 一致", ids, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%v stdout 应与磁盘 JSON 逐字节一致", ids)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%v stderr 应与磁盘 JSON 逐字节一致\nfile=%q\npreset=%q", ids, fileErr.String(), presetErr.String())
		}
		if fileCode != 0 || fileErr.Len() != 0 {
			t.Fatalf("%v 应成功，code=%d stdout=%q stderr=%q", ids, fileCode, fileOut.String(), fileErr.String())
		}
		for _, id := range ids {
			if !strings.Contains(presetOut.String(), "scheme_id: "+id) {
				t.Fatalf("%v 台账缺少方案编号 %s\n%s", ids, id, presetOut.String())
			}
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-a",
		"--preset", "scheme-a",
		"--out", out,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入: scheme_id: 同一份验证清单里方案不能重复") {
		t.Fatalf("重复方案应保持既有拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("重复方案拒绝时不应写出 --out")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"validation-record",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || stderr.String() != "拒绝输入: scheme_id: 同一份验证清单里方案不能重复\n" {
		t.Fatalf("既有 --scheme 重复拒绝应保持原样，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestValidationRecordCLIRejectsPresetFlagErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"validation-record", "--out", out},
		{"validation-record", "--preset", "scheme-unknown", "--out", out},
		{"validation-record", "--preset", "a", "--out", out},
		{"validation-record", "--preset", "", "--out", out},
		{"validation-record", "--preset", "scheme-a", "extra", "--out", out},
		{"validation-record", "--scheme", "../../configs/schemes/scheme-a.json", "extra", "--out", out},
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
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-unknown",
		"--out", kept,
	}, &stdout, &stderr)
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
	if code := Execute([]string{
		"validation-record",
		"--preset", "scheme-unknown",
	}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var extraOut, extraErr bytes.Buffer
	code = Execute([]string{
		"validation-record",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"extra",
	}, &extraOut, &extraErr)
	if code != 2 || extraOut.Len() != 0 || extraErr.String() != "拒绝输入: validation-record 不接受多余参数\n" {
		t.Fatalf("既有多余参数拒绝应保持原样，code=%d stdout=%q stderr=%q", code, extraOut.String(), extraErr.String())
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"validation-record", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("validation-record --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("validation-record --help 未同步预设标志:\n%s", helpOut.String())
	}
}
