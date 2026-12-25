package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func FuzzCompareReportAndSweepPresets(f *testing.F) {
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB)
	f.Add(schemes.PresetScheme6UDD, schemes.PresetScheme6UAM)
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeA)
	f.Add("  scheme-a  ", "scheme-6u-dd")
	f.Add("SCHEME-A", schemes.PresetSchemeB)
	f.Add("scheme-unknown", schemes.PresetSchemeA)
	f.Add("", schemes.PresetSchemeB)
	f.Add("scheme-a\x00", schemes.PresetSchemeA)
	f.Add("scheme-a/../scheme-b", "configs/schemes/scheme-a.json")
	f.Add("preset:scheme-a", "a")
	f.Add("scheme-6u-dd ", " Scheme-6U-AM")
	f.Fuzz(func(t *testing.T, aPreset, bPreset string) {
		if len(aPreset) > fuzzSchemePresetNameLimit || len(bPreset) > fuzzSchemePresetNameLimit {
			return
		}
		assertCompareReportPresetFuzz(t, aPreset, bPreset)
		assertSweepPresetFuzz(t, aPreset)
		assertSweepGridPresetFuzz(t, bPreset)
	})
}

func assertCompareReportPresetFuzz(t *testing.T, aPreset, bPreset string) {
	t.Helper()
	report, err := CompareReportSources(
		CompareReportSource{Preset: aPreset},
		CompareReportSource{Preset: bPreset},
	)
	if err != nil {
		assertReadablePresetError(t, err)
		return
	}
	assertLegalPresetResolved(t, aPreset)
	assertLegalPresetResolved(t, bPreset)
	assertCompareReportHonesty(t, report)
	assertHonestyStrings(t, report.OutputMarking, report.ScientificStatus, report.Honesty)
	md, formatErr := FormatCompareReport(report, ReportFormatMarkdown)
	if formatErr != nil {
		t.Fatal(formatErr)
	}
	assertHonestyMarkdown(t, md)
}

func assertSweepPresetFuzz(t *testing.T, preset string) {
	t.Helper()
	report, err := RunSweepFromSource(SweepSchemeSource{Preset: preset}, SweepParams{
		Param: SweepParamLTANHours,
		From:  6,
		To:    7.5,
		Step:  1.5,
	})
	if err != nil {
		assertReadablePresetError(t, err)
		return
	}
	assertLegalPresetResolved(t, preset)
	assertSweepHonesty(t, report)
	assertHonestyStrings(t, report.OutputMarking, report.ScientificStatus, report.Honesty)
}

func assertSweepGridPresetFuzz(t *testing.T, preset string) {
	t.Helper()
	report, err := RunSweepGridFromSource(SweepSchemeSource{Preset: preset}, SweepGridParams{
		XParam: SweepParamAltitudeM,
		XMin:   500000,
		XMax:   600000,
		XSteps: 2,
		YParam: SweepParamLTANHours,
		YMin:   10,
		YMax:   11,
		YSteps: 2,
	})
	if err != nil {
		assertReadablePresetError(t, err)
		return
	}
	assertLegalPresetResolved(t, preset)
	assertSweepGridHonesty(t, report)
	assertHonestyStrings(t, report.OutputMarking, report.ScientificStatus, report.Honesty)
	md := FormatSweepGridReportMarkdown(report)
	assertHonestyMarkdown(t, md)
}

func assertReadablePresetError(t *testing.T, err error) {
	t.Helper()
	if strings.TrimSpace(err.Error()) == "" {
		t.Fatal("非法预设应返回可读错误")
	}
}

func assertLegalPresetResolved(t *testing.T, preset string) {
	t.Helper()
	if _, err := ResolveShowSchemePreset(preset); err != nil {
		t.Fatalf("成功路径上的预设应可解析: %q: %v", preset, err)
	}
}

func assertHonestyStrings(t *testing.T, marking, status string, honesty ReportHonesty) {
	t.Helper()
	if marking != "simulated" || status != "unverified" {
		t.Fatalf("诚实标记 = %s / %s", marking, status)
	}
	if honesty.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("honesty.output_marking = %s", honesty.OutputMarking)
	}
	if honesty.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("honesty.scientific_status = %s", honesty.ScientificStatus)
	}
	if honesty.SatReq007 != SatReq007NotSatisfied {
		t.Fatalf("sat_req_007 = %s", honesty.SatReq007)
	}
	if honesty.StageF != StageFNotMet {
		t.Fatalf("stage_f = %s", honesty.StageF)
	}
}

func assertHonestyMarkdown(t *testing.T, text string) {
	t.Helper()
	for _, want := range []string{"simulated", "unverified", "SAT-REQ-007: not_satisfied", "Stage F: not_met"} {
		if !strings.Contains(text, want) {
			t.Fatalf("报告缺少 %q\n%s", want, text)
		}
	}
}
