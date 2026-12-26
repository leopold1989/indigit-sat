package application

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func itoa(n int) string {
	return strconv.Itoa(n)
}

func TestRequireExistingTradePackDirBoundaries(t *testing.T) {
	if err := requireExistingTradePackDir("  ", "dir"); err == nil || !strings.Contains(err.Error(), "目录不能为空") {
		t.Fatalf("空目录错误 = %v", err)
	}
	missing := filepath.Join(t.TempDir(), "missing")
	if err := requireExistingTradePackDir(missing, "dir"); err == nil || !strings.Contains(err.Error(), "目录不存在") {
		t.Fatalf("缺失目录错误 = %v", err)
	}
	file := filepath.Join(t.TempDir(), "not-dir")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := requireExistingTradePackDir(file, "dir"); err == nil || !strings.Contains(err.Error(), "路径不是目录") {
		t.Fatalf("文件路径错误 = %v", err)
	}
	blocked := filepath.Join(file, "child")
	if err := requireExistingTradePackDir(blocked, "dir"); err == nil || !strings.Contains(err.Error(), "无法读取目录") {
		t.Fatalf("无法读取目录错误 = %v", err)
	}
}

func TestReadTradePackManifestBytesUnreadable(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, tradePackManifestName), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := readTradePackManifestBytes(dir, "manifest.json"); err == nil || !strings.Contains(err.Error(), "无法读取 manifest.json") {
		t.Fatalf("清单是目录时错误 = %v", err)
	}
}

func TestValidateTradePackRelPathRejectsTraversal(t *testing.T) {
	for _, name := range []string{"foo/../bar", `foo\..\bar`, "foo/bar/.."} {
		if err := validateTradePackRelPath(name); err == nil {
			t.Fatalf("%q 应拒绝", name)
		}
	}
	if err := validateTradePackRelPath("ok/file.json"); err != nil {
		t.Fatal(err)
	}
	if canonicalTradePackRel(".") != "" {
		t.Fatal("点路径应规范成空")
	}
}

func TestTradePackPathInsideAndResolvedBoundaries(t *testing.T) {
	if tradePackPathInside("/tmp/pack", "relative") {
		// Rel of abs vs relative fails; production treats that as inside.
	} else {
		t.Fatal("Rel 失败时应视为仍在目录内")
	}

	dir := t.TempDir()
	inside := filepath.Join(dir, "a.json")
	if err := os.WriteFile(inside, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ensureTradePackPathInside(dir, inside); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(filepath.Dir(dir), "outside.json")
	if err := ensureTradePackPathInside(dir, outside); err == nil || !strings.Contains(err.Error(), "路径越出资料包目录") {
		t.Fatalf("越界路径错误 = %v", err)
	}

	if err := ensureTradePackResolvedInside(filepath.Join(dir, "missing-pack"), inside); err == nil || !strings.Contains(err.Error(), "无法解析资料包目录") {
		t.Fatalf("缺失资料包目录错误 = %v", err)
	}

	missingParent := filepath.Join(dir, "no-parent", "file.json")
	if err := ensureTradePackResolvedInside(dir, missingParent); err == nil || !strings.Contains(err.Error(), "拒绝路径穿越") {
		t.Fatalf("父目录缺失错误 = %v", err)
	}

	pending := filepath.Join(dir, "pending.json")
	if err := ensureTradePackResolvedInside(dir, pending); err != nil {
		t.Fatalf("尚未写出的包内路径应允许: %v", err)
	}

	if _, err := resolveTradePackExisting(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("缺失路径应无法解析")
	}
}

func TestJoinTradePackRelPathRejectsEscape(t *testing.T) {
	dir := t.TempDir()
	if _, err := joinTradePackRelPath(dir, "../escape.json"); err == nil {
		t.Fatal("穿越路径应拒绝")
	}
	got, err := joinTradePackRelPath(dir, "ok.json")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "ok.json" {
		t.Fatalf("拼接路径 = %s", got)
	}
}

func TestValidateTradePackSchemesRejectsEmptyAndDuplicate(t *testing.T) {
	if err := validateTradePackSchemes("base", []TradePackScheme{{SchemeID: "  "}}); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空编号错误 = %v", err)
	}
	dup := []TradePackScheme{
		{SchemeID: "scheme-a", FrozenIdentity: "id", SourceSHA256: "src"},
		{SchemeID: "scheme-a", FrozenIdentity: "id", SourceSHA256: "src"},
	}
	if err := validateTradePackSchemes("base", dup); err == nil || !strings.Contains(err.Error(), "方案编号重复") {
		t.Fatalf("重复编号错误 = %v", err)
	}
	if err := validateTradePackSchemes("base", []TradePackScheme{{SchemeID: "scheme-a", SourceSHA256: "src"}}); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空冻结身份错误 = %v", err)
	}
	if err := validateTradePackSchemes("base", []TradePackScheme{{SchemeID: "scheme-a", FrozenIdentity: "id"}}); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空源哈希错误 = %v", err)
	}
}

