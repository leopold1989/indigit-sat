package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/application"
)

func TestRound68CLIRejectsSweepParseTradePackAndMissingPair(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"

	assertCLIFail(t, []string{
		"sweep", "--scheme", schemeA, "--param", "ltan_hours",
		"--from", "noon", "--to", "12", "--step", "1",
	}, "from: 必须是有限数")
	assertCLIFail(t, []string{
		"sweep", "--scheme", schemeA, "--param", "ltan_hours",
		"--from", "6", "--to", "dusk", "--step", "1",
	}, "to: 必须是有限数")
	assertCLIFail(t, []string{
		"sweep", "--scheme", schemeA, "--param", "ltan_hours",
		"--from", "6", "--to", "12", "--step", "wide",
	}, "step: 必须是有限数")
	assertCLIFail(t, []string{
		"sweep", "--scheme", filepath.Join(t.TempDir(), "missing.json"),
		"--param", "ltan_hours", "--from", "6", "--to", "12", "--step", "1",
	}, "读取失败")

	assertCLICode(t, []string{"trade-pack", "--preset", "default-sso"}, 2, "")
	assertCLIFail(t, []string{"trade-pack", "--preset", "default-sso", "--out-dir", t.TempDir(), "--root", "."}, "--preset 不能与 --root 同时使用")
	assertCLICode(t, []string{"trade-pack", "--spec", "", "--out-dir", t.TempDir()}, 2, "")
	assertCLIFail(t, []string{"trade-pack", "--preset", "no-such-pack", "--out-dir", t.TempDir()}, "拒绝输入")

	assertCLIFail(t, []string{"compare", "--a", schemeA, "--b", filepath.Join(t.TempDir(), "missing-b.json")}, "读取失败")
	assertCLIFail(t, []string{
		"compare-factor", "--base", schemeA, "--other", filepath.Join(t.TempDir(), "missing-other.json"), "--factor", "ltan",
	}, "读取失败")
	assertCLIFail(t, []string{
		"compare-report", "--a", schemeA, "--b", schemeB, "--sweep", filepath.Join(t.TempDir(), "missing-sweep.json"),
	}, "读取失败")
}

func TestRound68CLIRejectsAccessLoadOutWriteAndValidateJSON(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	missingParent := filepath.Join(t.TempDir(), "missing", "out.txt")

	assertCLIFail(t, []string{
		"access", "--scheme", schemeA, "--access", filepath.Join(t.TempDir(), "missing-access.json"),
	}, "读取失败")
	assertCLIFail(t, []string{
		"coverage", "--scheme", schemeA, "--scheme", schemeB,
		"--access", "../../configs/access/imaging-access-a.json",
		"--access", filepath.Join(t.TempDir(), "missing-access.json"),
	}, "读取失败")
	assertCLIFail(t, []string{
		"reference-eclipse", "--scheme", schemeA, "--reference", filepath.Join(t.TempDir(), "missing-ref.json"),
	}, "读取失败")

	assertCLIFail(t, []string{"compare", "--a", schemeA, "--b", schemeB, "--out", missingParent}, "写出失败")
	assertCLIFail(t, []string{"run", "--scheme", schemeA, "--out", missingParent}, "写出失败")
	assertCLIFail(t, []string{"doctor", "--out", missingParent}, "写出失败")
	assertCLIFail(t, []string{"list-packs", "--out", missingParent}, "写出失败")
	assertCLIFail(t, []string{"list-presets", "--out", missingParent}, "写出失败")
	assertCLIFail(t, []string{"export-gltf", "--scheme", schemeA, "--out", filepath.Join(t.TempDir(), "missing", "a.gltf")}, "写出失败")

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"validate", "--scheme", filepath.Join(t.TempDir(), "missing.json"), "--format", "json"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("缺失方案的 JSON 校验应失败")
	}
	if !strings.Contains(stdout.String(), "simulated") && !strings.Contains(stdout.String(), "unverified") && stdout.Len() == 0 {
		t.Fatalf("JSON 校验失败仍应写出诊断, stdout=%s stderr=%s", stdout.String(), stderr.String())
	}

	assertCLIFail(t, []string{"sweep-grid", "--scheme", schemeA, "--x-param", "altitude_m", "--x-min", "bad", "--x-max", "600000", "--x-steps", "3", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "10.5", "--y-steps", "3"}, "x-min: 必须是有限数")
	assertCLIFail(t, []string{"batch-compare", "--scheme", schemeA, "--scheme", filepath.Join(t.TempDir(), "missing.json")}, "读取失败")
	assertCLIFail(t, []string{"isl", "--scheme", schemeA, "--scheme", filepath.Join(t.TempDir(), "missing.json")}, "读取失败")
}

