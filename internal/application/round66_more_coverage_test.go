package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFirstDoctorDistNameSkipsExcludedPrefix(t *testing.T) {
	got := firstDoctorDistName([]string{"index-skip.js", "index-keep.js"}, "index-", ".js", "index-skip")
	if got != "index-keep.js" {
		t.Fatalf("排除前缀后得到 %q", got)
	}
}

func TestBoundCelsiusEmptyNames(t *testing.T) {
	if boundCelsius(nil, nil, true) != reportMissing {
		t.Fatal("空名单应写成 missing")
	}
}

func TestPresetCatalogMassTextMissing(t *testing.T) {
	if presetCatalogMassText("") != reportMissing || presetCatalogMassText(reportMissing) != reportMissing {
		t.Fatal("缺失质量应保持 missing")
	}
	if presetCatalogMassText("12") != "12 kg" {
		t.Fatalf("质量文本 = %s", presetCatalogMassText("12"))
	}
}

func TestCheckDoctorDistIndexHTMLAbsoluteRootRefs(t *testing.T) {
	dir := t.TempDir()
	html := `<a href="/fixtures/">fixtures</a>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkDoctorDistIndexHTML(dir)
	if got.OK || !strings.Contains(got.Detail, "绝对根路径引用") {
		t.Fatalf("绝对根路径检查 = %#v", got)
	}
}

func TestCheckDoctorDistBudgetOverLimit(t *testing.T) {
	dir := t.TempDir()
	assets := filepath.Join(dir, "assets")
	if err := os.Mkdir(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, n int) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(assets, name), make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index-over.js", doctorDistEntryJSBudgetBytes+1)
	write("index-over.css", doctorDistMainCSSBudgetBytes+1)
	write("three-vendor-over.js", doctorDistThreeVendorBudgetBytes+1)
	got := checkDoctorDistBudget(dir)
	if got.OK {
		t.Fatalf("超预算应失败: %#v", got)
	}
	for _, want := range []string{"超过预算", "主入口", "主 CSS", "懒加载"} {
		if !strings.Contains(got.Detail, want) {
			t.Fatalf("预算详情缺少 %q: %s", want, got.Detail)
		}
	}
}

func TestBuildSchemeSummaryRejectsInvalidScheme(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(raw), `"id": "scheme-a"`, `"id": ""`, 1)
	if _, err := buildSchemeSummary("file", "broken.json", []byte(broken)); err == nil {
		t.Fatal("空方案编号应拒绝")
	}
}

func TestDiagnoseSchemePresetRejectsUnknown(t *testing.T) {
	if _, err := DiagnoseSchemePreset("not-a-preset"); err == nil {
		t.Fatal("未知预设应拒绝")
	}
	diag, err := DiagnoseSchemePreset("scheme-a")
	if err != nil {
		t.Fatal(err)
	}
	if !diag.Valid || diag.SchemeID != "scheme-a" {
		t.Fatalf("方案 A 预设诊断 = %#v", diag)
	}
}
