package application

import (
	"strings"
	"testing"
)

func TestRunSweepFromSourcePresetMatchesFile(t *testing.T) {
	fileScheme, fileHash := load(t, "../../configs/schemes/scheme-a.json")
	want, err := RunSweep(SweepParams{
		Scheme:       fileScheme,
		SourceSHA256: fileHash,
		Param:        SweepParamAltitudeM,
		From:         500000,
		To:           600000,
		Step:         50000,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := RunSweepFromSource(SweepSchemeSource{Preset: "scheme-a"}, SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  50000,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertSweepReportEqual(t, want, got)
	assertSweepHonesty(t, got)
	if got.BaselineFrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("预设扫频冻结身份 = %s", got.BaselineFrozenIdentity)
	}

	fromFile, err := RunSweepFromSource(SweepSchemeSource{Path: "../../configs/schemes/scheme-a.json"}, SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  50000,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertSweepReportEqual(t, want, fromFile)
}

func TestRunSweepGridFromSourcePresetMatchesFile(t *testing.T) {
	fileScheme, fileHash := load(t, "../../configs/schemes/scheme-a.json")
	want, err := RunSweepGrid(SweepGridParams{
		Scheme:       fileScheme,
		SourceSHA256: fileHash,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         600000,
		XSteps:       2,
		YParam:       SweepParamLTANHours,
		YMin:         10,
		YMax:         11,
		YSteps:       2,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := RunSweepGridFromSource(SweepSchemeSource{Preset: "scheme-a"}, SweepGridParams{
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
		t.Fatal(err)
	}
	assertSweepGridReportEqual(t, want, got)
	assertSweepGridHonesty(t, got)
	if got.BaselineFrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("预设网格冻结身份 = %s", got.BaselineFrozenIdentity)
	}
}

func TestRunSweepFromSourceSixUPreset(t *testing.T) {
	report, err := RunSweepFromSource(SweepSchemeSource{Preset: "scheme-6u-dd"}, SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  50000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.BaselineID != "scheme-6u-dd" {
		t.Fatalf("6U 方案编号 = %s", report.BaselineID)
	}
	assertSweepHonesty(t, report)
}

func TestRunSweepFromSourcePresetIndependentOfWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	sweep, err := RunSweepFromSource(SweepSchemeSource{Preset: "scheme-a"}, SweepParams{
		Param: SweepParamLTANHours,
		From:  6,
		To:    7.5,
		Step:  1.5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sweep.BaselineID != "scheme-a" || sweep.BaselineFrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("工作目录变化后扫频基线 = %s %s", sweep.BaselineID, sweep.BaselineFrozenIdentity)
	}
	assertSweepHonesty(t, sweep)

	grid, err := RunSweepGridFromSource(SweepSchemeSource{Preset: "scheme-6u-am"}, SweepGridParams{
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
		t.Fatal(err)
	}
	if grid.BaselineID != "scheme-6u-am" {
		t.Fatalf("工作目录变化后网格基线 = %s", grid.BaselineID)
	}
	assertSweepGridHonesty(t, grid)
}

func TestRunSweepFromSourceRejectsUnknownAndExclusive(t *testing.T) {
	params := SweepParams{Param: SweepParamLTANHours, From: 6, To: 7.5, Step: 1.5}
	if _, err := RunSweepFromSource(SweepSchemeSource{Preset: "scheme-unknown"}, params); err == nil {
		t.Fatal("未知预设应拒绝")
	}
	if _, err := RunSweepFromSource(SweepSchemeSource{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"}, params); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	}
	if _, err := RunSweepFromSource(SweepSchemeSource{}, params); err == nil {
		t.Fatal("缺省来源应拒绝")
	}

	gridParams := SweepGridParams{
		XParam: SweepParamAltitudeM, XMin: 500000, XMax: 600000, XSteps: 2,
		YParam: SweepParamLTANHours, YMin: 10, YMax: 11, YSteps: 2,
	}
	if _, err := RunSweepGridFromSource(SweepSchemeSource{Preset: "a"}, gridParams); err == nil {
		t.Fatal("不带 scheme- 前缀的别名应拒绝")
	}
}

func TestRunSweepFromSourceWithPortsParity(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	wantSweep, err := RunSweepFromSource(SweepSchemeSource{Preset: "scheme-a"}, SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  50000,
	})
	if err != nil {
		t.Fatal(err)
	}
	gotSweep, err := RunSweepFromSourceWithPorts(SweepSchemeSource{Preset: "scheme-a"}, SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  50000,
	}, ports)
	if err != nil {
		t.Fatal(err)
	}
	assertSweepReportEqual(t, wantSweep, gotSweep)

	if _, err := RunSweepFromSourceWithPorts(SweepSchemeSource{Preset: "scheme-a"}, SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  50000,
	}, Ports{}); err == nil {
		t.Fatal("空端口应拒绝")
	}

	wantGrid, err := RunSweepGridFromSource(SweepSchemeSource{Preset: "scheme-a"}, SweepGridParams{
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
		t.Fatal(err)
	}
	gotGrid, err := RunSweepGridFromSourceWithPorts(SweepSchemeSource{Preset: "scheme-a"}, SweepGridParams{
		XParam: SweepParamAltitudeM,
		XMin:   500000,
		XMax:   600000,
		XSteps: 2,
		YParam: SweepParamLTANHours,
		YMin:   10,
		YMax:   11,
		YSteps: 2,
	}, ports)
	if err != nil {
		t.Fatal(err)
	}
	assertSweepGridReportEqual(t, wantGrid, gotGrid)

	if _, err := RunSweepGridFromSourceWithPorts(SweepSchemeSource{Preset: "scheme-a"}, SweepGridParams{
		XParam: SweepParamAltitudeM,
		XMin:   500000,
		XMax:   600000,
		XSteps: 2,
		YParam: SweepParamLTANHours,
		YMin:   10,
		YMax:   11,
		YSteps: 2,
	}, Ports{}); err == nil {
		t.Fatal("空端口应拒绝网格")
	}
}

func TestRunSweepFromSourceConcurrentStayByteIdentical(t *testing.T) {
	want, err := RunSweepFromSource(SweepSchemeSource{Preset: "scheme-a"}, SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  50000,
	})
	if err != nil {
		t.Fatal(err)
	}
	wantMD, err := FormatSweepReport(want, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	errCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			report, err := RunSweepFromSource(SweepSchemeSource{Preset: "scheme-a"}, SweepParams{
				Param: SweepParamAltitudeM,
				From:  500000,
				To:    600000,
				Step:  50000,
			})
			if err != nil {
				errCh <- err.Error()
				return
			}
			md, err := FormatSweepReport(report, ReportFormatMarkdown)
			if err != nil {
				errCh <- err.Error()
				return
			}
			if md != wantMD {
				errCh <- "并发预设扫频与基线不一致"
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

func assertSweepReportEqual(t *testing.T, want, got SweepReport) {
	t.Helper()
	wantJSON, err := FormatSweepReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatSweepReportJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("扫频 JSON 不一致")
	}
	wantMD, err := FormatSweepReport(want, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	gotMD, err := FormatSweepReport(got, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if wantMD != gotMD {
		t.Fatal("扫频 Markdown 不一致")
	}
	wantCSV, err := FormatSweepReportCSV(want)
	if err != nil {
		t.Fatal(err)
	}
	gotCSV, err := FormatSweepReportCSV(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantCSV != gotCSV {
		t.Fatal("扫频 CSV 不一致")
	}
}

func assertSweepGridReportEqual(t *testing.T, want, got SweepGridReport) {
	t.Helper()
	wantJSON, err := FormatSweepGridReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatSweepGridReportJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("网格 JSON 不一致")
	}
	wantMD := FormatSweepGridReportMarkdown(want)
	gotMD := FormatSweepGridReportMarkdown(got)
	if wantMD != gotMD {
		t.Fatal("网格 Markdown 不一致")
	}
	wantCSV, err := FormatSweepGridReportCSV(want)
	if err != nil {
		t.Fatal(err)
	}
	gotCSV, err := FormatSweepGridReportCSV(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantCSV != gotCSV {
		t.Fatal("网格 CSV 不一致")
	}
}

func assertSweepHonesty(t *testing.T, report SweepReport) {
	t.Helper()
	if report.OutputMarking != "simulated" || report.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %s / %s", report.OutputMarking, report.ScientificStatus)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段门 = %s / %s", report.Honesty.SatReq007, report.Honesty.StageF)
	}
	md, err := FormatSweepReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"simulated", "unverified", "SAT-REQ-007: not_satisfied", "Stage F: not_met"} {
		if !strings.Contains(md, want) {
			t.Fatalf("扫频 markdown 缺少 %q\n%s", want, md)
		}
	}
}

func assertSweepGridHonesty(t *testing.T, report SweepGridReport) {
	t.Helper()
	if report.OutputMarking != "simulated" || report.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %s / %s", report.OutputMarking, report.ScientificStatus)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段门 = %s / %s", report.Honesty.SatReq007, report.Honesty.StageF)
	}
}
