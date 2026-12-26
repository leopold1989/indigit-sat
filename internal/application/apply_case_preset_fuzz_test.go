package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

const fuzzCaseIDLimit = 64

func FuzzApplyCaseFromSourcePresets(f *testing.F) {
	f.Add(schemes.PresetSchemeA, CaseHottest)
	f.Add(schemes.PresetSchemeA, CaseColdest)
	f.Add(schemes.PresetSchemeB, CaseUnpowered)
	f.Add(schemes.PresetScheme6UDD, CaseHottest)
	f.Add(schemes.PresetScheme6UAM, CaseColdest)
	f.Add(schemes.PresetSchemeB, CaseHottest)
	f.Add(schemes.PresetSchemeA, CaseUnpowered)
	f.Add("", CaseHottest)
	f.Add(schemes.PresetSchemeA, "")
	f.Add("  scheme-a  ", CaseHottest)
	f.Add("SCHEME-A", CaseColdest)
	f.Add(" scheme-6u-dd ", CaseUnpowered)
	f.Add(" Scheme-6U-AM", CaseHottest)
	f.Add("scheme-unknown", CaseHottest)
	f.Add("scheme-A", CaseColdest)
	f.Add("a", CaseUnpowered)
	f.Add("preset:scheme-a", CaseHottest)
	f.Add("scheme-a\x00", CaseColdest)
	f.Add("../configs/schemes/scheme-a.json", CaseUnpowered)
	f.Add("scheme-a/../scheme-b", CaseHottest)
	f.Add(strings.Repeat("x", fuzzSchemePresetNameLimit), CaseHottest)
	f.Add(schemes.PresetSchemeA, strings.Repeat("y", fuzzCaseIDLimit))
	f.Add(schemes.PresetSchemeA, "hottest\x00")
	f.Add(schemes.PresetSchemeB, " unpowered ")
	f.Add(schemes.PresetSchemeA, "unknown-case")
	f.Fuzz(func(t *testing.T, preset string, caseID string) {
		if len(preset) > fuzzSchemePresetNameLimit || len(caseID) > fuzzCaseIDLimit {
			return
		}
		assertApplyCaseFromSourcePresetFuzz(t, preset, caseID)
	})
}

func assertApplyCaseFromSourcePresetFuzz(t *testing.T, preset, caseID string) {
	t.Helper()
	got, err := ApplyCaseFromSource(SchemeSource{Preset: preset}, caseID)
	if err != nil {
		if strings.TrimSpace(err.Error()) == "" {
			t.Fatal("非法输入应返回可读错误")
		}
		if got.Class != "" || got.A.SchemeID != "" || got.B.SchemeID != "" {
			t.Fatalf("非法输入 preset=%q case=%q 应返回空对照, class=%q a=%q b=%q", preset, caseID, got.Class, got.A.SchemeID, got.B.SchemeID)
		}
		return
	}
	resolved, resolveErr := ResolveShowSchemePreset(preset)
	if resolveErr != nil {
		t.Fatalf("成功路径上的预设应可解析: %q: %v", preset, resolveErr)
	}
	if !legalApplyCasePresetCombo(resolved, caseID) {
		t.Fatalf("意外成功: preset=%q case=%q", preset, caseID)
	}
	assertApplyCaseHonesty(t, got)
	text := FormatCompare(got)
	if strings.TrimSpace(text) == "" {
		t.Fatal("合法工况对照文本不应为空")
	}
	again, againErr := ApplyCaseFromSource(SchemeSource{Preset: preset}, caseID)
	if againErr != nil {
		t.Fatalf("合法组合二次调用不应失败: %v", againErr)
	}
	if FormatCompare(again) != text {
		t.Fatalf("合法组合 preset=%q case=%q 对照应确定性一致", preset, caseID)
	}
	if again.Class != got.Class || again.AnalysisCase != got.AnalysisCase {
		t.Fatalf("合法组合身份字段应确定性一致")
	}
}

func legalApplyCasePresetCombo(resolvedPreset, caseID string) bool {
	switch caseID {
	case CaseHottest, CaseColdest:
		return resolvedPreset == schemes.PresetSchemeA
	case CaseUnpowered:
		return resolvedPreset == schemes.PresetSchemeB
	default:
		return false
	}
}
