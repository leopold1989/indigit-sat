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
	if !ok || len(packs) != 3 {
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

	for i, from := range []string{"default-sso", "6u-sso", "3u-sso"} {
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
		entry, ok := packs[i].(map[string]any)
		if !ok || entry["id"] != from {
			t.Fatalf("模板顺序错误: %v", packs)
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
