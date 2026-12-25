package application

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestBuildTradePackSummaryDefaultPack(t *testing.T) {
	dir := writeVerifyTradePack(t)
	before := snapshotTradePackDir(t, dir)
	summary, err := BuildTradePackSummary(dir)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Command != tradePackSummaryHeadline {
		t.Fatalf("命令 = %s", summary.Command)
	}
	if summary.PackName == "" || summary.SpecSHA256 == "" {
		t.Fatalf("摘要缺少资料包身份: %#v", summary)
	}
	if summary.ArtifactCount != 13 || len(summary.Artifacts) != 13 {
		t.Fatalf("默认资料包产物数 = %d / %d，期望 13", summary.ArtifactCount, len(summary.Artifacts))
	}
	if summary.TotalBytes <= 0 {
		t.Fatalf("总字节数 = %d", summary.TotalBytes)
	}
	if len(summary.Schemes) == 0 {
		t.Fatal("默认资料包应列出方案冻结身份")
	}
	assertTradePackSummaryHonesty(t, summary)
	assertTradePackSummaryKindsSorted(t, summary)
	assertTradePackSummaryArtifactsSorted(t, summary)
	assertDefaultTradePackSummaryKinds(t, summary)
	assertTradePackSummaryIndexMatchesManifest(t, dir, summary)
	assertTradePackDirUnchanged(t, dir, before)
}

func TestBuildTradePackSummaryExtendedPack(t *testing.T) {
	dir := writeExtendedSummaryTradePack(t)
	before := snapshotTradePackDir(t, dir)
	summary, err := BuildTradePackSummary(dir)
	if err != nil {
		t.Fatal(err)
	}
	if summary.ArtifactCount != 20 || len(summary.Artifacts) != 20 {
		t.Fatalf("扩展资料包产物数 = %d / %d，期望 20", summary.ArtifactCount, len(summary.Artifacts))
	}
	wantKinds := map[string]int{
		TradePackKindBatchCompare:  3,
		TradePackKindCompare:       2,
		TradePackKindManifest:      1,
		TradePackKindReadme:        1,
		TradePackKindSchemeDiff:    2,
		TradePackKindSchemeSummary: 2,
		TradePackKindSweep:         6,
		TradePackKindSweepGrid:     3,
	}
	got := map[string]int{}
	for _, item := range summary.KindCounts {
		got[item.Kind] = item.Count
	}
	if len(got) != len(wantKinds) {
		t.Fatalf("类别计数 = %#v", summary.KindCounts)
	}
	for kind, count := range wantKinds {
		if got[kind] != count {
			t.Fatalf("%s 计数 = %d，期望 %d", kind, got[kind], count)
		}
	}
	assertTradePackSummaryHonesty(t, summary)
	assertTradePackSummaryKindsSorted(t, summary)
	assertTradePackDirUnchanged(t, dir, before)
}

func TestFormatTradePackSummaryReportDeterministic(t *testing.T) {
	dir := writeVerifyTradePack(t)
	first, err := BuildTradePackSummary(dir)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildTradePackSummary(dir)
	if err != nil {
		t.Fatal(err)
	}

	for _, format := range []string{ReportFormatText, ReportFormatMarkdown, ReportFormatJSON, ""} {
		left, err := FormatTradePackSummaryReport(first, format)
		if err != nil {
			t.Fatal(err)
		}
		right, err := FormatTradePackSummaryReport(second, format)
		if err != nil {
			t.Fatal(err)
		}
		if left != right {
			t.Fatalf("%q 输出不是逐字节一致", format)
		}
		if !strings.HasSuffix(left, "\n") {
			t.Fatalf("%q 输出应以换行结束", format)
		}
		if strings.Contains(left, dir) {
			t.Fatalf("%q 报告不应含绝对磁盘路径", format)
		}
		for _, want := range []string{
			"simulated",
			"unverified",
			"SAT-REQ-007: not_satisfied",
			"Stage F: not_met",
			"sat verify-pack",
			"静态清单摘要",
		} {
			if !strings.Contains(left, want) {
				t.Fatalf("%q 输出缺少 %q\n%s", format, want, left)
			}
		}
	}

	text, err := FormatTradePackSummaryReport(first, ReportFormatText)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "sha256_prefix:") {
		t.Fatal("text 应展示 SHA-256 前缀")
	}
	md, err := FormatTradePackSummaryReport(first, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(md, "# 权衡资料包摘要") || !strings.Contains(md, "SHA-256 前缀") {
		t.Fatalf("markdown 摘要不完整\n%s", md)
	}
	raw, err := FormatTradePackSummaryReport(first, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	var decoded TradePackSummary
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Artifacts) != 13 {
		t.Fatalf("json 产物数 = %d", len(decoded.Artifacts))
	}
	for _, artifact := range decoded.Artifacts {
		if !strings.HasPrefix(artifact.SHA256, "sha256:") || len(strings.TrimPrefix(artifact.SHA256, "sha256:")) != 64 {
			t.Fatalf("json 应保留完整 SHA-256: %#v", artifact)
		}
		prefix := tradePackSHA256Prefix(artifact.SHA256)
		if !strings.Contains(text, prefix) {
			t.Fatalf("text 缺少前缀 %s", prefix)
		}
		if strings.Contains(text, artifact.SHA256) && artifact.SHA256 != prefix {
			t.Fatalf("text 不应展示完整 SHA-256: %s", artifact.SHA256)
		}
	}
}

