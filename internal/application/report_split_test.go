package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestLeafCellMissingNumericAndText(t *testing.T) {
	t.Parallel()
	leaves := map[string]string{
		"orbit.altitude_m.value": "500000",
		"scheme_id":              "scheme-a",
		"empty":                  "",
	}
	if got := leafCell(leaves, "missing.path"); got != reportMissing {
		t.Fatalf("missing path = %q", got)
	}
	if got := leafCell(leaves, "empty"); got != reportMissing {
		t.Fatalf("empty value = %q", got)
	}
	if got := leafCell(leaves, "orbit.altitude_m.value"); got != "500000.000000" {
		t.Fatalf("numeric leaf = %q", got)
	}
	if got := leafCell(leaves, "scheme_id"); got != "scheme-a" {
		t.Fatalf("text leaf = %q", got)
	}
}

func TestNormalizeCompareReportFormatBoundaries(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", ReportFormatMD, ReportFormatMarkdown} {
		got, err := normalizeCompareReportFormat(in)
		if err != nil || got != ReportFormatMarkdown {
			t.Fatalf("normalize(%q) = %q, %v", in, got, err)
		}
	}
	got, err := normalizeCompareReportFormat(ReportFormatJSON)
	if err != nil || got != ReportFormatJSON {
		t.Fatalf("json normalize = %q, %v", got, err)
	}
	_, err = normalizeCompareReportFormat("xml")
	if err == nil {
		t.Fatal("未知格式应拒绝")
	}
	var input *core.InputError
	if !asInputError(err, &input) || input.Path != "format" {
		t.Fatalf("error = %T %v", err, err)
	}
}

func TestDirectionLabelAndMarkdownEmptyInputs(t *testing.T) {
	t.Parallel()
	if directionLabel(DirectionIncrease) != "方案 B 高于方案 A" {
		t.Fatal("increase 标签变化")
	}
	if directionLabel(DirectionDecrease) != "方案 B 低于方案 A" {
		t.Fatal("decrease 标签变化")
	}
	if directionLabel(DirectionUnchanged) != "不变" {
		t.Fatal("unchanged 标签变化")
	}
	if directionLabel(DirectionMissing) != "缺失" || directionLabel("other") != "缺失" {
		t.Fatal("missing 标签变化")
	}

	text := FormatCompareReportMarkdown(CompareReport{
		Headline: "indigit-sat compare-report",
		Honesty: ReportHonesty{
			OutputMarking:    "simulated",
			ScientificStatus: "unverified",
			SatReq007:        SatReq007NotSatisfied,
			StageF:           StageFNotMet,
			Note:             "边界空报告",
		},
	})
	if !strings.Contains(text, "没有可比较的物理输入差。") {
		t.Fatalf("空输入差未写出:\n%s", text)
	}
	for _, want := range []string{"simulated", "unverified", "SAT-REQ-007: not_satisfied", "Stage F: not_met"} {
		if !strings.Contains(text, want) {
			t.Fatalf("空报告缺少 %q\n%s", want, text)
		}
	}
}

func TestSplitCompareRowsRejectsMissingCoreQuantity(t *testing.T) {
	t.Parallel()
	_, _, err := splitCompareRows(Comparison{})
	if err == nil || !strings.Contains(err.Error(), "对照缺少核心量") {
		t.Fatalf("missing core error = %v", err)
	}
}

func TestBuildCompareReportRejectsMissingFrozenIdentity(t *testing.T) {
	t.Parallel()
	_, err := BuildCompareReport(core.Scheme{}, core.Scheme{}, Comparison{})
	if err == nil || !strings.Contains(err.Error(), "对照缺少冻结身份") {
		t.Fatalf("missing identity error = %v", err)
	}
}
