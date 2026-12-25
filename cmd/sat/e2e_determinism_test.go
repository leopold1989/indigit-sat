package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComparePresetDeterministicE2E(t *testing.T) {
	assertDeterministicRunCLI(t, []string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
	})
}

func TestCompareFactorPresetDeterministicE2E(t *testing.T) {
	assertDeterministicRunCLI(t, []string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	})
}

func TestCompareFactorPresetFromTempDirE2E(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-b.json",
		"--factor", "altitude",
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("文件对照 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	assertDeterministicRunCLI(t, []string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	})

	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"compare-factor",
		"--base-preset", "scheme-a",
		"--other-preset", "scheme-b",
		"--factor", "altitude",
	}, &stdout, &stderr); code != 0 {
		t.Fatalf("跨目录预设对照 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨目录预设对照应与纯文件对照逐字节一致")
	}
}

func TestCompareReportMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	})
}

func TestCompareReportMDAliasDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "md",
	})
	defaultOut, defaultErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &defaultOut, &defaultErr); code != 0 {
		t.Fatalf("默认 Markdown exit %d\n%s", code, defaultErr.String())
	}
	aliasOut, aliasErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "markdown",
	}, &aliasOut, &aliasErr); code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, aliasErr.String())
	}
	if !bytes.Equal(defaultOut.Bytes(), aliasOut.Bytes()) {
		t.Fatal("--format markdown 与默认输出不是逐字节一致")
	}
}

func TestCompareReportJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	})
}

func TestCompareReportPresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
	})
}

func TestCompareReportPresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
		"--format", "json",
	})
}

func TestCompareReportJSONSweepDeterministicE2E(t *testing.T) {
	dir := t.TempDir()
	sweepPath := filepath.Join(dir, "sweep-ltan.json")
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"sweep",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--param", "ltan_hours",
		"--from", "6",
		"--to", "12",
		"--step", "1.5",
		"--format", "json",
		"--out", sweepPath,
	}, &stdout, &stderr); code != 0 {
		t.Fatalf("sweep json exit %d\n%s", code, stderr.String())
	}
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--sweep", sweepPath,
		"--format", "json",
	})
}

func TestSweepAltitudeCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--format", "csv",
	})
}

func TestSweepPresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--preset", "scheme-6u-dd",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
	})
}

func TestSweepPresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--preset", "scheme-a",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--format", "json",
	})
}

func TestSweepPresetCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--preset", "scheme-a",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--format", "csv",
	})
}

func TestSweepGridMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridE2EArgs("markdown"))
}

func TestSweepGridJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridE2EArgs("json"))
}

func TestSweepGridCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridE2EArgs("csv"))
}

func TestSweepGridPresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridPresetE2EArgs("markdown"))
}

func TestSweepGridPresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridPresetE2EArgs("json"))
}

func TestSweepGridPresetCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridPresetE2EArgs("csv"))
}

func sweepGridE2EArgs(format string) []string {
	return []string{
		"sweep-grid",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "3",
		"--y-param", "ltan_hours",
		"--y-min", "6",
		"--y-max", "10.5",
		"--y-steps", "3",
		"--format", format,
	}
}

func sweepGridPresetE2EArgs(format string) []string {
	return []string{
		"sweep-grid",
		"--preset", "scheme-a",
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "2",
		"--y-param", "ltan_hours",
		"--y-min", "10",
		"--y-max", "11",
		"--y-steps", "2",
		"--format", format,
	}
}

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

func TestDiffSchemeMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
	})
}

func TestDiffSchemeJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	})
}

func TestDiffSchemePresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-6u-dd",
	})
}

func TestDiffSchemePresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-b",
		"--format", "json",
	})
}

func TestShowSchemeMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"show-scheme",
		"--preset", "scheme-a",
	})
}

func TestShowSchemeJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"show-scheme",
		"--preset", "scheme-a",
		"--format", "json",
	})
}

func TestShowPackTextDeterministicE2E(t *testing.T) {
	dir := writeShowPackE2EDir(t)
	assertDeterministicCLI(t, []string{"show-pack", "--dir", dir})
}

func TestShowPackMarkdownDeterministicE2E(t *testing.T) {
	dir := writeShowPackE2EDir(t)
	assertDeterministicCLI(t, []string{"show-pack", "--dir", dir, "--format", "markdown"})
}

func TestShowPackJSONDeterministicE2E(t *testing.T) {
	dir := writeShowPackE2EDir(t)
	assertDeterministicCLI(t, []string{"show-pack", "--dir", dir, "--format", "json"})
}

