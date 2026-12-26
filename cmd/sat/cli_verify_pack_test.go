package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyPackCLIDefaultPack(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "pack")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"trade-pack",
		"--spec", "../../configs/packs/default-sso-trade-pack.json",
		"--out-dir", outDir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("verify-pack exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat verify-pack",
		"通过",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("verify-pack json exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"ok": true`) {
		t.Fatalf("json stdout = %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--format", "text"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("verify-pack text exit %d\n%s", code, stderr.String())
	}
	first := stdout.String()
	stdout.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--format", "text"}, &stdout, &stderr)
	if code != 0 || stdout.String() != first {
		t.Fatal("重复执行 text 不是逐字节一致")
	}

	textOut := filepath.Join(t.TempDir(), "verify.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--out", textOut}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("text --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(textOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || stdout.String() != first {
		t.Fatal("text --out 应与默认 stdout 逐字节一致，且 stdout 仍打印同一份报告")
	}

	jsonOut := filepath.Join(t.TempDir(), "verify.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--format", "json", "--out", jsonOut}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json --out exit %d\n%s", code, stderr.String())
	}
	jsonBody, err := os.ReadFile(jsonOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(jsonBody) != stdout.String() {
		t.Fatal("json --out 文件与 stdout 不一致")
	}
	if !strings.Contains(stdout.String(), `"ok": true`) {
		t.Fatalf("json --out stdout = %s", stdout.String())
	}
}

func TestVerifyPackCLIDetectsFailureAndRejectsBadFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"verify-pack"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "用法:") {
		t.Fatalf("缺参数时应打印用法: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", "pack", "--format", "md"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "text 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", "pack", "extra"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	missing := filepath.Join(t.TempDir(), "missing-pack")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", missing}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("缺失目录应失败，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") && !strings.Contains(stderr.String(), "目录") {
		t.Fatalf("缺失目录应给出中文错误: %s", stderr.String())
	}

	outDir := filepath.Join(t.TempDir(), "pack")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"trade-pack",
		"--spec", "../../configs/packs/default-sso-trade-pack.json",
		"--out-dir", outDir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
	}
	if err := os.WriteFile(filepath.Join(outDir, "compare.md"), []byte("tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--format", "json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("篡改后应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if stdout.Len() == 0 {
		t.Fatal("核验失败仍应输出完整报告")
	}
	if !strings.Contains(stdout.String(), `"ok": false`) || !strings.Contains(stdout.String(), "compare.md") {
		t.Fatalf("失败报告应点名 compare.md: %s", stdout.String())
	}

	failJSON := stdout.String()
	failOut := filepath.Join(t.TempDir(), "verify-fail.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--format", "json", "--out", failOut}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("篡改后 --out 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	failBody, err := os.ReadFile(failOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(failBody) != stdout.String() || stdout.String() != failJSON {
		t.Fatal("失败时 --out 与 stdout 应写出同一份完整诊断")
	}

	failTextOut := filepath.Join(t.TempDir(), "verify-fail.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--out", failTextOut}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("篡改后 text --out 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	failTextBody, err := os.ReadFile(failTextOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(failTextBody) != stdout.String() {
		t.Fatal("失败时 text --out 与 stdout 不一致")
	}
	if !strings.Contains(stdout.String(), "未通过") || !strings.Contains(stdout.String(), "compare.md") {
		t.Fatalf("失败 text 报告应点名 compare.md: %s", stdout.String())
	}
}

func TestVerifyPackCLIOutGuards(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "pack")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"trade-pack",
		"--spec", "../../configs/packs/default-sso-trade-pack.json",
		"--out-dir", outDir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
	}
	before := map[string]string{}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		body, readErr := os.ReadFile(filepath.Join(outDir, entry.Name()))
		if readErr != nil {
			t.Fatal(readErr)
		}
		before[entry.Name()] = string(body)
	}

	inside := filepath.Join(outDir, "verify-report.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--out", inside}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("资料包内 --out 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "--out") {
		t.Fatalf("资料包内 --out 应给出中文错误: %s", stderr.String())
	}
	if _, err := os.Stat(inside); !os.IsNotExist(err) {
		t.Fatal("资料包内 --out 不应创建文件")
	}

	badFormatOut := filepath.Join(t.TempDir(), "bad-format.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", outDir, "--format", "xml", "--out", badFormatOut}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(badFormatOut); !os.IsNotExist(err) {
		t.Fatal("非法 --format 不应创建 --out")
	}

	missingOut := filepath.Join(t.TempDir(), "missing-dir.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", filepath.Join(t.TempDir(), "missing-pack"), "--out", missingOut}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("缺失目录应失败，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(missingOut); !os.IsNotExist(err) {
		t.Fatal("目录无法读取时不应创建 --out")
	}

	after, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("核验后资料包文件数变化: %d -> %d", len(before), len(after))
	}
	for name, body := range before {
		got, readErr := os.ReadFile(filepath.Join(outDir, name))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if string(got) != body {
			t.Fatalf("核验改写了资料包文件 %s", name)
		}
	}
}

func TestDiffPackCLIRejectsBadFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"diff-pack"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "用法:") {
		t.Fatalf("缺参数时应打印用法: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"diff-pack", "--base", "a", "--head", "b", "--format", "csv"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "md 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"diff-pack", "--base", "a", "--head", "b", "extra"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}
}

func TestDiffPackCLIFailureDoesNotWriteOut(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "diff.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-pack",
		"--base", filepath.Join(dir, "missing-base"),
		"--head", filepath.Join(dir, "missing-head"),
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("缺失目录应失败，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
}
