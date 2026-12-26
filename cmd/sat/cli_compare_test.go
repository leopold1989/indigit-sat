package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestCompareCLIMarksSimulated(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat compare",
		"scientific_status: unverified",
		"output_marking: simulated",
		"node_kind: ltan",
		"beta_mapping: ltan",
		"difference_class: scheme",
		"shared_sample_times: psi",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tenvironment\t",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"nodal_local_time_h\th\tltan\t",
		"scheme-a",
		"scheme-b",
		"simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatalf("对照输出不应再含 pending\n%s", text)
	}
}

func TestCompareCLIPresetPairsAndFileMix(t *testing.T) {
	var fileOut, fileErr bytes.Buffer
	if code := Execute([]string{
		"compare",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &fileOut, &fileErr); code != 0 {
		t.Fatalf("文件对照 exit %d\n%s", code, fileErr.String())
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/compare.txt")
	if err != nil {
		t.Fatal(err)
	}
	if fileOut.String() != string(published) {
		t.Fatal("既有 --a/--b 输出应与已发表夹具逐字节一致")
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对预设 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if stdout.String() != fileOut.String() {
		t.Fatal("预设 scheme-a 对 scheme-b 应与既有 --a/--b 文件对照逐字节一致")
	}
	text := stdout.String()
	for _, want := range []string{
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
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
		"compare",
		"--a-preset", "scheme-a",
		"--b", "../../configs/schemes/scheme-b.json",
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
		"compare",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b-preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("文件对预设 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != fileOut.String() {
		t.Fatal("文件对预设应与同一对方案的文件对照逐字节一致")
	}

	var sixUFile, sixUFileErr bytes.Buffer
	if code := Execute([]string{
		"compare",
		"--a", "../../configs/schemes/scheme-6u-dd.json",
		"--b", "../../configs/schemes/scheme-6u-am.json",
	}, &sixUFile, &sixUFileErr); code != 0 {
		t.Fatalf("6U 文件对照 exit %d\n%s", code, sixUFileErr.String())
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare",
		"--a-preset", "scheme-6u-dd",
		"--b-preset", "scheme-6u-am",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("6U 预设对照 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != sixUFile.String() {
		t.Fatal("6U 预设对照应与对应文件路径输出逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-compare.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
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

func TestCompareCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线预设对照 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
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
		"compare",
		"--a-preset", "scheme-6u-dd",
		"--b-preset", "scheme-6u-am",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录 6U 预设对照 exit %d\n%s", code, stderr.String())
	}
}

func TestCompareCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"compare", "--a", "../../configs/schemes/scheme-a.json", "--a-preset", "scheme-a", "--b", "../../configs/schemes/scheme-b.json", "--out", out},
		{"compare", "--a", "../../configs/schemes/scheme-a.json", "--b", "../../configs/schemes/scheme-b.json", "--b-preset", "scheme-b", "--out", out},
		{"compare", "--a-preset", "scheme-a", "--out", out},
		{"compare", "--b-preset", "scheme-b", "--out", out},
		{"compare", "--a-preset", "scheme-unknown", "--b-preset", "scheme-a", "--out", out},
		{"compare", "--a-preset", "a", "--b-preset", "scheme-b", "--out", out},
		{"compare", "--a-preset", "", "--b-preset", "scheme-b", "--out", out},
		{"compare", "--a-preset", "scheme-a", "--b-preset", "scheme-b", "extra", "--out", out},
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
	code := Execute([]string{"compare", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("--help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--a-preset") || !strings.Contains(helpOut.String(), "--b-preset") {
		t.Fatalf("--help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestCompareReportCLIMarkdownJSONAndOut(t *testing.T) {
	var compareOut, compareErr bytes.Buffer
	if code := Execute([]string{
		"compare",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &compareOut, &compareErr); code != 0 {
		t.Fatalf("compare exit %d\n%s", code, compareErr.String())
	}
	compareText := compareOut.String()

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("markdown stderr = %s", stderr.String())
	}
	md := stdout.String()
	for _, want := range []string{
		"# 方案对比报告",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"`orbit.altitude_m.value`",
		"500000.000000",
		"600000.000000",
		"`illumination_sunlit_fraction`",
		"1.000000",
		"0.644458",
		"-0.355542",
		"方案 B 低于方案 A",
		"`eclipse_duration_s`",
		"2062.580341",
		"方案 B 高于方案 A",
		"`array_generation_w`",
		"43.728951",
		"10.774676",
		"`power_margin_w`",
		"13.728951",
		"-19.225324",
		"`array_temperature_envelope_low_k`",
		"missing",
		"缺失",
		"`bus_load_w`",
		"不变",
		"`simulated`",
		"`unverified`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}
	if !strings.Contains(md, "| `array_temperature_envelope_low_k` | K | simulated | 305.188877 | missing | missing | 缺失 |") {
		t.Fatalf("Markdown 没有把帆板低值保持为缺失\n%s", md)
	}
	for _, want := range []string{
		"1.000000",
		"0.644458",
		"-0.355542",
		"2062.580341",
		"13.728951",
		"-19.225324",
		"-32.954275",
		"255.729250",
		"205.973620",
		"43.728951",
		"10.774676",
		"missing",
	} {
		if !strings.Contains(compareText, want) {
			t.Fatalf("compare 缺少 %q，报告无法对照", want)
		}
		if !strings.Contains(md, want) {
			t.Fatalf("报告与 compare 不一致，缺少 %q", want)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	js := stdout.String()
	againStdout, againStderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &againStdout, &againStderr); code != 0 {
		t.Fatalf("json 第二次 exit %d\n%s", code, againStderr.String())
	}
	if js != againStdout.String() {
		t.Fatal("JSON 两次输出不一致")
	}
	for _, want := range []string{
		`"frozen_identity": "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"`,
		`"frozen_identity": "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"`,
		`"name": "illumination_sunlit_fraction"`,
		`"difference": "-0.355542"`,
		`"direction": "decrease"`,
		`"name": "eclipse_duration_s"`,
		`"direction": "increase"`,
		`"name": "array_temperature_envelope_low_k"`,
		`"scheme_b": "missing"`,
		`"direction": "missing"`,
		`"name": "bus_load_w"`,
		`"direction": "unchanged"`,
		`"output_marking": "simulated"`,
		`"scientific_status": "unverified"`,
		`"sat_req_007": "not_satisfied"`,
		`"stage_f": "not_met"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("JSON 缺少 %q\n%s", want, js)
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "report.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != md {
		t.Fatal("--out 文件与默认 Markdown 不一致")
	}
	if stdout.String() != md {
		t.Fatal("--out 时 stdout 仍应打印同一份报告")
	}

	for _, format := range []string{"md", "markdown"} {
		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{
			"compare-report",
			"--a", "../../configs/schemes/scheme-a.json",
			"--b", "../../configs/schemes/scheme-b.json",
			"--format", format,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("--format %s exit %d\n%s", format, code, stderr.String())
		}
		if stdout.String() != md {
			t.Fatalf("--format %s 与默认 Markdown 不是逐字节一致", format)
		}
	}

	jsonOut := filepath.Join(dir, "report.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "json",
		"--out", jsonOut,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json --out exit %d\n%s", code, stderr.String())
	}
	writtenJSON, err := os.ReadFile(jsonOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(writtenJSON) != js {
		t.Fatal("--out JSON 文件与 stdout 不一致")
	}
	if stdout.String() != js {
		t.Fatal("json --out 时 stdout 仍应打印同一份报告")
	}
}

func TestSixUCompareReportAndExportCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-6u-dd.json",
		"--b", "../../configs/schemes/scheme-6u-am.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, stderr.String())
	}
	md := stdout.String()
	for _, want := range []string{
		"# 方案对比报告",
		"scheme-6u-dd",
		"scheme-6u-am",
		"`simulated`",
		"`unverified`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
		"`eclipse_duration_s`",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-6u-dd.json",
		"--b", "../../configs/schemes/scheme-6u-am.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	js := stdout.String()
	if !strings.Contains(js, `"output_marking": "simulated"`) || !strings.Contains(js, `"scientific_status": "unverified"`) {
		t.Fatalf("JSON 缺少 simulated/unverified\n%s", js)
	}
	if !strings.Contains(js, `"sat_req_007": "not_satisfied"`) || !strings.Contains(js, `"stage_f": "not_met"`) {
		t.Fatalf("JSON 缺少阶段边界\n%s", js)
	}

	dir := t.TempDir()
	for _, scheme := range []string{"scheme-6u-dd.json", "scheme-6u-am.json"} {
		out := filepath.Join(dir, scheme+".gltf")
		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{
			"export-gltf",
			"--scheme", "../../configs/schemes/" + scheme,
			"--out", out,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s export exit %d\n%s", scheme, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "output_marking: simulated") || !strings.Contains(stdout.String(), "scientific_status: unverified") {
			t.Fatalf("%s 导出说明缺少标记\n%s", scheme, stdout.String())
		}
		first, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		stdout.Reset()
		if code := Execute([]string{"export-gltf", "--scheme", "../../configs/schemes/" + scheme, "--out", out}, &stdout, &stderr); code != 0 {
			t.Fatal(stderr.String())
		}
		second, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, second) {
			t.Fatalf("%s 两次导出的字节不同", scheme)
		}
	}
}

func TestCompareReportCLIRejectsBadFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"compare-report"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺 --a/--b 时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "用法:") {
		t.Fatalf("缺参数时应打印用法: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "xml",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "markdown") {
		t.Fatalf("非法 format 的中文错误 = %s", stderr.String())
	}

	dir := t.TempDir()
	badOut := filepath.Join(dir, "bad-format.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "xml",
		"--out", badOut,
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(badOut); !os.IsNotExist(err) {
		t.Fatal("非法 --format 不应写出 --out 文件")
	}

	out := filepath.Join(dir, "missing.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", filepath.Join(dir, "no-a.json"),
		"--b", "../../configs/schemes/scheme-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("缺文件时应失败，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "读取失败") {
		t.Fatalf("缺文件 stderr = %s", stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出报告")
	}
}

func TestCompareReportCLIWithoutSweepStaysByteStable(t *testing.T) {
	var mdOut, mdErr bytes.Buffer
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &mdOut, &mdErr); code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, mdErr.String())
	}
	md := mdOut.String()
	if strings.Contains(md, "参数扫频摘要") {
		t.Fatalf("未传 --sweep 时 Markdown 不应追加扫频章节\n%s", md)
	}

	var jsOut, jsErr bytes.Buffer
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &jsOut, &jsErr); code != 0 {
		t.Fatalf("json exit %d\n%s", code, jsErr.String())
	}
	js := jsOut.String()
	if strings.Contains(js, `"sweeps"`) {
		t.Fatalf("未传 --sweep 时 JSON 不应含 sweeps 字段\n%s", js)
	}

	var mdAgain, mdAgainErr bytes.Buffer
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &mdAgain, &mdAgainErr); code != 0 {
		t.Fatalf("markdown 第二次 exit %d\n%s", code, mdAgainErr.String())
	}
	if md != mdAgain.String() {
		t.Fatal("未传 --sweep 时 Markdown 两次输出不一致")
	}
}

func TestCompareReportCLISweepSummaries(t *testing.T) {
	dir := t.TempDir()
	altitude := filepath.Join(dir, "sweep-altitude.json")
	ltan := filepath.Join(dir, "sweep-ltan.json")
	writeSweepJSON(t, altitude, "altitude_m", "450000", "650000", "25000")
	writeSweepJSON(t, ltan, "ltan_hours", "6", "12", "1")

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--sweep", altitude,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("一份扫频 markdown exit %d\n%s", code, stderr.String())
	}
	md := stdout.String()
	for _, want := range []string{
		"## 附：参数扫频摘要",
		"### 扫频 1: `altitude_m`",
		"源方案 ID: `scheme-a`",
		"`orbit_period_s`",
		"missing",
		"`simulated`",
		"`unverified`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("一份扫频 Markdown 缺少 %q\n%s", want, md)
		}
	}
	if strings.Contains(md, "### 扫频 2:") {
		t.Fatal("只传一份扫频时不应出现第二份摘要")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--sweep", altitude,
		"--sweep", ltan,
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("两份扫频 json exit %d\n%s", code, stderr.String())
	}
	js := stdout.String()
	againOut, againErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--sweep", altitude,
		"--sweep", ltan,
		"--format", "json",
	}, &againOut, &againErr); code != 0 {
		t.Fatalf("两份扫频 json 第二次 exit %d\n%s", code, againErr.String())
	}
	if js != againOut.String() {
		t.Fatal("带两份扫频的 JSON 两次输出不一致")
	}
	for _, want := range []string{
		`"sweeps": [`,
		`"param": "altitude_m"`,
		`"param": "ltan_hours"`,
		`"orbit_period_s": "missing"`,
		`"sat_req_007": "not_satisfied"`,
		`"stage_f": "not_met"`,
		`"output_marking": "simulated"`,
		`"scientific_status": "unverified"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("两份扫频 JSON 缺少 %q\n%s", want, js)
		}
	}

	out := filepath.Join(dir, "report.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--sweep", altitude,
		"--sweep", ltan,
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("两份扫频 --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--out 文件与 stdout 不一致")
	}
	if !strings.Contains(stdout.String(), "### 扫频 2: `ltan_hours`") {
		t.Fatalf("两份扫频 Markdown 缺少第二份摘要\n%s", stdout.String())
	}

	jsonPath := filepath.Join(dir, "report.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--sweep", altitude,
		"--sweep", ltan,
		"--format", "json",
		"--out", jsonPath,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("两份扫频 json --out exit %d\n%s", code, stderr.String())
	}
	writtenJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(writtenJSON) != stdout.String() {
		t.Fatal("带扫频的 --out JSON 与 stdout 不一致")
	}
	if !strings.Contains(stdout.String(), `"sweeps": [`) {
		t.Fatalf("带扫频的 JSON 缺少 sweeps\n%s", stdout.String())
	}
}

func TestCompareReportCLIConcurrentFormats(t *testing.T) {
	var mdOut, mdErr bytes.Buffer
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &mdOut, &mdErr); code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, mdErr.String())
	}
	var jsOut, jsErr bytes.Buffer
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &jsOut, &jsErr); code != 0 {
		t.Fatalf("json exit %d\n%s", code, jsErr.String())
	}
	wantMD := mdOut.String()
	wantJSON := jsOut.String()

	const workers = 8
	var wg sync.WaitGroup
	errCh := make(chan string, workers)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(jsonFormat bool) {
			defer wg.Done()
			args := []string{
				"compare-report",
				"--a", "../../configs/schemes/scheme-a.json",
				"--b", "../../configs/schemes/scheme-b.json",
			}
			want := wantMD
			if jsonFormat {
				args = append(args, "--format", "json")
				want = wantJSON
			} else {
				args = append(args, "--format", "md")
			}
			var stdout, stderr bytes.Buffer
			if code := Execute(args, &stdout, &stderr); code != 0 {
				errCh <- stderr.String()
				return
			}
			if stdout.String() != want {
				errCh <- "并发 compare-report 输出与基线不一致"
			}
		}(worker%2 == 1)
	}
	wg.Wait()
	close(errCh)
	for msg := range errCh {
		t.Fatal(msg)
	}
}

func TestCompareReportCLIRejectsBadSweep(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "report.md")
	broken := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(broken, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	illegal := filepath.Join(dir, "illegal.json")
	if err := os.WriteFile(illegal, []byte(`{"headline":"indigit-sat sweep","points":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		path string
		want string
	}{
		{name: "missing", path: filepath.Join(dir, "no-sweep.json"), want: "读取失败"},
		{name: "broken", path: broken, want: "拒绝输入"},
		{name: "illegal", path: illegal, want: "拒绝输入"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Execute([]string{
				"compare-report",
				"--a", "../../configs/schemes/scheme-a.json",
				"--b", "../../configs/schemes/scheme-b.json",
				"--sweep", tc.path,
				"--out", out,
			}, &stdout, &stderr)
			if code == 0 || stdout.Len() != 0 {
				t.Fatalf("非法扫频应失败，code=%d stdout=%q", code, stdout.String())
			}
			if !strings.Contains(stderr.String(), tc.want) {
				t.Fatalf("stderr = %s，期望包含 %q", stderr.String(), tc.want)
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Fatal("失败时不应写出报告")
			}
			if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
				t.Fatalf("失败时留下临时文件: %v", leftover)
			}
		})
	}
}

func writeSweepJSON(t *testing.T, path, param, from, to, step string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"sweep",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--param", param,
		"--from", from,
		"--to", to,
		"--step", step,
		"--format", "json",
		"--out", path,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("sweep %s exit %d\n%s", param, code, stderr.String())
	}
}

func TestCompareArraySolarAbsorptance(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-solar-absorptance.json",
		"--factor", "array_solar_absorptance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.solar_absorptance",
		"changed_inputs: solar_arrays[0].solar_absorptance solar_arrays[1].solar_absorptance",
		"derived_factor: array_solar_absorptance",
		"derived_base: scheme-a",
		"derived_other: scheme-array-solar-absorptance",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t13.728951\t0.000000",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t276.589009\t-28.599867",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t276.589009\t-28.599867",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tthermal\t",
		"array_solar_absorptance changes only the shared solar-array solar_absorptance",
		"does not enter electrical generation",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatal("对照把 pending 印进了输出")
	}
}

func TestCompareArraySubstrateSolarAbsorptance(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-substrate-solar-absorptance.json",
		"--factor", "array_substrate_solar_absorptance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.substrate_solar_absorptance",
		"changed_inputs: solar_arrays[0].substrate_solar_absorptance solar_arrays[1].substrate_solar_absorptance",
		"derived_factor: array_substrate_solar_absorptance",
		"derived_base: scheme-a",
		"derived_other: scheme-array-substrate-solar-absorptance",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t13.728951\t0.000000",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t311.167843\t5.978967",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t311.167843\t5.978967",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tthermal\t",
		"array_substrate_solar_absorptance changes only that shared substrate_solar_absorptance",
		"does not enter electrical generation",
		"not a scientifically accepted input",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "unchanged_quantities:") {
			continue
		}
		for _, forbidden := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
			if strings.Contains(line, forbidden) {
				t.Fatalf("差值为 0 的量被改写成不变: %s", line)
			}
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatal("对照把 pending 印进了输出")
	}
}

func TestCompareReportCLIPresetPairsAndFileMix(t *testing.T) {
	var fileMD, fileErr bytes.Buffer
	if code := Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &fileMD, &fileErr); code != 0 {
		t.Fatalf("文件对照 exit %d\n%s", code, fileErr.String())
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对预设 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if stdout.String() != fileMD.String() {
		t.Fatal("预设 scheme-a 对 scheme-b 应与既有 --a/--b 文件对照逐字节一致")
	}
	text := stdout.String()
	for _, want := range []string{
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"`simulated`",
		"`unverified`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设对照缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 JSON exit %d\n%s", code, stderr.String())
	}
	js := stdout.String()
	for _, want := range []string{
		`"id": "scheme-a"`,
		`"id": "scheme-6u-dd"`,
		`"output_marking": "simulated"`,
		`"scientific_status": "unverified"`,
		`"sat_req_007": "not_satisfied"`,
		`"stage_f": "not_met"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("预设 JSON 缺少 %q\n%s", want, js)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对文件 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != fileMD.String() {
		t.Fatal("预设对文件应与同一对方案的文件对照逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b-preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("文件对预设 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != fileMD.String() {
		t.Fatal("文件对预设应与同一对方案的文件对照逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-report.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || stdout.String() != fileMD.String() {
		t.Fatal("预设 --out 文件应与 stdout 及文件对照一致")
	}

	jsonOut := filepath.Join(dir, "preset-report.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
		"--format", "json",
		"--out", jsonOut,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 JSON --out exit %d\n%s", code, stderr.String())
	}
	writtenJSON, err := os.ReadFile(jsonOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(writtenJSON) != stdout.String() {
		t.Fatal("预设 JSON --out 文件与 stdout 不一致")
	}
}

func TestCompareReportCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线预设对照 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir(t.TempDir())
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-report",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-6u-dd",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录预设对照 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设对照应与原工作目录逐字节一致")
	}
}

func TestCompareReportCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	cases := [][]string{
		{"compare-report", "--a", "../../configs/schemes/scheme-a.json", "--a-preset", "scheme-a", "--b", "../../configs/schemes/scheme-b.json", "--out", out},
		{"compare-report", "--a", "../../configs/schemes/scheme-a.json", "--b", "../../configs/schemes/scheme-b.json", "--b-preset", "scheme-b", "--out", out},
		{"compare-report", "--a-preset", "scheme-a", "--out", out},
		{"compare-report", "--b-preset", "scheme-b", "--out", out},
		{"compare-report", "--a-preset", "scheme-unknown", "--b-preset", "scheme-a", "--out", out},
		{"compare-report", "--a-preset", "a", "--b-preset", "scheme-b", "--out", out},
		{"compare-report", "--a-preset", "", "--b-preset", "scheme-b", "--out", out},
		{"compare-report", "--a-preset", "scheme-a", "--b-preset", "scheme-b", "--format", "xml", "--out", out},
		{"compare-report", "--a-preset", "scheme-a", "--b-preset", "scheme-b", "extra", "--out", out},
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
	code := Execute([]string{"compare-report", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("--help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--a-preset") || !strings.Contains(helpOut.String(), "--b-preset") {
		t.Fatalf("--help 未同步预设标志:\n%s", helpOut.String())
	}
}
