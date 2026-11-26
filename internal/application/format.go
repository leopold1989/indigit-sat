package application

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// Caveats 是每次打印都带上的限制。它们不是验收结论。
func Caveats() []string {
	return []string{
		"scientific_status 为 unverified。这些数字不是测量，也不是独立验证。",
		"光照、地影、功率裕度、温度包络标记为 simulated。",
		"节点地方时的种类是 pending。估算把小时数放进升交公式槽，这不是已冻结的 LTAN 或 LTDN。",
		"若该小时其实是 LTDN，beta 变号；本切片不并行计算那一支。",
		"光照在本切片是日照时间分数，地影是每轨地影时长。阶段 B 尚未冻结这两个定义。",
		"轨道部分只使用圆轨道、球地球、圆柱本影和 J2 太阳同步倾角，没有半影、大气或精密星历。",
		"姿态是假定的对地本体轴，不是姿态控制，也不是六自由度。",
		"温度是辐射器单节点稳态包络，不是热有限元。本体和帆板的红外辐射没有计入散热。",
		"地球红外吸收使用热发射率，并假定只有朝向天底的分量看见地球。",
		"功率裕度是轨道平均发电减去假定负载，不含蓄电池，不能说明地影期间能否供电。",
		"轨道平均使用固定的 360 个样本。",
		"权威几何是方案参数。glTF 只是显示副本。",
	}
}

// FormatRun 打印一个方案。计算行带 simulated，节点地方时带 pending。
func FormatRun(result Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "indigit-sat run\n")
	writeIdentity(&b, result)
	fmt.Fprintf(&b, "column\tquantity\tunit\tmarking\tvalue\n")
	for _, row := range result.Values {
		fmt.Fprintf(&b, "value\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Marking, cell(row.Present, row.Value))
	}
	fmt.Fprintf(&b, "auxiliary\n")
	for _, row := range result.Auxiliary {
		fmt.Fprintf(&b, "auxiliary\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Marking, cell(row.Present, row.Value))
	}
	writeNotes(&b, append(append([]string{}, Caveats()...), result.Notes...))
	return b.String()
}

// FormatCompare 打印方案 B 减方案 A。
func FormatCompare(cmp Comparison) string {
	var b strings.Builder
	fmt.Fprintf(&b, "indigit-sat compare\n")
	fmt.Fprintf(&b, "model_id: %s\n", core.EstimateModelID)
	fmt.Fprintf(&b, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(&b, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(&b, "node_kind: %s\n", core.NodeKindPending)
	fmt.Fprintf(&b, "beta_mapping: assumed_hour_in_ltan_slot\n")
	fmt.Fprintf(&b, "difference_class: %s\n", cmp.Class)
	if cmp.SingleFactor == "" {
		fmt.Fprintf(&b, "single_factor: none\n")
	} else {
		fmt.Fprintf(&b, "single_factor: %s\n", cmp.SingleFactor)
	}
	writeSide(&b, "scheme_a", cmp.A)
	writeSide(&b, "scheme_b", cmp.B)
	if len(cmp.Changed) == 0 {
		fmt.Fprintf(&b, "changed_inputs: none\n")
	} else {
		fmt.Fprintf(&b, "changed_inputs: %s\n", strings.Join(cmp.Changed, " "))
	}
	fmt.Fprintf(&b, "column\tquantity\tunit\tmarking\tscheme_a\tscheme_b\tdifference\n")
	for _, row := range cmp.Rows {
		fmt.Fprintf(&b, "value\t%s\t%s\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Marking, cell(row.APresent, row.A), cell(row.BPresent, row.B), cell(row.DiffPresent, row.Diff))
	}
	fmt.Fprintf(&b, "auxiliary\n")
	for _, row := range cmp.Auxiliary {
		fmt.Fprintf(&b, "auxiliary\t%s\t%s\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Marking, cell(row.APresent, row.A), cell(row.BPresent, row.B), cell(row.DiffPresent, row.Diff))
	}
	writeNotes(&b, append(append([]string{}, Caveats()...), cmp.Notes...))
	return b.String()
}

func writeIdentity(b *strings.Builder, result Result) {
	fmt.Fprintf(b, "model_id: %s\n", result.ModelID)
	fmt.Fprintf(b, "scientific_status: %s\n", result.ScientificStatus)
	fmt.Fprintf(b, "output_marking: %s\n", result.OutputMarking)
	fmt.Fprintf(b, "node_kind: %s\n", core.NodeKindPending)
	fmt.Fprintf(b, "beta_mapping: assumed_hour_in_ltan_slot\n")
	writeSide(b, "scheme", result)
}

func writeSide(b *strings.Builder, name string, result Result) {
	fmt.Fprintf(b, "%s.id: %s\n", name, result.SchemeID)
	fmt.Fprintf(b, "%s.frozen_identity: sha256:%s\n", name, result.FrozenIdentity)
	fmt.Fprintf(b, "%s.source_sha256: sha256:%s\n", name, result.SourceSHA256)
}

func writeNotes(b *strings.Builder, notes []string) {
	for _, note := range notes {
		fmt.Fprintf(b, "note: %s\n", note)
	}
}

func cell(present bool, value float64) string {
	if !present {
		return "missing"
	}
	return strconv.FormatFloat(value, 'f', 6, 64)
}
