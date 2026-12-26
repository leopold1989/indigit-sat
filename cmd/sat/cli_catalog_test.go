package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	src := "../../docs/references/orbit/gp-catnr-39084.csv"
	raw, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "local.csv")
	run := func(code int, args ...string) string {
		t.Helper()
		stdout.Reset()
		stderr.Reset()
		if got := Execute(append([]string{"catalog"}, args...), &stdout, &stderr); got != code || (code != 0 && (stdout.Len() != 0 || stderr.Len() == 0)) {
			t.Fatalf("%v: %d %v", args, got, stderr.String())
		}
		return stdout.String()
	}
	if text := run(0, "--csv", src); !strings.Contains(text, "LANDSAT 8") || !strings.Contains(text, "local_csv") || !strings.Contains(text, "TEME") {
		t.Fatal(text)
	}
	if text := run(0, "--csv", src, "--out", out, "--format", "csv"); text != string(raw) {
		t.Fatal(text)
	}
	run(0, "-h")
	run(2)
	run(2, "--csv", src, "extra")
	run(2, "--csv", src, "--norad", "39084")
	run(2, "--csv", out, "--out", out)
	run(2, "--norad", "-1")
	run(2, "--csv", " ")
	run(2, "--norad", "39084", "--format", "unknown")
	run(1, "--csv", filepath.Join(dir, "absent"), "--out", out)
	if got, err := os.ReadFile(out); err != nil || !bytes.Equal(got, raw) {
		t.Fatal("失败破坏已有文件")
	}
	// 预先放入本地缓存，只测试命令装配。即使缓存失效也不允许测试访问外网。
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("LocalAppData", dir)
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cache, "indigit-sat", "gp")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "39084.csv"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if text := run(0, "--norad", "39084"); !strings.Contains(text, `"source": "cache"`) {
		t.Fatal(text)
	}
}
