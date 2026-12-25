package application

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestVerifyTradePackDefaultPackPasses(t *testing.T) {
	dir := writeVerifyTradePack(t)
	before := snapshotTradePackDir(t, dir)
	report, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK || report.Failed != 0 {
		t.Fatalf("正常资料包应通过: %#v", report)
	}
	if report.PackName == "" || report.SpecSHA256 == "" {
		t.Fatalf("报告缺少资料包身份: %#v", report)
	}
	assertTradePackVerifyHonesty(t, report)
	assertTradePackDirUnchanged(t, dir, before)
}

func TestVerifyTradePackDetectsTamperedBytes(t *testing.T) {
	dir := writeVerifyTradePack(t)
	path := filepath.Join(dir, "compare.md")
	if err := os.WriteFile(path, []byte("tampered compare markdown\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("篡改文件内容应失败")
	}
	assertVerifyFinding(t, report, "compare.md", "sha256", "SHA-256")
}

func TestVerifyTradePackDetectsMissingFile(t *testing.T) {
	dir := writeVerifyTradePack(t)
	if err := os.Remove(filepath.Join(dir, "compare.json")); err != nil {
		t.Fatal(err)
	}
	report, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("缺失文件应失败")
	}
	assertVerifyFinding(t, report, "compare.json", "", "缺少文件")
}

func TestVerifyTradePackDetectsExtraFile(t *testing.T) {
	dir := writeVerifyTradePack(t)
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("extra\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("多余未登记文件应失败")
	}
	assertVerifyFinding(t, report, "notes.txt", "", "多余文件")
}

func TestVerifyTradePackRejectsDotDotPath(t *testing.T) {
	dir := writeVerifyTradePack(t)
	mutateTradePackManifest(t, dir, func(manifest *TradePackManifest) {
		manifest.Artifacts = append(manifest.Artifacts, TradePackArtifact{
			Name:   "../secret.txt",
			Bytes:  1,
			SHA256: "sha256:00",
		})
	})
	report, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("路径穿越应失败")
	}
	found := false
	for _, check := range report.Checks {
		if !check.OK && (strings.Contains(check.Detail, "路径穿越") || strings.Contains(check.Path, "..")) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("报告应点名路径穿越: %#v", report.Checks)
	}
}

func TestVerifyTradePackDetectsHonestyTamper(t *testing.T) {
	dir := writeVerifyTradePack(t)
	rewriteJSONHonesty(t, dir, "compare.json", func(payload map[string]any) {
		payload["scientific_status"] = "verified"
		honesty, _ := payload["honesty"].(map[string]any)
		honesty["sat_req_007"] = "satisfied"
		payload["honesty"] = honesty
	})
	report, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("诚实边界被篡改应失败")
	}
	assertVerifyFinding(t, report, "compare.json", "scientific_status", "scientific_status")
	assertVerifyFinding(t, report, "compare.json", "honesty.sat_req_007", "sat_req_007")
}

func TestVerifyTradePackDetectsManifestHonestyTamper(t *testing.T) {
	dir := writeVerifyTradePack(t)
	mutateTradePackManifest(t, dir, func(manifest *TradePackManifest) {
		manifest.Honesty.OutputMarking = "measured"
		manifest.Honesty.StageF = "met"
	})
	report, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("manifest 诚实边界被篡改应失败")
	}
	assertVerifyFinding(t, report, "manifest.json", "honesty.output_marking", "output_marking")
	assertVerifyFinding(t, report, "manifest.json", "honesty.stage_f", "stage_f")
}

func TestVerifyTradePackRejectsEscapingSymlink(t *testing.T) {
	dir := writeVerifyTradePack(t)
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "compare.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "compare.md")); err != nil {
		t.Fatal(err)
	}
	report, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("逃逸符号链接应失败")
	}
	found := false
	for _, check := range report.Checks {
		if !check.OK && check.Path == "compare.md" && (strings.Contains(check.Detail, "符号链接") || strings.Contains(check.Detail, "逃逸") || strings.Contains(check.Detail, "路径")) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("报告应点名逃逸符号链接: %#v", report.Checks)
	}
}

func TestVerifyTradePackDeterministicOutput(t *testing.T) {
	dir := writeVerifyTradePack(t)
	first, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	second, err := VerifyTradePack(dir)
	if err != nil {
		t.Fatal(err)
	}
	firstText := FormatTradePackVerifyText(first)
	secondText := FormatTradePackVerifyText(second)
	if firstText != secondText {
		t.Fatal("text 输出不是逐字节一致")
	}
	firstJSON, err := FormatTradePackVerifyJSON(first)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := FormatTradePackVerifyJSON(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatal("json 输出不是逐字节一致")
	}
	if !strings.HasSuffix(firstText, "\n") || !strings.HasSuffix(string(firstJSON), "\n") {
		t.Fatal("格式化输出应以换行结束")
	}
	for _, text := range []string{firstText, string(firstJSON)} {
		if strings.Contains(text, dir) {
			t.Fatal("报告不应含绝对磁盘路径")
		}
		for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
			if !strings.Contains(text, want) {
				t.Fatalf("输出缺少 %q\n%s", want, text)
			}
		}
	}
	assertSortedTradePackVerify(t, first)
}

