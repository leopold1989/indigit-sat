package application

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRunDoctorRepoRootPasses(t *testing.T) {
	root := doctorRepoRoot(t)
	beforeA, err := os.ReadFile(filepath.Join(root, "configs/schemes/scheme-a.json"))
	if err != nil {
		t.Fatal(err)
	}
	beforeFixture, err := os.ReadFile(filepath.Join(root, "workbench/public/fixtures/batch-compare.json"))
	if err != nil {
		t.Fatal(err)
	}

	report := RunDoctor(root)
	if !report.OK || report.Failed != 0 || report.Passed != 5 || report.Total != 5 {
		t.Fatalf("真实仓库根目录应全部通过: %#v", report)
	}
	if report.Root != root {
		t.Fatalf("root = %s", report.Root)
	}
	if report.GoVersion != runtime.Version() {
		t.Fatalf("go_version = %s", report.GoVersion)
	}
	if report.Platform != runtime.GOOS+"/"+runtime.GOARCH {
		t.Fatalf("platform = %s", report.Platform)
	}
	wantIDs := []string{
		DoctorCheckGoRuntime,
		DoctorCheckPresetSchemes,
		DoctorCheckAuthorizedFactors,
		DoctorCheckWorkbenchFixtures,
		DoctorCheckFixtureBytes,
	}
	if len(report.Checks) != len(wantIDs) {
		t.Fatalf("检查项数 = %d", len(report.Checks))
	}
	for i, id := range wantIDs {
		if report.Checks[i].ID != id {
			t.Fatalf("第 %d 项编号 = %s，期望 %s", i, report.Checks[i].ID, id)
		}
		if !report.Checks[i].OK {
			t.Fatalf("%s 失败: %s", id, report.Checks[i].Detail)
		}
	}
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", report.Honesty)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
	if !strings.Contains(report.Checks[1].Detail, "sha256:"+schemeAIdentity) {
		t.Fatalf("方案 A 冻结身份未写入详情: %s", report.Checks[1].Detail)
	}
	if !strings.Contains(report.Checks[1].Detail, "sha256:"+schemeBIdentity) {
		t.Fatalf("方案 B 冻结身份未写入详情: %s", report.Checks[1].Detail)
	}

	afterA, err := os.ReadFile(filepath.Join(root, "configs/schemes/scheme-a.json"))
	if err != nil {
		t.Fatal(err)
	}
	afterFixture, err := os.ReadFile(filepath.Join(root, "workbench/public/fixtures/batch-compare.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(beforeA) != string(afterA) || string(beforeFixture) != string(afterFixture) {
		t.Fatal("自检改写了仓库文件")
	}
}

func TestRunDoctorMissingFileFails(t *testing.T) {
	root := copyDoctorTree(t)
	if err := os.Remove(filepath.Join(root, "workbench/public/fixtures/compare.txt")); err != nil {
		t.Fatal(err)
	}
	report := RunDoctor(root)
	if report.OK {
		t.Fatal("缺文件时整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckWorkbenchFixtures)
}

func TestRunDoctorTamperedBatchCompareFails(t *testing.T) {
	root := copyDoctorTree(t)
	path := filepath.Join(root, "workbench/public/fixtures/batch-compare.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(body, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctor(root)
	if report.OK {
		t.Fatal("篡改 batch-compare.json 后整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckFixtureBytes)
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckFixtureBytes), "batch-compare.json") {
		t.Fatalf("失败原因应点名 batch-compare.json: %s", doctorCheckDetail(t, report, DoctorCheckFixtureBytes))
	}
}

func TestRunDoctorTamperedSweepAltitudeFails(t *testing.T) {
	root := copyDoctorTree(t)
	path := filepath.Join(root, "workbench/public/fixtures/sweep-altitude.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(body, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctor(root)
	if report.OK {
		t.Fatal("篡改 sweep-altitude.json 后整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckFixtureBytes)
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckFixtureBytes), "sweep-altitude.json") {
		t.Fatalf("失败原因应点名 sweep-altitude.json: %s", doctorCheckDetail(t, report, DoctorCheckFixtureBytes))
	}
}

func TestRunDoctorTamperedSweepGridFails(t *testing.T) {
	root := copyDoctorTree(t)
	path := filepath.Join(root, "workbench/public/fixtures/sweep-grid-altitude-ltan.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(body, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctor(root)
	if report.OK {
		t.Fatal("篡改 sweep-grid-altitude-ltan.json 后整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckFixtureBytes)
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckFixtureBytes), "sweep-grid-altitude-ltan.json") {
		t.Fatalf("失败原因应点名 sweep-grid-altitude-ltan.json: %s", doctorCheckDetail(t, report, DoctorCheckFixtureBytes))
	}
}

func TestRunDoctorTamperedSchemeAFails(t *testing.T) {
	root := copyDoctorTree(t)
	path := filepath.Join(root, "configs/schemes/scheme-a.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(body), `"value": 500000`, `"value": 510000`, 1)
	if tampered == string(body) {
		t.Fatal("方案 A 原文没有可替换的高度 500000")
	}
	if err := os.WriteFile(path, []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctor(root)
	if report.OK {
		t.Fatal("篡改 scheme-a.json 后整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckPresetSchemes)
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckPresetSchemes), "方案 A 冻结身份") {
		t.Fatalf("失败原因应点名方案 A 冻结身份: %s", doctorCheckDetail(t, report, DoctorCheckPresetSchemes))
	}
}

func TestDoctorReportMarkdownAndJSONAreByteIdentical(t *testing.T) {
	report := RunDoctor(doctorRepoRoot(t))
	md1 := FormatDoctorReportMarkdown(report)
	md2 := FormatDoctorReportMarkdown(report)
	if md1 != md2 {
		t.Fatal("Markdown 连续两次输出不是逐字节一致")
	}
	js1, err := FormatDoctorReportJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	js2, err := FormatDoctorReportJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	if js1 != js2 {
		t.Fatal("JSON 连续两次输出不是逐字节一致")
	}
	for _, want := range []string{
		"# 仓库自检",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
		"`go_runtime`",
		"`preset_schemes`",
		"`authorized_factors`",
		"`workbench_fixtures`",
		"`fixture_bytes`",
	} {
		if !strings.Contains(md1, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md1)
		}
	}
	var decoded DoctorReport
	if err := json.Unmarshal([]byte(js1), &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.OK || decoded.Total != 5 || decoded.Honesty.SatReq007 != "not_satisfied" {
		t.Fatalf("JSON 字段 = %#v", decoded)
	}
}

func doctorRepoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func copyDoctorTree(t *testing.T) string {
	t.Helper()
	src := doctorRepoRoot(t)
	dst := t.TempDir()
	files := append([]string{}, doctorPresetSchemes...)
	files = append(files, doctorWorkbenchFixtures...)
	for _, rel := range files {
		body, err := os.ReadFile(filepath.Join(src, rel))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func assertDoctorCheckFailed(t *testing.T, report DoctorReport, id string) {
	t.Helper()
	for _, check := range report.Checks {
		if check.ID == id {
			if check.OK {
				t.Fatalf("%s 应失败: %s", id, check.Detail)
			}
			return
		}
	}
	t.Fatalf("缺少检查项 %s", id)
}

func doctorCheckDetail(t *testing.T, report DoctorReport, id string) string {
	t.Helper()
	for _, check := range report.Checks {
		if check.ID == id {
			return check.Detail
		}
	}
	t.Fatalf("缺少检查项 %s", id)
	return ""
}

func TestDoctorAllPresetsReportsEveryDrift(t *testing.T) {
	root := copyDoctorTree(t)
	original := RunDoctor(root)
	if !original.OK || !strings.Contains(doctorCheckDetail(t, original, DoctorCheckPresetSchemes), "4 份预设方案") {
		t.Fatal("默认四份预设自检失败")
	}
	opts := DoctorOptions{AllPresets: true}
	const dd, am = "configs/schemes/scheme-3u-dd.json", "configs/schemes/scheme-3u-am.json"
	check := func(want ...string) {
		t.Helper()
		report := RunDoctorWithOptions(root, opts)
		assertDoctorCheckFailed(t, report, DoctorCheckPresetSchemes)
		detail := doctorCheckDetail(t, report, DoctorCheckPresetSchemes)
		for _, token := range want {
			if !strings.Contains(detail, token) {
				t.Fatalf("预设检查缺少 %q: %s", token, detail)
			}
		}
	}
	check(dd, am)
	if err := os.WriteFile(filepath.Join(root, dd), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(doctorRepoRoot(t), dd))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, am), body, 0600); err != nil {
		t.Fatal(err)
	}
	check(dd, am+" 与内置预设的源文件 SHA-256 不一致")
	if !RunDoctor(root).OK {
		t.Fatal("可选输入不应影响默认自检")
	}
}
