package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
