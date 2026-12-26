package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestGeometryPublishGatesRejectFlatEnvelopeAndWeakGeneration(t *testing.T) {
	area := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-radiator.json", FactorRadiatorArea)
	if err := radiatorEnvelopeMoved(area); err != nil {
		t.Fatalf("已发表散热面积对照应通过发表门槛: %v", err)
	}
	if err := radiatorEnvelopeMoved(setComparisonDiff(area, ledger.NameBodyTemperatureLow, 0.2)); err == nil {
		t.Fatal("温度差不到 1 K 应拒绝")
	}
	emptyUnchanged := cloneComparison(area)
	emptyUnchanged.UnchangedQuantities = nil
	for i := range emptyUnchanged.Rows {
		if emptyUnchanged.Rows[i].Name == ledger.NameArrayTemperatureLow || emptyUnchanged.Rows[i].Name == ledger.NameArrayTemperatureHigh {
			emptyUnchanged.Rows[i].APresent = false
			emptyUnchanged.Rows[i].BPresent = false
			emptyUnchanged.Rows[i].DiffPresent = false
		}
	}
	if err := radiatorEnvelopeMoved(emptyUnchanged); err == nil || !strings.Contains(err.Error(), "没有写明不变") {
		t.Fatalf("未写明不变项应拒绝: %v", err)
	}
	if err := radiatorEnvelopeMoved(setComparisonDiff(area, ledger.NameArrayTemperatureHigh, 2)); err == nil {
		t.Fatal("帆板温度移动应拒绝")
	}

	arrayArea := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-array-area.json", FactorArrayArea)
	if err := arrayGenerationMoved(arrayArea); err != nil {
		t.Fatalf("已发表帆板面积对照应通过发表门槛: %v", err)
	}
	if err := arrayGenerationMoved(dropComparisonRow(arrayArea, "array_generation_w")); err == nil || !strings.Contains(err.Error(), "可读差值") {
		t.Fatalf("缺少发电应拒绝: %v", err)
	}
	if err := arrayGenerationMoved(setComparisonDiff(arrayArea, "power_margin_w", 0.4)); err == nil || !strings.Contains(err.Error(), "可读差值") {
		t.Fatalf("功率裕度差不到 1 W 应拒绝: %v", err)
	}

	emissivity := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-radiator-emissivity.json", FactorRadiatorEmissivity)
	if err := radiatorEmissivityEnvelopeMoved(emissivity); err != nil {
		t.Fatalf("已发表散热发射率对照应通过发表门槛: %v", err)
	}
	if err := radiatorEmissivityEnvelopeMoved(dropComparisonRow(emissivity, ledger.NameBodyTemperatureHigh)); err == nil {
		t.Fatal("缺少本体温度应拒绝")
	}
}

