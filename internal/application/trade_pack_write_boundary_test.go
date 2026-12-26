package application

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/packs"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestSupportedTradePackPresetsListsDefaultAnd6U(t *testing.T) {
	got := SupportedTradePackPresets()
	want := packs.PresetIDs()
	if len(got) != 3 || got[0] != packs.PresetDefaultSSO || got[1] != packs.Preset6USSO || got[2] != packs.Preset3USSO {
		t.Fatalf("资料包预设 = %v, want %v", got, want)
	}
	for _, id := range got {
		resolved, err := ResolveTradePackPreset(id)
		if err != nil {
			t.Fatal(err)
		}
		if resolved != id {
			t.Fatalf("%s 规范名 = %s", id, resolved)
		}
	}
	if _, err := ResolveTradePackPreset(" "); err == nil {
		t.Fatal("空白 preset 应拒绝")
	}
}

func TestTradePackPresetRefErrorUnwrapsInputError(t *testing.T) {
	var nilErr *TradePackPresetRefError
	if nilErr.Error() != "preset: 方案引用不合法" {
		t.Fatalf("空错误文本 = %q", nilErr.Error())
	}
	if nilErr.Unwrap() != nil {
		t.Fatal("空错误 Unwrap 应为空")
	}
	empty := &TradePackPresetRefError{}
	if empty.Error() != "preset: 方案引用不合法" {
		t.Fatalf("无内层错误文本 = %q", empty.Error())
	}
	if unwrapped := empty.Unwrap(); unwrapped != nil {
		var input *core.InputError
		if !errors.As(unwrapped, &input) || input != nil {
			t.Fatalf("无内层错误 Unwrap = %v", unwrapped)
		}
	}

	_, _, err := parseTradePackPresetSchemeRef("compare.a", "preset:")
	if err == nil {
		t.Fatal("空预设名应拒绝")
	}
	if !IsTradePackPresetRefError(err) {
		t.Fatalf("类型 = %T", err)
	}
	var wrapped *TradePackPresetRefError
	if !errors.As(err, &wrapped) {
		t.Fatal("应能 As 到 TradePackPresetRefError")
	}
	inner := wrapped.Unwrap()
	if inner == nil {
		t.Fatal("Unwrap 应返回内层 InputError")
	}
	var input *core.InputError
	if !errors.As(inner, &input) || input.Path != "compare.a" {
		t.Fatalf("内层错误 = %v", inner)
	}
	if !strings.Contains(err.Error(), "preset:") {
		t.Fatalf("错误文本 = %v", err)
	}
}

