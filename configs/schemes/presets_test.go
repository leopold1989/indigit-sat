package schemes

import (
	"bytes"
	"os"
	"testing"
)

func TestEmbeddedPresetsMatchConfigsOnDisk(t *testing.T) {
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
