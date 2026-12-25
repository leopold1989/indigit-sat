package application

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
)

func FuzzPublishImagingAccessFromSourcePresets(f *testing.F) {
	accessA, err := loadAccessFixtureBytes("../../configs/access/imaging-access-a.json")
	if err != nil {
		f.Fatal(err)
	}
	accessB, err := loadAccessFixtureBytes("../../configs/access/imaging-access-b.json")
	if err != nil {
		f.Fatal(err)
	}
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
		assertPublishImagingAccessFromSourcePresetFuzz(t, preset, accessA, accessB)
	})
}

func assertPublishImagingAccessFromSourcePresetFuzz(t *testing.T, preset string, accessA, accessB accessjson.File) {
	t.Helper()
	assertPublishImagingAccessFromSourceOneAccessFuzz(t, SchemeSource{Preset: preset}, accessA, "imaging-access-a")
	assertPublishImagingAccessFromSourceOneAccessFuzz(t, SchemeSource{Preset: preset}, accessB, "imaging-access-b")
	if strings.TrimSpace(preset) != "" {
		assertPublishImagingAccessFromSourceExclusiveFuzz(t, preset, accessA)
	}
}

func assertPublishImagingAccessFromSourceExclusiveFuzz(t *testing.T, preset string, access accessjson.File) {
	t.Helper()
	body, err := PublishImagingAccessFromSource(SchemeSource{
		Path:   "../../configs/schemes/scheme-a.json",
		Preset: preset,
	}, access)
	if err == nil {
		t.Fatalf("路径与预设同时传入应拒绝: preset=%q", preset)
	}
	assertChineseReadableError(t, err)
	if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("路径与预设同时传入应返回二选一错误: %v", err)
	}
	if len(body) != 0 {
		t.Fatalf("路径与预设同时传入失败后仍返回序列: preset=%q bytes=%d", preset, len(body))
	}
}

func assertPublishImagingAccessFromSourceOneAccessFuzz(t *testing.T, source SchemeSource, access accessjson.File, accessLabel string) {
	t.Helper()
	body, err := PublishImagingAccessFromSource(source, access)
	if err != nil {
		assertChineseReadableError(t, err)
		if len(body) != 0 {
			t.Fatalf("非法或绑定失败的预设 %q 配 %s 失败后仍返回序列: %d bytes", source.Preset, accessLabel, len(body))
		}
		if id, resolveErr := ResolveShowSchemePreset(source.Preset); resolveErr == nil {
			if id == schemes.PresetScheme6UDD || id == schemes.PresetScheme6UAM {
				if !strings.Contains(err.Error(), "scheme_id: 与方案 id 不一致") {
					t.Fatalf("6U 预设 %q 配 %s 应因 scheme_id 不一致拒绝: %v", source.Preset, accessLabel, err)
				}
				return
			}
			if id == access.SchemeID {
				t.Fatalf("合法预设 %q 配匹配访问夹具 %s 不应失败: %v", source.Preset, accessLabel, err)
			}
			if !strings.Contains(err.Error(), "scheme_id: 与方案 id 不一致") {
				t.Fatalf("合法预设 %q 配不匹配访问夹具 %s 应因 scheme_id 不一致拒绝: %v", source.Preset, accessLabel, err)
			}
		}
		return
	}
	assertLegalPresetResolved(t, source.Preset)
	id, resolveErr := ResolveShowSchemePreset(source.Preset)
	if resolveErr != nil {
		t.Fatalf("成功路径上的预设应可解析: %q: %v", source.Preset, resolveErr)
	}
	if id != access.SchemeID {
		t.Fatalf("访问夹具 %s 绑定 scheme_id=%s，预设 %q 不应成功", accessLabel, access.SchemeID, source.Preset)
	}
	if id != schemes.PresetSchemeA && id != schemes.PresetSchemeB {
		t.Fatalf("6U 预设 %q 配现有访问夹具不应成功", source.Preset)
	}
	assertImagingAccessHonesty(t, body)
	if len(bytes.TrimSpace(body)) == 0 {
		t.Fatal("合法预设成像访问序列不应为空")
	}
	again, againErr := PublishImagingAccessFromSource(source, access)
	if againErr != nil {
		t.Fatalf("合法预设二次成像访问不应失败: %v", againErr)
	}
	if !bytes.Equal(again, body) {
		t.Fatalf("合法预设 %q 配 %s 成像访问序列应确定性一致", source.Preset, accessLabel)
	}
}

func BenchmarkPublishImagingAccessFromSource(b *testing.B) {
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

	b.Run("preset_"+schemes.PresetSchemeA+"_cross_dir", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			body, err := PublishImagingAccessFromSource(SchemeSource{Preset: schemes.PresetSchemeA}, accessA)
			if err != nil {
				b.Fatal(err)
			}
			assertImagingAccessHonestyBench(b, body, schemes.PresetSchemeA)
			benchImagingAccessSink = body
		}
	})

	b.Run("preset_"+schemes.PresetSchemeB+"_cross_dir", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			body, err := PublishImagingAccessFromSource(SchemeSource{Preset: schemes.PresetSchemeB}, accessB)
			if err != nil {
				b.Fatal(err)
			}
			assertImagingAccessHonestyBench(b, body, schemes.PresetSchemeB)
			benchImagingAccessSink = body
		}
	})

	b.Run("path_scheme_a", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			body, err := PublishImagingAccessFromSource(SchemeSource{Path: schemeAPath}, accessA)
			if err != nil {
				b.Fatal(err)
			}
			assertImagingAccessHonestyBench(b, body, schemes.PresetSchemeA)
			benchImagingAccessSink = body
		}
	})

	b.Run("path_scheme_b", func(b *testing.B) {
		b.Chdir(benchCwd)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			body, err := PublishImagingAccessFromSource(SchemeSource{Path: schemeBPath}, accessB)
			if err != nil {
				b.Fatal(err)
			}
			assertImagingAccessHonestyBench(b, body, schemes.PresetSchemeB)
			benchImagingAccessSink = body
		}
	})
}

func loadAccessFixtureBytes(path string) (accessjson.File, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return accessjson.File{}, err
	}
	return accessjson.Decode(raw)
}

func assertImagingAccessHonestyBench(b *testing.B, body []byte, schemeID string) {
	b.Helper()
	text := string(body)
	if !strings.Contains(text, `"output_marking": "simulated"`) || !strings.Contains(text, `"scientific_status": "unverified"`) {
		b.Fatal("成像访问序列应保留 simulated / unverified")
	}
	if !strings.Contains(text, `"scheme_id": "`+schemeID+`"`) {
		b.Fatalf("成像访问序列应写出 scheme_id %s", schemeID)
	}
}
