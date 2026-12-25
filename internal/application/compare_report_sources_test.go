package application

import (
	"strings"
	"testing"
)

func TestCompareReportSourcesPresetPairsAndFileMix(t *testing.T) {
	presetReport, err := CompareReportSources(
		CompareReportSource{Preset: "scheme-a"},
		CompareReportSource{Preset: "scheme-b"},
	)
	if err != nil {
		t.Fatal(err)
	}
	fileReport := mustSchemeReport(t)
	assertCompareReportEqual(t, fileReport, presetReport)
	assertCompareReportHonesty(t, presetReport)
	if presetReport.SchemeA.FrozenIdentity != validateSchemeAIdentity || presetReport.SchemeB.FrozenIdentity != validateSchemeBIdentity {
		t.Fatalf("预设冻结身份 = %s / %s", presetReport.SchemeA.FrozenIdentity, presetReport.SchemeB.FrozenIdentity)
	}

	mixed, err := CompareReportSources(
		CompareReportSource{Preset: "scheme-a"},
		CompareReportSource{Path: "../../configs/schemes/scheme-b.json"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareReportEqual(t, fileReport, mixed)

	fileToPreset, err := CompareReportSources(
		CompareReportSource{Path: "../../configs/schemes/scheme-a.json"},
		CompareReportSource{Preset: "scheme-b"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareReportEqual(t, fileReport, fileToPreset)

	sixU, err := CompareReportSources(
		CompareReportSource{Preset: "scheme-6u-dd"},
		CompareReportSource{Preset: "scheme-6u-am"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if sixU.SchemeA.ID != "scheme-6u-dd" || sixU.SchemeB.ID != "scheme-6u-am" {
		t.Fatalf("6U 方案编号 = %s / %s", sixU.SchemeA.ID, sixU.SchemeB.ID)
	}
	assertCompareReportHonesty(t, sixU)

	md, err := FormatCompareReport(presetReport, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"simulated", "unverified", "SAT-REQ-007: not_satisfied", "Stage F: not_met"} {
		if !strings.Contains(md, want) {
			t.Fatalf("预设 markdown 缺少 %q\n%s", want, md)
		}
	}
	js, err := FormatCompareReport(presetReport, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	jsAgain, err := FormatCompareReport(presetReport, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if js != jsAgain {
		t.Fatal("预设 JSON 不是逐字节一致")
	}
}

func TestCompareReportSourcesPresetIndependentOfWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	report, err := CompareReportSources(
		CompareReportSource{Preset: "scheme-a"},
		CompareReportSource{Preset: "scheme-6u-dd"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if report.SchemeA.ID != "scheme-a" || report.SchemeB.ID != "scheme-6u-dd" {
		t.Fatalf("工作目录变化后 scheme_id = %s / %s", report.SchemeA.ID, report.SchemeB.ID)
	}
	if report.SchemeA.FrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("工作目录变化后方案 A 冻结身份 = %s", report.SchemeA.FrozenIdentity)
	}
	assertCompareReportHonesty(t, report)
}

func TestCompareReportSourcesRejectsUnknownAndExclusive(t *testing.T) {
	if _, err := CompareReportSources(
		CompareReportSource{Preset: "scheme-unknown"},
		CompareReportSource{Preset: "scheme-a"},
	); err == nil {
		t.Fatal("未知预设应拒绝")
	}
	if _, err := CompareReportSources(
		CompareReportSource{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"},
		CompareReportSource{Preset: "scheme-b"},
	); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	}
	if _, err := CompareReportSources(
		CompareReportSource{},
		CompareReportSource{Preset: "scheme-b"},
	); err == nil {
		t.Fatal("一侧缺省应拒绝")
	}
}

func TestCompareReportSourcesWithPortsParity(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	want, err := CompareReportSources(
		CompareReportSource{Preset: "scheme-a"},
		CompareReportSource{Preset: "scheme-b"},
	)
	if err != nil {
		t.Fatal(err)
	}
	got, err := CompareReportSourcesWithPorts(
		CompareReportSource{Preset: "scheme-a"},
		CompareReportSource{Preset: "scheme-b"},
		ports,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareReportEqual(t, want, got)

	if _, err := CompareReportSourcesWithPorts(
		CompareReportSource{Preset: "scheme-a"},
		CompareReportSource{Preset: "scheme-b"},
		Ports{},
	); err == nil {
		t.Fatal("空端口应拒绝")
	}
}

func TestCompareReportSourcesConcurrentStayByteIdentical(t *testing.T) {
	want, err := CompareReportSources(
		CompareReportSource{Preset: "scheme-a"},
		CompareReportSource{Preset: "scheme-b"},
	)
	if err != nil {
		t.Fatal(err)
	}
	wantMD, err := FormatCompareReport(want, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	errCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			report, err := CompareReportSources(
				CompareReportSource{Preset: "scheme-a"},
				CompareReportSource{Preset: "scheme-b"},
			)
			if err != nil {
				errCh <- err.Error()
				return
			}
			md, err := FormatCompareReport(report, ReportFormatMarkdown)
			if err != nil {
				errCh <- err.Error()
				return
			}
			if md != wantMD {
				errCh <- "并发预设对照报告与基线不一致"
				return
			}
			errCh <- ""
		}()
	}
	for i := 0; i < 8; i++ {
		if msg := <-errCh; msg != "" {
			t.Fatal(msg)
		}
	}
}

func assertCompareReportEqual(t *testing.T, want, got CompareReport) {
	t.Helper()
	wantJSON, err := FormatCompareReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatCompareReportJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("对照报告 JSON 不一致")
	}
	wantMD := FormatCompareReportMarkdown(want)
	gotMD := FormatCompareReportMarkdown(got)
	if wantMD != gotMD {
		t.Fatal("对照报告 Markdown 不一致")
	}
}

func assertCompareReportHonesty(t *testing.T, report CompareReport) {
	t.Helper()
	if report.OutputMarking != "simulated" || report.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %s / %s", report.OutputMarking, report.ScientificStatus)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段门 = %s / %s", report.Honesty.SatReq007, report.Honesty.StageF)
	}
}
