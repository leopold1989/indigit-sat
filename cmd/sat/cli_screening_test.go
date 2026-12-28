package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScreeningFlagsAndFailures(t *testing.T) {
	for _, base := range [][]string{
		{"sweep", "--param", "ltan_hours", "--from", "6", "--to", "9", "--step", "1"},
		{"sweep-grid", "--x-param", "ltan_hours", "--x-min", "6", "--x-max", "9", "--x-steps", "4", "--y-param", "altitude_m", "--y-min", "520000", "--y-max", "530000", "--y-steps", "2"},
	} {
		args := append(base, "--preset", "scheme-3u-dd", "--format", "json")
		var stdout, stderr bytes.Buffer
		if code := Execute(args, &stdout, &stderr); code != 0 || strings.Contains(stdout.String(), "\"screening\"") {
			t.Fatalf("%v: %s", args, stderr.String())
		}
		for _, extra := range [][]string{
			{"--min-power-margin-w", "NaN"}, {"--min-temp-c", "-Inf"}, {"--max-temp-c", "bad"},
			{"--min-temp-c", "60", "--max-temp-c", "-60"},
		} {
			out := filepath.Join(t.TempDir(), "kept")
			if err := os.WriteFile(out, []byte("original"), 0600); err != nil {
				t.Fatal(err)
			}
			stdout.Reset()
			stderr.Reset()
			invalid := append(append(args, "--out", out), extra...)
			if code := Execute(invalid, &stdout, &stderr); code == 0 || stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatal(invalid)
			}
			if raw, err := os.ReadFile(out); err != nil || string(raw) != "original" {
				t.Fatal(invalid)
			}
		}
	}
}

// 工作台筛选示例按需加载，原有首屏及无约束的对照夹具保持不动。
func TestScreeningWorkbenchFixtures(t *testing.T) {
	for _, name := range []string{"scheme-a", "scheme-6u-dd", "scheme-3u-dd", "grid-3u"} {
		t.Run(name, func(t *testing.T) {
			args := []string{"sweep", "--preset", name, "--param", "ltan_hours", "--from", "6", "--to", "12", "--step", "1"}
			if name == "grid-3u" {
				args = []string{"sweep-grid", "--preset", "scheme-3u-dd", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "540000", "--x-steps", "3", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "12", "--y-steps", "4"}
			}
			args = append(args, "--min-power-margin-w", "0", "--min-temp-c", "-60", "--max-temp-c", "70", "--format", "json")
			var stdout, stderr bytes.Buffer
			if code := Execute(args, &stdout, &stderr); code != 0 {
				t.Fatal(stderr.String())
			}
			raw, err := os.ReadFile(filepath.Join("..", "..", "workbench", "public", "fixtures", "screening", name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(raw, stdout.Bytes()) {
				t.Fatalf("示例与 sat %s 不一致", strings.Join(args, " "))
			}
		})
	}
}

func TestScreeningCheckDifferenceExample(t *testing.T) {
	for _, size := range []string{"3u", "6u"} {
		var out, diag bytes.Buffer
		if code := Execute([]string{"sweep", "--preset", "scheme-" + size + "-dd", "--param", "ltan_hours",
			"--from", "6", "--to", "12", "--step", "1", "--min-power-margin-w", "3",
			"--min-temp-c", "-60", "--max-temp-c", "20", "--format", "json"}, &out, &diag); code != 0 {
			t.Fatal(diag.String())
		}
		raw, err := os.ReadFile(filepath.Join("..", "..", "workbench", "public", "fixtures", "screening", "pair", "checks-"+size+".json"))
		if err != nil || !bytes.Equal(raw, out.Bytes()) {
			t.Fatalf("%s 单项差异示例与命令输出不一致: %v", size, err)
		}
	}
}
