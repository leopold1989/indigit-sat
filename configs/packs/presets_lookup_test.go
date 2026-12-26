package packs

import (
	"bytes"
	"embed"
	"os"
	"strings"
	"testing"
)

func TestPresetLookupRejectsUnknownPackIDs(t *testing.T) {
	unknown := []string{
		"",
		"scheme-a",
		"default-SSO",
		"default-sso.json",
		"6u-sso ",
		" default-sso",
		"preset:default-sso",
		"../default-sso",
	}
	for _, id := range unknown {
		t.Run(id, func(t *testing.T) {
			name, err := PresetFileName(id)
			if err == nil {
				t.Fatalf("PresetFileName(%q) = %q, want error", id, name)
			}
			if name != "" {
				t.Fatalf("失败时文件名应为空, got %q", name)
			}
			if !strings.Contains(err.Error(), "未知资料包预设") {
				t.Fatalf("错误 = %v", err)
			}
			raw, err := PresetBytes(id)
			if err == nil {
				t.Fatalf("PresetBytes(%q) 应拒绝, got %d bytes", id, len(raw))
			}
			if raw != nil {
				t.Fatalf("失败时字节应为空, got %d bytes", len(raw))
			}
			if !strings.Contains(err.Error(), "未知资料包预设") {
				t.Fatalf("PresetBytes 错误 = %v", err)
			}
		})
	}
}

func TestPresetLookupReturnsCanonicalPackNamesAndIndependentCopies(t *testing.T) {
	ids := PresetIDs()
	want := []string{PresetDefaultSSO, Preset6USSO, Preset3USSO}
	if len(ids) != len(want) {
		t.Fatalf("PresetIDs 长度 = %d", len(ids))
	}
	for i, id := range want {
		if ids[i] != id {
			t.Fatalf("PresetIDs[%d] = %q, want %q", i, ids[i], id)
		}
		name, err := PresetFileName(id)
		if err != nil {
			t.Fatal(err)
		}
		if name != id+"-trade-pack.json" {
			t.Fatalf("%s 文件名 = %q", id, name)
		}
	}

	ids[0] = "mutated"
	if got := PresetIDs(); got[0] != PresetDefaultSSO {
		t.Fatalf("PresetIDs 被调用方改写: %v", got)
	}

	raw, err := PresetBytes(PresetDefaultSSO)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("default-sso 嵌入字节为空")
	}
	original := append([]byte(nil), raw...)
	raw[0] ^= 0xff
	again, err := PresetBytes(PresetDefaultSSO)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, original) {
		t.Fatal("PresetBytes 返回切片与嵌入原文共享底层数组")
	}
	disk, err := os.ReadFile("default-sso-trade-pack.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, disk) {
		t.Fatal("改写返回切片后再次读取与磁盘不一致")
	}
}

func TestPresetBytesRejectsMissingEmbeddedPackFile(t *testing.T) {
	old := presetFS
	presetFS = embed.FS{}
	defer func() { presetFS = old }()

	raw, err := PresetBytes(PresetDefaultSSO)
	if err == nil {
		t.Fatal("空嵌入文件系统应拒绝读取资料包预设")
	}
	if raw != nil {
		t.Fatalf("失败时字节应为空, got %d bytes", len(raw))
	}
	if !strings.Contains(err.Error(), "无法读取嵌入资料包预设") {
		t.Fatalf("错误 = %v", err)
	}

	presetFS = old
	again, err := PresetBytes(PresetDefaultSSO)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) == 0 {
		t.Fatal("恢复嵌入文件系统后资料包预设应可读")
	}
}
