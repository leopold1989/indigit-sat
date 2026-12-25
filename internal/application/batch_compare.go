package application

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

const (
	MaxBatchCompareSchemes = 20
	batchCompareHeadline   = "indigit-sat batch-compare"
	batchCompareMissing    = "missing"
)

// BatchSchemeInput 是一份已经冻结的方案，配上源文件哈希和可选标签。
// 批量权衡按输入顺序保留这些方案，不改源文件，也不另写求解器。
type BatchSchemeInput struct {
	Scheme       core.Scheme
	SourceSHA256 string
	Label        string
}

// BatchCompareRow 是一份方案上已经由 Run 发表的核心量。
// 格子是六位小数或 missing。温度包络只抄已发表的开尔文值。
type BatchCompareRow struct {
	Index                         int    `json:"index"`
	Label                         string `json:"label"`
	SchemeID                      string `json:"scheme_id"`
	SchemeName                    string `json:"scheme_name"`
	SourceSHA256                  string `json:"source_sha256"`
	FrozenIdentity                string `json:"frozen_identity"`
	AltitudeM                     string `json:"altitude_m"`
	LTANHours                     string `json:"ltan_hours"`
	IlluminationSunlitFraction    string `json:"illumination_sunlit_fraction"`
	EclipseDurationS              string `json:"eclipse_duration_s"`
	ArrayGenerationW              string `json:"array_generation_w"`
	BusLoadW                      string `json:"bus_load_w"`
	PowerMarginW                  string `json:"power_margin_w"`
	EclipseVerdict                string `json:"eclipse_verdict"`
	BodyTemperatureEnvelopeLowK   string `json:"body_temperature_envelope_low_k"`
	BodyTemperatureEnvelopeHighK  string `json:"body_temperature_envelope_high_k"`
	ArrayTemperatureEnvelopeLowK  string `json:"array_temperature_envelope_low_k"`
	ArrayTemperatureEnvelopeHighK string `json:"array_temperature_envelope_high_k"`
}

// BatchCompareReport 是多份冻结方案的中立工程权衡表。
// 数值只抄各方案 Run 已经发表的结果，不排名，也不写成通过或失败。
type BatchCompareReport struct {
	Headline         string            `json:"headline"`
	ModelID          string            `json:"model_id"`
	ScientificStatus string            `json:"scientific_status"`
	OutputMarking    string            `json:"output_marking"`
	NodeKind         string            `json:"node_kind"`
	SchemeCount      int               `json:"scheme_count"`
	Rows             []BatchCompareRow `json:"rows"`
	Honesty          ReportHonesty     `json:"honesty"`
	Notes            []string          `json:"notes"`
}

// RunBatchCompare 对两份及以上冻结方案做横向权衡汇总。
// 每份方案都走现有 Run 与内核端口。任一方案失败都不返回半份报告。
func RunBatchCompare(inputs []BatchSchemeInput) (BatchCompareReport, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return BatchCompareReport{}, err
	}
	return RunBatchCompareWithPorts(inputs, ports)
}

// RunBatchCompareWithPorts 用调用方给出的内核端口做多方案权衡汇总。
// 每份方案都走 RunWithPorts。任一方案失败都不返回半份报告。
func RunBatchCompareWithPorts(inputs []BatchSchemeInput, ports Ports) (BatchCompareReport, error) {
	if err := validateBatchCompareInputs(inputs); err != nil {
		return BatchCompareReport{}, err
	}
	if err := requirePorts(ports); err != nil {
		return BatchCompareReport{}, err
	}

	rows := make([]BatchCompareRow, 0, len(inputs))
	var modelID string
	var nodeKind string
	for i, input := range inputs {
		result, err := RunWithPorts(input.Scheme, input.SourceSHA256, ports)
		if err != nil {
			return BatchCompareReport{}, fmt.Errorf("第 %d 份方案 %s 估算未完成: %w", i+1, batchSchemeRef(input), err)
		}
		row, err := batchCompareRowFromResult(i, input, result)
		if err != nil {
			return BatchCompareReport{}, fmt.Errorf("第 %d 份方案 %s 发表量不完整: %w", i+1, batchSchemeRef(input), err)
		}
		if i == 0 {
			modelID = result.ModelID
			nodeKind = result.NodeKind
		}
		rows = append(rows, row)
	}
	if modelID == "" {
		modelID = core.EstimateModelID
	}
	return BatchCompareReport{
		Headline:         batchCompareHeadline,
		ModelID:          modelID,
		ScientificStatus: core.ScientificStatusUnverified,
		OutputMarking:    core.OutputMarkingSimulated,
		NodeKind:         nodeKind,
		SchemeCount:      len(rows),
		Rows:             rows,
		Honesty: ReportHonesty{
			OutputMarking:    core.OutputMarkingSimulated,
			ScientificStatus: core.ScientificStatusUnverified,
			SatReq007:        SatReq007NotSatisfied,
			StageF:           StageFNotMet,
			Note:             "计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些数字不是测量，也不是独立验证参考。缺失保持缺失。这是中立工程权衡表，不排名，不写推荐方案，也不另作判定。",
		},
		Notes: []string{
			"这是多方案横向权衡表，不是单因素对照，也不是方案差值。",
			"输入顺序按调用方给出的顺序原样保留。每份方案走现有 Run，不改源文件。",
			"光照、地影、发电、功率裕度、地影结论和温度包络只抄该方案 Run 已经发表的量。",
		},
	}, nil
}

