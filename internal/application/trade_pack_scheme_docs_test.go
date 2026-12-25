package application

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestBuildTradePackDefaultOmitsSchemeDocsByteCompatible(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	pack, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Files) != 13 {
		t.Fatalf("默认资料包产物数 = %d，期望 13", len(pack.Files))
	}
	if strings.Contains(pack.Honesty.Note, "方案摘要") || strings.Contains(pack.Honesty.Note, "方案参数差异") {
		t.Fatal("未配置 scheme_summaries 或 scheme_diffs 时诚实说明不应改写")
	}
	if !strings.Contains(pack.Honesty.Note, "对照、权衡表和扫频") {
		t.Fatalf("默认诚实说明被改写: %s", pack.Honesty.Note)
	}
	for _, file := range pack.Files {
		if strings.HasPrefix(file.Name, "scheme-summary-") || strings.HasPrefix(file.Name, "scheme-diff-") {
			t.Fatalf("默认资料包不应写出 %s", file.Name)
		}
	}
}

func TestBuildTradePackSchemeDocsWritesIndexedArtifacts(t *testing.T) {
	root := doctorRepoRoot(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "pack.json")
	raw := `{
  "title": "方案卡与差异资料包",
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
	pack, err := BuildTradePack(specPath, root)
	if err != nil {
		t.Fatal(err)
	}
	wantNames := []string{
		"scheme-summary-scheme-a.md",
		"scheme-summary-scheme-a.json",
		"scheme-diff-a-vs-b.md",
		"scheme-diff-a-vs-b.json",
		"README.md",
		"manifest.json",
	}
	if len(pack.Files) != len(wantNames) {
		t.Fatalf("产物数 = %d，期望 %d", len(pack.Files), len(wantNames))
	}
	byName := map[string][]byte{}
	for i, file := range pack.Files {
		if file.Name != wantNames[i] {
			t.Fatalf("第 %d 份产物 = %s，期望 %s", i, file.Name, wantNames[i])
		}
		byName[file.Name] = file.Bytes
	}
	if !strings.Contains(string(byName["scheme-summary-scheme-a.md"]), "# 方案摘要与冻结身份卡") {
		t.Fatal("scheme-summary markdown 不是方案卡")
	}
	if !strings.Contains(string(byName["scheme-summary-scheme-a.json"]), `"source": "configs/schemes/scheme-a.json"`) {
		t.Fatal("scheme-summary json 应保留清单路径，不含机器绝对路径")
	}
	if strings.Contains(string(byName["scheme-summary-scheme-a.json"]), root) {
		t.Fatal("scheme-summary json 不应含机器绝对路径")
	}
	if !strings.Contains(string(byName["scheme-diff-a-vs-b.md"]), "# 方案参数差异") {
		t.Fatal("scheme-diff markdown 不是方案差异报告")
	}
	if !strings.Contains(string(byName["scheme-diff-a-vs-b.json"]), `"path": "configs/schemes/scheme-a.json"`) {
		t.Fatal("scheme-diff json 应保留清单路径")
	}
	if pack.Honesty.OutputMarking != "simulated" || pack.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", pack.Honesty)
	}
	if pack.Honesty.SatReq007 != SatReq007NotSatisfied || pack.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", pack.Honesty)
	}
	if !strings.Contains(pack.Honesty.Note, "方案摘要") || !strings.Contains(pack.Honesty.Note, "方案参数差异") {
		t.Fatal("含 scheme_summaries 与 scheme_diffs 时应在诚实说明里点名")
	}
	readme := string(byName["README.md"])
	for _, want := range []string{
		"`scheme-summary-scheme-a.md`",
		"`scheme-summary-scheme-a.json`",
		"`scheme-diff-a-vs-b.md`",
		"`scheme-diff-a-vs-b.json`",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(readme, want) {
			t.Fatalf("README 缺少 %q\n%s", want, readme)
		}
	}
	var decoded TradePackManifest
	if err := json.Unmarshal(byName["manifest.json"], &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Artifacts) != 5 {
		t.Fatalf("manifest 产物数 = %d", len(decoded.Artifacts))
	}
	for i, artifact := range decoded.Artifacts {
		if artifact.Name != wantNames[i] {
			t.Fatalf("manifest 第 %d 份产物 = %s", i, artifact.Name)
		}
		body := byName[artifact.Name]
		if artifact.SHA256 != "sha256:"+core.HashBytes(body) {
			t.Fatalf("%s SHA-256 与文件不一致", artifact.Name)
		}
	}
	if len(decoded.Schemes) != 2 {
		t.Fatalf("去重方案数 = %d", len(decoded.Schemes))
	}
}

func TestParseTradePackSpecRejectsInvalidSchemeDocs(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "empty scheme_summaries",
			raw:  `{"title":"空摘要","scheme_summaries":[]}`,
			want: "不能是空数组",
		},
		{
			name: "empty scheme_diffs",
			raw:  `{"title":"空差异","scheme_diffs":[]}`,
			want: "不能是空数组",
		},
		{
			name: "summary path traversal id",
			raw:  `{"title":"穿越","scheme_summaries":[{"id":"../x","scheme":"a.json"}]}`,
			want: "id",
		},
		{
			name: "summary slash id",
			raw:  `{"title":"斜杠","scheme_summaries":[{"id":"a/b","scheme":"a.json"}]}`,
			want: "id",
		},
		{
			name: "summary empty id",
			raw:  `{"title":"空编号","scheme_summaries":[{"id":"","scheme":"a.json"}]}`,
			want: "id",
		},
		{
			name: "summary duplicate id",
			raw:  `{"title":"重复","scheme_summaries":[{"id":"card","scheme":"a.json"},{"id":"card","scheme":"b.json"}]}`,
			want: "重复",
		},
		{
			name: "summary empty scheme",
			raw:  `{"title":"空路径","scheme_summaries":[{"id":"card","scheme":"  "}]}`,
			want: "scheme",
		},
		{
			name: "diff path traversal id",
			raw:  `{"title":"穿越","scheme_diffs":[{"id":"../x","base":"a.json","head":"b.json"}]}`,
			want: "id",
		},
		{
			name: "diff empty head",
			raw:  `{"title":"缺对照","scheme_diffs":[{"id":"pair","base":"a.json","head":""}]}`,
			want: "head",
		},
		{
			name: "diff duplicate id",
			raw:  `{"title":"重复","scheme_diffs":[{"id":"pair","base":"a.json","head":"b.json"},{"id":"pair","base":"a.json","head":"b.json"}]}`,
			want: "重复",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseTradePackSpec([]byte(tc.raw))
			if err == nil {
				t.Fatal("应拒绝")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误 = %s，期望含 %q", err.Error(), tc.want)
			}
		})
	}
}

func TestRunTradePackSchemeDocsFailureLeavesNoHalfOutput(t *testing.T) {
	root := doctorRepoRoot(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "pack.json")
	raw := `{
  "title": "缺方案摘要",
  "scheme_summaries": [
    {
      "id": "missing",
      "scheme": "configs/schemes/does-not-exist.json"
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	_, err := RunTradePack(specPath, root, out)
	if err == nil {
		t.Fatal("缺失方案应失败")
	}
	if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
		t.Fatal("失败时不应留下输出目录")
	}

	badID := filepath.Join(dir, "bad-id.json")
	if err := os.WriteFile(badID, []byte(`{"title":"畸形编号","scheme_summaries":[{"id":"../x","scheme":"configs/schemes/scheme-a.json"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	outBad := filepath.Join(dir, "out-bad")
	_, err = RunTradePack(badID, root, outBad)
	if err == nil {
		t.Fatal("畸形 ID 应失败")
	}
	if _, statErr := os.Stat(outBad); !os.IsNotExist(statErr) {
		t.Fatal("畸形 ID 失败时不应留下输出目录")
	}
}

func TestTradePackSchemeDocsVerifyAndDiff(t *testing.T) {
	root := doctorRepoRoot(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "pack.json")
	raw := `{
  "title": "方案卡闭环资料包",
  "scheme_summaries": [
    {"id": "scheme-a", "scheme": "configs/schemes/scheme-a.json"}
  ],
  "scheme_diffs": [
    {"id": "a-vs-b", "base": "configs/schemes/scheme-a.json", "head": "configs/schemes/scheme-b.json"}
  ]
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	baseDir := filepath.Join(dir, "pack-base")
	headDir := filepath.Join(dir, "pack-head")
	if _, err := RunTradePack(specPath, root, baseDir); err != nil {
		t.Fatal(err)
	}
	if _, err := RunTradePack(specPath, root, headDir); err != nil {
		t.Fatal(err)
	}
	report, err := VerifyTradePack(baseDir)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK {
		t.Fatalf("verify-pack 应全部通过: %#v", report)
	}

	diff, err := DiffTradePackDirs(baseDir, headDir)
	if err != nil {
		t.Fatal(err)
	}
	if diff.FileSummary.Changed != 0 || diff.FileSummary.Added != 0 || diff.FileSummary.Removed != 0 {
		t.Fatalf("相同资料包不应有文件差异: %#v", diff.FileSummary)
	}

	changed := strings.Replace(raw, `"scheme": "configs/schemes/scheme-a.json"`, `"scheme": "configs/schemes/scheme-b.json"`, 1)
	if err := os.WriteFile(specPath, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	changedDir := filepath.Join(dir, "pack-changed")
	if _, err := RunTradePack(specPath, root, changedDir); err != nil {
		t.Fatal(err)
	}
	changedDiff, err := DiffTradePackDirs(baseDir, changedDir)
	if err != nil {
		t.Fatal(err)
	}
	foundSummary := false
	foundManifest := false
	for _, file := range changedDiff.Files {
		if file.Path == "scheme-summary-scheme-a.json" && file.Status == TradePackDiffChanged {
			foundSummary = true
		}
		if file.Path == "manifest.json" && file.Status == TradePackDiffChanged {
			foundManifest = true
		}
	}
	if !foundSummary {
		t.Fatalf("diff-pack 应检出 scheme-summary-scheme-a.json 变化: %#v", changedDiff.Files)
	}
	if !foundManifest {
		t.Fatal("diff-pack 应检出 manifest.json 变化")
	}
}

func TestBuildTradePackSchemeDocsConcurrentSafe(t *testing.T) {
	root := doctorRepoRoot(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "pack.json")
	raw := `{
  "title": "并发方案卡资料包",
  "scheme_summaries": [
    {"id": "scheme-a", "scheme": "configs/schemes/scheme-a.json"}
  ],
  "scheme_diffs": [
    {"id": "a-vs-b", "base": "configs/schemes/scheme-a.json", "head": "configs/schemes/scheme-b.json"}
  ]
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	baseline, err := BuildTradePack(specPath, root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, file := range baseline.Files {
		want[file.Name] = string(file.Bytes)
	}

	const workers = 8
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pack, err := BuildTradePack(specPath, root)
			if err != nil {
				errCh <- err
				return
			}
			if len(pack.Files) != len(want) {
				errCh <- fmt.Errorf("并发产物数不一致")
				return
			}
			for _, file := range pack.Files {
				if string(file.Bytes) != want[file.Name] {
					errCh <- fmt.Errorf("并发 BuildTradePack 输出与基线不一致: %s", file.Name)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

func TestVerifyTradePackDefaultSSOPack(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	out := filepath.Join(t.TempDir(), "default-pack")
	pack, err := RunTradePack(specPath, "", out)
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Files) != 13 {
		t.Fatalf("默认资料包产物数 = %d，期望 13", len(pack.Files))
	}
	report, err := VerifyTradePack(out)
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK {
		t.Fatalf("默认资料包 verify-pack 应全部通过: failed=%d %#v", report.Failed, report.Checks)
	}
}
