package atomicfile

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteReplacesOnlyAfterSuccess(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "accepted.txt")
	if err := os.WriteFile(out, []byte("previous"), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "no-such-dir", "out.txt")
	if err := Write(missing, []byte("partial")); err == nil {
		t.Fatal("父目录不存在时应失败")
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "previous" {
		t.Fatalf("失败写出改动了已有文件: %s", got)
	}
	if temps := leftover(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
	if err := Write(out, []byte("accepted")); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte("accepted")) {
		t.Fatalf("写出结果 = %s", got)
	}
}

func TestWriteOntoDirectoryLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "blocked")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Write(target, []byte("nope")); err == nil {
		t.Fatal("把文件改名成目录应失败")
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		t.Fatal("原目录应保持为目录")
	}
	if temps := leftover(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func leftover(t *testing.T, dir string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, ".indigit-sat-*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	return matches
}
