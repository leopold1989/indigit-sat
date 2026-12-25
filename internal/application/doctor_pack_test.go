package application

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestRunDoctorWithoutPackKeepsFiveChecks(t *testing.T) {
	root := doctorRepoRoot(t)
	plain := RunDoctor(root)
	withEmpty := RunDoctorWithOptions(root, DoctorOptions{})
	if FormatDoctorReportMarkdown(plain) != FormatDoctorReportMarkdown(withEmpty) {
		t.Fatal("空 PackDir 的 Markdown 与 RunDoctor 不是逐字节一致")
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
		t.Fatal("空 PackDir 的 JSON 与 RunDoctor 不是逐字节一致")
	}
	if plain.Total != 5 || len(plain.Checks) != 5 {
		t.Fatalf("不传 PackDir 时应保持 5 项检查: %#v", plain)
	}
	for _, check := range plain.Checks {
		if strings.HasPrefix(check.ID, "pack_") {
			t.Fatalf("不传 PackDir 时不应出现资料包检查项 %s", check.ID)
		}
	}
}

func TestDoctorOptionsPackDirOmitsEmptyJSON(t *testing.T) {
	empty, err := json.Marshal(DoctorOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if string(empty) != "{}" {
		t.Fatalf("空选项 JSON = %s", empty)
	}
	withPack, err := json.Marshal(DoctorOptions{PackDir: "pack"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(withPack), `"pack_dir":"pack"`) {
		t.Fatalf("PackDir JSON = %s", withPack)
	}
}

func TestRunDoctorLegalDefaultPackPasses(t *testing.T) {
	root := doctorRepoRoot(t)
	pack := writeVerifyTradePack(t)
	before := snapshotTradePackDir(t, pack)

	report := RunDoctorWithOptions(root, DoctorOptions{PackDir: pack})
	if !report.OK || report.Failed != 0 || report.Total != 8 {
		t.Fatalf("合法默认资料包应全部通过: %#v", report)
	}
	wantIDs := []string{
		DoctorCheckGoRuntime,
		DoctorCheckPresetSchemes,
		DoctorCheckAuthorizedFactors,
		DoctorCheckWorkbenchFixtures,
		DoctorCheckFixtureBytes,
		DoctorCheckPackManifest,
		DoctorCheckPackIntegrity,
		DoctorCheckPackHonesty,
	}
	for i, id := range wantIDs {
		if report.Checks[i].ID != id {
			t.Fatalf("第 %d 项编号 = %s，期望 %s", i, report.Checks[i].ID, id)
		}
		if !report.Checks[i].OK {
			t.Fatalf("%s 失败: %s", id, report.Checks[i].Detail)
		}
	}
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckPackManifest), "13") {
		t.Fatalf("默认资料包应报出 13 份产物: %s", doctorCheckDetail(t, report, DoctorCheckPackManifest))
	}
	md := FormatDoctorReportMarkdown(report)
	for _, want := range []string{
		"`pack_manifest`",
		"`pack_integrity`",
		"`pack_honesty`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
		"simulated",
		"unverified",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}
	assertTradePackDirUnchanged(t, pack, before)
}

func TestRunDoctorLegalExtendedPackPasses(t *testing.T) {
	root := doctorRepoRoot(t)
	pack := writeExtendedSummaryTradePack(t)
	before := snapshotTradePackDir(t, pack)

	report := RunDoctorWithOptions(root, DoctorOptions{PackDir: pack})
	if !report.OK || report.Failed != 0 || report.Total != 8 {
		t.Fatalf("合法扩展资料包应全部通过: %#v", report)
	}
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckPackManifest), "20") {
		t.Fatalf("扩展资料包应报出 20 份产物: %s", doctorCheckDetail(t, report, DoctorCheckPackManifest))
	}
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckPackIntegrity), "20") {
		t.Fatalf("扩展资料包完整性应报出 20 份产物: %s", doctorCheckDetail(t, report, DoctorCheckPackIntegrity))
	}
	assertTradePackDirUnchanged(t, pack, before)
}

