package packs

import (
	"bytes"
	"os"
	"testing"
)

func TestEmbeddedPackPresetsMatchConfigsOnDisk(t *testing.T) {
	for _, id := range PresetIDs() {
		name, err := PresetFileName(id)
		if err != nil {
			t.Fatal(err)
		}
		embedded, err := PresetBytes(id)
		if err != nil {
			t.Fatal(err)
		}
		disk, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(embedded, disk) {
			t.Fatalf("%s 嵌入字节与磁盘文件不一致", name)
		}
	}
}

func TestUnknownPackPresetIsRejected(t *testing.T) {
	if _, err := PresetFileName("scheme-a"); err == nil {
		t.Fatal("未知资料包预设应拒绝")
	}
	if _, err := PresetBytes(""); err == nil {
		t.Fatal("空资料包预设应拒绝")
	}
}
