package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

func FuzzBatchCompareSourcesPresets(f *testing.F) {
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, "")
	f.Add(schemes.PresetScheme6UDD, schemes.PresetScheme6UAM, schemes.PresetSchemeA)
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeA, schemes.PresetSchemeA)
	f.Add("  scheme-a  ", "scheme-6u-dd", "")
	f.Add("SCHEME-A", schemes.PresetSchemeB, "")
	f.Add("scheme-unknown", schemes.PresetSchemeA, "")
	f.Add("", schemes.PresetSchemeB, "")
	f.Add("scheme-a\x00", schemes.PresetSchemeA, "")
	f.Add("scheme-a/../scheme-b", "configs/schemes/scheme-a.json", "")
	f.Add("preset:scheme-a", "a", "")
	f.Add("scheme-6u-dd ", " Scheme-6U-AM", "scheme-b")
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, "scheme-unknown")
	f.Fuzz(func(t *testing.T, first, second, extra string) {
		if len(first) > fuzzSchemePresetNameLimit || len(second) > fuzzSchemePresetNameLimit || len(extra) > fuzzSchemePresetNameLimit {
			return
		}
		assertBatchCompareSourcesPresetFuzz(t, first, second)
		if extra != "" {
			assertBatchCompareSourcesPresetFuzz(t, first, second, extra)
		}
	})
}

func assertBatchCompareSourcesPresetFuzz(t *testing.T, presets ...string) {
	t.Helper()
	sources := make([]BatchCompareSource, 0, len(presets))
	for _, preset := range presets {
		sources = append(sources, BatchCompareSource{Preset: preset})
	}
	report, err := BatchCompareSources(sources)
	if err != nil {
		assertReadablePresetError(t, err)
		assertZeroBatchCompareReport(t, report)
		return
	}
	for _, preset := range presets {
		assertLegalPresetResolved(t, preset)
	}
	if report.SchemeCount != len(presets) || len(report.Rows) != len(presets) {
		t.Fatalf("合法预设方案数 = %d / %d，期望 %d", report.SchemeCount, len(report.Rows), len(presets))
	}
	assertBatchCompareHonesty(t, report)
	assertHonestyStrings(t, report.OutputMarking, report.ScientificStatus, report.Honesty)
	md := FormatBatchCompareReportMarkdown(report)
	assertHonestyMarkdown(t, md)
	if !strings.Contains(md, "不排名") {
		t.Fatalf("权衡 markdown 缺少不排名\n%s", md)
	}
	js, jsonErr := FormatBatchCompareReportJSON(report)
	if jsonErr != nil {
		t.Fatal(jsonErr)
	}
	for _, want := range []string{`"output_marking": "simulated"`, `"scientific_status": "unverified"`, `"sat_req_007": "not_satisfied"`, `"stage_f": "not_met"`} {
		if !strings.Contains(js, want) {
			t.Fatalf("权衡 JSON 缺少 %q\n%s", want, js)
		}
	}
	csvText, csvErr := FormatBatchCompareReportCSV(report)
	if csvErr != nil {
		t.Fatal(csvErr)
	}
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
		if !strings.Contains(csvText, want) {
			t.Fatalf("权衡 CSV 缺少诚实列 %q\n%s", want, csvText)
		}
	}
}
