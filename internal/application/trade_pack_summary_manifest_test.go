package application

import (
	"strings"
	"testing"
)

func TestBuildTradePackSummaryRejectsDuplicateNegativeBytesAndEmptyHash(t *testing.T) {
	dup := writeVerifyTradePack(t)
	mutateTradePackManifest(t, dup, func(manifest *TradePackManifest) {
		manifest.Artifacts = append(manifest.Artifacts, manifest.Artifacts[0])
	})
	if _, err := BuildTradePackSummary(dup); err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("重复文件名应拒绝: %v", err)
	}

	negative := writeVerifyTradePack(t)
	mutateTradePackManifest(t, negative, func(manifest *TradePackManifest) {
		manifest.Artifacts[0].Bytes = -1
	})
	if _, err := BuildTradePackSummary(negative); err == nil || !strings.Contains(err.Error(), "不能为负") {
		t.Fatalf("负字节数应拒绝: %v", err)
	}

	emptyHash := writeVerifyTradePack(t)
	mutateTradePackManifest(t, emptyHash, func(manifest *TradePackManifest) {
		manifest.Artifacts[0].SHA256 = "  "
	})
	if _, err := BuildTradePackSummary(emptyHash); err == nil || !strings.Contains(err.Error(), "SHA-256 不能为空") {
		t.Fatalf("空哈希应拒绝: %v", err)
	}

	dot := writeVerifyTradePack(t)
	mutateTradePackManifest(t, dot, func(manifest *TradePackManifest) {
		manifest.Artifacts[0].Name = "."
	})
	if _, err := BuildTradePackSummary(dot); err == nil || !strings.Contains(err.Error(), "路径不能为空") {
		t.Fatalf("点路径应拒绝: %v", err)
	}

	dir := writeVerifyTradePack(t)
	summary, err := BuildTradePackSummary(dir)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Honesty.OutputMarking != "simulated" || summary.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("摘要标记 = %#v", summary.Honesty)
	}
	if summary.Honesty.SatReq007 != "not_satisfied" || summary.Honesty.StageF != "not_met" {
		t.Fatalf("阶段边界 = %#v", summary.Honesty)
	}
}

func TestTradePackSummaryHelpersKeepMissingPrefixAndOtherKind(t *testing.T) {
	if got := tradePackArtifactKind("notes.txt"); got != TradePackKindOther {
		t.Fatalf("未知产物类别 = %s", got)
	}
	if got := tradePackArtifactKind("README.md"); got != TradePackKindReadme {
		t.Fatalf("README 类别 = %s", got)
	}
	if got := tradePackSHA256Prefix(""); got != reportMissing {
		t.Fatalf("空哈希前缀 = %s", got)
	}
	if got := tradePackSHA256Prefix("sha256:abcdef0123456789ffff"); got != "sha256:abcdef012345" {
		t.Fatalf("截断前缀 = %s", got)
	}
	if got := tradePackSHA256Prefix("deadbeefcafebabe"); got != "deadbeefcafe" {
		t.Fatalf("无前缀哈希 = %s", got)
	}
	if got := bytesCell(TradePackDiffAdded, 12, true); got != reportMissing {
		t.Fatalf("新增项基线字节 = %s", got)
	}
	if got := bytesCell(TradePackDiffRemoved, 12, false); got != reportMissing {
		t.Fatalf("删除项对照字节 = %s", got)
	}
	if got := bytesCell(TradePackDiffUnchanged, 12, true); got != "12" {
		t.Fatalf("未变项字节 = %s", got)
	}
	if emptyAsMissing("") != reportMissing || emptyAsMissing("scheme-a") != "scheme-a" {
		t.Fatal("空文本应写成 missing")
	}
	if reportOverallWord(true) != "通过" || reportOverallWord(false) != "未通过" {
		t.Fatal("总体结论用词不对")
	}
}
