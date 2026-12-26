package application

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/packs"
	"github.com/leopold1989/indigit-sat/configs/schemes"
)

func FuzzInitTradePack(f *testing.F) {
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
	f.Fuzz(func(t *testing.T, from string) {
		if len(from) > fuzzSchemePresetNameLimit {
			return
		}
		work := t.TempDir()
		specPath := filepath.Join(work, "pack-spec.json")
		result, err := InitTradePack(specPath, false, InitTradePackRequest{From: from})
		if err != nil {
			assertInitTradePackFuzzError(t, from, specPath, result, err)
			return
		}
		assertInitTradePackFuzzSuccess(t, from, specPath, result)
	})
}

func assertInitTradePackFuzzError(t *testing.T, from, specPath string, result *InitTradePackResult, err error) {
	t.Helper()
	assertChineseReadableError(t, err)
	if result != nil {
		t.Fatalf("非法 --from %q 失败时仍带回生成结果", from)
	}
	if _, statErr := os.Stat(specPath); statErr == nil {
		t.Fatalf("非法 --from %q 失败时仍写出目标文件", from)
	} else if !os.IsNotExist(statErr) {
		t.Fatalf("检查目标文件: %v", statErr)
	}
}

func assertInitTradePackFuzzSuccess(t *testing.T, from, specPath string, result *InitTradePackResult) {
	t.Helper()
	wantFrom, err := ResolveInitTradePackFrom(from)
	if err != nil {
		t.Fatalf("成功路径上的 --from 应可解析: %q: %v", from, err)
	}
	if result == nil || len(result.JSON) == 0 {
		t.Fatal("成功路径应返回非空生成结果")
	}
	if result.From != wantFrom {
		t.Fatalf("From = %q，期望 %q", result.From, wantFrom)
	}
	got, readErr := os.ReadFile(specPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !bytes.Equal(got, result.JSON) {
		t.Fatal("磁盘规范与生成结果不一致")
	}
	if !bytes.HasSuffix(result.JSON, []byte("\n")) {
		t.Fatal("规范 JSON 缺少末尾换行")
	}
	again, err := GenerateInitTradePack(InitTradePackRequest{From: from})
	if err != nil {
		t.Fatalf("二次生成不应失败: %v", err)
	}
	if !bytes.Equal(result.JSON, again.JSON) {
		t.Fatal("重复生成不是逐字节一致")
	}
	outDir := filepath.Join(filepath.Dir(specPath), "pack-out")
	pack, err := RunTradePack(specPath, "", outDir)
	if err != nil {
		t.Fatalf("trade-pack: %v", err)
	}
	if len(pack.Files) != 13 {
		t.Fatalf("产物数 = %d", len(pack.Files))
	}
	verify, err := VerifyTradePack(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if !verify.OK || verify.Failed != 0 || verify.Passed != 52 || verify.Total != 52 {
		t.Fatalf("verify-pack 未通过: passed=%d failed=%d total=%d", verify.Passed, verify.Failed, verify.Total)
	}
}

func FuzzTradePackPresetSchemeRef(f *testing.F) {
	f.Add("preset:scheme-a")
	f.Add("preset:scheme-b")
	f.Add("preset:scheme-6u-dd")
	f.Add("preset:scheme-6u-am")
	f.Add("preset:")
	f.Add("preset:unknown")
	f.Add("preset:Scheme-A")
	f.Add("PRESET:scheme-a")
	f.Add(" preset:scheme-a")
	f.Add("preset:scheme-a ")
	f.Add("preset: scheme-a")
	f.Add("preset:../scheme-a")
	f.Add("preset:scheme-a/../scheme-b")
	f.Add(`preset:scheme-a\..\scheme-b`)
	f.Add("")
	f.Add("../schemes/scheme-a.json")
	f.Add("configs/schemes/scheme-b.json")
	f.Add(strings.Repeat("x", fuzzSchemePresetNameLimit))
	f.Fuzz(func(t *testing.T, value string) {
		if len(value) > fuzzSchemePresetNameLimit {
			return
		}
		id, ok, err := parseTradePackPresetSchemeRef("fuzz.path", value)
		if err != nil {
			assertTradePackPresetSchemeRefFuzzError(t, value, err)
			return
		}
		if !looksLikeTradePackPresetRef(value) {
			if ok || id != "" {
				t.Fatalf("非 preset: 形状 %q 应返回 ok=false id=\"\"", value)
			}
			return
		}
		if !ok || id == "" {
			t.Fatalf("合法 preset: %q 应解析出预设 id", value)
		}
		if _, presetErr := schemes.PresetFileName(id); presetErr != nil {
			t.Fatalf("成功路径上的预设 id %q 非法: %v", id, presetErr)
		}
		want := tradePackPresetSchemeRef(id)
		if value != want {
			t.Fatalf("只接受规范写法 %q，输入 %q", want, value)
		}
	})
}

func assertTradePackPresetSchemeRefFuzzError(t *testing.T, value string, err error) {
	t.Helper()
	assertChineseReadableError(t, err)
	if !IsTradePackPresetRefError(err) {
		t.Fatalf("非法 preset: %q 错误类型 = %T", value, err)
	}
	if !looksLikeTradePackPresetRef(value) {
		t.Fatalf("返回错误但不像 preset: 引用: %q", value)
	}
}

func BenchmarkInitTradePackDefaultSSO(b *testing.B) {
	benchmarkInitTradePack(b, packs.PresetDefaultSSO)
}

func BenchmarkInitTradePack6USSO(b *testing.B) {
	benchmarkInitTradePack(b, packs.Preset6USSO)
}

func benchmarkInitTradePack(b *testing.B, from string) {
	base := b.TempDir()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		path := filepath.Join(base, fmt.Sprintf("spec-%d.json", i))
		result, err := InitTradePack(path, false, InitTradePackRequest{From: from})
		if err != nil {
			b.Fatal(err)
		}
		if len(result.JSON) == 0 {
			b.Fatal("生成结果为空")
		}
		benchInitTradePackSink = result
	}
}
