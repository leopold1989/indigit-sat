package application

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	validateSchemeAIdentity = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"
	validateSchemeBIdentity = "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"
)

func TestValidateSchemeFilePresetSchemesPass(t *testing.T) {
	cases := []struct {
		path     string
		id       string
		identity string
	}{
		{"../../configs/schemes/scheme-a.json", "scheme-a", validateSchemeAIdentity},
		{"../../configs/schemes/scheme-b.json", "scheme-b", validateSchemeBIdentity},
		{"../../configs/schemes/scheme-6u-dd.json", "scheme-6u-dd", ""},
		{"../../configs/schemes/scheme-6u-am.json", "scheme-6u-am", ""},
	}
	for _, item := range cases {
		t.Run(item.id, func(t *testing.T) {
			before, err := os.ReadFile(item.path)
			if err != nil {
				t.Fatal(err)
			}
			report, err := ValidateSchemeFile(item.path)
			if err != nil {
				t.Fatal(err)
			}
			if !report.OK {
				t.Fatalf("预设方案应通过: %#v", report)
			}
			if report.Summary == nil || report.Summary.SchemeID != item.id {
				t.Fatalf("方案 ID = %#v", report.Summary)
			}
			if report.FrozenIdentity == "" || !strings.HasPrefix(report.FrozenIdentity, "sha256:") {
				t.Fatalf("冻结身份 = %s", report.FrozenIdentity)
			}
			if item.identity != "" && report.FrozenIdentity != item.identity {
				t.Fatalf("冻结身份 = %s, want %s", report.FrozenIdentity, item.identity)
			}
			if report.SourceSHA256 != "sha256:"+core.HashBytes(before) {
				t.Fatalf("源哈希 = %s", report.SourceSHA256)
			}
			assertSchemeValidationHonesty(t, report)
			after, err := os.ReadFile(item.path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("校验改写了源文件")
			}
		})
	}
}

func TestValidateSchemePresetFourPresetsPass(t *testing.T) {
	cases := []struct {
		id       string
		path     string
		identity string
	}{
		{"scheme-a", "../../configs/schemes/scheme-a.json", validateSchemeAIdentity},
		{"scheme-b", "../../configs/schemes/scheme-b.json", validateSchemeBIdentity},
		{"scheme-6u-dd", "../../configs/schemes/scheme-6u-dd.json", ""},
		{"scheme-6u-am", "../../configs/schemes/scheme-6u-am.json", ""},
	}
	for _, item := range cases {
		t.Run(item.id, func(t *testing.T) {
			fileReport, err := ValidateSchemeFile(item.path)
			if err != nil {
				t.Fatal(err)
			}
			presetReport, err := ValidateSchemePreset(item.id)
			if err != nil {
				t.Fatal(err)
			}
			if !presetReport.OK {
				t.Fatalf("预设应通过: %#v", presetReport)
			}
			if presetReport.Summary == nil || presetReport.Summary.SchemeID != item.id {
				t.Fatalf("方案 ID = %#v", presetReport.Summary)
			}
			if item.identity != "" && presetReport.FrozenIdentity != item.identity {
				t.Fatalf("冻结身份 = %s, want %s", presetReport.FrozenIdentity, item.identity)
			}
			assertSchemeValidationCoreFieldsEqual(t, fileReport, presetReport)
			assertSchemeValidationHonesty(t, presetReport)
			embedded, err := schemes.PresetBytes(item.id)
			if err != nil {
				t.Fatal(err)
			}
			if presetReport.SourceSHA256 != "sha256:"+core.HashBytes(embedded) {
				t.Fatalf("源哈希 = %s", presetReport.SourceSHA256)
			}
			diag, err := DiagnoseSchemePreset(item.id)
			if err != nil {
				t.Fatal(err)
			}
			if !diag.Valid || diag.SchemePath != SchemeDiffPresetPath(item.id) || diag.SchemeID != item.id {
				t.Fatalf("预设诊断 = %#v", diag)
			}
			if diag.SourceSHA256 != presetReport.SourceSHA256 {
				t.Fatalf("诊断源哈希 = %s", diag.SourceSHA256)
			}
			if diag.OutputMarking != "simulated" || diag.ScientificStatus != "unverified" || diag.SatReq007 != SatReq007NotSatisfied || diag.StageF != StageFNotMet {
				t.Fatalf("诊断诚实边界 = %#v", diag)
			}
		})
	}
}

