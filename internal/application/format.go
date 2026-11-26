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
		"节点地方时是升交点地方时 LTAN，词为 ltan，单位 h，范围 [0, 24)。",
		"LTDN 是降交点地方时，不是方案输入。圆轨道太阳同步轨道上，它与 LTAN 通常约差 12 小时；这是派生说明，不是另一项冻结输入，也不是已核对的结论。",
		"beta 使用 sin β = cos δ sin i sin(Ω−α) + sin δ cos i，其中 Ω−α = (LTAN − 12) × π/12。本切片不计算 LTDN 一支。",
		"光照是日照时间分数，单位 1。地影是每轨地影时长，单位 s。二者是 simulated。",
		"轨道部分只使用圆轨道、球地球、圆柱本影和 J2 太阳同步倾角，没有半影、大气或精密星历。",
		"姿态是假定的对地本体轴 nadir_body_axes：+X 沿迹，+Y 轨道法向，+Z 天底。不是姿态控制，也不是六自由度。",
		"温度是辐射器单节点稳态包络，单位 K，不是热有限元。本体和帆板的红外辐射没有计入散热。",
		"地球红外吸收使用热发射率，并假定只有朝向天底的分量看见地球。",
		"功率裕度是轨道平均发电减去假定负载，单位 W，不含蓄电池，不能说明地影期间能否供电。",
		"轨道平均使用固定的 360 个样本。这是方法参数，不是精度门。",
		"权威几何是方案参数，单位 m。glTF 只是显示副本，元数据保持 simulated 与 unverified。",
		"本切片没有历元，也不使用 UTC、TT、TDB 或 UT1。",
	}
}

// FormatRun 打印一个方案。计算行带 simulated，节点地方时带 ltan。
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
	fmt.Fprintf(&b, "node_kind: %s\n", cmp.A.NodeKind)
	fmt.Fprintf(&b, "beta_mapping: %s\n", core.NodeKindLTAN)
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
	fmt.Fprintf(b, "node_kind: %s\n", result.NodeKind)
	fmt.Fprintf(b, "beta_mapping: %s\n", core.NodeKindLTAN)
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
