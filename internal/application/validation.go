package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// ValidationInput 是一份已经写下的方案。
// 验证清单只抄这次运行已经发表的量，不另造参考测量、误差或不确定度。
type ValidationInput struct {
	Scheme       core.Scheme
	SourceSHA256 string
}

// FormatValidationRecord 发表 SAT-REQ-007 的台账。
// 它不计算残差，不把仿真写成测量，也不把已登记文献升成校准集或独立验证集。
// 科学状态保持 unverified。sat_req_007 写成 not_satisfied，阶段 F 退出条件写成 not_met。
// 发表路径使用 DefaultPorts 的三份第一方内核。
func FormatValidationRecord(inputs []ValidationInput) (string, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return "", err
	}
	return FormatValidationRecordWithPorts(inputs, ports)
}

// FormatValidationRecordWithPorts 用调用方给出的内核端口发表验证台账。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份台账。
func FormatValidationRecordWithPorts(inputs []ValidationInput, ports Ports) (string, error) {
	if err := requirePorts(ports); err != nil {
		return "", err
	}
	if len(inputs) == 0 {
		return "", &core.InputError{Path: "scheme", Reason: "至少需要一份已经写下的方案"}
	}
	seen := map[string]struct{}{}
	results := make([]Result, 0, len(inputs))
	for _, input := range inputs {
		if _, ok := seen[input.Scheme.ID]; ok {
			return "", &core.InputError{Path: "scheme_id", Reason: "同一份验证清单里方案不能重复"}
		}
		seen[input.Scheme.ID] = struct{}{}
		result, err := RunWithPorts(input.Scheme, input.SourceSHA256, ports)
		if err != nil {
			return "", err
		}
		results = append(results, result)
	}
	rows := 0
	for _, result := range results {
		rows += len(inventoryRows(result))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "indigit-sat validation-record\n")
	fmt.Fprintf(&b, "role: validation_inventory\n")
	fmt.Fprintf(&b, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(&b, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(&b, "sat_req_007: not_satisfied\n")
	fmt.Fprintf(&b, "stage_f_exit: not_met\n")
	fmt.Fprintf(&b, "accuracy_gate: pending_owner_and_domain_review\n")
	fmt.Fprintf(&b, "calibration_source_role: separate\n")
	fmt.Fprintf(&b, "validation_source_role: separate\n")
	fmt.Fprintf(&b, "calibration_source: missing\n")
	fmt.Fprintf(&b, "validation_source: missing\n")
	fmt.Fprintf(&b, "calibration_set: none\n")
	fmt.Fprintf(&b, "independent_validation_set: none\n")
	fmt.Fprintf(&b, "literature_role: input\n")
	fmt.Fprintf(&b, "registered_literature: not_promoted\n")
	fmt.Fprintf(&b, "reference_measurement: missing\n")
	fmt.Fprintf(&b, "error: missing\n")
	fmt.Fprintf(&b, "uncertainty: missing\n")
	fmt.Fprintf(&b, "simulated_as_measurement: false\n")
	fmt.Fprintf(&b, "simulated_as_validation_reference: false\n")
	fmt.Fprintf(&b, "optional_eclipse_reference: not_a_validation_reference\n")
	fmt.Fprintf(&b, "time_refinement: not_a_validation_error\n")
	fmt.Fprintf(&b, "authorized_factors: unchanged\n")
	fmt.Fprintf(&b, "energy_ledger: not_rewritten\n")
	fmt.Fprintf(&b, "orbit_inputs: not_rewritten\n")
	fmt.Fprintf(&b, "scheme_count: %d\n", len(results))
	fmt.Fprintf(&b, "quantity_count: %d\n", rows)
	fmt.Fprintf(&b, "note: 这是 SAT-REQ-007 的验证台账，不是科学验收。模型输出仍是 simulated，科学状态仍是 unverified。参考测量、误差和不确定度保持 missing。校准来源与验证来源分开，两侧都缺失。已登记文献仍是 input，不升为校准集或独立验证集。仿真结果不写成测量，也不当作参考。可选地影参考不是验证参考。时间细化的绝对差不是本条的误差。精度门仍等所有者与领域评审。授权因素仍是三十项。能量账和轨道输入不改写。同一已发表量若同时出现在对照表和能量账，两行都抄原文。阶段 F 的退出条件未达成。\n")
	for _, result := range results {
		writeValidationScheme(&b, result)
	}
	return b.String(), nil
}

func writeValidationScheme(b *strings.Builder, result Result) {
	fmt.Fprintf(b, "indigit-sat validation-scheme\n")
	fmt.Fprintf(b, "scheme_id: %s\n", result.SchemeID)
	fmt.Fprintf(b, "frozen_identity: sha256:%s\n", result.FrozenIdentity)
	fmt.Fprintf(b, "source_sha256: sha256:%s\n", result.SourceSHA256)
	fmt.Fprintf(b, "scientific_status: %s\n", result.ScientificStatus)
	fmt.Fprintf(b, "output_marking: %s\n", result.OutputMarking)
	fmt.Fprintf(b, "node_kind: %s\n", result.NodeKind)
	fmt.Fprintf(b, "column\tgroup\tquantity\tunit\tmodel_output\toutput_marking\tscientific_status\treference_measurement\terror\tuncertainty\tcalibration_source\tvalidation_source\n")
	for _, row := range inventoryRows(result) {
		fmt.Fprintf(b, "inventory\t%s\t%s\t%s\t%s\t%s\t%s\tmissing\tmissing\tmissing\tmissing\tmissing\n",
			row.group, row.name, row.unit, row.modelOutput, row.marking, result.ScientificStatus)
	}
}

type inventoryLine struct {
	group       string
	name        string
	unit        string
	modelOutput string
	marking     string
}

func inventoryRows(result Result) []inventoryLine {
	rows := make([]inventoryLine, 0, len(result.Values)+len(result.Auxiliary)+len(result.Ledger.Terms)+len(result.Eclipse.Terms)+1)
	for _, row := range result.Values {
		rows = append(rows, markedLine("value", row))
	}
	for _, row := range result.Auxiliary {
		rows = append(rows, markedLine("auxiliary", row))
	}
	for _, row := range result.Ledger.Terms {
		rows = append(rows, inventoryLine{
			group:       "ledger",
			name:        row.Name,
			unit:        row.Unit,
			modelOutput: cell(row.Present, row.Value),
			marking:     row.Marking,
		})
	}
	for _, row := range result.Eclipse.Terms {
		rows = append(rows, inventoryLine{
			group:       "eclipse_energy",
			name:        row.Name,
			unit:        row.Unit,
			modelOutput: cell(row.Present, row.Value),
			marking:     row.Marking,
		})
	}
	rows = append(rows, inventoryLine{
		group:       "eclipse_verdict",
		name:        "eclipse_verdict",
		unit:        "label",
		modelOutput: result.Eclipse.Verdict,
		marking:     core.OutputMarkingSimulated,
	})
	return rows
}

func markedLine(group string, row Marked) inventoryLine {
	return inventoryLine{
		group:       group,
		name:        row.Name,
		unit:        row.Unit,
		modelOutput: cell(row.Present, row.Value),
		marking:     row.Marking,
	}
}