func TestRunDoctorDistAndPackPasses(t *testing.T) {
	root := doctorRepoRoot(t)
	dist := writeLegalDoctorDist(t, root)
	pack := writeVerifyTradePack(t)

	report := RunDoctorWithOptions(root, DoctorOptions{DistDir: dist, PackDir: pack})
	if !report.OK || report.Failed != 0 || report.Total != 12 {
		t.Fatalf("演示包与资料包组合应全部通过: %#v", report)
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
		DoctorCheckPackManifest,
		DoctorCheckPackIntegrity,
		DoctorCheckPackHonesty,
	}
	for i, id := range wantIDs {
		if report.Checks[i].ID != id {
			t.Fatalf("第 %d 项编号 = %s，期望 %s", i, report.Checks[i].ID, id)
		}
		if !report.Checks[i].OK {
			t.Fatalf("%s 失败: %s", id, report.Checks[i].Detail)
		}
	}
}

func TestRunDoctorPackMissingDirFails(t *testing.T) {
	root := doctorRepoRoot(t)
	missing := filepath.Join(t.TempDir(), "missing-pack")
	report := RunDoctorWithOptions(root, DoctorOptions{PackDir: missing})
	if report.OK {
		t.Fatal("缺失资料包目录时整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckPackManifest)
	assertDoctorCheckFailed(t, report, DoctorCheckPackIntegrity)
	assertDoctorCheckFailed(t, report, DoctorCheckPackHonesty)
	if report.Total != 8 {
		t.Fatalf("缺失目录时仍应打印 8 项检查: %#v", report)
	}
}

func TestRunDoctorPackMalformedManifestFails(t *testing.T) {
	root := doctorRepoRoot(t)
	pack := writeVerifyTradePack(t)
	if err := os.WriteFile(filepath.Join(pack, "manifest.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctorWithOptions(root, DoctorOptions{PackDir: pack})
	if report.OK {
		t.Fatal("畸形清单时整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckPackManifest)
}

func TestRunDoctorPackTamperedBytesFails(t *testing.T) {
	root := doctorRepoRoot(t)
	pack := writeVerifyTradePack(t)
	if err := os.WriteFile(filepath.Join(pack, "compare.md"), []byte("tampered compare markdown\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	report := RunDoctorWithOptions(root, DoctorOptions{PackDir: pack})
	if report.OK {
		t.Fatal("篡改产物后整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckPackIntegrity)
	if !strings.Contains(doctorCheckDetail(t, report, DoctorCheckPackIntegrity), "compare.md") {
		t.Fatalf("失败原因应点名 compare.md: %s", doctorCheckDetail(t, report, DoctorCheckPackIntegrity))
	}
}

func TestRunDoctorPackHonestyTamperFails(t *testing.T) {
	root := doctorRepoRoot(t)
	pack := writeVerifyTradePack(t)
	rewriteJSONHonesty(t, pack, "compare.json", func(payload map[string]any) {
		payload["scientific_status"] = "verified"
		honesty, _ := payload["honesty"].(map[string]any)
		honesty["sat_req_007"] = "satisfied"
		payload["honesty"] = honesty
	})
	report := RunDoctorWithOptions(root, DoctorOptions{PackDir: pack})
	if report.OK {
		t.Fatal("诚实边界被篡改后整体应失败")
	}
	assertDoctorCheckFailed(t, report, DoctorCheckPackHonesty)
	detail := doctorCheckDetail(t, report, DoctorCheckPackHonesty)
	if !strings.Contains(detail, "scientific_status") && !strings.Contains(detail, "sat_req_007") {
		t.Fatalf("失败原因应点名诚实边界: %s", detail)
	}
}

func TestRunDoctorPackConcurrentDeterministic(t *testing.T) {
	root := doctorRepoRoot(t)
	pack := writeVerifyTradePack(t)
	baseline := RunDoctorWithOptions(root, DoctorOptions{PackDir: pack})
	baselineJSON, err := FormatDoctorReportJSON(baseline)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 6
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			report := RunDoctorWithOptions(root, DoctorOptions{PackDir: pack})
			js, err := FormatDoctorReportJSON(report)
			if err != nil {
				errCh <- err
				return
			}
			if js != baselineJSON {
				errCh <- fmt.Errorf("并发 --pack 自检输出与基线不一致")
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}
