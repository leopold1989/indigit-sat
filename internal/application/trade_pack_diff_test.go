package application

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestDiffTradePackDirsIdentical(t *testing.T) {
	base, head := writeIdenticalTradePacks(t)
	diff, err := DiffTradePackDirs(base, head)
	if err != nil {
		t.Fatal(err)
	}
	if diff.PackNameStatus != TradePackDiffUnchanged || diff.SpecSHA256Status != TradePackDiffUnchanged {
		t.Fatalf("身份状态 = %s / %s", diff.PackNameStatus, diff.SpecSHA256Status)
	}
	if diff.FileSummary.Changed != 0 || diff.FileSummary.Added != 0 || diff.FileSummary.Removed != 0 {
		t.Fatalf("产物汇总 = %#v", diff.FileSummary)
	}
	if diff.FileSummary.Unchanged == 0 {
		t.Fatal("完全一致时应有 unchanged 产物")
	}
	if diff.SchemeSummary.Changed != 0 || diff.SchemeSummary.Added != 0 || diff.SchemeSummary.Removed != 0 {
		t.Fatalf("方案汇总 = %#v", diff.SchemeSummary)
	}
	for _, file := range diff.Files {
		if file.Status != TradePackDiffUnchanged {
			t.Fatalf("%s 状态 = %s", file.Path, file.Status)
		}
	}
	assertTradePackDiffHonesty(t, diff)
}

func TestDiffTradePackDirsSingleFileChanged(t *testing.T) {
	base, head := writeIdenticalTradePacks(t)
	rewriteTradePackFile(t, head, "compare.md", []byte("changed compare markdown\n"))
	diff, err := DiffTradePackDirs(base, head)
	if err != nil {
		t.Fatal(err)
	}
	got := tradePackFileDiff(t, diff, "compare.md")
	if got.Status != TradePackDiffChanged {
		t.Fatalf("compare.md 状态 = %s", got.Status)
	}
	if got.BaseSHA256 == got.HeadSHA256 {
		t.Fatal("变更后 SHA-256 应不同")
	}
	manifest := tradePackFileDiff(t, diff, "manifest.json")
	if manifest.Status != TradePackDiffChanged {
		t.Fatalf("manifest.json 状态 = %s", manifest.Status)
	}
	if diff.FileSummary.Changed < 2 {
		t.Fatalf("产物汇总 = %#v", diff.FileSummary)
	}
}

func TestDiffTradePackDirsAddedAndRemovedArtifacts(t *testing.T) {
	base, head := writeIdenticalTradePacks(t)
	removeTradePackArtifact(t, head, "sweep-ltan.csv")
	addTradePackArtifact(t, head, "notes.txt", []byte("head only\n"))
	diff, err := DiffTradePackDirs(base, head)
	if err != nil {
		t.Fatal(err)
	}
	removed := tradePackFileDiff(t, diff, "sweep-ltan.csv")
	if removed.Status != TradePackDiffRemoved {
		t.Fatalf("sweep-ltan.csv 状态 = %s", removed.Status)
	}
	added := tradePackFileDiff(t, diff, "notes.txt")
	if added.Status != TradePackDiffAdded {
		t.Fatalf("notes.txt 状态 = %s", added.Status)
	}
	if diff.FileSummary.Added < 1 || diff.FileSummary.Removed < 1 {
		t.Fatalf("产物汇总 = %#v", diff.FileSummary)
	}
}

func TestDiffTradePackDirsSchemeIdentityChanged(t *testing.T) {
	base, head := writeIdenticalTradePacks(t)
	mutateTradePackManifest(t, head, func(manifest *TradePackManifest) {
		if len(manifest.Schemes) == 0 {
			t.Fatal("资料包没有方案")
		}
		manifest.Schemes[0].FrozenIdentity = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	})
	diff, err := DiffTradePackDirs(base, head)
	if err != nil {
		t.Fatal(err)
	}
	if diff.SchemeSummary.Changed != 1 {
		t.Fatalf("方案汇总 = %#v", diff.SchemeSummary)
	}
	found := false
	for _, scheme := range diff.Schemes {
		if scheme.Status == TradePackDiffChanged {
			found = true
			if scheme.BaseFrozenIdentity == scheme.HeadFrozenIdentity {
				t.Fatal("方案冻结身份应不同")
			}
		}
	}
	if !found {
		t.Fatal("应报告方案身份变更")
	}
}

