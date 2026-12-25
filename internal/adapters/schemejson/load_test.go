package schemejson

import (
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestWhitespaceChangesSourceHashOnly(t *testing.T) {
	raw, err := os.ReadFile("../../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	s1, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	s2, err := Decode(append(append([]byte{}, raw...), '\n'))
	if err != nil {
		t.Fatal(err)
	}
	id1, _, err := core.Identity(s1)
	if err != nil {
		t.Fatal(err)
	}
	id2, _, err := core.Identity(s2)
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 {
		t.Fatal("尾部换行不应改变冻结身份")
	}
	if core.HashBytes(raw) == core.HashBytes(append(append([]byte{}, raw...), '\n')) {
		t.Fatal("尾部换行应改变源文件哈希")
	}
}

func TestBusLoadRecordIsNotASchemeInput(t *testing.T) {
	raw, err := os.ReadFile("../../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if plain.Assumptions.RecordedBusLoadW != nil {
		t.Fatal("默认方案不应带 bus_load_w 记录")
	}
	inserted := strings.Replace(string(raw), `"sunlit_load_w"`, `"bus_load_w": {"value": 30, "unit": "W", "source": "simulated"}, "sunlit_load_w"`, 1)
	recorded, err := Decode([]byte(inserted))
	if err != nil {
		t.Fatal(err)
	}
	if recorded.Assumptions.RecordedBusLoadW == nil || recorded.Assumptions.RecordedBusLoadW.Value != 30 || recorded.Assumptions.RecordedBusLoadW.Source != "simulated" {
		t.Fatalf("记录 = %+v", recorded.Assumptions.RecordedBusLoadW)
	}
	left, _, err := core.Identity(plain)
	if err != nil {
		t.Fatal(err)
	}
	right, canonical, err := core.Identity(recorded)
	if err != nil {
		t.Fatal(err)
	}
	if left != right {
		t.Fatalf("一致性记录改变了冻结身份: %s %s", left, right)
	}
	if strings.Contains(string(canonical), `"bus_load_w"`) {
		t.Fatal("bus_load_w 记录进入了冻结身份")
	}
	mismatch := strings.Replace(inserted, `"value": 30, "unit": "W", "source": "simulated"`, `"value": 31, "unit": "W", "source": "simulated"`, 1)
	decoded, err := Decode([]byte(mismatch))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Assumptions.RecordedBusLoadW == nil || decoded.Assumptions.RecordedBusLoadW.Value != 31 {
		t.Fatal("不一致的记录应先被读入，再在运行时拒绝")
	}
}

func TestSixUPresetsDecode(t *testing.T) {
	for _, path := range []string{
		"../../../configs/schemes/scheme-6u-dd.json",
		"../../../configs/schemes/scheme-6u-am.json",
	} {
		s, hash, err := Load(path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if hash == "" {
			t.Fatalf("%s 源哈希为空", path)
		}
		if s.ScientificStatus != "unverified" || s.OutputMarking != "simulated" {
			t.Fatalf("%s 标记 = %s %s", path, s.ScientificStatus, s.OutputMarking)
		}
		if s.Orbit.NodalLocalTimeH.NodeKind != "ltan" {
			t.Fatalf("%s node_kind = %s", path, s.Orbit.NodalLocalTimeH.NodeKind)
		}
		if !strings.Contains(s.Note, "不是任何真实型号的飞行遥测") {
			t.Fatalf("%s 说明没有写明不是飞行遥测", path)
		}
	}
}

func TestRejectsPendingAndLTDN(t *testing.T) {
	raw, err := os.ReadFile("../../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"pending", "ltdn", "LTAN"} {
		bad := strings.Replace(string(raw), `"node_kind": "ltan"`, `"node_kind": "`+kind+`"`, 1)
		if _, err := Decode([]byte(bad)); err == nil {
			t.Fatalf("文件中的 %s 应被拒绝", kind)
		}
	}
}