func TestVerifyTradePackConcurrentReadOnly(t *testing.T) {
	dir := writeVerifyTradePack(t)
	before := snapshotTradePackDir(t, dir)
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			report, err := VerifyTradePack(dir)
			if err != nil {
				errs <- err
				return
			}
			if !report.OK {
				errs <- errors.New("并发核验应全部通过")
				return
			}
			text := FormatTradePackVerifyText(report)
			body, formatErr := FormatTradePackVerifyJSON(report)
			if formatErr != nil {
				errs <- formatErr
				return
			}
			if text == "" || len(body) == 0 {
				errs <- errors.New("并发核验应全部通过")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	assertTradePackDirUnchanged(t, dir, before)
}

func TestRequireTradePackVerifyOutOutside(t *testing.T) {
	dir := writeVerifyTradePack(t)
	outside := filepath.Join(t.TempDir(), "verify.txt")
	if err := RequireTradePackVerifyOutOutside(dir, ""); err != nil {
		t.Fatalf("空 --out 应通过: %v", err)
	}
	if err := RequireTradePackVerifyOutOutside(dir, outside); err != nil {
		t.Fatalf("资料包外 --out 应通过: %v", err)
	}
	if err := RequireTradePackVerifyOutOutside(filepath.Join(dir, "missing-pack"), filepath.Join(dir, "report.txt")); err != nil {
		t.Fatalf("目录尚不可解析时不应在这里报错: %v", err)
	}

	inside := filepath.Join(dir, "verify-report.txt")
	if err := RequireTradePackVerifyOutOutside(dir, inside); err == nil {
		t.Fatal("资料包内 --out 应拒绝")
	} else if !strings.Contains(err.Error(), "--out") {
		t.Fatalf("资料包内 --out 错误 = %v", err)
	}
	if err := RequireTradePackVerifyOutOutside(dir, dir); err == nil {
		t.Fatal("--out 指向资料包目录本身应拒绝")
	}
	escaped := filepath.Join(dir, "..", filepath.Base(dir), "nested.txt")
	if err := RequireTradePackVerifyOutOutside(dir, escaped); err == nil {
		t.Fatal("经 .. 回到资料包内的 --out 应拒绝")
	}

	link := filepath.Join(t.TempDir(), "out-link.txt")
	if err := os.Symlink(filepath.Join(dir, "compare.md"), link); err != nil {
		t.Fatal(err)
	}
	if err := RequireTradePackVerifyOutOutside(dir, link); err == nil {
		t.Fatal("解析后落入资料包的 --out 符号链接应拒绝")
	}
}

func TestVerifyTradePackRejectsUnreadableManifest(t *testing.T) {
	dir := t.TempDir()
	_, err := VerifyTradePack(dir)
	if err == nil {
		t.Fatal("缺少 manifest.json 应返回错误")
	}
	if !strings.Contains(err.Error(), "manifest.json") {
		t.Fatalf("错误 = %s", err)
	}

	_, err = VerifyTradePack(filepath.Join(dir, "missing-pack"))
	if err == nil {
		t.Fatal("缺失目录应返回错误")
	}
}

func writeVerifyTradePack(t *testing.T) string {
	t.Helper()
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	dir := filepath.Join(t.TempDir(), "pack")
	if _, err := RunTradePack(specPath, "", dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func rewriteJSONHonesty(t *testing.T, dir, name string, mutate func(map[string]any)) {
	t.Helper()
	path := filepath.Join(dir, name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	mutate(payload)
	encoded, err := encodeReportJSON(payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(encoded), 0o644); err != nil {
		t.Fatal(err)
	}
	mutateTradePackManifest(t, dir, func(manifest *TradePackManifest) {
		for i, artifact := range manifest.Artifacts {
			if artifact.Name == name {
				manifest.Artifacts[i].Bytes = len(encoded)
				manifest.Artifacts[i].SHA256 = "sha256:" + core.HashBytes([]byte(encoded))
				return
			}
		}
		t.Fatalf("清单没有 %s", name)
	})
}

func snapshotTradePackDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[rel] = string(body)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func assertTradePackDirUnchanged(t *testing.T, dir string, before map[string]string) {
	t.Helper()
	after := snapshotTradePackDir(t, dir)
	if len(after) != len(before) {
		t.Fatalf("核验后文件数变化: %d -> %d", len(before), len(after))
	}
	for name, body := range before {
		if after[name] != body {
			t.Fatalf("核验改写了 %s", name)
		}
	}
}

func assertTradePackVerifyHonesty(t *testing.T, report *TradePackVerifyReport) {
	t.Helper()
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", report.Honesty)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
}

func assertVerifyFinding(t *testing.T, report *TradePackVerifyReport, path, field, detailPart string) {
	t.Helper()
	for _, check := range report.Checks {
		if check.OK {
			continue
		}
		if check.Path != path {
			continue
		}
		if field != "" && check.Field != field {
			continue
		}
		if detailPart != "" && !strings.Contains(check.Detail, detailPart) && !strings.Contains(check.Field, detailPart) {
			continue
		}
		return
	}
	t.Fatalf("报告缺少失败项 path=%s field=%s detail~%s\n%#v", path, field, detailPart, report.Checks)
}

func assertSortedTradePackVerify(t *testing.T, report *TradePackVerifyReport) {
	t.Helper()
	for i := 1; i < len(report.Checks); i++ {
		prev, cur := report.Checks[i-1], report.Checks[i]
		if prev.Path > cur.Path {
			t.Fatalf("检查项未按 path 字典序: %s > %s", prev.Path, cur.Path)
		}
		if prev.Path == cur.Path && prev.Kind > cur.Kind {
			t.Fatalf("检查项未按 kind 字典序: %s > %s", prev.Kind, cur.Kind)
		}
	}
}
