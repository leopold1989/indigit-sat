package atomicfile

import (
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"
)

func TestWriteCleansTempWhenPayloadExceedsFileSizeLimit(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "accepted.txt")
	if err := os.WriteFile(out, []byte("previous"), 0o644); err != nil {
		t.Fatal(err)
	}

	signal.Ignore(syscall.SIGXFSZ)
	t.Cleanup(func() { signal.Reset(syscall.SIGXFSZ) })
	var previous syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &previous); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = syscall.Setrlimit(syscall.RLIMIT_FSIZE, &previous)
	})
	limited := previous
	limited.Cur = 0
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limited); err != nil {
		t.Fatal(err)
	}

	err := Write(out, []byte("accepted-bytes"))
	if restore := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &previous); restore != nil {
		t.Fatal(restore)
	}
	if err == nil {
		t.Fatal("超过文件大小上限时应拒绝写出")
	}

	got, readErr := os.ReadFile(out)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != "previous" {
		t.Fatalf("失败写出改动了已有文件: %s", got)
	}
	if temps := leftover(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func TestWriteFollowsDirectorySymlinkAndRejectsFileSymlinkParent(t *testing.T) {
	dir := t.TempDir()
	realParent := filepath.Join(dir, "real-parent")
	if err := os.Mkdir(realParent, 0o755); err != nil {
		t.Fatal(err)
	}
	linkParent := filepath.Join(dir, "link-parent")
	if err := os.Symlink(realParent, linkParent); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(linkParent, "via-link.txt")
	if err := Write(out, []byte("through-dir-link")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(realParent, "via-link.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "through-dir-link" {
		t.Fatalf("经目录符号链接写出 = %s", got)
	}
	if temps := leftover(t, realParent); len(temps) != 0 {
		t.Fatalf("真实父目录留下临时文件 %v", temps)
	}

	fileParent := filepath.Join(dir, "file-parent")
	if err := os.WriteFile(fileParent, []byte("not-a-dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	fileLink := filepath.Join(dir, "file-link")
	if err := os.Symlink(fileParent, fileLink); err != nil {
		t.Fatal(err)
	}
	if err := Write(filepath.Join(fileLink, "out.txt"), []byte("nope")); err == nil {
		t.Fatal("父路径是指向文件的符号链接时应失败")
	}
	kept, err := os.ReadFile(fileParent)
	if err != nil {
		t.Fatal(err)
	}
	if string(kept) != "not-a-dir" {
		t.Fatalf("符号链接目标文件被改写: %s", kept)
	}
}

func TestWriteReplacesTargetSymlinkWithoutRewritingLinkedFile(t *testing.T) {
	dir := t.TempDir()
	linked := filepath.Join(dir, "linked.txt")
	if err := os.WriteFile(linked, []byte("original-target"), 0o644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "output.txt")
	if err := os.Symlink(linked, target); err != nil {
		t.Fatal(err)
	}
	if err := Write(target, []byte("replaced")); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "replaced" {
		t.Fatalf("替换后的目标 = %s", got)
	}
	info, err := os.Lstat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Fatal("原子改名后目标不应再是符号链接")
	}
	kept, err := os.ReadFile(linked)
	if err != nil {
		t.Fatal(err)
	}
	if string(kept) != "original-target" {
		t.Fatalf("被链接文件被改写: %s", kept)
	}
	if temps := leftover(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func TestWriteNestedMissingParentLeavesSiblingUntouched(t *testing.T) {
	dir := t.TempDir()
	sibling := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(sibling, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "missing", "nested", "out.txt")
	if err := Write(missing, []byte("partial")); err == nil {
		t.Fatal("嵌套父目录不存在时应失败")
	}
	got, err := os.ReadFile(sibling)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "keep" {
		t.Fatalf("兄弟文件被改写: %s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "missing")); !os.IsNotExist(err) {
		t.Fatal("失败写出不应创建缺失的父目录")
	}
	if temps := leftover(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}
