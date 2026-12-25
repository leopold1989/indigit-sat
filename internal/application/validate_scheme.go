package application

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const schemeValidationHeadline = "indigit-sat validate"

const schemeValidationHonestyNote = "校验通过只代表输入格式与工程约束成立，不是科学验收。" + reportHonestyLead + "这些核对不是测量，也不是独立验证参考。本命令不执行完整仿真。"

// SchemeValidationIssue 是一条结构或字段诊断。Path 与 Reason 来自既有解析或 Validate。
type SchemeValidationIssue struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// SchemeValidationSummary 是校验通过后的关键输入摘要。数值只抄已经读入的方案字段。
// 母线负载在日照负载与地影负载相同时等于该输入；两段不同时保持 missing，因为合成需要已发表日照分数，本命令不执行仿真。
type SchemeValidationSummary struct {
	SchemeID                string  `json:"scheme_id"`
	Name                    string  `json:"name"`
	AltitudeM               float64 `json:"altitude_m"`
	LTANHours               float64 `json:"ltan_h"`
	NodeKind                string  `json:"node_kind"`
	SunlitLoadW             float64 `json:"sunlit_load_w"`
	EclipseLoadW            float64 `json:"eclipse_load_w"`
	BusLoadW                string  `json:"bus_load_w"`
	ArrayCount              int     `json:"array_count"`
	ArrayAreaM2             float64 `json:"array_area_m2"`
	BatteryCapacityJ        float64 `json:"battery_capacity_j"`
	BatteryUsableFraction   float64 `json:"battery_usable_fraction"`
	BatteryChargeEfficiency float64 `json:"battery_charge_discharge_efficiency"`
}

// SchemeValidationReport 是一份方案 JSON 的只读结构校验报告。
// 不含时间戳、主机名或绝对磁盘路径。
type SchemeValidationReport struct {
	Command        string                   `json:"command"`
	OK             bool                     `json:"ok"`
	SourceSHA256   string                   `json:"source_sha256"`
	FrozenIdentity string                   `json:"frozen_identity,omitempty"`
	Summary        *SchemeValidationSummary `json:"summary,omitempty"`
	Errors         []SchemeValidationIssue  `json:"errors"`
	Honesty        ReportHonesty            `json:"honesty"`
}

// SchemeValidationDiagnostic 是 --format json 的结构化诊断。
// 字段按议题合同排列。文件读不到时省略 source_sha256；解析不到方案 ID 时省略 scheme_id。
type SchemeValidationDiagnostic struct {
	Valid            bool   `json:"valid"`
	SchemePath       string `json:"scheme_path"`
	SchemeID         string `json:"scheme_id,omitempty"`
	SourceSHA256     string `json:"source_sha256,omitempty"`
	Error            string `json:"error,omitempty"`
	OutputMarking    string `json:"output_marking"`
	ScientificStatus string `json:"scientific_status"`
	SatReq007        string `json:"sat_req_007"`
	StageF           string `json:"stage_f"`
	ReadFailed       bool   `json:"-"`
}

// ValidateSchemeFile 只读校验一份方案 JSON。
// 文件不存在或无法读取时返回 error。解析或 Validate 失败时仍返回 OK: false 的完整报告。
func ValidateSchemeFile(path string) (*SchemeValidationReport, error) {
	raw, err := readSchemeJSONFile(path, "scheme")
	if err != nil {
		return nil, err
	}
	return ValidateSchemeBytes(raw), nil
}

// ValidateSchemePreset 只读校验一套内置嵌入预设。
// 预设名必须是 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am。
// 未知预设返回可读 *core.InputError。从嵌入字节校验，不依赖当前工作目录。
// 复用 ValidateSchemeBytes：解码、core.Validate、源 SHA-256、冻结身份与诚实边界。
func ValidateSchemePreset(preset string) (*SchemeValidationReport, error) {
	_, raw, err := loadValidatePresetBytes(preset)
	if err != nil {
		return nil, err
	}
	return ValidateSchemeBytes(raw), nil
}

// ValidateSchemeBytes 按源字节做只读校验，便于测试。不写文件，也不执行仿真。
func ValidateSchemeBytes(raw []byte) *SchemeValidationReport {
	report := &SchemeValidationReport{
		Command:      schemeValidationHeadline,
		SourceSHA256: prefixedSHA256(core.HashBytes(raw)),
		Errors:       []SchemeValidationIssue{},
		Honesty:      defaultReportHonesty(schemeValidationHonestyNote),
	}
	scheme, err := schemejson.Decode(raw)
	if err != nil {
		report.OK = false
		report.Errors = []SchemeValidationIssue{schemeValidationIssueFromError(err)}
		return report
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		report.OK = false
		report.Errors = []SchemeValidationIssue{{
			Path:   "scheme",
			Reason: "无法计算冻结身份",
		}}
		return report
	}
	report.OK = true
	report.FrozenIdentity = prefixedSHA256(identity)
	report.Summary = summarizeValidatedScheme(scheme)
	return report
}

