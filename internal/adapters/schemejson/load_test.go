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

func TestRejectsLTANInFile(t *testing.T) {
	raw, err := os.ReadFile("../../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(raw), `"node_kind": "pending"`, `"node_kind": "ltan"`, 1)
	if _, err := Decode([]byte(bad)); err == nil {
		t.Fatal("文件中的 ltan 应被拒绝")
	}
}
