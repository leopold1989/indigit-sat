package application

import (
	"fmt"
	"strconv"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	ReportFormatMarkdown = "markdown"
	ReportFormatMD       = "md"
	ReportFormatJSON     = "json"
	ReportFormatCSV      = "csv"
	ReportFormatText     = "text"

	DirectionIncrease  = "increase"
	DirectionDecrease  = "decrease"
	DirectionUnchanged = "unchanged"
	DirectionMissing   = "missing"

	SatReq007NotSatisfied = "not_satisfied"
	StageFNotMet          = "not_met"
)

// coreCompareQuantities 是方案对照报告里先列出的核心量。
// 数值只从已经发表的 Comparison 行抄出，不另算。
var coreCompareQuantities = []string{
	"illumination_sunlit_fraction",
	"eclipse_duration_s",
	"array_generation_w",
	"power_margin_w",
	"body_temperature_envelope_low_k",
	"body_temperature_envelope_high_k",
	"array_temperature_envelope_low_k",
	"array_temperature_envelope_high_k",
}

// CompareReport 是两份方案对照的可存档报告。
// 全部数值来自 Compare 已经发表的差值，不旁路求解。
type CompareReport struct {
	Headline         string                `json:"headline"`
	ModelID          string                `json:"model_id"`
	ScientificStatus string                `json:"scientific_status"`
	OutputMarking    string                `json:"output_marking"`
	NodeKind         string                `json:"node_kind"`
	DifferenceClass  string                `json:"difference_class"`
	SingleFactor     string                `json:"single_factor"`
	SchemeA          ReportScheme          `json:"scheme_a"`
	SchemeB          ReportScheme          `json:"scheme_b"`
	ChangedInputs    []ReportInputDiff     `json:"changed_inputs"`
	Core             []ReportQuantity      `json:"core"`
	Remaining        []ReportQuantity      `json:"remaining"`
	Auxiliary        []ReportQuantity      `json:"auxiliary"`
	Ledger           []ReportQuantity      `json:"ledger"`
	Eclipse          []ReportQuantity      `json:"eclipse_energy"`
	VerdictA         string                `json:"eclipse_verdict_a"`
	VerdictB         string                `json:"eclipse_verdict_b"`
	Unchanged        []string              `json:"unchanged_quantities"`
	Honesty          ReportHonesty         `json:"honesty"`
	Notes            []string              `json:"notes"`
	Sweeps           []CompareSweepSummary `json:"sweeps,omitempty"`
}

// ReportScheme 是报告里一份方案的冻结身份。
type ReportScheme struct {
	ID             string `json:"id"`
	FrozenIdentity string `json:"frozen_identity"`
	SourceSHA256   string `json:"source_sha256"`
}

// ReportInputDiff 是一项已经发表的输入差。缺一侧保持 missing。
type ReportInputDiff struct {
	Path    string `json:"path"`
	SchemeA string `json:"scheme_a"`
	SchemeB string `json:"scheme_b"`
}

// ReportQuantity 是对照表的一行。格子用已经发表的六位小数或 missing。
// Direction 只由已发表差值的符号决定。
type ReportQuantity struct {
	Name       string `json:"name"`
	Unit       string `json:"unit"`
	Marking    string `json:"marking"`
	SchemeA    string `json:"scheme_a"`
	SchemeB    string `json:"scheme_b"`
	Difference string `json:"difference"`
	Direction  string `json:"direction"`
}

// ReportHonesty 是报告必须带上的边界声明。
type ReportHonesty struct {
	OutputMarking    string `json:"output_marking"`
	ScientificStatus string `json:"scientific_status"`
	SatReq007        string `json:"sat_req_007"`
	StageF           string `json:"stage_f"`
	Note             string `json:"note"`
}

// BuildCompareReportWithPorts 用调用方给出的内核端口跑对照并构造报告。
// 空端口字段按既有契约立刻拒绝。数值仍只抄已经发表的对照，不另算。
func BuildCompareReportWithPorts(aScheme core.Scheme, aSourceSHA256 string, bScheme core.Scheme, bSourceSHA256 string, ports Ports) (CompareReport, error) {
	cmp, err := CompareWithPorts(aScheme, aSourceSHA256, bScheme, bSourceSHA256, ports)
	if err != nil {
		return CompareReport{}, err
	}
	return BuildCompareReport(aScheme, bScheme, cmp)
}

