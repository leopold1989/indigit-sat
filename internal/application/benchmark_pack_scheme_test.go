package application

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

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

func BenchmarkRunDoctorWithPack(b *testing.B) {
	root, err := filepath.Abs("../..")
	if err != nil {
		b.Fatal(err)
	}
	ports, err := DefaultPorts()
	if err != nil {
		b.Fatal(err)
	}
	pack := writeBenchTradePack(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report := RunDoctorWithPortsAndOptions(root, ports, DoctorOptions{PackDir: pack})
		if !report.OK || report.Total != 8 {
			b.Fatalf("带 PackDir 的 doctor 应 8/8 通过: %#v", report)
		}
		benchDoctorSink = report
	}
}

func BenchmarkVerifyTradePackText(b *testing.B) {
	benchmarkVerifyTradePack(b, false)
}

func BenchmarkVerifyTradePackJSON(b *testing.B) {
	benchmarkVerifyTradePack(b, true)
}

func benchmarkVerifyTradePack(b *testing.B, jsonFormat bool) {
	b.Helper()
	dir := writeBenchTradePack(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := VerifyTradePack(dir)
		if err != nil {
			b.Fatal(err)
		}
		if !report.OK || report.Failed != 0 {
			b.Fatalf("默认资料包核验应通过: %#v", report)
		}
		if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
			b.Fatal("核验报告丢掉了 SAT-REQ-007 或 Stage F 诚实边界")
		}
		if jsonFormat {
			body, formatErr := FormatTradePackVerifyJSON(report)
			if formatErr != nil {
				b.Fatal(formatErr)
			}
			benchJSONSink = string(body)
		} else {
			benchTextSink = FormatTradePackVerifyText(report)
		}
		benchTradePackVerifySink = *report
	}
}

func BenchmarkBuildTradePackSummary(b *testing.B) {
	dir := writeBenchTradePack(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		summary, err := BuildTradePackSummary(dir)
		if err != nil {
			b.Fatal(err)
		}
		if summary.ArtifactCount != 13 {
			b.Fatalf("默认资料包产物数 = %d，期望 13", summary.ArtifactCount)
		}
		benchTradePackSummarySink = summary
	}
}

func BenchmarkBuildPresetCatalog(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := BuildPresetCatalog()
		if err != nil {
			b.Fatal(err)
		}
		if report.Count != 4 {
			b.Fatalf("预设数量 = %d，期望 4", report.Count)
		}
		for _, format := range []string{ReportFormatText, ReportFormatMarkdown, ReportFormatJSON} {
			text, formatErr := FormatPresetCatalogReport(report, format)
			if formatErr != nil {
				b.Fatal(formatErr)
			}
			switch format {
			case ReportFormatJSON:
				benchJSONSink = text
			case ReportFormatMarkdown:
				benchMarkdownSink = text
			default:
				benchTextSink = text
			}
		}
		benchPresetCatalogSink = report
	}
}

func BenchmarkBuildTradePackWithSchemeDocs(b *testing.B) {
	root, err := filepath.Abs("../..")
	if err != nil {
		b.Fatal(err)
	}
	specPath := filepath.Join(b.TempDir(), "pack.json")
	raw := `{
  "title": "方案卡与差异资料包",
  "compare": {
    "a": "configs/schemes/scheme-a.json",
    "b": "configs/schemes/scheme-b.json"
  },
  "batch_compare": [
    "configs/schemes/scheme-a.json",
    "configs/schemes/scheme-b.json",
    "configs/schemes/scheme-6u-dd.json",
    "configs/schemes/scheme-6u-am.json"
  ],
  "sweeps": [
    {
      "id": "altitude",
      "scheme": "configs/schemes/scheme-a.json",
      "param": "altitude_m",
      "from": 450000,
      "to": 650000,
      "step": 25000
    },
    {
      "id": "ltan",
      "scheme": "configs/schemes/scheme-a.json",
      "param": "ltan_hours",
      "from": 6,
      "to": 12,
      "step": 1
    }
  ],
  "scheme_summaries": [
    {
      "id": "scheme-a",
      "scheme": "configs/schemes/scheme-a.json"
    }
  ],
  "scheme_diffs": [
    {
      "id": "a-vs-b",
      "base": "configs/schemes/scheme-a.json",
      "head": "configs/schemes/scheme-b.json"
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pack, err := BuildTradePack(specPath, root)
		if err != nil {
			b.Fatal(err)
		}
		if len(pack.Files) != 17 {
			b.Fatalf("含方案卡与差异的资料包产物数 = %d，期望 17", len(pack.Files))
		}
		benchTradePackSink = pack
	}
}

func writeBenchTradePack(b *testing.B) string {
	b.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		b.Fatal(err)
	}
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	dir := filepath.Join(b.TempDir(), "pack")
	if _, err := RunTradePack(specPath, "", dir); err != nil {
		b.Fatal(err)
	}
	return dir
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

func BenchmarkDiffSchemeSourcesPresetsMarkdown(b *testing.B) {
	benchmarkDiffSchemeSourcesPresets(b, ReportFormatMarkdown)
}

func BenchmarkDiffSchemeSourcesPresetsJSON(b *testing.B) {
	benchmarkDiffSchemeSourcesPresets(b, ReportFormatJSON)
}

func benchmarkDiffSchemeSourcesPresets(b *testing.B, format string) {
	b.Helper()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := DiffSchemeSources(
			SchemeDiffSource{Preset: schemes.PresetSchemeA},
			SchemeDiffSource{Preset: schemes.PresetScheme6UDD},
		)
		if err != nil {
			b.Fatal(err)
		}
		text, err := FormatSchemeDiffReport(report, format)
		if err != nil {
			b.Fatal(err)
		}
		benchSchemeDiffSink = report
		if format == ReportFormatJSON {
			benchJSONSink = text
		} else {
			benchMarkdownSink = text
		}
	}
}

func BenchmarkValidateSchemePreset(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := ValidateSchemePreset(schemes.PresetSchemeA)
		if err != nil {
			b.Fatal(err)
		}
		if !report.OK {
			b.Fatalf("预设应通过: %#v", report)
		}
		if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
			b.Fatal("校验报告丢掉了 SAT-REQ-007 或 Stage F 诚实边界")
		}
		text := FormatSchemeValidationText(report)
		if text == "" {
			b.Fatal("文本输出为空")
		}
		benchValidatePresetSink = *report
	}
}

func BenchmarkDiagnoseSchemePreset(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		diag, err := DiagnoseSchemePreset(schemes.PresetSchemeA)
		if err != nil {
			b.Fatal(err)
		}
		if !diag.Valid || diag.SatReq007 != SatReq007NotSatisfied || diag.StageF != StageFNotMet {
			b.Fatalf("诊断应有效且保留诚实边界: %#v", diag)
		}
		body, formatErr := FormatSchemeValidationDiagnosticJSON(diag)
		if formatErr != nil {
			b.Fatal(formatErr)
		}
		if len(body) == 0 {
			b.Fatal("诊断 JSON 为空")
		}
		benchDiagnosePresetSink = diag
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
