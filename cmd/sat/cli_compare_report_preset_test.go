package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareReportCLIPresetPairsAndFileMix(t *testing.T) {
	var fileMD, fileErr bytes.Buffer
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &fileMD, &fileErr); code != 0 {
		t.Fatalf("文件对照 exit %d\n%s", code, fileErr.String())
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对预设 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if stdout.String() != fileMD.String() {
		t.Fatal("预设 scheme-a 对 scheme-b 应与既有 --a/--b 文件对照逐字节一致")
	}
	text := stdout.String()
	for _, want := range []string{
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"`simulated`",
		"`unverified`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设对照缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 JSON exit %d\n%s", code, stderr.String())
	}
	js := stdout.String()
	for _, want := range []string{
		`"id": "scheme-a"`,
		`"id": "scheme-6u-dd"`,
		`"output_marking": "simulated"`,
		`"scientific_status": "unverified"`,
		`"sat_req_007": "not_satisfied"`,
		`"stage_f": "not_met"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("预设 JSON 缺少 %q\n%s", want, js)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对文件 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != fileMD.String() {
		t.Fatal("预设对文件应与同一对方案的文件对照逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b-preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("文件对预设 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != fileMD.String() {
		t.Fatal("文件对预设应与同一对方案的文件对照逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-report.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || stdout.String() != fileMD.String() {
		t.Fatal("预设 --out 文件应与 stdout 及文件对照一致")
	}

	jsonOut := filepath.Join(dir, "preset-report.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
		"--format", "json",
		"--out", jsonOut,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 JSON --out exit %d\n%s", code, stderr.String())
	}
	writtenJSON, err := os.ReadFile(jsonOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(writtenJSON) != stdout.String() {
		t.Fatal("预设 JSON --out 文件与 stdout 不一致")
	}
}

func TestCompareReportCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线预设对照 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir(t.TempDir())
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录预设对照 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设对照应与原工作目录逐字节一致")
	}
}

func TestCompareReportCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	cases := [][]string{
		{"compare-report", "--a", "../../configs/schemes/scheme-a.json", "--a-preset", "scheme-a", "--b", "../../configs/schemes/scheme-b.json", "--out", out},
		{"compare-report", "--a", "../../configs/schemes/scheme-a.json", "--b", "../../configs/schemes/scheme-b.json", "--b-preset", "scheme-b", "--out", out},
		{"compare-report", "--a-preset", "scheme-a", "--out", out},
		{"compare-report", "--b-preset", "scheme-b", "--out", out},
		{"compare-report", "--a-preset", "scheme-unknown", "--b-preset", "scheme-a", "--out", out},
		{"compare-report", "--a-preset", "a", "--b-preset", "scheme-b", "--out", out},
		{"compare-report", "--a-preset", "", "--b-preset", "scheme-b", "--out", out},
		{"compare-report", "--a-preset", "scheme-a", "--b-preset", "scheme-b", "--format", "xml", "--out", out},
		{"compare-report", "--a-preset", "scheme-a", "--b-preset", "scheme-b", "extra", "--out", out},
	}
	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		code := Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%v 应退出 2，code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%v 失败时不应写出 --out", args)
		}
	}

	var helpOut, helpErr bytes.Buffer
	code := Execute([]string{"compare-report", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("--help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--a-preset") || !strings.Contains(helpOut.String(), "--b-preset") {
		t.Fatalf("--help 未同步预设标志:\n%s", helpOut.String())
	}
}
