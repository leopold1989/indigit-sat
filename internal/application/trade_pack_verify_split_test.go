package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestFormatTradePackVerifyNilAndCheckWord(t *testing.T) {
	t.Parallel()
	if got := FormatTradePackVerifyText(nil); got != "" {
		t.Fatalf("nil text = %q", got)
	}
	if _, err := FormatTradePackVerifyJSON(nil); err == nil || !strings.Contains(err.Error(), "核验报告为空") {
		t.Fatalf("nil json error = %v", err)
	}
	if tradePackVerifyCheckWord(true) != "通过" || tradePackVerifyCheckWord(false) != "未通过" {
		t.Fatal("核验结果用词变化")
	}
}

func TestExpectHonestyValueBoundaries(t *testing.T) {
	t.Parallel()
	missing := expectHonestyValue("compare.json", "output_marking", "  ", core.OutputMarkingSimulated)
	if missing.OK || !strings.Contains(missing.Detail, "缺少 output_marking") {
		t.Fatalf("missing honesty = %#v", missing)
	}
	tampered := expectHonestyValue("compare.json", "scientific_status", "verified", core.ScientificStatusUnverified)
	if tampered.OK || !strings.Contains(tampered.Detail, "被篡改") {
		t.Fatalf("tampered honesty = %#v", tampered)
	}
	ok := expectHonestyValue("compare.json", "stage_f", StageFNotMet, StageFNotMet)
	if !ok.OK || !strings.Contains(ok.Detail, "保持 "+StageFNotMet) {
		t.Fatalf("matching honesty = %#v", ok)
	}
}

func TestVerifyHonestyFieldsRequireNote(t *testing.T) {
	t.Parallel()
	honesty := ReportHonesty{
		OutputMarking:    core.OutputMarkingSimulated,
		ScientificStatus: core.ScientificStatusUnverified,
		SatReq007:        SatReq007NotSatisfied,
		StageF:           StageFNotMet,
	}
	withoutNote := verifyHonestyFields("manifest.json", "honesty", honesty, true)
	foundNote := false
	for _, check := range withoutNote {
		if !check.OK && strings.Contains(check.Detail, "缺少 honesty.note") {
			foundNote = true
		}
	}
	if !foundNote {
		t.Fatalf("manifest 缺少 note 应失败: %#v", withoutNote)
	}
	honesty.Note = "keep"
	withNote := verifyHonestyFields("manifest.json", "honesty", honesty, true)
	for _, check := range withNote {
		if !check.OK {
			t.Fatalf("完整 honesty 应通过: %#v", withNote)
		}
	}
}

func TestVerifyTradePackJSONHonestyBoundaries(t *testing.T) {
	t.Parallel()
	bad := verifyTradePackJSONHonesty("compare.json", []byte("{"))
	if len(bad) != 1 || bad[0].OK || bad[0].Kind != TradePackVerifyKindJSON {
		t.Fatalf("invalid json = %#v", bad)
	}
	extra := verifyTradePackJSONHonesty("compare.json", []byte(`{"output_marking":"simulated"}{"x":1}`))
	if len(extra) != 1 || extra[0].OK || !strings.Contains(extra[0].Detail, "多余内容") {
		t.Fatalf("extra json = %#v", extra)
	}
	missingHonesty := verifyTradePackJSONHonesty("compare.json", []byte(`{"output_marking":"simulated","scientific_status":"unverified"}`))
	found := false
	for _, check := range missingHonesty {
		if !check.OK && check.Field == "honesty" {
			found = true
		}
	}
	if !found {
		t.Fatalf("缺少 honesty 应失败: %#v", missingHonesty)
	}
}

func TestReadTradePackVerifyFileBoundaries(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := readTradePackVerifyFile(dir, "missing.txt"); err == nil || !strings.Contains(err.Error(), "缺少文件") {
		t.Fatalf("missing file error = %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := readTradePackVerifyFile(dir, "nested"); err == nil || !strings.Contains(err.Error(), "路径是目录而不是文件") {
		t.Fatalf("directory error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ok.txt"), []byte("ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body, err := readTradePackVerifyFile(dir, "ok.txt")
	if err != nil || string(body) != "ok\n" {
		t.Fatalf("ok file = %q, %v", body, err)
	}
}

func TestSortTradePackVerifyChecksOrder(t *testing.T) {
	t.Parallel()
	checks := []TradePackVerifyCheck{
		{ID: "b", Path: "b.txt", Kind: "hash", Field: "sha256"},
		{ID: "a2", Path: "a.txt", Kind: "hash", Field: "sha256"},
		{ID: "a1", Path: "a.txt", Kind: "bytes", Field: "bytes"},
	}
	sortTradePackVerifyChecks(checks)
	if checks[0].ID != "a1" || checks[1].ID != "a2" || checks[2].ID != "b" {
		t.Fatalf("sorted = %#v", checks)
	}
}
