package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
)

func TestRound68SourcesRejectMissingFilesAndMixedPresetPath(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.json")
	schemeA := SchemeSource{Path: "../../configs/schemes/scheme-a.json"}
	schemeB := SchemeSource{Path: "../../configs/schemes/scheme-b.json"}

	if _, _, err := loadCheckedSchemeFromPathOrPreset("scheme", "../../configs/schemes/scheme-a.json", "scheme-a"); err == nil || !strings.Contains(err.Error(), "二选一") {
		t.Fatalf("路径与预设同时给出应拒绝: %v", err)
	}
	if _, err := CompareFromSources(schemeA, SchemeSource{Path: missing}); err == nil {
		t.Fatal("缺失对照侧方案应拒绝")
	}
	if _, err := CompareFactorFromSources(schemeA, SchemeSource{Path: missing}, FactorLTAN); err == nil {
		t.Fatal("缺失单因素对照方案应拒绝")
	}
	if _, err := ApplyCaseFromSource(SchemeSource{Path: missing}, CaseHottest); err == nil {
		t.Fatal("缺失命名工况方案应拒绝")
	}
	if _, err := CompareReportSources(CompareReportSource{Path: missing}, CompareReportSource{Path: schemeB.Path}); err == nil {
		t.Fatal("缺失报告方案应拒绝")
	}
	if _, err := RunSweepFromSource(SweepSchemeSource{Path: missing}, SweepParams{Param: SweepParamLTANHours, From: 6, To: 12, Step: 1}); err == nil {
		t.Fatal("缺失扫频方案应拒绝")
	}
	if _, err := BatchCompareSources([]BatchCompareSource{{Path: schemeA.Path}, {Path: missing}}); err == nil {
		t.Fatal("缺失批量方案应拒绝")
	}
	if _, err := ExportGLTFFromSource(SchemeSource{}, filepath.Join(t.TempDir(), "a.gltf")); err == nil {
		t.Fatal("空 glTF 来源应拒绝")
	}
	if _, err := ExportGLTFFromSource(schemeA, ""); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空 glTF 输出路径应拒绝: %v", err)
	}
	if _, err := ExportGLTFFromSource(schemeA, filepath.Join(t.TempDir(), "missing", "a.gltf")); err == nil {
		t.Fatal("无法写出的 glTF 路径应拒绝")
	}

	access, err := accessjson.Load("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	scheme, hash := load(t, schemeA.Path)
	badMark := scheme
	badMark.OutputMarking = "measured"
	if _, err := PublishImagingAccess(badMark, hash, access); err == nil {
		t.Fatal("非 simulated 标记应拒绝成像发表")
	}

	if _, err := DiagnoseSchemePreset("no-such-preset"); err == nil {
		t.Fatal("未知诊断预设应拒绝")
	}
	diag := DiagnoseSchemeFile("")
	if !diag.ReadFailed || !strings.Contains(diag.Error, "路径不能为空") {
		t.Fatalf("空诊断路径 = %#v", diag)
	}
	diag = DiagnoseSchemeFile(missing)
	if !diag.ReadFailed {
		t.Fatalf("缺失诊断文件 = %#v", diag)
	}

	if _, _, err := loadCheckedSchemeFromPathOrPreset("scheme", missing, ""); err == nil {
		t.Fatal("缺失方案路径应拒绝")
	}
	raw, err := os.ReadFile(schemeA.Path)
	if err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(t.TempDir(), "bus.json")
	text := strings.Replace(string(raw), `"sunlit_load_w"`, `"bus_load_w": {"value": 99, "unit": "W", "source": "assumed", "note": "recorded"}, "sunlit_load_w"`, 1)
	if err := os.WriteFile(broken, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadCheckedSchemeFromPathOrPreset("scheme", broken, ""); err == nil {
		t.Fatal("记录母线负载不一致的方案应拒绝")
	}
}

func TestRound68PackDiffMarksAddedAndRemovedSchemes(t *testing.T) {
	base := []TradePackScheme{
		{SchemeID: "scheme-a", FrozenIdentity: "sha256:aaa", SourceSHA256: "sha256:111"},
		{SchemeID: "scheme-b", FrozenIdentity: "sha256:bbb", SourceSHA256: "sha256:222"},
	}
	head := []TradePackScheme{
		{SchemeID: "scheme-b", FrozenIdentity: "sha256:bbb", SourceSHA256: "sha256:222"},
		{SchemeID: "scheme-6u-dd", FrozenIdentity: "sha256:ccc", SourceSHA256: "sha256:333"},
	}
	got := diffTradePackSchemes(base, head)
	status := map[string]string{}
	for _, item := range got {
		status[item.ID] = item.Status
	}
	if status["scheme-a"] != TradePackDiffRemoved {
		t.Fatalf("scheme-a 状态 = %s", status["scheme-a"])
	}
	if status["scheme-6u-dd"] != TradePackDiffAdded {
		t.Fatalf("scheme-6u-dd 状态 = %s", status["scheme-6u-dd"])
	}
	if status["scheme-b"] != TradePackDiffUnchanged {
		t.Fatalf("scheme-b 状态 = %s", status["scheme-b"])
	}
	summary := summarizeSchemeDiffs(got)
	if summary.Added != 1 || summary.Removed != 1 || summary.Unchanged != 1 {
		t.Fatalf("方案差异汇总 = %#v", summary)
	}
}

func TestRound68PublishCaseRejectsBrokenUnpoweredAndColdest(t *testing.T) {
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	cmp, err := CompareAnalysisCase(schemeB, hashB, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := analysisCase(CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	derived, _, err := ApplyAnalysisCase(schemeB, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}

	noEclipse := cmp
	noEclipse.A.Values = append([]Marked(nil), cmp.A.Values...)
	for i := range noEclipse.A.Values {
		if noEclipse.A.Values[i].Name == "eclipse_duration_s" {
			noEclipse.A.Values[i].Value = 0
		}
		if noEclipse.A.Values[i].Name == "illumination_sunlit_fraction" {
			noEclipse.A.Values[i].Value = 1
		}
	}
	if err := publishCase(spec, schemeB, derived, noEclipse); err == nil {
		t.Fatal("没有地影的整轨断电应拒绝发表")
	}

	hot := cmp
	if err := requireTemperatureDirection(CaseColdest, hot, -1, []string{"body_temperature_low_k"}); err == nil {
		t.Fatal("升温对照不应通过降温门槛")
	}

	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	hottest, err := CompareAnalysisCase(schemeA, hashA, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	if err := requireTemperatureDirection(CaseHottest, hottest, 1, []string{"missing_temperature_k"}); err == nil || !strings.Contains(err.Error(), "没有可发表的差值") {
		t.Fatalf("缺少温度差值应拒绝: %v", err)
	}
}
