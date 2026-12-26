package main

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