func TestArrayWidthAndRadiatorFactorsRejectGeometryDrift(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	wide, _ := load(t, "../../configs/schemes/scheme-array-area.json")
	if err := arrayWidthFactor(base, wide); err != nil {
		t.Fatalf("已发表帆板面积方案应通过单因素核对: %v", err)
	}

	empty := cloneScheme(base)
	empty.SolarArrays = nil
	if err := arrayWidthFactor(empty, wide); err == nil || !strings.Contains(err.Error(), "没有发电表面") {
		t.Fatalf("空帆板应拒绝: %v", err)
	}
	short := cloneScheme(wide)
	short.SolarArrays = short.SolarArrays[:1]
	if err := arrayWidthFactor(base, short); err == nil || !strings.Contains(err.Error(), "数量不一致") {
		t.Fatalf("翼数不一致应拒绝: %v", err)
	}
	unit := cloneScheme(wide)
	unit.SolarArrays[0].LengthUnit = "cm"
	if err := arrayWidthFactor(base, unit); err == nil || !strings.Contains(err.Error(), "长度单位不一致") {
		t.Fatalf("长度单位不一致应拒绝: %v", err)
	}
	height := cloneScheme(wide)
	height.SolarArrays[0].HeightM += 0.1
	if err := arrayWidthFactor(base, height); err == nil || !strings.Contains(err.Error(), "高度不一致") {
		t.Fatalf("高度被改应拒绝: %v", err)
	}
	source := cloneScheme(wide)
	source.SolarArrays[0].Source = core.SourceMeasured
	if err := arrayWidthFactor(base, source); err == nil || !strings.Contains(err.Error(), "来源类别不一致") {
		t.Fatalf("来源不一致应拒绝: %v", err)
	}
	unequal := cloneScheme(wide)
	unequal.SolarArrays[1].WidthM = 0.9
	if err := arrayWidthFactor(base, unequal); err == nil || !strings.Contains(err.Error(), "两翼宽度不相同") {
		t.Fatalf("两翼宽度不同应拒绝: %v", err)
	}
	extra := cloneScheme(wide)
	extra.SolarArrays[0].CellEfficiency = 0.4
	if err := arrayWidthFactor(base, extra); err == nil || !strings.Contains(err.Error(), "还有几何或光学差异") {
		t.Fatalf("夹带效率应拒绝: %v", err)
	}
	same := cloneScheme(base)
	if err := arrayWidthFactor(base, same); err == nil || !strings.Contains(err.Error(), "没有变化") {
		t.Fatalf("宽度未变应拒绝: %v", err)
	}
	oneWing := cloneScheme(wide)
	oneWing.SolarArrays[1].WidthM = base.SolarArrays[1].WidthM
	if err := arrayWidthFactor(base, oneWing); err == nil || !strings.Contains(err.Error(), "两翼宽度不相同") {
		t.Fatalf("只改一翼应拒绝: %v", err)
	}

	rad, _ := load(t, "../../configs/schemes/scheme-radiator.json")
	if err := radiatorWidthFactor(base, rad); err != nil {
		t.Fatalf("已发表散热面积方案应通过单因素核对: %v", err)
	}
	noRad := cloneScheme(base)
	noRad.Radiators = nil
	if err := radiatorWidthFactor(noRad, rad); err == nil || !strings.Contains(err.Error(), "没有散热面") {
		t.Fatalf("没有散热面应拒绝: %v", err)
	}
	two := cloneScheme(rad)
	two.Radiators = append(two.Radiators, two.Radiators[0])
	if err := radiatorWidthFactor(base, two); err == nil || !strings.Contains(err.Error(), "数量不一致") {
		t.Fatalf("散热面数量不一致应拒绝: %v", err)
	}
	radUnit := cloneScheme(rad)
	radUnit.Radiators[0].LengthUnit = "cm"
	if err := radiatorWidthFactor(base, radUnit); err == nil || !strings.Contains(err.Error(), "长度单位不一致") {
		t.Fatalf("散热面单位不一致应拒绝: %v", err)
	}
	radSource := cloneScheme(rad)
	radSource.Radiators[0].Source = core.SourceMeasured
	if err := radiatorWidthFactor(base, radSource); err == nil || !strings.Contains(err.Error(), "来源类别不一致") {
		t.Fatalf("散热面来源不一致应拒绝: %v", err)
	}

	emis, _ := load(t, "../../configs/schemes/scheme-radiator-emissivity.json")
	if err := radiatorEmissivityFactor(base, emis); err != nil {
		t.Fatal(err)
	}
	emisUnit := cloneScheme(emis)
	emisUnit.Radiators[0].LengthUnit = "cm"
	if err := radiatorEmissivityFactor(base, emisUnit); err == nil || !strings.Contains(err.Error(), "长度单位不一致") {
		t.Fatalf("发射率单位不一致应拒绝: %v", err)
	}
	emisSource := cloneScheme(emis)
	emisSource.Radiators[0].Source = core.SourceMeasured
	if err := radiatorEmissivityFactor(base, emisSource); err == nil || !strings.Contains(err.Error(), "来源类别不一致") {
		t.Fatalf("发射率来源不一致应拒绝: %v", err)
	}

	abs, _ := load(t, "../../configs/schemes/scheme-radiator-solar-absorptance.json")
	if err := radiatorSolarAbsorptanceFactor(base, abs); err != nil {
		t.Fatal(err)
	}
	absUnit := cloneScheme(abs)
	absUnit.Radiators[0].LengthUnit = "cm"
	if err := radiatorSolarAbsorptanceFactor(base, absUnit); err == nil || !strings.Contains(err.Error(), "长度单位不一致") {
		t.Fatalf("吸收率单位不一致应拒绝: %v", err)
	}
	absSource := cloneScheme(abs)
	absSource.Radiators[0].Source = core.SourceMeasured
	if err := radiatorSolarAbsorptanceFactor(base, absSource); err == nil || !strings.Contains(err.Error(), "来源类别不一致") {
		t.Fatalf("吸收率来源不一致应拒绝: %v", err)
	}
}
