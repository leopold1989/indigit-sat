package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
