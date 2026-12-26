package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareFactorCommands(t *testing.T) {
	for _, factor := range []string{"altitude", "ltan"} {
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"compare-factor",
			"--base", "../../configs/schemes/scheme-a.json",
			"--other", "../../configs/schemes/scheme-b.json",
			"--factor", factor,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s exit %d\n%s", factor, code, stderr.String())
		}
		text := stdout.String()
		single := "orbit.altitude_m.value"
		if factor == "ltan" {
			single = "orbit.nodal_local_time_h.value"
		}
		for _, want := range []string{
			"difference_class: single_factor",
			"single_factor: " + single,
			"changed_inputs: " + single,
			"derived_factor: " + factor,
			"derived_base: scheme-a",
			"derived_other: scheme-b",
			"derived_source: canonical_bytes",
			"scientific_status: unverified",
			"output_marking: simulated",
			"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
			"ledger\tbus_load_w\tW\tpower_port\tnegative_draw\t",
			"shared_sample_times: psi",
			"samples_per_orbit: 360",
			"refinement_samples: 720",
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("%s 缺少 %q\n%s", factor, want, text)
			}
		}
		if strings.Contains(text, "pending") || strings.Contains(text, "ltdn") {
			t.Fatalf("%s 把未接受的词印进了对照", factor)
		}
	}
}

func TestCompareFactorCLIPresetPairsAndFileMix(t *testing.T) {
	var fileOut, fileErr bytes.Buffer
	if code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-b.json",
		"--factor", "altitude",
	}, &fileOut, &fileErr); code != 0 {
		t.Fatalf("文件对照 exit %d\n%s", code, fileErr.String())
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/compare-altitude.txt")
	if err != nil {
		t.Fatal(err)
	}
	if fileOut.String() != string(published) {
		t.Fatal("既有 --base/--other 输出应与已发表夹具逐字节一致")
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对预设 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if stdout.String() != fileOut.String() {
		t.Fatal("预设 scheme-a 对 scheme-b 应与既有 --base/--other 文件对照逐字节一致")
	}
	text := stdout.String()
	for _, want := range []string{
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"difference_class: single_factor",
		"derived_factor: altitude",
		"simulated",
		"unverified",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设对照缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other", "../../configs/schemes/scheme-b.json",
		"--factor", "altitude",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对文件 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != fileOut.String() {
		t.Fatal("预设对文件应与同一对方案的文件对照逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("文件对预设 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != fileOut.String() {
		t.Fatal("文件对预设应与同一对方案的文件对照逐字节一致")
	}

	var sixUFile, sixUFileErr bytes.Buffer
	if code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-6u-dd.json",
		"--other", "../../configs/schemes/scheme-6u-am.json",
		"--factor", "ltan",
	}, &sixUFile, &sixUFileErr); code != 0 {
		t.Fatalf("6U 文件对照 exit %d\n%s", code, sixUFileErr.String())
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-6u-dd",
		"--other-preset", "scheme-6u-am",
		"--factor", "ltan",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("6U 预设对照 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != sixUFile.String() {
		t.Fatal("6U 预设对照应与对应文件路径输出逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-compare-factor.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || stdout.String() != fileOut.String() {
		t.Fatal("预设 --out 文件应与 stdout 及文件对照一致")
	}
}

func TestCompareFactorCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线预设对照 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录预设对照 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设对照应与原工作目录逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-6u-dd",
		"--other-preset", "scheme-6u-am",
		"--factor", "ltan",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录 6U 预设对照 exit %d\n%s", code, stderr.String())
	}
}

func TestCompareFactorCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"compare-factor", "--base", "../../configs/schemes/scheme-a.json", "--base-preset", "scheme-a", "--other", "../../configs/schemes/scheme-b.json", "--factor", "altitude", "--out", out},
		{"compare-factor", "--base", "../../configs/schemes/scheme-a.json", "--other", "../../configs/schemes/scheme-b.json", "--other-preset", "scheme-b", "--factor", "altitude", "--out", out},
		{"compare-factor", "--base-preset", "scheme-a", "--factor", "altitude", "--out", out},
		{"compare-factor", "--other-preset", "scheme-b", "--factor", "altitude", "--out", out},
		{"compare-factor", "--base-preset", "scheme-unknown", "--other-preset", "scheme-a", "--factor", "altitude", "--out", out},
		{"compare-factor", "--base-preset", "a", "--other-preset", "scheme-b", "--factor", "altitude", "--out", out},
		{"compare-factor", "--base-preset", "", "--other-preset", "scheme-b", "--factor", "altitude", "--out", out},
		{"compare-factor", "--base-preset", "scheme-a", "--other-preset", "scheme-b", "--out", out},
		{"compare-factor", "--base-preset", "scheme-a", "--other-preset", "scheme-b", "--factor", "altitude", "extra", "--out", out},
	}
	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		code := Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%v 应退出 2，code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%v 失败时不应写出 --out", args)
		}
	}

	var helpOut, helpErr bytes.Buffer
	code := Execute([]string{"compare-factor", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("--help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--base-preset") || !strings.Contains(helpOut.String(), "--other-preset") {
		t.Fatalf("--help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestCompareFactorCLIPresetConstraintAndFileErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "attitude",
		"--out", out,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("不满足单一因素约束应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("约束失败时不应写出 --out")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-factor",
		"--base", filepath.Join(dir, "missing-base.json"),
		"--other-preset", "scheme-b",
		"--factor", "altitude",
		"--out", out,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("文件错误应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("文件错误时不应写出 --out")
	}
}
