package schemes

import (
	"embed"
	"strings"
	"testing"
)

func TestPresetBytesRejectsMissingEmbeddedSchemeFile(t *testing.T) {
	old := presetFS
	presetFS = embed.FS{}
	defer func() { presetFS = old }()

	raw, err := PresetBytes(PresetSchemeA)
	if err == nil {
		t.Fatal("空嵌入文件系统应拒绝读取方案预设")
	}
	if raw != nil {
		t.Fatalf("失败时字节应为空, got %d bytes", len(raw))
	}
	if !strings.Contains(err.Error(), "无法读取嵌入预设") {
		t.Fatalf("错误 = %v", err)
	}

	presetFS = old
	again, err := PresetBytes(PresetSchemeA)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) == 0 {
		t.Fatal("恢复嵌入文件系统后方案预设应可读")
	}
}
