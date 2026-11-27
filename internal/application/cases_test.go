package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestAnalysisCasesStayInsideAuthorizedFactors(t *testing.T) {
	allowed := map[string]bool{
		FactorAltitude: true, FactorLTAN: true, FactorAttitude: true, FactorArrayPointing: true,
		FactorBatteryCapacity: true, FactorBatteryUsableFraction: true, FactorBatteryChargeDischargeEfficiency: true,
		FactorRadiatorArea: true, FactorRadiatorEmissivity: true, FactorRadiatorSolarAbsorptance: true,
		FactorArrayArea: true, FactorArrayCellEfficiency: true, FactorArrayEfficiencyTemperatureCoeff: true, FactorArrayPackingFactor: true, FactorIAM: true, FactorEOL: true, FactorLineLoss: true, FactorDesignMargin: true,
		FactorArraySolarAbsorptance: true, FactorArraySubstrateSolarAbsorptance: true, FactorBodyRadiatorConductance: true, FactorArrayBodyConductance: true,
		FactorEclipseLoad: true, FactorSunlitLoad: true, FactorSolarDeclination: true,
		FactorAlbedo: true, FactorEarthIR: true,
		FactorArrayIREmissivity: true, FactorBodySolarAbsorptance: true, FactorBodyIREmissivity: true,
	}
	if len(allowed) != 30 {
		t.Fatalf("授权因素应是 30 项，得到 %d", len(allowed))
	}
	cases := AnalysisCases()
	if len(cases) < 3 {
		t.Fatalf("至少三种命名工况，得到 %d", len(cases))
	}
	wantID := []string{CaseHottest, CaseColdest, CaseUnpowered}
	wantLabel := []string{"最热", "最冷", "整轨断电"}
	wantBase := []string{"scheme-a", "scheme-a", "scheme-b"}
	if len(cases) != len(wantID) {
		t.Fatalf("内置工况数量 %d", len(cases))
	}
	list := FormatCaseList()
	if !strings.Contains(list, "scientific_status: unverified") || !strings.Contains(list, "output_marking: simulated") {
		t.Fatalf("列表没有保持未验证和 simulated\n%s", list)
	}
	for i, item := range cases {
		if item.ID != wantID[i] || item.Label != wantLabel[i] || item.BaseID != wantBase[i] {
			t.Fatalf("工况 %d = %+v", i, item)
		}
		if !strings.Contains(list, "case\t"+item.ID+"\t"+item.Label+"\t"+item.BaseID) {
			t.Fatalf("列表缺少 %s\n%s", item.ID, list)
		}
		if len(item.Factors) < 2 {
			t.Fatalf("%s 的因素少于两项", item.ID)
		}
		seen := map[string]bool{}
		for _, factor := range item.Factors {
			if !allowed[factor.Factor] {
				t.Fatalf("%s 使用了未授权因素 %s", item.ID, factor.Factor)
			}
			if factor.Source != core.SourceAssumed {
				t.Fatalf("%s 的 %s 来源不是 assumed", item.ID, factor.Factor)
			}
			if seen[factor.Factor] {
				t.Fatalf("%s 重复因素 %s", item.ID, factor.Factor)
			}
			seen[factor.Factor] = true
			if !strings.Contains(list, "case_factor\t"+factor.Factor+"\t"+factor.Path+"\t"+formatAssumed(factor.Value)+"\t"+factor.Unit+"\tassumed") {
				t.Fatalf("列表没有写出 %s 的 %s\n%s", item.ID, factor.Factor, list)
			}
		}
		if item.ID == CaseHottest && seen[FactorArrayPackingFactor] {
			t.Fatalf("最热工况不应改装填因子")
		}
		if item.ID == CaseHottest && (seen[FactorAltitude] || seen[FactorLTAN] || seen[FactorEclipseLoad]) {
			t.Fatalf("最热工况不应改高度、LTAN 或地影负载")
		}
		if item.ID == CaseColdest && (seen[FactorSunlitLoad] || seen[FactorEclipseLoad] || seen[FactorAltitude] || seen[FactorLTAN]) {
			t.Fatalf("最冷工况不应改负载或轨道")
		}
		if item.ID == CaseUnpowered && (len(seen) != 2 || !seen[FactorSunlitLoad] || !seen[FactorEclipseLoad]) {
			t.Fatalf("整轨断电只能改两段负载")
		}
		if seen[FactorArrayEfficiencyTemperatureCoeff] {
			t.Fatalf("%s 不应改效率温度系数", item.ID)
		}
		if seen[FactorLineLoss] {
			t.Fatalf("%s 不应改线损分数", item.ID)
		}
		if seen[FactorIAM] {
			t.Fatalf("%s 不应改入射角修正系数", item.ID)
		}
		if seen[FactorEOL] {
			t.Fatalf("%s 不应改寿命末期退化分数", item.ID)
		}
		if seen[FactorDesignMargin] {
			t.Fatalf("%s 不应改设计裕度分数", item.ID)
		}
		if seen[FactorBodyRadiatorConductance] {
			t.Fatalf("%s 不应改本体到散热面导热", item.ID)
		}
		if seen[FactorArrayBodyConductance] {
			t.Fatalf("%s 不应改帆板到本体导热", item.ID)
		}
	}
}

