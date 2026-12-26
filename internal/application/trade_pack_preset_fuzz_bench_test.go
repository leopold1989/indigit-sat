package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/packs"
)

func FuzzBuildTradePackFromPreset(f *testing.F) {
	f.Add(packs.PresetDefaultSSO)
	f.Add(packs.Preset6USSO)
	f.Add(packs.Preset3USSO)
	f.Add("")
	f.Add("  default-sso  ")
	f.Add(" 6u-sso ")
	f.Add("DEFAULT-SSO")
	f.Add("6U-SSO")
	f.Add("default_sso")
	f.Add("scheme-a")
	f.Add("preset:default-sso")
	f.Add("default-sso\x00")
	f.Add("../default-sso")
	f.Add("default-sso/../6u-sso")
	f.Add(`..\6u-sso`)
	f.Add(strings.Repeat("x", fuzzSchemePresetNameLimit))
	f.Fuzz(func(t *testing.T, preset string) {
		if len(preset) > fuzzSchemePresetNameLimit {
			return
		}
		outDir := filepath.Join(t.TempDir(), "pack-out")
		pack, err := BuildTradePackFromPreset(preset, outDir)
		if err != nil {
			assertBuildTradePackFromPresetFuzzError(t, preset, pack, outDir, err)
			return
		}
		assertBuildTradePackFromPresetFuzzSuccess(t, preset, pack, outDir)
	})
}

func assertBuildTradePackFromPresetFuzzError(t *testing.T, preset string, pack TradePack, outDir string, err error) {
	t.Helper()
	assertChineseReadableError(t, err)
	assertZeroTradePack(t, pack)
	if _, statErr := os.Stat(outDir); !os.IsNotExist(statErr) {
		t.Fatalf("非法预设 %q 失败时仍留下输出目录", preset)
	}
}

func assertBuildTradePackFromPresetFuzzSuccess(t *testing.T, preset string, pack TradePack, outDir string) {
	t.Helper()
	id, err := ResolveTradePackPreset(preset)
	if err != nil {
		t.Fatalf("成功路径上的预设应可解析: %q: %v", preset, err)
	}
	if len(pack.Files) != 13 {
		t.Fatalf("合法预设 %q 产物数 = %d", id, len(pack.Files))
	}
	if pack.Honesty.OutputMarking != "simulated" || pack.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", pack.Honesty)
	}
	if pack.Honesty.SatReq007 != SatReq007NotSatisfied || pack.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", pack.Honesty)
	}
	verify, err := VerifyTradePack(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if !verify.OK || verify.Failed != 0 {
		t.Fatalf("verify-pack 未通过: %#v", verify)
	}
	againDir := filepath.Join(t.TempDir(), "pack-out-again")
	again, againErr := BuildTradePackFromPreset(preset, againDir)
	if againErr != nil {
		t.Fatalf("合法预设二次构建不应失败: %v", againErr)
	}
	if mismatch := tradePackBytesMismatch(pack, again); mismatch != nil {
		t.Fatalf("合法预设 %q 产物应确定性一致: %v", id, mismatch)
	}
}

func BenchmarkBuildTradePackFromPresetDefaultSSO(b *testing.B) {
	benchmarkBuildTradePackFromPreset(b, packs.PresetDefaultSSO)
}

func BenchmarkBuildTradePackFromPreset6USSO(b *testing.B) {
	benchmarkBuildTradePackFromPreset(b, packs.Preset6USSO)
}

func benchmarkBuildTradePackFromPreset(b *testing.B, preset string) {
	base := b.TempDir()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		outDir := filepath.Join(base, fmt.Sprintf("pack-%d", i))
		pack, err := BuildTradePackFromPreset(preset, outDir)
		if err != nil {
			b.Fatal(err)
		}
		if len(pack.Files) != 13 {
			b.Fatalf("产物数 = %d", len(pack.Files))
		}
		benchTradePackSink = pack
	}
}