// FormatSchemeValidationText 写出确定性中文文本。末尾保留换行。
func FormatSchemeValidationText(report *SchemeValidationReport) string {
	if report == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 方案校验\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", report.Command)
	fmt.Fprintf(&b, "- 总体: %s\n", reportOverallWord(report.OK))
	fmt.Fprintf(&b, "- source_sha256: `%s`\n", emptyAsMissing(report.SourceSHA256))
	if report.OK && report.Summary != nil {
		s := report.Summary
		fmt.Fprintf(&b, "- 方案 ID: `%s`\n", s.SchemeID)
		fmt.Fprintf(&b, "- 名称: %s\n", s.Name)
		fmt.Fprintf(&b, "- 轨道高度: %s m\n", formatSchemeNumber(s.AltitudeM))
		fmt.Fprintf(&b, "- 升交点地方时 LTAN: %s h\n", formatSchemeNumber(s.LTANHours))
		fmt.Fprintf(&b, "- node_kind: `%s`\n", s.NodeKind)
		fmt.Fprintf(&b, "- 日照负载: %s W\n", formatSchemeNumber(s.SunlitLoadW))
		fmt.Fprintf(&b, "- 地影负载: %s W\n", formatSchemeNumber(s.EclipseLoadW))
		fmt.Fprintf(&b, "- 母线负载: %s\n", formatBusLoadText(s.BusLoadW))
		fmt.Fprintf(&b, "- 帆板数量: %d\n", s.ArrayCount)
		fmt.Fprintf(&b, "- 帆板平面面积合计: %s m²\n", formatSchemeNumber(s.ArrayAreaM2))
		fmt.Fprintf(&b, "- 蓄电池容量: %s J\n", formatSchemeNumber(s.BatteryCapacityJ))
		fmt.Fprintf(&b, "- 蓄电池可用比例: %s\n", formatSchemeNumber(s.BatteryUsableFraction))
		fmt.Fprintf(&b, "- 蓄电池充放电效率: %s\n", formatSchemeNumber(s.BatteryChargeEfficiency))
		fmt.Fprintf(&b, "- frozen_identity: `%s`\n", emptyAsMissing(report.FrozenIdentity))
	} else {
		fmt.Fprintf(&b, "- frozen_identity: missing\n")
	}
	fmt.Fprintf(&b, "\n## 诊断\n\n")
	if len(report.Errors) == 0 {
		fmt.Fprintf(&b, "- 无\n")
	} else {
		for _, issue := range report.Errors {
			fmt.Fprintf(&b, "- `%s`: %s\n", emptyAsMissing(issue.Path), issue.Reason)
		}
	}
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, report.Honesty)
	fmt.Fprintf(&b, "\n校验通过只代表输入格式与工程约束成立，不是科学验收。\n")
	fmt.Fprintf(&b, "本报告不含时间戳、主机名或绝对磁盘路径。\n")
	return b.String()
}

// FormatSchemeValidationJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
// 该入口保留既有报告结构，供内部复算；命令行 --format json 使用 FormatSchemeValidationDiagnosticJSON。
func FormatSchemeValidationJSON(report *SchemeValidationReport) ([]byte, error) {
	if report == nil {
		return nil, fmt.Errorf("校验报告为空")
	}
	return encodeReportJSONBytes(report)
}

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

func summarizeValidatedScheme(scheme core.Scheme) *SchemeValidationSummary {
	area := 0.0
	for _, array := range scheme.SolarArrays {
		area += array.WidthM * array.HeightM
	}
	sunlit := scheme.Assumptions.SunlitLoadW.Value
	eclipse := scheme.Assumptions.EclipseLoadW.Value
	bus := reportMissing
	if sunlit == eclipse {
		bus = formatSchemeNumber(sunlit)
	}
	return &SchemeValidationSummary{
		SchemeID:                scheme.ID,
		Name:                    scheme.Name,
		AltitudeM:               scheme.Orbit.AltitudeM.Value,
		LTANHours:               scheme.Orbit.NodalLocalTimeH.Value,
		NodeKind:                scheme.Orbit.NodalLocalTimeH.NodeKind,
		SunlitLoadW:             sunlit,
		EclipseLoadW:            eclipse,
		BusLoadW:                bus,
		ArrayCount:              len(scheme.SolarArrays),
		ArrayAreaM2:             area,
		BatteryCapacityJ:        scheme.Assumptions.Battery.EnergyCapacityJ.Value,
		BatteryUsableFraction:   scheme.Assumptions.Battery.UsableFraction.Value,
		BatteryChargeEfficiency: scheme.Assumptions.Battery.ChargeDischargeEfficiency.Value,
	}
}

func schemeValidationIssueFromError(err error) SchemeValidationIssue {
	var input *core.InputError
	if errors.As(err, &input) {
		return SchemeValidationIssue{Path: input.Path, Reason: input.Reason}
	}
	msg := err.Error()
	switch {
	case strings.HasPrefix(msg, "JSON 无法解析:"):
		reason := strings.TrimSpace(strings.TrimPrefix(msg, "JSON 无法解析:"))
		if reason == "" {
			reason = "JSON 无法解析"
		}
		return SchemeValidationIssue{Path: "json", Reason: reason}
	case msg == "JSON 含有多余内容":
		return SchemeValidationIssue{Path: "json", Reason: msg}
	default:
		return SchemeValidationIssue{Path: "json", Reason: msg}
	}
}

func formatSchemeNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func formatBusLoadText(bus string) string {
	if bus == "" || bus == reportMissing {
		return reportMissing
	}
	return bus + " W"
}