func TestValidateSchemePresetUnknownReturnsInputError(t *testing.T) {
	for _, preset := range []string{"", "a", "scheme-unknown", "scheme-A"} {
		_, err := ValidateSchemePreset(preset)
		if err == nil {
			t.Fatalf("未知预设 %q 应返回 error", preset)
		}
		var input *core.InputError
		if !errors.As(err, &input) {
			t.Fatalf("未知预设 %q 应返回 *core.InputError, got %T %v", preset, err, err)
		}
		if input.Path != "preset" {
			t.Fatalf("未知预设 %q path = %s", preset, input.Path)
		}
		if _, diagErr := DiagnoseSchemePreset(preset); diagErr == nil {
			t.Fatalf("未知预设 %q 诊断应返回 error", preset)
		}
	}
}

func TestValidateSchemePresetConcurrent(t *testing.T) {
	ids := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	want := make(map[string]string, len(ids))
	for _, id := range ids {
		report, err := ValidateSchemePreset(id)
		if err != nil {
			t.Fatal(err)
		}
		text := FormatSchemeValidationText(report)
		want[id] = text
	}

	const workers = 8
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, id := range ids {
				report, err := ValidateSchemePreset(id)
				if err != nil {
					errCh <- err
					return
				}
				if FormatSchemeValidationText(report) != want[id] {
					errCh <- fmt.Errorf("并发 ValidateSchemePreset(%s) 输出与基线不一致", id)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

func assertSchemeValidationCoreFieldsEqual(t *testing.T, fileReport, presetReport *SchemeValidationReport) {
	t.Helper()
	if fileReport.OK != presetReport.OK {
		t.Fatalf("OK 不一致: file=%v preset=%v", fileReport.OK, presetReport.OK)
	}
	if fileReport.SourceSHA256 != presetReport.SourceSHA256 {
		t.Fatalf("source_sha256 不一致: file=%s preset=%s", fileReport.SourceSHA256, presetReport.SourceSHA256)
	}
	if fileReport.FrozenIdentity != presetReport.FrozenIdentity {
		t.Fatalf("frozen_identity 不一致: file=%s preset=%s", fileReport.FrozenIdentity, presetReport.FrozenIdentity)
	}
	if FormatSchemeValidationText(fileReport) != FormatSchemeValidationText(presetReport) {
		t.Fatal("预设校验文本应与磁盘文件逐字节一致")
	}
}

func TestValidateSchemeFileMissingReturnsError(t *testing.T) {
	_, err := ValidateSchemeFile(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil {
		t.Fatal("缺失文件应返回 error")
	}
	if !strings.Contains(err.Error(), "文件不存在") {
		t.Fatalf("error = %v", err)
	}
}

func TestValidateSchemeBytesRejectsInvalidJSON(t *testing.T) {
	report := ValidateSchemeBytes([]byte("{"))
	if report.OK {
		t.Fatal("非法 JSON 应失败")
	}
	if len(report.Errors) == 0 || report.Errors[0].Path == "" || report.Errors[0].Reason == "" {
		t.Fatalf("应给出结构化诊断: %#v", report.Errors)
	}
	if report.SourceSHA256 == "" {
		t.Fatal("失败报告仍应给出源哈希")
	}
	if report.FrozenIdentity != "" || report.Summary != nil {
		t.Fatal("解析失败不应给出冻结身份或摘要")
	}
	assertSchemeValidationHonesty(t, report)
}

func TestValidateSchemeBytesRejectsOutOfRangeField(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	mutated := bytes.Replace(raw, []byte(`"value": 6`), []byte(`"value": 24`), 1)
	if bytes.Equal(raw, mutated) {
		t.Fatal("未能改写 LTAN")
	}
	report := ValidateSchemeBytes(mutated)
	if report.OK {
		t.Fatal("超范围 LTAN 应失败")
	}
	if len(report.Errors) == 0 {
		t.Fatal("应给出诊断")
	}
	found := false
	for _, issue := range report.Errors {
		if issue.Path == "orbit.nodal_local_time_h.value" {
			found = true
			if !strings.Contains(issue.Reason, "[0, 24)") {
				t.Fatalf("诊断 = %#v", issue)
			}
		}
	}
	if !found {
		t.Fatalf("诊断未点名 LTAN: %#v", report.Errors)
	}
}

func TestValidateSchemeFormatDeterministic(t *testing.T) {
	report, err := ValidateSchemeFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	text1 := FormatSchemeValidationText(report)
	text2 := FormatSchemeValidationText(report)
	if text1 != text2 {
		t.Fatal("text 格式不是逐字节一致")
	}
	json1, err := FormatSchemeValidationJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	json2, err := FormatSchemeValidationJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(json1, json2) {
		t.Fatal("json 格式不是逐字节一致")
	}
	for _, want := range []string{
		"scheme-a",
		validateSchemeAIdentity,
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
		"不是科学验收",
	} {
		if !strings.Contains(text1, want) {
			t.Fatalf("text 缺少 %q\n%s", want, text1)
		}
	}
	if strings.Contains(text1, "/agent/") || strings.Contains(string(json1), "/agent/") {
		t.Fatal("报告含有绝对磁盘路径")
	}
}

func TestDiagnoseSchemeFileJSONContract(t *testing.T) {
	path := "../../configs/schemes/scheme-a.json"
	diag := DiagnoseSchemeFile(path)
	if !diag.Valid || diag.ReadFailed {
		t.Fatalf("方案 A 应通过: %#v", diag)
	}
	if diag.SchemePath != path || diag.SchemeID != "scheme-a" {
		t.Fatalf("身份 = %#v", diag)
	}
	if diag.SourceSHA256 == "" || !strings.HasPrefix(diag.SourceSHA256, "sha256:") {
		t.Fatalf("source_sha256 = %s", diag.SourceSHA256)
	}
	if diag.Error != "" {
		t.Fatalf("成功时 error = %q", diag.Error)
	}
	if diag.OutputMarking != "simulated" || diag.ScientificStatus != "unverified" || diag.SatReq007 != SatReq007NotSatisfied || diag.StageF != StageFNotMet {
		t.Fatalf("诚实边界 = %#v", diag)
	}
	body1, err := FormatSchemeValidationDiagnosticJSON(diag)
	if err != nil {
		t.Fatal(err)
	}
	body2, err := FormatSchemeValidationDiagnosticJSON(diag)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body1, body2) {
		t.Fatal("诊断 JSON 不是逐字节一致")
	}
	if !bytes.HasSuffix(body1, []byte("\n")) {
		t.Fatal("诊断 JSON 应带尾换行")
	}
	if bytes.Contains(body1, []byte("/agent/")) {
		t.Fatal("诊断 JSON 含有绝对磁盘路径")
	}

	missing := DiagnoseSchemeFile(filepath.Join(t.TempDir(), "missing.json"))
	if missing.Valid || !missing.ReadFailed || missing.SourceSHA256 != "" || missing.SchemeID != "" {
		t.Fatalf("缺失文件诊断 = %#v", missing)
	}
	if !strings.Contains(missing.Error, "文件不存在") {
		t.Fatalf("缺失文件 error = %q", missing.Error)
	}

	bad := DiagnoseSchemeFile(writeTempScheme(t, []byte("{")))
	if bad.Valid || bad.ReadFailed || bad.SourceSHA256 == "" || bad.Error == "" {
		t.Fatalf("畸形 JSON 诊断 = %#v", bad)
	}
}

func writeTempScheme(t *testing.T, raw []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "scheme.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestValidateSchemeFileSummaryMatchesSchemeA(t *testing.T) {
	report, err := ValidateSchemeFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	s := report.Summary
	if s == nil {
		t.Fatal("缺少摘要")
	}
	if s.AltitudeM != 500000 || s.LTANHours != 6 || s.NodeKind != "ltan" {
		t.Fatalf("轨道摘要 = %#v", s)
	}
	if s.SunlitLoadW != 30 || s.EclipseLoadW != 30 || s.BusLoadW != "30" {
		t.Fatalf("负载摘要 = %#v", s)
	}
	if s.ArrayCount != 2 || s.ArrayAreaM2 != 0.24 {
		t.Fatalf("帆板摘要 = %#v", s)
	}
	if s.BatteryCapacityJ != 54000 || s.BatteryUsableFraction != 0.8 {
		t.Fatalf("电池摘要 = %#v", s)
	}
}

func assertSchemeValidationHonesty(t *testing.T, report *SchemeValidationReport) {
	t.Helper()
	if report.Honesty.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("output_marking = %s", report.Honesty.OutputMarking)
	}
	if report.Honesty.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("scientific_status = %s", report.Honesty.ScientificStatus)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied {
		t.Fatalf("sat_req_007 = %s", report.Honesty.SatReq007)
	}
	if report.Honesty.StageF != StageFNotMet {
		t.Fatalf("stage_f = %s", report.Honesty.StageF)
	}
	if !strings.Contains(report.Honesty.Note, "不是科学验收") {
		t.Fatalf("honesty note = %s", report.Honesty.Note)
	}
}
