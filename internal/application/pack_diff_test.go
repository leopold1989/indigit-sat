package application

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestDiffTradePacksIdenticalDefaultPack(t *testing.T) {
	dir := writePresetTradePack(t, "default-sso")
	before := snapshotTradePackDir(t, dir)
	report, err := DiffTradePacks(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Identical {
		t.Fatalf("相同目录应 identical: %#v", report)
	}
	if report.AArtifactCount != 13 || report.BArtifactCount != 13 {
		t.Fatalf("默认资料包产物数 = %d / %d，期望 13", report.AArtifactCount, report.BArtifactCount)
	}
	if report.AddedCount != 0 || report.RemovedCount != 0 || report.ChangedCount != 0 {
		t.Fatalf("相同目录不应有差异: %#v", report)
	}
	if report.UnchangedCount != 13 {
		t.Fatalf("unchanged_count = %d", report.UnchangedCount)
	}
	if report.ATotalBytes != report.BTotalBytes || report.DeltaBytes != 0 {
		t.Fatalf("字节汇总 = %d / %d / %d", report.ATotalBytes, report.BTotalBytes, report.DeltaBytes)
	}
	if report.ATitle != report.BTitle || report.ASpecSHA256 != report.BSpecSHA256 || report.AManifestSHA256 != report.BManifestSHA256 {
		t.Fatalf("相同目录元数据应一致: %#v", report)
	}
	if report.ATitle != "默认太阳同步轨道权衡资料包" {
		t.Fatalf("标题 = %s", report.ATitle)
	}
	for _, entry := range report.Entries {
		if entry.Status != TradePackDiffUnchanged {
			t.Fatalf("%s 状态 = %s", entry.Path, entry.Status)
		}
	}
	assertPackDiffSorted(t, report)
	assertPackDiffHonesty(t, report)
	assertTradePackDirUnchanged(t, dir, before)
}

func TestDiffTradePacksDefaultSSOVs6USSO(t *testing.T) {
	dirA := writePresetTradePack(t, "default-sso")
	dirB := writePresetTradePack(t, "6u-sso")
	beforeA := snapshotTradePackDir(t, dirA)
	beforeB := snapshotTradePackDir(t, dirB)
	report, err := DiffTradePacks(dirA, dirB)
	if err != nil {
		t.Fatal(err)
	}
	if report.Identical {
		t.Fatal("default-sso 与 6u-sso 不应 identical")
	}
	if report.ATitle == report.BTitle {
		t.Fatalf("两侧标题不应相同: %s", report.ATitle)
	}
	if report.ATitle != "默认太阳同步轨道权衡资料包" || report.BTitle != "6U 太阳同步轨道权衡资料包" {
		t.Fatalf("标题 = %s / %s", report.ATitle, report.BTitle)
	}
	if report.ASpecSHA256 == report.BSpecSHA256 {
		t.Fatal("两侧 spec_sha256 不应相同")
	}
	if report.AManifestSHA256 == report.BManifestSHA256 {
		t.Fatal("两侧 manifest_sha256 不应相同")
	}
	if report.AArtifactCount != 13 || report.BArtifactCount != 13 {
		t.Fatalf("产物数 = %d / %d", report.AArtifactCount, report.BArtifactCount)
	}
	if report.ChangedCount == 0 {
		t.Fatal("跨模板对比应检出 changed 产物")
	}
	if report.UnchangedCount+report.ChangedCount+report.AddedCount+report.RemovedCount != len(report.Entries) {
		t.Fatalf("计数与明细不一致: %#v", report)
	}
	if report.DeltaBytes != report.BTotalBytes-report.ATotalBytes {
		t.Fatalf("delta_bytes = %d", report.DeltaBytes)
	}
	assertPackDiffSorted(t, report)
	assertPackDiffHonesty(t, report)
	assertTradePackDirUnchanged(t, dirA, beforeA)
	assertTradePackDirUnchanged(t, dirB, beforeB)
}

func TestDiffTradePacksAddedRemovedChanged(t *testing.T) {
	base, head := writeIdenticalTradePacks(t)
	rewriteTradePackFile(t, head, "compare.md", []byte("changed compare markdown\n"))
	addTradePackArtifact(t, head, "extra-note.txt", []byte("added artifact\n"))
	removeTradePackArtifact(t, head, "compare.json")

	report, err := DiffTradePacks(base, head)
	if err != nil {
		t.Fatal(err)
	}
	if report.Identical {
		t.Fatal("改产物后不应 identical")
	}
	changed := packDiffEntry(t, report, "compare.md")
	if changed.Status != TradePackDiffChanged {
		t.Fatalf("compare.md 状态 = %s", changed.Status)
	}
	if changed.ASHA256 == changed.BSHA256 {
		t.Fatal("changed 产物两侧 SHA-256 应不同")
	}
	added := packDiffEntry(t, report, "extra-note.txt")
	if added.Status != TradePackDiffAdded {
		t.Fatalf("extra-note.txt 状态 = %s", added.Status)
	}
	if added.ABytes != 0 || added.ASHA256 != "" {
		t.Fatalf("added 缺侧应为空: %#v", added)
	}
	removed := packDiffEntry(t, report, "compare.json")
	if removed.Status != TradePackDiffRemoved {
		t.Fatalf("compare.json 状态 = %s", removed.Status)
	}
	if removed.BBytes != 0 || removed.BSHA256 != "" {
		t.Fatalf("removed 缺侧应为空: %#v", removed)
	}
	if report.AddedCount != 1 || report.RemovedCount != 1 || report.ChangedCount < 2 {
		t.Fatalf("差异计数 = %#v", report)
	}
	manifest := packDiffEntry(t, report, "manifest.json")
	if manifest.Status != TradePackDiffChanged {
		t.Fatalf("manifest.json 状态 = %s", manifest.Status)
	}
	assertPackDiffSorted(t, report)
}

func TestDiffTradePacksRejectsMissingDirAndManifest(t *testing.T) {
	dir := writePresetTradePack(t, "default-sso")
	missing := filepath.Join(t.TempDir(), "missing-pack")
	_, err := DiffTradePacks(missing, dir)
	assertPackDiffInputError(t, err, "a", "目录不存在")

	_, err = DiffTradePacks(dir, missing)
	assertPackDiffInputError(t, err, "b", "目录不存在")

	empty := t.TempDir()
	_, err = DiffTradePacks(empty, dir)
	assertPackDiffInputError(t, err, "a", "缺少 manifest.json")

	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "manifest.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = DiffTradePacks(dir, bad)
	assertPackDiffInputError(t, err, "b.manifest.json", "JSON 无法解析")
}

func TestFormatTradePackDiffTextMarkdownJSON(t *testing.T) {
	dirA := writePresetTradePack(t, "default-sso")
	dirB := writePresetTradePack(t, "6u-sso")
	report, err := DiffTradePacks(dirA, dirB)
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatTradePackDiff(report, ReportFormatText)
	if err != nil {
		t.Fatal(err)
	}
	textAgain, err := FormatTradePackDiff(report, "")
	if err != nil {
		t.Fatal(err)
	}
	if text != textAgain {
		t.Fatal("空格式应与 text 一致")
	}
	if text != FormatTradePackDiffText(report) {
		t.Fatal("FormatTradePackDiff text 与 FormatTradePackDiffText 不一致")
	}
	md, err := FormatTradePackDiff(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	mdAlias, err := FormatTradePackDiff(report, ReportFormatMD)
	if err != nil {
		t.Fatal(err)
	}
	if md != mdAlias {
		t.Fatal("md 应与 markdown 逐字节一致")
	}
	if md != FormatTradePackDiffMarkdown(report) {
		t.Fatal("FormatTradePackDiff markdown 与 FormatTradePackDiffMarkdown 不一致")
	}
	js, err := FormatTradePackDiff(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	jsAgain, err := FormatTradePackDiffJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	if js != jsAgain {
		t.Fatal("JSON 不是逐字节一致")
	}
	for _, body := range []string{text, md, js} {
		for _, want := range []string{
			"a_title",
			"b_title",
			report.ATitle,
			report.BTitle,
			report.ASpecSHA256,
			report.BSpecSHA256,
			report.AManifestSHA256,
			report.BManifestSHA256,
			"identical",
			"simulated",
			"unverified",
			"not_satisfied",
			"not_met",
			"未运行仿真求解",
		} {
			if !strings.Contains(body, want) {
				t.Fatalf("输出缺少 %q\n%s", want, body)
			}
		}
		if strings.Contains(body, "/tmp/") || strings.Contains(body, "/agent/") {
			t.Fatal("输出含有绝对磁盘路径")
		}
	}
	if !strings.Contains(text, "权衡资料包目录差异") || !strings.Contains(text, "identical: false") {
		t.Fatalf("text 清单不完整\n%s", text)
	}
	if !strings.Contains(md, "# 权衡资料包目录差异") || !strings.Contains(md, "| 路径 |") {
		t.Fatalf("markdown 差异表不完整\n%s", md)
	}
	var decoded TradePackDiffReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Identical {
		t.Fatal("JSON identical 应为 false")
	}
	if decoded.OutputMarking != core.OutputMarkingSimulated || decoded.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("JSON 诚实标记 = %#v", decoded)
	}
	if decoded.SatReq007 != SatReq007NotSatisfied || decoded.StageF != StageFNotMet {
		t.Fatalf("JSON 诚实边界 = %#v", decoded)
	}
	if decoded.HonestyNote == "" {
		t.Fatal("JSON 缺少 honesty_note")
	}
	if _, err := FormatTradePackDiff(report, "xml"); err == nil {
		t.Fatal("未知格式应拒绝")
	}
}

func TestDiffTradePacksCrossDirIndependent(t *testing.T) {
	dirA := writePresetTradePack(t, "default-sso")
	dirB := writePresetTradePack(t, "6u-sso")
	restore := chdirForTest(t, t.TempDir())
	defer restore()
	report, err := DiffTradePacks(dirA, dirB)
	if err != nil {
		t.Fatal(err)
	}
	if report.Identical {
		t.Fatal("跨目录对比仍应检出差异")
	}
}

func writePresetTradePack(t *testing.T, preset string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), preset)
	if _, err := BuildTradePackFromPreset(preset, dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func packDiffEntry(t *testing.T, report TradePackDiffReport, path string) TradePackDiffEntry {
	t.Helper()
	for _, entry := range report.Entries {
		if entry.Path == path {
			return entry
		}
	}
	t.Fatalf("差异里没有 %s", path)
	return TradePackDiffEntry{}
}

func assertPackDiffSorted(t *testing.T, report TradePackDiffReport) {
	t.Helper()
	for i := 1; i < len(report.Entries); i++ {
		if report.Entries[i-1].Path > report.Entries[i].Path {
			t.Fatalf("产物未按 path 字典序: %s > %s", report.Entries[i-1].Path, report.Entries[i].Path)
		}
	}
}

func assertPackDiffHonesty(t *testing.T, report TradePackDiffReport) {
	t.Helper()
	if report.Command != packDiffHeadline {
		t.Fatalf("命令 = %s", report.Command)
	}
	if report.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("output_marking = %s", report.OutputMarking)
	}
	if report.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("scientific_status = %s", report.ScientificStatus)
	}
	if report.SatReq007 != SatReq007NotSatisfied || report.StageF != StageFNotMet {
		t.Fatalf("诚实边界 = %#v", report)
	}
	if !strings.Contains(report.HonestyNote, "只读对比两份已生成权衡资料包目录") || !strings.Contains(report.HonestyNote, "未运行仿真求解") {
		t.Fatalf("诚实说明 = %s", report.HonestyNote)
	}
}

func assertPackDiffInputError(t *testing.T, err error, path, reason string) {
	t.Helper()
	if err == nil {
		t.Fatal("应返回错误")
	}
	var input *core.InputError
	if !errors.As(err, &input) {
		t.Fatalf("应返回 InputError: %v", err)
	}
	if input.Path != path {
		t.Fatalf("错误路径 = %s，期望 %s", input.Path, path)
	}
	if !strings.Contains(input.Reason, reason) {
		t.Fatalf("错误原因 = %s，期望包含 %s", input.Reason, reason)
	}
}
