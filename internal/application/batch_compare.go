package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	MaxBatchCompareSchemes = 20
	batchCompareHeadline   = "indigit-sat batch-compare"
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
		Honesty:          defaultReportHonesty(reportHonestyLead + "这些数字不是测量，也不是独立验证参考。缺失保持缺失。这是中立工程权衡表，不排名，不写推荐方案，也不另作判定。"),
		Notes: []string{
			"这是多方案横向权衡表，不是单因素对照，也不是方案差值。",
			"输入顺序按调用方给出的顺序原样保留。每份方案走现有 Run，不改源文件。",
			"光照、地影、发电、功率裕度、地影结论和温度包络只抄该方案 Run 已经发表的量。",
		},
	}, nil
}