func TestNamedCasesMoveEnvelope(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")

	hot, err := CompareAnalysisCase(schemeA, hashA, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	assertNamedCase(t, hot, CaseHottest, "最热", "scheme-a", []string{
		"assumptions.albedo.value",
		"assumptions.earth_ir_w_m2.value",
		"assumptions.sunlit_load_w.value",
		"radiators[0].ir_emissivity",
		"radiators[0].solar_absorptance",
		"radiators[0].width_m",
		"solar_arrays[0].cell_efficiency",
		"solar_arrays[0].solar_absorptance",
		"solar_arrays[0].substrate_solar_absorptance",
		"solar_arrays[0].width_m",
		"solar_arrays[1].cell_efficiency",
		"solar_arrays[1].solar_absorptance",
		"solar_arrays[1].substrate_solar_absorptance",
		"solar_arrays[1].width_m",
	})
	assertLocked(t, hot, "body_temperature_envelope_low_k", 255.729250, 312.712692, 56.983443)
	assertLocked(t, hot, "body_temperature_envelope_high_k", 260.176601, 318.760069, 58.583469)
	assertLocked(t, hot, "array_temperature_envelope_low_k", 305.188877, 326.333834, 21.144957)
	assertLocked(t, hot, "array_temperature_envelope_high_k", 305.188877, 326.333834, 21.144957)
	assertLocked(t, hot, "array_generation_w", 43.728951, 58.305268, 14.576317)
	assertLocked(t, hot, "power_margin_w", 13.728951, -1.694732, -15.423683)
	assertLocked(t, hot, "bus_load_w", 30, 60, 30)
	assertLocked(t, hot, "eclipse_duration_s", 0, 0, 0)
	if hot.VerdictA != "carries" || hot.VerdictB != "carries" {
		t.Fatalf("最热地影结论 %s %s", hot.VerdictA, hot.VerdictB)
	}

	cold, err := CompareAnalysisCase(schemeA, hashA, CaseColdest)
	if err != nil {
		t.Fatal(err)
	}
	assertNamedCase(t, cold, CaseColdest, "最冷", "scheme-a", []string{
		"assumptions.albedo.value",
		"assumptions.earth_ir_w_m2.value",
		"radiators[0].ir_emissivity",
		"radiators[0].solar_absorptance",
		"radiators[0].width_m",
		"solar_arrays[0].cell_efficiency",
		"solar_arrays[0].packing_factor",
		"solar_arrays[0].solar_absorptance",
		"solar_arrays[0].substrate_solar_absorptance",
		"solar_arrays[0].width_m",
		"solar_arrays[1].cell_efficiency",
		"solar_arrays[1].packing_factor",
		"solar_arrays[1].solar_absorptance",
		"solar_arrays[1].substrate_solar_absorptance",
		"solar_arrays[1].width_m",
	})
	assertLocked(t, cold, "body_temperature_envelope_low_k", 255.729250, 222.634280, -33.094969)
	assertLocked(t, cold, "body_temperature_envelope_high_k", 260.176601, 224.538575, -35.638025)
	assertLocked(t, cold, "array_temperature_envelope_low_k", 305.188877, 257.086633, -48.102243)
	assertLocked(t, cold, "array_temperature_envelope_high_k", 305.188877, 257.086633, -48.102243)
	assertLocked(t, cold, "array_generation_w", 43.728951, 22.674271, -21.054680)
	assertLocked(t, cold, "power_margin_w", 13.728951, -7.325729, -21.054680)
	assertLocked(t, cold, "bus_load_w", 30, 30, 0)
	assertLocked(t, cold, "eclipse_duration_s", 0, 0, 0)

	off, err := CompareAnalysisCase(schemeB, hashB, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	assertNamedCase(t, off, CaseUnpowered, "整轨断电", "scheme-b", []string{
		"assumptions.eclipse_load_w.value",
		"assumptions.sunlit_load_w.value",
	})
	assertLocked(t, off, "body_temperature_envelope_low_k", 205.973620, 118.421494, -87.552126)
	assertLocked(t, off, "body_temperature_envelope_high_k", 275.017099, 253.310988, -21.706112)
	assertLocked(t, off, "array_temperature_envelope_high_k", 239.983356, 239.983356, 0)
	assertLocked(t, off, "array_generation_w", 10.774676, 10.774676, 0)
	assertLocked(t, off, "power_margin_w", -19.225324, 10.774676, 30)
	assertLocked(t, off, "bus_load_w", 30, 0, -30)
	assertLocked(t, off, "eclipse_duration_s", 2062.580341, 2062.580341, 0)
	assertLocked(t, off, "eclipse_load_energy_j", 61877.410238, 0, -61877.410238)
	assertLocked(t, off, "eclipse_energy_margin_j", -18677.410238, 43200, 61877.410238)
	if off.VerdictA != "deficit" || off.VerdictB != "carries" {
		t.Fatalf("整轨断电地影结论 %s %s", off.VerdictA, off.VerdictB)
	}
	if schemeA.Radiators[0].IREmissivity != 0.85 || schemeA.Assumptions.SunlitLoadW.Value != 30 {
		t.Fatal("套用工况改写了初态")
	}
}

func TestApplyCaseRejectsWrongBase(t *testing.T) {
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	if _, err := CompareAnalysisCase(schemeB, hashB, CaseHottest); err == nil {
		t.Fatal("最热工况接受了方案 B")
	}
	schemeA, _ := load(t, "../../configs/schemes/scheme-a.json")
	if _, _, err := ApplyAnalysisCase(schemeA, CaseUnpowered); err == nil {
		t.Fatal("整轨断电接受了方案 A")
	}
	if _, _, err := ApplyAnalysisCase(schemeA, "missing"); err == nil {
		t.Fatal("未知工况被接受")
	}
}

func assertNamedCase(t *testing.T, cmp Comparison, id, label, base string, changed []string) {
	t.Helper()
	if cmp.Class != ClassNamedCase || cmp.SingleFactor != "" || cmp.Headline != caseHeadline {
		t.Fatalf("%s 分类不对: class=%s factor=%q headline=%q", id, cmp.Class, cmp.SingleFactor, cmp.Headline)
	}
	if cmp.AnalysisCase != id || cmp.AnalysisCaseLabel != label || cmp.CaseBase != base {
		t.Fatalf("%s 身份不对: %+v", id, cmp)
	}
	if cmp.A.ScientificStatus != core.ScientificStatusUnverified || cmp.A.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("%s 标记不对", id)
	}
	if cmp.B.SchemeID != base+"-case-"+id {
		t.Fatalf("%s 派生编号 %s", id, cmp.B.SchemeID)
	}
	if strings.Join(cmp.Changed, " ") != strings.Join(changed, " ") {
		t.Fatalf("%s changed_inputs\n got %s\nwant %s", id, cmp.Changed, changed)
	}
	if len(cmp.UnchangedQuantities) != 0 {
		t.Fatalf("%s 不应改写 unchanged_quantities: %s", id, cmp.UnchangedQuantities)
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"indigit-sat apply-case",
		"difference_class: named_case",
		"single_factor: none",
		"scientific_status: unverified",
		"output_marking: simulated",
		"analysis_case: " + id,
		"analysis_case_label: " + label,
		"case_base: " + base,
		"case_factors",
		"这不是单因素结论",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("%s 缺少 %q", id, want)
		}
	}
	if strings.Contains(text, "difference_class: single_factor") || strings.Contains(text, "difference_class: scheme") || strings.Contains(text, "方案差值") {
		t.Fatalf("%s 被标成了单因素或方案差值", id)
	}
	if !strings.Contains(text, "scheme_a: ") || !strings.Contains(text, "scheme_b: ") {
		t.Fatalf("%s 丢掉了方案注释", id)
	}
}