func TestRound68MultiSourceFlagsRejectEmptyAndFormatSources(t *testing.T) {
	var schemeSources []application.SchemeSource
	schemeFlag := &multiSourceSchemeFlag[application.SchemeSource]{sources: &schemeSources}
	if schemeFlag.String() != "" {
		t.Fatalf("空方案来源 String = %q", schemeFlag.String())
	}
	if err := schemeFlag.Set(""); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空 --scheme 应拒绝: %v", err)
	}
	if err := schemeFlag.Set("configs/schemes/scheme-a.json"); err != nil {
		t.Fatal(err)
	}
	if schemeFlag.String() != "configs/schemes/scheme-a.json" {
		t.Fatalf("方案路径 String = %q", schemeFlag.String())
	}

	var presetSources []application.SchemeSource
	presetFlag := &multiSourcePresetFlag[application.SchemeSource]{sources: &presetSources}
	if presetFlag.String() != "" {
		t.Fatalf("空预设来源 String = %q", presetFlag.String())
	}
	if err := presetFlag.Set("  "); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空白 --preset 应拒绝: %v", err)
	}
	if err := presetFlag.Set("scheme-b"); err != nil {
		t.Fatal(err)
	}
	if presetFlag.String() != "scheme-b" {
		t.Fatalf("预设 String = %q", presetFlag.String())
	}

	var batch []application.BatchCompareSource
	batchScheme := &multiSourceSchemeFlag[application.BatchCompareSource]{sources: &batch}
	if err := batchScheme.Set("configs/schemes/scheme-6u-dd.json"); err != nil {
		t.Fatal(err)
	}
	batchPreset := &multiSourcePresetFlag[application.BatchCompareSource]{sources: &batch}
	if err := batchPreset.Set("scheme-6u-am"); err != nil {
		t.Fatal(err)
	}
	if got := batchPreset.String(); got != "configs/schemes/scheme-6u-dd.json,scheme-6u-am" {
		t.Fatalf("混用来源 String = %q", got)
	}

	var nilFlag *multiSourceSchemeFlag[application.SchemeSource]
	if nilFlag.String() != "" {
		t.Fatal("nil 方案旗标 String 应为空")
	}
	emptySources := &multiSourcePresetFlag[application.SchemeSource]{}
	if emptySources.String() != "" {
		t.Fatal("未绑定切片的预设旗标 String 应为空")
	}

	var sweeps stringList
	if err := sweeps.Set(""); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空 --sweep 应拒绝: %v", err)
	}
	if err := sweeps.Set("sweep.json"); err != nil {
		t.Fatal(err)
	}
	if sweeps.String() != "sweep.json" {
		t.Fatalf("sweep 列表 = %q", sweeps.String())
	}
}

func TestRound68PublishHelpersRejectUnwritableOut(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing", "report.txt")
	var stdout, stderr bytes.Buffer
	if code := publish("报告", missing, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "写出失败") {
		t.Fatalf("publish 失败 code=%d stderr=%s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := publishFormattedReport(func() (string, error) {
		return "", os.ErrInvalid
	}, failRun, "", &stdout, &stderr); code == 0 {
		t.Fatal("格式化失败应返回非 0")
	}
	stdout.Reset()
	stderr.Reset()
	if code := publishMarkdownJSON("json", "", func() (string, error) {
		return "", os.ErrInvalid
	}, func() string { return "md" }, &stdout, &stderr); code == 0 {
		t.Fatal("JSON 格式化失败应返回非 0")
	}
}

func assertCLIFail(t *testing.T, args []string, want string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Execute(args, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("%v 应失败, stdout=%s", args, stdout.String())
	}
	if want != "" && !strings.Contains(stderr.String(), want) && !strings.Contains(stdout.String(), want) {
		t.Fatalf("%v 输出缺少 %q\nstderr=%s\nstdout=%s", args, want, stderr.String(), stdout.String())
	}
}

func assertCLICode(t *testing.T, args []string, want int, wantText string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Execute(args, &stdout, &stderr)
	if code != want {
		t.Fatalf("%v exit %d, 想要 %d\nstderr=%s", args, code, want, stderr.String())
	}
	if wantText != "" && !strings.Contains(stderr.String(), wantText) {
		t.Fatalf("%v stderr 缺少 %q: %s", args, wantText, stderr.String())
	}
}
