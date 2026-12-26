package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitSchemeCLIClosedLoopAndGuards(t *testing.T) {
	dir := t.TempDir()
	presets := []struct {
		from     string
		id       string
		identity string
	}{
		{"scheme-a", "clone-a", ""},
		{"scheme-b", "clone-b", ""},
		{"scheme-6u-dd", "clone-6u-dd", ""},
		{"scheme-6u-am", "clone-6u-am", ""},
		{"a", "alias-a", ""},
	}
	for _, item := range presets {
		out := filepath.Join(dir, item.id+".json")
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"init-scheme",
			"--out", out,
			"--from", item.from,
			"--id", item.id,
			"--name", item.id + " 方案",
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s init exit %d\nstdout=%s\nstderr=%s", item.from, code, stdout.String(), stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("%s stderr = %s", item.from, stderr.String())
		}
		text := stdout.String()
		for _, want := range []string{
			"方案文件已写出",
			item.id,
			"source_sha256: sha256:",
			"frozen_identity: sha256:",
			"simulated",
			"unverified",
			"SAT-REQ-007: not_satisfied",
			"Stage F: not_met",
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("%s stdout 缺少 %q\n%s", item.from, want, text)
			}
		}
		if strings.Contains(text, dir) || strings.Contains(text, out) {
			t.Fatalf("%s 摘要含有磁盘路径\n%s", item.from, text)
		}

		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{"validate", "--scheme", out}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s validate exit %d\nstdout=%s\nstderr=%s", item.id, code, stdout.String(), stderr.String())
		}

		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{"run", "--scheme", out}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s run exit %d\nstdout=%s\nstderr=%s", item.id, code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "simulated") {
			t.Fatalf("%s run 缺少 simulated\n%s", item.id, stdout.String())
		}
	}

	baselineA := filepath.Join(dir, "baseline-a.json")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"init-scheme", "--out", baselineA, "--from", "scheme-a"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("baseline a exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") {
		t.Fatalf("方案 A 冻结身份不一致\n%s", stdout.String())
	}

	baselineB := filepath.Join(dir, "baseline-b.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-scheme", "--out", baselineB, "--from", "scheme-b"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("baseline b exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f") {
		t.Fatalf("方案 B 冻结身份不一致\n%s", stdout.String())
	}

	repeatA := filepath.Join(dir, "repeat-a.json")
	stdout.Reset()
	stderr.Reset()
	if code := Execute([]string{"init-scheme", "--out", repeatA, "--from", "scheme-a"}, &stdout, &stderr); code != 0 {
		t.Fatalf("repeat a exit %d\n%s", code, stderr.String())
	}
	firstBytes, err := os.ReadFile(baselineA)
	if err != nil {
		t.Fatal(err)
	}
	secondBytes, err := os.ReadFile(repeatA)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstBytes, secondBytes) {
		t.Fatal("重复生成不是逐字节一致")
	}

	keep := []byte("original-bytes\n")
	existing := filepath.Join(dir, "existing.json")
	if err := os.WriteFile(existing, keep, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-scheme", "--out", existing, "--from", "scheme-a"}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("已存在文件应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝覆盖") {
		t.Fatalf("拒绝覆盖 stderr = %s", stderr.String())
	}
	got, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, keep) {
		t.Fatal("拒绝覆盖后原文件字节被改动")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-scheme", "--out", existing, "--from", "scheme-b", "--force"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--force exit %d\n%s", code, stderr.String())
	}
	forced, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(forced, keep) {
		t.Fatal("--force 未覆盖原文件")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-scheme", "--out", filepath.Join(dir, "bad-id.json"), "--id", " bad"}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("非法 --id 应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "id") {
		t.Fatalf("非法 --id stderr = %s", stderr.String())
	}

	cloneA := filepath.Join(dir, "clone-a.json")
	cloneB := filepath.Join(dir, "clone-b.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"compare-report", "--a", cloneA, "--b", cloneB}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("compare-report exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "SAT-REQ-007: not_satisfied") {
		t.Fatalf("compare-report 缺少诚实边界\n%s", stdout.String())
	}
}
