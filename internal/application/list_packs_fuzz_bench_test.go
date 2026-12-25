package application

import (
	"errors"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const fuzzPackPresetFieldLimit = 256

func FuzzFormatPackPresets(f *testing.F) {
	f.Add(ReportFormatText, "", 0, 0, false)
	f.Add("", "", 0, 0, false)
	f.Add(ReportFormatMarkdown, "", 0, 0, false)
	f.Add(ReportFormatMD, "", 0, 0, false)
	f.Add(ReportFormatJSON, "", 0, 0, false)
	f.Add("xml", "", 0, 0, false)
	f.Add("csv", "", 0, 0, false)
	f.Add("JSON", "", 0, 0, false)
	f.Add(" markdown ", "", 0, 0, false)
	f.Add(ReportFormatMarkdown, "扰动标题", 0, 0, false)
	f.Add(ReportFormatJSON, "sha256:fuzz", 1, 1, false)
	f.Add(ReportFormatText, "preset:scheme-a", 2, 2, false)
	f.Add(ReportFormatMarkdown, "含|竖线\n换行", 3, 3, false)
	f.Add(ReportFormatJSON, "", 4, -1, false)
	f.Add(ReportFormatText, "honesty", 5, 4, false)
	f.Add(ReportFormatMarkdown, "", 0, 0, true)
	f.Add(ReportFormatJSON, "空清单", 0, 99, true)
	f.Add(strings.Repeat("x", fuzzReportFormatLimit), strings.Repeat("y", 32), 7, 7, false)
	f.Fuzz(func(t *testing.T, format, field string, fieldIndex, intValue int, dropPacks bool) {
		if len(format) > fuzzReportFormatLimit || len(field) > fuzzPackPresetFieldLimit {
			return
		}
		base, err := ListPackPresets()
		if err != nil {
			t.Fatalf("内置资料包模板索引不应失败: %v", err)
		}
		report := perturbPackPresetCatalog(base, field, fieldIndex, intValue, dropPacks)
		text, formatErr := FormatPackPresets(report, format)
		if formatErr != nil {
			assertFormatPackPresetsFuzzError(t, format, text, formatErr)
			return
		}
		assertFormatPackPresetsFuzzSuccess(t, report, format, text)
	})
}

func perturbPackPresetCatalog(report PackPresetCatalogReport, field string, fieldIndex, intValue int, dropPacks bool) PackPresetCatalogReport {
	out := report
	if report.Packs != nil {
		out.Packs = append([]PackPresetEntry(nil), report.Packs...)
	}
	if dropPacks {
		out.Packs = nil
		out.Count = 0
	}
	if field == "" && fieldIndex == 0 && intValue == 0 && !dropPacks {
		return out
	}
	switch ((fieldIndex % 12) + 12) % 12 {
	case 0:
		out.Command = field
	case 1:
		out.HonestyNote = field
	case 2:
		out.OutputMarking = field
	case 3:
		out.ScientificStatus = field
	case 4:
		out.SatReq007 = field
	case 5:
		out.StageF = field
	case 6:
		out.Count = intValue
	case 7:
		if len(out.Packs) > 0 {
			out.Packs[0].ID = field
			out.Packs[0].Title = field
		}
	case 8:
		if len(out.Packs) > 0 {
			out.Packs[0].SourceSHA256 = field
			out.Packs[0].InitSpecSHA256 = field
		}
	case 9:
		if len(out.Packs) > 0 {
			out.Packs[0].CompareA = field
			out.Packs[0].CompareB = field
		}
	case 10:
		if len(out.Packs) > 0 {
			out.Packs[0].BatchCount = intValue
			out.Packs[0].SweepCount = intValue
			out.Packs[0].SweepGridCount = intValue
			out.Packs[0].SchemeSummaryCount = intValue
			out.Packs[0].SchemeDiffCount = intValue
		}
	default:
		if len(out.Packs) > 1 {
			out.Packs[1].Title = field
			out.Packs[1].BatchCount = intValue
		}
	}
	return out
}

func assertFormatPackPresetsFuzzError(t *testing.T, format, text string, err error) {
	t.Helper()
	if text != "" {
		t.Fatalf("格式失败时仍带回输出: format=%q text=%q", format, text)
	}
	if strings.TrimSpace(err.Error()) == "" {
		t.Fatal("非法格式应返回可读错误")
	}
	var inputErr *core.InputError
	if !errors.As(err, &inputErr) {
		t.Fatalf("非法格式错误类型 = %T, 期望 *core.InputError", err)
	}
	if inputErr.Path != "format" {
		t.Fatalf("InputError.Path = %q", inputErr.Path)
	}
	if !containsHan(err.Error()) {
		t.Fatalf("错误应含中文说明: %q", err.Error())
	}
}

func assertFormatPackPresetsFuzzSuccess(t *testing.T, report PackPresetCatalogReport, format, text string) {
	t.Helper()
	if strings.TrimSpace(text) == "" {
		t.Fatalf("成功格式化结果为空: format=%q", format)
	}
	if !strings.HasSuffix(text, "\n") {
		t.Fatalf("成功格式化缺少末尾换行: format=%q", format)
	}
	again, err := FormatPackPresets(report, format)
	if err != nil {
		t.Fatalf("二次格式化不应失败: %v", err)
	}
	if text != again {
		t.Fatal("重复格式化不是逐字节一致")
	}
}

func BenchmarkListPackPresets(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report, err := ListPackPresets()
		if err != nil {
			b.Fatal(err)
		}
		if report.Count != 2 {
			b.Fatalf("模板数量 = %d，期望 2", report.Count)
		}
		if report.SatReq007 != SatReq007NotSatisfied || report.StageF != StageFNotMet {
			b.Fatal("资料包模板索引丢掉了 SAT-REQ-007 或 Stage F 诚实边界")
		}
		benchPackPresetCatalogSink = report
	}
}

func BenchmarkFormatPackPresetsMarkdown(b *testing.B) {
	benchmarkFormatPackPresets(b, ReportFormatMarkdown)
}

func BenchmarkFormatPackPresetsJSON(b *testing.B) {
	benchmarkFormatPackPresets(b, ReportFormatJSON)
}

func benchmarkFormatPackPresets(b *testing.B, format string) {
	b.Helper()
	report, err := ListPackPresets()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		text, formatErr := FormatPackPresets(report, format)
		if formatErr != nil {
			b.Fatal(formatErr)
		}
		if text == "" {
			b.Fatal("格式化结果为空")
		}
		if format == ReportFormatJSON {
			benchJSONSink = text
		} else {
			benchMarkdownSink = text
		}
	}
}
