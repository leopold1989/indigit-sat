package application

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func FuzzValidateAndDiagnoseSchemePreset(f *testing.F) {
	f.Add(schemes.PresetSchemeA)
	f.Add(schemes.PresetSchemeB)
	f.Add(schemes.PresetScheme6UDD)
	f.Add(schemes.PresetScheme6UAM)
	f.Add("")
	f.Add("  scheme-a  ")
	f.Add("SCHEME-B")
	f.Add(" scheme-6u-dd ")
	f.Add(" Scheme-6U-AM")
	f.Add("scheme-unknown")
	f.Add("scheme-A")
	f.Add("a")
	f.Add("preset:scheme-a")
	f.Add("scheme-a\x00")
	f.Add("scheme-a/../scheme-b")
	f.Add("configs/schemes/scheme-a.json")
	f.Fuzz(func(t *testing.T, preset string) {
		if len(preset) > fuzzSchemePresetNameLimit {
			return
		}
		report, validateErr := ValidateSchemePreset(preset)
		diag, diagnoseErr := DiagnoseSchemePreset(preset)
		if validateErr != nil {
			assertReadablePresetError(t, validateErr)
			if report != nil {
				t.Fatalf("非法预设 %q 应返回 report == nil, got %#v", preset, report)
			}
			if diagnoseErr == nil {
				t.Fatalf("非法预设 %q 诊断应返回 error", preset)
			}
			if diag != (SchemeValidationDiagnostic{}) {
				t.Fatalf("非法预设 %q 应返回零诊断, got %#v", preset, diag)
			}
			return
		}
		if diagnoseErr != nil {
			t.Fatalf("Validate 成功时 Diagnose 不应失败: %v", diagnoseErr)
		}
		assertValidateSchemePresetFuzzSuccess(t, preset, report, diag)
	})
}

func assertValidateSchemePresetFuzzSuccess(t *testing.T, preset string, report *SchemeValidationReport, diag SchemeValidationDiagnostic) {
	t.Helper()
	if report == nil {
		t.Fatal("合法预设应返回非空报告")
	}
	id, err := ResolveShowSchemePreset(preset)
	if err != nil {
		t.Fatalf("成功路径上的预设应可解析: %q: %v", preset, err)
	}
	if !report.OK {
		t.Fatalf("内置预设应通过校验: %#v", report)
	}
	assertSchemeValidationHonesty(t, report)
	text := FormatSchemeValidationText(report)
	assertValidateSchemeHonestyOutput(t, text)

	if !diag.Valid || diag.SchemePath != SchemeDiffPresetPath(id) || diag.SchemeID != id {
		t.Fatalf("预设诊断 = %#v", diag)
	}
	if diag.SourceSHA256 != report.SourceSHA256 {
		t.Fatalf("诊断源哈希 = %s", diag.SourceSHA256)
	}
	if diag.OutputMarking != "simulated" || diag.ScientificStatus != "unverified" ||
		diag.SatReq007 != SatReq007NotSatisfied || diag.StageF != StageFNotMet {
		t.Fatalf("诊断诚实边界 = %#v", diag)
	}
	body, formatErr := FormatSchemeValidationDiagnosticJSON(diag)
	if formatErr != nil {
		t.Fatal(formatErr)
	}
	assertValidateSchemeHonestyJSON(t, body)
}

func assertValidateSchemeHonestyOutput(t *testing.T, text string) {
	t.Helper()
	for _, want := range []string{
		"simulated",
		"unverified",
		"SAT-REQ-007",
		"not_satisfied",
		"Stage F",
		"not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("文本缺少 %q\n%s", want, text)
		}
	}
}

func assertValidateSchemeHonestyJSON(t *testing.T, body []byte) {
	t.Helper()
	var parsed SchemeValidationDiagnostic
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("诊断 JSON 无法解析: %v\n%s", err, body)
	}
	if parsed.OutputMarking != core.OutputMarkingSimulated ||
		parsed.ScientificStatus != core.ScientificStatusUnverified ||
		parsed.SatReq007 != SatReq007NotSatisfied ||
		parsed.StageF != StageFNotMet {
		t.Fatalf("诊断 JSON 诚实字段 = %#v", parsed)
	}
	raw := string(body)
	for _, want := range []string{
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
	} {
		if !strings.Contains(raw, want) {
			t.Fatalf("诊断 JSON 缺少 %q\n%s", want, body)
		}
	}
}
