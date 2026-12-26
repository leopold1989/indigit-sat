package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

func FuzzReferenceEclipseFromSourcePresets(f *testing.F) {
	fixture, err := os.ReadFile("../../configs/reference/orekit-eclipse-umbra.json")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(schemes.PresetSchemeA)
	f.Add(schemes.PresetSchemeB)
	f.Add(schemes.PresetScheme6UDD)
	f.Add(schemes.PresetScheme6UAM)
	f.Add(schemes.PresetScheme3UDD)
	f.Add(schemes.PresetScheme3UAM)
	f.Add("")
	f.Add("  scheme-a  ")
	f.Add("SCHEME-A")
	f.Add(" scheme-6u-dd ")
	f.Add(" Scheme-6U-AM")
	f.Add("scheme-unknown")
	f.Add("scheme-A")
	f.Add("a")
	f.Add("preset:scheme-a")
	f.Add("scheme-a\x00")
	f.Add("../configs/schemes/scheme-a.json")
	f.Add("scheme-a/../scheme-b")
	f.Add(`..\scheme-a`)
	f.Add(strings.Repeat("x", fuzzSchemePresetNameLimit))
	f.Fuzz(func(t *testing.T, preset string) {
		if len(preset) > fuzzSchemePresetNameLimit {
			return
		}
		assertReferenceEclipseFromSourcePresetFuzz(t, preset, fixture)
	})
}

func assertReferenceEclipseFromSourcePresetFuzz(t *testing.T, preset string, fixture []byte) {
	t.Helper()
	text, err := ReferenceEclipseFromSource(SchemeSource{Preset: preset}, fixture)
	if err != nil {
		assertChineseReadableError(t, err)
		if text != "" {
			t.Fatalf("非法或未记录轨道的预设 %q 失败后仍返回文本: %q", preset, text)
		}
		if id, resolveErr := ResolveShowSchemePreset(preset); resolveErr == nil {
			if id == schemes.PresetSchemeA || id == schemes.PresetSchemeB {
				t.Fatalf("合法方案 A/B 预设 %q 不应失败: %v", preset, err)
			}
			if !strings.Contains(err.Error(), "这份参考夹具没有这一条轨道的记录") {
				t.Fatalf("非 A/B 预设 %q 应因参考夹具没有该轨道而拒绝: %v", preset, err)
			}
		}
		return
	}
	assertLegalPresetResolved(t, preset)
	id, resolveErr := ResolveShowSchemePreset(preset)
	if resolveErr != nil {
		t.Fatalf("成功路径上的预设应可解析: %q: %v", preset, resolveErr)
	}
	if id != schemes.PresetSchemeA && id != schemes.PresetSchemeB {
		t.Fatalf("参考夹具仅有 A/B 轨道，%q 不应成功", preset)
	}
	assertReferenceEclipseHonesty(t, text)
	if strings.TrimSpace(text) == "" {
		t.Fatal("合法预设地影参考文本不应为空")
	}
	again, againErr := ReferenceEclipseFromSource(SchemeSource{Preset: preset}, fixture)
	if againErr != nil {
		t.Fatalf("合法预设二次地影参考不应失败: %v", againErr)
	}
	if again != text {
		t.Fatalf("合法预设 %q 地影参考文本应确定性一致", preset)
	}
}

func BenchmarkReferenceEclipseFromSource(b *testing.B) {
	fixturePath, err := filepath.Abs("../../configs/reference/orekit-eclipse-umbra.json")
	if err != nil {
		b.Fatal(err)
	}
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		b.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		b.Fatal(err)
	}
	fixture, err := os.ReadFile(fixturePath)
	if err != nil {
		b.Fatal(err)
	}
	benchCwd := b.TempDir()

	b.Run("preset_"+schemes.PresetSchemeA+"_cross_dir", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := ReferenceEclipseFromSource(SchemeSource{Preset: schemes.PresetSchemeA}, fixture)
			if err != nil {
				b.Fatal(err)
			}
			if !strings.Contains(text, "output_marking: simulated") || !strings.Contains(text, "scientific_status: unverified") {
				b.Fatal("跨目录方案 A 预设应保留 simulated / unverified")
			}
			if !strings.Contains(text, "published_eclipse_duration_s: 0.000000") {
				b.Fatal("跨目录方案 A 预设应写出已发表地影时长 0.000000 s")
			}
			benchReferenceEclipseSink = text
		}
	})

	b.Run("preset_"+schemes.PresetSchemeB+"_cross_dir", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := ReferenceEclipseFromSource(SchemeSource{Preset: schemes.PresetSchemeB}, fixture)
			if err != nil {
				b.Fatal(err)
			}
			if !strings.Contains(text, "output_marking: simulated") || !strings.Contains(text, "scientific_status: unverified") {
				b.Fatal("跨目录方案 B 预设应保留 simulated / unverified")
			}
			if !strings.Contains(text, "published_eclipse_duration_s: 2062.580341") {
				b.Fatal("跨目录方案 B 预设应写出已发表地影时长 2062.580341 s")
			}
			benchReferenceEclipseSink = text
		}
	})

	b.Run("path_scheme_a", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := ReferenceEclipseFromSource(SchemeSource{Path: schemeAPath}, fixture)
			if err != nil {
				b.Fatal(err)
			}
			if !strings.Contains(text, "reference_eclipse_duration_s: 0.000000") {
				b.Fatal("方案 A 绝对路径应写出参考地影时长 0.000000 s")
			}
			benchReferenceEclipseSink = text
		}
	})

	b.Run("path_scheme_b", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := ReferenceEclipseFromSource(SchemeSource{Path: schemeBPath}, fixture)
			if err != nil {
				b.Fatal(err)
			}
			if !strings.Contains(text, "reference_eclipse_duration_s: 2053.227009") {
				b.Fatal("方案 B 绝对路径应写出参考地影时长 2053.227009 s")
			}
			if !strings.Contains(text, "difference_reference_minus_published_s: -9.353332") {
				b.Fatal("方案 B 绝对路径应写出差值 -9.353332 s")
			}
			benchReferenceEclipseSink = text
		}
	})
}
