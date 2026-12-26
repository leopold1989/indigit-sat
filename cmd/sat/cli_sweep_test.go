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