func validateBatchCompareInputs(inputs []BatchSchemeInput) error {
	if len(inputs) < 2 {
		return &core.InputError{Path: "scheme", Reason: "至少需要两份方案"}
	}
	if len(inputs) > MaxBatchCompareSchemes {
		return &core.InputError{Path: "scheme", Reason: fmt.Sprintf("方案数 %d 超过上限 %d", len(inputs), MaxBatchCompareSchemes)}
	}
	for i, input := range inputs {
		if !validSourceSHA256(input.SourceSHA256) {
			return &core.InputError{Path: fmt.Sprintf("scheme[%d].source_sha256", i), Reason: "必须是 64 位十六进制"}
		}
	}
	return nil
}

func validSourceSHA256(hash string) bool {
	if len(hash) != 64 {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil
}

func batchSchemeRef(input BatchSchemeInput) string {
	if input.Scheme.ID != "" {
		return input.Scheme.ID
	}
	if input.Label != "" {
		return input.Label
	}
	return "未命名方案"
}

func batchCompareRowFromResult(index int, input BatchSchemeInput, result Result) (BatchCompareRow, error) {
	altitude, err := publishedMarked(result.Values, "orbit_altitude_m")
	if err != nil {
		return BatchCompareRow{}, err
	}
	ltan, err := publishedMarked(result.Values, "nodal_local_time_h")
	if err != nil {
		return BatchCompareRow{}, err
	}
	sunlit, err := publishedMarked(result.Values, "illumination_sunlit_fraction")
	if err != nil {
		return BatchCompareRow{}, err
	}
	eclipse, err := publishedMarked(result.Values, "eclipse_duration_s")
	if err != nil {
		return BatchCompareRow{}, err
	}
	generation, err := publishedLedger(result.Ledger, "array_generation_w")
	if err != nil {
		return BatchCompareRow{}, err
	}
	busLoad, err := publishedMarked(result.Auxiliary, "bus_load_w")
	if err != nil {
		return BatchCompareRow{}, err
	}
	margin, err := publishedMarked(result.Values, "power_margin_w")
	if err != nil {
		return BatchCompareRow{}, err
	}
	bodyLow, err := publishedMarked(result.Values, ledger.NameBodyTemperatureLow)
	if err != nil {
		return BatchCompareRow{}, err
	}
	bodyHigh, err := publishedMarked(result.Values, ledger.NameBodyTemperatureHigh)
	if err != nil {
		return BatchCompareRow{}, err
	}
	arrayLow, err := publishedMarked(result.Values, ledger.NameArrayTemperatureLow)
	if err != nil {
		return BatchCompareRow{}, err
	}
	arrayHigh, err := publishedMarked(result.Values, ledger.NameArrayTemperatureHigh)
	if err != nil {
		return BatchCompareRow{}, err
	}
	verdict := result.Eclipse.Verdict
	if verdict == "" {
		verdict = batchCompareMissing
	}
	label := input.Label
	if label == "" {
		label = input.Scheme.ID
	}
	return BatchCompareRow{
		Index:                         index,
		Label:                         label,
		SchemeID:                      result.SchemeID,
		SchemeName:                    input.Scheme.Name,
		SourceSHA256:                  "sha256:" + input.SourceSHA256,
		FrozenIdentity:                "sha256:" + result.FrozenIdentity,
		AltitudeM:                     altitude,
		LTANHours:                     ltan,
		IlluminationSunlitFraction:    sunlit,
		EclipseDurationS:              eclipse,
		ArrayGenerationW:              generation,
		BusLoadW:                      busLoad,
		PowerMarginW:                  margin,
		EclipseVerdict:                verdict,
		BodyTemperatureEnvelopeLowK:   bodyLow,
		BodyTemperatureEnvelopeHighK:  bodyHigh,
		ArrayTemperatureEnvelopeLowK:  arrayLow,
		ArrayTemperatureEnvelopeHighK: arrayHigh,
	}, nil
}

// FormatBatchCompareReport 按格式写出多方案权衡报告。未知格式拒绝。
func FormatBatchCompareReport(report BatchCompareReport, format string) (string, error) {
	switch format {
	case ReportFormatMarkdown, "":
		return FormatBatchCompareReportMarkdown(report), nil
	case ReportFormatJSON:
		return FormatBatchCompareReportJSON(report)
	case ReportFormatCSV:
		return FormatBatchCompareReportCSV(report)
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 markdown、json 或 csv"}
	}
}

// FormatBatchCompareReportMarkdown 写出简洁的中文工程表。
func FormatBatchCompareReportMarkdown(report BatchCompareReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 多方案权衡汇总\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", report.Headline)
	fmt.Fprintf(&b, "- 模型: `%s`\n", report.ModelID)
	fmt.Fprintf(&b, "- 科学状态: `%s`\n", report.ScientificStatus)
	fmt.Fprintf(&b, "- 输出标记: `%s`\n", report.OutputMarking)
	fmt.Fprintf(&b, "- 节点地方时: `%s`\n", report.NodeKind)
	fmt.Fprintf(&b, "- 方案数: %d\n\n", report.SchemeCount)

	fmt.Fprintf(&b, "## 方案身份\n\n")
	fmt.Fprintf(&b, "| # | 标签 | 方案编号 | 方案名称 | 冻结身份 | 源 SHA-256 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|\n")
	for _, row := range report.Rows {
		fmt.Fprintf(&b, "| %d | `%s` | `%s` | %s | `%s` | `%s` |\n",
			row.Index, row.Label, row.SchemeID, row.SchemeName, row.FrozenIdentity, row.SourceSHA256)
	}
	fmt.Fprintf(&b, "\n")

	fmt.Fprintf(&b, "## 权衡表\n\n")
	fmt.Fprintf(&b, "| # | 方案编号 | 高度 m | LTAN h | 日照分数 | 地影时长 s | 发电 W | 母线负载 W | 功率裕度 W | 地影结论 | 本体低 K | 本体高 K | 帆板低 K | 帆板高 K |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, row := range report.Rows {
		fmt.Fprintf(&b, "| %d | `%s` | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
			row.Index,
			row.SchemeID,
			row.AltitudeM,
			row.LTANHours,
			row.IlluminationSunlitFraction,
			row.EclipseDurationS,
			row.ArrayGenerationW,
			row.BusLoadW,
			row.PowerMarginW,
			row.EclipseVerdict,
			row.BodyTemperatureEnvelopeLowK,
			row.BodyTemperatureEnvelopeHighK,
			row.ArrayTemperatureEnvelopeLowK,
			row.ArrayTemperatureEnvelopeHighK,
		)
	}
	fmt.Fprintf(&b, "\n")

	fmt.Fprintf(&b, "## 诚实与边界\n\n")
	fmt.Fprintf(&b, "- output_marking: %s\n", report.Honesty.OutputMarking)
	fmt.Fprintf(&b, "- scientific_status: %s\n", report.Honesty.ScientificStatus)
	fmt.Fprintf(&b, "- SAT-REQ-007: %s\n", report.Honesty.SatReq007)
	fmt.Fprintf(&b, "- Stage F: %s\n", report.Honesty.StageF)
	fmt.Fprintf(&b, "- %s\n", report.Honesty.Note)
	if len(report.Notes) > 0 {
		fmt.Fprintf(&b, "\n## 权衡说明\n\n")
		for _, note := range report.Notes {
			fmt.Fprintf(&b, "- %s\n", note)
		}
	}
	return b.String()
}

// FormatBatchCompareReportCSV 用标准库 encoding/csv 写出权衡表。
// 每一行都带诚实列，缺值保持 missing。
func FormatBatchCompareReportCSV(report BatchCompareReport) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{
		"index",
		"label",
		"scheme_id",
		"scheme_name",
		"source_sha256",
		"frozen_identity",
		"altitude_m",
		"ltan_hours",
		"illumination_sunlit_fraction",
		"eclipse_duration_s",
		"array_generation_w",
		"bus_load_w",
		"power_margin_w",
		"eclipse_verdict",
		"body_temperature_envelope_low_k",
		"body_temperature_envelope_high_k",
		"array_temperature_envelope_low_k",
		"array_temperature_envelope_high_k",
		"output_marking",
		"scientific_status",
		"sat_req_007",
		"stage_f",
	}
	if err := w.Write(header); err != nil {
		return "", err
	}
	for _, row := range report.Rows {
		record := []string{
			fmt.Sprintf("%d", row.Index),
			row.Label,
			row.SchemeID,
			row.SchemeName,
			row.SourceSHA256,
			row.FrozenIdentity,
			row.AltitudeM,
			row.LTANHours,
			row.IlluminationSunlitFraction,
			row.EclipseDurationS,
			row.ArrayGenerationW,
			row.BusLoadW,
			row.PowerMarginW,
			row.EclipseVerdict,
			row.BodyTemperatureEnvelopeLowK,
			row.BodyTemperatureEnvelopeHighK,
			row.ArrayTemperatureEnvelopeLowK,
			row.ArrayTemperatureEnvelopeHighK,
			report.Honesty.OutputMarking,
			report.Honesty.ScientificStatus,
			report.Honesty.SatReq007,
			report.Honesty.StageF,
		}
		if err := w.Write(record); err != nil {
			return "", err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// FormatBatchCompareReportJSON 写出确定性 JSON。字段顺序由结构体决定。
func FormatBatchCompareReportJSON(report BatchCompareReport) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report); err != nil {
		return "", err
	}
	return buf.String(), nil
}
