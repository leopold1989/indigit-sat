package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestParseSweepFloatBoundaries(t *testing.T) {
	t.Parallel()
	got, err := parseSweepFloat("from", "1.5")
	if err != nil || got != 1.5 {
		t.Fatalf("parseSweepFloat(1.5) = %v, %v", got, err)
	}
	if _, err := parseSweepFloat("step", "not-a-number"); err == nil || !strings.Contains(err.Error(), "step: 必须是有限数") {
		t.Fatalf("invalid float error = %v", err)
	}
	if _, err := parseSweepFloat("to", ""); err == nil || !strings.Contains(err.Error(), "to: 必须是有限数") {
		t.Fatalf("empty float error = %v", err)
	}
}

func TestParseSweepGridIntBoundaries(t *testing.T) {
	t.Parallel()
	got, err := parseSweepGridInt("x-steps", "3")
	if err != nil || got != 3 {
		t.Fatalf("parseSweepGridInt(3) = %v, %v", got, err)
	}
	if _, err := parseSweepGridInt("y-steps", "3.5"); err == nil || !strings.Contains(err.Error(), "y-steps: 必须是整数") {
		t.Fatalf("non-int error = %v", err)
	}
	if _, err := parseSweepGridInt("x-steps", ""); err == nil || !strings.Contains(err.Error(), "x-steps: 必须是整数") {
		t.Fatalf("empty int error = %v", err)
	}
}

func TestParseSweepFloatCodeAndGridStepsErrors(t *testing.T) {
	t.Parallel()
	var stderr bytes.Buffer
	value, code := parseSweepFloatCode("from", "6", 1, &stderr)
	if code != 0 || value != 6 || stderr.Len() != 0 {
		t.Fatalf("valid float code=%d value=%v stderr=%q", code, value, stderr.String())
	}
	stderr.Reset()
	_, code = parseSweepFloatCode("from", "abc", 1, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "拒绝输入: from: 必须是有限数") {
		t.Fatalf("float fail code=%d stderr=%q", code, stderr.String())
	}
	stderr.Reset()
	steps, code := parseSweepGridSteps("x-steps", "4", &stderr)
	if code != 0 || steps != 4 || stderr.Len() != 0 {
		t.Fatalf("valid steps code=%d steps=%d stderr=%q", code, steps, stderr.String())
	}
	stderr.Reset()
	_, code = parseSweepGridSteps("y-steps", "two", &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "拒绝输入: y-steps: 必须是整数") {
		t.Fatalf("steps fail code=%d stderr=%q", code, stderr.String())
	}
}

func TestParseSweepGridAxesBoundaries(t *testing.T) {
	t.Parallel()
	var stderr bytes.Buffer
	got, code := parseSweepGridAxes("altitude_m", "500000", "600000", "3", "ltan_hours", "6", "10.5", "3", &stderr)
	if code != 0 {
		t.Fatalf("valid axes code=%d stderr=%q", code, stderr.String())
	}
	if got.XParam != "altitude_m" || got.YParam != "ltan_hours" || got.XMin != 500000 || got.XMax != 600000 || got.XSteps != 3 || got.YMin != 6 || got.YMax != 10.5 || got.YSteps != 3 {
		t.Fatalf("axes = %#v", got)
	}

	cases := []struct {
		name string
		args [8]string
		want string
	}{
		{name: "bad xmin", args: [8]string{"altitude_m", "x", "600000", "3", "ltan_hours", "6", "10.5", "3"}, want: "x-min: 必须是有限数"},
		{name: "bad xmax", args: [8]string{"altitude_m", "500000", "x", "3", "ltan_hours", "6", "10.5", "3"}, want: "x-max: 必须是有限数"},
		{name: "bad xsteps", args: [8]string{"altitude_m", "500000", "600000", "3.2", "ltan_hours", "6", "10.5", "3"}, want: "x-steps: 必须是整数"},
		{name: "bad ymin", args: [8]string{"altitude_m", "500000", "600000", "3", "ltan_hours", "y", "10.5", "3"}, want: "y-min: 必须是有限数"},
		{name: "bad ymax", args: [8]string{"altitude_m", "500000", "600000", "3", "ltan_hours", "6", "y", "3"}, want: "y-max: 必须是有限数"},
		{name: "bad ysteps", args: [8]string{"altitude_m", "500000", "600000", "3", "ltan_hours", "6", "10.5", "n"}, want: "y-steps: 必须是整数"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var local bytes.Buffer
			params, fail := parseSweepGridAxes(tc.args[0], tc.args[1], tc.args[2], tc.args[3], tc.args[4], tc.args[5], tc.args[6], tc.args[7], &local)
			if fail != 2 {
				t.Fatalf("code = %d", fail)
			}
			if params.XParam != "" || params.YParam != "" || params.XMin != 0 || params.XMax != 0 || params.XSteps != 0 || params.YMin != 0 || params.YMax != 0 || params.YSteps != 0 {
				t.Fatalf("failed parse returned %#v", params)
			}
			if !strings.Contains(local.String(), "拒绝输入: "+tc.want) {
				t.Fatalf("stderr = %q", local.String())
			}
		})
	}
}

