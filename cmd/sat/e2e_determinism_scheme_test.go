package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestDiffSchemeMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
	})
}

func TestDiffSchemeJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	})
}

func TestDiffSchemePresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-6u-dd",
	})
}

func TestDiffSchemePresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-b",
		"--format", "json",
	})
}

func TestShowSchemeMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"show-scheme",
		"--preset", "scheme-a",
	})
}

func TestShowSchemeJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"show-scheme",
		"--preset", "scheme-a",
		"--format", "json",
	})
}

func TestShowPackTextDeterministicE2E(t *testing.T) {
	dir := writeShowPackE2EDir(t)
	assertDeterministicCLI(t, []string{"show-pack", "--dir", dir})
}

func TestShowPackMarkdownDeterministicE2E(t *testing.T) {
	dir := writeShowPackE2EDir(t)
	assertDeterministicCLI(t, []string{"show-pack", "--dir", dir, "--format", "markdown"})
}

func TestShowPackJSONDeterministicE2E(t *testing.T) {
	dir := writeShowPackE2EDir(t)
	assertDeterministicCLI(t, []string{"show-pack", "--dir", dir, "--format", "json"})
}

func writeShowPackE2EDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "pack")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"trade-pack",
		"--spec", "../../configs/packs/default-sso-trade-pack.json",
		"--out-dir", dir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
	}
	return dir
}

func TestListPresetsTextDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{"list-presets"})
}

func TestListPresetsMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-presets",
		"--format", "markdown",
	})
}

func TestListPresetsJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-presets",
		"--format", "json",
	})
}

func TestListPacksTextDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{"list-packs"})
}

func TestListPacksMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-packs",
		"--format", "markdown",
	})
}

func TestListPacksMDAliasDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-packs",
		"--format", "md",
	})
}

func TestListPacksJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-packs",
		"--format", "json",
	})
}

func TestListPacksFromTempDirE2E(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{"list-packs"}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("仓库内 list-packs exit %d\n%s", code, baselineErr.String())
	}
	t.Chdir("/tmp")
	assertDeterministicCLI(t, []string{"list-packs"})
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"list-packs"}, &stdout, &stderr); code != 0 {
		t.Fatalf("/tmp list-packs exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("/tmp 下 list-packs 应与仓库内输出逐字节一致")
	}
}

func TestBatchCompareCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"batch-compare",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--scheme", "../../configs/schemes/scheme-6u-dd.json",
		"--scheme", "../../configs/schemes/scheme-6u-am.json",
		"--format", "csv",
	})
}

func TestBatchComparePresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, batchComparePresetE2EArgs(""))
}

func TestBatchComparePresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, batchComparePresetE2EArgs("json"))
}

func TestBatchComparePresetCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, batchComparePresetE2EArgs("csv"))
}

func TestBatchComparePresetMatchesSchemeFilesE2E(t *testing.T) {
	fileArgs := []string{
		"batch-compare",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--scheme", "../../configs/schemes/scheme-6u-dd.json",
		"--scheme", "../../configs/schemes/scheme-6u-am.json",
	}
	presetArgs := batchComparePresetE2EArgs("")
	for _, format := range []string{"", "json", "csv"} {
		files := append([]string{}, fileArgs...)
		presets := append([]string{}, presetArgs...)
		if format != "" {
			files = append(files, "--format", format)
			presets = append(presets, "--format", format)
		}
		fileOut, fileErr := bytes.Buffer{}, bytes.Buffer{}
		if code := Execute(files, &fileOut, &fileErr); code != 0 {
			t.Fatalf("文件权衡 format=%q exit %d\n%s", format, code, fileErr.String())
		}
		presetOut, presetErr := bytes.Buffer{}, bytes.Buffer{}
		if code := Execute(presets, &presetOut, &presetErr); code != 0 {
			t.Fatalf("预设权衡 format=%q exit %d\n%s", format, code, presetErr.String())
		}
		if !bytes.Equal(fileOut.Bytes(), presetOut.Bytes()) {
			t.Fatalf("format=%q 时 --preset 与 --scheme 不是逐字节一致", format)
		}
	}
}

func TestBatchComparePresetFromTempDirE2E(t *testing.T) {
	t.Chdir("/tmp")
	assertDeterministicCLI(t, batchComparePresetE2EArgs(""))
	assertDeterministicCLI(t, batchComparePresetE2EArgs("json"))
	assertDeterministicCLI(t, batchComparePresetE2EArgs("csv"))
}

func TestBatchComparePresetRejectsExit2WithoutOutE2E(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	args := []string{
		"batch-compare",
		"--preset", "scheme-unknown",
		"--preset", "scheme-a",
		"--out", out,
	}
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	code := Execute(args, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知预设应退出 2，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("未知预设失败时不应写出 --out")
	}
}

func batchComparePresetE2EArgs(format string) []string {
	args := []string{
		"batch-compare",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
		"--preset", "scheme-6u-dd",
		"--preset", "scheme-6u-am",
	}
	if format != "" {
		args = append(args, "--format", format)
	}
	return args
}
