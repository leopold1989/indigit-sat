package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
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

func TestSweepCLIMarkdownJSONAndOut(t *testing.T) {
	schemePath := "../../configs/schemes/scheme-a.json"
	before, err := os.ReadFile(schemePath)
	if err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"sweep",
		"--scheme", schemePath,
		"--param", "ltan_hours",
		"--from", "6",
		"--to", "12",
		"--step", "1.5",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("markdown stderr = %s", stderr.String())
	}
	md := stdout.String()
	for _, want := range []string{
		"# 参数扫频报告",
		"方案 A",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"`ltan_hours`",
		"6.000000",
		"12.000000",
		"1.500000",
		"1.000000",
		"0.000000",
		"43.728951",
		"13.728951",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep",
		"--scheme", schemePath,
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("altitude markdown exit %d\n%s", code, stderr.String())
	}
	alt := stdout.String()
	for _, want := range []string{
		"`altitude_m`",
		"500000.000000",
		"600000.000000",
		"43.728951",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(alt, want) {
			t.Fatalf("高度扫频缺少 %q\n%s", want, alt)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep",
		"--scheme", schemePath,
		"--param", "ltan_hours",
		"--from", "6",
		"--to", "12",
		"--step", "1.5",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	js := stdout.String()
	againStdout, againStderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"sweep",
		"--scheme", schemePath,
		"--param", "ltan_hours",
		"--from", "6",
		"--to", "12",
		"--step", "1.5",
		"--format", "json",
	}, &againStdout, &againStderr); code != 0 {
		t.Fatalf("json 第二次 exit %d\n%s", code, againStderr.String())
	}
	if js != againStdout.String() {
		t.Fatal("JSON 两次输出不一致")
	}
	for _, want := range []string{
		`"baseline_frozen_identity": "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"`,
		`"param": "ltan_hours"`,
		`"illumination_sunlit_fraction": "1.000000"`,
		`"array_generation_w": "43.728951"`,
		`"power_margin_w": "13.728951"`,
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
	out := filepath.Join(dir, "sweep.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep",
		"--scheme", schemePath,
		"--param", "ltan_hours",
		"--from", "6",
		"--to", "12",
		"--step", "1.5",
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
	after, err := os.ReadFile(schemePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("扫频改写了源方案文件")
	}
}

func TestSweepCLIRejectsBadInputs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"sweep"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "用法:") {
		t.Fatalf("缺参数时应打印用法: %s", stderr.String())
	}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "bad param",
			args: []string{"sweep", "--scheme", "../../configs/schemes/scheme-a.json", "--param", "albedo", "--from", "1", "--to", "2", "--step", "1"},
			want: "altitude_m、ltan_hours、battery_capacity_j、array_cell_efficiency、sunlit_load_w、eclipse_load_w",
		},
		{
			name: "step zero",
			args: []string{"sweep", "--scheme", "../../configs/schemes/scheme-a.json", "--param", "ltan_hours", "--from", "6", "--to", "12", "--step", "0"},
			want: "必须大于 0",
		},
		{
			name: "from greater than to",
			args: []string{"sweep", "--scheme", "../../configs/schemes/scheme-a.json", "--param", "ltan_hours", "--from", "12", "--to", "6", "--step", "1"},
			want: "必须小于或等于 to",
		},
		{
			name: "too many points",
			args: []string{"sweep", "--scheme", "../../configs/schemes/scheme-a.json", "--param", "altitude_m", "--from", "500000", "--to", "550000", "--step", "1000"},
			want: "超过上限",
		},
		{
			name: "invalid altitude",
			args: []string{"sweep", "--scheme", "../../configs/schemes/scheme-a.json", "--param", "altitude_m", "--from", "-1", "--to", "1", "--step", "1"},
			want: "必须大于 0",
		},
		{
			name: "invalid ltan",
			args: []string{"sweep", "--scheme", "../../configs/schemes/scheme-a.json", "--param", "ltan_hours", "--from", "23", "--to", "24", "--step", "1"},
			want: "[0, 24)",
		},
	}
	for _, item := range cases {
		stdout.Reset()
		stderr.Reset()
		dir := t.TempDir()
		out := filepath.Join(dir, "should-not-exist.md")
		args := append(append([]string{}, item.args...), "--out", out)
		code = Execute(args, &stdout, &stderr)
		if code == 0 || stdout.Len() != 0 {
			t.Fatalf("%s 应失败，code=%d stdout=%q", item.name, code, stdout.String())
		}
		if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), item.want) {
			t.Fatalf("%s stderr = %s", item.name, stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%s 失败时不应写出报告", item.name)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--param", "ltan_hours",
		"--from", "6",
		"--to", "12",
		"--step", "1.5",
		"--format", "xml",
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应失败，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "markdown") {
		t.Fatalf("非法 format 的中文错误 = %s", stderr.String())
	}
}

func TestSweepCLICSVStdoutAndOut(t *testing.T) {
	schemePath := "../../configs/schemes/scheme-a.json"
	before, err := os.ReadFile(schemePath)
	if err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"sweep",
		"--scheme", schemePath,
		"--param", "array_cell_efficiency",
		"--from", "0.3",
		"--to", "0.4",
		"--step", "0.1",
		"--format", "csv",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("csv exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("csv stderr = %s", stderr.String())
	}
	csvText := stdout.String()
	records, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 {
		t.Fatalf("CSV 行数 = %d\n%s", len(records), csvText)
	}
	if records[0][0] != "param_name" || records[0][6] != "bus_load_w" || records[0][13] != "output_marking" {
		t.Fatalf("CSV 表头 = %v", records[0])
	}
	if records[1][0] != "array_cell_efficiency" || records[1][1] != "0.300000" {
		t.Fatalf("CSV 首行 = %v", records[1])
	}
	if records[1][5] != "43.728951" {
		t.Fatalf("CSV 基线发电 = %s", records[1][5])
	}
	if records[2][1] != "0.400000" || records[2][5] == records[1][5] {
		t.Fatalf("CSV 效率 0.4 行 = %v", records[2])
	}
	for i, row := range records[1:] {
		if row[13] != "simulated" || row[14] != "unverified" || row[15] != "not_satisfied" || row[16] != "not_met" {
			t.Fatalf("CSV 第 %d 行诚实列 = %v", i+1, row)
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "sweep.csv")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep",
		"--scheme", schemePath,
		"--param", "array_cell_efficiency",
		"--from", "0.3",
		"--to", "0.4",
		"--step", "0.1",
		"--format", "csv",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("csv --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != csvText {
		t.Fatal("--out 文件与 stdout CSV 不一致")
	}
	if stdout.String() != csvText {
		t.Fatal("--out 时 stdout 仍应打印同一份 CSV")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep",
		"--scheme", schemePath,
		"--param", "battery_capacity_j",
		"--from", "54000",
		"--to", "54000",
		"--step", "1",
		"--format", "csv",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("battery csv exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "battery_capacity_j") || !strings.Contains(stdout.String(), "54000.000000") {
		t.Fatalf("battery CSV = %s", stdout.String())
	}

	after, err := os.ReadFile(schemePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("扫频改写了源方案文件")
	}
}

func TestSweepGridCLIMarkdownJSONCSVAndOut(t *testing.T) {
	schemePath := "../../configs/schemes/scheme-a.json"
	before, err := os.ReadFile(schemePath)
	if err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"sweep-grid",
		"--scheme", schemePath,
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "2",
		"--y-param", "ltan_hours",
		"--y-min", "6",
		"--y-max", "10.5",
		"--y-steps", "2",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("2x2 markdown exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("2x2 markdown stderr = %s", stderr.String())
	}
	md2 := stdout.String()
	for _, want := range []string{
		"# 二维参数权衡网格报告",
		"方案 A",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"`altitude_m`",
		"`ltan_hours`",
		"500000.000000",
		"600000.000000",
		"6.000000",
		"10.500000",
		"43.728951",
		"13.728951",
		"## 功率裕度 W",
		"## 网格汇总表",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(md2, want) {
			t.Fatalf("2x2 Markdown 缺少 %q\n%s", want, md2)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep-grid",
		"--scheme", schemePath,
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "3",
		"--y-param", "ltan_hours",
		"--y-min", "6",
		"--y-max", "10.5",
		"--y-steps", "3",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("3x3 markdown exit %d\n%s", code, stderr.String())
	}
	md := stdout.String()
	for _, want := range []string{
		"550000.000000",
		"8.250000",
		"网格点数: 9",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("3x3 Markdown 缺少 %q\n%s", want, md)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep-grid",
		"--scheme", schemePath,
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "3",
		"--y-param", "ltan_hours",
		"--y-min", "6",
		"--y-max", "10.5",
		"--y-steps", "3",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	js := stdout.String()
	againStdout, againStderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"sweep-grid",
		"--scheme", schemePath,
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "3",
		"--y-param", "ltan_hours",
		"--y-min", "6",
		"--y-max", "10.5",
		"--y-steps", "3",
		"--format", "json",
	}, &againStdout, &againStderr); code != 0 {
		t.Fatalf("json 第二次 exit %d\n%s", code, againStderr.String())
	}
	if js != againStdout.String() {
		t.Fatal("JSON 两次输出不一致")
	}
	for _, want := range []string{
		`"baseline_frozen_identity": "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"`,
		`"x_param": "altitude_m"`,
		`"y_param": "ltan_hours"`,
		`"point_count": 9`,
		`"array_generation_w": "43.728951"`,
		`"power_margin_w": "13.728951"`,
		`"output_marking": "simulated"`,
		`"scientific_status": "unverified"`,
		`"sat_req_007": "not_satisfied"`,
		`"stage_f": "not_met"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("JSON 缺少 %q\n%s", want, js)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep-grid",
		"--scheme", schemePath,
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "3",
		"--y-param", "ltan_hours",
		"--y-min", "6",
		"--y-max", "10.5",
		"--y-steps", "3",
		"--format", "csv",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("csv exit %d\n%s", code, stderr.String())
	}
	csvText := stdout.String()
	records, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 10 {
		t.Fatalf("CSV 行数 = %d\n%s", len(records), csvText)
	}
	if records[0][0] != "x_param" || records[0][2] != "y_param" || records[0][15] != "output_marking" {
		t.Fatalf("CSV 表头 = %v", records[0])
	}
	if records[1][0] != "altitude_m" || records[1][1] != "500000.000000" || records[1][3] != "6.000000" {
		t.Fatalf("CSV 首点 = %v", records[1])
	}
	if records[1][7] != "43.728951" {
		t.Fatalf("CSV 基线发电 = %s", records[1][7])
	}
	for i, row := range records[1:] {
		if row[15] != "simulated" || row[16] != "unverified" || row[17] != "not_satisfied" || row[18] != "not_met" {
			t.Fatalf("CSV 第 %d 行诚实列 = %v", i+1, row)
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "sweep-grid.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep-grid",
		"--scheme", schemePath,
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "3",
		"--y-param", "ltan_hours",
		"--y-min", "6",
		"--y-max", "10.5",
		"--y-steps", "3",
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
	after, err := os.ReadFile(schemePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("二维网格改写了源方案文件")
	}
}

func TestSweepGridCLIRejectsBadInputs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"sweep-grid"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "用法:") {
		t.Fatalf("缺参数时应打印用法: %s", stderr.String())
	}

	base := []string{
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
	}
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "same axis",
			args: []string{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "3", "--y-param", "altitude_m", "--y-min", "500000", "--y-max", "600000", "--y-steps", "3"},
			want: "两轴参数不能同名",
		},
		{
			name: "unknown x",
			args: []string{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--x-param", "albedo", "--x-min", "0.1", "--x-max", "0.2", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "10.5", "--y-steps", "2"},
			want: "altitude_m、ltan_hours、battery_capacity_j、array_cell_efficiency、sunlit_load_w、eclipse_load_w",
		},
		{
			name: "x steps low",
			args: []string{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "1", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "10.5", "--y-steps", "3"},
			want: "必须在 2 到 11 之间",
		},
		{
			name: "y steps high",
			args: []string{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "3", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "10.5", "--y-steps", "12"},
			want: "必须在 2 到 11 之间",
		},
		{
			name: "too many points",
			args: []string{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "9", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "10.5", "--y-steps", "8"},
			want: "超过上限",
		},
		{
			name: "invalid altitude",
			args: []string{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--x-param", "altitude_m", "--x-min", "-1", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "10.5", "--y-steps", "2"},
			want: "必须大于 0",
		},
		{
			name: "invalid ltan",
			args: []string{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "24", "--y-steps", "2"},
			want: "[0, 24)",
		},
		{
			name: "non integer steps",
			args: []string{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "3.5", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "10.5", "--y-steps", "3"},
			want: "必须是整数",
		},
	}
	for _, item := range cases {
		stdout.Reset()
		stderr.Reset()
		dir := t.TempDir()
		out := filepath.Join(dir, "should-not-exist.md")
		args := append(append([]string{}, item.args...), "--out", out)
		code = Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%s 应退出 2，code=%d stdout=%q", item.name, code, stdout.String())
		}
		if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), item.want) {
			t.Fatalf("%s stderr = %s", item.name, stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%s 失败时不应写出报告", item.name)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute(append(append([]string{}, base...), "--format", "xml"), &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "markdown") {
		t.Fatalf("非法 format 的中文错误 = %s", stderr.String())
	}
}

func TestBatchCompareCLIMarkdownJSONCSVAndOut(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	schemeDD := "../../configs/schemes/scheme-6u-dd.json"
	schemeAM := "../../configs/schemes/scheme-6u-am.json"
	before, err := os.ReadFile(schemeA)
	if err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"batch-compare",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--scheme", schemeDD,
		"--scheme", schemeAM,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("markdown stderr = %s", stderr.String())
	}
	md := stdout.String()
	for _, want := range []string{
		"# 多方案权衡汇总",
		"scheme-a",
		"scheme-b",
		"scheme-6u-dd",
		"scheme-6u-am",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"43.728951",
		"13.728951",
		"missing",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
		"不排名",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"batch-compare",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	js := stdout.String()
	againStdout, againStderr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"batch-compare",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--format", "json",
	}, &againStdout, &againStderr); code != 0 {
		t.Fatalf("json 第二次 exit %d\n%s", code, againStderr.String())
	}
	if js != againStdout.String() {
		t.Fatal("JSON 两次输出不一致")
	}
	for _, want := range []string{
		`"scheme_id": "scheme-a"`,
		`"scheme_id": "scheme-b"`,
		`"frozen_identity": "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"`,
		`"frozen_identity": "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"`,
		`"array_generation_w": "43.728951"`,
		`"power_margin_w": "13.728951"`,
		`"array_temperature_envelope_low_k": "missing"`,
		`"output_marking": "simulated"`,
		`"scientific_status": "unverified"`,
		`"sat_req_007": "not_satisfied"`,
		`"stage_f": "not_met"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("JSON 缺少 %q\n%s", want, js)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"batch-compare",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--format", "csv",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("csv exit %d\n%s", code, stderr.String())
	}
	csvText := stdout.String()
	records, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 {
		t.Fatalf("CSV 行数 = %d\n%s", len(records), csvText)
	}
	if records[0][2] != "scheme_id" || records[0][18] != "output_marking" {
		t.Fatalf("CSV 表头 = %v", records[0])
	}
	if records[1][2] != "scheme-a" || records[1][10] != "43.728951" {
		t.Fatalf("CSV 方案 A 行 = %v", records[1])
	}
	if records[2][2] != "scheme-b" || records[2][16] != "missing" {
		t.Fatalf("CSV 方案 B 行 = %v", records[2])
	}
	for i, row := range records[1:] {
		if row[18] != "simulated" || row[19] != "unverified" || row[20] != "not_satisfied" || row[21] != "not_met" {
			t.Fatalf("CSV 第 %d 行诚实列 = %v", i+1, row)
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "batch.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"batch-compare",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--scheme", schemeDD,
		"--scheme", schemeAM,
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

	csvOut := filepath.Join(dir, "batch.csv")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"batch-compare",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--format", "csv",
		"--out", csvOut,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("csv --out exit %d\n%s", code, stderr.String())
	}
	writtenCSV, err := os.ReadFile(csvOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(writtenCSV) != csvText {
		t.Fatal("--out 文件与 stdout CSV 不一致")
	}
	if stdout.String() != csvText {
		t.Fatal("--out 时 stdout 仍应打印同一份 CSV")
	}

	after, err := os.ReadFile(schemeA)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("批量权衡改写了源方案文件")
	}
}

func TestBatchCompareCLIRejectsBadInputs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"batch-compare"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "用法:") {
		t.Fatalf("缺参数时应打印用法: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"batch-compare",
		"--scheme", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("只有一份方案时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "用法:") {
		t.Fatalf("只有一份方案时应打印用法: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"batch-compare",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--format", "xml",
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应失败，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "markdown") {
		t.Fatalf("非法 format 的中文错误 = %s", stderr.String())
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"batch-compare",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/missing-scheme.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("缺失方案应失败，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "读取失败") {
		t.Fatalf("缺失方案 stderr = %s", stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出报告")
	}

	tooMany := []string{"batch-compare"}
	for i := 0; i < 21; i++ {
		tooMany = append(tooMany, "--scheme", "../../configs/schemes/scheme-a.json")
	}
	tooMany = append(tooMany, "--out", out)
	stdout.Reset()
	stderr.Reset()
	code = Execute(tooMany, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("超过上限应失败，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "超过上限") {
		t.Fatalf("超过上限 stderr = %s", stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("超过上限时不应写出报告")
	}
}

func TestBatchCompareCLIPresetMatchesSchemeFiles(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	schemeDD := "../../configs/schemes/scheme-6u-dd.json"
	schemeAM := "../../configs/schemes/scheme-6u-am.json"
	formats := []string{"", "json", "csv"}
	for _, format := range formats {
		fileArgs := []string{
			"batch-compare",
			"--scheme", schemeA,
			"--scheme", schemeB,
			"--scheme", schemeDD,
			"--scheme", schemeAM,
		}
		presetArgs := []string{
			"batch-compare",
			"--preset", "scheme-a",
			"--preset", "scheme-b",
			"--preset", "scheme-6u-dd",
			"--preset", "scheme-6u-am",
		}
		if format != "" {
			fileArgs = append(fileArgs, "--format", format)
			presetArgs = append(presetArgs, "--format", format)
		}
		var fileOut, fileErr, presetOut, presetErr bytes.Buffer
		if code := Execute(fileArgs, &fileOut, &fileErr); code != 0 {
			t.Fatalf("文件权衡 format=%q exit %d\n%s", format, code, fileErr.String())
		}
		if code := Execute(presetArgs, &presetOut, &presetErr); code != 0 {
			t.Fatalf("预设权衡 format=%q exit %d\n%s", format, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("format=%q 时四套 --preset 应与 --scheme 文件逐字节一致", format)
		}
		text := presetOut.String()
		for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
			if !strings.Contains(text, want) {
				t.Fatalf("预设权衡缺少 %q\n%s", want, text)
			}
		}
		if format == "" && !strings.Contains(text, "不排名") {
			t.Fatalf("预设 Markdown 缺少不排名\n%s", text)
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-batch.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"batch-compare",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
		"--preset", "scheme-6u-dd",
		"--preset", "scheme-6u-am",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("预设 --out 文件与 stdout 不一致")
	}

	fileOut, fileErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute([]string{
		"batch-compare",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--scheme", schemeDD,
		"--scheme", schemeAM,
		"--out", filepath.Join(dir, "file-batch.md"),
	}, &fileOut, &fileErr); code != 0 {
		t.Fatalf("文件 --out exit %d\n%s", code, fileErr.String())
	}
	if stdout.String() != fileOut.String() {
		t.Fatal("预设 --out 路径应与 --scheme --out 逐字节一致")
	}
}

func TestBatchCompareCLIMixedPresetAndSchemeKeepsOrder(t *testing.T) {
	var mixedOut, mixedErr bytes.Buffer
	code := Execute([]string{
		"batch-compare",
		"--preset", "scheme-b",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--preset", "scheme-6u-am",
		"--scheme", "../../configs/schemes/scheme-6u-dd.json",
		"--format", "json",
	}, &mixedOut, &mixedErr)
	if code != 0 {
		t.Fatalf("混排 exit %d\n%s", code, mixedErr.String())
	}

	var fileOut, fileErr bytes.Buffer
	code = Execute([]string{
		"batch-compare",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-6u-am.json",
		"--scheme", "../../configs/schemes/scheme-6u-dd.json",
		"--format", "json",
	}, &fileOut, &fileErr)
	if code != 0 {
		t.Fatalf("文件顺序 exit %d\n%s", code, fileErr.String())
	}
	if mixedOut.String() != fileOut.String() {
		t.Fatal("混排 --preset/--scheme 应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
	js := mixedOut.String()
	firstB := strings.Index(js, `"scheme_id": "scheme-b"`)
	firstA := strings.Index(js, `"scheme_id": "scheme-a"`)
	firstAM := strings.Index(js, `"scheme_id": "scheme-6u-am"`)
	firstDD := strings.Index(js, `"scheme_id": "scheme-6u-dd"`)
	if firstB < 0 || firstA < 0 || firstAM < 0 || firstDD < 0 || !(firstB < firstA && firstA < firstAM && firstAM < firstDD) {
		t.Fatalf("混排 JSON 未保持输入顺序\n%s", js)
	}
}

func TestBatchCompareCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"batch-compare",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
		"--preset", "scheme-6u-dd",
		"--preset", "scheme-6u-am",
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线预设权衡 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"batch-compare",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
		"--preset", "scheme-6u-dd",
		"--preset", "scheme-6u-am",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录预设权衡 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设权衡应与原工作目录逐字节一致")
	}
}

func TestBatchCompareCLIRejectsPresetFlagErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	tooMany := []string{"batch-compare"}
	for i := 0; i < 21; i++ {
		tooMany = append(tooMany, "--preset", "scheme-a")
	}
	tooMany = append(tooMany, "--out", out)
	cases := [][]string{
		{"batch-compare", "--preset", "scheme-a", "--out", out},
		{"batch-compare", "--preset", "scheme-unknown", "--preset", "scheme-a", "--out", out},
		{"batch-compare", "--preset", "a", "--preset", "scheme-b", "--out", out},
		{"batch-compare", "--preset", "", "--preset", "scheme-b", "--out", out},
		{"batch-compare", "--preset", "scheme-a", "--preset", "scheme-b", "--format", "xml", "--out", out},
		{"batch-compare", "--preset", "scheme-a", "--preset", "scheme-b", "extra", "--out", out},
		tooMany,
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
	code := Execute([]string{"batch-compare", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("batch-compare --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("batch-compare --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestExportCLIWritesDeterministicFile(t *testing.T) {
	dir := t.TempDir()
	out := dir + "/a.gltf"
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"export-gltf",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	if !strings.Contains(text, "output_marking: simulated") || !strings.Contains(text, "scientific_status: unverified") {
		t.Fatalf("导出说明缺少标记\n%s", text)
	}
	first, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if code := Execute([]string{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--out", out}, &stdout, &stderr); code != 0 {
		t.Fatal(stderr.String())
	}
	second, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("命令行两次导出的字节不同")
	}
}

func TestRejectedExportLeavesNoFile(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	bad := dir + "/bad.json"
	out := dir + "/bad.gltf"
	replaced := strings.Replace(string(raw), `"unit": "m"`, `"unit": "km"`, 1)
	if err := os.WriteFile(bad, []byte(replaced), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"export-gltf", "--scheme", bad, "--out", out}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("错误单位应失败")
	}
	if stdout.Len() != 0 {
		t.Fatalf("失败时不应有 stdout: %s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后不应写出 glTF")
	}
}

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

func TestCompareAttitudeFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-attitude.json",
		"--factor", "attitude",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.attitude_mode.mode",
		"changed_inputs: assumptions.attitude_mode.mode",
		"derived_factor: attitude",
		"derived_base: scheme-a",
		"derived_other: scheme-attitude",
		"derived_source: canonical_bytes",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tattitude\t",
		"velocity_roll_to_zenith",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
}

func TestCompareArrayPointingFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-pointing.json",
		"--factor", "array_pointing",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.array_pointing.mode",
		"changed_inputs: assumptions.array_pointing.mode",
		"derived_factor: array_pointing",
		"derived_base: scheme-a",
		"derived_other: scheme-array-pointing",
		"derived_source: canonical_bytes",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tarray_pointing\t",
		"sun_facing",
		"body_fixed",
		"shared_sample_times: psi",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatalf("对照把 pending 印进了输出")
	}
}

func TestCompareBatteryUsableFractionFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-b.json",
		"--other", "../../configs/schemes/scheme-battery-usable-fraction.json",
		"--factor", "battery_usable_fraction",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.battery.usable_fraction.value",
		"changed_inputs: assumptions.battery.usable_fraction.value",
		"derived_factor: battery_usable_fraction",
		"derived_base: scheme-b",
		"derived_other: scheme-battery-usable-fraction",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t10.774676\t10.774676\t0.000000",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t-19.225324\t-19.225324\t0.000000",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t205.973620\t205.973620\t0.000000",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t275.017099\t275.017099\t0.000000",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t61877.410238\t61877.410238\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t27000.000000\t-16200.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t-18677.410238\t-34877.410238\t-16200.000000",
		"eclipse_verdict\tscheme_a\tdeficit\tsimulated",
		"eclipse_verdict\tscheme_b\tdeficit\tsimulated",
		"scientific_status: unverified",
		"output_marking: simulated",
		"不是充放电效率",
		"battery_usable_fraction changes only assumptions.battery.usable_fraction.value",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatal("对照把 pending 印进了输出")
	}
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "unchanged_quantities:") {
			continue
		}
		for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
			if strings.Contains(line, banned) {
				t.Fatalf("%s 被写进了不变的量: %s", banned, line)
			}
		}
	}
}

func TestCompareBatteryChargeDischargeEfficiencyFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-battery-charge-discharge-efficiency.json",
		"--factor", "battery_charge_discharge_efficiency",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.battery.charge_discharge_efficiency.value",
		"changed_inputs: assumptions.battery.charge_discharge_efficiency.value",
		"derived_factor: battery_charge_discharge_efficiency",
		"derived_base: scheme-a",
		"derived_other: scheme-battery-charge-discharge-efficiency",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t34560.000000\t-8640.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t34560.000000\t-8640.000000",
		"eclipse_verdict\tscheme_a\tcarries\tsimulated",
		"eclipse_verdict\tscheme_b\tcarries\tsimulated",
		"scientific_status: unverified",
		"output_marking: simulated",
		"合成一个因素",
		"至少 1 J",
		"battery_charge_discharge_efficiency changes only assumptions.battery.charge_discharge_efficiency.value",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "unchanged_quantities:") {
			continue
		}
		for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
			if strings.Contains(line, banned) {
				t.Fatalf("%s 被写进了不变的量: %s", banned, line)
			}
		}
	}
}

func TestCompareBatteryFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-b.json",
		"--other", "../../configs/schemes/scheme-battery.json",
		"--factor", "battery_capacity",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.battery.energy_capacity_j.value",
		"changed_inputs: assumptions.battery.energy_capacity_j.value",
		"derived_factor: battery_capacity",
		"derived_base: scheme-b",
		"derived_other: scheme-battery",
		"derived_source: canonical_bytes",
		"scientific_status: unverified",
		"output_marking: simulated",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_verdict\tscheme_a\tdeficit\tsimulated",
		"eclipse_verdict\tscheme_b\tcarries\tsimulated",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tbattery\t",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "ledger\teclipse_load_energy_j") || strings.Contains(text, "ledger\teclipse_generation_energy_j") || strings.Contains(text, "ledger\teclipse_energy_margin_j") || strings.Contains(text, "ledger\tbattery_usable_energy_j") || strings.Contains(text, "pending") {
		t.Fatal("对照把焦耳项或 pending 印进了账本")
	}
}

func TestCompareRadiatorFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-radiator.json",
		"--factor", "radiator_area",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: radiators[0].width_m",
		"changed_inputs: radiators[0].width_m",
		"derived_factor: radiator_area",
		"derived_base: scheme-a",
		"derived_other: scheme-radiator",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"差值为 0，不是变化",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tthermal\t",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"width_m times height_m",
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

func TestCompareRadiatorEmissivityFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-radiator-emissivity.json",
		"--factor", "radiator_emissivity",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: radiators[0].ir_emissivity",
		"changed_inputs: radiators[0].ir_emissivity",
		"derived_factor: radiator_emissivity",
		"derived_base: scheme-a",
		"derived_other: scheme-radiator-emissivity",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"同时用于该散热面的热辐射和地球红外吸收",
		"净结果",
		"若差值为 0，列在 unchanged_quantities，不是变化",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"domain\tthermal\t",
		"used both for that radiator's heat rejection and for its Earth-infrared absorption",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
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

func TestCompareRadiatorSolarAbsorptanceFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-radiator-solar-absorptance.json",
		"--factor", "radiator_solar_absorptance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: radiators[0].solar_absorptance",
		"changed_inputs: radiators[0].solar_absorptance",
		"derived_factor: radiator_solar_absorptance",
		"derived_base: scheme-a",
		"derived_other: scheme-radiator-solar-absorptance",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j body_temperature_envelope_low_k array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"只缩放该散热面的太阳直射吸收和反照吸收",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"domain\tthermal\t",
		"scales that face's direct solar absorption and its albedo absorption",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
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

func TestCompareAlbedoFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-albedo.json",
		"--factor", "albedo",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.albedo.value",
		"changed_inputs: assumptions.albedo.value",
		"derived_factor: albedo",
		"derived_base: scheme-a",
		"derived_other: scheme-albedo",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"已经缩放进该面所在节点的稳态包络",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"domain\tthermal\t",
		"SAT-REQ-005 albedo changes only assumptions.albedo.value",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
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

func TestCompareEarthIRFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-earth-ir.json",
		"--factor", "earth_ir",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.earth_ir_w_m2.value",
		"changed_inputs: assumptions.earth_ir_w_m2.value",
		"derived_factor: earth_ir",
		"derived_base: scheme-a",
		"derived_other: scheme-earth-ir",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"已经缩放进该面所在节点的稳态包络",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"domain\tthermal\t",
		"SAT-REQ-005 earth_ir changes only assumptions.earth_ir_w_m2.value",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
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

func TestCompareArrayAreaFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-area.json",
		"--factor", "array_area",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.width_m",
		"changed_inputs: solar_arrays[0].width_m solar_arrays[1].width_m",
		"derived_factor: array_area",
		"derived_base: scheme-a",
		"derived_other: scheme-array-area",
		"derived_source: canonical_bytes",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tpower\t",
		"width_m times height_m",
		"authorized geometric size for generation",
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

func TestCompareArrayCellEfficiencyFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-cell-efficiency.json",
		"--factor", "array_cell_efficiency",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.cell_efficiency",
		"changed_inputs: solar_arrays[0].cell_efficiency solar_arrays[1].cell_efficiency",
		"derived_factor: array_cell_efficiency",
		"derived_base: scheme-a",
		"derived_other: scheme-array-cell-efficiency",
		"derived_source: canonical_bytes",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t58.305268\t14.576317",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t28.305268\t14.576317",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t294.438079\t-10.750798",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t294.438079\t-10.750798",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不把发电余量当作热输入",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tpower\t",
		"shared solar-array cell_efficiency",
		"generation leftover is not a heat input",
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

func TestCompareArrayEfficiencyTemperatureCoeffFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-efficiency-temperature-coeff.json",
		"--factor", "array_efficiency_temperature_coeff",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.efficiency_temperature_coeff_per_k",
		"changed_inputs: solar_arrays[0].efficiency_temperature_coeff_per_k solar_arrays[1].efficiency_temperature_coeff_per_k",
		"derived_factor: array_efficiency_temperature_coeff",
		"derived_base: scheme-a",
		"derived_other: scheme-array-efficiency-temperature-coeff",
		"derived_source: canonical_bytes",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.594431\t-1.134521",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.594431\t-1.134521",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"一次电修正",
		"不是 DET",
		"不把修正写成 0 K",
		"偏陡的假定灵敏度",
		"不是可靠的冷况增益",
		"first-order form intended near 300 K",
		"steep silicon-like what-if",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tpower\t",
		"efficiency_temperature_coeff_per_k",
		"not a DET voltage model",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "unchanged_quantities:") && strings.Contains(line, banned) {
				t.Fatalf("%s 被写成不变: %s", banned, line)
			}
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatal("对照把 pending 印进了输出")
	}
}

func TestCompareLineLossFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-line-loss.json",
		"--factor", "line_loss",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.line_loss_fraction",
		"changed_inputs: assumptions.line_loss_fraction",
		"derived_factor: line_loss",
		"derived_base: scheme-a",
		"derived_other: scheme-line-loss",
		"derived_source: canonical_bytes",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t41.542504\t-2.186448",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t11.542504\t-2.186448",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t255.729250\t0.000000",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"不是入射角",
		"不是寿命末期",
		"不是设计裕度",
		"不抄讲义里的百分数",
		"line_loss_fraction",
		"not an incidence modifier",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
}

func TestCompareIAMFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-iam.json",
		"--factor", "iam",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.iam_b0",
		"changed_inputs: assumptions.iam_b0",
		"derived_factor: iam",
		"derived_base: scheme-a",
		"derived_other: scheme-iam",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.626605\t-1.102346",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.626605\t-1.102346",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t303.247076\t-1.941801",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t303.247076\t-1.941801",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t255.729250\t0.000000",
		"不是寿命末期",
		"不是设计裕度",
		"不抄讲义里的百分数",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "unchanged_quantities:") {
			for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "array_temperature_envelope"} {
				if strings.Contains(line, banned) {
					t.Fatalf("%s 被写成不变: %s", banned, line)
				}
			}
		}
	}
}

func TestCompareEOLFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-eol.json",
		"--factor", "eol",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.eol_degradation",
		"changed_inputs: assumptions.eol_degradation",
		"derived_factor: eol",
		"derived_base: scheme-a",
		"derived_other: scheme-eol",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.417083\t-1.311869",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.417083\t-1.311869",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t306.102402\t0.913525",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t306.102402\t0.913525",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t255.729250\t0.000000",
		"不是入射角",
		"不是设计裕度",
		"不是讲义里的剩余 93%",
		"eol_degradation",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "unchanged_quantities:") {
			for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "array_temperature_envelope"} {
				if strings.Contains(line, banned) {
					t.Fatalf("%s 被写成不变: %s", banned, line)
				}
			}
		}
	}
}

func TestCompareDesignMarginFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-design-margin.json",
		"--factor", "design_margin",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.design_margin_fraction",
		"changed_inputs: assumptions.design_margin_fraction",
		"derived_factor: design_margin",
		"derived_base: scheme-a",
		"derived_other: scheme-design-margin",
		"derived_source: canonical_bytes",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.417083\t-1.311869",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.417083\t-1.311869",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t255.729250\t0.000000",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"规划降额",
		"不抄讲义里的百分数",
		"design_margin_fraction",
		"planning contingency",
		"not written into this residual",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "unchanged_quantities:") && strings.Contains(line, banned) {
				t.Fatalf("%s 被写成不变: %s", banned, line)
			}
		}
	}
}

func TestCompareBodyRadiatorConductanceFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-body-radiator-conductance.json",
		"--factor", "body_radiator_conductance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.body_radiator_conductance_w_per_k",
		"changed_inputs: assumptions.body_radiator_conductance_w_per_k",
		"derived_factor: body_radiator_conductance",
		"derived_base: scheme-a",
		"derived_other: scheme-body-radiator-conductance",
		"derived_source: canonical_bytes",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t270.487378\t14.758128",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t260.176601\t273.683286\t13.506685",
		"value\tradiator_temperature_envelope_low_k\tK\tsimulated\tmissing\t239.022987\tmissing",
		"value\tradiator_temperature_envelope_high_k\tK\tsimulated\tmissing\t245.363470\tmissing",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"radiator_node",
		"assumed",
		"不是 Thermal Desktop",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "unchanged_quantities:") {
			for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "radiator_temperature_envelope", "body_temperature_envelope"} {
				if strings.Contains(line, banned) {
					t.Fatalf("%s 被写成不变: %s", banned, line)
				}
			}
		}
	}
}

func TestCompareArrayBodyConductanceFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-body-conductance.json",
		"--factor", "array_body_conductance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.array_body_conductance_w_per_k",
		"changed_inputs: assumptions.array_body_conductance_w_per_k",
		"derived_factor: array_body_conductance",
		"derived_base: scheme-a",
		"derived_other: scheme-array-body-conductance",
		"derived_source: canonical_bytes",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t257.204205\t1.474955",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t260.176601\t261.454796\t1.278196",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t303.762947\t-1.425930",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t303.890047\t-1.298830",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"Q = G (T_array - T_body)",
		"0.0063",
		"偏陡的假定 what-if",
		"不是 DET",
		"不是可靠的冷况预测",
		"不是 Thermal Desktop",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "unchanged_quantities:") {
			for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "radiator_temperature_envelope", "body_temperature_envelope", "array_temperature_envelope"} {
				if strings.Contains(line, banned) {
					t.Fatalf("%s 被写成不变: %s", banned, line)
				}
			}
		}
		if strings.Contains(line, "radiator_temperature_envelope") {
			t.Fatalf("这一因素不应拆出散热节点: %s", line)
		}
	}
}

func TestCompareArrayPackingFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-packing-factor.json",
		"--factor", "array_packing_factor",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.packing_factor",
		"changed_inputs: solar_arrays[0].packing_factor solar_arrays[1].packing_factor",
		"derived_factor: array_packing_factor",
		"derived_base: scheme-a",
		"derived_other: scheme-array-packing-factor",
		"derived_source: canonical_bytes",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t34.011407\t-9.717545",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t4.011407\t-9.717545",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t298.993564\t-6.195313",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t298.993564\t-6.195313",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不把发电余量当作热输入",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tpower\t",
		"shared solar-array packing_factor",
		"not a shadowing model",
		"generation leftover is not a heat input",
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

func TestCompareSolarDeclinationFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-solar-declination.json",
		"--factor", "solar_declination",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.solar_declination_rad.value",
		"changed_inputs: assumptions.solar_declination_rad.value",
		"derived_factor: solar_declination",
		"derived_base: scheme-a",
		"derived_other: scheme-solar-declination",
		"derived_source: canonical_bytes",
		"unchanged_quantities: eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.489233\t-1.239718",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.489233\t-1.239718",
		"value\tillumination_sunlit_fraction\t1\tsimulated\t1.000000\t1.000000\t0.000000",
		"value\teclipse_duration_s\ts\tsimulated\t0.000000\t0.000000\t0.000000",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t256.337661\t0.608411",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t260.176601\t265.271286\t5.094685",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不是精密星历，不是带日期的季节模型，也不引入历元",
		"bus_load_w = sunlit_load_w × illumination_sunlit_fraction + eclipse_load_w × (1 - illumination_sunlit_fraction)",
		"scientific_status: unverified",
		"output_marking: simulated",
		"no epoch",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "unchanged_quantities: illumination_sunlit_fraction") || strings.Contains(text, " eclipse_duration_s ") || strings.Contains(text, " orbit_altitude_m ") {
		t.Fatal("差值为 0 的日照分数、地影时长或高度被改写成不变")
	}
}

func TestCompareEclipseLoadFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-b.json",
		"--other", "../../configs/schemes/scheme-eclipse-load.json",
		"--factor", "eclipse_load",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.eclipse_load_w.value",
		"changed_inputs: assumptions.eclipse_load_w.value",
		"derived_base: scheme-b",
		"derived_other: scheme-eclipse-load",
		"derived_source: canonical_bytes",
		"derived_factor: eclipse_load",
		"scientific_status: unverified",
		"output_marking: simulated",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tbattery\t",
		"assumptions.eclipse_load_w",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "ledger\teclipse_load_energy_j") || strings.Contains(text, "ledger\teclipse_energy_margin_j") || strings.Contains(text, "pending") {
		t.Fatal("对照把焦耳项或 pending 印进了账本")
	}
	for _, want := range []string{
		"value\tpower_margin_w\tW\tsimulated\t-19.225324\t-29.891577\t-10.666254",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t40.666254\t10.666254",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t205.973620\t220.639272\t14.665652",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t275.017099\t281.625931\t6.608832",
		"unchanged_quantities: array_generation_w generated_power_w array_temperature_envelope_high_k eclipse_generation_energy_j battery_usable_energy_j",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
}

func TestCompareSunlitLoadFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-b.json",
		"--other", "../../configs/schemes/scheme-sunlit-load.json",
		"--factor", "sunlit_load",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.sunlit_load_w.value",
		"changed_inputs: assumptions.sunlit_load_w.value",
		"derived_factor: sunlit_load",
		"derived_base: scheme-b",
		"derived_other: scheme-sunlit-load",
		"value\tpower_margin_w\tW\tsimulated\t-19.225324\t-38.559070\t-19.333746",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t49.333746\t19.333746",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t61877.410238\t61877.410238\t0.000000",
		"unchanged_quantities: array_generation_w generated_power_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_high_k",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
}

func TestMismatchedBusLoadRecordIsRejected(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	bad := bytes.Replace(raw, []byte(`"sunlit_load_w"`), []byte(`"bus_load_w": {"value": 31, "unit": "W", "source": "simulated"}, "sunlit_load_w"`), 1)
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	out := filepath.Join(dir, "out.txt")
	if err := os.WriteFile(path, bad, 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"run", "--scheme", path, "--out", out}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("不一致的 bus_load_w 不应发表\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "合成不一致") {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后仍写出了运行文本")
	}
}

func TestAccessCLIPublishesSequence(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "access.json")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"access",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--access", "../../configs/access/imaging-access-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		`"command": "sat access"`,
		`"scientific_status": "unverified"`,
		`"output_marking": "simulated"`,
		`"scheme_id": "scheme-b"`,
		`"node_kind": "ltan"`,
		`"footprint_resolution": "missing"`,
		`"source": "assumed"`,
		"几何可达，但目标在地影里，光照差",
		"not_orbit_average_ledger",
		"no epoch",
		"no 6-DOF integrator",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q", want)
		}
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != text {
		t.Fatal("写出的序列与 stdout 不一致")
	}
	committed, err := os.ReadFile("../../workbench/public/fixtures/imaging-access.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(committed) != text {
		t.Fatal("workbench 显示夹具不是 sat access 的输出")
	}
}

func TestAccessCLIRejectsWrongScheme(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "access.json")
	if err := os.WriteFile(out, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"access",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--access", "../../configs/access/imaging-access-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatal("方案编号不一致时不应发表序列")
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "kept" {
		t.Fatal("拒绝后改写了已有输出")
	}
}

func TestAccessCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	cases := []struct {
		preset string
		access string
		ok     bool
	}{
		{"scheme-a", "../../configs/access/imaging-access-a.json", true},
		{"scheme-b", "../../configs/access/imaging-access-b.json", true},
		{"scheme-6u-dd", "../../configs/access/imaging-access-a.json", false},
		{"scheme-6u-am", "../../configs/access/imaging-access-b.json", false},
	}
	for _, tc := range cases {
		path := "../../configs/schemes/" + tc.preset + ".json"
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{"access", "--scheme", path, "--access", tc.access}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{"access", "--preset", tc.preset, "--access", tc.access}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s --preset 退出码 %d 应与 --scheme 的 %d 一致", tc.preset, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset stdout 应与 --scheme 磁盘文件逐字节一致", tc.preset)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s --preset stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", tc.preset, fileErr.String(), presetErr.String())
		}
		if tc.ok {
			if fileCode != 0 || fileErr.Len() != 0 {
				t.Fatalf("%s 应成功 exit %d\n%s", tc.preset, fileCode, fileErr.String())
			}
			for _, want := range []string{`"scientific_status": "unverified"`, `"output_marking": "simulated"`, `"scheme_id": "` + tc.preset + `"`} {
				if !strings.Contains(fileOut.String(), want) {
					t.Fatalf("%s 缺少 %q\n%s", tc.preset, want, fileOut.String())
				}
			}
		} else {
			if fileCode != 1 || fileOut.Len() != 0 || !strings.Contains(fileErr.String(), "拒绝输入: scheme_id: 与方案 id 不一致") {
				t.Fatalf("%s 拒绝输出不对 stdout=%q stderr=%q code=%d", tc.preset, fileOut.String(), fileErr.String(), fileCode)
			}
		}
	}

	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	accessAPath, err := filepath.Abs("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	accessBPath, err := filepath.Abs("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}

	var baselineAOut, baselineAErr bytes.Buffer
	if code := Execute([]string{"access", "--scheme", schemeAPath, "--access", accessAPath}, &baselineAOut, &baselineAErr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineAErr.String())
	}
	var baselineBOut, baselineBErr bytes.Buffer
	if code := Execute([]string{"access", "--scheme", schemeBPath, "--access", accessBPath}, &baselineBOut, &baselineBErr); code != 0 {
		t.Fatalf("方案 B 基线 exit %d\n%s", code, baselineBErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"access", "--preset", "scheme-a", "--access", accessAPath}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 --preset scheme-a exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineAOut.String() {
		t.Fatal("跨目录 --preset scheme-a 输出应与 --scheme 方案 A 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"access", "--preset", "scheme-b", "--access", accessBPath}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 --preset scheme-b exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineBOut.String() {
		t.Fatal("跨目录 --preset scheme-b 输出应与 --scheme 方案 B 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"access", "--preset", "scheme-6u-dd", "--access", accessAPath}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入: scheme_id: 与方案 id 不一致") {
		t.Fatalf("跨目录 6U 预设应保持 scheme_id 拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.json")
	kept := filepath.Join(dir, "kept.json")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"access", "--preset", "scheme-6u-dd", "--access", accessAPath, "--out", out}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("6U 拒绝应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("6U 拒绝时不应创建 --out")
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"access", "--preset", "scheme-6u-am", "--access", accessBPath, "--out", kept}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("6U 拒绝应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("6U 拒绝改写了已有 --out")
	}
}

func TestAccessCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.json")
	access := "../../configs/access/imaging-access-b.json"
	cases := [][]string{
		{"access", "--scheme", "../../configs/schemes/scheme-b.json", "--preset", "scheme-b", "--access", access, "--out", out},
		{"access", "--access", access, "--out", out},
		{"access", "--preset", "scheme-unknown", "--access", access, "--out", out},
		{"access", "--preset", "a", "--access", access, "--out", out},
		{"access", "--preset", "", "--access", access, "--out", out},
		{"access", "--preset", "scheme-b", "--out", out},
		{"access", "--scheme", "../../configs/schemes/scheme-b.json", "--out", out},
		{"access", "--preset", "scheme-b", "--access", access, "extra", "--out", out},
		{"access", "--scheme", "../../configs/schemes/scheme-b.json", "--access", access, "--unknown", "--out", out},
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

	kept := filepath.Join(dir, "kept.json")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"access", "--preset", "scheme-unknown", "--access", access, "--out", kept}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知预设应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("未知预设改写了已有 --out")
	}

	var unknownOut, unknownErr bytes.Buffer
	if code := Execute([]string{"access", "--preset", "scheme-unknown", "--access", access}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"access", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("access --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("access --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestEclipseLoadFactorRejectsZeroEclipse(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-eclipse-load.json",
		"--factor", "eclipse_load",
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("地影时长为 0 时不应发表对照\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "地影时长必须大于 0") {
		t.Fatalf("stderr = %s", stderr.String())
	}
}

func TestFailedCompareDoesNotReplaceOutput(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	out := filepath.Join(dir, "compare.txt")
	if err := os.WriteFile(bad, bytes.Replace(raw, []byte(`"unit": "m"`), []byte(`"unit": "km"`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"compare", "--a", bad, "--b", "../../configs/schemes/scheme-b.json", "--out", out}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("错误单位的对照应失败")
	}
	if stdout.Len() != 0 {
		t.Fatalf("失败时不应有 stdout: %s", stdout.String())
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "kept" {
		t.Fatalf("失败对照改写了已有输出: %s", got)
	}
	if temps := leftoverTemps(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func TestUnknownFactorWritesNothing(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "factor.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-b.json",
		"--factor", "both",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("未授权参数应失败")
	}
	if stdout.Len() != 0 {
		t.Fatalf("失败时不应有 stdout: %s", stdout.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("失败的单因素对照不应写出文件")
	}
	if temps := leftoverTemps(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func TestExportOntoDirectoryLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.Mkdir(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--out", blocked}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("导出到目录应失败")
	}
	if stdout.Len() != 0 {
		t.Fatalf("失败时不应有 stdout: %s", stdout.String())
	}
	info, err := os.Stat(blocked)
	if err != nil || !info.IsDir() {
		t.Fatal("原目录应保持为目录")
	}
	if temps := leftoverTemps(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func TestCasesCLIListsAndApplies(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"cases"}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	list := stdout.String()
	for _, want := range []string{
		"indigit-sat cases",
		"scientific_status: unverified",
		"output_marking: simulated",
		"case_count: 3",
		"case\thottest\t最热\tscheme-a",
		"case\tcoldest\t最冷\tscheme-a",
		"case\tunpowered\t整轨断电\tscheme-b",
		"case_factor\tsunlit_load\tassumptions.sunlit_load_w.value\t0\tW\tassumed",
		"case_factor\teclipse_load\tassumptions.eclipse_load_w.value\t0\tW\tassumed",
	} {
		if !strings.Contains(list, want) {
			t.Fatalf("列表缺少 %q\n%s", want, list)
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "unpowered.txt")
	stdout.Reset()
	code = Execute([]string{
		"apply-case",
		"--case", "unpowered",
		"--base", "../../configs/schemes/scheme-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if stdout.String() == "" || !strings.Contains(stdout.String(), "difference_class: named_case") {
		t.Fatal("apply-case 没有发表命名工况")
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("写出的工况文本与 stdout 不一致")
	}

	kept := filepath.Join(dir, "kept.txt")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"apply-case",
		"--case", "unpowered",
		"--base", "../../configs/schemes/scheme-a.json",
		"--out", kept,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatal("方案 A 不应发表整轨断电")
	}
	if !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("stderr = %s", stderr.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("拒绝后改写了已有输出")
	}
}

func TestReferenceEclipseCLI(t *testing.T) {
	reference := "../../configs/reference/orekit-eclipse-umbra.json"
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"reference-eclipse",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--reference", reference,
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat reference-eclipse",
		"frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"published_eclipse_duration_s: 0.000000",
		"reference_eclipse_duration_s: 0.000000",
		"difference_reference_minus_published_s: 0.000000",
		"unchanged_quantities: none",
		"temperature: not_in_this_report",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	stdout.Reset()
	code = Execute([]string{
		"reference-eclipse",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--reference", reference,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text = stdout.String()
	for _, want := range []string{
		"published_eclipse_duration_s: 2062.580341",
		"reference_eclipse_duration_s: 2053.227009",
		"difference_reference_minus_published_s: -9.353332",
		"setup_check_role: not_published",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"compare", "--a", "../../configs/schemes/scheme-a.json", "--b", "../../configs/schemes/scheme-b.json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatal(stderr.String())
	}
	if strings.Contains(stdout.String(), "reference_only") || strings.Contains(stdout.String(), "conical_umbra") {
		t.Fatal("默认对照不该出现参考标记")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"reference-eclipse",
		"--scheme", "../../configs/schemes/scheme-solar-declination.json",
		"--reference", reference,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("赤纬不同的方案应被拒绝，stdout=%q stderr=%s", stdout.String(), stderr.String())
	}

	body, err := os.ReadFile(reference)
	if err != nil {
		t.Fatal(err)
	}
	body[20] ^= 0x01
	tampered := filepath.Join(t.TempDir(), "tampered.json")
	if err := os.WriteFile(tampered, body, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"reference-eclipse",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--reference", tampered,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("改过的夹具应被拒绝，stdout=%q stderr=%s", stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"reference-eclipse", "--scheme", "../../configs/schemes/scheme-a.json"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参考路径应退出 2，code=%d stdout=%q", code, stdout.String())
	}
}

func TestReferenceEclipseCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	reference := "../../configs/reference/orekit-eclipse-umbra.json"
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{"reference-eclipse", "--scheme", path, "--reference", reference}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{"reference-eclipse", "--preset", id, "--reference", reference}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s --preset 退出码 %d 应与 --scheme 的 %d 一致", id, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset stdout 应与 --scheme 磁盘文件逐字节一致", id)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s --preset stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", id, fileErr.String(), presetErr.String())
		}
		switch id {
		case "scheme-a", "scheme-b":
			if fileCode != 0 || fileErr.Len() != 0 {
				t.Fatalf("%s 应成功 exit %d\n%s", id, fileCode, fileErr.String())
			}
			for _, want := range []string{"simulated", "unverified", "role: reference_only", "energy_ledger: not_rewritten"} {
				if !strings.Contains(fileOut.String(), want) {
					t.Fatalf("%s 缺少 %q\n%s", id, want, fileOut.String())
				}
			}
		default:
			if fileCode == 0 || fileOut.Len() != 0 || !strings.Contains(fileErr.String(), "拒绝输入") || !strings.Contains(fileErr.String(), "这份参考夹具没有这一条轨道的记录") {
				t.Fatalf("%s 拒绝输出不对 stdout=%q stderr=%q", id, fileOut.String(), fileErr.String())
			}
		}
	}

	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	referencePath, err := filepath.Abs(reference)
	if err != nil {
		t.Fatal(err)
	}

	var baselineAOut, baselineAErr bytes.Buffer
	if code := Execute([]string{"reference-eclipse", "--scheme", schemeAPath, "--reference", referencePath}, &baselineAOut, &baselineAErr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineAErr.String())
	}
	var baselineBOut, baselineBErr bytes.Buffer
	if code := Execute([]string{"reference-eclipse", "--scheme", schemeBPath, "--reference", referencePath}, &baselineBOut, &baselineBErr); code != 0 {
		t.Fatalf("方案 B 基线 exit %d\n%s", code, baselineBErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"reference-eclipse", "--preset", "scheme-a", "--reference", referencePath}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 --preset scheme-a exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineAOut.String() {
		t.Fatal("跨目录 --preset scheme-a 输出应与 --scheme 方案 A 基线逐字节一致")
	}
	for _, want := range []string{"simulated", "unverified", "published_eclipse_duration_s: 0.000000"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("跨目录方案 A 缺少 %q", want)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"reference-eclipse", "--preset", "scheme-b", "--reference", referencePath}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 --preset scheme-b exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineBOut.String() {
		t.Fatal("跨目录 --preset scheme-b 输出应与 --scheme 方案 B 基线逐字节一致")
	}
	for _, want := range []string{"simulated", "unverified", "difference_reference_minus_published_s: -9.353332"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("跨目录方案 B 缺少 %q", want)
		}
	}
}

func TestReferenceEclipseCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	reference := "../../configs/reference/orekit-eclipse-umbra.json"
	cases := [][]string{
		{"reference-eclipse", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--reference", reference, "--out", out},
		{"reference-eclipse", "--reference", reference, "--out", out},
		{"reference-eclipse", "--preset", "scheme-unknown", "--reference", reference, "--out", out},
		{"reference-eclipse", "--preset", "a", "--reference", reference, "--out", out},
		{"reference-eclipse", "--preset", "", "--reference", reference, "--out", out},
		{"reference-eclipse", "--preset", "scheme-a", "--out", out},
		{"reference-eclipse", "--preset", "scheme-a", "--reference", reference, "extra", "--out", out},
		{"reference-eclipse", "--scheme", "../../configs/schemes/scheme-a.json", "--reference", reference, "--unknown", "--out", out},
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

	kept := filepath.Join(dir, "kept.txt")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"reference-eclipse", "--preset", "scheme-unknown", "--reference", reference, "--out", kept}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知预设应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("未知预设改写了已有 --out")
	}

	var unknownOut, unknownErr bytes.Buffer
	if code := Execute([]string{"reference-eclipse", "--preset", "scheme-unknown", "--reference", reference}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"reference-eclipse", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("reference-eclipse --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("reference-eclipse --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestLaunchConstraintCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-match.json"}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "injection_consistency: consistent") || !strings.Contains(stdout.String(), "mass_source: assumed") {
		t.Fatalf("一致报告不对\n%s", stdout.String())
	}
	stdout.Reset()
	code = Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-mismatch.json"}, &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), "injection_consistency: inconsistent") || !strings.Contains(stdout.String(), "scheme_altitude_m: 500000.000000") {
		t.Fatalf("不一致报告不对 exit %d\n%s", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-a.json"}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("没有发射约束的方案应被拒绝，stdout=%q stderr=%s", stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	code = Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-a.json", "--out", out}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("拒绝后仍写出了结果 code=%d", code)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"launch-constraint"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺方案路径应退出 2，code=%d stdout=%q", code, stdout.String())
	}
}

func TestLaunchConstraintCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{"launch-constraint", "--scheme", path}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{"launch-constraint", "--preset", id}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s --preset 退出码 %d 应与 --scheme 的 %d 一致", id, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset stdout 应与 --scheme 磁盘文件逐字节一致", id)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s --preset stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", id, fileErr.String(), presetErr.String())
		}
		if fileCode == 0 {
			t.Fatalf("%s 当前没有发射约束，不应成功", id)
		}
		if fileOut.Len() != 0 || !strings.Contains(fileErr.String(), "拒绝输入") || !strings.Contains(fileErr.String(), "方案没有已发表的发射约束") {
			t.Fatalf("%s 拒绝输出不对 stdout=%q stderr=%q", id, fileOut.String(), fileErr.String())
		}
	}

	var matchOut, matchErr bytes.Buffer
	if code := Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-match.json"}, &matchOut, &matchErr); code != 0 {
		t.Fatalf("一致方案 exit %d\n%s", code, matchErr.String())
	}
	for _, want := range []string{"simulated", "unverified", "injection_consistency: consistent", "这不是火箭飞行，也不是运载选型。"} {
		if !strings.Contains(matchOut.String(), want) {
			t.Fatalf("一致方案缺少 %q", want)
		}
	}

	var baselineOut, baselineErr bytes.Buffer
	baselineCode := Execute([]string{"launch-constraint", "--scheme", "../../configs/schemes/scheme-a.json"}, &baselineOut, &baselineErr)
	if baselineCode == 0 {
		t.Fatal("方案 A 没有发射约束，应拒绝")
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"launch-constraint", "--preset", "scheme-a"}, &stdout, &stderr)
	if code != baselineCode {
		t.Fatalf("跨目录 --preset exit %d 应与方案 A 基线 %d 一致\n%s", code, baselineCode, stderr.String())
	}
	if stdout.String() != baselineOut.String() {
		t.Fatal("跨目录 --preset stdout 应与方案 A 基线逐字节一致")
	}
	if stderr.String() != baselineErr.String() {
		t.Fatalf("跨目录 --preset stderr 应与方案 A 基线逐字节一致\nbaseline=%q\ngot=%q", baselineErr.String(), stderr.String())
	}

	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"launch-constraint", "--preset", "scheme-a", "--out", out}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("拒绝后仍写出了结果 code=%d", code)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}
}

func TestLaunchConstraintCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-match.json", "--preset", "scheme-a", "--out", out},
		{"launch-constraint", "--out", out},
		{"launch-constraint", "--preset", "scheme-unknown", "--out", out},
		{"launch-constraint", "--preset", "a", "--out", out},
		{"launch-constraint", "--preset", "", "--out", out},
		{"launch-constraint", "--preset", "scheme-a", "extra", "--out", out},
		{"launch-constraint", "--scheme", "../../configs/schemes/scheme-launch-match.json", "--unknown", "--out", out},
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

	var unknownOut, unknownErr bytes.Buffer
	if code := Execute([]string{"launch-constraint", "--preset", "scheme-unknown"}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code := Execute([]string{"launch-constraint", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("launch-constraint --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("launch-constraint --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestCoverageCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--access", "../../configs/access/imaging-access-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--access", "../../configs/access/imaging-access-b.json",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat coverage\n",
		"same_target: true",
		"revisit_interval_s: missing",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
		"lighting_verdict: target_eclipse",
		"coverage: covered",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("覆盖报告缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "power_margin") {
		t.Fatal("覆盖报告进入了功率账")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"coverage",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--access", "../../configs/access/imaging-access-b.json",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("只有一份访问应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	code = Execute([]string{
		"coverage",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--access", "../../configs/access/imaging-access-b.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--access", "../../configs/access/imaging-access-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("方案与访问不一致时应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}
}

func TestCoverageCLIPresetMatchesSchemeFiles(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	accessA := "../../configs/access/imaging-access-a.json"
	accessB := "../../configs/access/imaging-access-b.json"

	var fileOut, fileErr bytes.Buffer
	fileCode := Execute([]string{
		"coverage",
		"--scheme", schemeA,
		"--access", accessA,
		"--scheme", schemeB,
		"--access", accessB,
	}, &fileOut, &fileErr)
	if fileCode != 0 || fileErr.Len() != 0 {
		t.Fatalf("磁盘覆盖 exit %d\n%s", fileCode, fileErr.String())
	}

	var presetOut, presetErr bytes.Buffer
	presetCode := Execute([]string{
		"coverage",
		"--preset", "scheme-a",
		"--access", accessA,
		"--preset", "scheme-b",
		"--access", accessB,
	}, &presetOut, &presetErr)
	if presetCode != fileCode {
		t.Fatalf("预设覆盖退出码 %d 应与 --scheme 的 %d 一致", presetCode, fileCode)
	}
	if fileOut.String() != presetOut.String() {
		t.Fatal("预设覆盖 stdout 应与 --scheme 磁盘文件逐字节一致")
	}
	if fileErr.String() != presetErr.String() {
		t.Fatalf("预设覆盖 stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", fileErr.String(), presetErr.String())
	}
	text := presetOut.String()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"revisit_interval_s: missing",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设覆盖缺少 %q\n%s", want, text)
		}
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/coverage.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != presetOut.String() {
		t.Fatal("预设覆盖应与已发表夹具逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-coverage.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-a",
		"--access", accessA,
		"--preset", "scheme-b",
		"--access", accessB,
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || string(body) != fileOut.String() {
		t.Fatal("预设 --out 应与 stdout 及磁盘 --scheme 输出逐字节一致")
	}
}

func TestCoverageCLIMixedPresetAndSchemeKeepsOrder(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	accessA := "../../configs/access/imaging-access-a.json"
	accessB := "../../configs/access/imaging-access-b.json"

	var mixedOut, mixedErr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-b",
		"--access", accessB,
		"--scheme", schemeA,
		"--access", accessA,
	}, &mixedOut, &mixedErr)
	if code != 0 {
		t.Fatalf("混排 exit %d\n%s", code, mixedErr.String())
	}

	var fileOut, fileErr bytes.Buffer
	code = Execute([]string{
		"coverage",
		"--scheme", schemeB,
		"--access", accessB,
		"--scheme", schemeA,
		"--access", accessA,
	}, &fileOut, &fileErr)
	if code != 0 {
		t.Fatalf("文件顺序 exit %d\n%s", code, fileErr.String())
	}
	if mixedOut.String() != fileOut.String() {
		t.Fatal("混排 --preset/--scheme 应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
	text := mixedOut.String()
	firstB := strings.Index(text, "scheme_id: scheme-b")
	firstA := strings.Index(text, "scheme_id: scheme-a")
	if firstB < 0 || firstA < 0 || firstB > firstA {
		t.Fatalf("混排覆盖未保持输入顺序\n%s", text)
	}

	var interleavedOut, interleavedErr bytes.Buffer
	code = Execute([]string{
		"coverage",
		"--access", accessB,
		"--preset", "scheme-b",
		"--access", accessA,
		"--scheme", schemeA,
	}, &interleavedOut, &interleavedErr)
	if code != 0 {
		t.Fatalf("交错 --access 混排 exit %d\n%s", code, interleavedErr.String())
	}
	if interleavedOut.String() != fileOut.String() {
		t.Fatal("第 n 个来源仍应配第 n 个 --access，即使 --access 与来源交错出现")
	}
}

func TestCoverageCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	accessAPath, err := filepath.Abs("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	accessBPath, err := filepath.Abs("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}

	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"coverage",
		"--scheme", schemeAPath,
		"--access", accessAPath,
		"--scheme", schemeBPath,
		"--access", accessBPath,
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线覆盖 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-a",
		"--access", accessAPath,
		"--preset", "scheme-b",
		"--access", accessBPath,
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨工作目录预设覆盖 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设覆盖应与 --scheme 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"coverage",
		"--preset", "scheme-6u-dd",
		"--access", accessAPath,
		"--preset", "scheme-b",
		"--access", accessBPath,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入: scheme_id: 与方案 id 不一致") {
		t.Fatalf("跨目录 6U 预设应保持 scheme_id 拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestCoverageCLIKeepsSixUAccessBindingAndDuplicateRejection(t *testing.T) {
	accessA := "../../configs/access/imaging-access-a.json"
	accessB := "../../configs/access/imaging-access-b.json"
	for _, id := range []string{"scheme-6u-dd", "scheme-6u-am"} {
		path := "../../configs/schemes/" + id + ".json"
		for _, access := range []string{accessA, accessB} {
			pairPreset := "scheme-b"
			pairAccess := accessB
			if access == accessB {
				pairPreset = "scheme-a"
				pairAccess = accessA
			}
			var fileOut, fileErr bytes.Buffer
			fileCode := Execute([]string{
				"coverage",
				"--scheme", path,
				"--access", access,
				"--scheme", "../../configs/schemes/" + pairPreset + ".json",
				"--access", pairAccess,
			}, &fileOut, &fileErr)
			var presetOut, presetErr bytes.Buffer
			presetCode := Execute([]string{
				"coverage",
				"--preset", id,
				"--access", access,
				"--preset", pairPreset,
				"--access", pairAccess,
			}, &presetOut, &presetErr)
			if fileCode != presetCode {
				t.Fatalf("%s 配 %s 退出码 %d 应与磁盘 JSON 的 %d 一致", id, access, presetCode, fileCode)
			}
			if fileOut.String() != presetOut.String() {
				t.Fatalf("%s 配 %s stdout 应与磁盘 JSON 逐字节一致", id, access)
			}
			if fileErr.String() != presetErr.String() {
				t.Fatalf("%s 配 %s stderr 应与磁盘 JSON 逐字节一致\nfile=%q\npreset=%q", id, access, fileErr.String(), presetErr.String())
			}
			if fileCode != 1 || fileOut.Len() != 0 || !strings.Contains(fileErr.String(), "拒绝输入: scheme_id: 与方案 id 不一致") {
				t.Fatalf("%s 配 %s 应保持 scheme_id 拒绝，code=%d stdout=%q stderr=%q", id, access, fileCode, fileOut.String(), fileErr.String())
			}
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-a",
		"--access", accessA,
		"--preset", "scheme-a",
		"--access", accessA,
		"--out", out,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "同一份覆盖报告里方案不能重复") {
		t.Fatalf("重复方案应保持既有拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("重复方案拒绝时不应写出 --out")
	}
}

func TestCoverageCLIRejectsPresetFlagErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	accessA := "../../configs/access/imaging-access-a.json"
	accessB := "../../configs/access/imaging-access-b.json"
	cases := [][]string{
		{"coverage", "--preset", "scheme-a", "--access", accessA, "--out", out},
		{"coverage", "--preset", "scheme-unknown", "--access", accessA, "--preset", "scheme-b", "--access", accessB, "--out", out},
		{"coverage", "--preset", "a", "--access", accessA, "--preset", "scheme-b", "--access", accessB, "--out", out},
		{"coverage", "--preset", "", "--access", accessA, "--preset", "scheme-b", "--access", accessB, "--out", out},
		{"coverage", "--preset", "scheme-a", "--preset", "scheme-b", "--out", out},
		{"coverage", "--preset", "scheme-a", "--access", accessA, "--preset", "scheme-b", "--out", out},
		{"coverage", "--preset", "scheme-a", "--access", accessA, "--access", accessB, "--out", out},
		{"coverage", "--scheme", "../../configs/schemes/scheme-a.json", "--access", accessA, "--preset", "scheme-b", "--access", accessB, "extra", "--out", out},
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

	kept := filepath.Join(dir, "kept.txt")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"coverage",
		"--preset", "scheme-unknown",
		"--access", accessA,
		"--preset", "scheme-b",
		"--access", accessB,
		"--out", kept,
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知预设应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("未知预设改写了已有 --out")
	}

	var unknownOut, unknownErr bytes.Buffer
	if code := Execute([]string{
		"coverage",
		"--preset", "scheme-unknown",
		"--access", accessA,
		"--preset", "scheme-b",
		"--access", accessB,
	}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"coverage", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("coverage --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("coverage --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestISLCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat isl\n",
		"role: geometric_isl",
		"epoch: missing",
		"psi_source: assumed",
		"catalog: not_ingested",
		"next_pass: not_predicted",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
		"frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
		"range_m: 8903637.954640",
		"earth_occulted: true",
		"geometric_los: occulted",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("星间视线缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "power_margin") {
		t.Fatal("星间视线进入了功率账")
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/isl.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != text {
		t.Fatal("isl.txt 与 sat isl 原文不一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"isl", "--scheme", "../../configs/schemes/scheme-a.json"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("只有一份方案应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	code = Execute([]string{
		"isl",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/missing-scheme.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("缺文件时应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}
}

func TestISLCLIPresetMatchesSchemeFiles(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"

	var fileOut, fileErr bytes.Buffer
	fileCode := Execute([]string{
		"isl",
		"--scheme", schemeA,
		"--scheme", schemeB,
	}, &fileOut, &fileErr)
	if fileCode != 0 || fileErr.Len() != 0 {
		t.Fatalf("磁盘星间视线 exit %d\n%s", fileCode, fileErr.String())
	}

	var presetOut, presetErr bytes.Buffer
	presetCode := Execute([]string{
		"isl",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
	}, &presetOut, &presetErr)
	if presetCode != fileCode {
		t.Fatalf("预设星间视线退出码 %d 应与 --scheme 的 %d 一致", presetCode, fileCode)
	}
	if fileOut.String() != presetOut.String() {
		t.Fatal("预设星间视线 stdout 应与 --scheme 磁盘文件逐字节一致")
	}
	if fileErr.String() != presetErr.String() {
		t.Fatalf("预设星间视线 stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", fileErr.String(), presetErr.String())
	}
	text := presetOut.String()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"epoch: missing",
		"psi_source: assumed",
		"catalog: not_ingested",
		"next_pass: not_predicted",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
		"range_m: 8903637.954640",
		"geometric_los: occulted",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设星间视线缺少 %q\n%s", want, text)
		}
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/isl.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != presetOut.String() {
		t.Fatal("预设星间视线应与已发表夹具逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-isl.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || string(body) != fileOut.String() {
		t.Fatal("预设 --out 应与 stdout 及磁盘 --scheme 输出逐字节一致")
	}
}

func TestISLCLIMixedPresetAndSchemeKeepsOrder(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	schemeDD := "../../configs/schemes/scheme-6u-dd.json"

	var mixedOut, mixedErr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--preset", "scheme-b",
		"--scheme", schemeA,
	}, &mixedOut, &mixedErr)
	if code != 0 {
		t.Fatalf("混排 exit %d\n%s", code, mixedErr.String())
	}

	var fileOut, fileErr bytes.Buffer
	code = Execute([]string{
		"isl",
		"--scheme", schemeB,
		"--scheme", schemeA,
	}, &fileOut, &fileErr)
	if code != 0 {
		t.Fatalf("文件顺序 exit %d\n%s", code, fileErr.String())
	}
	if mixedOut.String() != fileOut.String() {
		t.Fatal("混排 --preset/--scheme 应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
	text := mixedOut.String()
	firstB := strings.Index(text, "scheme_id: scheme-b")
	firstA := strings.Index(text, "scheme_id: scheme-a")
	if firstB < 0 || firstA < 0 || firstB > firstA {
		t.Fatalf("混排星间视线未保持输入顺序\n%s", text)
	}

	var threeMixedOut, threeMixedErr bytes.Buffer
	code = Execute([]string{
		"isl",
		"--scheme", schemeA,
		"--preset", "scheme-b",
		"--scheme", schemeDD,
	}, &threeMixedOut, &threeMixedErr)
	if code != 0 {
		t.Fatalf("三份混排 exit %d\n%s", code, threeMixedErr.String())
	}
	var threeFileOut, threeFileErr bytes.Buffer
	code = Execute([]string{
		"isl",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--scheme", schemeDD,
	}, &threeFileOut, &threeFileErr)
	if code != 0 {
		t.Fatalf("三份磁盘 exit %d\n%s", code, threeFileErr.String())
	}
	if threeMixedOut.String() != threeFileOut.String() {
		t.Fatal("三份混排应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
}

func TestISLCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}

	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"isl",
		"--scheme", schemeAPath,
		"--scheme", schemeBPath,
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线星间视线 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨工作目录预设星间视线 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设星间视线应与 --scheme 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"isl",
		"--preset", "scheme-6u-dd",
		"--preset", "scheme-6u-am",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 6U 预设星间视线 exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "scheme_id: scheme-6u-dd") || !strings.Contains(stdout.String(), "scheme_id: scheme-6u-am") {
		t.Fatalf("跨目录 6U 预设星间视线缺少方案编号\n%s", stdout.String())
	}
}

func TestISLCLIKeepsSixUDiskMatchAndDuplicateRejection(t *testing.T) {
	pairs := [][2]string{
		{"scheme-a", "scheme-6u-dd"},
		{"scheme-6u-dd", "scheme-6u-am"},
		{"scheme-a", "scheme-6u-am"},
		{"scheme-b", "scheme-6u-dd"},
	}
	for _, pair := range pairs {
		left, right := pair[0], pair[1]
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{
			"isl",
			"--scheme", "../../configs/schemes/" + left + ".json",
			"--scheme", "../../configs/schemes/" + right + ".json",
		}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{
			"isl",
			"--preset", left,
			"--preset", right,
		}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s 配 %s 退出码 %d 应与磁盘 JSON 的 %d 一致", left, right, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s 配 %s stdout 应与磁盘 JSON 逐字节一致", left, right)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s 配 %s stderr 应与磁盘 JSON 逐字节一致\nfile=%q\npreset=%q", left, right, fileErr.String(), presetErr.String())
		}
		if fileCode != 0 || fileErr.Len() != 0 {
			t.Fatalf("%s 配 %s 应成功，code=%d stdout=%q stderr=%q", left, right, fileCode, fileOut.String(), fileErr.String())
		}
		if !strings.Contains(presetOut.String(), "scheme_id: "+left) || !strings.Contains(presetOut.String(), "scheme_id: "+right) {
			t.Fatalf("%s 配 %s 报告缺少方案编号\n%s", left, right, presetOut.String())
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--preset", "scheme-a",
		"--preset", "scheme-a",
		"--out", out,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入: scheme_id: 同一份星间视线报告里方案不能重复") {
		t.Fatalf("重复方案应保持既有拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("重复方案拒绝时不应写出 --out")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"isl",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || stderr.String() != "拒绝输入: scheme_id: 同一份星间视线报告里方案不能重复\n" {
		t.Fatalf("既有 --scheme 重复拒绝应保持原样，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestISLCLIRejectsPresetFlagErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"isl", "--preset", "scheme-a", "--out", out},
		{"isl", "--preset", "scheme-unknown", "--preset", "scheme-b", "--out", out},
		{"isl", "--preset", "a", "--preset", "scheme-b", "--out", out},
		{"isl", "--preset", "", "--preset", "scheme-b", "--out", out},
		{"isl", "--preset", "scheme-a", "--preset", "scheme-b", "--preset", "scheme-6u-dd", "--preset", "scheme-6u-am", "--out", out},
		{"isl", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-b", "extra", "--out", out},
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

	kept := filepath.Join(dir, "kept.txt")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"isl",
		"--preset", "scheme-unknown",
		"--preset", "scheme-b",
		"--out", kept,
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知预设应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("未知预设改写了已有 --out")
	}

	var unknownOut, unknownErr bytes.Buffer
	if code := Execute([]string{
		"isl",
		"--preset", "scheme-unknown",
		"--preset", "scheme-b",
	}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"isl", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("isl --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("isl --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestValidationRecordCLI(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat validation-record\n",
		"role: validation_inventory",
		"sat_req_007: not_satisfied",
		"stage_f_exit: not_met",
		"accuracy_gate: pending_owner_and_domain_review",
		"literature_role: input",
		"calibration_set: none",
		"independent_validation_set: none",
		"reference_measurement: missing",
		"error: missing",
		"uncertainty: missing",
		"authorized_factors: unchanged",
		"energy_ledger: not_rewritten",
		"orbit_inputs: not_rewritten",
		"frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
		"array_temperature_envelope_low_k\tK\tmissing\tsimulated\tunverified\tmissing\tmissing\tmissing\tmissing\tmissing",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("验证清单缺少 %q", want)
		}
	}
	if strings.Contains(text, "measured") || strings.Contains(text, "2053.227009") || strings.Contains(text, "sat_req_007: satisfied") {
		t.Fatal("验证清单写成了测量、地影参考或已满足")
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/validation-record.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != text {
		t.Fatal("validation-record.txt 与 sat validation-record 原文不一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validation-record"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("没有方案应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	out := filepath.Join(t.TempDir(), "should-not-exist.txt")
	code = Execute([]string{
		"validation-record",
		"--scheme", "../../configs/schemes/missing-scheme.json",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("缺文件时应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后留下了输出文件")
	}
}

func TestValidationRecordCLIPresetMatchesSchemeFiles(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"

	var fileOut, fileErr bytes.Buffer
	fileCode := Execute([]string{
		"validation-record",
		"--scheme", schemeA,
		"--scheme", schemeB,
	}, &fileOut, &fileErr)
	if fileCode != 0 || fileErr.Len() != 0 {
		t.Fatalf("磁盘验证台账 exit %d\n%s", fileCode, fileErr.String())
	}

	var presetOut, presetErr bytes.Buffer
	presetCode := Execute([]string{
		"validation-record",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
	}, &presetOut, &presetErr)
	if presetCode != fileCode {
		t.Fatalf("预设验证台账退出码 %d 应与 --scheme 的 %d 一致", presetCode, fileCode)
	}
	if fileOut.String() != presetOut.String() {
		t.Fatal("预设验证台账 stdout 应与 --scheme 磁盘文件逐字节一致")
	}
	if fileErr.String() != presetErr.String() {
		t.Fatalf("预设验证台账 stderr 应与 --scheme 逐字节一致\nfile=%q\npreset=%q", fileErr.String(), presetErr.String())
	}
	text := presetOut.String()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"sat_req_007: not_satisfied",
		"stage_f_exit: not_met",
		"reference_measurement: missing",
		"error: missing",
		"uncertainty: missing",
		"scheme_id: scheme-a",
		"scheme_id: scheme-b",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设验证台账缺少 %q\n%s", want, text)
		}
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/validation-record.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != presetOut.String() {
		t.Fatal("预设验证台账应与已发表夹具逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-validation-record.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || string(body) != fileOut.String() {
		t.Fatal("预设 --out 应与 stdout 及磁盘 --scheme 输出逐字节一致")
	}
}

func TestValidationRecordCLIMixedPresetAndSchemeKeepsOrder(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	schemeDD := "../../configs/schemes/scheme-6u-dd.json"

	var mixedOut, mixedErr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-b",
		"--scheme", schemeA,
	}, &mixedOut, &mixedErr)
	if code != 0 {
		t.Fatalf("混排 exit %d\n%s", code, mixedErr.String())
	}

	var fileOut, fileErr bytes.Buffer
	code = Execute([]string{
		"validation-record",
		"--scheme", schemeB,
		"--scheme", schemeA,
	}, &fileOut, &fileErr)
	if code != 0 {
		t.Fatalf("文件顺序 exit %d\n%s", code, fileErr.String())
	}
	if mixedOut.String() != fileOut.String() {
		t.Fatal("混排 --preset/--scheme 应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
	text := mixedOut.String()
	firstB := strings.Index(text, "scheme_id: scheme-b")
	firstA := strings.Index(text, "scheme_id: scheme-a")
	if firstB < 0 || firstA < 0 || firstB > firstA {
		t.Fatalf("混排验证台账未保持输入顺序\n%s", text)
	}

	var threeMixedOut, threeMixedErr bytes.Buffer
	code = Execute([]string{
		"validation-record",
		"--scheme", schemeA,
		"--preset", "scheme-b",
		"--scheme", schemeDD,
	}, &threeMixedOut, &threeMixedErr)
	if code != 0 {
		t.Fatalf("三份混排 exit %d\n%s", code, threeMixedErr.String())
	}
	var threeFileOut, threeFileErr bytes.Buffer
	code = Execute([]string{
		"validation-record",
		"--scheme", schemeA,
		"--scheme", schemeB,
		"--scheme", schemeDD,
	}, &threeFileOut, &threeFileErr)
	if code != 0 {
		t.Fatalf("三份磁盘 exit %d\n%s", code, threeFileErr.String())
	}
	if threeMixedOut.String() != threeFileOut.String() {
		t.Fatal("三份混排应按命令行先后顺序与对应 --scheme 输出逐字节一致")
	}
}

func TestValidationRecordCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}

	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"validation-record",
		"--scheme", schemeAPath,
		"--scheme", schemeBPath,
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线验证台账 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-a",
		"--preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨工作目录预设验证台账 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设验证台账应与 --scheme 基线逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"validation-record",
		"--preset", "scheme-6u-dd",
		"--preset", "scheme-6u-am",
	}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("跨目录 6U 预设验证台账 exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "scheme_id: scheme-6u-dd") || !strings.Contains(stdout.String(), "scheme_id: scheme-6u-am") {
		t.Fatalf("跨目录 6U 预设验证台账缺少方案编号\n%s", stdout.String())
	}
}

func TestValidationRecordCLIKeepsSixUDiskMatchAndDuplicateRejection(t *testing.T) {
	cases := [][]string{
		{"scheme-6u-dd"},
		{"scheme-6u-am"},
		{"scheme-a", "scheme-6u-dd"},
		{"scheme-6u-dd", "scheme-6u-am"},
		{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"},
	}
	for _, ids := range cases {
		fileArgs := []string{"validation-record"}
		presetArgs := []string{"validation-record"}
		for _, id := range ids {
			fileArgs = append(fileArgs, "--scheme", "../../configs/schemes/"+id+".json")
			presetArgs = append(presetArgs, "--preset", id)
		}
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute(fileArgs, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute(presetArgs, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%v 退出码 %d 应与磁盘 JSON 的 %d 一致", ids, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%v stdout 应与磁盘 JSON 逐字节一致", ids)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%v stderr 应与磁盘 JSON 逐字节一致\nfile=%q\npreset=%q", ids, fileErr.String(), presetErr.String())
		}
		if fileCode != 0 || fileErr.Len() != 0 {
			t.Fatalf("%v 应成功，code=%d stdout=%q stderr=%q", ids, fileCode, fileOut.String(), fileErr.String())
		}
		for _, id := range ids {
			if !strings.Contains(presetOut.String(), "scheme_id: "+id) {
				t.Fatalf("%v 台账缺少方案编号 %s\n%s", ids, id, presetOut.String())
			}
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-a",
		"--preset", "scheme-a",
		"--out", out,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "拒绝输入: scheme_id: 同一份验证清单里方案不能重复") {
		t.Fatalf("重复方案应保持既有拒绝，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("重复方案拒绝时不应写出 --out")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"validation-record",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || stderr.String() != "拒绝输入: scheme_id: 同一份验证清单里方案不能重复\n" {
		t.Fatalf("既有 --scheme 重复拒绝应保持原样，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestValidationRecordCLIRejectsPresetFlagErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"validation-record", "--out", out},
		{"validation-record", "--preset", "scheme-unknown", "--out", out},
		{"validation-record", "--preset", "a", "--out", out},
		{"validation-record", "--preset", "", "--out", out},
		{"validation-record", "--preset", "scheme-a", "extra", "--out", out},
		{"validation-record", "--scheme", "../../configs/schemes/scheme-a.json", "extra", "--out", out},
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

	kept := filepath.Join(dir, "kept.txt")
	if err := os.WriteFile(kept, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"validation-record",
		"--preset", "scheme-unknown",
		"--out", kept,
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知预设应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	body, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "kept" {
		t.Fatal("未知预设改写了已有 --out")
	}

	var unknownOut, unknownErr bytes.Buffer
	if code := Execute([]string{
		"validation-record",
		"--preset", "scheme-unknown",
	}, &unknownOut, &unknownErr); code != 2 {
		t.Fatalf("未知预设应退出 2，code=%d", code)
	}
	for _, want := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if !strings.Contains(unknownErr.String(), want) {
			t.Fatalf("未知预设错误应列出 %s\n%s", want, unknownErr.String())
		}
	}

	var extraOut, extraErr bytes.Buffer
	code = Execute([]string{
		"validation-record",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"extra",
	}, &extraOut, &extraErr)
	if code != 2 || extraOut.Len() != 0 || extraErr.String() != "拒绝输入: validation-record 不接受多余参数\n" {
		t.Fatalf("既有多余参数拒绝应保持原样，code=%d stdout=%q stderr=%q", code, extraOut.String(), extraErr.String())
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"validation-record", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("validation-record --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("validation-record --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestDoctorCLIMarkdownJSONAndOut(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../.."}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("markdown stderr = %s", stderr.String())
	}
	md := stdout.String()
	for _, want := range []string{
		"# 仓库自检",
		"`go_runtime`",
		"`preset_schemes`",
		"`authorized_factors`",
		"`workbench_fixtures`",
		"`fixture_bytes`",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", "../..", "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	js := stdout.String()
	for _, want := range []string{
		`"ok": true`,
		`"passed": 5`,
		`"failed": 0`,
		`"total": 5`,
		`"go_version":`,
		`"platform":`,
		`"id": "go_runtime"`,
		`"sat_req_007": "not_satisfied"`,
		`"stage_f": "not_met"`,
		`"output_marking": "simulated"`,
		`"scientific_status": "unverified"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("JSON 缺少 %q\n%s", want, js)
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "doctor.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", "../..", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--out 与 stdout 不是同一份报告")
	}
}

func TestDoctorCLIRootFailurePrintsReportAndNonZero(t *testing.T) {
	root := t.TempDir()
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", root}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("空目录自检应返回非 0")
	}
	if stdout.Len() == 0 {
		t.Fatal("检查失败时仍应打印完整报告")
	}
	text := stdout.String()
	if !strings.Contains(text, "# 仓库自检") || !strings.Contains(text, "SAT-REQ-007: not_satisfied") {
		t.Fatalf("失败报告不完整\n%s", text)
	}
	if !strings.Contains(text, "失败") {
		t.Fatalf("失败报告应标明失败项\n%s", text)
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", root, "--format", "json"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("空目录 JSON 自检应返回非 0")
	}
	if !strings.Contains(stdout.String(), `"ok": false`) {
		t.Fatalf("失败 JSON 应写 ok=false\n%s", stdout.String())
	}
}

func TestDoctorCLIWithoutDistMatchesLegacyBytes(t *testing.T) {
	var mdOut, mdErr bytes.Buffer
	if code := Execute([]string{"doctor", "--root", "../.."}, &mdOut, &mdErr); code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, mdErr.String())
	}
	if strings.Contains(mdOut.String(), "`dist_") {
		t.Fatal("不传 --dist 时 Markdown 不应出现演示包检查项")
	}
	if strings.Contains(mdOut.String(), "`pack_") {
		t.Fatal("不传 --pack 时 Markdown 不应出现资料包检查项")
	}
	if !strings.Contains(mdOut.String(), "- 合计: 5") {
		t.Fatalf("不传 --dist 时应保持 5 项检查\n%s", mdOut.String())
	}

	var jsOut, jsErr bytes.Buffer
	if code := Execute([]string{"doctor", "--root", "../..", "--format", "json"}, &jsOut, &jsErr); code != 0 {
		t.Fatalf("json exit %d\n%s", code, jsErr.String())
	}
	if strings.Contains(jsOut.String(), `"id": "dist_`) {
		t.Fatal("不传 --dist 时 JSON 不应出现演示包检查项")
	}
	if strings.Contains(jsOut.String(), `"id": "pack_`) {
		t.Fatal("不传 --pack 时 JSON 不应出现资料包检查项")
	}
	if !strings.Contains(jsOut.String(), `"total": 5`) {
		t.Fatalf("不传 --dist 时 JSON 应保持 total=5\n%s", jsOut.String())
	}
}

func TestDoctorCLILegalDistPasses(t *testing.T) {
	dist := writeLegalCLIDist(t)
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../..", "--dist", dist}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法 dist exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"`dist_index_html`",
		"`dist_assets`",
		"`dist_budget`",
		"`dist_fixtures`",
		"- 合计: 9",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("合法 dist 报告缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", "../..", "--dist", dist, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法 dist json exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), `"ok": true`) || !strings.Contains(stdout.String(), `"total": 9`) {
		t.Fatalf("合法 dist JSON 未通过\n%s", stdout.String())
	}
}

func TestDoctorCLIDistFailuresPrintReportAndNonZero(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, dist string)
		needle string
	}{
		{
			name: "missing-index",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				if err := os.Remove(filepath.Join(dist, "index.html")); err != nil {
					t.Fatal(err)
				}
			},
			needle: "index.html",
		},
		{
			name: "sourcemap",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.js.map"), []byte("{}"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			needle: ".map",
		},
		{
			name: "absolute-assets",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				html := "<!doctype html><html><head><script src=\"/assets/index-test.js\"></script></head></html>\n"
				if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(html), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			needle: "/assets/",
		},
		{
			name: "over-budget",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.js"), make([]byte, 200*1024+1), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			needle: "超过预算",
		},
		{
			name: "tampered-fixture",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				path := filepath.Join(dist, "fixtures", "compare.txt")
				body, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, append(body, '\n'), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			needle: "compare.txt",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dist := writeLegalCLIDist(t)
			tc.mutate(t, dist)
			var stdout, stderr bytes.Buffer
			code := Execute([]string{"doctor", "--root", "../..", "--dist", dist}, &stdout, &stderr)
			if code == 0 {
				t.Fatalf("%s 应返回非 0\n%s", tc.name, stdout.String())
			}
			if stdout.Len() == 0 {
				t.Fatal("检查失败时仍应打印完整报告")
			}
			text := stdout.String()
			if !strings.Contains(text, "# 仓库自检") || !strings.Contains(text, "SAT-REQ-007: not_satisfied") {
				t.Fatalf("失败报告不完整\n%s", text)
			}
			if !strings.Contains(text, "失败") || !strings.Contains(text, tc.needle) {
				t.Fatalf("失败报告应标明失败项 %q\n%s", tc.needle, text)
			}
		})
	}
}

func writeLegalCLIDist(t *testing.T) string {
	t.Helper()
	root := "../.."
	dist := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dist, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dist, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	html := "<!doctype html><html><head><script type=\"module\" src=\"./assets/index-test.js\"></script><link rel=\"stylesheet\" href=\"./assets/index-test.css\"></head><body></body></html>\n"
	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.js"), []byte("console.log('entry');\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.css"), []byte("body{margin:0}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "three-vendor-test.js"), []byte("export const vendor = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(root, "workbench/public/fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "README.md" {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, "workbench/public/fixtures", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dist, "fixtures", entry.Name()), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dist
}

func TestDoctorCLIWithoutPackMatchesLegacyBytes(t *testing.T) {
	var mdOut, mdErr bytes.Buffer
	if code := Execute([]string{"doctor", "--root", "../.."}, &mdOut, &mdErr); code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, mdErr.String())
	}
	if strings.Contains(mdOut.String(), "`pack_") {
		t.Fatal("不传 --pack 时 Markdown 不应出现资料包检查项")
	}
	if !strings.Contains(mdOut.String(), "- 合计: 5") {
		t.Fatalf("不传 --pack 时应保持 5 项检查\n%s", mdOut.String())
	}

	var jsOut, jsErr bytes.Buffer
	if code := Execute([]string{"doctor", "--root", "../..", "--format", "json"}, &jsOut, &jsErr); code != 0 {
		t.Fatalf("json exit %d\n%s", code, jsErr.String())
	}
	if strings.Contains(jsOut.String(), `"id": "pack_`) {
		t.Fatal("不传 --pack 时 JSON 不应出现资料包检查项")
	}
	if !strings.Contains(jsOut.String(), `"total": 5`) {
		t.Fatalf("不传 --pack 时 JSON 应保持 total=5\n%s", jsOut.String())
	}
}

func TestDoctorCLILegalDefaultPackPasses(t *testing.T) {
	pack := writeLegalCLIPack(t, false)
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法默认资料包 exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"`pack_manifest`",
		"`pack_integrity`",
		"`pack_honesty`",
		"- 合计: 8",
		"13",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("合法默认资料包报告缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", "../..", "--pack", pack, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法默认资料包 json exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), `"ok": true`) || !strings.Contains(stdout.String(), `"total": 8`) {
		t.Fatalf("合法默认资料包 JSON 未通过\n%s", stdout.String())
	}
}

func TestDoctorCLILegalExtendedPackPasses(t *testing.T) {
	pack := writeLegalCLIPack(t, true)
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法扩展资料包 exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"`pack_manifest`",
		"`pack_integrity`",
		"`pack_honesty`",
		"- 合计: 8",
		"20",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("合法扩展资料包报告缺少 %q\n%s", want, text)
		}
	}
}

func TestDoctorCLIDistAndPackPasses(t *testing.T) {
	dist := writeLegalCLIDist(t)
	pack := writeLegalCLIPack(t, false)
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../..", "--dist", dist, "--pack", pack}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("dist+pack exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"`dist_index_html`",
		"`pack_manifest`",
		"`pack_integrity`",
		"`pack_honesty`",
		"- 合计: 12",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("dist+pack 报告缺少 %q\n%s", want, text)
		}
	}
}

func TestDoctorCLIPackFailuresPrintReportAndNonZero(t *testing.T) {
	t.Run("missing-dir", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing-pack")
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"doctor", "--root", "../..", "--pack", missing}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("缺失目录应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
		if stdout.Len() == 0 {
			t.Fatal("检查失败时仍应打印完整报告")
		}
		text := stdout.String()
		if !strings.Contains(text, "# 仓库自检") || !strings.Contains(text, "SAT-REQ-007: not_satisfied") {
			t.Fatalf("失败报告不完整\n%s", text)
		}
		if !strings.Contains(text, "失败") || !strings.Contains(text, "`pack_manifest`") {
			t.Fatalf("失败报告应标明 pack_manifest\n%s", text)
		}
	})

	t.Run("malformed-manifest", func(t *testing.T) {
		pack := writeLegalCLIPack(t, false)
		if err := os.WriteFile(filepath.Join(pack, "manifest.json"), []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("畸形清单应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "`pack_manifest`") || !strings.Contains(stdout.String(), "失败") {
			t.Fatalf("畸形清单报告应标明失败\n%s", stdout.String())
		}
	})

	t.Run("tampered-bytes", func(t *testing.T) {
		pack := writeLegalCLIPack(t, false)
		if err := os.WriteFile(filepath.Join(pack, "compare.md"), []byte("tampered compare markdown\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("篡改产物应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "compare.md") || !strings.Contains(stdout.String(), "`pack_integrity`") {
			t.Fatalf("篡改报告应点名 compare.md\n%s", stdout.String())
		}
	})

	t.Run("honesty-tamper", func(t *testing.T) {
		pack := writeLegalCLIPack(t, false)
		path := filepath.Join(pack, "compare.json")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tampered := strings.Replace(string(raw), `"scientific_status": "unverified"`, `"scientific_status": "verified"`, 1)
		if tampered == string(raw) {
			t.Fatal("未能改写 compare.json 的科学状态")
		}
		if err := os.WriteFile(path, []byte(tampered), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("诚实边界被改写后应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "`pack_honesty`") && !strings.Contains(stdout.String(), "`pack_integrity`") {
			t.Fatalf("诚实边界失败报告应标明资料包检查项\n%s", stdout.String())
		}
	})
}

func writeLegalCLIPack(t *testing.T, extended bool) string {
	t.Helper()
	outDir := filepath.Join(t.TempDir(), "pack")
	if !extended {
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"trade-pack",
			"--spec", "../../configs/packs/default-sso-trade-pack.json",
			"--out-dir", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
		}
		return outDir
	}

	specPath := filepath.Join(t.TempDir(), "extended-pack.json")
	spec := `{
  "title": "扩展权衡资料包",
  "compare": {
    "a": "configs/schemes/scheme-a.json",
    "b": "configs/schemes/scheme-b.json"
  },
  "batch_compare": [
    "configs/schemes/scheme-a.json",
    "configs/schemes/scheme-b.json",
    "configs/schemes/scheme-6u-dd.json",
    "configs/schemes/scheme-6u-am.json"
  ],
  "sweeps": [
    {
      "id": "altitude",
      "scheme": "configs/schemes/scheme-a.json",
      "param": "altitude_m",
      "from": 450000,
      "to": 650000,
      "step": 25000
    },
    {
      "id": "ltan",
      "scheme": "configs/schemes/scheme-a.json",
      "param": "ltan_hours",
      "from": 6,
      "to": 12,
      "step": 1
    }
  ],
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
  ],
  "scheme_summaries": [
    {
      "id": "scheme-a",
      "scheme": "configs/schemes/scheme-a.json"
    }
  ],
  "scheme_diffs": [
    {
      "id": "a-vs-b",
      "base": "configs/schemes/scheme-a.json",
      "head": "configs/schemes/scheme-b.json"
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"trade-pack",
		"--spec", specPath,
		"--root", "../..",
		"--out-dir", outDir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("extended trade-pack exit %d\n%s", code, stderr.String())
	}
	return outDir
}

func TestDoctorCLIRejectsBadFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--format", "csv"}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "md 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", ""}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("空 --root 应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("空 --root 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--dist", ""}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("空 --dist 应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "--dist") {
		t.Fatalf("空 --dist 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--pack", ""}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("空 --pack 应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "--pack") {
		t.Fatalf("空 --pack 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"help"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("help exit %d", code)
	}
	if !strings.HasPrefix(stdout.String(), "用法:") {
		t.Fatalf("帮助文本应以 用法: 开头\n%s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "sat doctor") {
		t.Fatal("帮助文本缺少 sat doctor")
	}
	if !strings.Contains(stdout.String(), "--pack") {
		t.Fatal("帮助文本缺少 --pack")
	}
	if !strings.Contains(stdout.String(), "sat trade-pack") {
		t.Fatal("帮助文本缺少 sat trade-pack")
	}
	if !strings.Contains(stdout.String(), "sat diff-pack") {
		t.Fatal("帮助文本缺少 sat diff-pack")
	}
	if !strings.Contains(stdout.String(), "sat verify-pack") {
		t.Fatal("帮助文本缺少 sat verify-pack")
	}
	if !strings.Contains(stdout.String(), "sat verify-pack --dir 资料包目录 [--format text|json] [--out 报告]") {
		t.Fatal("帮助文本缺少 sat verify-pack --out")
	}
	if !strings.Contains(stdout.String(), "sat show-pack") {
		t.Fatal("帮助文本缺少 sat show-pack")
	}
	if !strings.Contains(stdout.String(), "sat validate") {
		t.Fatal("帮助文本缺少 sat validate")
	}
	if !strings.Contains(stdout.String(), "sat init-scheme") {
		t.Fatal("帮助文本缺少 sat init-scheme")
	}
	if !strings.Contains(stdout.String(), "sat init-pack") {
		t.Fatal("帮助文本缺少 sat init-pack")
	}
	if !strings.Contains(stdout.String(), "sat list-presets") {
		t.Fatal("帮助文本缺少 sat list-presets")
	}
	if !strings.Contains(stdout.String(), "sat list-packs") {
		t.Fatal("帮助文本缺少 sat list-packs")
	}
}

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

func TestCLIExitCodeAndStreamContract(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	packSpec := "../../configs/packs/default-sso-trade-pack.json"

	type contractCase struct {
		name     string
		args     []string
		wantCode int
		help     bool
		outPath  string
		outDir   string
	}

	dir := t.TempDir()
	outFile := func(name string) string {
		return filepath.Join(dir, name)
	}

	cases := []contractCase{
		{name: "unknown-subcommand", args: []string{"not-a-command"}, wantCode: 2},
		{name: "top-level-help", args: []string{"help"}, wantCode: 0, help: true},
		{name: "top-level-dash-help", args: []string{"--help"}, wantCode: 0, help: true},
		{name: "empty-args", args: []string{}, wantCode: 2},

		{name: "run-help", args: []string{"run", "--help"}, wantCode: 0, help: true},
		{name: "run-unknown-flag", args: []string{"run", "--unknown"}, wantCode: 2},
		{name: "run-missing", args: []string{"run"}, wantCode: 2},
		{name: "run-both", args: []string{"run", "--scheme", schemeA, "--preset", "scheme-a", "--out", outFile("run-both.txt")}, wantCode: 2, outPath: outFile("run-both.txt")},
		{name: "run-unknown-preset", args: []string{"run", "--preset", "scheme-unknown", "--out", outFile("run-unknown-preset.txt")}, wantCode: 2, outPath: outFile("run-unknown-preset.txt")},
		{name: "run-extra", args: []string{"run", "--scheme", schemeA, "extra", "--out", outFile("run-extra.txt")}, wantCode: 2, outPath: outFile("run-extra.txt")},

		{name: "compare-help", args: []string{"compare", "-h"}, wantCode: 0, help: true},
		{name: "compare-unknown-flag", args: []string{"compare", "--bogus"}, wantCode: 2},
		{name: "compare-missing", args: []string{"compare"}, wantCode: 2},
		{name: "compare-extra", args: []string{"compare", "--a", schemeA, "--b", schemeB, "extra", "--out", outFile("compare-extra.txt")}, wantCode: 2, outPath: outFile("compare-extra.txt")},

		{name: "compare-report-help", args: []string{"compare-report", "--help"}, wantCode: 0, help: true},
		{name: "compare-report-unknown-flag", args: []string{"compare-report", "--nope"}, wantCode: 2},
		{name: "compare-report-missing", args: []string{"compare-report"}, wantCode: 2},
		{name: "compare-report-extra", args: []string{"compare-report", "--a", schemeA, "--b", schemeB, "extra", "--out", outFile("compare-report-extra.md")}, wantCode: 2, outPath: outFile("compare-report-extra.md")},
		{name: "compare-report-bad-format", args: []string{"compare-report", "--a", schemeA, "--b", schemeB, "--format", "xml", "--out", outFile("compare-report-format.md")}, wantCode: 2, outPath: outFile("compare-report-format.md")},

		{name: "batch-compare-help", args: []string{"batch-compare", "--help"}, wantCode: 0, help: true},
		{name: "batch-compare-unknown-flag", args: []string{"batch-compare", "--nope"}, wantCode: 2},
		{name: "batch-compare-missing", args: []string{"batch-compare"}, wantCode: 2},
		{name: "batch-compare-extra", args: []string{"batch-compare", "--scheme", schemeA, "--scheme", schemeB, "extra", "--out", outFile("batch-extra.md")}, wantCode: 2, outPath: outFile("batch-extra.md")},
		{name: "batch-compare-bad-format", args: []string{"batch-compare", "--scheme", schemeA, "--scheme", schemeB, "--format", "xml", "--out", outFile("batch-format.md")}, wantCode: 2, outPath: outFile("batch-format.md")},

		{name: "sweep-help", args: []string{"sweep", "--help"}, wantCode: 0, help: true},
		{name: "sweep-unknown-flag", args: []string{"sweep", "--nope"}, wantCode: 2},
		{name: "sweep-missing", args: []string{"sweep"}, wantCode: 2},
		{name: "sweep-extra", args: []string{"sweep", "--scheme", schemeA, "--param", "ltan_hours", "--from", "6", "--to", "7.5", "--step", "1.5", "extra", "--out", outFile("sweep-extra.md")}, wantCode: 2, outPath: outFile("sweep-extra.md")},
		{name: "sweep-bad-format", args: []string{"sweep", "--scheme", schemeA, "--param", "ltan_hours", "--from", "6", "--to", "7.5", "--step", "1.5", "--format", "xml", "--out", outFile("sweep-format.md")}, wantCode: 2, outPath: outFile("sweep-format.md")},

		{name: "trade-pack-help", args: []string{"trade-pack", "--help"}, wantCode: 0, help: true},
		{name: "trade-pack-unknown-flag", args: []string{"trade-pack", "--nope"}, wantCode: 2},
		{name: "trade-pack-missing", args: []string{"trade-pack"}, wantCode: 2},
		{name: "trade-pack-extra", args: []string{"trade-pack", "--spec", packSpec, "--out-dir", filepath.Join(dir, "trade-extra"), "extra"}, wantCode: 2, outDir: filepath.Join(dir, "trade-extra")},

		{name: "diff-pack-help", args: []string{"diff-pack", "--help"}, wantCode: 0, help: true},
		{name: "diff-pack-unknown-flag", args: []string{"diff-pack", "--nope"}, wantCode: 2},
		{name: "diff-pack-missing", args: []string{"diff-pack"}, wantCode: 2},
		{name: "diff-pack-extra", args: []string{"diff-pack", "--base", dir, "--head", dir, "extra", "--out", outFile("diff-extra.md")}, wantCode: 2, outPath: outFile("diff-extra.md")},
		{name: "diff-pack-bad-format", args: []string{"diff-pack", "--base", dir, "--head", dir, "--format", "xml", "--out", outFile("diff-format.md")}, wantCode: 2, outPath: outFile("diff-format.md")},

		{name: "verify-pack-help", args: []string{"verify-pack", "--help"}, wantCode: 0, help: true},
		{name: "verify-pack-unknown-flag", args: []string{"verify-pack", "--nope"}, wantCode: 2},
		{name: "verify-pack-missing", args: []string{"verify-pack"}, wantCode: 2},
		{name: "verify-pack-extra", args: []string{"verify-pack", "--dir", dir, "extra", "--out", outFile("verify-extra.txt")}, wantCode: 2, outPath: outFile("verify-extra.txt")},
		{name: "verify-pack-bad-format", args: []string{"verify-pack", "--dir", dir, "--format", "xml", "--out", outFile("verify-format.txt")}, wantCode: 2, outPath: outFile("verify-format.txt")},
		{name: "verify-pack-out-inside", args: []string{"verify-pack", "--dir", dir, "--out", filepath.Join(dir, "verify-inside.txt")}, wantCode: 2, outPath: filepath.Join(dir, "verify-inside.txt")},

		{name: "show-pack-help", args: []string{"show-pack", "--help"}, wantCode: 0, help: true},
		{name: "show-pack-unknown-flag", args: []string{"show-pack", "--nope"}, wantCode: 2},
		{name: "show-pack-missing", args: []string{"show-pack"}, wantCode: 2},
		{name: "show-pack-extra", args: []string{"show-pack", "--dir", dir, "extra", "--out", outFile("show-pack-extra.txt")}, wantCode: 2, outPath: outFile("show-pack-extra.txt")},
		{name: "show-pack-bad-format", args: []string{"show-pack", "--dir", dir, "--format", "xml", "--out", outFile("show-pack-format.txt")}, wantCode: 2, outPath: outFile("show-pack-format.txt")},

		{name: "validate-help", args: []string{"validate", "--help"}, wantCode: 0, help: true},
		{name: "validate-unknown-flag", args: []string{"validate", "--nope"}, wantCode: 2},
		{name: "validate-missing", args: []string{"validate"}, wantCode: 2},
		{name: "validate-extra", args: []string{"validate", "--scheme", schemeA, "extra"}, wantCode: 2},
		{name: "validate-bad-format", args: []string{"validate", "--scheme", schemeA, "--format", "xml"}, wantCode: 2},
		{name: "validate-missing-file", args: []string{"validate", "--scheme", filepath.Join(dir, "missing-scheme.json")}, wantCode: 2},
		{name: "validate-both-scheme-preset", args: []string{"validate", "--scheme", schemeA, "--preset", "scheme-a", "--out", outFile("validate-both.txt")}, wantCode: 2, outPath: outFile("validate-both.txt")},
		{name: "validate-unknown-preset", args: []string{"validate", "--preset", "scheme-unknown", "--out", outFile("validate-unknown.txt")}, wantCode: 2, outPath: outFile("validate-unknown.txt")},
		{name: "validate-preset-bad-format", args: []string{"validate", "--preset", "scheme-a", "--format", "xml", "--out", outFile("validate-preset-format.txt")}, wantCode: 2, outPath: outFile("validate-preset-format.txt")},
		{name: "validate-preset-extra", args: []string{"validate", "--preset", "scheme-a", "extra", "--out", outFile("validate-preset-extra.txt")}, wantCode: 2, outPath: outFile("validate-preset-extra.txt")},

		{name: "init-scheme-help", args: []string{"init-scheme", "--help"}, wantCode: 0, help: true},
		{name: "init-scheme-unknown-flag", args: []string{"init-scheme", "--nope"}, wantCode: 2},
		{name: "init-scheme-missing", args: []string{"init-scheme"}, wantCode: 2},
		{name: "init-scheme-extra", args: []string{"init-scheme", "--out", outFile("init-extra.json"), "extra"}, wantCode: 2, outPath: outFile("init-extra.json")},
		{name: "init-scheme-unknown-from", args: []string{"init-scheme", "--out", outFile("init-unknown.json"), "--from", "scheme-unknown"}, wantCode: 2, outPath: outFile("init-unknown.json")},

		{name: "init-pack-help", args: []string{"init-pack", "--help"}, wantCode: 0, help: true},
		{name: "init-pack-unknown-flag", args: []string{"init-pack", "--nope"}, wantCode: 2},
		{name: "init-pack-missing", args: []string{"init-pack"}, wantCode: 2},
		{name: "init-pack-extra", args: []string{"init-pack", "--out", outFile("init-pack-extra.json"), "extra"}, wantCode: 2, outPath: outFile("init-pack-extra.json")},
		{name: "init-pack-unknown-from", args: []string{"init-pack", "--out", outFile("init-pack-unknown.json"), "--from", "scheme-a"}, wantCode: 2, outPath: outFile("init-pack-unknown.json")},

		{name: "list-presets-help", args: []string{"list-presets", "--help"}, wantCode: 0, help: true},
		{name: "list-presets-unknown-flag", args: []string{"list-presets", "--nope"}, wantCode: 2},
		{name: "list-presets-extra", args: []string{"list-presets", "extra", "--out", outFile("list-presets-extra.txt")}, wantCode: 2, outPath: outFile("list-presets-extra.txt")},
		{name: "list-presets-bad-format", args: []string{"list-presets", "--format", "xml", "--out", outFile("list-presets-format.txt")}, wantCode: 2, outPath: outFile("list-presets-format.txt")},

		{name: "list-packs-help", args: []string{"list-packs", "--help"}, wantCode: 0, help: true},
		{name: "list-packs-unknown-flag", args: []string{"list-packs", "--nope"}, wantCode: 2},
		{name: "list-packs-extra", args: []string{"list-packs", "extra", "--out", outFile("list-packs-extra.txt")}, wantCode: 2, outPath: outFile("list-packs-extra.txt")},
		{name: "list-packs-bad-format", args: []string{"list-packs", "--format", "xml", "--out", outFile("list-packs-format.txt")}, wantCode: 2, outPath: outFile("list-packs-format.txt")},
		{name: "list-packs-out-dir", args: []string{"list-packs", "--out", dir}, wantCode: 2},

		{name: "doctor-help", args: []string{"doctor", "--help"}, wantCode: 0, help: true},
		{name: "doctor-unknown-flag", args: []string{"doctor", "--nope"}, wantCode: 2},
		{name: "doctor-extra", args: []string{"doctor", "extra", "--out", outFile("doctor-extra.md")}, wantCode: 2, outPath: outFile("doctor-extra.md")},
		{name: "doctor-bad-format", args: []string{"doctor", "--format", "xml", "--out", outFile("doctor-format.md")}, wantCode: 2, outPath: outFile("doctor-format.md")},

		{name: "cases-help", args: []string{"cases", "--help"}, wantCode: 0, help: true},
		{name: "cases-unknown-flag", args: []string{"cases", "--unknown"}, wantCode: 2},
		{name: "cases-extra", args: []string{"cases", "extra"}, wantCode: 2},

		{name: "apply-case-help", args: []string{"apply-case", "--help"}, wantCode: 0, help: true},
		{name: "apply-case-unknown-flag", args: []string{"apply-case", "--unknown"}, wantCode: 2},
		{name: "apply-case-missing", args: []string{"apply-case"}, wantCode: 2},
		{name: "apply-case-both", args: []string{"apply-case", "--case", "hottest", "--base", schemeA, "--preset", "scheme-a", "--out", outFile("apply-case-both.txt")}, wantCode: 2, outPath: outFile("apply-case-both.txt")},
		{name: "apply-case-unknown-preset", args: []string{"apply-case", "--case", "hottest", "--preset", "scheme-unknown", "--out", outFile("apply-case-unknown-preset.txt")}, wantCode: 2, outPath: outFile("apply-case-unknown-preset.txt")},
		{name: "apply-case-extra", args: []string{"apply-case", "--case", "hottest", "--base", schemeA, "extra", "--out", outFile("apply-case-extra.txt")}, wantCode: 2, outPath: outFile("apply-case-extra.txt")},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Execute(item.args, &stdout, &stderr)
			if code != item.wantCode {
				t.Fatalf("exit %d, want %d\nstdout=%q\nstderr=%q", code, item.wantCode, stdout.String(), stderr.String())
			}
			if item.help {
				if !strings.HasPrefix(stdout.String(), "用法:") {
					t.Fatalf("帮助应以 用法: 开头\nstdout=%q\nstderr=%q", stdout.String(), stderr.String())
				}
				if stderr.Len() != 0 {
					t.Fatalf("帮助不应写 stderr: %q", stderr.String())
				}
				return
			}
			if stdout.Len() != 0 {
				t.Fatalf("失败路径污染了 stdout: %q", stdout.String())
			}
			if stderr.Len() == 0 {
				t.Fatal("失败路径应把错误写到 stderr")
			}
			if item.outPath != "" {
				if _, err := os.Stat(item.outPath); !os.IsNotExist(err) {
					t.Fatalf("失败时不应写出 %s", item.outPath)
				}
			}
			if item.outDir != "" {
				if _, err := os.Stat(item.outDir); !os.IsNotExist(err) {
					t.Fatalf("失败时不应留下输出目录 %s", item.outDir)
				}
			}
		})
	}
}

func TestValidateCLIPresetSchemesAndDiagnostics(t *testing.T) {
	presets := []struct {
		path     string
		id       string
		identity string
	}{
		{"../../configs/schemes/scheme-a.json", "scheme-a", "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"},
		{"../../configs/schemes/scheme-b.json", "scheme-b", "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"},
		{"../../configs/schemes/scheme-6u-dd.json", "scheme-6u-dd", ""},
		{"../../configs/schemes/scheme-6u-am.json", "scheme-6u-am", ""},
	}
	for _, item := range presets {
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"validate", "--scheme", item.path}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s exit %d\nstdout=%s\nstderr=%s", item.id, code, stdout.String(), stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("%s stderr = %s", item.id, stderr.String())
		}
		text := stdout.String()
		for _, want := range []string{item.id, "通过", "simulated", "unverified", "not_satisfied", "not_met", "不是科学验收"} {
			if !strings.Contains(text, want) {
				t.Fatalf("%s stdout 缺少 %q\n%s", item.id, want, text)
			}
		}
		if item.identity != "" && !strings.Contains(text, item.identity) {
			t.Fatalf("%s 缺少冻结身份 %s\n%s", item.id, item.identity, text)
		}
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"validate", "--scheme", "../../configs/schemes/scheme-a.json", "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	assertValidateJSONReport(t, stdout.String(), true, "../../configs/schemes/scheme-a.json", "scheme-a", "")
	if !strings.Contains(stdout.String(), "sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47") {
		t.Fatalf("json stdout = %s", stdout.String())
	}

	invalid := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", invalid, "--format", "json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("非法 JSON 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if stdout.Len() == 0 {
		t.Fatal("非法 JSON 仍应输出完整诊断")
	}
	if stderr.Len() != 0 {
		t.Fatalf("非法 JSON 不应写 stderr: %s", stderr.String())
	}
	assertValidateJSONReport(t, stdout.String(), false, invalid, "", "json:")

	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	outOfRange := filepath.Join(t.TempDir(), "ltan.json")
	if err := os.WriteFile(outOfRange, bytes.Replace(raw, []byte(`"value": 6`), []byte(`"value": 24`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", outOfRange}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("超范围字段应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "orbit.nodal_local_time_h.value") || !strings.Contains(stdout.String(), "未通过") {
		t.Fatalf("超范围诊断 = %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", filepath.Join(t.TempDir(), "missing.json")}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺失文件应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "读取失败") {
		t.Fatalf("缺失文件应写 stderr: %s", stderr.String())
	}
}

func TestValidateCLIDefaultTextByteStableAndFormatOut(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	wantSuccess := validateSchemeASuccessText()

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"validate", "--scheme", schemeA}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("default text exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != wantSuccess {
		t.Fatalf("默认 text 与主干基线不一致\n%s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", schemeA, "--format", "text"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("explicit text exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != wantSuccess {
		t.Fatal("--format text 与默认 text 不一致")
	}

	raw, err := os.ReadFile(schemeA)
	if err != nil {
		t.Fatal(err)
	}
	invalid := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", invalid}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("畸形 JSON text 应退出 1，code=%d", code)
	}
	if stdout.String() != validateMalformedJSONText() {
		t.Fatalf("畸形 JSON 默认 text 与主干基线不一致\n%s", stdout.String())
	}

	outOfRange := filepath.Join(t.TempDir(), "ltan.json")
	if err := os.WriteFile(outOfRange, bytes.Replace(raw, []byte(`"value": 6`), []byte(`"value": 24`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", outOfRange, "--format", "text"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("越界 text 应退出 1，code=%d", code)
	}
	if stdout.String() != validateOutOfRangeLTANText() {
		t.Fatalf("越界默认 text 与主干基线不一致\n%s", stdout.String())
	}

	missing := filepath.Join(t.TempDir(), "missing.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", missing}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺失文件默认 text 应退出 2 且 stdout 为空，code=%d stdout=%q", code, stdout.String())
	}
	if stderr.String() != "读取失败: scheme: 文件不存在\n" {
		t.Fatalf("缺失文件 stderr 与主干基线不一致: %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", schemeA, "--format", "xml"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 --format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入: --format 只能是 text 或 json") {
		t.Fatalf("非法 --format stderr = %s", stderr.String())
	}

	out := filepath.Join(t.TempDir(), "validate.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", schemeA, "--format", "json", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--out 文件与 stdout JSON 不一致")
	}
	assertValidateJSONReport(t, stdout.String(), true, schemeA, "scheme-a", "")

	textOut := filepath.Join(t.TempDir(), "validate.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", schemeA, "--out", textOut}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("text --out exit %d\n%s", code, stderr.String())
	}
	written, err = os.ReadFile(textOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != wantSuccess || stdout.String() != wantSuccess {
		t.Fatal("text --out 应写出与默认 text 相同的报告，且 stdout 仍打印同一份报告")
	}
}

func TestValidateCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		if code := Execute([]string{"validate", "--scheme", path}, &fileOut, &fileErr); code != 0 {
			t.Fatalf("%s --scheme exit %d\n%s", id, code, fileErr.String())
		}
		var presetOut, presetErr bytes.Buffer
		if code := Execute([]string{"validate", "--preset", id}, &presetOut, &presetErr); code != 0 {
			t.Fatalf("%s --preset exit %d\n%s", id, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset 文本应与 --scheme 磁盘文件逐字节一致", id)
		}

		var fileJSON, fileJSONErr bytes.Buffer
		if code := Execute([]string{"validate", "--scheme", path, "--format", "json"}, &fileJSON, &fileJSONErr); code != 0 {
			t.Fatalf("%s --scheme json exit %d\n%s", id, code, fileJSONErr.String())
		}
		var presetJSON, presetJSONErr bytes.Buffer
		if code := Execute([]string{"validate", "--preset", id, "--format", "json"}, &presetJSON, &presetJSONErr); code != 0 {
			t.Fatalf("%s --preset json exit %d\n%s", id, code, presetJSONErr.String())
		}
		assertValidateJSONReport(t, presetJSON.String(), true, "preset:"+id, id, "")
		fileReport := strings.Replace(fileJSON.String(), `"scheme_path": "`+path+`"`, `"scheme_path": "preset:`+id+`"`, 1)
		if fileReport != presetJSON.String() {
			t.Fatalf("%s JSON 除 scheme_path 外应与磁盘文件一致\nfile=%s\npreset=%s", id, fileJSON.String(), presetJSON.String())
		}
	}

	wantSuccess := validateSchemeASuccessText()
	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"validate", "--preset", "scheme-a"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --preset exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != wantSuccess {
		t.Fatal("跨目录 --preset 文本应与方案 A 基线逐字节一致")
	}

	out := filepath.Join(t.TempDir(), "validate-preset.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--preset", "scheme-a", "--format", "json", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 json --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--preset --out 文件与 stdout JSON 不一致")
	}
	assertValidateJSONReport(t, stdout.String(), true, "preset:scheme-a", "scheme-a", "")
}

func TestValidateCLIJSONFailureWritesReportThenNonZero(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}

	invalid := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	assertValidateJSONFailure(t, invalid, 1, "", "json:")

	missingField := filepath.Join(t.TempDir(), "missing-field.json")
	if err := os.WriteFile(missingField, []byte(`{"schema":"indigit-sat.scheme/v0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	assertValidateJSONFailure(t, missingField, 1, "", "")

	outOfRange := filepath.Join(t.TempDir(), "ltan.json")
	if err := os.WriteFile(outOfRange, bytes.Replace(raw, []byte(`"value": 6`), []byte(`"value": 24`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	assertValidateJSONFailure(t, outOfRange, 1, "scheme-a", "orbit.nodal_local_time_h.value")

	missing := filepath.Join(t.TempDir(), "missing.json")
	assertValidateJSONFailure(t, missing, 2, "", "文件不存在")
}

func assertValidateJSONFailure(t *testing.T, path string, wantCode int, wantID, wantErrorPart string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "validate-fail.json")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"validate", "--scheme", path, "--format", "json", "--out", out}, &stdout, &stderr)
	if code != wantCode {
		t.Fatalf("%s json 失败应退出 %d，code=%d stdout=%q stderr=%q", path, wantCode, code, stdout.String(), stderr.String())
	}
	if stdout.Len() == 0 {
		t.Fatal("json 失败仍应先写出完整报告")
	}
	if stderr.Len() != 0 {
		t.Fatalf("json 失败不应写 stderr: %s", stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("json 失败时 --out 文件与 stdout 不一致")
	}
	assertValidateJSONReport(t, stdout.String(), false, path, wantID, wantErrorPart)
}

func assertValidateJSONReport(t *testing.T, raw string, wantValid bool, wantPath, wantID, wantErrorPart string) {
	t.Helper()
	if !strings.HasSuffix(raw, "\n") {
		t.Fatal("JSON 报告应带尾换行")
	}
	var report struct {
		Valid            bool   `json:"valid"`
		SchemePath       string `json:"scheme_path"`
		SchemeID         string `json:"scheme_id"`
		SourceSHA256     string `json:"source_sha256"`
		Error            string `json:"error"`
		OutputMarking    string `json:"output_marking"`
		ScientificStatus string `json:"scientific_status"`
		SatReq007        string `json:"sat_req_007"`
		StageF           string `json:"stage_f"`
	}
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		t.Fatalf("JSON 无法解析: %v\n%s", err, raw)
	}
	if report.Valid != wantValid {
		t.Fatalf("valid = %v, want %v\n%s", report.Valid, wantValid, raw)
	}
	if report.SchemePath != wantPath {
		t.Fatalf("scheme_path = %q, want %q", report.SchemePath, wantPath)
	}
	if report.SchemeID != wantID {
		t.Fatalf("scheme_id = %q, want %q\n%s", report.SchemeID, wantID, raw)
	}
	if report.OutputMarking != "simulated" || report.ScientificStatus != "unverified" || report.SatReq007 != "not_satisfied" || report.StageF != "not_met" {
		t.Fatalf("诚实边界字段不完整: %#v", report)
	}
	if wantValid {
		if report.Error != "" {
			t.Fatalf("成功时不应有 error: %q", report.Error)
		}
		if !strings.HasPrefix(report.SourceSHA256, "sha256:") {
			t.Fatalf("成功时应有 source_sha256: %q", report.SourceSHA256)
		}
		return
	}
	if report.Error == "" {
		t.Fatal("失败时应有可读 error")
	}
	if wantErrorPart != "" && !strings.Contains(report.Error, wantErrorPart) {
		t.Fatalf("error = %q, want substring %q", report.Error, wantErrorPart)
	}
}

func validateSchemeASuccessText() string {
	return `# 方案校验

- 命令: ` + "`indigit-sat validate`" + `
- 总体: 通过
- source_sha256: ` + "`sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47`" + `
- 方案 ID: ` + "`scheme-a`" + `
- 名称: 方案 A
- 轨道高度: 500000 m
- 升交点地方时 LTAN: 6 h
- node_kind: ` + "`ltan`" + `
- 日照负载: 30 W
- 地影负载: 30 W
- 母线负载: 30 W
- 帆板数量: 2
- 帆板平面面积合计: 0.24 m²
- 蓄电池容量: 54000 J
- 蓄电池可用比例: 0.8
- 蓄电池充放电效率: 1
- frozen_identity: ` + "`sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`" + `

## 诊断

- 无

## 诚实与边界

- output_marking: simulated
- scientific_status: unverified
- SAT-REQ-007: not_satisfied
- Stage F: not_met
- 校验通过只代表输入格式与工程约束成立，不是科学验收。计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些核对不是测量，也不是独立验证参考。本命令不执行完整仿真。

校验通过只代表输入格式与工程约束成立，不是科学验收。
本报告不含时间戳、主机名或绝对磁盘路径。
`
}

func validateMalformedJSONText() string {
	return `# 方案校验

- 命令: ` + "`indigit-sat validate`" + `
- 总体: 未通过
- source_sha256: ` + "`sha256:021fb596db81e6d02bf3d2586ee3981fe519f275c0ac9ca76bbcf2ebb4097d96`" + `
- frozen_identity: missing

## 诊断

- ` + "`json`" + `: unexpected EOF

## 诚实与边界

- output_marking: simulated
- scientific_status: unverified
- SAT-REQ-007: not_satisfied
- Stage F: not_met
- 校验通过只代表输入格式与工程约束成立，不是科学验收。计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些核对不是测量，也不是独立验证参考。本命令不执行完整仿真。

校验通过只代表输入格式与工程约束成立，不是科学验收。
本报告不含时间戳、主机名或绝对磁盘路径。
`
}

func validateOutOfRangeLTANText() string {
	return `# 方案校验

- 命令: ` + "`indigit-sat validate`" + `
- 总体: 未通过
- source_sha256: ` + "`sha256:6abb237841181742175d98c38500c2a7f4c16887fdfc656ad05e4e1eab6d48eb`" + `
- frozen_identity: missing

## 诊断

- ` + "`orbit.nodal_local_time_h.value`" + `: 必须在 [0, 24) 小时

## 诚实与边界

- output_marking: simulated
- scientific_status: unverified
- SAT-REQ-007: not_satisfied
- Stage F: not_met
- 校验通过只代表输入格式与工程约束成立，不是科学验收。计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些核对不是测量，也不是独立验证参考。本命令不执行完整仿真。

校验通过只代表输入格式与工程约束成立，不是科学验收。
本报告不含时间戳、主机名或绝对磁盘路径。
`
}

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

func TestRegisteredCLICommandsInUsageAndReadme(t *testing.T) {
	skip := map[string]bool{"help": true, "-h": true, "--help": true}
	mainSrc, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(mainSrc)
	executeStart := strings.Index(src, "func Execute(")
	if executeStart < 0 {
		t.Fatal("main.go 缺少 Execute")
	}
	rest := src[executeStart:]
	executeEnd := strings.Index(rest, "\nfunc ")
	if executeEnd < 0 {
		t.Fatal("main.go 无法在 Execute 后定位下一函数")
	}
	executeBody := rest[:executeEnd]
	re := regexp.MustCompile(`case "([^"]+)":\s*\n\s*return cmd`)
	var commands []string
	for _, m := range re.FindAllStringSubmatch(executeBody, -1) {
		cmd := m[1]
		if skip[cmd] {
			continue
		}
		commands = append(commands, cmd)
	}
	if len(commands) != 28 {
		t.Fatalf("Execute switch 子命令数应为 28，解析到 %d: %v", len(commands), commands)
	}

	var usageBuf bytes.Buffer
	usage(&usageBuf)
	usageText := usageBuf.String()

	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readmeText := string(readme)

	for _, cmd := range commands {
		needle := "sat " + cmd
		if !strings.Contains(usageText, needle) {
			t.Errorf("usage() 缺少 %q", needle)
		}
		if !strings.Contains(readmeText, needle) {
			t.Errorf("README.md 缺少 %q", needle)
		}
	}

	flagNeedles := []string{
		"sat validate (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--format text|json] [--out 报告]",
		"sat show-scheme (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--format markdown|json] [--out 报告]",
		"sat list-presets [--format text|markdown|json] [--out 报告]",
		"sat list-packs [--format text|markdown|md|json] [--out 报告]",
		"sat verify-pack --dir 资料包目录 [--format text|json] [--out 报告]",
		"sat show-pack --dir 资料包目录 [--format text|markdown|json] [--out 报告]",
		"sat diff-scheme (--base 方案A.json | --base-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--head 方案B.json | --head-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--format markdown|json] [--out 报告]",
		"sat doctor [--root 目录] [--dist 目录] [--pack 目录] [--format md|json] [--out 报告]",
		"sat trade-pack (--spec 清单.json | --preset default-sso|6u-sso) --out-dir 输出目录 [--root 基准目录]",
		"sat init-pack --out 规范.json [--from default-sso|6u-sso] [--force]",
		"sat compare (--a 方案A.json | --a-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--b 方案B.json | --b-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--out 对照.txt]",
		"sat compare-factor (--base 方案.json | --base-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--other 方案.json | --other-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --factor altitude|ltan|attitude|array_pointing|battery_capacity|battery_usable_fraction|battery_charge_discharge_efficiency|radiator_area|radiator_emissivity|radiator_solar_absorptance|array_area|array_cell_efficiency|array_efficiency_temperature_coeff|array_packing_factor|iam|eol|line_loss|design_margin|body_radiator_conductance|array_body_conductance|array_solar_absorptance|array_substrate_solar_absorptance|array_ir_emissivity|body_solar_absorptance|body_ir_emissivity|eclipse_load|sunlit_load|solar_declination|albedo|earth_ir [--out 对照.txt]",
		"sat compare-report (--a 方案A.json | --a-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--b 方案B.json | --b-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--format md|markdown|json] [--sweep 扫频.json ...] [--out 报告]",
		"sat sweep (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --param altitude_m|ltan_hours|battery_capacity_j|array_cell_efficiency|sunlit_load_w|eclipse_load_w --from 起点 --to 终点 --step 步长 [--format markdown|json|csv] [--out 报告]",
		"sat sweep-grid (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --x-param 参数 --x-min 值 --x-max 值 --x-steps 整数 --y-param 参数 --y-min 值 --y-max 值 --y-steps 整数 [--format markdown|json|csv] [--out 报告]",
		"sat batch-compare (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) ...] [--format markdown|json|csv] [--out 报告]",
		"sat run (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--out 运行.txt]",
		"sat apply-case --case hottest|coldest|unpowered (--base 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--out 工况.txt]",
		"sat export-gltf (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --out 方案.gltf",
		"sat launch-constraint (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--out 约束.txt]",
		"sat reference-eclipse (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --reference 地影参考.json [--out 参考.txt]",
		"sat access (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --access 访问.json [--out 访问.json]",
		"sat coverage (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --access 访问.json [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --access 访问.json ...] [--out 覆盖.txt]",
		"sat isl (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am)] [--out 视线.txt]",
		"sat validation-record (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) ...] [--out 清单.txt]",
	}
	for _, needle := range flagNeedles {
		if !strings.Contains(usageText, needle) {
			t.Errorf("usage() 缺少新标志说明 %q", needle)
		}
	}

	docs := []struct {
		path    string
		needles []string
	}{
		{"README.md", []string{
			"validate --scheme configs/schemes/scheme-a.json --format json --out",
			"doctor --dist workbench/dist",
			"doctor --pack",
			"compare --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json",
			"compare --a-preset scheme-a --b-preset scheme-b",
			"compare-factor --base-preset scheme-a --other-preset scheme-b --factor altitude",
			"compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json --sweep",
			"compare-report --a-preset scheme-a --b-preset scheme-6u-dd",
			"sat sweep-grid",
			"sweep --preset scheme-a",
			"sweep-grid --preset scheme-a",
			"batch-compare --preset scheme-a",
			"run --preset scheme-a",
			"apply-case --case hottest --preset scheme-a",
			"export-gltf --preset scheme-a",
			"launch-constraint --preset scheme-a",
			"reference-eclipse --preset scheme-a",
			"access --preset scheme-b",
			"coverage --preset scheme-a",
			"isl --preset scheme-a",
			"validation-record --preset scheme-a",
			"sweep_grids",
			"scheme_summaries",
			"scheme_diffs",
			"sat diff-scheme",
			"sat show-scheme",
			"sat list-presets",
			"sat list-packs",
			"sat show-pack",
			"sat verify-pack --dir /tmp/sso-trade-pack --out",
			"trade-pack --preset default-sso",
			"trade-pack --preset 6u-sso",
			"sat init-pack",
			"preset:scheme-a",
			"28 个子命令",
			"二维权衡矩阵",
			"色阶",
			"中立极值",
			"详情条",
			"#factors",
			"重置视角",
			"按 `R`",
			"80,000",
			"45,000",
			"46,080",
			"render-compare-batch.ts",
			"render-compare-lead.ts",
			"render-compare-scan.ts",
			"sweep_common.go",
			"trade_pack_common.go",
			"trade_pack_common_test.go",
			"compare_classify.go",
			"compare_inputs.go",
			"compare_zip.go",
			"compare_report_sweep.go",
			"compare_split_test.go",
			"cmd_scheme.go",
			"cmd_trade_pack.go",
			"cmd_analysis.go",
			"flags_sources.go",
			"factor_paths.go",
			"factor_checks.go",
			"factor_optics.go",
			"factor_geometry.go",
			"factor_orbit.go",
			"factor_power.go",
			"factor_paths_checks_test.go",
			"render-branch-audit.ts",
			"render-branch-detail.ts",
			"render-branch-secondary.ts",
			"render-branch-compare.ts",
			"render-branch-shared.ts",
			"render-branch-types.ts",
			"render-view.ts",
			"render-tree.ts",
			"render-header.ts",
			"render-types.ts",
			"render-nodes.ts",
			"render-detail-views",
			"render-access",
			"render-branch",
			"check-demo-bundle",
		}},
		{filepath.Join("docs", "BUILD.md"), []string{
			"80,000",
			"45,000",
			"render-detail-views",
			"render-access",
			"render-branch",
			"provenance-summary-*",
			"parse-compare-*",
			"load-compare-fixture-*",
			"doctor --dist workbench/dist",
			"doctor --pack",
			"validate --scheme configs/schemes/scheme-a.json",
			"--format json",
			"compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json",
			"--a-preset",
			"--b-preset",
			"--sweep",
			"sat sweep-grid",
			"sweep --preset scheme-a",
			"sweep-grid --preset scheme-a",
			"batch-compare --preset scheme-a",
			"run --preset scheme-a",
			"sweep_grids",
			"scheme_summaries",
			"scheme_diffs",
			"sat diff-scheme",
			"sat show-scheme",
			"sat list-presets",
			"sat list-packs",
			"sat show-pack",
			"sat verify-pack --dir /tmp/sso-trade-pack",
			"trade-pack --preset default-sso",
			"trade-pack --preset 6u-sso",
			"verify-pack --out",
			"sat init-pack",
			"preset:scheme-a",
			"28 个子命令",
			"二维权衡矩阵",
			"色阶",
			"中立极值",
			"详情条",
		}},
		{filepath.Join("docs", "WORKBENCH.md"), []string{
			"#factors",
			"#factors?q=",
			"#cases",
			"render-audit-views",
			"access-export-*",
			"trade-inspect-*",
			"provenance-summary-*",
			"partition-*",
			"parse-compare-*",
			"load-compare-fixture-*",
			"viewport-load-*",
			"shortcut-help-*",
			"render-detail-views",
			"render-access",
			"render-branch",
			"80,000",
			"45,000",
			"46,080",
			"render-compare-batch.ts",
			"render-compare-lead.ts",
			"render-compare-scan.ts",
			"render-compare-shared.ts",
			"render-view.ts",
			"render-tree.ts",
			"render-header.ts",
			"check-demo-bundle",
			"筛选摘要",
			"重置视角",
			"按 `R`",
		}},
		{filepath.Join("workbench", "README.md"), []string{
			"render-audit-views",
			"provenance-summary-*",
			"partition-*",
			"parse-compare-*",
			"load-compare-fixture-*",
			"viewport-load-*",
			"shortcut-help-*",
			"access-export-*",
			"trade-inspect-*",
			"render-detail-views",
			"render-access",
			"render-branch",
			"80,000",
			"45,000",
			"46,080",
			"render-compare-batch.ts",
			"render-compare-lead.ts",
			"render-compare-batch-table.ts",
			"render-compare-sweep-grid.ts",
			"render-types.ts",
			"render-nodes.ts",
			"check-demo-bundle",
			"第一切片命令",
		}},
		{filepath.Join("docs", "CAPABILITIES.md"), []string{
			"草案",
			"compare-report",
			"compare --a-preset",
			"compare-factor --base-preset",
			"--sweep",
			"sat validate --scheme",
			"--format json",
			"--out",
			"sat doctor",
			"--dist",
			"--pack",
			"sat sweep-grid",
			"sweep_grids",
			"scheme_summaries",
			"scheme_diffs",
			"sat diff-scheme",
			"sat show-scheme",
			"sat list-presets",
			"sat list-packs",
			"sat show-pack",
			"sat apply-case",
			"apply-case --preset",
			"sat validation-record --preset scheme-a",
			"sat init-pack",
			"preset:scheme-a",
			"28 个子命令",
			"二维权衡矩阵",
			"色阶",
			"中立极值",
			"详情条",
			"#factors",
			"重置视角",
			"按 `R`",
			"SAT-REQ-007",
			"simulated",
			"unverified",
			"80,000",
			"45,000",
			"46,080",
			"render-compare-shared.ts",
			"render-view.ts",
			"render-tree.ts",
			"sweep_common.go",
			"sweep_common_test.go",
			"trade_pack_common.go",
			"trade_pack_common_test.go",
			"compare_classify.go",
			"compare_inputs.go",
			"compare_zip.go",
			"compare_report_sweep.go",
			"compare_split_test.go",
			"cmd_scheme.go",
			"cmd_trade_pack.go",
			"cmd_analysis.go",
			"flags_sources.go",
			"factor_paths.go",
			"factor_checks.go",
			"factor_paths_checks_test.go",
			"render-branch-audit.ts",
			"render-branch-types.ts",
		}},
	}
	for _, doc := range docs {
		raw, err := os.ReadFile(filepath.Join("..", "..", doc.path))
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		for _, needle := range doc.needles {
			if !strings.Contains(text, needle) {
				t.Errorf("%s 缺少 %q", doc.path, needle)
			}
		}
	}
}

func TestSweepCommonAndRenderCompareSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"internal/application/sweep_common.go",
		"internal/application/sweep_common_test.go",
		"internal/application/trade_pack_common.go",
		"internal/application/trade_pack_common_test.go",
		"internal/application/factor_paths.go",
		"internal/application/factor_checks.go",
		"internal/application/factor_optics.go",
		"internal/application/factor_geometry.go",
		"internal/application/factor_orbit.go",
		"internal/application/factor_power.go",
		"internal/application/factor_paths_checks_test.go",
		"internal/application/compare_classify.go",
		"internal/application/compare_inputs.go",
		"internal/application/compare_zip.go",
		"internal/application/compare_report_sweep.go",
		"internal/application/compare_split_test.go",
		"cmd/sat/cmd_scheme.go",
		"cmd/sat/cmd_trade_pack.go",
		"cmd/sat/cmd_analysis.go",
		"cmd/sat/cmd_run.go",
		"cmd/sat/cmd_export.go",
		"cmd/sat/cmd_common.go",
		"cmd/sat/flags_sources.go",
		"workbench/src/render.ts",
		"workbench/src/render-view.ts",
		"workbench/src/render-tree.ts",
		"workbench/src/render-header.ts",
		"workbench/src/render-types.ts",
		"workbench/src/render-nodes.ts",
		"workbench/src/render-compare.ts",
		"workbench/src/render-compare-lead.ts",
		"workbench/src/render-compare-input-diff.ts",
		"workbench/src/render-compare-scan.ts",
		"workbench/src/render-compare-batch.ts",
		"workbench/src/render-compare-batch-table.ts",
		"workbench/src/render-compare-batch-pair.ts",
		"workbench/src/render-compare-batch-logic.ts",
		"workbench/src/render-compare-sweep.ts",
		"workbench/src/render-compare-sweep-grid.ts",
		"workbench/src/render-compare-shared.ts",
		"workbench/src/render-branch.ts",
		"workbench/src/render-branch-audit.ts",
		"workbench/src/render-branch-detail.ts",
		"workbench/src/render-branch-secondary.ts",
		"workbench/src/render-branch-compare.ts",
		"workbench/src/render-branch-shared.ts",
		"workbench/src/render-branch-types.ts",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
	}
}

const maxNonTestSourceLines = 450

func TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit(t *testing.T) {
	root := filepath.Join("..", "..")
	dirs := []struct {
		dir    string
		suffix string
		skip   func(string) bool
	}{
		{
			dir:    "cmd",
			suffix: ".go",
			skip:   func(name string) bool { return strings.HasSuffix(name, "_test.go") },
		},
		{
			dir:    "internal",
			suffix: ".go",
			skip:   func(name string) bool { return strings.HasSuffix(name, "_test.go") },
		},
		{
			dir:    "workbench/src",
			suffix: ".ts",
			skip: func(name string) bool {
				return strings.HasSuffix(name, "_test.ts") || strings.HasPrefix(name, "check-")
			},
		},
	}
	for _, spec := range dirs {
		spec := spec
		t.Run(spec.dir, func(t *testing.T) {
			err := filepath.WalkDir(filepath.Join(root, spec.dir), func(path string, d os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					return nil
				}
				base := filepath.Base(path)
				if !strings.HasSuffix(base, spec.suffix) || spec.skip(base) {
					return nil
				}
				lines, err := countSourceLines(path)
				if err != nil {
					return err
				}
				if lines > maxNonTestSourceLines {
					t.Fatalf("%s 有 %d 行，超过 %d 行上限", path, lines, maxNonTestSourceLines)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRound47StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"cmd/sat/main.go",
		"cmd/sat/flags.go",
		"cmd/sat/flags_sources.go",
		"cmd/sat/cmd_scheme.go",
		"cmd/sat/cmd_trade_pack.go",
		"cmd/sat/cmd_analysis.go",
		"cmd/sat/cmd_run.go",
		"cmd/sat/cmd_export.go",
		"cmd/sat/cmd_common.go",
		"internal/application/compare.go",
		"internal/application/compare_classify.go",
		"internal/application/compare_inputs.go",
		"internal/application/compare_zip.go",
		"internal/application/compare_report.go",
		"internal/application/compare_report_sweep.go",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
	}
}

const maxRound48SplitSourceLines = 350

func TestRound48StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"internal/application/trade_pack.go",
		"internal/application/trade_pack_spec.go",
		"internal/application/trade_pack_build.go",
		"internal/application/trade_pack_assemble.go",
		"internal/models/imaging/build.go",
		"internal/models/imaging/types.go",
		"internal/models/imaging/sample.go",
		"internal/models/imaging/visuals.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound48SplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第四十八轮拆分文件 %d 行上限", rel, lines, maxRound48SplitSourceLines)
		}
	}
}

const maxRound49SplitSourceLines = 700

func TestRound49StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/render-audit-shared.ts",
		"workbench/src/render-cases-view.ts",
		"workbench/src/render-factors-view.ts",
		"workbench/src/main-exports.ts",
		"workbench/src/main-secondary-loaders.ts",
		"workbench/src/access-view-math.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound49SplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第四十九轮拆分文件 %d 行上限", rel, lines, maxRound49SplitSourceLines)
		}
	}
}

const maxRound50WorkbenchSplitSourceLines = 450

const maxRound50CoreValidateSplitSourceLines = 260

func TestRound50StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/ui/conductance-network-export-parse.ts",
		"workbench/src/ui/conductance-network-export.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound50WorkbenchSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十轮工作台拆分文件 %d 行上限", rel, lines, maxRound50WorkbenchSplitSourceLines)
		}
	}
	for _, rel := range []string{
		"internal/core/validate.go",
		"internal/core/validate_assumptions.go",
		"internal/core/validate_primitives.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound50CoreValidateSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十轮方案校验拆分文件 %d 行上限", rel, lines, maxRound50CoreValidateSplitSourceLines)
		}
	}
}

const maxRound51CompareSplitSourceLines = 400

const maxRound51ExportSplitSourceLines = 360

func TestRound51StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/render-compare.ts",
		"workbench/src/render-compare-lead.ts",
		"workbench/src/render-compare-input-diff.ts",
		"workbench/src/render-compare-scan.ts",
		"workbench/src/render-compare-batch.ts",
		"workbench/src/render-compare-batch-table.ts",
		"workbench/src/render-compare-batch-pair.ts",
		"workbench/src/render-compare-batch-logic.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound51CompareSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十一轮对照拆分文件 %d 行上限", rel, lines, maxRound51CompareSplitSourceLines)
		}
	}
	for _, rel := range []string{
		"workbench/src/ui/validation-export-parse.ts",
		"workbench/src/ui/validation-export.ts",
		"workbench/src/ui/isl-export-parse.ts",
		"workbench/src/ui/isl-export.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound51ExportSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十一轮导出拆分文件 %d 行上限", rel, lines, maxRound51ExportSplitSourceLines)
		}
	}
}

const maxRound52SplitSourceLines = 360

func TestRound52StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/render-secondary.ts",
		"workbench/src/render-secondary-launch.ts",
		"workbench/src/render-secondary-coverage.ts",
		"workbench/src/render-secondary-isl.ts",
		"workbench/src/render-secondary-validation.ts",
		"workbench/src/render-secondary-network.ts",
		"workbench/src/render-secondary-shared.ts",
		"workbench/src/render-detail-views.ts",
		"workbench/src/render-detail-geometry.ts",
		"workbench/src/render-detail-basis.ts",
		"workbench/src/render-detail-imaging.ts",
		"workbench/src/render-detail-schemes.ts",
		"workbench/src/render-detail-chrome.ts",
		"workbench/src/ui/sweep-trend-chart-model.ts",
		"workbench/src/ui/sweep-trend-chart.ts",
		"workbench/src/ui/access-export-parse.ts",
		"workbench/src/ui/access-export.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound52SplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十二轮拆分文件 %d 行上限", rel, lines, maxRound52SplitSourceLines)
		}
	}
}

