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

func TestEmbeddedPresetsStaySyncedWithConfigs(t *testing.T) {
	for _, id := range schemes.PresetIDs() {
		embedded, err := schemes.PresetBytes(id)
		if err != nil {
			t.Fatal(err)
		}
		disk, err := os.ReadFile(filepath.Join("..", "..", "configs", "schemes", id+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(embedded, disk) {
			t.Fatalf("%s 嵌入模板与 configs/schemes 不同步", id)
		}
	}
}

func TestGenerateInitSchemeDefaultAndAliases(t *testing.T) {
	cases := []struct {
		from string
		want string
	}{
		{"", "scheme-a"},
		{"scheme-a", "scheme-a"},
		{"a", "scheme-a"},
		{"scheme-b", "scheme-b"},
		{"b", "scheme-b"},
		{"scheme-6u-dd", "scheme-6u-dd"},
		{"6u-dd", "scheme-6u-dd"},
		{"scheme-6u-am", "scheme-6u-am"},
		{"6u-am", "scheme-6u-am"},
	}
	for _, item := range cases {
		result, err := GenerateInitScheme(InitSchemeRequest{From: item.from})
		if err != nil {
			t.Fatalf("%s: %v", item.from, err)
		}
		if result.From != item.want {
			t.Fatalf("%s 规范名 = %s, want %s", item.from, result.From, item.want)
		}
		if _, err := schemejson.Decode(result.JSON); err != nil {
			t.Fatalf("%s 生成结果无法 Decode: %v", item.from, err)
		}
		if !bytes.HasSuffix(result.JSON, []byte("\n")) {
			t.Fatalf("%s 缺少末尾换行", item.from)
		}
	}
}

func TestGenerateInitSchemeUnknownFrom(t *testing.T) {
	_, err := GenerateInitScheme(InitSchemeRequest{From: "scheme-unknown"})
	if err == nil {
		t.Fatal("未知 --from 应失败")
	}
	if !strings.Contains(err.Error(), "scheme-a") || !strings.Contains(err.Error(), "scheme-6u-am") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateInitSchemeKeepsBaselineIdentity(t *testing.T) {
	a, err := GenerateInitScheme(InitSchemeRequest{From: "scheme-a"})
	if err != nil {
		t.Fatal(err)
	}
	if a.FrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("方案 A 冻结身份 = %s", a.FrozenIdentity)
	}
	disk, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.JSON, disk) {
		t.Fatal("未改 id/name 时应保留方案 A 预设原文")
	}

	b, err := GenerateInitScheme(InitSchemeRequest{From: "scheme-b"})
	if err != nil {
		t.Fatal(err)
	}
	if b.FrozenIdentity != validateSchemeBIdentity {
		t.Fatalf("方案 B 冻结身份 = %s", b.FrozenIdentity)
	}
}

func TestGenerateInitSchemeOverridesIDAndName(t *testing.T) {
	result, err := GenerateInitScheme(InitSchemeRequest{
		From: "scheme-a",
		ID:   "my-scheme",
		Name: "我的方案",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.SchemeID != "my-scheme" || result.Name != "我的方案" {
		t.Fatalf("覆盖结果 = %#v", result)
	}
	scheme, err := schemejson.Decode(result.JSON)
	if err != nil {
		t.Fatal(err)
	}
	if scheme.ID != "my-scheme" || scheme.Name != "我的方案" {
		t.Fatalf("解码结果 id=%s name=%s", scheme.ID, scheme.Name)
	}
	if scheme.Orbit.AltitudeM.Value != 500000 {
		t.Fatalf("其余参数被改写: altitude=%v", scheme.Orbit.AltitudeM.Value)
	}
	if result.FrozenIdentity == validateSchemeAIdentity {
		t.Fatal("改 id 后冻结身份应变化")
	}
	if !bytes.Contains(result.JSON, []byte("\n  \"id\": \"my-scheme\"")) {
		t.Fatalf("写出 JSON 不是 2 空格缩进\n%s", result.JSON)
	}
}

func TestGenerateInitSchemeRejectsInvalidID(t *testing.T) {
	_, err := GenerateInitScheme(InitSchemeRequest{From: "scheme-a", ID: " bad"})
	if err == nil {
		t.Fatal("非法 --id 应失败")
	}
	if !strings.Contains(err.Error(), "id") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateInitSchemeDeterministic(t *testing.T) {
	req := InitSchemeRequest{From: "6u-dd", ID: "clone-6u", Name: "克隆 6U"}
	first, err := GenerateInitScheme(req)
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateInitScheme(req)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.JSON, second.JSON) {
		t.Fatal("重复生成不是逐字节一致")
	}
	if first.SourceSHA256 != second.SourceSHA256 || first.FrozenIdentity != second.FrozenIdentity {
		t.Fatal("重复生成的哈希不一致")
	}
}

func TestWriteInitSchemeRefusesOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "scheme.json")
	original := []byte("keep-me\n")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := GenerateInitScheme(InitSchemeRequest{From: "scheme-a"})
	if err != nil {
		t.Fatal(err)
	}
	err = WriteInitScheme(path, false, result)
	if err == nil {
		t.Fatal("已存在文件应拒绝覆盖")
	}
	if !strings.Contains(err.Error(), "拒绝覆盖") {
		t.Fatalf("error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatal("拒绝覆盖后原文件被改动")
	}

	if err := WriteInitScheme(path, true, result); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, result.JSON) {
		t.Fatal("--force 后内容未更新")
	}
}

func TestWriteInitSchemeMissingParentDir(t *testing.T) {
	result, err := GenerateInitScheme(InitSchemeRequest{From: "scheme-a"})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "missing", "scheme.json")
	err = WriteInitScheme(path, false, result)
	if err == nil {
		t.Fatal("父目录不存在应失败")
	}
	if !strings.Contains(err.Error(), "目录不存在") {
		t.Fatalf("error = %v", err)
	}
}

func TestFormatInitSchemeSummaryHonestyAndNoAbsPath(t *testing.T) {
	result, err := GenerateInitScheme(InitSchemeRequest{From: "scheme-a", ID: "demo", Name: "演示"})
	if err != nil {
		t.Fatal(err)
	}
	text := FormatInitSchemeSummary(result)
	for _, want := range []string{
		"方案文件已写出",
		"模板来源: scheme-a",
		"方案 ID: demo",
		"名称: 演示",
		result.SourceSHA256,
		result.FrozenIdentity,
		"simulated",
		"unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("摘要缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "/tmp/") || strings.Contains(text, "/agent/") {
		t.Fatal("摘要含有绝对磁盘路径")
	}
}

func TestGenerateInitSchemeAllPresetsValidateAndRun(t *testing.T) {
	for _, id := range schemes.PresetIDs() {
		result, err := GenerateInitScheme(InitSchemeRequest{From: id, ID: id + "-clone", Name: id + " 克隆"})
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		scheme, err := schemejson.Decode(result.JSON)
		if err != nil {
			t.Fatal(err)
		}
		if err := core.Validate(scheme); err != nil {
			t.Fatal(err)
		}
		if _, err := Run(scheme, strings.TrimPrefix(result.SourceSHA256, "sha256:")); err != nil {
			t.Fatalf("%s Run 失败: %v", id, err)
		}
	}
}
