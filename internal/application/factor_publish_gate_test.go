package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func cloneComparison(cmp Comparison) Comparison {
	out := cmp
	out.Rows = append([]Row(nil), cmp.Rows...)
	out.Auxiliary = append([]Row(nil), cmp.Auxiliary...)
	out.Ledger = append([]LedgerRow(nil), cmp.Ledger...)
	out.Eclipse = append([]EclipseRow(nil), cmp.Eclipse...)
	out.UnchangedQuantities = append([]string(nil), cmp.UnchangedQuantities...)
	return out
}

func dropComparisonRow(cmp Comparison, name string) Comparison {
	out := cloneComparison(cmp)
	filterRows := func(rows []Row) []Row {
		kept := rows[:0]
		for _, row := range rows {
			if row.Name != name {
				kept = append(kept, row)
			}
		}
		return kept
	}
	out.Rows = filterRows(out.Rows)
	out.Auxiliary = filterRows(out.Auxiliary)
	ledgerKept := out.Ledger[:0]
	for _, row := range out.Ledger {
		if row.Name != name {
			ledgerKept = append(ledgerKept, row)
		}
	}
	out.Ledger = ledgerKept
	eclipseKept := out.Eclipse[:0]
	for _, row := range out.Eclipse {
		if row.Name != name {
			eclipseKept = append(eclipseKept, row)
		}
	}
	out.Eclipse = eclipseKept
	return out
}

func setComparisonDiff(cmp Comparison, name string, diff float64) Comparison {
	out := cloneComparison(cmp)
	for i := range out.Rows {
		if out.Rows[i].Name == name {
			out.Rows[i].Diff = diff
			out.Rows[i].DiffPresent = true
		}
	}
	for i := range out.Auxiliary {
		if out.Auxiliary[i].Name == name {
			out.Auxiliary[i].Diff = diff
			out.Auxiliary[i].DiffPresent = true
		}
	}
	for i := range out.Ledger {
		if out.Ledger[i].Name == name {
			out.Ledger[i].Diff = diff
			out.Ledger[i].DiffPresent = true
		}
	}
	for i := range out.Eclipse {
		if out.Eclipse[i].Name == name {
			out.Eclipse[i].Diff = diff
			out.Eclipse[i].DiffPresent = true
		}
	}
	return out
}

func mustFactorComparison(t *testing.T, basePath, otherPath, factor string) Comparison {
	t.Helper()
	base, hash := load(t, basePath)
	other, _ := load(t, otherPath)
	cmp, err := CompareFactor(base, other, hash, factor)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.A.OutputMarking != "simulated" || cmp.A.ScientificStatus != "unverified" {
		t.Fatalf("对照标记 = %s %s", cmp.A.OutputMarking, cmp.A.ScientificStatus)
	}
	return cmp
}

func TestBodyOpticalPublishGatesAcceptPublishedMovesAndRejectBrokenRows(t *testing.T) {
	solar := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-body-solar-absorptance.json", FactorBodySolarAbsorptance)
	if err := bodySolarAbsorptanceMoved(solar); err != nil {
		t.Fatalf("已发表本体太阳吸收率对照应通过发表门槛: %v", err)
	}
	if err := bodySolarAbsorptanceMoved(dropComparisonRow(solar, ledger.NameBodyTemperatureLow)); err == nil {
		t.Fatal("缺少本体温度低值应拒绝发表")
	}
	flat := cloneComparison(solar)
	for _, name := range ledger.BodyTemperatureNames() {
		flat = setComparisonDiff(flat, name, 0)
		flat.UnchangedQuantities = append(flat.UnchangedQuantities, name)
	}
	if err := bodySolarAbsorptanceMoved(flat); err == nil || !strings.Contains(err.Error(), "可读差值") {
		t.Fatalf("温度未移动应拒绝: %v", err)
	}
	movedArray := setComparisonDiff(solar, ledger.NameArrayTemperatureHigh, 2)
	if err := bodySolarAbsorptanceMoved(movedArray); err == nil {
		t.Fatal("帆板温度被改动时应拒绝")
	}
	listedOrbit := cloneComparison(solar)
	listedOrbit.UnchangedQuantities = append(listedOrbit.UnchangedQuantities, "bus_load_w")
	if err := bodySolarAbsorptanceMoved(listedOrbit); err == nil || !strings.Contains(err.Error(), "不改写成不变") {
		t.Fatalf("轨道上下文写成不变应拒绝: %v", err)
	}

	ir := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-body-ir-emissivity.json", FactorBodyIREmissivity)
	if err := bodyIREmissivityMoved(ir); err != nil {
		t.Fatalf("已发表本体红外发射率对照应通过发表门槛: %v", err)
	}
	oneEnd := setComparisonDiff(ir, ledger.NameBodyTemperatureLow, 0)
	if err := bodyIREmissivityMoved(oneEnd); err == nil || !strings.Contains(err.Error(), "至少 1 K") {
		t.Fatalf("只移动一端应拒绝: %v", err)
	}
	if err := bodyIREmissivityMoved(dropComparisonRow(ir, ledger.NameArrayTemperatureLow)); err == nil {
		t.Fatal("缺少帆板温度应拒绝")
	}
	movedPower := setComparisonDiff(ir, "array_generation_w", 2)
	listed := cloneComparison(movedPower)
	listed.UnchangedQuantities = nil
	if err := opticalPowerStays(listed); err == nil {
		t.Fatal("发电差值为 0 却未列入不变时应拒绝")
	}
}

