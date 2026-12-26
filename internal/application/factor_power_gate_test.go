package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestPowerAndOrbitPublishGatesRejectBrokenMoves(t *testing.T) {
	sunlit := mustFactorComparison(t, "../../configs/schemes/scheme-b.json", "../../configs/schemes/scheme-sunlit-load.json", FactorSunlitLoad)
	if err := sunlitLoadMarginMoved(sunlit); err != nil {
		t.Fatalf("已发表日照负载对照应通过发表门槛: %v", err)
	}
	if err := sunlitLoadMarginMoved(setComparisonDiff(sunlit, "power_margin_w", 0.2)); err == nil || !strings.Contains(err.Error(), "可读差值") {
		t.Fatalf("功率裕度差不到 1 W 应拒绝: %v", err)
	}
	listedMargin := cloneComparison(sunlit)
	listedMargin.UnchangedQuantities = append(listedMargin.UnchangedQuantities, "power_margin_w")
	if err := sunlitLoadMarginMoved(listedMargin); err == nil || !strings.Contains(err.Error(), "写成不变") {
		t.Fatalf("功率裕度写成不变应拒绝: %v", err)
	}
	listedOrbit := cloneComparison(sunlit)
	listedOrbit.UnchangedQuantities = append(listedOrbit.UnchangedQuantities, "sunlit_load_w")
	if err := sunlitLoadMarginMoved(listedOrbit); err == nil || !strings.Contains(err.Error(), "不改写成不变") {
		t.Fatalf("日照负载写成不变应拒绝: %v", err)
	}

	eclipse := mustFactorComparison(t, "../../configs/schemes/scheme-b.json", "../../configs/schemes/scheme-eclipse-load.json", FactorEclipseLoad)
	if err := eclipseLoadJoulesMoved(eclipse); err != nil {
		t.Fatalf("已发表地影负载对照应通过发表门槛: %v", err)
	}
	noEclipse := cloneComparison(eclipse)
	for i := range noEclipse.Rows {
		if noEclipse.Rows[i].Name == "eclipse_duration_s" {
			noEclipse.Rows[i].A = 0
		}
	}
	if err := eclipseLoadJoulesMoved(noEclipse); err == nil || !strings.Contains(err.Error(), "地影时长必须大于 0") {
		t.Fatalf("初态无地影应拒绝: %v", err)
	}
	if err := eclipseLoadJoulesMoved(setComparisonDiff(eclipse, "eclipse_load_energy_j", 0.2)); err == nil || !strings.Contains(err.Error(), "可读差值") {
		t.Fatalf("焦耳差不到 1 J 应拒绝: %v", err)
	}

	usable := mustFactorComparison(t, "../../configs/schemes/scheme-b.json", "../../configs/schemes/scheme-battery-usable-fraction.json", FactorBatteryUsableFraction)
	if err := batteryUsableFractionMoved(usable); err != nil {
		t.Fatalf("已发表可用比例对照应通过发表门槛: %v", err)
	}
	if err := batteryJoulesMoved(setComparisonDiff(usable, "battery_usable_energy_j", 0.2), "可用比例"); err == nil {
		t.Fatal("可用能量差不到 1 J 应拒绝")
	}
	if err := batteryChargeDischargeEfficiencyMoved(mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-battery-charge-discharge-efficiency.json", FactorBatteryChargeDischargeEfficiency)); err != nil {
		t.Fatalf("已发表充放电效率对照应通过发表门槛: %v", err)
	}

	decl := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-solar-declination.json", FactorSolarDeclination)
	if err := solarDeclinationMoved(decl); err != nil {
		t.Fatalf("已发表太阳赤纬对照应通过发表门槛: %v", err)
	}
	if err := solarDeclinationMoved(dropComparisonRow(decl, "array_generation_w")); err == nil || !strings.Contains(err.Error(), "缺少") {
		t.Fatalf("缺少发电应拒绝: %v", err)
	}
	listedDecl := cloneComparison(decl)
	listedDecl.UnchangedQuantities = append(listedDecl.UnchangedQuantities, "eclipse_duration_s")
	if err := solarDeclinationMoved(listedDecl); err == nil || !strings.Contains(err.Error(), "不改写成不变") {
		t.Fatalf("地影时长写成不变应拒绝: %v", err)
	}

	if err := wattsWithArrayAccounted(mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-array-cell-efficiency.json", FactorArrayCellEfficiency), "电池效率", "这一因素", false); err != nil {
		t.Fatalf("已发表电池效率对照应通过: %v", err)
	}
	line := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-line-loss.json", FactorLineLoss)
	if err := wattsWithBothNodesFixed(line, "线损"); err != nil {
		t.Fatalf("已发表线损对照应通过: %v", err)
	}
	if err := wattsWithBothNodesFixed(setComparisonDiff(line, ledger.NameArrayTemperatureHigh, 2), "线损"); err == nil {
		t.Fatal("线损对照帆板温度移动应拒绝")
	}
}

