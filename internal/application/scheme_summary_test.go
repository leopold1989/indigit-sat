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

func TestBuildSchemeSummaryFromFilePresetAB(t *testing.T) {
	cases := []struct {
		path     string
		id       string
		identity string
	}{
		{"../../configs/schemes/scheme-a.json", "scheme-a", validateSchemeAIdentity},
		{"../../configs/schemes/scheme-b.json", "scheme-b", validateSchemeBIdentity},
	}
	for _, item := range cases {
		t.Run(item.id, func(t *testing.T) {
			before, err := os.ReadFile(item.path)
			if err != nil {
				t.Fatal(err)
			}
			report, err := BuildSchemeSummaryFromFile(item.path)
			if err != nil {
				t.Fatal(err)
			}
			if report.SourceKind != schemeSummarySourceFile || report.Source != item.path {
				t.Fatalf("来源 = %s %s", report.SourceKind, report.Source)
			}
			if report.SchemeID != item.id {
				t.Fatalf("scheme_id = %s", report.SchemeID)
			}
			if report.FrozenIdentity != item.identity {
				t.Fatalf("冻结身份 = %s, want %s", report.FrozenIdentity, item.identity)
			}
			if report.SourceSHA256 != "sha256:"+core.HashBytes(before) {
				t.Fatalf("源哈希 = %s", report.SourceSHA256)
			}
			assertSchemeSummaryHonesty(t, report)
			assertSchemeSummaryHasGroups(t, report)
			after, err := os.ReadFile(item.path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("摘要改写了源文件")
			}
		})
	}
}

func TestBuildSchemeSummaryFromPresetMatchesDisk(t *testing.T) {
	for _, id := range SupportedShowSchemePresets() {
		t.Run(id, func(t *testing.T) {
			path := filepath.Join("..", "..", "configs", "schemes", id+".json")
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fromFile, err := BuildSchemeSummaryFromFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fromPreset, err := BuildSchemeSummaryFromPreset(id)
			if err != nil {
				t.Fatal(err)
			}
			if fromPreset.SourceKind != schemeSummarySourcePreset || fromPreset.Source != id {
				t.Fatalf("预设来源 = %s %s", fromPreset.SourceKind, fromPreset.Source)
			}
			if fromPreset.SchemeID != id {
				t.Fatalf("scheme_id = %s", fromPreset.SchemeID)
			}
			if fromPreset.SourceSHA256 != fromFile.SourceSHA256 {
				t.Fatalf("预设源哈希 %s 与磁盘 %s 不一致", fromPreset.SourceSHA256, fromFile.SourceSHA256)
			}
			if fromPreset.FrozenIdentity != fromFile.FrozenIdentity {
				t.Fatalf("预设冻结身份 %s 与磁盘 %s 不一致", fromPreset.FrozenIdentity, fromFile.FrozenIdentity)
			}
			if fromPreset.SourceSHA256 != "sha256:"+core.HashBytes(before) {
				t.Fatalf("源哈希 = %s", fromPreset.SourceSHA256)
			}
			assertSchemeSummaryHonesty(t, fromPreset)
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("读取预设改写了磁盘文件")
			}
		})
	}
}

func TestBuildSchemeSummaryRejectsInvalidAndUnknownPreset(t *testing.T) {
	if _, err := BuildSchemeSummaryFromFile(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("缺失文件应拒绝")
	}
	if _, err := BuildSchemeSummaryFromFile(""); err == nil {
		t.Fatal("空路径应拒绝")
	}
	dir := t.TempDir()
	invalid := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildSchemeSummaryFromFile(invalid); err == nil {
		t.Fatal("非法 JSON 应拒绝")
	}
	if _, err := BuildSchemeSummaryFromPreset("scheme-unknown"); err == nil {
		t.Fatal("未知预设应拒绝")
	}
	if _, err := BuildSchemeSummaryFromPreset("a"); err == nil {
		t.Fatal("别名预设应拒绝")
	}
}

func TestFormatSchemeSummaryReportMarkdownAndJSON(t *testing.T) {
	report, err := BuildSchemeSummaryFromFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	md, err := FormatSchemeSummaryReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	mdAgain, err := FormatSchemeSummaryReport(report, "")
	if err != nil {
		t.Fatal(err)
	}
	if md != mdAgain {
		t.Fatal("空格式应与 markdown 一致")
	}
	js, err := FormatSchemeSummaryReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	jsAgain, err := FormatSchemeSummaryReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if js != jsAgain {
		t.Fatal("JSON 格式不是逐字节一致")
	}
	for _, want := range []string{
		"方案摘要与冻结身份卡",
		"scheme-a",
		"方案 A",
		validateSchemeAIdentity,
		"轨道高度",
		"升交点地方时 LTAN",
		"蓄电池容量",
		"第一块散热面",
		"载荷/成像",
		"姿态模式",
		"本体尺寸",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
		"仅展示静态方案输入参数",
		"未运行仿真求解",
		"不是科学验收",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown 缺少 %q\n%s", want, md)
		}
	}
	var decoded SchemeSummaryReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.SchemeID != "scheme-a" || decoded.FrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("JSON 报告 = %#v", decoded)
	}
	if decoded.Honesty.SatReq007 != SatReq007NotSatisfied || decoded.Honesty.StageF != StageFNotMet {
		t.Fatalf("JSON 诚实边界 = %#v", decoded.Honesty)
	}
	if _, err := FormatSchemeSummaryReport(report, "xml"); err == nil {
		t.Fatal("未知格式应拒绝")
	}
}

func assertSchemeSummaryHonesty(t *testing.T, report SchemeSummaryReport) {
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
	if !strings.Contains(report.Honesty.Note, "仅展示静态方案输入参数") || !strings.Contains(report.Honesty.Note, "未运行仿真求解") {
		t.Fatalf("诚实说明 = %s", report.Honesty.Note)
	}
}

func assertSchemeSummaryHasGroups(t *testing.T, report SchemeSummaryReport) {
	t.Helper()
	want := []string{"orbit", "energy", "thermal", "payload", "attitude", "structure"}
	if len(report.Groups) != len(want) {
		t.Fatalf("分组数 = %d", len(report.Groups))
	}
	for i, id := range want {
		if report.Groups[i].ID != id {
			t.Fatalf("分组 %d = %s, want %s", i, report.Groups[i].ID, id)
		}
		if len(report.Groups[i].Fields) == 0 {
			t.Fatalf("分组 %s 为空", id)
		}
	}
}
