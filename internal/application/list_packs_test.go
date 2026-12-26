package application

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/packs"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestListPackPresetsDeterministicOrderAndHashes(t *testing.T) {
	report, err := ListPackPresets()
	if err != nil {
		t.Fatal(err)
	}
	again, err := ListPackPresets()
	if err != nil {
		t.Fatal(err)
	}
	if report.Count != 3 || len(report.Packs) != 3 {
		t.Fatalf("模板数量 = %d / %d", report.Count, len(report.Packs))
	}
	wantIDs := []string{"default-sso", "6u-sso", "3u-sso"}
	if got := packs.PresetIDs(); strings.Join(got, ",") != strings.Join(wantIDs, ",") {
		t.Fatalf("PresetIDs = %v", got)
	}
	wantTitles := []string{"默认太阳同步轨道权衡资料包", "6U 太阳同步轨道权衡资料包", "3U 太阳同步轨道权衡资料包"}
	wantCompareA := []string{"preset:scheme-a", "preset:scheme-6u-dd", "preset:scheme-3u-dd"}
	wantCompareB := []string{"preset:scheme-b", "preset:scheme-6u-am", "preset:scheme-3u-am"}
	for i, id := range wantIDs {
		entry := report.Packs[i]
		if entry.ID != id {
			t.Fatalf("第 %d 条 id = %s", i, entry.ID)
		}
		if entry.Title != wantTitles[i] {
			t.Fatalf("%s 标题 = %s", id, entry.Title)
		}
		if entry.CompareA != wantCompareA[i] || entry.CompareB != wantCompareB[i] {
			t.Fatalf("%s 对照 = %s / %s", id, entry.CompareA, entry.CompareB)
		}
		if entry.BatchCount != 4 || entry.SweepCount != 2 {
			t.Fatalf("%s 计数 batch=%d sweep=%d", id, entry.BatchCount, entry.SweepCount)
		}
		if entry.SweepGridCount != 0 || entry.SchemeSummaryCount != 0 || entry.SchemeDiffCount != 0 {
			t.Fatalf("%s 可选计数 grid=%d summary=%d diff=%d", id, entry.SweepGridCount, entry.SchemeSummaryCount, entry.SchemeDiffCount)
		}
		raw, err := packs.PresetBytes(id)
		if err != nil {
			t.Fatal(err)
		}
		if entry.SourceSHA256 != "sha256:"+core.HashBytes(raw) {
			t.Fatalf("%s 源哈希 = %s", id, entry.SourceSHA256)
		}
		fileName, err := packs.PresetFileName(id)
		if err != nil {
			t.Fatal(err)
		}
		disk, err := os.ReadFile(filepath.Join("..", "..", "configs", "packs", fileName))
		if err != nil {
			t.Fatal(err)
		}
		if entry.SourceSHA256 != "sha256:"+core.HashBytes(disk) {
			t.Fatalf("%s 嵌入源哈希与磁盘不一致", id)
		}
		generated, err := GenerateInitTradePack(InitTradePackRequest{From: id})
		if err != nil {
			t.Fatal(err)
		}
		if entry.InitSpecSHA256 != generated.SourceSHA256 {
			t.Fatalf("%s init_spec_sha256 = %s, init-pack = %s", id, entry.InitSpecSHA256, generated.SourceSHA256)
		}
		if entry.InitSpecSHA256 != "sha256:"+core.HashBytes(generated.JSON) {
			t.Fatalf("%s init_spec_sha256 与生成字节不一致", id)
		}
		if again.Packs[i] != entry {
			t.Fatalf("%s 两次构建不一致", id)
		}
	}
	assertPackPresetCatalogHonesty(t, report)
}