func TestOrbitAndBatteryFactorsRejectUnitSourceAndCompanionDrift(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	albedo, _ := load(t, "../../configs/schemes/scheme-albedo.json")
	if err := albedoFactor(base, albedo); err != nil {
		t.Fatal(err)
	}
	unit := cloneScheme(albedo)
	unit.Assumptions.Albedo.Unit = "W"
	if err := albedoFactor(base, unit); err == nil || !strings.Contains(err.Error(), "单位不一致") {
		t.Fatalf("反照率单位不一致应拒绝: %v", err)
	}
	source := cloneScheme(albedo)
	source.Assumptions.Albedo.Source = core.SourceMeasured
	if err := albedoFactor(base, source); err == nil || !strings.Contains(err.Error(), "来源类别不一致") {
		t.Fatalf("反照率来源不一致应拒绝: %v", err)
	}
	rangeBad := cloneScheme(albedo)
	rangeBad.Assumptions.Albedo.Value = 0
	if err := albedoFactor(base, rangeBad); err == nil || !strings.Contains(err.Error(), "(0, 1]") {
		t.Fatalf("反照率越界应拒绝: %v", err)
	}
	earthDrift := cloneScheme(albedo)
	earthDrift.Assumptions.EarthIRWM2.Value = 100
	if err := albedoFactor(base, earthDrift); err == nil || !strings.Contains(err.Error(), "地球红外通量不一致") {
		t.Fatalf("夹带地球红外应拒绝: %v", err)
	}

	earth, _ := load(t, "../../configs/schemes/scheme-earth-ir.json")
	if err := earthIRFactor(base, earth); err != nil {
		t.Fatal(err)
	}
	neg := cloneScheme(earth)
	neg.Assumptions.EarthIRWM2.Value = 0
	if err := earthIRFactor(base, neg); err == nil || !strings.Contains(err.Error(), "必须为正") {
		t.Fatalf("非正地球红外应拒绝: %v", err)
	}

	baseB, _ := load(t, "../../configs/schemes/scheme-b.json")
	usable, _ := load(t, "../../configs/schemes/scheme-battery-usable-fraction.json")
	capDrift := cloneScheme(usable)
	capDrift.Assumptions.Battery.EnergyCapacityJ.Value += 10
	if err := batteryUsableFractionFactor(baseB, capDrift); err == nil || !strings.Contains(err.Error(), "容量不一致") {
		t.Fatalf("容量被改应拒绝: %v", err)
	}
	eff, _ := load(t, "../../configs/schemes/scheme-battery-charge-discharge-efficiency.json")
	fracDrift := cloneScheme(eff)
	fracDrift.Assumptions.Battery.UsableFraction.Value = 0.5
	if err := batteryChargeDischargeEfficiencyFactor(base, fracDrift); err == nil || !strings.Contains(err.Error(), "可用比例不一致") {
		t.Fatalf("可用比例被改应拒绝: %v", err)
	}
}