const maxRound53GoSplitSourceLines = 350

const maxRound53WorkbenchSplitSourceLines = 360

func TestRound53StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"internal/application/cases.go",
		"internal/application/cases_apply.go",
		"internal/application/cases_publish.go",
		"internal/application/run.go",
		"internal/application/run_accepted.go",
		"internal/application/run_refine.go",
		"internal/application/run_sources.go",
		"internal/application/doctor.go",
		"internal/application/doctor_checks.go",
		"internal/application/doctor_format.go",
		"internal/application/doctor_dist.go",
		"internal/application/doctor_dist_helpers.go",
		"internal/application/doctor_pack.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound53GoSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十三轮 Go 拆分文件 %d 行上限", rel, lines, maxRound53GoSplitSourceLines)
		}
	}
	for _, rel := range []string{
		"workbench/src/main.ts",
		"workbench/src/main-view-state.ts",
		"workbench/src/main-three-viewports.ts",
		"workbench/src/gltf-view.ts",
		"workbench/src/gltf-view-scene.ts",
		"workbench/src/gltf-view-status.ts",
		"workbench/src/provenance.ts",
		"workbench/src/provenance-parse.ts",
		"workbench/src/access-view.ts",
		"workbench/src/access-view-scene.ts",
		"workbench/src/access-view-playback.ts",
		"workbench/src/access-view-math.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound53WorkbenchSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十三轮工作台拆分文件 %d 行上限", rel, lines, maxRound53WorkbenchSplitSourceLines)
		}
	}
}

