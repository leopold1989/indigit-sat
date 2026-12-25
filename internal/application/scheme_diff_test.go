package application

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestDiffSchemesIdenticalPreset(t *testing.T) {
	path := "../../configs/schemes/scheme-a.json"
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DiffSchemes(path, path)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Identical || report.ChangeCount != 0 || len(report.Entries) != 0 {
		t.Fatalf("同方案应零差异: %#v", report)
	}
	if report.Base.SchemeID != "scheme-a" || report.Head.SchemeID != "scheme-a" {
		t.Fatalf("scheme_id = %s / %s", report.Base.SchemeID, report.Head.SchemeID)
	}
	if report.Base.FrozenIdentity != validateSchemeAIdentity || report.Head.FrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("冻结身份 = %s / %s", report.Base.FrozenIdentity, report.Head.FrozenIdentity)
	}
	if report.Base.SourceSHA256 != "sha256:"+core.HashBytes(before) {
		t.Fatalf("源哈希 = %s", report.Base.SourceSHA256)
	}
	assertSchemeDiffHonesty(t, report)
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("对比改写了源文件")
	}
}

func TestDiffSchemesPresetAVsB(t *testing.T) {
	report, err := DiffSchemes("../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	if report.Identical || report.ChangeCount == 0 {
		t.Fatal("方案 A 与方案 B 应有差异")
	}
	if report.Base.SchemeID != "scheme-a" || report.Head.SchemeID != "scheme-b" {
		t.Fatalf("scheme_id = %s / %s", report.Base.SchemeID, report.Head.SchemeID)
	}
	if report.Base.FrozenIdentity != validateSchemeAIdentity || report.Head.FrozenIdentity != validateSchemeBIdentity {
		t.Fatalf("冻结身份 = %s / %s", report.Base.FrozenIdentity, report.Head.FrozenIdentity)
	}
	assertSchemeDiffHasPath(t, report, "id")
	assertSchemeDiffHasPath(t, report, "orbit.altitude_m.value")
	assertSchemeDiffHasPath(t, report, "orbit.nodal_local_time_h.value")
	assertSchemeDiffSorted(t, report)
	assertSchemeDiffHonesty(t, report)
}

func TestDiffSchemes6UDawnVsMorning(t *testing.T) {
	report, err := DiffSchemes("../../configs/schemes/scheme-6u-dd.json", "../../configs/schemes/scheme-6u-am.json")
	if err != nil {
		t.Fatal(err)
	}
	if report.Identical || report.ChangeCount == 0 {
		t.Fatal("6U 晨昏与上午应有差异")
	}
	if report.Base.SchemeID != "scheme-6u-dd" || report.Head.SchemeID != "scheme-6u-am" {
		t.Fatalf("scheme_id = %s / %s", report.Base.SchemeID, report.Head.SchemeID)
	}
	assertSchemeDiffHasPath(t, report, "orbit.nodal_local_time_h.value")
	assertSchemeDiffSorted(t, report)
	assertSchemeDiffHonesty(t, report)
}

func TestDiffSchemesRejectsUnknownFieldAndInvalidJSON(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	unknown := filepath.Join(dir, "unknown.json")
	mutated := bytes.Replace(raw, []byte(`"id": "scheme-a"`), []byte(`"id": "scheme-a", "unknown_field": 1`), 1)
	if bytes.Equal(raw, mutated) {
		t.Fatal("未能写入未知字段")
	}
	if err := os.WriteFile(unknown, mutated, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := DiffSchemes(unknown, "../../configs/schemes/scheme-a.json"); err == nil {
		t.Fatal("未知字段应拒绝")
	}

	invalid := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := DiffSchemes("../../configs/schemes/scheme-a.json", invalid); err == nil {
		t.Fatal("非法 JSON 应拒绝")
	}

	if _, err := DiffSchemes(filepath.Join(dir, "missing.json"), "../../configs/schemes/scheme-a.json"); err == nil {
		t.Fatal("缺失文件应拒绝")
	}
}

func TestFormatSchemeDiffReportMarkdownAndJSON(t *testing.T) {
	report, err := DiffSchemes("../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	md, err := FormatSchemeDiffReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	mdAgain, err := FormatSchemeDiffReport(report, "")
	if err != nil {
		t.Fatal(err)
	}
	if md != mdAgain {
		t.Fatal("空格式应与 markdown 一致")
	}
	js, err := FormatSchemeDiffReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	jsAgain, err := FormatSchemeDiffReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if js != jsAgain {
		t.Fatal("JSON 格式不是逐字节一致")
	}
	for _, want := range []string{
		"方案参数差异",
		"scheme-a",
		"scheme-b",
		"orbit.altitude_m.value",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
		"未运行仿真求解",
		"不是科学验收",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown 缺少 %q\n%s", want, md)
		}
	}
	var decoded SchemeDiffReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ChangeCount != report.ChangeCount || decoded.Identical {
		t.Fatalf("JSON 报告 = %#v", decoded)
	}
	if decoded.Honesty.SatReq007 != SatReq007NotSatisfied || decoded.Honesty.StageF != StageFNotMet {
		t.Fatalf("JSON 诚实边界 = %#v", decoded.Honesty)
	}
	if _, err := FormatSchemeDiffReport(report, "xml"); err == nil {
		t.Fatal("未知格式应拒绝")
	}
}

func assertSchemeDiffHonesty(t *testing.T, report SchemeDiffReport) {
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
	if !strings.Contains(report.Honesty.Note, "未运行仿真求解") {
		t.Fatalf("诚实说明 = %s", report.Honesty.Note)
	}
}

func assertSchemeDiffHasPath(t *testing.T, report SchemeDiffReport, path string) {
	t.Helper()
	for _, entry := range report.Entries {
		if entry.Path == path {
			return
		}
	}
	t.Fatalf("差异未点名 %s: %#v", path, report.Entries)
}

func assertSchemeDiffSorted(t *testing.T, report SchemeDiffReport) {
	t.Helper()
	for i := 1; i < len(report.Entries); i++ {
		if report.Entries[i-1].Path >= report.Entries[i].Path {
			t.Fatalf("路径未按字典序: %s 然后 %s", report.Entries[i-1].Path, report.Entries[i].Path)
		}
	}
}