func writeShowPackE2EDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "pack")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"trade-pack",
		"--spec", "../../configs/packs/default-sso-trade-pack.json",
		"--out-dir", dir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
	}
	return dir
}

func TestListPresetsTextDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{"list-presets"})
}

func TestListPresetsMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-presets",
		"--format", "markdown",
	})
}

func TestListPresetsJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-presets",
		"--format", "json",
	})
}

func TestListPacksTextDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{"list-packs"})
}

func TestListPacksMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-packs",
		"--format", "markdown",
	})
}

func TestListPacksMDAliasDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-packs",
		"--format", "md",
	})
}

func TestListPacksJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"list-packs",
		"--format", "json",
	})
}

func TestListPacksFromTempDirE2E(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{"list-packs"}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("仓库内 list-packs exit %d\n%s", code, baselineErr.String())
	}
	t.Chdir("/tmp")
	assertDeterministicCLI(t, []string{"list-packs"})
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"list-packs"}, &stdout, &stderr); code != 0 {
		t.Fatalf("/tmp list-packs exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("/tmp 下 list-packs 应与仓库内输出逐字节一致")
	}
}

func TestPackDiffIdenticalDeterministicE2E(t *testing.T) {
	dir := writeE2ETradePack(t, "default-sso")
	assertDeterministicCLI(t, []string{"pack-diff", "--a", dir, "--b", dir})
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"pack-diff", "--a", dir, "--b", dir, "--format", "json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("pack-diff identical json exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"identical": true`) {
		t.Fatalf("相同目录 JSON 应 identical true\n%s", stdout.String())
	}
}

func TestPackDiffCrossPresetDeterministicE2E(t *testing.T) {
	dirA := writeE2ETradePack(t, "default-sso")
	dirB := writeE2ETradePack(t, "6u-sso")
	assertDeterministicCLI(t, []string{"pack-diff", "--a", dirA, "--b", dirB})
	assertDeterministicCLI(t, []string{"pack-diff", "--a", dirA, "--b", dirB, "--format", "markdown"})
	assertDeterministicCLI(t, []string{"pack-diff", "--a", dirA, "--b", dirB, "--format", "md"})
	assertDeterministicCLI(t, []string{"pack-diff", "--a", dirA, "--b", dirB, "--format", "json"})
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"pack-diff", "--a", dirA, "--b", dirB, "--format", "json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("pack-diff 跨模板 json exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"identical": false`) {
		t.Fatalf("跨模板 JSON 应 identical false\n%s", stdout.String())
	}
	if strings.Contains(stdout.String(), dirA) || strings.Contains(stdout.String(), dirB) {
		t.Fatal("pack-diff 输出不应含绝对磁盘路径")
	}
}

func TestPackDiffFromTempDirE2E(t *testing.T) {
	dirA := writeE2ETradePack(t, "default-sso")
	dirB := writeE2ETradePack(t, "6u-sso")
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{"pack-diff", "--a", dirA, "--b", dirB, "--format", "json"}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("仓库内 pack-diff exit %d\n%s", code, baselineErr.String())
	}
	t.Chdir("/tmp")
	assertDeterministicCLI(t, []string{"pack-diff", "--a", dirA, "--b", dirB, "--format", "json"})
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"pack-diff", "--a", dirA, "--b", dirB, "--format", "json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("/tmp pack-diff exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("/tmp 下 pack-diff 应与仓库内输出逐字节一致")
	}

	out := filepath.Join(t.TempDir(), "pack-diff.json")
	firstOut, firstErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"pack-diff", "--a", dirA, "--b", dirB, "--format", "json", "--out", out}, &firstOut, &firstErr); code != 0 {
		t.Fatalf("pack-diff --out 第一次 exit %d\n%s", code, firstErr.String())
	}
	firstFile, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstFile) != firstOut.String() {
		t.Fatal("pack-diff --out 与 stdout 不一致")
	}
	secondOut, secondErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"pack-diff", "--a", dirA, "--b", dirB, "--format", "json", "--out", out}, &secondOut, &secondErr); code != 0 {
		t.Fatalf("pack-diff --out 第二次 exit %d\n%s", code, secondErr.String())
	}
	secondFile, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if firstOut.String() != secondOut.String() || string(firstFile) != string(secondFile) {
		t.Fatal("两次 pack-diff --out 不是逐字节一致")
	}
}

