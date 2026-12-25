package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

const fuzzSchemePresetNameLimit = 64

func FuzzDiffSchemeSourcesPresets(f *testing.F) {
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, ReportFormatMarkdown)
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeA, ReportFormatJSON)
	f.Add(schemes.PresetScheme6UDD, schemes.PresetScheme6UAM, "")
	f.Add(schemes.PresetSchemeA, schemes.PresetScheme6UDD, "xml")
	f.Add("scheme-unknown", schemes.PresetSchemeA, ReportFormatMarkdown)
	f.Add("", schemes.PresetSchemeB, ReportFormatJSON)
	f.Add("  scheme-a  ", "scheme-6u-dd", ReportFormatMarkdown)
	f.Add(schemes.PresetSchemeB, "SCHEME-A", "csv")
	f.Add("preset:scheme-a", schemes.PresetSchemeA, ReportFormatJSON)
	f.Fuzz(func(t *testing.T, basePreset, headPreset, format string) {
		if len(basePreset) > fuzzSchemePresetNameLimit || len(headPreset) > fuzzSchemePresetNameLimit || len(format) > fuzzReportFormatLimit {
			return
		}
		report, err := DiffSchemeSources(
			SchemeDiffSource{Preset: basePreset},
			SchemeDiffSource{Preset: headPreset},
		)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("预设对比失败时应返回可读错误")
			}
			return
		}
		assertSchemeDiffFuzzSuccess(t, report)
		assertSchemeDiffPresetPath(t, report.Base.Path, basePreset)
		assertSchemeDiffPresetPath(t, report.Head.Path, headPreset)
		assertSchemeDiffFormatNoPanic(t, report, format)
	})
}

func assertSchemeDiffPresetPath(t *testing.T, path, preset string) {
	t.Helper()
	id, err := ResolveShowSchemePreset(preset)
	if err != nil {
		t.Fatalf("成功对比后预设应可解析: %q: %v", preset, err)
	}
	want := SchemeDiffPresetPath(id)
	if path != want {
		t.Fatalf("预设路径标签 = %s, want %s", path, want)
	}
}