func TestConductancePublishGatesRejectMissingRadiatorAndStayViolations(t *testing.T) {
	bodyRad := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-body-radiator-conductance.json", FactorBodyRadiatorConductance)
	if err := bodyRadiatorConductanceMoved(bodyRad); err != nil {
		t.Fatalf("已发表本体到散热面导热对照应通过发表门槛: %v", err)
	}
	if err := bodyRadiatorConductanceMoved(dropComparisonRow(bodyRad, ledger.NameRadiatorTemperatureLow)); err == nil || !strings.Contains(err.Error(), "缺少") {
		t.Fatalf("缺少散热节点温度应拒绝: %v", err)
	}
	bothSides := cloneComparison(bodyRad)
	for i := range bothSides.Rows {
		if bothSides.Rows[i].Name == ledger.NameRadiatorTemperatureHigh {
			bothSides.Rows[i].APresent = true
			bothSides.Rows[i].BPresent = true
			bothSides.Rows[i].DiffPresent = true
			bothSides.Rows[i].Diff = 1
		}
	}
	if err := bodyRadiatorConductanceMoved(bothSides); err == nil || !strings.Contains(err.Error(), "只在导热为正的一侧") {
		t.Fatalf("两侧都有散热温度应拒绝: %v", err)
	}
	listed := cloneComparison(bodyRad)
	listed.UnchangedQuantities = append(listed.UnchangedQuantities, ledger.NameRadiatorTemperatureLow)
	if err := bodyRadiatorConductanceMoved(listed); err == nil || !strings.Contains(err.Error(), "写成不变") {
		t.Fatalf("散热温度写成不变应拒绝: %v", err)
	}
	if err := bodyRadiatorConductanceMoved(setComparisonDiff(bodyRad, ledger.NameArrayTemperatureLow, 3)); err == nil {
		t.Fatal("帆板温度移动应拒绝")
	}

	arrayBody := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-array-body-conductance.json", FactorArrayBodyConductance)
	if err := arrayBodyConductanceMoved(arrayBody); err != nil {
		t.Fatalf("已发表帆板到本体导热对照应通过发表门槛: %v", err)
	}
	if err := arrayBodyConductanceMoved(setComparisonDiff(arrayBody, ledger.NameBodyTemperatureLow, 0.2)); err == nil {
		t.Fatal("本体温度差不到 1 K 应拒绝")
	}
	withRadiator := cloneComparison(arrayBody)
	withRadiator.Rows = append(withRadiator.Rows, Row{
		Name: ledger.NameRadiatorTemperatureLow, APresent: true, BPresent: true, DiffPresent: true,
	})
	if err := arrayBodyConductanceMoved(withRadiator); err == nil || !strings.Contains(err.Error(), "不应出现") {
		t.Fatalf("不应拆出散热节点: %v", err)
	}
	listedRad := cloneComparison(arrayBody)
	listedRad.UnchangedQuantities = append(listedRad.UnchangedQuantities, ledger.NameRadiatorTemperatureHigh)
	if err := arrayBodyConductanceMoved(listedRad); err == nil || !strings.Contains(err.Error(), "写成不变") {
		t.Fatalf("散热温度写成不变应拒绝: %v", err)
	}
}

func TestFactorStayHelpersRejectMissingZeroAndForbiddenListings(t *testing.T) {
	cmp := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-body-solar-absorptance.json", FactorBodySolarAbsorptance)
	if err := requireZeroListed(cmp, opticalStayNames, "这一光学值"); err != nil {
		t.Fatal(err)
	}
	missing := dropComparisonRow(cmp, "power_margin_w")
	if err := requireZeroListed(missing, []string{"power_margin_w"}, "这一光学值"); err == nil {
		t.Fatal("缺少功率裕度应拒绝")
	}
	moved := setComparisonDiff(cmp, "power_margin_w", 2)
	if err := requireZeroListed(moved, []string{"power_margin_w"}, "这一光学值"); err == nil {
		t.Fatal("功率裕度移动应拒绝")
	}
	unlisted := cloneComparison(cmp)
	unlisted.UnchangedQuantities = nil
	if err := requireZeroListed(unlisted, []string{"power_margin_w"}, "这一光学值"); err == nil || !strings.Contains(err.Error(), "没有列入不变") {
		t.Fatalf("差值为 0 未列入应拒绝: %v", err)
	}
	if err := forbidListed(cmp, orbitContextNames); err != nil {
		t.Fatal(err)
	}
	forbidden := cloneComparison(cmp)
	forbidden.UnchangedQuantities = append(forbidden.UnchangedQuantities, "orbit_altitude_m")
	if err := forbidListed(forbidden, orbitContextNames); err == nil {
		t.Fatal("轨道高度写成不变应拒绝")
	}
	if err := requireReadableMove(cmp, []string{"array_generation_w"}, readableWatt, "测试"); err == nil {
		t.Fatal("发电未达可读差应拒绝")
	}
}