func writeE2ETradePack(t *testing.T, preset string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), preset)
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{"trade-pack", "--preset", preset, "--out-dir", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("trade-pack %s exit %d\n%s", preset, code, stderr.String())
	}
	return dir
}

func TestBatchCompareCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"batch-compare",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--scheme", "../../configs/schemes/scheme-6u-dd.json",
		"--scheme", "../../configs/schemes/scheme-6u-am.json",
		"--format", "csv",
	})
}

func TestBatchComparePresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, batchComparePresetE2EArgs(""))
}

func TestBatchComparePresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, batchComparePresetE2EArgs("json"))
}

func TestBatchComparePresetCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, batchComparePresetE2EArgs("csv"))
}

func TestBatchComparePresetMatchesSchemeFilesE2E(t *testing.T) {
	fileArgs := []string{
		"batch-compare",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--scheme", "../../configs/schemes/scheme-6u-dd.json",
		"--scheme", "../../configs/schemes/scheme-6u-am.json",
	}
	presetArgs := batchComparePresetE2EArgs("")
	for _, format := range []string{"", "json", "csv"} {
		files := append([]string{}, fileArgs...)
		presets := append([]string{}, presetArgs...)
		if format != "" {
			files = append(files, "--format", format)
			presets = append(presets, "--format", format)
		}
		fileOut, fileErr := bytes.Buffer{}, bytes.Buffer{}
		if code := Execute(files, &fileOut, &fileErr); code != 0 {
			t.Fatalf("文件权衡 format=%q exit %d\n%s", format, code, fileErr.String())
		}
		presetOut, presetErr := bytes.Buffer{}, bytes.Buffer{}
		if code := Execute(presets, &presetOut, &presetErr); code != 0 {
			t.Fatalf("预设权衡 format=%q exit %d\n%s", format, code, presetErr.String())
		}
		if !bytes.Equal(fileOut.Bytes(), presetOut.Bytes()) {
			t.Fatalf("format=%q 时 --preset 与 --scheme 不是逐字节一致", format)
		}
	}
}

func TestBatchComparePresetFromTempDirE2E(t *testing.T) {
	t.Chdir("/tmp")
	assertDeterministicCLI(t, batchComparePresetE2EArgs(""))
	assertDeterministicCLI(t, batchComparePresetE2EArgs("json"))
	assertDeterministicCLI(t, batchComparePresetE2EArgs("csv"))
}

func TestBatchComparePresetRejectsExit2WithoutOutE2E(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	args := []string{
		"batch-compare",
		"--preset", "scheme-unknown",
		"--preset", "scheme-a",
		"--out", out,
	}
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	code := Execute(args, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知预设应退出 2，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("未知预设失败时不应写出 --out")
	}
}

func batchComparePresetE2EArgs(format string) []string {
	args := []string{
		"batch-compare",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
		"--preset", "scheme-6u-dd",
		"--preset", "scheme-6u-am",
	}
	if format != "" {
		args = append(args, "--format", format)
	}
	return args
}

