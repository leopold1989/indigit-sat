package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