func TestDiffTradePackDirsDetectsTamperedDiskFile(t *testing.T) {
	base, head := writeIdenticalTradePacks(t)
	path := filepath.Join(head, "compare.md")
	if err := os.WriteFile(path, []byte("tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := DiffTradePackDirs(base, head)
	if err == nil {
		t.Fatal("磁盘文件被篡改应失败")
	}
	if !strings.Contains(err.Error(), "compare.md") {
		t.Fatalf("错误应点名文件: %s", err)
	}
}

func TestDiffTradePackDirsRejectsMissingFile(t *testing.T) {
	base, head := writeIdenticalTradePacks(t)
	if err := os.Remove(filepath.Join(head, "compare.json")); err != nil {
		t.Fatal(err)
	}
	_, err := DiffTradePackDirs(base, head)
	if err == nil {
		t.Fatal("缺失文件应失败")
	}
	if !strings.Contains(err.Error(), "缺少文件") || !strings.Contains(err.Error(), "compare.json") {
		t.Fatalf("错误 = %s", err)
	}
}

func TestDiffTradePackDirsRejectsDotDotPath(t *testing.T) {
	base, head := writeIdenticalTradePacks(t)
	mutateTradePackManifest(t, head, func(manifest *TradePackManifest) {
		manifest.Artifacts = append(manifest.Artifacts, TradePackArtifact{
			Name:   "../secret.txt",
			Bytes:  1,
			SHA256: "sha256:00",
		})
	})
	_, err := DiffTradePackDirs(base, head)
	if err == nil {
		t.Fatal("非法 .. 路径应拒绝")
	}
	if !strings.Contains(err.Error(), "路径穿越") && !strings.Contains(err.Error(), "..") {
		t.Fatalf("错误 = %s", err)
	}
}

func TestDiffTradePackDirsRejectsUnknownJSONField(t *testing.T) {
	base, head := writeIdenticalTradePacks(t)
	raw, err := os.ReadFile(filepath.Join(head, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	payload["extra"] = 1
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(head, "manifest.json"), encoded, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = DiffTradePackDirs(base, head)
	if err == nil {
		t.Fatal("未知 JSON 字段应拒绝")
	}
	if !strings.Contains(err.Error(), "JSON 无法解析") {
		t.Fatalf("错误 = %s", err)
	}
}

func TestTradePackDiffFormatDeterministicAcrossDirectories(t *testing.T) {
	firstBase, firstHead := writeIdenticalTradePacks(t)
	secondBase, secondHead := writeIdenticalTradePacks(t)
	rewriteTradePackFile(t, firstHead, "compare.md", []byte("changed compare markdown\n"))
	rewriteTradePackFile(t, secondHead, "compare.md", []byte("changed compare markdown\n"))

	first, err := DiffTradePackDirs(firstBase, firstHead)
	if err != nil {
		t.Fatal(err)
	}
	second, err := DiffTradePackDirs(secondBase, secondHead)
	if err != nil {
		t.Fatal(err)
	}

	firstMD := FormatTradePackDirsDiffMarkdown(first)
	secondMD := FormatTradePackDirsDiffMarkdown(second)
	if firstMD != secondMD {
		t.Fatal("Markdown 在不同目录下不是逐字节一致")
	}
	firstJSON, err := FormatTradePackDirsDiffJSON(first)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := FormatTradePackDirsDiffJSON(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatal("JSON 在不同目录下不是逐字节一致")
	}
	if !strings.HasSuffix(firstMD, "\n") || !strings.HasSuffix(string(firstJSON), "\n") {
		t.Fatal("格式化输出应以换行结束")
	}
	for _, text := range []string{firstMD, string(firstJSON)} {
		if strings.Contains(text, firstBase) || strings.Contains(text, firstHead) {
			t.Fatal("报告不应含绝对磁盘路径")
		}
		if strings.Contains(text, secondBase) || strings.Contains(text, secondHead) {
			t.Fatal("报告不应含绝对磁盘路径")
		}
	}
	assertSortedTradePackDiff(t, first)
}

func writeIdenticalTradePacks(t *testing.T) (string, string) {
	t.Helper()
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	base := filepath.Join(t.TempDir(), "pack-base")
	head := filepath.Join(t.TempDir(), "pack-head")
	if _, err := RunTradePack(specPath, "", base); err != nil {
		t.Fatal(err)
	}
	if _, err := RunTradePack(specPath, "", head); err != nil {
		t.Fatal(err)
	}
	return base, head
}

func rewriteTradePackFile(t *testing.T, dir, name string, body []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil {
		t.Fatal(err)
	}
	mutateTradePackManifest(t, dir, func(manifest *TradePackManifest) {
		for i, artifact := range manifest.Artifacts {
			if artifact.Name == name {
				manifest.Artifacts[i].Bytes = len(body)
				manifest.Artifacts[i].SHA256 = "sha256:" + core.HashBytes(body)
				return
			}
		}
		t.Fatalf("清单没有 %s", name)
	})
}

func addTradePackArtifact(t *testing.T, dir, name string, body []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil {
		t.Fatal(err)
	}
	mutateTradePackManifest(t, dir, func(manifest *TradePackManifest) {
		manifest.Artifacts = append(manifest.Artifacts, TradePackArtifact{
			Name:   name,
			Bytes:  len(body),
			SHA256: "sha256:" + core.HashBytes(body),
		})
	})
}

func removeTradePackArtifact(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.Remove(filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	mutateTradePackManifest(t, dir, func(manifest *TradePackManifest) {
		kept := make([]TradePackArtifact, 0, len(manifest.Artifacts))
		for _, artifact := range manifest.Artifacts {
			if artifact.Name != name {
				kept = append(kept, artifact)
			}
		}
		manifest.Artifacts = kept
	})
}

func mutateTradePackManifest(t *testing.T, dir string, mutate func(*TradePackManifest)) {
	t.Helper()
	path := filepath.Join(dir, "manifest.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var manifest TradePackManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	mutate(&manifest)
	encoded, err := encodeReportJSON(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(encoded), 0o644); err != nil {
		t.Fatal(err)
	}
}

func tradePackFileDiff(t *testing.T, diff TradePackDiff, path string) TradePackArtifactDiff {
	t.Helper()
	for _, file := range diff.Files {
		if file.Path == path {
			return file
		}
	}
	t.Fatalf("差异里没有 %s", path)
	return TradePackArtifactDiff{}
}

func assertTradePackDiffHonesty(t *testing.T, diff TradePackDiff) {
	t.Helper()
	if diff.Honesty.OutputMarking != "simulated" || diff.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", diff.Honesty)
	}
	if diff.Honesty.SatReq007 != SatReq007NotSatisfied || diff.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", diff.Honesty)
	}
	md := FormatTradePackDirsDiffMarkdown(diff)
	js, err := FormatTradePackDirsDiffJSON(diff)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{md, string(js)} {
		for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
			if !strings.Contains(text, want) {
				t.Fatalf("输出缺少 %q\n%s", want, text)
			}
		}
	}
}

func assertSortedTradePackDiff(t *testing.T, diff TradePackDiff) {
	t.Helper()
	for i := 1; i < len(diff.Schemes); i++ {
		if diff.Schemes[i-1].ID > diff.Schemes[i].ID {
			t.Fatalf("方案未按 id 字典序: %s > %s", diff.Schemes[i-1].ID, diff.Schemes[i].ID)
		}
	}
	for i := 1; i < len(diff.Files); i++ {
		if diff.Files[i-1].Path > diff.Files[i].Path {
			t.Fatalf("产物未按 path 字典序: %s > %s", diff.Files[i-1].Path, diff.Files[i].Path)
		}
	}
}