func TestFailSweepGridInputAndEstimate(t *testing.T) {
	t.Parallel()
	var stderr bytes.Buffer
	if code := failSweepGrid(&core.InputError{Path: "x-steps", Reason: "步数超出范围"}, &stderr); code != 2 {
		t.Fatalf("input error code = %d", code)
	}
	if !strings.Contains(stderr.String(), "拒绝输入:") {
		t.Fatalf("input stderr = %q", stderr.String())
	}
	stderr.Reset()
	if code := failSweepGrid(errors.New("solver failed"), &stderr); code != 1 {
		t.Fatalf("estimate error code = %d", code)
	}
	if !strings.Contains(stderr.String(), "估算未完成: solver failed") {
		t.Fatalf("estimate stderr = %q", stderr.String())
	}
}

func TestRejectBatchCompareCountAndFormatBoundaries(t *testing.T) {
	t.Parallel()
	var stderr bytes.Buffer
	if code := rejectBatchCompareCountAndFormat(2, application.ReportFormatMarkdown, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("valid count code=%d stderr=%q", code, stderr.String())
	}
	stderr.Reset()
	if code := rejectBatchCompareCountAndFormat(1, application.ReportFormatMarkdown, &stderr); code == 0 {
		t.Fatal("少于两份方案应拒绝")
	}
	stderr.Reset()
	if code := rejectBatchCompareCountAndFormat(2, "xml", &stderr); code != 2 {
		t.Fatalf("未知格式 code = %d", code)
	}
	stderr.Reset()
	over := application.MaxBatchCompareSchemes + 1
	if code := rejectBatchCompareCountAndFormat(over, application.ReportFormatJSON, &stderr); code != 2 {
		t.Fatalf("超上限 code = %d", code)
	}
	if !strings.Contains(stderr.String(), "超过上限") {
		t.Fatalf("超上限 stderr = %q", stderr.String())
	}
}

func TestLoadSweepReportsBoundaries(t *testing.T) {
	t.Parallel()
	var stderr bytes.Buffer
	loaded, code := loadSweepReports(nil, &stderr)
	if code != 0 || len(loaded) != 0 || stderr.Len() != 0 {
		t.Fatalf("empty paths code=%d loaded=%d stderr=%q", code, len(loaded), stderr.String())
	}

	missing := filepath.Join(t.TempDir(), "missing-sweep.json")
	stderr.Reset()
	loaded, code = loadSweepReports([]string{missing}, &stderr)
	if code != 1 || loaded != nil {
		t.Fatalf("missing file code=%d loaded=%v", code, loaded)
	}

	bad := filepath.Join(t.TempDir(), "bad-sweep.json")
	if err := os.WriteFile(bad, []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	loaded, code = loadSweepReports([]string{bad}, &stderr)
	if code == 0 || loaded != nil {
		t.Fatalf("invalid json code=%d loaded=%v stderr=%q", code, loaded, stderr.String())
	}
}