func TestWriteTradePackRejectsEmptyExistingAndIllegalNames(t *testing.T) {
	pack := TradePack{Files: []TradePackFile{{Name: "note.txt", Bytes: []byte("ok\n")}}}

	if err := WriteTradePack("  ", pack); err == nil {
		t.Fatal("空输出目录应拒绝")
	}
	if err := WriteTradePack(t.TempDir(), TradePack{}); err == nil || !strings.Contains(err.Error(), "没有可写出的产物") {
		t.Fatalf("空产物应拒绝: %v", err)
	}

	filePath := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteTradePack(filePath, pack); err == nil || !strings.Contains(err.Error(), "不是目录") {
		t.Fatalf("文件路径应拒绝: %v", err)
	}

	emptyDir := filepath.Join(t.TempDir(), "empty-pack")
	if err := os.Mkdir(emptyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteTradePack(emptyDir, pack); err != nil {
		t.Fatalf("空目录应允许写出: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(emptyDir, "note.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "ok\n" {
		t.Fatalf("写出内容 = %q", got)
	}

	created := filepath.Join(t.TempDir(), "new-pack")
	illegal := TradePack{Files: []TradePackFile{{Name: "../escape.txt", Bytes: []byte("no")}}}
	if err := WriteTradePack(created, illegal); err == nil || !strings.Contains(err.Error(), "文件名不合法") {
		t.Fatalf("非法文件名应拒绝: %v", err)
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Fatal("失败时应删除本次新建的输出目录")
	}

	parentFile := filepath.Join(t.TempDir(), "parent")
	if err := os.WriteFile(parentFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteTradePack(filepath.Join(parentFile, "child"), pack); err == nil {
		t.Fatal("父路径是文件时应无法创建输出目录")
	}
}

func TestWriteTradePackCleansCreatedDirWhenWriteFails(t *testing.T) {
	pack := TradePack{Files: []TradePackFile{
		{Name: "keep.txt", Bytes: []byte("keep\n")},
		{Name: ".", Bytes: []byte("no\n")},
	}}

	existing := filepath.Join(t.TempDir(), "existing-empty")
	if err := os.Mkdir(existing, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteTradePack(existing, pack); err == nil {
		t.Fatal("把目录本身当产物名时应写出失败")
	}
	if _, err := os.Stat(filepath.Join(existing, "keep.txt")); !os.IsNotExist(err) {
		t.Fatal("写出失败时应清掉本次已写文件")
	}
	info, err := os.Stat(existing)
	if err != nil || !info.IsDir() {
		t.Fatal("原先就存在的输出目录不应被删掉")
	}

	created := filepath.Join(t.TempDir(), "created-pack")
	if err := WriteTradePack(created, pack); err == nil {
		t.Fatal("新建目录写出失败应返回错误")
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Fatal("新建目录写出失败时应删除该目录")
	}
}

func TestPresetTradePackAccessLoadsSummarizesAndDiffs(t *testing.T) {
	access := newPresetTradePackAccess()
	loaded, err := access.load("scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.scheme.ID != "scheme-a" || loaded.hash == "" || loaded.identity == "" {
		t.Fatalf("加载结果 = %+v", loaded)
	}
	again, err := access.load("  scheme-a.json  ")
	if err != nil {
		t.Fatal(err)
	}
	if again.identity != loaded.identity {
		t.Fatal("同一预设应命中缓存身份")
	}
	if _, err := access.load(""); err == nil {
		t.Fatal("空引用应拒绝")
	}
	if _, err := access.load("custom.json"); err == nil {
		t.Fatal("非嵌入方案应拒绝")
	}

	summary, err := access.summarize("scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	if summary.SchemeID != "scheme-b" || summary.Source != "scheme-b.json" {
		t.Fatalf("摘要 = %s %s", summary.SchemeID, summary.Source)
	}
	if summary.Honesty.OutputMarking != "simulated" || summary.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("摘要诚实标记 = %#v", summary.Honesty)
	}
	if _, err := access.summarize("missing.json"); err == nil {
		t.Fatal("未知摘要引用应拒绝")
	}

	diff, err := access.diff("scheme-a.json", "scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	if diff.Base.Path != "scheme-a.json" || diff.Head.Path != "scheme-b.json" {
		t.Fatalf("差异路径 = %s %s", diff.Base.Path, diff.Head.Path)
	}
	if diff.Honesty.SatReq007 != SatReq007NotSatisfied || diff.Honesty.StageF != StageFNotMet {
		t.Fatalf("差异诚实边界 = %#v", diff.Honesty)
	}
	if _, err := access.diff("scheme-a.json", "nope.json"); err == nil {
		t.Fatal("未知差异引用应拒绝")
	}
	if _, err := access.diff("nope.json", "scheme-b.json"); err == nil {
		t.Fatal("未知基线引用应拒绝")
	}
}

func TestBuildTradePackRejectsEmptySpecAndMissingFile(t *testing.T) {
	if _, err := BuildTradePackWithPorts("  ", "", Ports{}); err == nil {
		t.Fatal("空端口或空清单应拒绝")
	}
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildTradePackWithPorts("  ", "", ports); err == nil {
		t.Fatal("空清单路径应拒绝")
	}
	if _, err := BuildTradePack(filepath.Join(t.TempDir(), "missing.json"), ""); err == nil {
		t.Fatal("缺失清单应拒绝")
	}
	if _, err := ParseTradePackSpec([]byte(`{"title":"x","compare":{"a":"a.json","b":"b.json"}}{}`)); err == nil || !strings.Contains(err.Error(), "多余内容") {
		t.Fatalf("多余 JSON 应拒绝: %v", err)
	}
	if _, err := RunTradePackWithPorts("missing.json", "", t.TempDir(), Ports{}); err == nil {
		t.Fatal("空端口写出应拒绝")
	}
}
