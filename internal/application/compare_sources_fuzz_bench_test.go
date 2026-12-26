package application

import (
	"strings"
	"testing"
	"unicode"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

func FuzzCompareFromSourcesPresets(f *testing.F) {
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB)
	f.Add(schemes.PresetScheme6UDD, schemes.PresetScheme6UAM)
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeA)
	f.Add(schemes.PresetSchemeB, schemes.PresetScheme6UDD)
	f.Add("  scheme-a  ", "scheme-6u-dd")
	f.Add("SCHEME-A", schemes.PresetSchemeB)
	f.Add("scheme-unknown", schemes.PresetSchemeA)
	f.Add("", schemes.PresetSchemeB)
	f.Add(schemes.PresetSchemeA, "")
	f.Add("   ", "scheme-a")
	f.Add("scheme-a\x00", schemes.PresetSchemeA)
	f.Add("scheme-a/../scheme-b", "configs/schemes/scheme-a.json")
	f.Add("preset:scheme-a", "a")
	f.Add("scheme-6u-dd ", " Scheme-6U-AM")
	f.Fuzz(func(t *testing.T, aPreset, bPreset string) {
		if len(aPreset) > fuzzSchemePresetNameLimit || len(bPreset) > fuzzSchemePresetNameLimit {
			return
		}
		assertCompareFromSourcesPresetFuzz(t, aPreset, bPreset)
	})
}

func assertCompareFromSourcesPresetFuzz(t *testing.T, aPreset, bPreset string) {
	t.Helper()
	a := SchemeSource{Preset: aPreset}
	b := SchemeSource{Preset: bPreset}
	cmp, err := CompareFromSources(a, b)
	if err != nil {
		assertChineseReadableError(t, err)
		assertZeroComparison(t, cmp)
		return
	}
	if _, err := ResolveShowSchemePreset(aPreset); err != nil {
		t.Fatalf("成功路径上的 A 预设应可解析: %q: %v", aPreset, err)
	}
	if _, err := ResolveShowSchemePreset(bPreset); err != nil {
		t.Fatalf("成功路径上的 B 预设应可解析: %q: %v", bPreset, err)
	}
	assertCompareHonesty(t, cmp)
	text := FormatCompare(cmp)
	if strings.TrimSpace(text) == "" {
		t.Fatal("合法预设对照文本不应为空")
	}
	again, againErr := CompareFromSources(a, b)
	if againErr != nil {
		t.Fatalf("合法预设二次对照不应失败: %v", againErr)
	}
	if FormatCompare(again) != text {
		t.Fatalf("合法预设对照 %q vs %q 应确定性一致", aPreset, bPreset)
	}
	if again.A.SchemeID != cmp.A.SchemeID || again.B.SchemeID != cmp.B.SchemeID {
		t.Fatalf("合法预设对照 scheme_id 应确定性一致")
	}
	if again.A.FrozenIdentity != cmp.A.FrozenIdentity || again.B.FrozenIdentity != cmp.B.FrozenIdentity {
		t.Fatalf("合法预设对照冻结身份应确定性一致")
	}
}

func assertZeroComparison(t *testing.T, cmp Comparison) {
	t.Helper()
	if cmp.Class != "" || len(cmp.Rows) != 0 || len(cmp.Ledger) != 0 || cmp.A.SchemeID != "" || cmp.B.SchemeID != "" {
		t.Fatalf("失败后仍带回半份对照: class=%q rows=%d ledger=%d a=%q b=%q", cmp.Class, len(cmp.Rows), len(cmp.Ledger), cmp.A.SchemeID, cmp.B.SchemeID)
	}
}

func assertChineseReadableError(t *testing.T, err error) {
	t.Helper()
	assertReadablePresetError(t, err)
	if !containsHan(err.Error()) {
		t.Fatalf("错误应含中文说明: %q", err.Error())
	}
}

func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func BenchmarkCompareFromSourcesPreset(b *testing.B) {
	combos := []struct {
		name string
		a, b string
	}{
		{schemes.PresetSchemeA + "_" + schemes.PresetSchemeB, schemes.PresetSchemeA, schemes.PresetSchemeB},
		{schemes.PresetScheme6UDD + "_" + schemes.PresetScheme6UAM, schemes.PresetScheme6UDD, schemes.PresetScheme6UAM},
	}
	benchCwd := b.TempDir()
	for _, combo := range combos {
		b.Run(combo.name, func(b *testing.B) {
			b.Chdir(benchCwd)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				cmp, err := CompareFromSources(
					SchemeSource{Preset: combo.a},
					SchemeSource{Preset: combo.b},
				)
				if err != nil {
					b.Fatal(err)
				}
				if cmp.A.OutputMarking != "simulated" || cmp.A.ScientificStatus != "unverified" {
					b.Fatalf("方案 A 诚实标记 = %s / %s", cmp.A.OutputMarking, cmp.A.ScientificStatus)
				}
				if cmp.B.OutputMarking != "simulated" || cmp.B.ScientificStatus != "unverified" {
					b.Fatalf("方案 B 诚实标记 = %s / %s", cmp.B.OutputMarking, cmp.B.ScientificStatus)
				}
				benchCompareSink = cmp
			}
		})
	}
}
