package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
	})
}

func TestDoctorJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
		"--format", "json",
	})
}

func TestDoctorDistMarkdownDeterministicE2E(t *testing.T) {
	dist := writeLegalCLIDist(t)
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
		"--dist", dist,
	})
}

func TestDoctorPackDefaultMarkdownDeterministicE2E(t *testing.T) {
	pack := writeLegalCLIPack(t, false)
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
		"--pack", pack,
	})
}

func TestDoctorPackExtendedJSONDeterministicE2E(t *testing.T) {
	pack := writeLegalCLIPack(t, true)
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
		"--pack", pack,
		"--format", "json",
	})
}

func TestDoctorDistAndPackMarkdownDeterministicE2E(t *testing.T) {
	dist := writeLegalCLIDist(t)
	pack := writeLegalCLIPack(t, false)
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
		"--dist", dist,
		"--pack", pack,
	})
}

func TestLaunchConstraintSchemeDeterministicE2E(t *testing.T) {
	assertDeterministicRunCLI(t, []string{
		"launch-constraint",
		"--scheme", "../../configs/schemes/scheme-launch-match.json",
	})
}

func TestLaunchConstraintPresetFromTempDirE2E(t *testing.T) {
	var baselineOut, baselineErr bytes.Buffer
	baselineCode := Execute([]string{
		"launch-constraint",
		"--scheme", "../../configs/schemes/scheme-a.json",
	}, &baselineOut, &baselineErr)
	if baselineCode == 0 {
		t.Fatal("方案 A 没有发射约束，应拒绝")
	}

	t.Chdir("/tmp")
	firstOut, firstErr := bytes.Buffer{}, bytes.Buffer{}
	firstCode := Execute([]string{"launch-constraint", "--preset", "scheme-a"}, &firstOut, &firstErr)
	secondOut, secondErr := bytes.Buffer{}, bytes.Buffer{}
	secondCode := Execute([]string{"launch-constraint", "--preset", "scheme-a"}, &secondOut, &secondErr)
	if firstCode != baselineCode || secondCode != baselineCode {
		t.Fatalf("跨目录 --preset 退出码 %d / %d 应与 --scheme 的 %d 一致", firstCode, secondCode, baselineCode)
	}
	if firstOut.String() != baselineOut.String() || secondOut.String() != baselineOut.String() {
		t.Fatal("跨目录 --preset stdout 应与 --scheme 逐字节一致")
	}
	if firstErr.String() != baselineErr.String() || secondErr.String() != firstErr.String() {
		t.Fatal("跨目录 --preset stderr 应与 --scheme 逐字节一致，且两次运行确定")
	}
	if firstOut.Len() != 0 {
		t.Fatal("没有发射约束时不应写出 stdout")
	}
	if !strings.Contains(firstErr.String(), "方案没有已发表的发射约束") {
		t.Fatalf("跨目录拒绝信息缺少诚实边界\n%s", firstErr.String())
	}

	var matchOut, matchErr bytes.Buffer
	if code := Execute([]string{
		"launch-constraint",
		"--scheme", filepath.Join("..", "..", "configs", "schemes", "scheme-launch-match.json"),
	}, &matchOut, &matchErr); code == 0 {
		t.Fatal("跨目录相对 --scheme 不应读到仓库方案")
	}
}

func TestLaunchConstraintPresetMatchesSchemeFileE2E(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		fileOut, fileErr := bytes.Buffer{}, bytes.Buffer{}
		fileCode := Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/" + id + ".json"}, &fileOut, &fileErr)
		presetOut, presetErr := bytes.Buffer{}, bytes.Buffer{}
		presetCode := Execute([]string{"launch-constraint", "--preset", id}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s --preset 退出码 %d 应与 --scheme 的 %d 一致", id, presetCode, fileCode)
		}
		if !bytes.Equal(fileOut.Bytes(), presetOut.Bytes()) {
			t.Fatalf("%s --preset stdout 与 --scheme 不是逐字节一致", id)
		}
		if !bytes.Equal(fileErr.Bytes(), presetErr.Bytes()) {
			t.Fatalf("%s --preset stderr 与 --scheme 不是逐字节一致", id)
		}
	}
}

func TestLaunchConstraintPresetRejectsExit2WithoutOutE2E(t *testing.T) {
	dir := t.TempDir()
	cases := [][]string{
		{"launch-constraint", "--out", filepath.Join(dir, "missing.txt")},
		{"launch-constraint", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", filepath.Join(dir, "both.txt")},
		{"launch-constraint", "--preset", "scheme-unknown", "--out", filepath.Join(dir, "unknown.txt")},
		{"launch-constraint", "--preset", "scheme-a", "extra", "--out", filepath.Join(dir, "extra.txt")},
		{"launch-constraint", "--unknown", "--out", filepath.Join(dir, "flag.txt")},
	}
	for _, args := range cases {
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%v 应退出 2，code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
		out := args[len(args)-1]
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%v 失败时不应写出 --out", args)
		}
	}
}

