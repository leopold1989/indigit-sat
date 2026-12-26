package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAccessCLIPublishesSequence(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "access.json")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"access",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--access", "../../configs/access/imaging-access-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		`"command": "sat access"`,
		`"scientific_status": "unverified"`,
		`"output_marking": "simulated"`,
		`"scheme_id": "scheme-b"`,
		`"node_kind": "ltan"`,
		`"footprint_resolution": "missing"`,
		`"source": "assumed"`,
		"几何可达，但目标在地影里，光照差",
		"not_orbit_average_ledger",
		"no epoch",
		"no 6-DOF integrator",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q", want)
		}
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != text {
		t.Fatal("写出的序列与 stdout 不一致")
	}
	committed, err := os.ReadFile("../../workbench/public/fixtures/imaging-access.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(committed) != text {
		t.Fatal("workbench 显示夹具不是 sat access 的输出")
	}
}

func TestAccessCLIRejectsWrongScheme(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "access.json")
	if err := os.WriteFile(out, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"access",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--access", "../../configs/access/imaging-access-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatal("方案编号不一致时不应发表序列")
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "kept" {
		t.Fatal("拒绝后改写了已有输出")
	}
}

func TestAccessCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	cases := []struct {
		preset string
		access string
		ok     bool
	}{
		{"scheme-a", "../../configs/access/imaging-access-a.json", true},
		{"scheme-b", "../../configs/access/imaging-access-b.json", true},
		{"scheme-6u-dd", "../../configs/access/imaging-access-a.json", false},
		{"scheme-6u-am", "../../configs/access/imaging-access-b.json", false},
	}
	for _, tc := range cases {
		path := "../../configs/schemes/" + tc.preset + ".json"
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{"access", "--scheme", path, "--access", tc.access}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{"access", "--preset", tc.preset, "--access", tc.access}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s --preset 退出码 %d 应与 --scheme 的 %d 一致", tc.preset, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset stdout 应与 --scheme 磁盘文件逐字节一致", tc.preset)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s --preset stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", tc.preset, fileErr.String(), presetErr.String())
		}
		if tc.ok {
			if fileCode != 0 || fileErr.Len() != 0 {
				t.Fatalf("%s 应成功 exit %d\n%s", tc.preset, fileCode, fileErr.String())
			}
			for _, want := range []string{`"scientific_status": "unverified"`, `"output_marking": "simulated"`, `"scheme_id": "` + tc.preset + `"`} {
				if !strings.Contains(fileOut.String(), want) {
					t.Fatalf("%s 缺少 %q\n%s", tc.preset, want, fileOut.String())
				}
			}
		} else {
			if fileCode != 1 || fileOut.Len() != 0 || !strings.Contains(fileErr.String(), "拒绝输入: scheme_id: 与方案 id 不一致") {
				t.Fatalf("%s 拒绝输出不对 stdout=%q stderr=%q code=%d", tc.preset, fileOut.String(), fileErr.String(), fileCode)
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
	accessAPath, err := filepath.Abs("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	accessBPath, err := filepath.Abs("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}

	var baselineAOut, baselineAErr bytes.Buffer
	if code := Execute([]string{"access", "--scheme", schemeAPath, "--access", accessAPath}, &baselineAOut, &baselineAErr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineAErr.String())
	}
	var baselineBOut, baselineBErr bytes.Buffer
	if code := Execute([]string{"access", "--scheme", schemeBPath, "--access", accessBPath}, &baselineBOut, &baselineBErr); code != 0 {
		t.Fatalf("方案 B 基线 exit %d\n%s", code, baselineBErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"access", "--preset", "scheme-a", "--access", accessAPath}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 --preset scheme-a exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineAOut.String() {
		t.Fatal("跨目录 --preset scheme-a 输出应与 --scheme 方案 A 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"access", "--preset", "scheme-b", "--access", accessBPath}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 --preset scheme-b exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineBOut.String() {
		t.Fatal("跨目录 --preset scheme-b 输出应与 --scheme 方案 B 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"access", "--preset", "scheme-6u-dd", "--access", accessAPath}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入: scheme_id: 与方案 id 不一致") {
		t.Fatalf("跨目录 6U 预设应保持 scheme_id 拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.json")
	kept := filepath.Join(dir, "kept.json")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"access", "--preset", "scheme-6u-dd", "--access", accessAPath, "--out", out}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("6U 拒绝应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("6U 拒绝时不应创建 --out")
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"access", "--preset", "scheme-6u-am", "--access", accessBPath, "--out", kept}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("6U 拒绝应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("6U 拒绝改写了已有 --out")
	}
}

func TestAccessCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.json")
	access := "../../configs/access/imaging-access-b.json"
	cases := [][]string{
		{"access", "--scheme", "../../configs/schemes/scheme-b.json", "--preset", "scheme-b", "--access", access, "--out", out},
		{"access", "--access", access, "--out", out},
		{"access", "--preset", "scheme-unknown", "--access", access, "--out", out},
		{"access", "--preset", "a", "--access", access, "--out", out},
		{"access", "--preset", "", "--access", access, "--out", out},
		{"access", "--preset", "scheme-b", "--out", out},
		{"access", "--scheme", "../../configs/schemes/scheme-b.json", "--out", out},
		{"access", "--preset", "scheme-b", "--access", access, "extra", "--out", out},
		{"access", "--scheme", "../../configs/schemes/scheme-b.json", "--access", access, "--unknown", "--out", out},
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

	kept := filepath.Join(dir, "kept.json")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"access", "--preset", "scheme-unknown", "--access", access, "--out", kept}, &stdout, &stderr)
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
	if code := Execute([]string{"access", "--preset", "scheme-unknown", "--access", access}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"access", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("access --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("access --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestCasesCLIListsAndApplies(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"cases"}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	list := stdout.String()
	for _, want := range []string{
		"indigit-sat cases",
		"scientific_status: unverified",
		"output_marking: simulated",
		"case_count: 3",
		"case\thottest\t最热\tscheme-a",
		"case\tcoldest\t最冷\tscheme-a",
		"case\tunpowered\t整轨断电\tscheme-b",
		"case_factor\tsunlit_load\tassumptions.sunlit_load_w.value\t0\tW\tassumed",
		"case_factor\teclipse_load\tassumptions.eclipse_load_w.value\t0\tW\tassumed",
	} {
		if !strings.Contains(list, want) {
			t.Fatalf("列表缺少 %q\n%s", want, list)
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "unpowered.txt")
	stdout.Reset()
	code = Execute([]string{
		"apply-case",
		"--case", "unpowered",
		"--base", "../../configs/schemes/scheme-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if stdout.String() == "" || !strings.Contains(stdout.String(), "difference_class: named_case") {
		t.Fatal("apply-case 没有发表命名工况")
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("写出的工况文本与 stdout 不一致")
	}

	kept := filepath.Join(dir, "kept.txt")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"apply-case",
		"--case", "unpowered",
		"--base", "../../configs/schemes/scheme-a.json",
		"--out", kept,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatal("方案 A 不应发表整轨断电")
	}
	if !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("stderr = %s", stderr.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("拒绝后改写了已有输出")
	}
}

func TestApplyCaseCLIPresetMatchesBaseFileAndWorksFromTempDir(t *testing.T) {
	success := []struct {
		preset string
		caseID string
	}{
		{"scheme-a", "hottest"},
		{"scheme-a", "coldest"},
		{"scheme-b", "unpowered"},
	}
	for _, item := range success {
		path := "../../configs/schemes/" + item.preset + ".json"
		var fileOut, fileErr bytes.Buffer
		if code := Execute([]string{"apply-case", "--case", item.caseID, "--base", path}, &fileOut, &fileErr); code != 0 {
			t.Fatalf("%s %s --base exit %d\n%s", item.preset, item.caseID, code, fileErr.String())
		}
		var presetOut, presetErr bytes.Buffer
		if code := Execute([]string{"apply-case", "--case", item.caseID, "--preset", item.preset}, &presetOut, &presetErr); code != 0 {
			t.Fatalf("%s %s --preset exit %d\n%s", item.preset, item.caseID, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s %s --preset 文本应与 --base 磁盘文件逐字节一致", item.preset, item.caseID)
		}
		for _, want := range []string{"simulated", "unverified", "difference_class: named_case"} {
			if !strings.Contains(presetOut.String(), want) {
				t.Fatalf("%s %s --preset 缺少 %q", item.preset, item.caseID, want)
			}
		}
	}

	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{"apply-case", "--case", "hottest", "--base", path}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{"apply-case", "--case", "hottest", "--preset", id}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s hottest --preset 退出码 %d 应与 --base 的 %d 一致", id, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s hottest --preset stdout 应与 --base 逐字节一致", id)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s hottest --preset stderr 应与 --base 逐字节一致\nfile=%q\npreset=%q", id, fileErr.String(), presetErr.String())
		}
	}

	var baselineOut, baselineErr bytes.Buffer
	if code := Execute([]string{"apply-case", "--case", "hottest", "--base", "../../configs/schemes/scheme-a.json"}, &baselineOut, &baselineErr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"apply-case", "--preset", "scheme-a", "--case", "hottest"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --preset exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineOut.String() {
		t.Fatal("跨目录 --preset 文本应与方案 A 基线逐字节一致")
	}

	out := filepath.Join(t.TempDir(), "apply-case-preset.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"apply-case", "--preset", "scheme-a", "--case", "hottest", "--out", out}, &stdout, &stderr)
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

func TestApplyCaseCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"apply-case", "--case", "hottest", "--base", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", out},
		{"apply-case", "--case", "hottest", "--out", out},
		{"apply-case", "--case", "hottest", "--preset", "scheme-unknown", "--out", out},
		{"apply-case", "--case", "hottest", "--preset", "a", "--out", out},
		{"apply-case", "--case", "hottest", "--preset", "", "--out", out},
		{"apply-case", "--case", "hottest", "--preset", "scheme-a", "extra", "--out", out},
		{"apply-case", "--case", "hottest", "--base", "../../configs/schemes/scheme-a.json", "--unknown", "--out", out},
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
	code := Execute([]string{"apply-case", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("apply-case --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("apply-case --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestApplyCaseCLIBasePathByteIdenticalToPublishedFixtures(t *testing.T) {
	cases := []struct {
		caseID string
		base   string
		want   string
	}{
		{"hottest", "../../configs/schemes/scheme-a.json", "../../workbench/public/fixtures/case-hottest.txt"},
		{"coldest", "../../configs/schemes/scheme-a.json", "../../workbench/public/fixtures/case-coldest.txt"},
		{"unpowered", "../../configs/schemes/scheme-b.json", "../../workbench/public/fixtures/case-unpowered.txt"},
	}
	for _, item := range cases {
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"apply-case", "--case", item.caseID, "--base", item.base}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s --base exit %d\n%s", item.caseID, code, stderr.String())
		}
		want, err := os.ReadFile(item.want)
		if err != nil {
			t.Fatal(err)
		}
		if stdout.String() != string(want) {
			t.Fatalf("既有 --base %s 应与已发表夹具逐字节一致", item.caseID)
		}
	}
}