func assertLocked(t *testing.T, cmp Comparison, name string, a, b, diff float64) {
	t.Helper()
	row, ok := findCompareRow(cmp, name)
	if !ok {
		t.Fatalf("缺少 %s", name)
	}
	if cell(true, row.a) != cell(true, a) || cell(true, row.b) != cell(true, b) || cell(true, row.diff) != cell(true, diff) {
		t.Fatalf("%s got %s %s %s want %s %s %s", name, cell(true, row.a), cell(true, row.b), cell(true, row.diff), cell(true, a), cell(true, b), cell(true, diff))
	}
}

type compareSides struct {
	a, b, diff float64
}

func findCompareRow(cmp Comparison, name string) (compareSides, bool) {
	for _, row := range cmp.Rows {
		if row.Name == name && row.APresent && row.BPresent && row.DiffPresent {
			return compareSides{row.A, row.B, row.Diff}, true
		}
	}
	for _, row := range cmp.Auxiliary {
		if row.Name == name && row.APresent && row.BPresent && row.DiffPresent {
			return compareSides{row.A, row.B, row.Diff}, true
		}
	}
	for _, row := range cmp.Ledger {
		if row.Name == name && row.APresent && row.BPresent && row.DiffPresent {
			return compareSides{row.A, row.B, row.Diff}, true
		}
	}
	for _, row := range cmp.Eclipse {
		if row.Name == name && row.APresent && row.BPresent && row.DiffPresent {
			return compareSides{row.A, row.B, row.Diff}, true
		}
	}
	return compareSides{}, false
}