func TestRunSchemeDeterministicE2E(t *testing.T) {
	assertDeterministicRunCLI(t, []string{
		"run",
		"--scheme", "../../configs/schemes/scheme-a.json",
	})
}

func TestRunPresetDeterministicE2E(t *testing.T) {
	assertDeterministicRunCLI(t, []string{
		"run",
		"--preset", "scheme-a",
	})
}

func TestRunPresetFromTempDirE2E(t *testing.T) {
	t.Chdir("/tmp")
	assertDeterministicRunCLI(t, []string{
		"run",
		"--preset", "scheme-a",
	})

	dir := t.TempDir()
	out := filepath.Join(dir, "run-preset.txt")
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"run", "--preset", "scheme-a", "--out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("text --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(written, stdout.Bytes()) {
		t.Fatal("text --out 与 stdout 不是逐字节一致")
	}
}

func TestRunPresetMatchesSchemeFileE2E(t *testing.T) {
	fileOut, fileErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"run", "--scheme", "../../configs/schemes/scheme-a.json"}, &fileOut, &fileErr); code != 0 {
		t.Fatalf("--scheme exit %d\n%s", code, fileErr.String())
	}
	presetOut, presetErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"run", "--preset", "scheme-a"}, &presetOut, &presetErr); code != 0 {
		t.Fatalf("--preset exit %d\n%s", code, presetErr.String())
	}
	if !bytes.Equal(fileOut.Bytes(), presetOut.Bytes()) {
		t.Fatal("--preset 与 --scheme 不是逐字节一致")
	}
}

func TestRunPresetRejectsExit2WithoutOutE2E(t *testing.T) {
	dir := t.TempDir()
	cases := [][]string{
		{"run", "--out", filepath.Join(dir, "missing.txt")},
		{"run", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", filepath.Join(dir, "both.txt")},
		{"run", "--preset", "scheme-unknown", "--out", filepath.Join(dir, "unknown.txt")},
		{"run", "--preset", "scheme-a", "extra", "--out", filepath.Join(dir, "extra.txt")},
		{"run", "--unknown", "--out", filepath.Join(dir, "flag.txt")},
	}
	for _, args := range cases {
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%v 应退出 2，code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
		out := args[len(args)-1]
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%v 失败时不应写出 --out", args)
		}
	}
}

func TestValidateTextDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"validate",
		"--scheme", "../../configs/schemes/scheme-a.json",
	})
}

func TestValidateJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"validate",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--format", "json",
	})
}

func TestValidatePresetTextDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"validate",
		"--preset", "scheme-a",
	})
}

func TestValidatePresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"validate",
		"--preset", "scheme-a",
		"--format", "json",
	})
}

func TestValidatePresetFromTempDirE2E(t *testing.T) {
	t.Chdir("/tmp")
	assertDeterministicCLI(t, []string{
		"validate",
		"--preset", "scheme-a",
	})
	assertDeterministicCLI(t, []string{
		"validate",
		"--preset", "scheme-a",
		"--format", "json",
	})

	dir := t.TempDir()
	textOut := filepath.Join(dir, "validate-preset.txt")
	jsonOut := filepath.Join(dir, "validate-preset.json")
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"validate", "--preset", "scheme-a", "--out", textOut}, &stdout, &stderr); code != 0 {
		t.Fatalf("text --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(textOut)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(written, stdout.Bytes()) {
		t.Fatal("text --out 与 stdout 不是逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	if code := Execute([]string{"validate", "--preset", "scheme-a", "--format", "json", "--out", jsonOut}, &stdout, &stderr); code != 0 {
		t.Fatalf("json --out exit %d\n%s", code, stderr.String())
	}
	written, err = os.ReadFile(jsonOut)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(written, stdout.Bytes()) {
		t.Fatal("json --out 与 stdout 不是逐字节一致")
	}
}

func TestValidatePresetRejectsExit2WithoutOutE2E(t *testing.T) {
	dir := t.TempDir()
	cases := [][]string{
		{"validate", "--out", filepath.Join(dir, "missing.txt")},
		{"validate", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", filepath.Join(dir, "both.txt")},
		{"validate", "--preset", "scheme-unknown", "--out", filepath.Join(dir, "unknown.txt")},
		{"validate", "--preset", "scheme-a", "--format", "xml", "--out", filepath.Join(dir, "format.txt")},
		{"validate", "--preset", "scheme-a", "extra", "--out", filepath.Join(dir, "extra.txt")},
	}
	for _, args := range cases {
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%v 应退出 2，code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
		out := args[len(args)-1]
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%v 失败时不应写出 --out", args)
		}
	}
}
