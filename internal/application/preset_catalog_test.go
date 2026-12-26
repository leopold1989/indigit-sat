package application

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestBuildPresetCatalogDeterministicOrderAndIdentities(t *testing.T) {
	report, err := BuildPresetCatalog()
	if err != nil {
		t.Fatal(err)
	}
	again, err := BuildPresetCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if report.Count != 6 || len(report.Presets) != 6 {
		t.Fatalf("预设数量 = %d / %d", report.Count, len(report.Presets))
	}
	wantIDs := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am", "scheme-3u-dd", "scheme-3u-am"}
	if got := schemes.PresetIDs(); strings.Join(got, ",") != strings.Join(wantIDs, ",") {
		t.Fatalf("PresetIDs = %v", got)
	}
	wantAltitude := []float64{500000, 600000, 520000, 520000, 520000, 520000}
	wantLTAN := []float64{6, 10.5, 6, 10.5, 6, 10.5}
	wantNames := []string{"方案 A", "方案 B", "6U 晨昏轨预设", "6U 上午轨预设", "3U 晨昏轨预设", "3U 上午轨预设"}
	for i, id := range wantIDs {
		entry := report.Presets[i]
		if entry.PresetID != id || entry.SchemeID != id {
			t.Fatalf("第 %d 条 = %#v", i, entry)
		}
		if entry.Name != wantNames[i] {
			t.Fatalf("%s 名称 = %s", id, entry.Name)
		}
		if entry.AltitudeM != wantAltitude[i] || entry.LTANHours != wantLTAN[i] {
			t.Fatalf("%s 轨道 = %v / %v", id, entry.AltitudeM, entry.LTANHours)
		}
		if entry.MassKg != reportMissing {
			t.Fatalf("%s 总质量 = %s, want missing", id, entry.MassKg)
		}
		raw, err := schemes.PresetBytes(id)
		if err != nil {
			t.Fatal(err)
		}
		if entry.SourceSHA256 != "sha256:"+core.HashBytes(raw) {
			t.Fatalf("%s 源哈希 = %s", id, entry.SourceSHA256)
		}
		disk, err := os.ReadFile(filepath.Join("..", "..", "configs", "schemes", id+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if entry.SourceSHA256 != "sha256:"+core.HashBytes(disk) {
			t.Fatalf("%s 嵌入源哈希与磁盘不一致", id)
		}
		if again.Presets[i] != entry {
			t.Fatalf("%s 两次构建不一致", id)
		}
	}
	if report.Presets[0].FrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("scheme-a 冻结身份 = %s", report.Presets[0].FrozenIdentity)
	}
	if report.Presets[1].FrozenIdentity != validateSchemeBIdentity {
		t.Fatalf("scheme-b 冻结身份 = %s", report.Presets[1].FrozenIdentity)
	}
	assertPresetCatalogHonesty(t, report)
}

func TestFormatPresetCatalogReportTextMarkdownJSON(t *testing.T) {
	report, err := BuildPresetCatalog()
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatPresetCatalogReport(report, ReportFormatText)
	if err != nil {
		t.Fatal(err)
	}
	textAgain, err := FormatPresetCatalogReport(report, "")
	if err != nil {
		t.Fatal(err)
	}
	if text != textAgain {
		t.Fatal("空格式应与 text 一致")
	}
	md, err := FormatPresetCatalogReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	mdAgain, err := FormatPresetCatalogReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if md != mdAgain {
		t.Fatal("markdown 不是逐字节一致")
	}
	js, err := FormatPresetCatalogReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	jsAgain, err := FormatPresetCatalogReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if js != jsAgain {
		t.Fatal("JSON 不是逐字节一致")
	}
	for _, body := range []string{text, md, js} {
		for _, want := range []string{
			"scheme-a",
			"scheme-b",
			"scheme-6u-dd",
			"scheme-6u-am",
			validateSchemeAIdentity,
			validateSchemeBIdentity,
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
	}
	if !strings.Contains(text, "内置预设方案索引") || !strings.Contains(text, "总质量: missing") {
		t.Fatalf("text 清单不完整\n%s", text)
	}
	if !strings.Contains(md, "# 内置预设方案索引") || !strings.Contains(md, "| preset_id |") {
		t.Fatalf("markdown 索引表不完整\n%s", md)
	}
	var decoded PresetCatalogReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Count != 6 || len(decoded.Presets) != 6 {
		t.Fatalf("JSON 报告 = %#v", decoded)
	}
	if decoded.Presets[0].FrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("JSON scheme-a 身份 = %s", decoded.Presets[0].FrozenIdentity)
	}
	if decoded.Presets[1].FrozenIdentity != validateSchemeBIdentity {
		t.Fatalf("JSON scheme-b 身份 = %s", decoded.Presets[1].FrozenIdentity)
	}
	if decoded.Honesty.SatReq007 != SatReq007NotSatisfied || decoded.Honesty.StageF != StageFNotMet {
		t.Fatalf("JSON 诚实边界 = %#v", decoded.Honesty)
	}
	if _, err := FormatPresetCatalogReport(report, "xml"); err == nil {
		t.Fatal("未知格式应拒绝")
	}
	if _, err := FormatPresetCatalogReport(report, "csv"); err == nil {
		t.Fatal("csv 格式应拒绝")
	}
}

func assertPresetCatalogHonesty(t *testing.T, report PresetCatalogReport) {
	t.Helper()
	if report.Honesty.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("output_marking = %s", report.Honesty.OutputMarking)
	}
	if report.Honesty.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("scientific_status = %s", report.Honesty.ScientificStatus)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("诚实边界 = %#v", report.Honesty)
	}
	if !strings.Contains(report.Honesty.Note, "仅展示内置静态预设方案元数据与冻结身份") || !strings.Contains(report.Honesty.Note, "未运行仿真求解") {
		t.Fatalf("诚实说明 = %s", report.Honesty.Note)
	}
}
