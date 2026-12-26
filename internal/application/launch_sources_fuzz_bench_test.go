package application

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

func FuzzLaunchConstraintFromSourcePresets(f *testing.F) {
	f.Add(schemes.PresetSchemeA)
	f.Add(schemes.PresetSchemeB)
	f.Add(schemes.PresetScheme6UDD)
	f.Add(schemes.PresetScheme6UAM)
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
		assertLaunchConstraintFromSourcePresetFuzz(t, preset)
	})
}

func assertLaunchConstraintFromSourcePresetFuzz(t *testing.T, preset string) {
	t.Helper()
	text, err := LaunchConstraintFromSource(SchemeSource{Preset: preset})
	if err != nil {
		assertChineseReadableError(t, err)
		if text != "" {
			t.Fatalf("非法预设 %q 失败后仍返回文本: %q", preset, text)
		}
		return
	}
	assertLegalPresetResolved(t, preset)
	assertLaunchConstraintHonesty(t, text)
	if strings.TrimSpace(text) == "" {
		t.Fatal("合法预设发射约束文本不应为空")
	}
	again, againErr := LaunchConstraintFromSource(SchemeSource{Preset: preset})
	if againErr != nil {
		t.Fatalf("合法预设二次发射约束不应失败: %v", againErr)
	}
	if again != text {
		t.Fatalf("合法预设 %q 发射约束文本应确定性一致", preset)
	}
}

func BenchmarkLaunchConstraintFromSource(b *testing.B) {
	matchPath, err := filepath.Abs("../../configs/schemes/scheme-launch-match.json")
	if err != nil {
		b.Fatal(err)
	}
	mismatchPath, err := filepath.Abs("../../configs/schemes/scheme-launch-mismatch.json")
	if err != nil {
		b.Fatal(err)
	}
	benchCwd := b.TempDir()

	b.Run("preset_"+schemes.PresetSchemeA+"_cross_dir", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := LaunchConstraintFromSource(SchemeSource{Preset: schemes.PresetSchemeA})
			if err == nil {
				b.Fatal("scheme-a 嵌入预设无 launch 字段，跨目录应拒绝")
			}
			if !strings.Contains(err.Error(), "方案没有已发表的发射约束") {
				b.Fatalf("跨目录预设错误应可读: %v", err)
			}
		}
	})

	b.Run("path_scheme_launch_match", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := LaunchConstraintFromSource(SchemeSource{Path: matchPath})
			if err != nil {
				b.Fatal(err)
			}
			if !strings.Contains(text, "injection_consistency: consistent") {
				b.Fatal("一致方案应写出 consistent 结论")
			}
			benchLaunchConstraintSink = text
		}
	})

	b.Run("path_scheme_launch_mismatch", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := LaunchConstraintFromSource(SchemeSource{Path: mismatchPath})
			if err != nil {
				b.Fatal(err)
			}
			if !strings.Contains(text, "injection_consistency: inconsistent") {
				b.Fatal("不一致方案应写出 inconsistent 结论")
			}
			benchLaunchConstraintSink = text
		}
	})
}
