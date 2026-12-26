package schemejson

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	schemeAIdentity = "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"
	schemeBIdentity = "fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"
)

func TestLoadReadsValidatedSchemeAndSourceHash(t *testing.T) {
	path := "../../../configs/schemes/scheme-a.json"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, hash, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if hash != core.HashBytes(raw) {
		t.Fatalf("源哈希 %s, 文件字节哈希 %s", hash, core.HashBytes(raw))
	}
	decoded, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != decoded.ID || got.Name != decoded.Name {
		t.Fatalf("Load 与 Decode 方案不一致: %+v %+v", got, decoded)
	}
	if got.ScientificStatus != "unverified" || got.OutputMarking != "simulated" {
		t.Fatalf("诚实标记 = %s %s", got.ScientificStatus, got.OutputMarking)
	}
	if got.Orbit.NodalLocalTimeH.NodeKind != "ltan" {
		t.Fatalf("node_kind = %s", got.Orbit.NodalLocalTimeH.NodeKind)
	}
	id, _, err := core.Identity(got)
	if err != nil {
		t.Fatal(err)
	}
	if id != schemeAIdentity {
		t.Fatalf("方案 A 冻结身份漂移: %s", id)
	}

	b, bHash, err := Load("../../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	if bHash == "" || bHash == hash {
		t.Fatalf("方案 B 源哈希应独立: %s", bHash)
	}
	bID, _, err := core.Identity(b)
	if err != nil {
		t.Fatal(err)
	}
	if bID != schemeBIdentity {
		t.Fatalf("方案 B 冻结身份漂移: %s", bID)
	}
	if b.ScientificStatus != "unverified" || b.OutputMarking != "simulated" {
		t.Fatalf("方案 B 诚实标记 = %s %s", b.ScientificStatus, b.OutputMarking)
	}
}

func TestLoadRejectsMissingFileAndInvalidContents(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-scheme.json")
	got, hash, err := Load(missing)
	if err == nil {
		t.Fatal("缺失文件应拒绝")
	}
	if !os.IsNotExist(err) {
		t.Fatalf("缺失文件错误 = %v", err)
	}
	if hash != "" || got.ID != "" {
		t.Fatalf("失败时不应返回方案或哈希: %+v %s", got, hash)
	}

	dir := t.TempDir()
	badPath := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(badPath, []byte(`{"schema":`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, hash, err = Load(badPath)
	if err == nil {
		t.Fatal("畸形 JSON 文件应拒绝")
	}
	if !strings.Contains(err.Error(), "JSON 无法解析") {
		t.Fatalf("畸形 JSON 错误 = %v", err)
	}
	if hash != "" || got.ID != "" {
		t.Fatalf("解析失败时不应返回方案或哈希: %+v %s", got, hash)
	}

	invalidPath := filepath.Join(dir, "invalid-scheme.json")
	if err := os.WriteFile(invalidPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(invalidPath); err == nil {
		t.Fatal("空对象文件应在校验阶段拒绝")
	}
}

func TestDecodeRejectsUnknownFieldsTrailingJSONAndBrokenContracts(t *testing.T) {
	raw, err := os.ReadFile("../../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}

	unknown := strings.Replace(string(raw), `"id": "scheme-a"`, `"id": "scheme-a", "unexpected_field": true`, 1)
	if _, err := Decode([]byte(unknown)); err == nil {
		t.Fatal("未知字段应拒绝")
	} else if !strings.Contains(err.Error(), "JSON 无法解析") {
		t.Fatalf("未知字段错误 = %v", err)
	}

	for _, extra := range [][]byte{
		append(append([]byte{}, raw...), []byte("\n{}")...),
		append(append([]byte{}, raw...), []byte("\nnull")...),
		append(append([]byte{}, raw...), []byte(" true")...),
		append(append([]byte{}, raw...), []byte("\n[]")...),
	} {
		if _, err := Decode(extra); err == nil {
			t.Fatalf("尾随内容应拒绝: %q", extra[len(raw):])
		} else if !strings.Contains(err.Error(), "JSON 含有多余内容") {
			t.Fatalf("尾随内容错误 = %v", err)
		}
	}

	if _, err := Decode([]byte(`[]`)); err == nil {
		t.Fatal("数组根应拒绝")
	}
	if _, err := Decode([]byte(`null`)); err == nil {
		t.Fatal("null 根应拒绝")
	}
	if _, err := Decode([]byte(``)); err == nil {
		t.Fatal("空字节应拒绝")
	}

	km := strings.Replace(string(raw), `"unit": "m"`, `"unit": "km"`, 1)
	if _, err := Decode([]byte(km)); err == nil {
		t.Fatal("km 单位应拒绝")
	}

	measured := strings.Replace(string(raw), `"scientific_status": "unverified"`, `"scientific_status": "measured"`, 1)
	if _, err := Decode([]byte(measured)); err == nil {
		t.Fatal("非 unverified 科学状态应拒绝")
	}

	plain, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := core.Identity(plain)
	if err != nil {
		t.Fatal(err)
	}
	if id != schemeAIdentity {
		t.Fatalf("Decode 后方案 A 冻结身份漂移: %s", id)
	}
}
