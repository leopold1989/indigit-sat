package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

func FuzzRunFromSourcePresets(f *testing.F) {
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
	f.Add(strings.Repeat("x", fuzzSchemePresetNameLimit))
	f.Fuzz(func(t *testing.T, preset string) {
		if len(preset) > fuzzSchemePresetNameLimit {
			return
		}
		assertRunFromSourcePresetFuzz(t, preset)
	})
}

func assertRunFromSourcePresetFuzz(t *testing.T, preset string) {
	t.Helper()
	got, err := RunFromSource(SchemeSource{Preset: preset})
	if err != nil {
		assertReadablePresetError(t, err)
		if got.SchemeID != "" || got.FrozenIdentity != "" || got.SourceSHA256 != "" {
			t.Fatalf("非法预设 %q 应返回空结果, got scheme=%q identity=%q hash=%q", preset, got.SchemeID, got.FrozenIdentity, got.SourceSHA256)
		}
		return
	}
	assertLegalPresetResolved(t, preset)
	assertRunHonesty(t, got)
	text := FormatRun(got)
	if strings.TrimSpace(text) == "" {
		t.Fatal("合法预设运行文本不应为空")
	}
	again, againErr := RunFromSource(SchemeSource{Preset: preset})
	if againErr != nil {
		t.Fatalf("合法预设二次运行不应失败: %v", againErr)
	}
	if FormatRun(again) != text {
		t.Fatalf("合法预设 %q 运行结果应确定性一致", preset)
	}
	if again.SchemeID != got.SchemeID || again.FrozenIdentity != got.FrozenIdentity || again.SourceSHA256 != got.SourceSHA256 {
		t.Fatalf("合法预设 %q 身份字段应确定性一致", preset)
	}
}
