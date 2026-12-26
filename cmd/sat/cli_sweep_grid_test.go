package main

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