// BuildCompareReport 从已经跑完的对照构造报告。
// 它不调用求解器，只抄 Comparison 和方案叶子。
func BuildCompareReport(aScheme, bScheme core.Scheme, cmp Comparison) (CompareReport, error) {
	if cmp.A.FrozenIdentity == "" || cmp.B.FrozenIdentity == "" {
		return CompareReport{}, fmt.Errorf("对照缺少冻结身份")
	}
	left, err := leaves(aScheme)
	if err != nil {
		return CompareReport{}, err
	}
	right, err := leaves(bScheme)
	if err != nil {
		return CompareReport{}, err
	}
	changed := make([]ReportInputDiff, 0, len(cmp.Changed))
	for _, path := range cmp.Changed {
		changed = append(changed, ReportInputDiff{
			Path:    path,
			SchemeA: leafCell(left, path),
			SchemeB: leafCell(right, path),
		})
	}
	coreRows, remaining, err := splitCompareRows(cmp)
	if err != nil {
		return CompareReport{}, err
	}
	aux := make([]ReportQuantity, 0, len(cmp.Auxiliary))
	for _, row := range cmp.Auxiliary {
		aux = append(aux, quantityFromRow(row))
	}
	book := make([]ReportQuantity, 0, len(cmp.Ledger))
	for _, row := range cmp.Ledger {
		book = append(book, quantityFromLedger(row))
	}
	eclipse := make([]ReportQuantity, 0, len(cmp.Eclipse))
	for _, row := range cmp.Eclipse {
		eclipse = append(eclipse, quantityFromEclipse(row))
	}
	single := cmp.SingleFactor
	if single == "" {
		single = ClassNone
	}
	unchanged := append([]string{}, cmp.UnchangedQuantities...)
	if unchanged == nil {
		unchanged = []string{}
	}
	notes := append([]string{}, cmp.Notes...)
	return CompareReport{
		Headline:         "indigit-sat compare-report",
		ModelID:          coreModelID(cmp),
		ScientificStatus: core.ScientificStatusUnverified,
		OutputMarking:    core.OutputMarkingSimulated,
		NodeKind:         cmp.A.NodeKind,
		DifferenceClass:  cmp.Class,
		SingleFactor:     single,
		SchemeA: ReportScheme{
			ID:             cmp.A.SchemeID,
			FrozenIdentity: prefixedSHA256(cmp.A.FrozenIdentity),
			SourceSHA256:   prefixedSHA256(cmp.A.SourceSHA256),
		},
		SchemeB: ReportScheme{
			ID:             cmp.B.SchemeID,
			FrozenIdentity: prefixedSHA256(cmp.B.FrozenIdentity),
			SourceSHA256:   prefixedSHA256(cmp.B.SourceSHA256),
		},
		ChangedInputs: changed,
		Core:          coreRows,
		Remaining:     remaining,
		Auxiliary:     aux,
		Ledger:        book,
		Eclipse:       eclipse,
		VerdictA:      cmp.VerdictA,
		VerdictB:      cmp.VerdictB,
		Unchanged:     unchanged,
		Honesty:       defaultReportHonesty(reportHonestyLead + "这些数字不是测量，也不是独立验证参考。缺失保持缺失。差值为 0 的量写成不变。方向只由已发表差值的符号决定。"),
		Notes:         notes,
	}, nil
}

func coreModelID(cmp Comparison) string {
	if cmp.A.ModelID != "" {
		return cmp.A.ModelID
	}
	return core.EstimateModelID
}

func splitCompareRows(cmp Comparison) ([]ReportQuantity, []ReportQuantity, error) {
	index := map[string]ReportQuantity{}
	order := make([]string, 0, len(cmp.Rows)+len(cmp.Ledger))
	add := func(q ReportQuantity) {
		if _, ok := index[q.Name]; ok {
			return
		}
		index[q.Name] = q
		order = append(order, q.Name)
	}
	for _, row := range cmp.Rows {
		add(quantityFromRow(row))
	}
	for _, row := range cmp.Ledger {
		add(quantityFromLedger(row))
	}
	coreRows := make([]ReportQuantity, 0, len(coreCompareQuantities))
	seen := map[string]bool{}
	for _, name := range coreCompareQuantities {
		q, ok := index[name]
		if !ok {
			return nil, nil, fmt.Errorf("对照缺少核心量 %s", name)
		}
		coreRows = append(coreRows, q)
		seen[name] = true
	}
	remaining := make([]ReportQuantity, 0, len(order))
	for _, name := range order {
		if seen[name] {
			continue
		}
		remaining = append(remaining, index[name])
	}
	return coreRows, remaining, nil
}

func quantityFromRow(row Row) ReportQuantity {
	return publishedQuantity(row.Name, row.Unit, row.Marking, row.APresent, row.A, row.BPresent, row.B, row.DiffPresent, row.Diff)
}

func quantityFromLedger(row LedgerRow) ReportQuantity {
	return publishedQuantity(row.Name, row.Unit, row.Marking, row.APresent, row.A, row.BPresent, row.B, row.DiffPresent, row.Diff)
}

func quantityFromEclipse(row EclipseRow) ReportQuantity {
	return publishedQuantity(row.Name, row.Unit, row.Marking, row.APresent, row.A, row.BPresent, row.B, row.DiffPresent, row.Diff)
}

func publishedQuantity(name, unit, marking string, aPresent bool, a float64, bPresent bool, b float64, diffPresent bool, diff float64) ReportQuantity {
	return ReportQuantity{
		Name:       name,
		Unit:       unit,
		Marking:    marking,
		SchemeA:    cell(aPresent, a),
		SchemeB:    cell(bPresent, b),
		Difference: cell(diffPresent, diff),
		Direction:  directionFromPublishedDiff(diffPresent, diff),
	}
}

// directionFromPublishedDiff 只读取已经发表的差值符号。
// 差值缺失时方向也是 missing。差值为 0 时写成 unchanged。
func directionFromPublishedDiff(diffPresent bool, diff float64) string {
	if !diffPresent {
		return DirectionMissing
	}
	switch {
	case diff > 0:
		return DirectionIncrease
	case diff < 0:
		return DirectionDecrease
	default:
		return DirectionUnchanged
	}
}

func leafCell(leaves map[string]string, path string) string {
	value, ok := leaves[path]
	if !ok || value == "" {
		return reportMissing
	}
	if n, err := strconv.ParseFloat(value, 64); err == nil {
		return cell(true, n)
	}
	return value
}
