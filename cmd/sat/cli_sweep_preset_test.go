package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSweepCLIPresetMatchesSchemeFile(t *testing.T) {
	schemePath := "../../configs/schemes/scheme-a.json"
	formats := []string{"", "json", "csv"}
	for _, format := range formats {
		fileArgs := []string{
			"sweep",
			"--scheme", schemePath,
			"--param", "altitude_m",
			"--from", "500000",
			"--to", "600000",
			"--step", "50000",
		}
		presetArgs := []string{
			"sweep",
			"--preset", "scheme-a",
			"--param", "altitude_m",
			"--from", "500000",
			"--to", "600000",
			"--step", "50000",
		}
		if format != "" {
			fileArgs = append(fileArgs, "--format", format)
			presetArgs = append(presetArgs, "--format", format)
		}
		var fileOut, fileErr, presetOut, presetErr bytes.Buffer
		if code := Execute(fileArgs, &fileOut, &fileErr); code != 0 {
			t.Fatalf("文件扫频 format=%q exit %d\n%s", format, code, fileErr.String())
		}
		if code := Execute(presetArgs, &presetOut, &presetErr); code != 0 {
			t.Fatalf("预设扫频 format=%q exit %d\n%s", format, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("format=%q 时 --preset scheme-a 应与 --scheme 文件逐字节一致", format)
		}
		text := presetOut.String()
		for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
			if !strings.Contains(text, want) {
				t.Fatalf("预设扫频缺少 %q\n%s", want, text)
			}
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-sweep.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"sweep",
		"--preset", "scheme-a",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("预设 --out 文件与 stdout 不一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep",
		"--preset", "scheme-6u-dd",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("6U 预设扫频 exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "scheme-6u-dd") {
		t.Fatalf("6U 预设扫频缺少方案编号\n%s", stdout.String())
	}
}

func TestSweepGridCLIPresetMatchesSchemeFile(t *testing.T) {
	schemePath := "../../configs/schemes/scheme-a.json"
	formats := []string{"", "json", "csv"}
	for _, format := range formats {
		fileArgs := []string{
			"sweep-grid",
			"--scheme", schemePath,
			"--x-param", "altitude_m",
			"--x-min", "500000",
			"--x-max", "600000",
			"--x-steps", "2",
			"--y-param", "ltan_hours",
			"--y-min", "10",
			"--y-max", "11",
			"--y-steps", "2",
		}
		presetArgs := []string{
			"sweep-grid",
			"--preset", "scheme-a",
			"--x-param", "altitude_m",
			"--x-min", "500000",
			"--x-max", "600000",
			"--x-steps", "2",
			"--y-param", "ltan_hours",
			"--y-min", "10",
			"--y-max", "11",
			"--y-steps", "2",
		}
		if format != "" {
			fileArgs = append(fileArgs, "--format", format)
			presetArgs = append(presetArgs, "--format", format)
		}
		var fileOut, fileErr, presetOut, presetErr bytes.Buffer
		if code := Execute(fileArgs, &fileOut, &fileErr); code != 0 {
			t.Fatalf("文件网格 format=%q exit %d\n%s", format, code, fileErr.String())
		}
		if code := Execute(presetArgs, &presetOut, &presetErr); code != 0 {
			t.Fatalf("预设网格 format=%q exit %d\n%s", format, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("format=%q 时 --preset scheme-a 应与 --scheme 文件逐字节一致", format)
		}
		text := presetOut.String()
		for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
			if !strings.Contains(text, want) {
				t.Fatalf("预设网格缺少 %q\n%s", want, text)
			}
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-sweep-grid.json")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"sweep-grid",
		"--preset", "scheme-a",
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "2",
		"--y-param", "ltan_hours",
		"--y-min", "10",
		"--y-max", "11",
		"--y-steps", "2",
		"--format", "json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设网格 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("预设网格 --out 文件与 stdout 不一致")
	}
}

func TestSweepCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	var sweepBase, sweepErr bytes.Buffer
	if code := Execute([]string{
		"sweep",
		"--preset", "scheme-6u-dd",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
	}, &sweepBase, &sweepErr); code != 0 {
		t.Fatalf("基线预设扫频 exit %d\n%s", code, sweepErr.String())
	}
	var gridBase, gridErr bytes.Buffer
	if code := Execute([]string{
		"sweep-grid",
		"--preset", "scheme-a",
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "2",
		"--y-param", "ltan_hours",
		"--y-min", "10",
		"--y-max", "11",
		"--y-steps", "2",
	}, &gridBase, &gridErr); code != 0 {
		t.Fatalf("基线预设网格 exit %d\n%s", code, gridErr.String())
	}

	t.Chdir(t.TempDir())
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"sweep",
		"--preset", "scheme-6u-dd",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录预设扫频 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != sweepBase.String() {
		t.Fatal("跨工作目录预设扫频应与原工作目录逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep-grid",
		"--preset", "scheme-a",
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "2",
		"--y-param", "ltan_hours",
		"--y-min", "10",
		"--y-max", "11",
		"--y-steps", "2",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录预设网格 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != gridBase.String() {
		t.Fatal("跨工作目录预设网格应与原工作目录逐字节一致")
	}
}

func TestSweepCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	cases := [][]string{
		{"sweep", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--preset", "scheme-unknown", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--preset", "a", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--preset", "", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--preset", "scheme-a", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--format", "xml", "--out", out},
		{"sweep", "--preset", "scheme-a", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "extra", "--out", out},
		{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--out", out},
		{"sweep-grid", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--out", out},
		{"sweep-grid", "--preset", "scheme-unknown", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--out", out},
		{"sweep-grid", "--preset", "scheme-a", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--format", "xml", "--out", out},
		{"sweep-grid", "--preset", "scheme-a", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "extra", "--out", out},
		{"sweep-grid", "--preset", "scheme-a", "--x-param", "altitude_m", "--x-min", "-1", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--out", out},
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
	code := Execute([]string{"sweep", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("sweep --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("sweep --help 未同步预设标志:\n%s", helpOut.String())
	}
	helpOut.Reset()
	helpErr.Reset()
	code = Execute([]string{"sweep-grid", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("sweep-grid --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("sweep-grid --help 未同步预设标志:\n%s", helpOut.String())
	}
}
