package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

func TestTradePackCLIDefaultPack(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "pack")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"trade-pack",
		"--spec", "../../configs/packs/default-sso-trade-pack.json",
		"--out-dir", outDir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if !strings.Contains(stdout.String(), "权衡资料包已写出") || !strings.Contains(stdout.String(), "产物数:") {
		t.Fatalf("stdout = %s", stdout.String())
	}

	want := []string{
		"compare.md",
		"compare.json",
		"batch-compare.md",
		"batch-compare.json",
		"batch-compare.csv",
		"sweep-altitude.md",
		"sweep-altitude.json",
		"sweep-altitude.csv",
		"sweep-ltan.md",
		"sweep-ltan.json",
		"sweep-ltan.csv",
		"README.md",
		"manifest.json",
	}
	for _, name := range want {
		body, err := os.ReadFile(filepath.Join(outDir, name))
		if err != nil {
			t.Fatalf("缺少 %s: %s", name, err)
		}
		if len(body) == 0 {
			t.Fatalf("%s 是空文件", name)
		}
	}
	readme, err := os.ReadFile(filepath.Join(outDir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(outDir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme) + string(manifest)
	for _, item := range []string{
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
	} {
		if !strings.Contains(text, item) {
			t.Fatalf("资料包缺少 %q", item)
		}
	}
}

func TestTradePackCLIPresetDefaultMatchesSpecBytes(t *testing.T) {
	specDir := filepath.Join(t.TempDir(), "spec-pack")
	presetDir := filepath.Join(t.TempDir(), "preset-pack")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"trade-pack",
		"--spec", "../../configs/packs/default-sso-trade-pack.json",
		"--out-dir", specDir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("spec trade-pack exit %d\n%s", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"trade-pack",
		"--preset", "default-sso",
		"--out-dir", presetDir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("preset trade-pack exit %d\n%s", code, stderr.String())
	}
	assertTradePackDirsEqual(t, specDir, presetDir)
}

func TestTradePackCLIRejectsBadInputs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"trade-pack"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "用法:") {
		t.Fatalf("缺参数时应打印用法: %s", stderr.String())
	}
	if !strings.Contains(stderr.String(), "--spec 与 --preset 必须二选一") {
		t.Fatalf("缺参数时应说明二选一: %s", stderr.String())
	}

	dir := t.TempDir()
	outDir := filepath.Join(dir, "both")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"trade-pack",
		"--spec", "../../configs/packs/default-sso-trade-pack.json",
		"--preset", "default-sso",
		"--out-dir", outDir,
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("同传 --spec 与 --preset 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "--spec 与 --preset 必须二选一") {
		t.Fatalf("同传 stderr = %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"trade-pack",
		"--preset", "no-such-pack",
		"--out-dir", filepath.Join(dir, "unknown"),
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知 preset 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("未知 preset stderr = %s", stderr.String())
	}

	dir = t.TempDir()
	outDir = filepath.Join(dir, "pack")
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte(`{"title":"坏编号","sweeps":[{"id":"../x","scheme":"../../configs/schemes/scheme-a.json","param":"altitude_m","from":450000,"to":500000,"step":25000}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"trade-pack", "--spec", bad, "--out-dir", outDir}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("非法 id 应失败，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("非法 id stderr = %s", stderr.String())
	}
	if _, err := os.Stat(outDir); !os.IsNotExist(err) {
		t.Fatal("失败时不应留下输出目录")
	}

	empty := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(empty, []byte(`{"title":"空作业"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"trade-pack", "--spec", empty, "--out-dir", outDir}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("空作业清单应失败，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(outDir); !os.IsNotExist(err) {
		t.Fatal("空作业失败时不应留下输出目录")
	}
}

func TestShowPackCLIFormatsAndDefaultPack(t *testing.T) {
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
	code = Execute([]string{"show-pack", "--dir", outDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("show-pack exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"权衡资料包摘要",
		"indigit-sat show-pack",
		"产物数量: 13",
		"compare.md",
		"manifest.json",
		"sha256_prefix:",
		"sat verify-pack",
		"静态清单摘要",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("默认 text 缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, outDir) {
		t.Fatal("text 不应含绝对磁盘路径")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-pack", "--dir", outDir, "--format", "markdown"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, stderr.String())
	}
	md := stdout.String()
	if !strings.Contains(md, "# 权衡资料包摘要") || !strings.Contains(md, "SHA-256 前缀") {
		t.Fatalf("markdown 摘要不完整\n%s", md)
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-pack", "--dir", outDir, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report["artifact_count"] != float64(13) {
		t.Fatalf("json artifact_count = %#v", report["artifact_count"])
	}
	artifacts, ok := report["artifacts"].([]any)
	if !ok || len(artifacts) != 13 {
		t.Fatalf("json artifacts = %#v", report["artifacts"])
	}
	first, _ := artifacts[0].(map[string]any)
	sha, _ := first["sha256"].(string)
	if !strings.HasPrefix(sha, "sha256:") || len(strings.TrimPrefix(sha, "sha256:")) != 64 {
		t.Fatalf("json 应保留完整 SHA-256: %#v", first)
	}
}

func TestShowPackCLIExitCodesAndOut(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"show-pack"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "用法:") {
		t.Fatalf("缺参数时应打印用法: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-pack", "--dir", "pack", "--format", "csv"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "text、markdown 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-pack", "--dir", "pack", "extra"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing-pack")
	failOut := filepath.Join(dir, "fail.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-pack", "--dir", missing, "--out", failOut}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("缺失目录应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
	if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
		t.Fatalf("失败时残留临时文件: %v", leftover)
	}

	malformed := filepath.Join(dir, "malformed")
	if err := os.Mkdir(malformed, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(malformed, "manifest.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	malformedOut := filepath.Join(dir, "malformed.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-pack", "--dir", malformed, "--out", malformedOut}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("畸形 JSON 应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(malformedOut); !os.IsNotExist(err) {
		t.Fatal("畸形 JSON 失败时不应写出 --out")
	}

	outDir := filepath.Join(dir, "pack")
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
	okOut := filepath.Join(dir, "summary.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-pack", "--dir", outDir, "--out", okOut}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(okOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("--out 文件与 stdout 不一致")
	}
}

func TestListPacksCLIFormatsAndHashes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"list-packs"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("默认 text exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"内置权衡资料包模板索引",
		"default-sso",
		"6u-sso",
		"preset:scheme-a",
		"preset:scheme-b",
		"preset:scheme-6u-dd",
		"preset:scheme-6u-am",
		"init_spec_sha256:",
		"仅展示内置权衡资料包模板的结构摘要与 SHA-256 身份",
		"未运行仿真求解",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("默认 text 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-packs", "--format", "markdown"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, stderr.String())
	}
	md := stdout.String()
	if !strings.Contains(md, "# 内置权衡资料包模板索引") || !strings.Contains(md, "| id |") {
		t.Fatalf("markdown 索引表不完整\n%s", md)
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-packs", "--format", "md"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("md exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != md {
		t.Fatal("--format md 应与 --format markdown 逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-packs", "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	packs, ok := report["packs"].([]any)
	if !ok || len(packs) != 2 {
		t.Fatalf("json packs = %#v", report["packs"])
	}
	if report["output_marking"] != "simulated" || report["scientific_status"] != "unverified" {
		t.Fatalf("json 诚实标记 = %#v", report)
	}
	if report["sat_req_007"] != "not_satisfied" || report["stage_f"] != "not_met" {
		t.Fatalf("json 诚实边界 = %#v", report)
	}
	if _, ok := report["honesty_note"].(string); !ok {
		t.Fatalf("json 缺少 honesty_note: %#v", report)
	}
	first, _ := packs[0].(map[string]any)
	second, _ := packs[1].(map[string]any)
	if first["id"] != "default-sso" || second["id"] != "6u-sso" {
		t.Fatalf("json 顺序 = %#v / %#v", first, second)
	}

	for _, from := range []string{"default-sso", "6u-sso"} {
		specPath := filepath.Join(t.TempDir(), from+".json")
		var initOut, initErr bytes.Buffer
		initCode := Execute([]string{"init-pack", "--from", from, "--out", specPath}, &initOut, &initErr)
		if initCode != 0 {
			t.Fatalf("init-pack %s exit %d\n%s", from, initCode, initErr.String())
		}
		body, err := os.ReadFile(specPath)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		want := "sha256:" + hex.EncodeToString(sum[:])
		entry := first
		if from == "6u-sso" {
			entry = second
		}
		if entry["init_spec_sha256"] != want {
			t.Fatalf("%s init_spec_sha256 = %v, init-pack = %s", from, entry["init_spec_sha256"], want)
		}
		if !strings.Contains(initOut.String(), want) {
			t.Fatalf("init-pack %s 摘要缺少 %s\n%s", from, want, initOut.String())
		}
	}
}

func TestListPacksCLIRejectsBadFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"list-packs", "--format", "csv"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "text、markdown、md 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-packs", "extra"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	dir := t.TempDir()
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-packs", "--out", dir}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("--out 指向目录应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "目录") {
		t.Fatalf("--out 指向目录应给出中文错误: %s", stderr.String())
	}
}

func TestListPacksCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "packs.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"list-packs",
		"--format", "markdown",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("--out 文件与 stdout 不一致")
	}

	failOut := filepath.Join(dir, "fail.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"list-packs",
		"--format", "xml",
		"--out", failOut,
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("失败时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
	if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
		t.Fatalf("失败时残留临时文件: %v", leftover)
	}
}

func TestListPacksCLIFromTempDir(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{"list-packs", "--format", "json"}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("仓库内 list-packs exit %d\n%s", code, baselineErr.String())
	}
	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"list-packs", "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("/tmp list-packs exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("/tmp 下 list-packs 应与仓库内输出逐字节一致")
	}
}

func TestInitPackCLIWritesCrossDirSpec(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "default-sso.json")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"init-pack", "--out", specPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("init-pack exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"资料包规范已写出",
		"模板来源: default-sso",
		"simulated",
		"unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("stdout 缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, specPath) {
		t.Fatal("摘要含有绝对磁盘路径")
	}
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"preset:scheme-a"`)) {
		t.Fatalf("规范未写出 preset: 引用\n%s", raw)
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-pack", "--out", specPath, "--from", "6u-sso"}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("已存在文件应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝覆盖") {
		t.Fatalf("拒绝覆盖 stderr = %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-pack", "--out", specPath, "--from", "6u-sso", "--force"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--force exit %d\n%s", code, stderr.String())
	}
	forced, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(forced, []byte(`"preset:scheme-6u-dd"`)) {
		t.Fatalf("--force 后未写出 6U 规范\n%s", forced)
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-pack", "--out", dir}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("目录目标应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "目录") {
		t.Fatalf("目录拒绝 stderr = %s", stderr.String())
	}
}

func TestTradePackCLIRejectsIllegalPresetRef(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "bad-preset.json")
	raw := []byte(`{"title":"非法预设","compare":{"a":"preset:scheme-unknown","b":"preset:scheme-b"}}`)
	if err := os.WriteFile(specPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "out")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"trade-pack", "--spec", specPath, "--out-dir", outDir}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 preset: 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if _, err := os.Stat(outDir); !os.IsNotExist(err) {
		t.Fatal("失败时不应留下输出目录")
	}
}
