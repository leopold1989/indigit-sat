package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareReportJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	})
}

func TestSweepAltitudeCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--format", "csv",
	})
}

func TestSweepGridMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridE2EArgs("markdown"))
}

func TestSweepGridJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridE2EArgs("json"))
}

func TestSweepGridCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridE2EArgs("csv"))
}

func sweepGridE2EArgs(format string) []string {
	return []string{
		"sweep-grid",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "3",
		"--y-param", "ltan_hours",
		"--y-min", "6",
		"--y-max", "10.5",
		"--y-steps", "3",
		"--format", format,
	}
}

func TestDoctorMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
	})
}

func TestDoctorJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
		"--format", "json",
	})
}

func TestDoctorDistMarkdownDeterministicE2E(t *testing.T) {
	dist := writeLegalCLIDist(t)
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
		"--dist", dist,
	})
}

func TestValidateTextDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"validate",
		"--scheme", "../../configs/schemes/scheme-a.json",
	})
}

func TestValidateJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"validate",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--format", "json",
	})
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

func TestTradePackDeterministicE2E(t *testing.T) {
	first := filepath.Join(t.TempDir(), "pack-a")
	second := filepath.Join(t.TempDir(), "pack-b")
	run := func(outDir string) {
		t.Helper()
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute([]string{
			"trade-pack",
			"--spec", "../../configs/packs/default-sso-trade-pack.json",
			"--out-dir", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("stderr = %s", stderr.String())
		}
		if !strings.Contains(stdout.String(), "权衡资料包已写出") {
			t.Fatalf("stdout = %s", stdout.String())
		}
	}
	run(first)
	run(second)

	firstEntries, err := os.ReadDir(first)
	if err != nil {
		t.Fatal(err)
	}
	secondEntries, err := os.ReadDir(second)
	if err != nil {
		t.Fatal(err)
	}
	if len(firstEntries) != len(secondEntries) {
		t.Fatalf("两次产物数不同: %d vs %d", len(firstEntries), len(secondEntries))
	}
	for _, entry := range firstEntries {
		left, err := os.ReadFile(filepath.Join(first, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		right, err := os.ReadFile(filepath.Join(second, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(left, right) {
			t.Fatalf("%s 两次输出不是逐字节一致", entry.Name())
		}
	}

	readme, err := os.ReadFile(filepath.Join(first, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(first, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme) + string(manifest)
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q", want)
		}
	}
}

func TestDiffPackDeterministicE2E(t *testing.T) {
	first := filepath.Join(t.TempDir(), "pack-a")
	second := filepath.Join(t.TempDir(), "pack-b")
	runPack := func(outDir string) {
		t.Helper()
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute([]string{
			"trade-pack",
			"--spec", "../../configs/packs/default-sso-trade-pack.json",
			"--out-dir", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
		}
	}
	runPack(first)
	runPack(second)

	runDiff := func() []byte {
		t.Helper()
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute([]string{
			"diff-pack",
			"--base", first,
			"--head", second,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("diff-pack exit %d\n%s", code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("stderr = %s", stderr.String())
		}
		return stdout.Bytes()
	}
	firstOut := runDiff()
	secondOut := runDiff()
	if !bytes.Equal(firstOut, secondOut) {
		t.Fatal("两次 diff-pack 输出不是逐字节一致")
	}
	text := string(firstOut)
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met", "unchanged"} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, first) || strings.Contains(text, second) {
		t.Fatal("diff-pack 输出不应含绝对磁盘路径")
	}

	jsonOut, jsonErr := bytes.Buffer{}, bytes.Buffer{}
	code := Execute([]string{
		"diff-pack",
		"--base", first,
		"--head", second,
		"--format", "json",
	}, &jsonOut, &jsonErr)
	if code != 0 {
		t.Fatalf("diff-pack json exit %d\n%s", code, jsonErr.String())
	}
	jsonAgain, jsonAgainErr := bytes.Buffer{}, bytes.Buffer{}
	code = Execute([]string{
		"diff-pack",
		"--base", first,
		"--head", second,
		"--format", "json",
	}, &jsonAgain, &jsonAgainErr)
	if code != 0 {
		t.Fatalf("diff-pack json 第二次 exit %d\n%s", code, jsonAgainErr.String())
	}
	if !bytes.Equal(jsonOut.Bytes(), jsonAgain.Bytes()) {
		t.Fatal("两次 diff-pack JSON 输出不是逐字节一致")
	}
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
