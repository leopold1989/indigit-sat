package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

const fuzzFactorNameLimit = 64

func FuzzCompareFactorFromSourcesPresets(f *testing.F) {
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, FactorAltitude)
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, FactorLTAN)
	f.Add(schemes.PresetSchemeB, schemes.PresetSchemeA, FactorAltitude)
	f.Add(schemes.PresetScheme6UDD, schemes.PresetScheme6UAM, FactorLTAN)
	f.Add(schemes.PresetScheme6UDD, schemes.PresetScheme6UDD, FactorLTAN)
	f.Add(schemes.PresetSchemeB, schemes.PresetScheme6UDD, FactorAltitude)
	f.Add(schemes.PresetScheme6UAM, schemes.PresetSchemeA, FactorLTAN)
	f.Add("  scheme-a  ", "scheme-b", "  altitude  ")
	f.Add("SCHEME-A", schemes.PresetSchemeB, "LTAN")
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, FactorAttitude)
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, "both")
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, "")
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB, "   ")
	f.Add("scheme-unknown", schemes.PresetSchemeA, FactorAltitude)
	f.Add(schemes.PresetSchemeA, "", FactorLTAN)
	f.Add("", schemes.PresetSchemeB, FactorAltitude)
	f.Add("   ", "scheme-a", FactorAltitude)
	f.Add("scheme-a\x00", schemes.PresetSchemeA, FactorLTAN)
	f.Add("scheme-a/../scheme-b", "configs/schemes/scheme-a.json", FactorAltitude)
	f.Add("preset:scheme-a", "a", FactorLTAN)
	f.Add("scheme-6u-dd ", " Scheme-6U-AM", FactorLTAN)
	f.Fuzz(func(t *testing.T, basePreset, otherPreset, factor string) {
		if len(basePreset) > fuzzSchemePresetNameLimit || len(otherPreset) > fuzzSchemePresetNameLimit || len(factor) > fuzzFactorNameLimit {
			return
		}
		assertCompareFactorFromSourcesPresetFuzz(t, basePreset, otherPreset, factor)
	})
}

func assertCompareFactorFromSourcesPresetFuzz(t *testing.T, basePreset, otherPreset, factor string) {
	t.Helper()
	base := SchemeSource{Preset: basePreset}
	other := SchemeSource{Preset: otherPreset}
	cmp, err := CompareFactorFromSources(base, other, factor)
	if err != nil {
		assertChineseReadableError(t, err)
		assertZeroComparison(t, cmp)
		return
	}
	if _, err := ResolveShowSchemePreset(basePreset); err != nil {
		t.Fatalf("成功路径上的初态预设应可解析: %q: %v", basePreset, err)
	}
	if _, err := ResolveShowSchemePreset(otherPreset); err != nil {
		t.Fatalf("成功路径上的对照预设应可解析: %q: %v", otherPreset, err)
	}
	assertCompareFactorHonesty(t, cmp)
	text := FormatCompare(cmp)
	if strings.TrimSpace(text) == "" {
		t.Fatal("合法预设单因素对照文本不应为空")
	}
	again, againErr := CompareFactorFromSources(base, other, factor)
	if againErr != nil {
		t.Fatalf("合法预设二次单因素对照不应失败: %v", againErr)
	}
	if FormatCompare(again) != text {
		t.Fatalf("合法预设单因素对照 %q vs %q factor=%q 应确定性一致", basePreset, otherPreset, factor)
	}
	if again.A.SchemeID != cmp.A.SchemeID || again.B.SchemeID != cmp.B.SchemeID {
		t.Fatalf("合法预设单因素对照 scheme_id 应确定性一致")
	}
	if again.A.FrozenIdentity != cmp.A.FrozenIdentity || again.B.FrozenIdentity != cmp.B.FrozenIdentity {
		t.Fatalf("合法预设单因素对照冻结身份应确定性一致")
	}
}

func BenchmarkCompareFactorFromSourcesPreset(b *testing.B) {
	combos := []struct {
		name           string
		base, other    string
		factor         string
	}{
		{schemes.PresetSchemeA + "_" + schemes.PresetSchemeB + "_" + FactorAltitude, schemes.PresetSchemeA, schemes.PresetSchemeB, FactorAltitude},
		{schemes.PresetScheme6UDD + "_" + schemes.PresetScheme6UAM + "_" + FactorLTAN, schemes.PresetScheme6UDD, schemes.PresetScheme6UAM, FactorLTAN},
	}
	benchCwd := b.TempDir()
	for _, combo := range combos {
		b.Run(combo.name, func(b *testing.B) {
			b.Chdir(benchCwd)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				cmp, err := CompareFactorFromSources(
					SchemeSource{Preset: combo.base},
					SchemeSource{Preset: combo.other},
					combo.factor,
				)
				if err != nil {
					b.Fatal(err)
				}
				if cmp.A.OutputMarking != "simulated" || cmp.A.ScientificStatus != "unverified" {
					b.Fatalf("初态诚实标记 = %s / %s", cmp.A.OutputMarking, cmp.A.ScientificStatus)
				}
				if cmp.B.OutputMarking != "simulated" || cmp.B.ScientificStatus != "unverified" {
					b.Fatalf("对照侧诚实标记 = %s / %s", cmp.B.OutputMarking, cmp.B.ScientificStatus)
				}
				benchCompareSink = cmp
			}
		})
	}
}