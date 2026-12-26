package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestCanonicalTradePackRel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "dot", in: ".", want: ""},
		{name: "simple", in: "compare.json", want: "compare.json"},
		{name: "nested", in: "nested/compare.json", want: "nested/compare.json"},
		{name: "dot segments", in: "a/./b", want: "a/b"},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := canonicalTradePackRel(tc.in); got != tc.want {
				t.Fatalf("canonicalTradePackRel(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestTradePackPathInside(t *testing.T) {
	dir := t.TempDir()
	inside := filepath.Join(dir, "compare.json")
	if err := os.WriteFile(inside, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "inside file", path: inside, want: true},
		{name: "pack root", path: dir, want: true},
		{name: "outside file", path: outside, want: false},
		{name: "parent dir", path: filepath.Dir(dir), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tradePackPathInside(dir, tc.path); got != tc.want {
				t.Fatalf("tradePackPathInside(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

func TestEnsureTradePackPathInside(t *testing.T) {
	dir := t.TempDir()
	inside := filepath.Join(dir, "artifact.json")
	if err := os.WriteFile(inside, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "remote.json")
	if err := os.WriteFile(outside, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("legal inside", func(t *testing.T) {
		if err := ensureTradePackPathInside(dir, inside); err != nil {
			t.Fatalf("legal path: %v", err)
		}
	})
	t.Run("outside via abs", func(t *testing.T) {
		if err := ensureTradePackPathInside(dir, outside); err == nil {
			t.Fatal("outside path should fail")
		} else if !strings.Contains(err.Error(), "越出") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("outside via dotdot join", func(t *testing.T) {
		escaped := filepath.Join(dir, "..", filepath.Base(dir), "..", "escaped.json")
		if err := ensureTradePackPathInside(dir, escaped); err == nil {
			t.Fatal("path escaping via .. should fail")
		}
	})
}

func TestEnsureTradePackResolvedInsideSymlinks(t *testing.T) {
	pack := t.TempDir()
	legal := filepath.Join(pack, "legal.txt")
	if err := os.WriteFile(legal, []byte("ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(pack, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(sub, "inner.txt")
	if err := os.WriteFile(inner, []byte("inner\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	insideLink := filepath.Join(pack, "link-inner.txt")
	if err := os.Symlink(inner, insideLink); err != nil {
		t.Fatal(err)
	}

	t.Run("symlink target stays inside pack", func(t *testing.T) {
		if err := ensureTradePackResolvedInside(pack, insideLink); err != nil {
			t.Fatalf("in-pack symlink should pass: %v", err)
		}
	})

	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(legal); err != nil {
		t.Fatal(err)
	}
	escapeLink := filepath.Join(pack, "legal.txt")
	if err := os.Symlink(outside, escapeLink); err != nil {
		t.Fatal(err)
	}
	t.Run("symlink escapes pack", func(t *testing.T) {
		err := ensureTradePackResolvedInside(pack, escapeLink)
		if err == nil {
			t.Fatal("escaping symlink should fail")
		}
		if !strings.Contains(err.Error(), "逃逸") && !strings.Contains(err.Error(), "符号链接") {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestJoinTradePackRelPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ok.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		rel     string
		wantErr string
	}{
		{name: "legal", rel: "ok.json", wantErr: ""},
		{name: "empty", rel: "  ", wantErr: "不能为空"},
		{name: "absolute unix", rel: "/etc/passwd", wantErr: "绝对路径"},
		{name: "dotdot", rel: "../secret", wantErr: "路径穿越"},
		{name: "nested legal", rel: "missing/nested.json", wantErr: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := joinTradePackRelPath(dir, tc.rel)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("joinTradePackRelPath: %v", err)
				}
				if !tradePackPathInside(dir, got) {
					t.Fatalf("joined path %q not inside %q", got, dir)
				}
				return
			}
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestLoadTradePackManifest(t *testing.T) {
	validBody := `{
  "title": "离线资料包",
  "spec_sha256": "sha256:0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f",
  "schemes": [],
  "artifacts": [],
  "honesty": {
    "output_marking": "simulated",
    "scientific_status": "unverified",
    "sat_req_007": "not_satisfied",
    "stage_f": "not_met",
    "note": "test"
  }
}`

	t.Run("valid manifest", func(t *testing.T) {
		dir := writeTradePackManifestDir(t, validBody)
		raw, manifest, err := loadTradePackManifest(dir, "dir", "manifest.json", "manifest.json")
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) == 0 || manifest.Title != "离线资料包" {
			t.Fatalf("manifest = %#v", manifest)
		}
		if manifest.SpecSHA256 == "" {
			t.Fatal("spec_sha256 missing")
		}
	})

	t.Run("missing directory", func(t *testing.T) {
		_, _, err := loadTradePackManifest(filepath.Join(t.TempDir(), "missing"), "dir", "manifest.json", "manifest.json")
		if err == nil {
			t.Fatal("missing dir should fail")
		}
		var input *core.InputError
		if !asInputError(err, &input) || input.Reason != "目录不存在" {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("not a directory", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "file.txt")
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, _, err := loadTradePackManifest(file, "dir", "manifest.json", "manifest.json")
		if err == nil {
			t.Fatal("file path should fail")
		}
		var input *core.InputError
		if !asInputError(err, &input) || !strings.Contains(input.Reason, "不是目录") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("missing manifest file", func(t *testing.T) {
		dir := t.TempDir()
		_, _, err := loadTradePackManifest(dir, "dir", "manifest.json", "manifest.json")
		if err == nil {
			t.Fatal("missing manifest should fail")
		}
		var input *core.InputError
		if !asInputError(err, &input) || !strings.Contains(input.Reason, "manifest.json") {
			t.Fatalf("error = %v", err)
		}
	})

	manifestCases := []struct {
		name    string
		body    string
		wantSub string
	}{
		{name: "invalid json", body: "{not json", wantSub: "JSON 无法解析"},
		{name: "trailing garbage", body: validBody + "\n{}", wantSub: "多余内容"},
		{name: "unknown field", body: strings.Replace(validBody, `"title"`, `"unknown":true,"title"`, 1), wantSub: "JSON 无法解析"},
		{name: "empty title", body: strings.Replace(validBody, "离线资料包", "", 1), wantSub: "title 不能为空"},
		{name: "empty spec sha", body: strings.Replace(validBody, "sha256:0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f", "", 1), wantSub: "spec_sha256 不能为空"},
	}
	for _, tc := range manifestCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			dir := writeTradePackManifestDir(t, tc.body)
			_, _, err := loadTradePackManifest(dir, "dir", "manifest.json", "manifest.json")
			if err == nil {
				t.Fatal("expected error")
			}
			var input *core.InputError
			if !asInputError(err, &input) {
				t.Fatalf("expected *core.InputError, got %T %v", err, err)
			}
			if !strings.Contains(input.Reason, tc.wantSub) {
				t.Fatalf("reason = %q, want substring %q (full err %v)", input.Reason, tc.wantSub, err)
			}
		})
	}
}

func TestValidateTradePackRelPathDirect(t *testing.T) {
	t.Parallel()
	bad := []string{"", " ", "/abs", `\\server\share`, "..", "a/../b", "../x"}
	for _, rel := range bad {
		rel := rel
		t.Run("reject_"+rel, func(t *testing.T) {
			t.Parallel()
			if err := validateTradePackRelPath(rel); err == nil {
				t.Fatalf("validateTradePackRelPath(%q) should fail", rel)
			}
		})
	}
	if err := validateTradePackRelPath("artifacts/compare.json"); err != nil {
		t.Fatalf("legal rel path: %v", err)
	}
}

func writeTradePackManifestDir(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, tradePackManifestName), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadTradePackManifestMatchesBuiltPack(t *testing.T) {
	dir := writeVerifyTradePack(t)
	raw, manifest, err := loadTradePackManifest(dir, "dir", "manifest.json", "manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 10 || manifest.Title == "" || manifest.SpecSHA256 == "" {
		t.Fatalf("built pack manifest unusable: len=%d %#v", len(raw), manifest)
	}
	if manifest.Honesty.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("honesty output_marking = %q", manifest.Honesty.OutputMarking)
	}
}