func TestTradePackSweepGridsVerifyAndDiffE2E(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "grid-pack.json")
	spec := `{
  "title": "二维网格临时资料包",
  "sweep_grids": [
    {
      "id": "altitude-ltan",
      "scheme": "configs/schemes/scheme-a.json",
      "x_param": "altitude_m",
      "x_min": 500000,
      "x_max": 600000,
      "x_steps": 3,
      "y_param": "ltan_hours",
      "y_min": 6,
      "y_max": 10.5,
      "y_steps": 3
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	baseDir := filepath.Join(dir, "pack-base")
	headDir := filepath.Join(dir, "pack-head")
	runPack := func(outDir string) {
		t.Helper()
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute([]string{
			"trade-pack",
			"--spec", specPath,
			"--root", "../..",
			"--out-dir", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("stderr = %s", stderr.String())
		}
	}
	runPack(baseDir)
	runPack(headDir)

	for _, name := range []string{
		"sweep-grid-altitude-ltan.md",
		"sweep-grid-altitude-ltan.json",
		"sweep-grid-altitude-ltan.csv",
		"README.md",
		"manifest.json",
	} {
		body, err := os.ReadFile(filepath.Join(baseDir, name))
		if err != nil {
			t.Fatalf("缺少 %s: %s", name, err)
		}
		if len(body) == 0 {
			t.Fatalf("%s 是空文件", name)
		}
	}
	readme, err := os.ReadFile(filepath.Join(baseDir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "`sweep-grid-altitude-ltan.json`") {
		t.Fatalf("README 未登记二维网格产物\n%s", readme)
	}

	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	code := Execute([]string{"verify-pack", "--dir", baseDir, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("verify-pack exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), `"ok": true`) {
		t.Fatalf("verify-pack json = %s", stdout.String())
	}
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("verify-pack 缺少 %q\n%s", want, stdout.String())
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"diff-pack", "--base", baseDir, "--head", headDir, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("diff-pack identical exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), `"unchanged"`) {
		t.Fatalf("相同资料包应报告 unchanged: %s", stdout.String())
	}

	changedSpec := strings.Replace(spec, `"x_steps": 3`, `"x_steps": 2`, 1)
	changedSpec = strings.Replace(changedSpec, `"y_steps": 3`, `"y_steps": 2`, 1)
	if err := os.WriteFile(specPath, []byte(changedSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	changedDir := filepath.Join(dir, "pack-changed")
	runPack(changedDir)
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"diff-pack", "--base", baseDir, "--head", changedDir, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("diff-pack changed exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "sweep-grid-altitude-ltan.json") || !strings.Contains(stdout.String(), `"changed"`) {
		t.Fatalf("网格变化后 diff-pack 应点名 changed 产物: %s", stdout.String())
	}

	gridJSON := filepath.Join(baseDir, "sweep-grid-altitude-ltan.json")
	raw, err := os.ReadFile(gridJSON)
	if err != nil {
		t.Fatal(err)
	}
	tamperedHonesty := strings.ReplaceAll(string(raw), `"scientific_status": "unverified"`, `"scientific_status": "verified"`)
	if tamperedHonesty == string(raw) {
		t.Fatal("未能改写二维网格 JSON 的科学状态")
	}
	if err := os.WriteFile(gridJSON, []byte(tamperedHonesty), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", baseDir, "--format", "json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("诚实边界被改写后应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), `"ok": false`) || !strings.Contains(stdout.String(), "sweep-grid-altitude-ltan.json") {
		t.Fatalf("诚实边界失败报告应点名网格 JSON: %s", stdout.String())
	}

	if err := os.WriteFile(filepath.Join(headDir, "sweep-grid-altitude-ltan.md"), []byte("tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", headDir, "--format", "json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("篡改后应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), `"ok": false`) || !strings.Contains(stdout.String(), "sweep-grid-altitude-ltan.md") {
		t.Fatalf("篡改失败报告应点名网格 Markdown: %s", stdout.String())
	}
}

func TestTradePackSchemeDocsVerifyAndDiffE2E(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "scheme-docs-pack.json")
	spec := `{
  "title": "方案卡临时资料包",
  "scheme_summaries": [
    {"id": "scheme-a", "scheme": "configs/schemes/scheme-a.json"}
  ],
  "scheme_diffs": [
    {"id": "a-vs-b", "base": "configs/schemes/scheme-a.json", "head": "configs/schemes/scheme-b.json"}
  ]
}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	baseDir := filepath.Join(dir, "pack-base")
	headDir := filepath.Join(dir, "pack-head")
	runPack := func(outDir string) {
		t.Helper()
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute([]string{
			"trade-pack",
			"--spec", specPath,
			"--root", "../..",
			"--out-dir", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("stderr = %s", stderr.String())
		}
	}
	runPack(baseDir)
	runPack(headDir)

	for _, name := range []string{
		"scheme-summary-scheme-a.md",
		"scheme-summary-scheme-a.json",
		"scheme-diff-a-vs-b.md",
		"scheme-diff-a-vs-b.json",
		"README.md",
		"manifest.json",
	} {
		body, err := os.ReadFile(filepath.Join(baseDir, name))
		if err != nil {
			t.Fatalf("缺少 %s: %s", name, err)
		}
		if len(body) == 0 {
			t.Fatalf("%s 是空文件", name)
		}
	}
	readme, err := os.ReadFile(filepath.Join(baseDir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "`scheme-summary-scheme-a.json`") || !strings.Contains(string(readme), "`scheme-diff-a-vs-b.json`") {
		t.Fatalf("README 未登记方案卡或差异产物\n%s", readme)
	}

	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	code := Execute([]string{"verify-pack", "--dir", baseDir, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("verify-pack exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), `"ok": true`) {
		t.Fatalf("verify-pack json = %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"diff-pack", "--base", baseDir, "--head", headDir, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("diff-pack identical exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}

	changedSpec := strings.Replace(spec, `"scheme": "configs/schemes/scheme-a.json"`, `"scheme": "configs/schemes/scheme-b.json"`, 1)
	if err := os.WriteFile(specPath, []byte(changedSpec), 0o644); err != nil {
		t.Fatal(err)
	}
	changedDir := filepath.Join(dir, "pack-changed")
	runPack(changedDir)
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"diff-pack", "--base", baseDir, "--head", changedDir, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("diff-pack changed exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "scheme-summary-scheme-a.json") || !strings.Contains(stdout.String(), `"changed"`) {
		t.Fatalf("摘要变化后 diff-pack 应点名 changed 产物: %s", stdout.String())
	}
}

func TestTradePackDeterministicE2E(t *testing.T) {
	first := filepath.Join(t.TempDir(), "pack-a")
	second := filepath.Join(t.TempDir(), "pack-b")
	run := func(outDir string) {
		t.Helper()
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute([]string{
			"trade-pack",
			"--spec", "../../configs/packs/default-sso-trade-pack.json",
			"--out-dir", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("stderr = %s", stderr.String())
		}
		if !strings.Contains(stdout.String(), "权衡资料包已写出") {
			t.Fatalf("stdout = %s", stdout.String())
		}
	}
	run(first)
	run(second)

	firstEntries, err := os.ReadDir(first)
	if err != nil {
		t.Fatal(err)
	}
	secondEntries, err := os.ReadDir(second)
	if err != nil {
		t.Fatal(err)
	}
	if len(firstEntries) != len(secondEntries) {
		t.Fatalf("两次产物数不同: %d vs %d", len(firstEntries), len(secondEntries))
	}
	for _, entry := range firstEntries {
		left, err := os.ReadFile(filepath.Join(first, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		right, err := os.ReadFile(filepath.Join(second, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(left, right) {
			t.Fatalf("%s 两次输出不是逐字节一致", entry.Name())
		}
	}

	readme, err := os.ReadFile(filepath.Join(first, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(first, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme) + string(manifest)
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q", want)
		}
	}
}

func TestTradePackPresetCrossDirDeterministicE2E(t *testing.T) {
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	specDir := filepath.Join(t.TempDir(), "spec-pack")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"trade-pack",
		"--spec", filepath.Join(repoRoot, "configs/packs/default-sso-trade-pack.json"),
		"--out-dir", specDir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("spec trade-pack exit %d\n%s", code, stderr.String())
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(cwd); err != nil {
			t.Fatal(err)
		}
	}()

	first := filepath.Join(work, "preset-a")
	second := filepath.Join(work, "preset-b")
	runPreset := func(preset, outDir string) {
		t.Helper()
		stdout.Reset()
		stderr.Reset()
		code := Execute([]string{
			"trade-pack",
			"--preset", preset,
			"--out-dir", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack --preset %s exit %d\n%s", preset, code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("stderr = %s", stderr.String())
		}
	}
	runPreset("default-sso", first)
	runPreset("default-sso", second)
	assertTradePackDirsEqual(t, first, second)
	assertTradePackDirsEqual(t, specDir, first)

	sixU := filepath.Join(work, "6u-pack")
	runPreset("6u-sso", sixU)
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"verify-pack", "--dir", sixU}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("verify-pack exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-pack", "--dir", sixU}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("show-pack exit %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "6U 太阳同步轨道权衡资料包") {
		t.Fatalf("show-pack 缺少 6U 标题: %s", stdout.String())
	}
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("show-pack 缺少 %q\n%s", want, stdout.String())
		}
	}
}

func TestInitPackCrossDirTradePackE2E(t *testing.T) {
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(cwd); err != nil {
			t.Fatal(err)
		}
	}()

	for _, from := range []string{"default-sso", "6u-sso"} {
		specPath := filepath.Join(work, from+".json")
		outDir := filepath.Join(work, from+"-pack")
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"init-pack", "--from", from, "--out", specPath}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("init-pack %s exit %d\n%s", from, code, stderr.String())
		}
		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{"trade-pack", "--spec", specPath, "--out-dir", outDir}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack %s exit %d\n%s", from, code, stderr.String())
		}
		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{"verify-pack", "--dir", outDir}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("verify-pack %s exit %d\nstdout=%s\nstderr=%s", from, code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "通过: 52") || !strings.Contains(stdout.String(), "合计: 52") {
			t.Fatalf("verify-pack %s 不是 52/52\n%s", from, stdout.String())
		}
		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{
			"doctor",
			"--root", repoRoot,
			"--pack", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("doctor --pack %s exit %d\nstdout=%s\nstderr=%s", from, code, stdout.String(), stderr.String())
		}
	}
}

func assertTradePackDirsEqual(t *testing.T, leftDir, rightDir string) {
	t.Helper()
	leftEntries, err := os.ReadDir(leftDir)
	if err != nil {
		t.Fatal(err)
	}
	rightEntries, err := os.ReadDir(rightDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(leftEntries) != 13 || len(rightEntries) != 13 {
		t.Fatalf("产物数 left=%d right=%d", len(leftEntries), len(rightEntries))
	}
	for _, entry := range leftEntries {
		left, err := os.ReadFile(filepath.Join(leftDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		right, err := os.ReadFile(filepath.Join(rightDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(left, right) {
			t.Fatalf("%s 不是逐字节一致", entry.Name())
		}
	}
}

func TestDiffPackDeterministicE2E(t *testing.T) {
	first := filepath.Join(t.TempDir(), "pack-a")
	second := filepath.Join(t.TempDir(), "pack-b")
	runPack := func(outDir string) {
		t.Helper()
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute([]string{
			"trade-pack",
			"--spec", "../../configs/packs/default-sso-trade-pack.json",
			"--out-dir", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
		}
	}
	runPack(first)
	runPack(second)

	runDiff := func() []byte {
		t.Helper()
		stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
		code := Execute([]string{
			"diff-pack",
			"--base", first,
			"--head", second,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("diff-pack exit %d\n%s", code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("stderr = %s", stderr.String())
		}
		return stdout.Bytes()
	}
	firstOut := runDiff()
	secondOut := runDiff()
	if !bytes.Equal(firstOut, secondOut) {
		t.Fatal("两次 diff-pack 输出不是逐字节一致")
	}
	text := string(firstOut)
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met", "unchanged"} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, first) || strings.Contains(text, second) {
		t.Fatal("diff-pack 输出不应含绝对磁盘路径")
	}

	jsonOut, jsonErr := bytes.Buffer{}, bytes.Buffer{}
	code := Execute([]string{
		"diff-pack",
		"--base", first,
		"--head", second,
		"--format", "json",
	}, &jsonOut, &jsonErr)
	if code != 0 {
		t.Fatalf("diff-pack json exit %d\n%s", code, jsonErr.String())
	}
	jsonAgain, jsonAgainErr := bytes.Buffer{}, bytes.Buffer{}
	code = Execute([]string{
		"diff-pack",
		"--base", first,
		"--head", second,
		"--format", "json",
	}, &jsonAgain, &jsonAgainErr)
	if code != 0 {
		t.Fatalf("diff-pack json 第二次 exit %d\n%s", code, jsonAgainErr.String())
	}
	if !bytes.Equal(jsonOut.Bytes(), jsonAgain.Bytes()) {
		t.Fatal("两次 diff-pack JSON 输出不是逐字节一致")
	}
}

func assertDeterministicCLI(t *testing.T, args []string) {
	t.Helper()
	firstOut, firstErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &firstOut, &firstErr); code != 0 {
		t.Fatalf("第一次 exit %d\n%s", code, firstErr.String())
	}
	if firstErr.Len() != 0 {
		t.Fatalf("第一次 stderr = %s", firstErr.String())
	}

	secondOut, secondErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &secondOut, &secondErr); code != 0 {
		t.Fatalf("第二次 exit %d\n%s", code, secondErr.String())
	}
	if secondErr.Len() != 0 {
		t.Fatalf("第二次 stderr = %s", secondErr.String())
	}

	if !bytes.Equal(firstOut.Bytes(), secondOut.Bytes()) {
		t.Fatal("两次 stdout 不是逐字节一致")
	}

	text := firstOut.String()
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func assertDeterministicRunCLI(t *testing.T, args []string) {
	t.Helper()
	firstOut, firstErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &firstOut, &firstErr); code != 0 {
		t.Fatalf("第一次 exit %d\n%s", code, firstErr.String())
	}
	if firstErr.Len() != 0 {
		t.Fatalf("第一次 stderr = %s", firstErr.String())
	}

	secondOut, secondErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &secondOut, &secondErr); code != 0 {
		t.Fatalf("第二次 exit %d\n%s", code, secondErr.String())
	}
	if secondErr.Len() != 0 {
		t.Fatalf("第二次 stderr = %s", secondErr.String())
	}

	if !bytes.Equal(firstOut.Bytes(), secondOut.Bytes()) {
		t.Fatal("两次 stdout 不是逐字节一致")
	}

	text := firstOut.String()
	for _, want := range []string{"simulated", "unverified"} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}
