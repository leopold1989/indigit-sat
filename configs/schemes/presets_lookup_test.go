package schemes

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestPresetLookupRejectsUnknownAndMalformedIDs(t *testing.T) {
	unknown := []string{
		"",
		"scheme-c",
		"scheme-A",
		"a",
		"scheme-a.json",
		"preset:scheme-a",
		"../scheme-a",
		"scheme-6u-dd ",
		" SCHEME-A",
		"scheme-6u",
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
			if !strings.Contains(err.Error(), "未知预设") {
				t.Fatalf("错误 = %v", err)
			}
			raw, err := PresetBytes(id)
			if err == nil {
				t.Fatalf("PresetBytes(%q) 应拒绝, got %d bytes", id, len(raw))
			}
			if raw != nil {
				t.Fatalf("失败时字节应为空, got %d bytes", len(raw))
			}
			if !strings.Contains(err.Error(), "未知预设") {
				t.Fatalf("PresetBytes 错误 = %v", err)
			}
		})
	}
}

func TestPresetLookupReturnsCanonicalNamesAndIndependentCopies(t *testing.T) {
	ids := PresetIDs()
	want := []string{PresetSchemeA, PresetSchemeB, PresetScheme6UDD, PresetScheme6UAM, PresetScheme3UDD, PresetScheme3UAM}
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
		if name != id+".json" {
			t.Fatalf("%s 文件名 = %q", id, name)
		}
	}

	ids[0] = "mutated"
	if got := PresetIDs(); got[0] != PresetSchemeA {
		t.Fatalf("PresetIDs 被调用方改写: %v", got)
	}

	raw, err := PresetBytes(PresetSchemeA)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("scheme-a 嵌入字节为空")
	}
	original := append([]byte(nil), raw...)
	raw[0] ^= 0xff
	again, err := PresetBytes(PresetSchemeA)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, original) {
		t.Fatal("PresetBytes 返回切片与嵌入原文共享底层数组")
	}
	disk, err := os.ReadFile("scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, disk) {
		t.Fatal("改写返回切片后再次读取与磁盘不一致")
	}
}

func TestEmbeddedPresetsKeepUnverifiedSimulatedHonesty(t *testing.T) {
	for _, id := range PresetIDs() {
		t.Run(id, func(t *testing.T) {
			raw, err := PresetBytes(id)
			if err != nil {
				t.Fatal(err)
			}
			var doc struct {
				ID               string `json:"id"`
				ScientificStatus string `json:"scientific_status"`
				OutputMarking    string `json:"output_marking"`
				Orbit            struct {
					NodalLocalTimeH struct {
						NodeKind string `json:"node_kind"`
						Source   string `json:"source"`
					} `json:"nodal_local_time_h"`
				} `json:"orbit"`
			}
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			if doc.ID != id {
				t.Fatalf("id = %q, want %q", doc.ID, id)
			}
			if doc.ScientificStatus != "unverified" {
				t.Fatalf("%s scientific_status = %q", id, doc.ScientificStatus)
			}
			if doc.OutputMarking != "simulated" {
				t.Fatalf("%s output_marking = %q", id, doc.OutputMarking)
			}
			if doc.Orbit.NodalLocalTimeH.NodeKind != "ltan" {
				t.Fatalf("%s node_kind = %q", id, doc.Orbit.NodalLocalTimeH.NodeKind)
			}
			if doc.Orbit.NodalLocalTimeH.Source != "assumed" {
				t.Fatalf("%s LTAN source = %q", id, doc.Orbit.NodalLocalTimeH.Source)
			}
		})
	}
}
