package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunDoctorWithoutDistKeepsFiveChecks(t *testing.T) {
	root := doctorRepoRoot(t)
	plain := RunDoctor(root)
	withEmpty := RunDoctorWithOptions(root, DoctorOptions{})
	if FormatDoctorReportMarkdown(plain) != FormatDoctorReportMarkdown(withEmpty) {
		t.Fatal("空 DistDir 的 Markdown 与 RunDoctor 不是逐字节一致")
	}
	plainJSON, err := FormatDoctorReportJSON(plain)
	if err != nil {
		t.Fatal(err)
	}
	emptyJSON, err := FormatDoctorReportJSON(withEmpty)
	if err != nil {
		t.Fatal(err)
	}
	if plainJSON != emptyJSON {
		t.Fatal("空 DistDir 的 JSON 与 RunDoctor 不是逐字节一致")
	}
	if plain.Total != 5 || len(plain.Checks) != 5 {
		t.Fatalf("不传 DistDir 时应保持 5 项检查: %#v", plain)
	}
	for _, check := range plain.Checks {
		if strings.HasPrefix(check.ID, "dist_") {
			t.Fatalf("不传 DistDir 时不应出现演示包检查项 %s", check.ID)
		}
		if strings.HasPrefix(check.ID, "pack_") {
			t.Fatalf("不传 PackDir 时不应出现资料包检查项 %s", check.ID)
		}
	}
}

func TestRunDoctorLegalDistPasses(t *testing.T) {
	root := doctorRepoRoot(t)
	dist := writeLegalDoctorDist(t, root)
	before, err := os.ReadFile(filepath.Join(dist, "index.html"))
	if err != nil {
		t.Fatal(err)
	}

	report := RunDoctorWithOptions(root, DoctorOptions{DistDir: dist})
	if !report.OK || report.Failed != 0 || report.Total != 9 {
		t.Fatalf("合法演示包应全部通过: %#v", report)
	}
	wantIDs := []string{
		DoctorCheckGoRuntime,
		DoctorCheckPresetSchemes,
		DoctorCheckAuthorizedFactors,
		DoctorCheckWorkbenchFixtures,
		DoctorCheckFixtureBytes,
		DoctorCheckDistIndexHTML,
		DoctorCheckDistAssets,
		DoctorCheckDistBudget,
		DoctorCheckDistFixtures,
	}
	for i, id := range wantIDs {
		if report.Checks[i].ID != id {
			t.Fatalf("第 %d 项编号 = %s，期望 %s", i, report.Checks[i].ID, id)
		}
		if !report.Checks[i].OK {
			t.Fatalf("%s 失败: %s", id, report.Checks[i].Detail)
		}
	}
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckDistBudget), "字节") {
		t.Fatalf("体积预算应报出实际字节: %s", doctorCheckDetail(t, report, DoctorCheckDistBudget))
	}
	md := FormatDoctorReportMarkdown(report)
	for _, want := range []string{
		"`dist_index_html`",
		"`dist_assets`",
		"`dist_budget`",
		"`dist_fixtures`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
		"simulated",
		"unverified",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}

	after, err := os.ReadFile(filepath.Join(dist, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("自检改写了演示包文件")
	}
}

func TestRunDoctorDistMissingIndexFails(t *testing.T) {
	root := doctorRepoRoot(t)
	dist := writeLegalDoctorDist(t, root)
	if err := os.Remove(filepath.Join(dist, "index.html")); err != nil {
		t.Fatal(err)
	}
	report := RunDoctorWithOptions(root, DoctorOptions{DistDir: dist})
	if report.OK {
		t.Fatal("缺 index.html 时整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckDistIndexHTML)
}

func TestRunDoctorDistMapFileFails(t *testing.T) {
	root := doctorRepoRoot(t)
	dist := writeLegalDoctorDist(t, root)
	if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.js.map"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctorWithOptions(root, DoctorOptions{DistDir: dist})
	if report.OK {
		t.Fatal("含 .map 时整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckDistAssets)
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckDistAssets), ".map") {
		t.Fatalf("失败原因应点名 .map: %s", doctorCheckDetail(t, report, DoctorCheckDistAssets))
	}
}

func TestRunDoctorDistAbsoluteAssetsPathFails(t *testing.T) {
	root := doctorRepoRoot(t)
	dist := writeLegalDoctorDist(t, root)
	html := "<!doctype html><html><head><script src=\"/assets/index-test.js\"></script></head></html>\n"
	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctorWithOptions(root, DoctorOptions{DistDir: dist})
	if report.OK {
		t.Fatal("含绝对根路径 /assets/ 时整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckDistIndexHTML)
	detail := doctorCheckDetail(t, report, DoctorCheckDistIndexHTML)
	if !strings.Contains(detail, "/assets/") && !strings.Contains(detail, "绝对根路径") && !strings.Contains(detail, "以 / 开头") {
		t.Fatalf("失败原因应点名绝对根路径: %s", detail)
	}
}

func TestRunDoctorDistOverBudgetFails(t *testing.T) {
	root := doctorRepoRoot(t)
	dist := writeLegalDoctorDist(t, root)
	oversize := make([]byte, doctorDistEntryJSBudgetBytes+1)
	if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.js"), oversize, 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctorWithOptions(root, DoctorOptions{DistDir: dist})
	if report.OK {
		t.Fatal("超体积预算时整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckDistBudget)
	detail := doctorCheckDetail(t, report, DoctorCheckDistBudget)
	if !strings.Contains(detail, "超过预算") || !strings.Contains(detail, "字节") {
		t.Fatalf("失败原因应报出实际字节与预算: %s", detail)
	}
}

func TestRunDoctorDistTamperedFixtureFails(t *testing.T) {
	root := doctorRepoRoot(t)
	dist := writeLegalDoctorDist(t, root)
	path := filepath.Join(dist, "fixtures", "compare.txt")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(body, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctorWithOptions(root, DoctorOptions{DistDir: dist})
	if report.OK {
		t.Fatal("夹具被篡改时整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckDistFixtures)
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckDistFixtures), "compare.txt") {
		t.Fatalf("失败原因应点名 compare.txt: %s", doctorCheckDetail(t, report, DoctorCheckDistFixtures))
	}
}

func writeLegalDoctorDist(t *testing.T, root string) string {
	t.Helper()
	dist := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dist, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dist, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	html := "<!doctype html><html><head><script type=\"module\" src=\"./assets/index-test.js\"></script><link rel=\"stylesheet\" href=\"./assets/index-test.css\"></head><body></body></html>\n"
	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.js"), []byte("console.log('entry');\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.css"), []byte("body{margin:0}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "three-vendor-test.js"), []byte("export const vendor = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range doctorDistKeyFixtures {
		body, err := os.ReadFile(filepath.Join(root, "workbench/public/fixtures", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dist, "fixtures", name), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dist
}
