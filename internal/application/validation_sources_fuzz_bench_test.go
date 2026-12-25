package application

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

func FuzzFormatValidationRecordFromSourcesPresets(f *testing.F) {
	f.Add(schemes.PresetSchemeB, "", "")
	f.Add(schemes.PresetScheme6UDD, "", "")
	f.Add(schemes.PresetScheme6UAM, "", "")
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, "")
	f.Add(schemes.PresetSchemeA, schemes.PresetScheme6UDD, "")
	f.Add(schemes.PresetScheme6UDD, schemes.PresetScheme6UAM, "")
	f.Add(schemes.PresetSchemeA, schemes.PresetScheme6UAM, "")
	f.Add(schemes.PresetSchemeB, schemes.PresetScheme6UDD, "")
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, schemes.PresetScheme6UDD)
	f.Add(schemes.PresetSchemeA, schemes.PresetScheme6UDD, schemes.PresetScheme6UAM)
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, schemes.PresetScheme6UAM)
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeA, "")
	f.Add("", schemes.PresetSchemeB, "")
	f.Add(schemes.PresetSchemeA, "", "")
	f.Add("  scheme-a  ", "scheme-6u-dd", "")
	f.Add("SCHEME-A", schemes.PresetSchemeB, "")
	f.Add(" scheme-6u-dd ", " Scheme-6U-AM", "")
	f.Add("scheme-unknown", schemes.PresetSchemeA, "")
	f.Add("scheme-A", "a", "")
	f.Add("preset:scheme-a", schemes.PresetSchemeB, "")
	f.Add("scheme-a\x00", schemes.PresetSchemeB, "")
	f.Add("../configs/schemes/scheme-a.json", schemes.PresetSchemeB, "")
	f.Add("scheme-a/../scheme-b", "configs/schemes/scheme-a.json", "")
	f.Add(`..\scheme-a`, schemes.PresetSchemeB, "")
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, "scheme-unknown")
	f.Add(strings.Repeat("x", fuzzSchemePresetNameLimit), schemes.PresetSchemeB, "")
	f.Fuzz(func(t *testing.T, first, second, extra string) {
		if len(first) > fuzzSchemePresetNameLimit || len(second) > fuzzSchemePresetNameLimit || len(extra) > fuzzSchemePresetNameLimit {
			return
		}
		assertFormatValidationRecordFromSourcesEmptyFuzz(t)
		assertFormatValidationRecordFromSourcesPresetFuzz(t, first)
		assertFormatValidationRecordFromSourcesPresetFuzz(t, first, second)
		if extra != "" {
			assertFormatValidationRecordFromSourcesPresetFuzz(t, first, second, extra)
		}
	})
}

func assertFormatValidationRecordFromSourcesEmptyFuzz(t *testing.T) {
	t.Helper()
	text, err := FormatValidationRecordFromSources(nil)
	if err == nil {
		t.Fatal("空清单应拒绝")
	}
	assertChineseReadableError(t, err)
	if text != "" {
		t.Fatalf("空清单失败后仍返回台账: %q", text)
	}
}

func assertFormatValidationRecordFromSourcesPresetFuzz(t *testing.T, presets ...string) {
	t.Helper()
	if len(presets) == 0 {
		t.Fatal("验证台账来源数至少一份")
	}
	sources := make([]SchemeSource, 0, len(presets))
	for _, preset := range presets {
		sources = append(sources, SchemeSource{Preset: preset})
	}
	text, err := FormatValidationRecordFromSources(sources)
	if err != nil {
		assertChineseReadableError(t, err)
		if text != "" {
			t.Fatalf("非法或重复的预设 %q 失败后仍返回台账: %q", presets, text)
		}
		assertValidationRecordFromSourcesFailureReason(t, presets, err)
		assertFormatValidationRecordFromSourcesExclusiveIfPresent(t, presets)
		return
	}
	for _, preset := range presets {
		assertLegalPresetResolved(t, preset)
	}
	ids := make([]string, 0, len(presets))
	seen := map[string]struct{}{}
	for _, preset := range presets {
		id, resolveErr := ResolveShowSchemePreset(preset)
		if resolveErr != nil {
			t.Fatalf("成功路径上的预设应可解析: %q: %v", preset, resolveErr)
		}
		if _, ok := seen[id]; ok {
			t.Fatalf("同一份验证清单里重复方案 %q 不应成功", id)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	assertValidationRecordHonesty(t, text)
	if strings.TrimSpace(text) == "" {
		t.Fatal("合法预设验证台账不应为空")
	}
	if !strings.Contains(text, "scheme_count: ") {
		t.Fatalf("验证台账缺少 scheme_count\n%s", text)
	}
	for _, id := range ids {
		if !strings.Contains(text, "scheme_id: "+id) {
			t.Fatalf("验证台账缺少 scheme_id %s\n%s", id, text)
		}
	}
	again, againErr := FormatValidationRecordFromSources(sources)
	if againErr != nil {
		t.Fatalf("合法预设二次验证台账不应失败: %v", againErr)
	}
	if again != text {
		t.Fatalf("合法预设 %q 验证台账应确定性一致", presets)
	}
	assertFormatValidationRecordFromSourcesExclusiveIfPresent(t, presets)
}

func assertFormatValidationRecordFromSourcesExclusiveIfPresent(t *testing.T, presets []string) {
	t.Helper()
	for i, preset := range presets {
		if strings.TrimSpace(preset) != "" {
			assertFormatValidationRecordFromSourcesExclusiveFuzz(t, presets, i)
			return
		}
	}
}

func assertFormatValidationRecordFromSourcesExclusiveFuzz(t *testing.T, presets []string, exclusiveIndex int) {
	t.Helper()
	sources := make([]SchemeSource, 0, len(presets))
	for i, preset := range presets {
		src := SchemeSource{Preset: preset}
		if i == exclusiveIndex {
			src.Path = "../../configs/schemes/scheme-a.json"
		}
		sources = append(sources, src)
	}
	text, err := FormatValidationRecordFromSources(sources)
	if err == nil {
		t.Fatalf("路径与预设同时传入应拒绝: presets=%q", presets)
	}
	assertChineseReadableError(t, err)
	if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("路径与预设同时传入应返回二选一错误: %v", err)
	}
	if text != "" {
		t.Fatalf("路径与预设同时传入失败后仍返回台账: presets=%q text=%q", presets, text)
	}
}

func assertValidationRecordFromSourcesFailureReason(t *testing.T, presets []string, err error) {
	t.Helper()
	ids := make([]string, 0, len(presets))
	for _, preset := range presets {
		id, resolveErr := ResolveShowSchemePreset(preset)
		if resolveErr != nil {
			return
		}
		ids = append(ids, id)
	}
	seen := map[string]struct{}{}
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			if !strings.Contains(err.Error(), "scheme_id: 同一份验证清单里方案不能重复") {
				t.Fatalf("重复预设 %q 应保持 scheme_id: 同一份验证清单里方案不能重复: %v", presets, err)
			}
			return
		}
		seen[id] = struct{}{}
	}
	t.Fatalf("合法且互异的预设 %q 不应失败: %v", presets, err)
}

