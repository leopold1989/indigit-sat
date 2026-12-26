package application

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
)

// DiagnoseSchemePreset 只读校验一套内置嵌入预设，并给出 --format json 诊断。
// scheme_path 写成 preset:<规范名>。未知预设返回可读 *core.InputError。
func DiagnoseSchemePreset(preset string) (SchemeValidationDiagnostic, error) {
	id, raw, err := loadValidatePresetBytes(preset)
	if err != nil {
		return SchemeValidationDiagnostic{}, err
	}
	return diagnoseSchemeBytes(SchemeDiffPresetPath(id), raw), nil
}

// DiagnoseSchemeFile 只读校验一份方案，并给出 --format json 诊断。
// 文件不存在或无法读取时仍返回完整诊断，不返回 error。
func DiagnoseSchemeFile(path string) SchemeValidationDiagnostic {
	diag := newSchemeValidationDiagnostic(path)
	if strings.TrimSpace(path) == "" {
		diag.Error = "scheme: 路径不能为空"
		diag.ReadFailed = true
		return diag
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		diag.ReadFailed = true
		if os.IsNotExist(err) {
			diag.Error = "scheme: 文件不存在"
			return diag
		}
		diag.Error = "scheme: 无法读取方案文件"
		return diag
	}
	return diagnoseSchemeBytes(path, raw)
}

// FormatSchemeValidationDiagnosticJSON 写出确定性缩进 JSON。末尾保留换行。
func FormatSchemeValidationDiagnosticJSON(diag SchemeValidationDiagnostic) ([]byte, error) {
	return encodeReportJSONBytes(diag)
}

func loadValidatePresetBytes(preset string) (string, []byte, error) {
	id, err := ResolveShowSchemePreset(preset)
	if err != nil {
		return "", nil, err
	}
	raw, err := schemes.PresetBytes(id)
	if err != nil {
		return "", nil, err
	}
	return id, raw, nil
}

func newSchemeValidationDiagnostic(path string) SchemeValidationDiagnostic {
	honesty := defaultReportHonesty(schemeValidationHonestyNote)
	return SchemeValidationDiagnostic{
		SchemePath:       path,
		OutputMarking:    honesty.OutputMarking,
		ScientificStatus: honesty.ScientificStatus,
		SatReq007:        honesty.SatReq007,
		StageF:           honesty.StageF,
	}
}

func diagnoseSchemeBytes(path string, raw []byte) SchemeValidationDiagnostic {
	diag := newSchemeValidationDiagnostic(path)
	report := ValidateSchemeBytes(raw)
	diag.SourceSHA256 = report.SourceSHA256
	diag.SchemeID = schemeValidationID(report, raw)
	diag.Valid = report.OK
	if !report.OK {
		diag.Error = schemeValidationErrorText(report)
	}
	return diag
}

func schemeValidationID(report *SchemeValidationReport, raw []byte) string {
	if report != nil && report.Summary != nil && report.Summary.SchemeID != "" {
		return report.Summary.SchemeID
	}
	var peek struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &peek); err != nil {
		return ""
	}
	return strings.TrimSpace(peek.ID)
}

func schemeValidationErrorText(report *SchemeValidationReport) string {
	if report == nil || len(report.Errors) == 0 {
		return "校验未通过"
	}
	parts := make([]string, 0, len(report.Errors))
	for _, issue := range report.Errors {
		path := emptyAsMissing(issue.Path)
		if issue.Reason == "" {
			parts = append(parts, path)
			continue
		}
		parts = append(parts, path+": "+issue.Reason)
	}
	return strings.Join(parts, "; ")
}
