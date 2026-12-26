package atomicfile

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteRejectsEmptyPath(t *testing.T) {
	if err := Write("", []byte("nope")); err == nil {
		t.Fatal("空路径应拒绝")
	}
}

func TestWriteCreatesNewFileAndEmptyPayload(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "created.txt")
	if err := Write(out, []byte("fresh")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte("fresh")) {
		t.Fatalf("新建文件 = %s", got)
	}

	empty := filepath.Join(dir, "empty.txt")
	if err := Write(empty, []byte{}); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(empty)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("空载荷写出 %d 字节", len(got))
	}
	if temps := leftover(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func TestWriteRejectsParentThatIsAFile(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(parent, []byte("file"), 0o644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(parent, "out.txt")
	if err := Write(target, []byte("partial")); err == nil {
		t.Fatal("父路径是文件时应失败")
	}
	info, err := os.Stat(parent)
	if err != nil || info.IsDir() {
		t.Fatal("原文件应保持为文件")
	}
	got, err := os.ReadFile(parent)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "file" {
		t.Fatalf("父文件被改写: %s", got)
	}
	if temps := leftover(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func TestWriteReadOnlyDirectoryLeavesExistingFileAndNoTemp(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Fatal("权限失败路径需要非 root 进程")
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "accepted.txt")
	if err := os.WriteFile(out, []byte("previous"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(dir, 0o755)
	})

	if err := Write(out, []byte("accepted")); err == nil {
		t.Fatal("只读目录应拒绝写出")
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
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
}

func TestWriteReplaceKeepsTargetAndCleansTemp(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(nested, "report.txt")
	if err := Write(out, []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := Write(out, []byte("second")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "second" {
		t.Fatalf("替换结果 = %s", got)
	}
	if temps := leftover(t, nested); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
	if temps := leftover(t, dir); len(temps) != 0 {
		t.Fatalf("父目录留下临时文件 %v", temps)
	}
}
