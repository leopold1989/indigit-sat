package application

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestSupportedInitSchemeFromValuesListsCanonicalNamesAndAliases(t *testing.T) {
	got := SupportedInitSchemeFromValues()
	want := []string{
		schemes.PresetSchemeA, "a",
		schemes.PresetSchemeB, "b",
		schemes.PresetScheme6UDD, "6u-dd",
		schemes.PresetScheme6UAM, "6u-am",
		schemes.PresetScheme3UDD, "3u-dd",
		schemes.PresetScheme3UAM, "3u-am",
	}
	if len(got) != len(want) {
		t.Fatalf("取值数 = %d, want %d: %v", len(got), len(want), got)
	}
	for i, name := range want {
		if got[i] != name {
			t.Fatalf("第 %d 项 = %s, want %s", i, got[i], name)
		}
		resolved, err := ResolveInitSchemeFrom(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if resolved != schemes.PresetIDs()[i/2] {
			t.Fatalf("%s 规范名 = %s, want %s", name, resolved, schemes.PresetIDs()[i/2])
		}
	}
}

func TestInitSchemeWritesValidatedCloneAndKeepsHonesty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "clone.json")
	result, err := InitScheme(path, false, InitSchemeRequest{From: "b", ID: "lab-b", Name: "实验室方案 B"})
	if err != nil {
		t.Fatal(err)
	}
	if result.From != schemes.PresetSchemeB || result.SchemeID != "lab-b" || result.Name != "实验室方案 B" {
		t.Fatalf("结果 = %+v", result)
	}
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(written, result.JSON) {
		t.Fatal("写出字节与生成结果不一致")
	}
	scheme, err := schemejson.Decode(written)
	if err != nil {
		t.Fatal(err)
	}
	if err := core.Validate(scheme); err != nil {
		t.Fatal(err)
	}
	if scheme.OutputMarking != core.OutputMarkingSimulated || scheme.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("诚实标记 = %s %s", scheme.OutputMarking, scheme.ScientificStatus)
	}
	text := FormatInitSchemeSummary(result)
	for _, want := range []string{"simulated", "unverified", "SAT-REQ-007: not_satisfied", "Stage F: not_met"} {
		if !strings.Contains(text, want) {
			t.Fatalf("摘要缺少 %q\n%s", want, text)
		}
	}
	if FormatInitSchemeSummary(nil) != "" {
		t.Fatal("空结果摘要应为空")
	}
}

func TestInitSchemeGenerateOrWriteFailureLeavesNoFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing.json")
	if _, err := InitScheme(path, false, InitSchemeRequest{From: "unknown"}); err == nil {
		t.Fatal("未知模板应失败")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("生成失败时不应留下文件")
	}

	result, err := GenerateInitScheme(InitSchemeRequest{From: "scheme-a"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InitScheme(path, false, InitSchemeRequest{From: "scheme-a"}); err == nil {
		t.Fatal("已存在目标应拒绝覆盖")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "keep\n" {
		t.Fatal("拒绝覆盖后原文件被改动")
	}

	if err := WriteInitScheme("", false, result); err == nil {
		t.Fatal("空路径应拒绝")
	}
	if err := WriteInitScheme(filepath.Join(dir, "empty.json"), false, nil); err == nil {
		t.Fatal("空结果应拒绝")
	}
	if err := WriteInitScheme(filepath.Join(dir, "empty.json"), false, &InitSchemeResult{}); err == nil {
		t.Fatal("空 JSON 应拒绝")
	}
}

func TestRewriteInitSchemeJSONRejectsMalformedObjectsAndMissingKeys(t *testing.T) {
	raw, err := schemes.PresetBytes(schemes.PresetSchemeA)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := rewriteInitSchemeJSON([]byte("[]"), "id", ""); err == nil || !strings.Contains(err.Error(), "必须是对象") {
		t.Fatalf("数组应拒绝: %v", err)
	}
	if _, err := rewriteInitSchemeJSON([]byte("{"), "id", ""); err == nil {
		t.Fatal("截断 JSON 应拒绝")
	}
	if _, err := rewriteInitSchemeJSON(append(append([]byte(nil), raw...), []byte("\n{}")...), "id", ""); err == nil || !strings.Contains(err.Error(), "多余内容") {
		t.Fatalf("多余内容应拒绝: %v", err)
	}

	withoutID := bytes.Replace(raw, []byte(`"id"`), []byte(`"xid"`), 1)
	if _, err := rewriteInitSchemeJSON(withoutID, "new-id", ""); err == nil || !strings.Contains(err.Error(), "缺少 id") {
		t.Fatalf("缺少 id 应拒绝: %v", err)
	}
	withoutName := bytes.Replace(raw, []byte(`"name"`), []byte(`"xname"`), 1)
	if _, err := rewriteInitSchemeJSON(withoutName, "", "新名称"); err == nil || !strings.Contains(err.Error(), "缺少 name") {
		t.Fatalf("缺少 name 应拒绝: %v", err)
	}

	rewritten, err := rewriteInitSchemeJSON(raw, "clone-a", "克隆 A")
	if err != nil {
		t.Fatal(err)
	}
	scheme, err := schemejson.Decode(rewritten)
	if err != nil {
		t.Fatal(err)
	}
	if scheme.ID != "clone-a" || scheme.Name != "克隆 A" {
		t.Fatalf("改写结果 = %s %s", scheme.ID, scheme.Name)
	}
	if !bytes.HasSuffix(rewritten, []byte("\n")) {
		t.Fatal("改写结果缺少末尾换行")
	}
}

func TestEnsureTrailingNewlineAndOrderedJSONBoundaries(t *testing.T) {
	if got := ensureTrailingNewline(nil); !bytes.Equal(got, []byte{'\n'}) {
		t.Fatalf("空输入 = %q", got)
	}
	already := []byte("{\"id\":\"a\"}\n")
	got := ensureTrailingNewline(already)
	if !bytes.Equal(got, already) {
		t.Fatalf("已有换行被改写: %q", got)
	}
	got[0] = 'x'
	if already[0] != '{' {
		t.Fatal("ensureTrailingNewline 应返回副本")
	}
	added := ensureTrailingNewline([]byte("{\"id\":\"a\"}"))
	if !bytes.Equal(added, []byte("{\"id\":\"a\"}\n")) {
		t.Fatalf("补换行 = %q", added)
	}

	if _, err := parseOrderedJSONObject([]byte("")); err == nil {
		t.Fatal("空 JSON 应拒绝")
	}
	if _, err := parseOrderedJSONObject([]byte(`{"id":`)); err == nil {
		t.Fatal("缺值对象应拒绝")
	}
	if _, err := parseOrderedJSONObject([]byte(`{"id":"a"`)); err == nil {
		t.Fatal("未闭合对象应拒绝")
	}

	if got := compactJSON([]byte("{")); string(got) != "{" {
		t.Fatalf("无法压缩时应保留原文: %q", got)
	}
	if got := compactJSON([]byte("{\n  \"id\": \"a\"\n}")); string(got) != `{"id":"a"}` {
		t.Fatalf("压缩结果 = %q", got)
	}

	encoded, err := marshalJSONString("方案 <A>")
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `"方案 <A>"` {
		t.Fatalf("字符串编码 = %s", encoded)
	}
}
