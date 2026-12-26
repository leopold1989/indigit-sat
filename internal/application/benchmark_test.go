package application

import (
	"path/filepath"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

// 包级汇点防止编译器把基准结果当死代码删掉。
var (
	benchRunSink               Result
	benchCompareSink           Comparison
	benchSweepSink             SweepReport
	benchSweepGridSink         SweepGridReport
	benchBatchCompareSink      BatchCompareReport
	benchCSVSink               string
	benchJSONSink              string
	benchMarkdownSink          string
	benchTextSink              string
	benchTradePackSink         TradePack
	benchInitTradePackSink     *InitTradePackResult
	benchTradePackSummarySink  TradePackSummary
	benchPresetCatalogSink     PresetCatalogReport
	benchPackPresetCatalogSink PackPresetCatalogReport
	benchSchemeDiffSink        SchemeDiffReport
	benchSchemeSummarySink     SchemeSummaryReport
	benchDoctorSink            DoctorReport
	benchCompareReportSink     CompareReport
	benchTradePackVerifySink   TradePackVerifyReport
	benchSweepFromPresetSink   SweepReport
	benchBatchPresetSink       BatchCompareReport
	benchValidatePresetSink    SchemeValidationReport
	benchDiagnosePresetSink    SchemeValidationDiagnostic
	benchExportGLTFSink        ExportGLTFResult
	benchLaunchConstraintSink  string
	benchReferenceEclipseSink  string
	benchImagingAccessSink     []byte
	benchCoverageSink          string
	benchISLSink               string
	benchValidationRecordSink  string
)

func BenchmarkRun(b *testing.B) {
	scheme, hash := loadBenchScheme(b, "../../configs/schemes/scheme-a.json")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := Run(scheme, hash)
		if err != nil {
			b.Fatal(err)
		}
		benchRunSink = result
	}
}

func BenchmarkBuildCompareReportJSON(b *testing.B) {
	benchmarkBuildCompareReport(b, ReportFormatJSON)
}

func BenchmarkBuildCompareReportMarkdown(b *testing.B) {
	benchmarkBuildCompareReport(b, ReportFormatMarkdown)
}

func benchmarkBuildCompareReport(b *testing.B, format string) {
	b.Helper()
	schemeA, hashA := loadBenchScheme(b, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := loadBenchScheme(b, "../../configs/schemes/scheme-b.json")
	ports, err := DefaultPorts()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := BuildCompareReportWithPorts(schemeA, hashA, schemeB, hashB, ports)
		if err != nil {
			b.Fatal(err)
		}
		text, err := FormatCompareReport(report, format)
		if err != nil {
			b.Fatal(err)
		}
		if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
			b.Fatal("对照报告丢掉了 SAT-REQ-007 或 Stage F 诚实边界")
		}
		benchCompareReportSink = report
		if format == ReportFormatJSON {
			benchJSONSink = text
		} else {
			benchMarkdownSink = text
		}
	}
}

func BenchmarkCompareReportSourcesPresets(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := CompareReportSources(
			CompareReportSource{Preset: schemes.PresetSchemeA},
			CompareReportSource{Preset: schemes.PresetSchemeB},
		)
		if err != nil {
			b.Fatal(err)
		}
		if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
			b.Fatal("对照报告丢掉了 SAT-REQ-007 或 Stage F 诚实边界")
		}
		benchCompareReportSink = report
	}
}

func BenchmarkRunSweepFromPreset(b *testing.B) {
	params := SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  25000,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := RunSweepFromSource(SweepSchemeSource{Preset: schemes.PresetSchemeA}, params)
		if err != nil {
			b.Fatal(err)
		}
		if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
			b.Fatal("扫频报告丢掉了 SAT-REQ-007 或 Stage F 诚实边界")
		}
		benchSweepFromPresetSink = report
	}
}

func BenchmarkRunFromSourcePreset(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := RunFromSource(SchemeSource{Preset: schemes.PresetSchemeA})
		if err != nil {
			b.Fatal(err)
		}
		if result.SchemeID != schemes.PresetSchemeA {
			b.Fatalf("scheme_id = %s", result.SchemeID)
		}
		if result.OutputMarking != "simulated" || result.ScientificStatus != "unverified" {
			b.Fatalf("诚实标记 = %s / %s", result.OutputMarking, result.ScientificStatus)
		}
		benchRunSink = result
	}
}

