package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
)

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
