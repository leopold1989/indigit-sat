package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fuzzTradePackVerifyOutLimit = 4 << 10

func FuzzRequireTradePackVerifyOutOutside(f *testing.F) {
	dir := writeFuzzTradePack(f)
	absDir, err := filepath.Abs(dir)
	if err != nil {
		f.Fatal(err)
	}
	outside := filepath.Join(f.TempDir(), "verify.txt")

	f.Add("")
	f.Add("   ")
	f.Add(outside)
	f.Add("verify.txt")
	f.Add("./verify.txt")
	f.Add("../verify.txt")
	f.Add(absDir)
	f.Add(filepath.Join(absDir, "verify-report.txt"))
	f.Add(filepath.Join(absDir, "nested", "report.json"))
	f.Add(filepath.Join(absDir, "..", filepath.Base(absDir), "escaped.txt"))
	f.Add(absDir + string(os.PathSeparator) + ".." + string(os.PathSeparator) + filepath.Base(absDir) + string(os.PathSeparator) + "dotdot.txt")
	f.Add(filepath.Join(absDir, "compare.md"))
	f.Add(string(os.PathSeparator))
	f.Add("//")
	f.Add(`\`)
	f.Add(`foo\bar`)
	f.Add("foo/bar\\baz")
	f.Add("foo//bar")
	f.Add("foo/./bar")
	f.Add(string([]byte{0}))
	f.Add("out\x00.txt")
	f.Add(filepath.Join(absDir, "nul\x00.txt"))
	f.Add(absDir + "\x00")
	f.Add(strings.Repeat("a", 255))
	f.Add(filepath.Join(absDir+"-sibling", "out.txt"))

	f.Fuzz(func(t *testing.T, outPath string) {
		if len(outPath) > fuzzTradePackVerifyOutLimit {
			return
		}
		err := RequireTradePackVerifyOutOutside(dir, outPath)
		if strings.TrimSpace(outPath) == "" {
			if err != nil {
				t.Fatalf("空 --out 应通过: %v", err)
			}
			return
		}
		if fuzzTradePackVerifyOutLandsInside(dir, outPath) && err == nil {
			t.Fatalf("经绝对/规范路径落入资料包内部的 --out 应拒绝: %q", outPath)
		}
		if err != nil && strings.TrimSpace(err.Error()) == "" {
			t.Fatal("拒绝 --out 时应返回可读错误")
		}
	})
}

func fuzzTradePackVerifyOutLandsInside(dir, outPath string) bool {
	outPath = strings.TrimSpace(outPath)
	if outPath == "" {
		return false
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	realDir, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		realDir = absDir
	}
	absOut, err := filepath.Abs(outPath)
	if err != nil {
		return false
	}
	if fuzzTradePackAbsPathInside(absDir, absOut) || fuzzTradePackAbsPathInside(realDir, absOut) {
		return true
	}
	realOut, ok := fuzzResolveTradePackVerifyOut(absOut)
	if !ok {
		return false
	}
	return fuzzTradePackAbsPathInside(realDir, realOut) || fuzzTradePackAbsPathInside(absDir, realOut)
}

func fuzzResolveTradePackVerifyOut(absOut string) (string, bool) {
	resolved, err := filepath.EvalSymlinks(absOut)
	if err == nil {
		return resolved, true
	}
	parent := filepath.Dir(absOut)
	realParent, parentErr := filepath.EvalSymlinks(parent)
	if parentErr != nil {
		return absOut, true
	}
	return filepath.Join(realParent, filepath.Base(absOut)), true
}

func fuzzTradePackAbsPathInside(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return true
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}