func BenchmarkApplyCaseFromSourcePreset(b *testing.B) {
	combos := []struct {
		preset string
		caseID string
	}{
		{schemes.PresetSchemeA, CaseHottest},
		{schemes.PresetSchemeA, CaseColdest},
		{schemes.PresetSchemeB, CaseUnpowered},
	}
	for _, combo := range combos {
		b.Run(combo.preset+"_"+combo.caseID, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				cmp, err := ApplyCaseFromSource(SchemeSource{Preset: combo.preset}, combo.caseID)
				if err != nil {
					b.Fatal(err)
				}
				if cmp.Class != ClassNamedCase {
					b.Fatalf("difference_class = %s", cmp.Class)
				}
				if cmp.A.OutputMarking != "simulated" || cmp.A.ScientificStatus != "unverified" {
					b.Fatalf("诚实标记 = %s / %s", cmp.A.OutputMarking, cmp.A.ScientificStatus)
				}
				benchCompareSink = cmp
			}
		})
	}
}

func BenchmarkExportGLTFFromSourcePreset(b *testing.B) {
	presets := []string{
		schemes.PresetSchemeA,
		schemes.PresetSchemeB,
		schemes.PresetScheme6UDD,
		schemes.PresetScheme6UAM,
	}
	for _, preset := range presets {
		b.Run(preset, func(b *testing.B) {
			dir := b.TempDir()
			out := filepath.Join(dir, preset+".gltf")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				result, err := ExportGLTFFromSource(SchemeSource{Preset: preset}, out)
				if err != nil {
					b.Fatal(err)
				}
				if result.SchemeID != preset {
					b.Fatalf("scheme_id = %s", result.SchemeID)
				}
				if result.OutputMarking != "simulated" || result.ScientificStatus != "unverified" {
					b.Fatalf("诚实标记 = %s / %s", result.OutputMarking, result.ScientificStatus)
				}
				benchExportGLTFSink = result
			}
		})
	}
}

func BenchmarkCompare(b *testing.B) {
	schemeA, hashA := loadBenchScheme(b, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := loadBenchScheme(b, "../../configs/schemes/scheme-b.json")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resultA, err := Run(schemeA, hashA)
		if err != nil {
			b.Fatal(err)
		}
		resultB, err := Run(schemeB, hashB)
		if err != nil {
			b.Fatal(err)
		}
		cmp, err := Compare(schemeA, resultA, schemeB, resultB)
		if err != nil {
			b.Fatal(err)
		}
		benchCompareSink = cmp
	}
}

func BenchmarkRunSweepGrid(b *testing.B) {
	scheme, hash := loadBenchScheme(b, "../../configs/schemes/scheme-a.json")
	params := SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         600000,
		XSteps:       5,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         12,
		YSteps:       5,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := RunSweepGrid(params)
		if err != nil {
			b.Fatal(err)
		}
		if report.PointCount != 25 {
			b.Fatalf("网格点数 = %d，期望 25", report.PointCount)
		}
		benchSweepGridSink = report
	}
}

func BenchmarkRunSweep(b *testing.B) {
	scheme, hash := loadBenchScheme(b, "../../configs/schemes/scheme-a.json")
	params := SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamAltitudeM,
		From:         500000,
		To:           600000,
		Step:         25000,
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := RunSweep(params)
		if err != nil {
			b.Fatal(err)
		}
		benchSweepSink = report
	}
}

func BenchmarkRunSweepAltitude21(b *testing.B) {
	benchmarkRunSweepFormats(b, SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  5000,
	})
}

func BenchmarkRunSweepLTAN21(b *testing.B) {
	benchmarkRunSweepFormats(b, SweepParams{
		Param: SweepParamLTANHours,
		From:  6,
		To:    12,
		Step:  0.3,
	})
}

func BenchmarkFormatSweepAltitude21(b *testing.B) {
	benchmarkFormatSweep(b, SweepParams{
		Param: SweepParamAltitudeM,
		From:  500000,
		To:    600000,
		Step:  5000,
	})
}