const maxRound54Stage1GoSplitSourceLines = 320

func TestRound54Stage1GoSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"cmd/sat/cmd_analysis.go",
		"cmd/sat/cmd_analysis_sweep.go",
		"cmd/sat/cmd_analysis_batch.go",
		"internal/adapters/gltf/gltf.go",
		"internal/adapters/gltf/gltf_mesh.go",
		"internal/adapters/gltf/gltf_encode.go",
		"internal/application/report.go",
		"internal/application/report_format.go",
		"internal/application/trade_pack_verify.go",
		"internal/application/trade_pack_verify_checks.go",
		"internal/application/trade_pack_verify_format.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound54Stage1GoSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十四轮阶段一 Go 拆分文件 %d 行上限", rel, lines, maxRound54Stage1GoSplitSourceLines)
		}
	}
}

const maxRound54Stage2WorkbenchSplitSourceLines = 320

func TestRound54Stage2WorkbenchSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/ui/geometry-export-parse.ts",
		"workbench/src/ui/geometry-export.ts",
		"workbench/src/ui/coverage-export-parse.ts",
		"workbench/src/ui/coverage-export.ts",
		"workbench/src/ui/cases-export-parse.ts",
		"workbench/src/ui/cases-export.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound54Stage2WorkbenchSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十四轮阶段二工作台导出拆分文件 %d 行上限", rel, lines, maxRound54Stage2WorkbenchSplitSourceLines)
		}
	}
}

func countSourceLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n++
	}
	if err := sc.Err(); err != nil {
		return 0, err
	}
	return n, nil
}

func TestDiffSchemeCLIIdenticalAndPresetPairs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("同方案 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{"identical: true", "变更条目数: 0", "scheme-a", "simulated", "unverified", "not_satisfied", "not_met", "未运行仿真求解"} {
		if !strings.Contains(text, want) {
			t.Fatalf("同方案 stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("A vs B exit %d\n%s", code, stderr.String())
	}
	text = stdout.String()
	for _, want := range []string{"scheme-a", "scheme-b", "orbit.altitude_m.value", "identical: false", "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92", "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"} {
		if !strings.Contains(text, want) {
			t.Fatalf("A vs B stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-6u-dd.json",
		"--head", "../../configs/schemes/scheme-6u-am.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("6U exit %d\n%s", code, stderr.String())
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report["identical"] != false {
		t.Fatalf("6U JSON identical = %#v", report["identical"])
	}
	if !strings.Contains(stdout.String(), "orbit.nodal_local_time_h.value") {
		t.Fatalf("6U JSON 未点名 LTAN: %s", stdout.String())
	}
}

func TestDiffSchemeCLIRejectsBadFlagsAndInvalidSchemes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"diff-scheme"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"diff-scheme", "--base", "../../configs/schemes/scheme-a.json"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺 --head 应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--format", "csv",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "markdown 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"extra",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", missing,
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("缺失文件应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	invalid := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", invalid,
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("非法 JSON 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	unknown := filepath.Join(dir, "unknown.json")
	mutated := bytes.Replace(raw, []byte(`"id": "scheme-a"`), []byte(`"id": "scheme-a", "unknown_field": 1`), 1)
	if bytes.Equal(raw, mutated) {
		t.Fatal("未能写入未知字段")
	}
	if err := os.WriteFile(unknown, mutated, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", unknown,
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("未知字段应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestDiffSchemeCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "diff.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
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

	failOut := filepath.Join(dir, "fail.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", filepath.Join(dir, "missing.json"),
		"--head", "../../configs/schemes/scheme-a.json",
		"--out", failOut,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("失败时应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
	if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
		t.Fatalf("失败时残留临时文件: %v", leftover)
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

func TestDiffSchemeCLIPresetPairsAndFileMix(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-6u-dd",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对预设 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"preset:scheme-a",
		"preset:scheme-6u-dd",
		"scheme-a",
		"scheme-6u-dd",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
		"未运行仿真求解",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设对预设 stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head", "../../configs/schemes/scheme-a.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对本地文件 exit %d\n%s", code, stderr.String())
	}
	var mixed map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &mixed); err != nil {
		t.Fatal(err)
	}
	base, _ := mixed["base"].(map[string]any)
	head, _ := mixed["head"].(map[string]any)
	if base["path"] != "preset:scheme-a" {
		t.Fatalf("基线来源 = %#v", base["path"])
	}
	if head["path"] != "../../configs/schemes/scheme-a.json" {
		t.Fatalf("对照路径 = %#v", head["path"])
	}
	if mixed["identical"] != true {
		t.Fatalf("同一方案预设与文件应 identical，得到 %#v", mixed["identical"])
	}
}

func TestDiffSchemeCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	cases := [][]string{
		{"diff-scheme", "--base", "../../configs/schemes/scheme-a.json", "--base-preset", "scheme-a", "--head", "../../configs/schemes/scheme-b.json", "--out", out},
		{"diff-scheme", "--base", "../../configs/schemes/scheme-a.json", "--head", "../../configs/schemes/scheme-b.json", "--head-preset", "scheme-b", "--out", out},
		{"diff-scheme", "--base-preset", "scheme-a", "--out", out},
		{"diff-scheme", "--head-preset", "scheme-b", "--out", out},
		{"diff-scheme", "--base-preset", "scheme-unknown", "--head-preset", "scheme-a", "--out", out},
		{"diff-scheme", "--base-preset", "a", "--head-preset", "scheme-b", "--out", out},
		{"diff-scheme", "--base-preset", "", "--head-preset", "scheme-b", "--out", out},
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
}

func TestDiffSchemeCLIPathModeByteCompatible(t *testing.T) {
	var mdOut, mdErr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
	}, &mdOut, &mdErr)
	if code != 0 {
		t.Fatalf("路径模式 markdown exit %d\n%s", code, mdErr.String())
	}
	if !strings.Contains(mdOut.String(), "- 基线路径: `../../configs/schemes/scheme-a.json`") {
		t.Fatalf("路径模式应保留原路径标签:\n%s", mdOut.String())
	}
	if strings.Contains(mdOut.String(), "preset:") {
		t.Fatal("路径模式不应写入 preset: 标签")
	}

	var jsOut, jsErr bytes.Buffer
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &jsOut, &jsErr)
	if code != 0 {
		t.Fatalf("路径模式 json exit %d\n%s", code, jsErr.String())
	}
	if !strings.Contains(jsOut.String(), `"path": "../../configs/schemes/scheme-a.json"`) {
		t.Fatalf("路径模式 JSON 应保留原路径:\n%s", jsOut.String())
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"diff-scheme", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("--help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--base-preset") || !strings.Contains(helpOut.String(), "--head-preset") {
		t.Fatalf("--help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestDiffSchemeCLIPresetOutWrites(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "preset-diff.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("预设 --out 文件与 stdout 不一致")
	}
}

func TestShowSchemeCLIFileAndPresetModes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("方案 A 文件模式 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"方案摘要与冻结身份卡",
		"scheme-a",
		"方案 A",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"仅展示静态方案输入参数",
		"未运行仿真求解",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("方案 A stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("方案 B JSON exit %d\n%s", code, stderr.String())
	}
	var fileReport map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &fileReport); err != nil {
		t.Fatal(err)
	}
	if fileReport["scheme_id"] != "scheme-b" {
		t.Fatalf("方案 B scheme_id = %#v", fileReport["scheme_id"])
	}
	if fileReport["frozen_identity"] != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("方案 B 冻结身份 = %#v", fileReport["frozen_identity"])
	}

	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, preset := range presets {
		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{"show-scheme", "--preset", preset, "--format", "json"}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("preset %s exit %d\n%s", preset, code, stderr.String())
		}
		var presetReport map[string]any
		if err := json.Unmarshal(stdout.Bytes(), &presetReport); err != nil {
			t.Fatal(err)
		}
		if presetReport["scheme_id"] != preset || presetReport["source"] != preset || presetReport["source_kind"] != "preset" {
			t.Fatalf("preset %s JSON = %#v", preset, presetReport)
		}

		fileOut, fileErr := bytes.Buffer{}, bytes.Buffer{}
		code = Execute([]string{
			"show-scheme",
			"--scheme", "../../configs/schemes/" + preset + ".json",
			"--format", "json",
		}, &fileOut, &fileErr)
		if code != 0 {
			t.Fatalf("磁盘 %s exit %d\n%s", preset, code, fileErr.String())
		}
		var diskReport map[string]any
		if err := json.Unmarshal(fileOut.Bytes(), &diskReport); err != nil {
			t.Fatal(err)
		}
		if presetReport["source_sha256"] != diskReport["source_sha256"] {
			t.Fatalf("preset %s 源哈希 %v 与磁盘 %v 不一致", preset, presetReport["source_sha256"], diskReport["source_sha256"])
		}
		if presetReport["frozen_identity"] != diskReport["frozen_identity"] {
			t.Fatalf("preset %s 冻结身份 %v 与磁盘 %v 不一致", preset, presetReport["frozen_identity"], diskReport["frozen_identity"])
		}
	}
}

func TestShowSchemeCLIRejectsBadFlagsAndInvalidSchemes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"show-scheme"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--preset", "scheme-a",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("同时传入 --scheme 与 --preset 应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-scheme", "--preset", "scheme-unknown"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知 preset 应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--format", "csv",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "markdown 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"extra",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-scheme", "--scheme", missing}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("缺失文件应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	invalid := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-scheme", "--scheme", invalid}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("非法 JSON 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestShowSchemeCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "show.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"show-scheme",
		"--preset", "scheme-a",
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

	failOut := filepath.Join(dir, "fail.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", filepath.Join(dir, "missing.json"),
		"--out", failOut,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("失败时应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
	if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
		t.Fatalf("失败时残留临时文件: %v", leftover)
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

func TestListPresetsCLIFormatsAndIdentities(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"list-presets"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("默认 text exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"内置预设方案索引",
		"scheme-a",
		"scheme-b",
		"scheme-6u-dd",
		"scheme-6u-am",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"总质量: missing",
		"仅展示内置静态预设方案元数据与冻结身份",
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
	code = Execute([]string{"list-presets", "--format", "markdown"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, stderr.String())
	}
	md := stdout.String()
	if !strings.Contains(md, "# 内置预设方案索引") || !strings.Contains(md, "| preset_id |") {
		t.Fatalf("markdown 索引表不完整\n%s", md)
	}
	if !strings.Contains(md, "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") {
		t.Fatalf("markdown 缺少方案 A 冻结身份\n%s", md)
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-presets", "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	presets, ok := report["presets"].([]any)
	if !ok || len(presets) != 4 {
		t.Fatalf("json presets = %#v", report["presets"])
	}
	first, _ := presets[0].(map[string]any)
	second, _ := presets[1].(map[string]any)
	if first["preset_id"] != "scheme-a" || first["frozen_identity"] != "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("json 第一条 = %#v", first)
	}
	if second["preset_id"] != "scheme-b" || second["frozen_identity"] != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("json 第二条 = %#v", second)
	}
}

func TestListPresetsCLIRejectsBadFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"list-presets", "--format", "csv"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "text、markdown 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-presets", "extra"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}
}

func TestListPresetsCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "presets.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"list-presets",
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
		"list-presets",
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

func TestSweepCLIPresetMatchesSchemeFile(t *testing.T) {
	schemePath := "../../configs/schemes/scheme-a.json"
	formats := []string{"", "json", "csv"}
	for _, format := range formats {
		fileArgs := []string{
			"sweep",
			"--scheme", schemePath,
			"--param", "altitude_m",
			"--from", "500000",
			"--to", "600000",
			"--step", "50000",
		}
		presetArgs := []string{
			"sweep",
			"--preset", "scheme-a",
			"--param", "altitude_m",
			"--from", "500000",
			"--to", "600000",
			"--step", "50000",
		}
		if format != "" {
			fileArgs = append(fileArgs, "--format", format)
			presetArgs = append(presetArgs, "--format", format)
		}
		var fileOut, fileErr, presetOut, presetErr bytes.Buffer
		if code := Execute(fileArgs, &fileOut, &fileErr); code != 0 {
			t.Fatalf("文件扫频 format=%q exit %d\n%s", format, code, fileErr.String())
		}
		if code := Execute(presetArgs, &presetOut, &presetErr); code != 0 {
			t.Fatalf("预设扫频 format=%q exit %d\n%s", format, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("format=%q 时 --preset scheme-a 应与 --scheme 文件逐字节一致", format)
		}
		text := presetOut.String()
		for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
			if !strings.Contains(text, want) {
				t.Fatalf("预设扫频缺少 %q\n%s", want, text)
			}
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-sweep.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"sweep",
		"--preset", "scheme-a",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("预设 --out 文件与 stdout 不一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"sweep",
		"--preset", "scheme-6u-dd",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("6U 预设扫频 exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "scheme-6u-dd") {
		t.Fatalf("6U 预设扫频缺少方案编号\n%s", stdout.String())
	}
}

func TestSweepGridCLIPresetMatchesSchemeFile(t *testing.T) {
	schemePath := "../../configs/schemes/scheme-a.json"
	formats := []string{"", "json", "csv"}
	for _, format := range formats {
		fileArgs := []string{
			"sweep-grid",
			"--scheme", schemePath,
			"--x-param", "altitude_m",
			"--x-min", "500000",
			"--x-max", "600000",
			"--x-steps", "2",
			"--y-param", "ltan_hours",
			"--y-min", "10",
			"--y-max", "11",
			"--y-steps", "2",
		}
		presetArgs := []string{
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
		}
		if format != "" {
			fileArgs = append(fileArgs, "--format", format)
			presetArgs = append(presetArgs, "--format", format)
		}
		var fileOut, fileErr, presetOut, presetErr bytes.Buffer
		if code := Execute(fileArgs, &fileOut, &fileErr); code != 0 {
			t.Fatalf("文件网格 format=%q exit %d\n%s", format, code, fileErr.String())
		}
		if code := Execute(presetArgs, &presetOut, &presetErr); code != 0 {
			t.Fatalf("预设网格 format=%q exit %d\n%s", format, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("format=%q 时 --preset scheme-a 应与 --scheme 文件逐字节一致", format)
		}
		text := presetOut.String()
		for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
			if !strings.Contains(text, want) {
				t.Fatalf("预设网格缺少 %q\n%s", want, text)
			}
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-sweep-grid.json")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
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
		"--format", "json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设网格 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("预设网格 --out 文件与 stdout 不一致")
	}
}

func TestSweepCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	var sweepBase, sweepErr bytes.Buffer
	if code := Execute([]string{
		"sweep",
		"--preset", "scheme-6u-dd",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
	}, &sweepBase, &sweepErr); code != 0 {
		t.Fatalf("基线预设扫频 exit %d\n%s", code, sweepErr.String())
	}
	var gridBase, gridErr bytes.Buffer
	if code := Execute([]string{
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
	}, &gridBase, &gridErr); code != 0 {
		t.Fatalf("基线预设网格 exit %d\n%s", code, gridErr.String())
	}

	t.Chdir(t.TempDir())
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"sweep",
		"--preset", "scheme-6u-dd",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录预设扫频 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != sweepBase.String() {
		t.Fatal("跨工作目录预设扫频应与原工作目录逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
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
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录预设网格 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != gridBase.String() {
		t.Fatal("跨工作目录预设网格应与原工作目录逐字节一致")
	}
}

func TestSweepCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	cases := [][]string{
		{"sweep", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--preset", "scheme-unknown", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--preset", "a", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--preset", "", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--out", out},
		{"sweep", "--preset", "scheme-a", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "--format", "xml", "--out", out},
		{"sweep", "--preset", "scheme-a", "--param", "altitude_m", "--from", "500000", "--to", "600000", "--step", "50000", "extra", "--out", out},
		{"sweep-grid", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--out", out},
		{"sweep-grid", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--out", out},
		{"sweep-grid", "--preset", "scheme-unknown", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--out", out},
		{"sweep-grid", "--preset", "scheme-a", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--format", "xml", "--out", out},
		{"sweep-grid", "--preset", "scheme-a", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "extra", "--out", out},
		{"sweep-grid", "--preset", "scheme-a", "--x-param", "altitude_m", "--x-min", "-1", "--x-max", "600000", "--x-steps", "2", "--y-param", "ltan_hours", "--y-min", "10", "--y-max", "11", "--y-steps", "2", "--out", out},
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
	code := Execute([]string{"sweep", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("sweep --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("sweep --help 未同步预设标志:\n%s", helpOut.String())
	}
	helpOut.Reset()
	helpErr.Reset()
	code = Execute([]string{"sweep-grid", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("sweep-grid --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("sweep-grid --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestRunCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		if code := Execute([]string{"run", "--scheme", path}, &fileOut, &fileErr); code != 0 {
			t.Fatalf("%s --scheme exit %d\n%s", id, code, fileErr.String())
		}
		var presetOut, presetErr bytes.Buffer
		if code := Execute([]string{"run", "--preset", id}, &presetOut, &presetErr); code != 0 {
			t.Fatalf("%s --preset exit %d\n%s", id, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset 文本应与 --scheme 磁盘文件逐字节一致", id)
		}
		for _, want := range []string{"simulated", "unverified"} {
			if !strings.Contains(presetOut.String(), want) {
				t.Fatalf("%s --preset 缺少 %q", id, want)
			}
		}
	}

	var baselineOut, baselineErr bytes.Buffer
	if code := Execute([]string{"run", "--scheme", "../../configs/schemes/scheme-a.json"}, &baselineOut, &baselineErr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"run", "--preset", "scheme-a"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --preset exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineOut.String() {
		t.Fatal("跨目录 --preset 文本应与方案 A 基线逐字节一致")
	}

	out := filepath.Join(t.TempDir(), "run-preset.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"run", "--preset", "scheme-a", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--preset --out 文件与 stdout 不一致")
	}
}

func TestRunCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"run", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", out},
		{"run", "--out", out},
		{"run", "--preset", "scheme-unknown", "--out", out},
		{"run", "--preset", "a", "--out", out},
		{"run", "--preset", "", "--out", out},
		{"run", "--preset", "scheme-a", "extra", "--out", out},
		{"run", "--scheme", "../../configs/schemes/scheme-a.json", "--unknown", "--out", out},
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
	code := Execute([]string{"run", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("run --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("run --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestExportGLTFCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	dir := t.TempDir()
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		fileOut := filepath.Join(dir, id+"-file.gltf")
		presetOut := filepath.Join(dir, id+"-preset.gltf")
		var fileStdout, fileStderr bytes.Buffer
		if code := Execute([]string{"export-gltf", "--scheme", path, "--out", fileOut}, &fileStdout, &fileStderr); code != 0 {
			t.Fatalf("%s --scheme exit %d\n%s", id, code, fileStderr.String())
		}
		var presetStdout, presetStderr bytes.Buffer
		if code := Execute([]string{"export-gltf", "--preset", id, "--out", presetOut}, &presetStdout, &presetStderr); code != 0 {
			t.Fatalf("%s --preset exit %d\n%s", id, code, presetStderr.String())
		}
		fileBytes, err := os.ReadFile(fileOut)
		if err != nil {
			t.Fatal(err)
		}
		presetBytes, err := os.ReadFile(presetOut)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(fileBytes, presetBytes) {
			t.Fatalf("%s --preset glTF 应与 --scheme 磁盘文件逐字节一致", id)
		}
		for _, want := range []string{"simulated", "unverified", "parametric_scheme"} {
			if !strings.Contains(presetStdout.String(), want) {
				t.Fatalf("%s --preset 缺少 %q", id, want)
			}
		}
	}

	baselineOut := filepath.Join(dir, "scheme-a-baseline.gltf")
	var baselineStdout, baselineStderr bytes.Buffer
	if code := Execute([]string{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--out", baselineOut}, &baselineStdout, &baselineStderr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineStderr.String())
	}
	baselineBytes, err := os.ReadFile(baselineOut)
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir("/tmp")
	tmpOut := filepath.Join(t.TempDir(), "scheme-a-tmp.gltf")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"export-gltf", "--preset", "scheme-a", "--out", tmpOut}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --preset exit %d\n%s", code, stderr.String())
	}
	tmpBytes, err := os.ReadFile(tmpOut)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(tmpBytes, baselineBytes) {
		t.Fatal("跨目录 --preset glTF 应与方案 A 基线逐字节一致")
	}
}

func TestExportGLTFCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.gltf")
	cases := [][]string{
		{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", out},
		{"export-gltf", "--out", out},
		{"export-gltf", "--preset", "scheme-unknown", "--out", out},
		{"export-gltf", "--preset", "a", "--out", out},
		{"export-gltf", "--preset", "", "--out", out},
		{"export-gltf", "--preset", "   ", "--out", out},
		{"export-gltf", "--preset", "../scheme-a", "--out", out},
		{"export-gltf", "--preset", "scheme-a/../../etc/passwd", "--out", out},
		{"export-gltf", "--preset", "scheme-a"},
		{"export-gltf", "--preset", "scheme-a", "extra", "--out", out},
		{"export-gltf", "--scheme", "../../configs/schemes/scheme-a.json", "--unknown", "--out", out},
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
	code := Execute([]string{"export-gltf", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("export-gltf --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("export-gltf --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestExportGLTFCLISchemePathByteIdenticalToBaseline(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "scheme-a.gltf")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"export-gltf",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../workbench/public/fixtures/scheme-a.gltf")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("既有 --scheme 导出应与已发表 scheme-a.gltf 夹具逐字节一致")
	}
	text := stdout.String()
	for _, wantLine := range []string{
		"indigit-sat export-gltf",
		"scientific_status: unverified",
		"output_marking: simulated",
		"geometry_authority: parametric_scheme",
		"scheme_id: scheme-a",
	} {
		if !strings.Contains(text, wantLine) {
			t.Fatalf("stdout 缺少 %q\n%s", wantLine, text)
		}
	}
}

func TestApplyCaseCLIPresetMatchesBaseFileAndWorksFromTempDir(t *testing.T) {
	success := []struct {
		preset string
		caseID string
	}{
		{"scheme-a", "hottest"},
		{"scheme-a", "coldest"},
		{"scheme-b", "unpowered"},
	}
	for _, item := range success {
		path := "../../configs/schemes/" + item.preset + ".json"
		var fileOut, fileErr bytes.Buffer
		if code := Execute([]string{"apply-case", "--case", item.caseID, "--base", path}, &fileOut, &fileErr); code != 0 {
			t.Fatalf("%s %s --base exit %d\n%s", item.preset, item.caseID, code, fileErr.String())
		}
		var presetOut, presetErr bytes.Buffer
		if code := Execute([]string{"apply-case", "--case", item.caseID, "--preset", item.preset}, &presetOut, &presetErr); code != 0 {
			t.Fatalf("%s %s --preset exit %d\n%s", item.preset, item.caseID, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s %s --preset 文本应与 --base 磁盘文件逐字节一致", item.preset, item.caseID)
		}
		for _, want := range []string{"simulated", "unverified", "difference_class: named_case"} {
			if !strings.Contains(presetOut.String(), want) {
				t.Fatalf("%s %s --preset 缺少 %q", item.preset, item.caseID, want)
			}
		}
	}

	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		fileCode := Execute([]string{"apply-case", "--case", "hottest", "--base", path}, &fileOut, &fileErr)
		var presetOut, presetErr bytes.Buffer
		presetCode := Execute([]string{"apply-case", "--case", "hottest", "--preset", id}, &presetOut, &presetErr)
		if fileCode != presetCode {
			t.Fatalf("%s hottest --preset 退出码 %d 应与 --base 的 %d 一致", id, presetCode, fileCode)
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s hottest --preset stdout 应与 --base 逐字节一致", id)
		}
		if fileErr.String() != presetErr.String() {
			t.Fatalf("%s hottest --preset stderr 应与 --base 逐字节一致\nfile=%q\npreset=%q", id, fileErr.String(), presetErr.String())
		}
	}

	var baselineOut, baselineErr bytes.Buffer
	if code := Execute([]string{"apply-case", "--case", "hottest", "--base", "../../configs/schemes/scheme-a.json"}, &baselineOut, &baselineErr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"apply-case", "--preset", "scheme-a", "--case", "hottest"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --preset exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineOut.String() {
		t.Fatal("跨目录 --preset 文本应与方案 A 基线逐字节一致")
	}

	out := filepath.Join(t.TempDir(), "apply-case-preset.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"apply-case", "--preset", "scheme-a", "--case", "hottest", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--preset --out 文件与 stdout 不一致")
	}
}

func TestApplyCaseCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"apply-case", "--case", "hottest", "--base", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", out},
		{"apply-case", "--case", "hottest", "--out", out},
		{"apply-case", "--case", "hottest", "--preset", "scheme-unknown", "--out", out},
		{"apply-case", "--case", "hottest", "--preset", "a", "--out", out},
		{"apply-case", "--case", "hottest", "--preset", "", "--out", out},
		{"apply-case", "--case", "hottest", "--preset", "scheme-a", "extra", "--out", out},
		{"apply-case", "--case", "hottest", "--base", "../../configs/schemes/scheme-a.json", "--unknown", "--out", out},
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
	code := Execute([]string{"apply-case", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("apply-case --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("apply-case --help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestApplyCaseCLIBasePathByteIdenticalToPublishedFixtures(t *testing.T) {
	cases := []struct {
		caseID string
		base   string
		want   string
	}{
		{"hottest", "../../configs/schemes/scheme-a.json", "../../workbench/public/fixtures/case-hottest.txt"},
		{"coldest", "../../configs/schemes/scheme-a.json", "../../workbench/public/fixtures/case-coldest.txt"},
		{"unpowered", "../../configs/schemes/scheme-b.json", "../../workbench/public/fixtures/case-unpowered.txt"},
	}
	for _, item := range cases {
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"apply-case", "--case", item.caseID, "--base", item.base}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s --base exit %d\n%s", item.caseID, code, stderr.String())
		}
		want, err := os.ReadFile(item.want)
		if err != nil {
			t.Fatal(err)
		}
		if stdout.String() != string(want) {
			t.Fatalf("既有 --base %s 应与已发表夹具逐字节一致", item.caseID)
		}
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

func leftoverTemps(t *testing.T, dir string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, ".indigit-sat-*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	return matches
}