func BenchmarkFormatValidationRecordFromSources(b *testing.B) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		b.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		b.Fatal(err)
	}
	scheme6UDDPath, err := filepath.Abs("../../configs/schemes/scheme-6u-dd.json")
	if err != nil {
		b.Fatal(err)
	}
	scheme6UAMPath, err := filepath.Abs("../../configs/schemes/scheme-6u-am.json")
	if err != nil {
		b.Fatal(err)
	}
	benchCwd := b.TempDir()

	b.Run("preset_"+schemes.PresetSchemeA+"_"+schemes.PresetSchemeB+"_cross_dir", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := FormatValidationRecordFromSources([]SchemeSource{
				{Preset: schemes.PresetSchemeA},
				{Preset: schemes.PresetSchemeB},
			})
			if err != nil {
				b.Fatal(err)
			}
			assertValidationRecordHonestyBench(b, text)
			benchValidationRecordSink = text
		}
	})

	b.Run("preset_"+schemes.PresetSchemeA+"_"+schemes.PresetScheme6UDD+"_cross_dir", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := FormatValidationRecordFromSources([]SchemeSource{
				{Preset: schemes.PresetSchemeA},
				{Preset: schemes.PresetScheme6UDD},
			})
			if err != nil {
				b.Fatal(err)
			}
			assertValidationRecordHonestyBench(b, text)
			benchValidationRecordSink = text
		}
	})

	b.Run("preset_"+schemes.PresetScheme6UDD+"_"+schemes.PresetScheme6UAM+"_cross_dir", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := FormatValidationRecordFromSources([]SchemeSource{
				{Preset: schemes.PresetScheme6UDD},
				{Preset: schemes.PresetScheme6UAM},
			})
			if err != nil {
				b.Fatal(err)
			}
			assertValidationRecordHonestyBench(b, text)
			benchValidationRecordSink = text
		}
	})

	b.Run("path_scheme_a_scheme_b", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := FormatValidationRecordFromSources([]SchemeSource{
				{Path: schemeAPath},
				{Path: schemeBPath},
			})
			if err != nil {
				b.Fatal(err)
			}
			assertValidationRecordHonestyBench(b, text)
			benchValidationRecordSink = text
		}
	})

	b.Run("path_scheme_a_scheme_6u_dd", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := FormatValidationRecordFromSources([]SchemeSource{
				{Path: schemeAPath},
				{Path: scheme6UDDPath},
			})
			if err != nil {
				b.Fatal(err)
			}
			assertValidationRecordHonestyBench(b, text)
			benchValidationRecordSink = text
		}
	})

	b.Run("path_scheme_6u_dd_scheme_6u_am", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := FormatValidationRecordFromSources([]SchemeSource{
				{Path: scheme6UDDPath},
				{Path: scheme6UAMPath},
			})
			if err != nil {
				b.Fatal(err)
			}
			assertValidationRecordHonestyBench(b, text)
			benchValidationRecordSink = text
		}
	})
}

func assertValidationRecordHonestyBench(b *testing.B, text string) {
	b.Helper()
	if !strings.Contains(text, "output_marking: simulated") || !strings.Contains(text, "scientific_status: unverified") {
		b.Fatal("验证台账应保留 simulated / unverified")
	}
	if !strings.Contains(text, "sat_req_007: not_satisfied") || !strings.Contains(text, "stage_f_exit: not_met") {
		b.Fatal("验证台账应保留 sat_req_007: not_satisfied 与 stage_f_exit: not_met")
	}
	if !strings.Contains(text, "reference_measurement: missing") || !strings.Contains(text, "error: missing") || !strings.Contains(text, "uncertainty: missing") {
		b.Fatal("验证台账应保留 reference_measurement / error / uncertainty 为 missing")
	}
}