func BenchmarkFormatSweepLTAN21(b *testing.B) {
	benchmarkFormatSweep(b, SweepParams{
		Param: SweepParamLTANHours,
		From:  6,
		To:    12,
		Step:  0.3,
	})
}

func BenchmarkBatchCompareSourcesPresets(b *testing.B) {
	sources := []BatchCompareSource{
		{Preset: schemes.PresetSchemeA},
		{Preset: schemes.PresetSchemeB},
		{Preset: schemes.PresetScheme6UDD},
		{Preset: schemes.PresetScheme6UAM},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := BatchCompareSources(sources)
		if err != nil {
			b.Fatal(err)
		}
		if report.SchemeCount != 4 {
			b.Fatalf("方案数 = %d，期望 4", report.SchemeCount)
		}
		if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
			b.Fatal("权衡报告丢掉了 SAT-REQ-007 或 Stage F 诚实边界")
		}
		benchBatchPresetSink = report
	}
}

func BenchmarkRunBatchCompare(b *testing.B) {
	inputs := loadBenchBatchInputs(b,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
		"../../configs/schemes/scheme-6u-dd.json",
		"../../configs/schemes/scheme-6u-am.json",
	)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := RunBatchCompare(inputs)
		if err != nil {
			b.Fatal(err)
		}
		benchBatchCompareSink = report
	}
}

func BenchmarkFormatBatchCompareCSV(b *testing.B) {
	inputs := loadBenchBatchInputs(b,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
		"../../configs/schemes/scheme-6u-dd.json",
		"../../configs/schemes/scheme-6u-am.json",
	)
	report, err := RunBatchCompare(inputs)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		text, err := FormatBatchCompareReportCSV(report)
		if err != nil {
			b.Fatal(err)
		}
		benchCSVSink = text
	}
}

func benchmarkRunSweepFormats(b *testing.B, params SweepParams) {
	b.Helper()
	scheme, hash := loadBenchScheme(b, "../../configs/schemes/scheme-a.json")
	params.Scheme = scheme
	params.SourceSHA256 = hash
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := RunSweep(params)
		if err != nil {
			b.Fatal(err)
		}
		if report.PointCount != 21 {
			b.Fatalf("采样点数 = %d，期望 21", report.PointCount)
		}
		formatSweepAll(b, report)
		benchSweepSink = report
	}
}

func benchmarkFormatSweep(b *testing.B, params SweepParams) {
	b.Helper()
	scheme, hash := loadBenchScheme(b, "../../configs/schemes/scheme-a.json")
	params.Scheme = scheme
	params.SourceSHA256 = hash
	report, err := RunSweep(params)
	if err != nil {
		b.Fatal(err)
	}
	if report.PointCount != 21 {
		b.Fatalf("采样点数 = %d，期望 21", report.PointCount)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		formatSweepAll(b, report)
	}
}

func formatSweepAll(b *testing.B, report SweepReport) {
	b.Helper()
	md, err := FormatSweepReport(report, ReportFormatMarkdown)
	if err != nil {
		b.Fatal(err)
	}
	js, err := FormatSweepReport(report, ReportFormatJSON)
	if err != nil {
		b.Fatal(err)
	}
	csvText, err := FormatSweepReport(report, ReportFormatCSV)
	if err != nil {
		b.Fatal(err)
	}
	benchMarkdownSink = md
	benchJSONSink = js
	benchCSVSink = csvText
}

func loadBenchScheme(b *testing.B, path string) (core.Scheme, string) {
	b.Helper()
	scheme, hash, err := schemejson.Load(path)
	if err != nil {
		b.Fatal(err)
	}
	return scheme, hash
}

func loadBenchBatchInputs(b *testing.B, paths ...string) []BatchSchemeInput {
	b.Helper()
	out := make([]BatchSchemeInput, 0, len(paths))
	for _, path := range paths {
		scheme, hash := loadBenchScheme(b, path)
		out = append(out, BatchSchemeInput{Scheme: scheme, SourceSHA256: hash, Label: scheme.ID})
	}
	return out
}
