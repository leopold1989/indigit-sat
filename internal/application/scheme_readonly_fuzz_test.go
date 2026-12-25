package application

import (
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	fuzzSchemeJSONLimit   = 64 << 10
	fuzzReportFormatLimit = 64
)

func FuzzDiffSchemes(f *testing.F) {
	schemeA := fuzzReadSchemeBytes(f, "scheme-a.json")
	schemeB := fuzzReadSchemeBytes(f, "scheme-b.json")
	scheme6UDD := fuzzReadSchemeBytes(f, "scheme-6u-dd.json")
	scheme6UAM := fuzzReadSchemeBytes(f, "scheme-6u-am.json")
	f.Add(schemeA, schemeB, ReportFormatMarkdown)
	f.Add(schemeA, schemeA, ReportFormatJSON)
	f.Add(scheme6UDD, scheme6UAM, "")
	f.Add(schemeA, schemeB, "xml")
	f.Add([]byte(`{}`), []byte(`[]`), ReportFormatMarkdown)
	f.Add([]byte(`null`), []byte(``), ReportFormatJSON)
	f.Add([]byte(`{"schema":"indigit-sat.scheme/v0"}`), schemeA, "csv")
	f.Add([]byte(`{`), schemeB, ReportFormatMarkdown)
	f.Fuzz(func(t *testing.T, base, head []byte, format string) {
		if len(base) > fuzzSchemeJSONLimit || len(head) > fuzzSchemeJSONLimit || len(format) > fuzzReportFormatLimit {
			return
		}
		baseSide, baseErr := loadSchemeDiffSideBytes("base", "fuzz-base.json", base)
		headSide, headErr := loadSchemeDiffSideBytes("head", "fuzz-head.json", head)
		if baseErr != nil || headErr != nil {
			if baseErr != nil && strings.TrimSpace(baseErr.Error()) == "" {
				t.Fatal("畸形基线方案应返回可读错误")
			}
			if headErr != nil && strings.TrimSpace(headErr.Error()) == "" {
				t.Fatal("畸形对照方案应返回可读错误")
			}
			return
		}
		report, err := buildSchemeDiffReport(baseSide, headSide)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("合法方案对比失败时应返回可读错误")
			}
			return
		}
		assertSchemeDiffFuzzSuccess(t, report)
		assertSchemeDiffFormatNoPanic(t, report, format)
	})
}

func FuzzBuildSchemeSummary(f *testing.F) {
	f.Add(fuzzReadSchemeBytes(f, "scheme-a.json"), ReportFormatMarkdown)
	f.Add(fuzzReadSchemeBytes(f, "scheme-b.json"), ReportFormatJSON)
	f.Add(fuzzReadSchemeBytes(f, "scheme-6u-dd.json"), "")
	f.Add(fuzzReadSchemeBytes(f, "scheme-6u-am.json"), "xml")
	f.Add([]byte(`{}`), ReportFormatMarkdown)
	f.Add([]byte(`[]`), ReportFormatJSON)
	f.Add([]byte(`null`), "")
	f.Add([]byte(``), "csv")
	f.Add([]byte(`{"schema":"indigit-sat.scheme/v0"}`), ReportFormatMarkdown)
	f.Add([]byte(`{`), ReportFormatJSON)
	f.Fuzz(func(t *testing.T, data []byte, format string) {
		if len(data) > fuzzSchemeJSONLimit || len(format) > fuzzReportFormatLimit {
			return
		}
		report, err := buildSchemeSummary(schemeSummarySourceFile, "fuzz-scheme.json", data)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("畸形方案摘要应返回可读错误")
			}
			return
		}
		assertSchemeSummaryFuzzSuccess(t, report)
		assertSchemeSummaryFormatNoPanic(t, report, format)
	})
}

func fuzzReadSchemeBytes(f *testing.F, name string) []byte {
	f.Helper()
	raw, err := os.ReadFile("../../configs/schemes/" + name)
	if err != nil {
		f.Fatal(err)
	}
	return raw
}

func assertSchemeDiffFuzzSuccess(t *testing.T, report SchemeDiffReport) {
	t.Helper()
	assertReportHonestyComplete(t, report.Honesty)
	if report.ChangeCount != len(report.Entries) {
		t.Fatalf("change_count = %d，entries = %d", report.ChangeCount, len(report.Entries))
	}
	if report.Identical != (report.ChangeCount == 0) {
		t.Fatalf("identical = %v，change_count = %d", report.Identical, report.ChangeCount)
	}
	if report.ChangeCount < 0 {
		t.Fatalf("change_count 为负: %d", report.ChangeCount)
	}
}

func assertSchemeSummaryFuzzSuccess(t *testing.T, report SchemeSummaryReport) {
	t.Helper()
	assertReportHonestyComplete(t, report.Honesty)
	want := []string{"orbit", "energy", "thermal", "payload", "attitude", "structure"}
	if len(report.Groups) != len(want) {
		t.Fatalf("分组数 = %d", len(report.Groups))
	}
	for i, id := range want {
		if report.Groups[i].ID != id {
			t.Fatalf("分组 %d = %s, want %s", i, report.Groups[i].ID, id)
		}
		if strings.TrimSpace(report.Groups[i].Title) == "" {
			t.Fatalf("分组 %s 缺少标题", id)
		}
		if len(report.Groups[i].Fields) == 0 {
			t.Fatalf("分组 %s 为空", id)
		}
	}
}

func assertReportHonestyComplete(t *testing.T, honesty ReportHonesty) {
	t.Helper()
	if honesty.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("output_marking = %s", honesty.OutputMarking)
	}
	if honesty.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("scientific_status = %s", honesty.ScientificStatus)
	}
	if honesty.SatReq007 != SatReq007NotSatisfied {
		t.Fatalf("sat_req_007 = %s", honesty.SatReq007)
	}
	if honesty.StageF != StageFNotMet {
		t.Fatalf("stage_f = %s", honesty.StageF)
	}
	if strings.TrimSpace(honesty.Note) == "" {
		t.Fatal("诚实说明为空")
	}
}

func assertSchemeDiffFormatNoPanic(t *testing.T, report SchemeDiffReport, format string) {
	t.Helper()
	text, err := FormatSchemeDiffReport(report, format)
	if err != nil {
		if strings.TrimSpace(err.Error()) == "" {
			t.Fatal("差异报告格式失败时应返回可读错误")
		}
		return
	}
	if strings.TrimSpace(text) == "" {
		t.Fatal("差异报告格式成功后文本为空")
	}
}

func assertSchemeSummaryFormatNoPanic(t *testing.T, report SchemeSummaryReport, format string) {
	t.Helper()
	text, err := FormatSchemeSummaryReport(report, format)
	if err != nil {
		if strings.TrimSpace(err.Error()) == "" {
			t.Fatal("方案摘要格式失败时应返回可读错误")
		}
		return
	}
	if strings.TrimSpace(text) == "" {
		t.Fatal("方案摘要格式成功后文本为空")
	}
}