func TestVerifyTradePackDiskFileBoundaries(t *testing.T) {
	dir := t.TempDir()
	if _, err := verifyTradePackDiskFile("base", dir, "../x.json", 1, "sha", true); err == nil {
		t.Fatal("穿越路径应拒绝")
	}
	if _, err := verifyTradePackDiskFile("base", dir, "missing.json", 1, "sha", true); err == nil || !strings.Contains(err.Error(), "缺少文件") {
		t.Fatalf("缺失文件错误 = %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "as-dir.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := verifyTradePackDiskFile("base", dir, "as-dir.json", 1, "sha", true); err == nil || !strings.Contains(err.Error(), "无法读取文件") {
		t.Fatalf("目录文件错误 = %v", err)
	}

	body := []byte("hello")
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	n, sha := tradePackContentDigest(body)
	if _, err := verifyTradePackDiskFile("base", dir, "note.txt", n+1, sha, true); err == nil || !strings.Contains(err.Error(), "字节数与清单不符") {
		t.Fatalf("字节数不符错误 = %v", err)
	}
	if _, err := verifyTradePackDiskFile("base", dir, "note.txt", n, "deadbeef", true); err == nil || !strings.Contains(err.Error(), "SHA-256 与清单不符") {
		t.Fatalf("哈希不符错误 = %v", err)
	}
	got, err := verifyTradePackDiskFile("base", dir, "note.txt", n, sha, true)
	if err != nil {
		t.Fatal(err)
	}
	if got.bytes != n || got.sha256 != sha {
		t.Fatalf("核验结果 = %#v", got)
	}
}

func TestLoadTradePackSideRejectsBadManifestArtifacts(t *testing.T) {
	dir := t.TempDir()
	body := []byte("x")
	n, sha := tradePackContentDigest(body)
	manifest := `{
  "title": "t",
  "spec_sha256": "abc",
  "artifacts": [
    {"name": "a.json", "bytes": ` + itoa(n) + `, "sha256": "` + sha + `"},
    {"name": "a.json", "bytes": ` + itoa(n) + `, "sha256": "` + sha + `"}
  ]
}`
	if err := os.WriteFile(filepath.Join(dir, tradePackManifestName), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.json"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTradePackSide("base", dir); err == nil || !strings.Contains(err.Error(), "清单内文件名重复") {
		t.Fatalf("重复产物错误 = %v", err)
	}

	neg := `{
  "title": "t",
  "spec_sha256": "abc",
  "artifacts": [{"name": "a.json", "bytes": -1, "sha256": "x"}]
}`
	if err := os.WriteFile(filepath.Join(dir, tradePackManifestName), []byte(neg), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTradePackSide("base", dir); err == nil || !strings.Contains(err.Error(), "字节数不能为负") {
		t.Fatalf("负字节错误 = %v", err)
	}

	emptySHA := `{
  "title": "t",
  "spec_sha256": "abc",
  "artifacts": [{"name": "a.json", "bytes": 1, "sha256": "  "}]
}`
	if err := os.WriteFile(filepath.Join(dir, tradePackManifestName), []byte(emptySHA), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTradePackSide("base", dir); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空哈希错误 = %v", err)
	}
}