func TestFormatTradePackSummaryReportRejectsUnknownFormat(t *testing.T) {
	dir := writeVerifyTradePack(t)
	summary, err := BuildTradePackSummary(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = FormatTradePackSummaryReport(summary, "xml")
	if err == nil {
		t.Fatal("未知格式应拒绝")
	}
}

func TestBuildTradePackSummaryRejectsMissingDirMalformedJSONAndTraversal(t *testing.T) {
	_, err := BuildTradePackSummary(filepath.Join(t.TempDir(), "missing-pack"))
	if err == nil {
		t.Fatal("缺失目录应返回错误")
	}

	empty := t.TempDir()
	_, err = BuildTradePackSummary(empty)
	if err == nil || !strings.Contains(err.Error(), "manifest.json") {
		t.Fatalf("缺少清单错误 = %v", err)
	}

	malformed := writeVerifyTradePack(t)
	if err := os.WriteFile(filepath.Join(malformed, "manifest.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = BuildTradePackSummary(malformed)
	if err == nil || !strings.Contains(err.Error(), "JSON") {
		t.Fatalf("畸形 JSON 错误 = %v", err)
	}

	traversal := writeVerifyTradePack(t)
	mutateTradePackManifest(t, traversal, func(manifest *TradePackManifest) {
		manifest.Artifacts = append(manifest.Artifacts, TradePackArtifact{
			Name:   "../secret.txt",
			Bytes:  1,
			SHA256: "sha256:" + strings.Repeat("a", 64),
		})
	})
	_, err = BuildTradePackSummary(traversal)
	if err == nil || !strings.Contains(err.Error(), "穿越") {
		t.Fatalf("路径穿越错误 = %v", err)
	}

	absolute := writeVerifyTradePack(t)
	mutateTradePackManifest(t, absolute, func(manifest *TradePackManifest) {
		manifest.Artifacts[0].Name = "/tmp/compare.md"
	})
	_, err = BuildTradePackSummary(absolute)
	if err == nil || !strings.Contains(err.Error(), "绝对路径") {
		t.Fatalf("绝对路径错误 = %v", err)
	}

	emptyName := writeVerifyTradePack(t)
	mutateTradePackManifest(t, emptyName, func(manifest *TradePackManifest) {
		manifest.Artifacts[0].Name = ""
	})
	_, err = BuildTradePackSummary(emptyName)
	if err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空字段错误 = %v", err)
	}
}

func TestBuildTradePackSummaryDoesNotVerifyDiskHashes(t *testing.T) {
	dir := writeVerifyTradePack(t)
	if err := os.WriteFile(filepath.Join(dir, "compare.md"), []byte("tampered compare markdown\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	summary, err := BuildTradePackSummary(dir)
	if err != nil {
		t.Fatal(err)
	}
	if summary.ArtifactCount != 13 {
		t.Fatalf("篡改磁盘后仍应给出静态摘要，产物数 = %d", summary.ArtifactCount)
	}
}

func writeExtendedSummaryTradePack(t *testing.T) string {
	t.Helper()
	root := doctorRepoRoot(t)
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "pack.json")
	raw := `{
  "title": "扩展权衡资料包",
  "compare": {
    "a": "configs/schemes/scheme-a.json",
    "b": "configs/schemes/scheme-b.json"
  },
  "batch_compare": [
    "configs/schemes/scheme-a.json",
    "configs/schemes/scheme-b.json",
    "configs/schemes/scheme-6u-dd.json",
    "configs/schemes/scheme-6u-am.json"
  ],
  "sweeps": [
    {
      "id": "altitude",
      "scheme": "configs/schemes/scheme-a.json",
      "param": "altitude_m",
      "from": 450000,
      "to": 650000,
      "step": 25000
    },
    {
      "id": "ltan",
      "scheme": "configs/schemes/scheme-a.json",
      "param": "ltan_hours",
      "from": 6,
      "to": 12,
      "step": 1
    }
  ],
  "sweep_grids": [
    {
      "id": "altitude-ltan",
      "scheme": "configs/schemes/scheme-a.json",
      "x_param": "altitude_m",
      "x_min": 500000,
      "x_max": 600000,
      "x_steps": 3,
      "y_param": "ltan_hours",
      "y_min": 6,
      "y_max": 10.5,
      "y_steps": 3
    }
  ],
  "scheme_summaries": [
    {
      "id": "scheme-a",
      "scheme": "configs/schemes/scheme-a.json"
    }
  ],
  "scheme_diffs": [
    {
      "id": "a-vs-b",
      "base": "configs/schemes/scheme-a.json",
      "head": "configs/schemes/scheme-b.json"
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "pack")
	if _, err := RunTradePack(specPath, root, dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func assertTradePackSummaryHonesty(t *testing.T, summary TradePackSummary) {
	t.Helper()
	if summary.Honesty.OutputMarking != "simulated" || summary.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", summary.Honesty)
	}
	if summary.Honesty.SatReq007 != SatReq007NotSatisfied || summary.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", summary.Honesty)
	}
	if !strings.Contains(summary.Honesty.Note, "sat verify-pack") {
		t.Fatalf("诚实说明应提示 sat verify-pack: %s", summary.Honesty.Note)
	}
}

func assertTradePackSummaryKindsSorted(t *testing.T, summary TradePackSummary) {
	t.Helper()
	for i := 1; i < len(summary.KindCounts); i++ {
		if summary.KindCounts[i-1].Kind > summary.KindCounts[i].Kind {
			t.Fatalf("类别计数未按 kind 字典序: %s > %s", summary.KindCounts[i-1].Kind, summary.KindCounts[i].Kind)
		}
	}
}

func assertTradePackSummaryArtifactsSorted(t *testing.T, summary TradePackSummary) {
	t.Helper()
	for i := 1; i < len(summary.Artifacts); i++ {
		if summary.Artifacts[i-1].Path > summary.Artifacts[i].Path {
			t.Fatalf("产物索引未按相对路径字典序: %s > %s", summary.Artifacts[i-1].Path, summary.Artifacts[i].Path)
		}
	}
}

func assertDefaultTradePackSummaryKinds(t *testing.T, summary TradePackSummary) {
	t.Helper()
	want := []TradePackSummaryKindCount{
		{Kind: TradePackKindBatchCompare, Count: 3},
		{Kind: TradePackKindCompare, Count: 2},
		{Kind: TradePackKindManifest, Count: 1},
		{Kind: TradePackKindReadme, Count: 1},
		{Kind: TradePackKindSweep, Count: 6},
	}
	if len(summary.KindCounts) != len(want) {
		t.Fatalf("默认类别数 = %d，期望 %d: %#v", len(summary.KindCounts), len(want), summary.KindCounts)
	}
	for i, item := range want {
		got := summary.KindCounts[i]
		if got.Kind != item.Kind || got.Count != item.Count {
			t.Fatalf("第 %d 类 = %#v，期望 %#v", i, got, item)
		}
		if got.Bytes <= 0 {
			t.Fatalf("%s 字节数 = %d", got.Kind, got.Bytes)
		}
	}
}

func assertTradePackSummaryIndexMatchesManifest(t *testing.T, dir string, summary TradePackSummary) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest TradePackManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	byPath := map[string]TradePackSummaryArtifact{}
	total := 0
	for _, artifact := range summary.Artifacts {
		byPath[artifact.Path] = artifact
		total += artifact.Bytes
	}
	if total != summary.TotalBytes {
		t.Fatalf("总字节数 = %d，索引合计 = %d", summary.TotalBytes, total)
	}
	for _, artifact := range manifest.Artifacts {
		got, ok := byPath[artifact.Name]
		if !ok {
			t.Fatalf("索引缺少 %s", artifact.Name)
		}
		if got.Bytes != artifact.Bytes || got.SHA256 != artifact.SHA256 {
			t.Fatalf("%s 清单元数据不一致: %#v vs %#v", artifact.Name, got, artifact)
		}
	}
	manifestRow, ok := byPath["manifest.json"]
	if !ok {
		t.Fatal("索引缺少 manifest.json")
	}
	if manifestRow.Bytes != len(raw) || manifestRow.SHA256 != "sha256:"+core.HashBytes(raw) {
		t.Fatalf("manifest.json 索引 = %#v", manifestRow)
	}
}
