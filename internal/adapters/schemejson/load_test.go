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
