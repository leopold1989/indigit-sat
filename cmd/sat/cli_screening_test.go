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
