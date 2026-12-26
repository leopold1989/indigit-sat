package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
