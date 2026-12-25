package application

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
)

func FuzzFormatCoverageFromSourcesPresets(f *testing.F) {
	accessA, err := loadAccessFixtureBytes("../../configs/access/imaging-access-a.json")
	if err != nil {
		f.Fatal(err)
	}
	accessB, err := loadAccessFixtureBytes("../../configs/access/imaging-access-b.json")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeB)
	f.Add(schemes.PresetSchemeB, schemes.PresetSchemeA)
	f.Add(schemes.PresetScheme6UDD, schemes.PresetSchemeA)
	f.Add(schemes.PresetScheme6UAM, schemes.PresetSchemeB)
	f.Add(schemes.PresetSchemeA, schemes.PresetScheme6UDD)
	f.Add(schemes.PresetSchemeB, schemes.PresetScheme6UAM)
	f.Add(schemes.PresetScheme6UDD, schemes.PresetScheme6UAM)
	f.Add(schemes.PresetSchemeA, schemes.PresetSchemeA)
	f.Add("", schemes.PresetSchemeB)
	f.Add(schemes.PresetSchemeA, "")
	f.Add("  scheme-a  ", "scheme-b")
	f.Add("SCHEME-A", schemes.PresetSchemeB)
	f.Add(" scheme-6u-dd ", " Scheme-6U-AM")
	f.Add("scheme-unknown", schemes.PresetSchemeA)
	f.Add("scheme-A", "a")
	f.Add("preset:scheme-a", schemes.PresetSchemeB)
	f.Add("scheme-a\x00", schemes.PresetSchemeB)
	f.Add("../configs/schemes/scheme-a.json", schemes.PresetSchemeB)
	f.Add("scheme-a/../scheme-b", "configs/schemes/scheme-a.json")
	f.Add(`..\scheme-a`, schemes.PresetSchemeB)
	f.Add(strings.Repeat("x", fuzzSchemePresetNameLimit), schemes.PresetSchemeB)
	f.Fuzz(func(t *testing.T, first, second string) {
		if len(first) > fuzzSchemePresetNameLimit || len(second) > fuzzSchemePresetNameLimit {
			return
		}
		assertFormatCoverageFromSourcesPresetFuzz(t, first, second, accessA, accessB)
	})
}

func assertFormatCoverageFromSourcesPresetFuzz(t *testing.T, first, second string, accessA, accessB accessjson.File) {
	t.Helper()
	assertFormatCoverageFromSourcesOnePairingFuzz(t, first, second, accessA, accessB, "imaging-access-a", "imaging-access-b")
	assertFormatCoverageFromSourcesOnePairingFuzz(t, first, second, accessB, accessA, "imaging-access-b", "imaging-access-a")
	if strings.TrimSpace(first) != "" {
		assertFormatCoverageFromSourcesExclusiveFuzz(t, first, second, accessA, accessB, true)
	} else if strings.TrimSpace(second) != "" {
		assertFormatCoverageFromSourcesExclusiveFuzz(t, first, second, accessA, accessB, false)
	}
}

func assertFormatCoverageFromSourcesExclusiveFuzz(t *testing.T, first, second string, accessA, accessB accessjson.File, firstExclusive bool) {
	t.Helper()
	sources := []CoverageSource{
		{Preset: first, Access: accessA},
		{Preset: second, Access: accessB},
	}
	if firstExclusive {
		sources[0].Path = "../../configs/schemes/scheme-a.json"
	} else {
		sources[1].Path = "../../configs/schemes/scheme-b.json"
	}
	text, err := FormatCoverageFromSources(sources)
	if err == nil {
		t.Fatalf("路径与预设同时传入应拒绝: first=%q second=%q", first, second)
	}
	assertChineseReadableError(t, err)
	if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("路径与预设同时传入应返回二选一错误: %v", err)
	}
	if text != "" {
		t.Fatalf("路径与预设同时传入失败后仍返回报告: first=%q second=%q text=%q", first, second, text)
	}
}