func TestFormatPackPresetsTextMarkdownJSON(t *testing.T) {
	report, err := ListPackPresets()
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatPackPresets(report, ReportFormatText)
	if err != nil {
		t.Fatal(err)
	}
	textAgain, err := FormatPackPresets(report, "")
	if err != nil {
		t.Fatal(err)
	}
	if text != textAgain {
		t.Fatal("空格式应与 text 一致")
	}
	if text != FormatPackPresetsText(report) {
		t.Fatal("FormatPackPresets text 与 FormatPackPresetsText 不一致")
	}
	md, err := FormatPackPresets(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	mdAlias, err := FormatPackPresets(report, ReportFormatMD)
	if err != nil {
		t.Fatal(err)
	}
	if md != mdAlias {
		t.Fatal("md 应与 markdown 逐字节一致")
	}
	if md != FormatPackPresetsMarkdown(report) {
		t.Fatal("FormatPackPresets markdown 与 FormatPackPresetsMarkdown 不一致")
	}
	js, err := FormatPackPresets(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	jsAgain, err := FormatPackPresetsJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	if js != jsAgain {
		t.Fatal("JSON 不是逐字节一致")
	}
	for _, body := range []string{text, md, js} {
		for _, want := range []string{
			"default-sso",
			"6u-sso",
			"preset:scheme-a",
			"preset:scheme-b",
			"preset:scheme-6u-dd",
			"preset:scheme-6u-am",
			report.Packs[0].SourceSHA256,
			report.Packs[0].InitSpecSHA256,
			report.Packs[1].SourceSHA256,
			report.Packs[1].InitSpecSHA256,
			"simulated",
			"unverified",
			"not_satisfied",
			"not_met",
			"未运行仿真求解",
		} {
			if !strings.Contains(body, want) {
				t.Fatalf("输出缺少 %q\n%s", want, body)
			}
		}
		if strings.Contains(body, "/tmp/") || strings.Contains(body, "/agent/") {
			t.Fatal("输出含有绝对磁盘路径")
		}
	}
	if !strings.Contains(text, "内置权衡资料包模板索引") || !strings.Contains(text, "init_spec_sha256:") {
		t.Fatalf("text 清单不完整\n%s", text)
	}
	if !strings.Contains(md, "# 内置权衡资料包模板索引") || !strings.Contains(md, "| id |") {
		t.Fatalf("markdown 索引表不完整\n%s", md)
	}
	var decoded PackPresetCatalogReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Count != 3 || len(decoded.Packs) != 3 {
		t.Fatalf("JSON 报告 = %#v", decoded)
	}
	if decoded.Packs[0].ID != "default-sso" || decoded.Packs[1].ID != "6u-sso" {
		t.Fatalf("JSON 顺序 = %#v", decoded.Packs)
	}
	if decoded.OutputMarking != core.OutputMarkingSimulated || decoded.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("JSON 诚实标记 = %#v", decoded)
	}
	if decoded.SatReq007 != SatReq007NotSatisfied || decoded.StageF != StageFNotMet {
		t.Fatalf("JSON 诚实边界 = %#v", decoded)
	}
	if decoded.HonestyNote == "" {
		t.Fatal("JSON 缺少 honesty_note")
	}
	if _, err := FormatPackPresets(report, "xml"); err == nil {
		t.Fatal("未知格式应拒绝")
	}
	if _, err := FormatPackPresets(report, "csv"); err == nil {
		t.Fatal("csv 格式应拒绝")
	}
}

func TestListPackPresetsCrossDirIndependent(t *testing.T) {
	restore := chdirForTest(t, t.TempDir())
	defer restore()
	report, err := ListPackPresets()
	if err != nil {
		t.Fatal(err)
	}
	if report.Count != 3 {
		t.Fatalf("跨目录模板数量 = %d", report.Count)
	}
}

func assertPackPresetCatalogHonesty(t *testing.T, report PackPresetCatalogReport) {
	t.Helper()
	if report.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("output_marking = %s", report.OutputMarking)
	}
	if report.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("scientific_status = %s", report.ScientificStatus)
	}
	if report.SatReq007 != SatReq007NotSatisfied || report.StageF != StageFNotMet {
		t.Fatalf("诚实边界 = %#v", report)
	}
	if !strings.Contains(report.HonestyNote, "仅展示内置权衡资料包模板的结构摘要与 SHA-256 身份") || !strings.Contains(report.HonestyNote, "未运行仿真求解") {
		t.Fatalf("诚实说明 = %s", report.HonestyNote)
	}
}
