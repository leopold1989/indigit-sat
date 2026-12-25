package application

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

// 包级汇点防止编译器把基准结果当死代码删掉。
var (
	benchRunSink           Result
	benchCompareSink       Comparison
	benchSweepSink         SweepReport
	benchSweepGridSink     SweepGridReport
	benchBatchCompareSink  BatchCompareReport
	benchCSVSink           string
	benchJSONSink          string
	benchMarkdownSink      string
	benchTradePackSink     TradePack
	benchSchemeDiffSink    SchemeDiffReport
	benchSchemeSummarySink SchemeSummaryReport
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

func BenchmarkBuildTradePack(b *testing.B) {
	specPath := "../../configs/packs/default-sso-trade-pack.json"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pack, err := BuildTradePack(specPath, "")
		if err != nil {
			b.Fatal(err)
		}
		benchTradePackSink = pack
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

func BenchmarkDiffSchemes(b *testing.B) {
	dir := b.TempDir()
	basePath := filepath.Join(dir, "scheme-a.json")
	headPath := filepath.Join(dir, "scheme-b.json")
	writeBenchPreset(b, basePath, schemes.PresetSchemeA)
	writeBenchPreset(b, headPath, schemes.PresetSchemeB)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := DiffSchemes(basePath, headPath)
		if err != nil {
			b.Fatal(err)
		}
		md, err := FormatSchemeDiffReport(report, ReportFormatMarkdown)
		if err != nil {
			b.Fatal(err)
		}
		js, err := FormatSchemeDiffReport(report, ReportFormatJSON)
		if err != nil {
			b.Fatal(err)
		}
		benchSchemeDiffSink = report
		benchMarkdownSink = md
		benchJSONSink = js
	}
}

func BenchmarkBuildSchemeSummary(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := BuildSchemeSummaryFromPreset(schemes.PresetSchemeA)
		if err != nil {
			b.Fatal(err)
		}
		md, err := FormatSchemeSummaryReport(report, ReportFormatMarkdown)
		if err != nil {
			b.Fatal(err)
		}
		js, err := FormatSchemeSummaryReport(report, ReportFormatJSON)
		if err != nil {
			b.Fatal(err)
		}
		benchSchemeSummarySink = report
		benchMarkdownSink = md
		benchJSONSink = js
	}
}

func writeBenchPreset(b *testing.B, path, id string) {
	b.Helper()
	raw, err := schemes.PresetBytes(id)
	if err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		b.Fatal(err)
	}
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