func assertFormatCoverageFromSourcesOnePairingFuzz(t *testing.T, first, second string, firstAccess, secondAccess accessjson.File, firstLabel, secondLabel string) {
	t.Helper()
	sources := []CoverageSource{
		{Preset: first, Access: firstAccess},
		{Preset: second, Access: secondAccess},
	}
	text, err := FormatCoverageFromSources(sources)
	if err != nil {
		assertChineseReadableError(t, err)
		if text != "" {
			t.Fatalf("非法或绑定失败的预设 %q / %q 配 %s / %s 失败后仍返回报告: %q", first, second, firstLabel, secondLabel, text)
		}
		assertCoverageFromSourcesFailureReason(t, first, second, firstAccess, secondAccess, err)
		return
	}
	assertLegalPresetResolved(t, first)
	assertLegalPresetResolved(t, second)
	firstID, firstErr := ResolveShowSchemePreset(first)
	secondID, secondErr := ResolveShowSchemePreset(second)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("成功路径上的预设应可解析: %q / %q: %v / %v", first, second, firstErr, secondErr)
	}
	if firstID == secondID {
		t.Fatalf("同一份覆盖报告里重复方案 %q 不应成功", firstID)
	}
	if firstID != firstAccess.SchemeID || secondID != secondAccess.SchemeID {
		t.Fatalf("访问夹具 %s / %s 绑定 scheme_id=%s / %s，预设 %q / %q 不应成功", firstLabel, secondLabel, firstAccess.SchemeID, secondAccess.SchemeID, first, second)
	}
	if (firstID != schemes.PresetSchemeA && firstID != schemes.PresetSchemeB) || (secondID != schemes.PresetSchemeA && secondID != schemes.PresetSchemeB) {
		t.Fatalf("6U 预设 %q / %q 配现有访问夹具不应成功", first, second)
	}
	assertCoverageHonesty(t, text)
	if strings.TrimSpace(text) == "" {
		t.Fatal("合法预设覆盖报告不应为空")
	}
	again, againErr := FormatCoverageFromSources(sources)
	if againErr != nil {
		t.Fatalf("合法预设二次覆盖不应失败: %v", againErr)
	}
	if again != text {
		t.Fatalf("合法预设 %q / %q 覆盖报告应确定性一致", first, second)
	}
}

func assertCoverageFromSourcesFailureReason(t *testing.T, first, second string, firstAccess, secondAccess accessjson.File, err error) {
	t.Helper()
	firstID, firstErr := ResolveShowSchemePreset(first)
	secondID, secondErr := ResolveShowSchemePreset(second)
	if firstErr != nil || secondErr != nil {
		return
	}
	if firstID == secondID {
		if firstID != firstAccess.SchemeID {
			if !strings.Contains(err.Error(), "scheme_id: 与方案 id 不一致") {
				t.Fatalf("重复预设 %q / %q 在首份访问不匹配时应因 scheme_id 不一致拒绝: %v", first, second, err)
			}
			return
		}
		if !strings.Contains(err.Error(), "同一份覆盖报告里方案不能重复") {
			t.Fatalf("重复预设 %q / %q 应保持方案不能重复: %v", first, second, err)
		}
		return
	}
	sixU := firstID == schemes.PresetScheme6UDD || firstID == schemes.PresetScheme6UAM || secondID == schemes.PresetScheme6UDD || secondID == schemes.PresetScheme6UAM
	mismatch := firstID != firstAccess.SchemeID || secondID != secondAccess.SchemeID
	if sixU || mismatch {
		if !strings.Contains(err.Error(), "scheme_id: 与方案 id 不一致") {
			t.Fatalf("预设 %q / %q 配不匹配访问夹具应因 scheme_id 不一致拒绝: %v", first, second, err)
		}
		return
	}
	t.Fatalf("合法且匹配的预设 %q / %q 不应失败: %v", first, second, err)
}

func BenchmarkFormatCoverageFromSources(b *testing.B) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		b.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		b.Fatal(err)
	}
	accessAPath, err := filepath.Abs("../../configs/access/imaging-access-a.json")
	if err != nil {
		b.Fatal(err)
	}
	accessBPath, err := filepath.Abs("../../configs/access/imaging-access-b.json")
	if err != nil {
		b.Fatal(err)
	}
	accessA, err := accessjson.Load(accessAPath)
	if err != nil {
		b.Fatal(err)
	}
	accessB, err := accessjson.Load(accessBPath)
	if err != nil {
		b.Fatal(err)
	}
	benchCwd := b.TempDir()

	b.Run("preset_"+schemes.PresetSchemeA+"_"+schemes.PresetSchemeB+"_cross_dir", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := FormatCoverageFromSources([]CoverageSource{
				{Preset: schemes.PresetSchemeA, Access: accessA},
				{Preset: schemes.PresetSchemeB, Access: accessB},
			})
			if err != nil {
				b.Fatal(err)
			}
			assertCoverageHonestyBench(b, text)
			benchCoverageSink = text
		}
	})

	b.Run("path_scheme_a_scheme_b", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			text, err := FormatCoverageFromSources([]CoverageSource{
				{Path: schemeAPath, Access: accessA},
				{Path: schemeBPath, Access: accessB},
			})
			if err != nil {
				b.Fatal(err)
			}
			assertCoverageHonestyBench(b, text)
			benchCoverageSink = text
		}
	})
}

func assertCoverageHonestyBench(b *testing.B, text string) {
	b.Helper()
	if !strings.Contains(text, "output_marking: simulated") || !strings.Contains(text, "scientific_status: unverified") {
		b.Fatal("覆盖报告应保留 simulated / unverified")
	}
	if !strings.Contains(text, "revisit_interval_s: missing") {
		b.Fatal("覆盖报告应保留 revisit_interval_s: missing")
	}
}
