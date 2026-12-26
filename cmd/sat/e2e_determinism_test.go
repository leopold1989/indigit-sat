package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestComparePresetDeterministicE2E(t *testing.T) {
	assertDeterministicRunCLI(t, []string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
	})
}

func TestCompareFactorPresetDeterministicE2E(t *testing.T) {
	assertDeterministicRunCLI(t, []string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	})
}

func TestCompareFactorPresetFromTempDirE2E(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-b.json",
		"--factor", "altitude",
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("文件对照 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	assertDeterministicRunCLI(t, []string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	})

	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	}, &stdout, &stderr); code != 0 {
		t.Fatalf("跨目录预设对照 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨目录预设对照应与纯文件对照逐字节一致")
	}
}

func TestCompareReportMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	})
}

func TestCompareReportMDAliasDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "md",
	})
	defaultOut, defaultErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &defaultOut, &defaultErr); code != 0 {
		t.Fatalf("默认 Markdown exit %d\n%s", code, defaultErr.String())
	}
	aliasOut, aliasErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "markdown",
	}, &aliasOut, &aliasErr); code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, aliasErr.String())
	}
	if !bytes.Equal(defaultOut.Bytes(), aliasOut.Bytes()) {
		t.Fatal("--format markdown 与默认输出不是逐字节一致")
	}
}

func TestCompareReportJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	})
}

func TestCompareReportPresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
	})
}

func TestCompareReportPresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
		"--format", "json",
	})
}

func TestCompareReportJSONSweepDeterministicE2E(t *testing.T) {
	dir := t.TempDir()
	sweepPath := filepath.Join(dir, "sweep-ltan.json")
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"sweep",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--param", "ltan_hours",
		"--from", "6",
		"--to", "12",
		"--step", "1.5",
		"--format", "json",
		"--out", sweepPath,
	}, &stdout, &stderr); code != 0 {
		t.Fatalf("sweep json exit %d\n%s", code, stderr.String())
	}
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--sweep", sweepPath,
		"--format", "json",
	})
}

func assertDeterministicCLI(t *testing.T, args []string) {
	t.Helper()
	firstOut, firstErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &firstOut, &firstErr); code != 0 {
		t.Fatalf("第一次 exit %d\n%s", code, firstErr.String())
	}
	if firstErr.Len() != 0 {
		t.Fatalf("第一次 stderr = %s", firstErr.String())
	}

	secondOut, secondErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &secondOut, &secondErr); code != 0 {
		t.Fatalf("第二次 exit %d\n%s", code, secondErr.String())
	}
	if secondErr.Len() != 0 {
		t.Fatalf("第二次 stderr = %s", secondErr.String())
	}

	if !bytes.Equal(firstOut.Bytes(), secondOut.Bytes()) {
		t.Fatal("两次 stdout 不是逐字节一致")
	}

	text := firstOut.String()
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func assertDeterministicRunCLI(t *testing.T, args []string) {
	t.Helper()
	firstOut, firstErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &firstOut, &firstErr); code != 0 {
		t.Fatalf("第一次 exit %d\n%s", code, firstErr.String())
	}
	if firstErr.Len() != 0 {
		t.Fatalf("第一次 stderr = %s", firstErr.String())
	}

	secondOut, secondErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &secondOut, &secondErr); code != 0 {
		t.Fatalf("第二次 exit %d\n%s", code, secondErr.String())
	}
	if secondErr.Len() != 0 {
		t.Fatalf("第二次 stderr = %s", secondErr.String())
	}

	if !bytes.Equal(firstOut.Bytes(), secondOut.Bytes()) {
		t.Fatal("两次 stdout 不是逐字节一致")
	}

	text := firstOut.String()
	for _, want := range []string{"simulated", "unverified"} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}
