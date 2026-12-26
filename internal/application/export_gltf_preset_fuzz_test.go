package application

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

func FuzzExportGLTFFromSourcePresets(f *testing.F) {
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
		assertExportGLTFFromSourcePresetFuzz(t, preset)
	})
}

func assertExportGLTFFromSourcePresetFuzz(t *testing.T, preset string) {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "export.gltf")
	got, err := ExportGLTFFromSource(SchemeSource{Preset: preset}, out)
	if err != nil {
		assertReadablePresetError(t, err)
		if got.SchemeID != "" || got.FrozenIdentity != "" || got.SourceSHA256 != "" || got.Bytes != 0 || got.OutputPath != "" {
			t.Fatalf("非法预设 %q 应返回空摘要, got %+v", preset, got)
		}
		if _, statErr := os.Stat(out); statErr == nil {
			t.Fatalf("非法预设 %q 失败时不应写出 glTF", preset)
		} else if !os.IsNotExist(statErr) {
			t.Fatalf("非法预设 %q 检查输出文件: %v", preset, statErr)
		}
		return
	}
	assertLegalPresetResolved(t, preset)
	assertExportGLTFHonesty(t, got)
	if got.OutputPath != out {
		t.Fatalf("输出路径 = %q, want %q", got.OutputPath, out)
	}
	first, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) == 0 || got.Bytes != len(first) {
		t.Fatalf("字节数 = %d, 文件 = %d", got.Bytes, len(first))
	}

	againPath := filepath.Join(dir, "export-again.gltf")
	again, againErr := ExportGLTFFromSource(SchemeSource{Preset: preset}, againPath)
	if againErr != nil {
		t.Fatalf("合法预设二次导出不应失败: %v", againErr)
	}
	if again.SchemeID != got.SchemeID || again.FrozenIdentity != got.FrozenIdentity || again.SourceSHA256 != got.SourceSHA256 {
		t.Fatalf("合法预设 %q 身份字段应确定性一致", preset)
	}
	second, err := os.ReadFile(againPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("合法预设 %q glTF 应逐字节确定性一致", preset)
	}
}
