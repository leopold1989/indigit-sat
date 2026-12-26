package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestThreeUPresetsOffline(t *testing.T) {
	t.Chdir(t.TempDir())
	run := func(args ...string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := Execute(args, &stdout, &stderr); code != 0 {
			t.Fatalf("%v exit %d: %s", args, code, stderr.String())
		}
		return stdout.String()
	}
	for _, id := range []string{"3u-dd", "3u-am"} {
		run("init-scheme", "--from", id, "--out", id+".json")
		run("validate", "--scheme", id+".json")
		if run("run", "--scheme", id+".json") != run("run", "--preset", "scheme-"+id) {
			t.Fatalf("%s 嵌入与克隆结果不一致", id)
		}
	}
	if !strings.Contains(run("compare-factor", "--factor", "ltan", "--base-preset", "scheme-3u-dd", "--other-preset", "scheme-3u-am"), "difference_class: single_factor") {
		t.Fatal("预设对照应只改变 LTAN")
	}
	run("init-pack", "--from", "3u-sso", "--out", "pack.json")
	run("trade-pack", "--spec", "pack.json", "--out-dir", "trade")
	run("verify-pack", "--dir", "trade")
}
