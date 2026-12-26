package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestArrayOpticalPublishGatesRejectMissingFlatAndListedOrbit(t *testing.T) {
	solar := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-array-solar-absorptance.json", FactorArraySolarAbsorptance)
	if err := arraySolarAbsorptanceMoved(solar); err != nil {
		t.Fatalf("已发表帆板太阳吸收率对照应通过发表门槛: %v", err)
	}
	if err := arraySolarAbsorptanceMoved(dropComparisonRow(solar, "array_generation_w")); err == nil || !strings.Contains(err.Error(), "缺少") {
		t.Fatalf("缺少发电应拒绝: %v", err)
	}
	if err := arraySolarAbsorptanceMoved(dropComparisonRow(solar, "eclipse_load_energy_j")); err == nil || !strings.Contains(err.Error(), "缺少") {
		t.Fatalf("缺少地影焦耳应拒绝: %v", err)
	}
	flat := cloneComparison(solar)
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		flat = setComparisonDiff(flat, name, 0)
		flat.UnchangedQuantities = append(flat.UnchangedQuantities, name)
	}
	for _, name := range ledger.ArrayTemperatureNames() {
		flat = setComparisonDiff(flat, name, 0)
		flat.UnchangedQuantities = append(flat.UnchangedQuantities, name)
	}
	if err := arraySolarAbsorptanceMoved(flat); err == nil || !strings.Contains(err.Error(), "可读差值") {
		t.Fatalf("发电和温度都未移动应拒绝: %v", err)
	}
	listed := cloneComparison(solar)
	listed.UnchangedQuantities = append(listed.UnchangedQuantities, "illumination_sunlit_fraction")
	if err := arraySolarAbsorptanceMoved(listed); err == nil || !strings.Contains(err.Error(), "不改写成不变") {
		t.Fatalf("日照分数写成不变应拒绝: %v", err)
	}
	movedBody := setComparisonDiff(solar, ledger.NameBodyTemperatureLow, 2)
	if err := arraySolarAbsorptanceMoved(movedBody); err == nil {
		t.Fatal("本体温度被改动时应拒绝")
	}

	substrate := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-array-substrate-solar-absorptance.json", FactorArraySubstrateSolarAbsorptance)
	if err := arraySubstrateSolarAbsorptanceMoved(substrate); err != nil {
		t.Fatalf("已发表基板太阳吸收率对照应通过发表门槛: %v", err)
	}
	if err := arraySubstrateSolarAbsorptanceMoved(setComparisonDiff(substrate, ledger.NameArrayTemperatureLow, 0.2)); err == nil {
		t.Fatal("帆板温度差不到 1 K 应拒绝")
	}
	if err := arraySubstrateSolarAbsorptanceMoved(dropComparisonRow(substrate, "power_margin_w")); err == nil || !strings.Contains(err.Error(), "缺少") {
		t.Fatalf("缺少功率裕度应拒绝: %v", err)
	}
	smallWatt := setComparisonDiff(substrate, "array_generation_w", 0.4)
	smallWatt.UnchangedQuantities = dropUnchangedName(smallWatt.UnchangedQuantities, "array_generation_w")
	if err := arraySubstrateSolarAbsorptanceMoved(smallWatt); err == nil || !strings.Contains(err.Error(), "不到 1 W") {
		t.Fatalf("瓦特差不到 1 W 应拒绝: %v", err)
	}
	listedSub := cloneComparison(substrate)
	listedSub.UnchangedQuantities = append(listedSub.UnchangedQuantities, "bus_load_w")
	if err := arraySubstrateSolarAbsorptanceMoved(listedSub); err == nil || !strings.Contains(err.Error(), "不改写成不变") {
		t.Fatalf("合成负载写成不变应拒绝: %v", err)
	}

	ir := mustFactorComparison(t, "../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-array-ir-emissivity.json", FactorArrayIREmissivity)
	if err := arrayIREmissivityMoved(ir); err != nil {
		t.Fatalf("已发表帆板红外发射率对照应通过发表门槛: %v", err)
	}
	if err := arrayIREmissivityMoved(dropComparisonRow(ir, ledger.NameBodyTemperatureHigh)); err == nil {
		t.Fatal("缺少本体温度应拒绝")
	}
	if err := arrayIREmissivityMoved(setComparisonDiff(ir, "power_margin_w", 2)); err == nil {
		t.Fatal("功率裕度移动应拒绝")
	}
}

func TestBodyFaceOpticalFactorRejectsEmptyCountRangeAndPartialMoves(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-body-solar-absorptance.json")
	if err := bodySolarAbsorptanceFactor(base, other); err != nil {
		t.Fatalf("已发表本体太阳吸收率方案应通过单因素核对: %v", err)
	}

	empty := cloneScheme(base)
	empty.Body.Faces = nil
	if err := bodySolarAbsorptanceFactor(empty, other); err == nil || !strings.Contains(err.Error(), "没有本体面") {
		t.Fatalf("空本体面应拒绝: %v", err)
	}

	short := cloneScheme(other)
	short.Body.Faces = short.Body.Faces[:len(short.Body.Faces)-1]
	if err := bodySolarAbsorptanceFactor(base, short); err == nil || !strings.Contains(err.Error(), "数量不一致") {
		t.Fatalf("面数不一致应拒绝: %v", err)
	}

	outOfRange := cloneScheme(other)
	for i := range outOfRange.Body.Faces {
		outOfRange.Body.Faces[i].SolarAbsorptance = 1.2
	}
	if err := bodySolarAbsorptanceFactor(base, outOfRange); err == nil || !strings.Contains(err.Error(), "[0, 1]") {
		t.Fatalf("超出范围应拒绝: %v", err)
	}

	unequal := cloneScheme(other)
	unequal.Body.Faces[1].SolarAbsorptance = 0.9
	if err := bodySolarAbsorptanceFactor(base, unequal); err == nil || !strings.Contains(err.Error(), "不相同") {
		t.Fatalf("各面数值不同应拒绝: %v", err)
	}

	extra := cloneScheme(other)
	extra.Body.Faces[0].IREmissivity = 0.1
	if err := bodySolarAbsorptanceFactor(base, extra); err == nil || !strings.Contains(err.Error(), "还有几何或光学差异") {
		t.Fatalf("夹带发射率应拒绝: %v", err)
	}

	same := cloneScheme(base)
	if err := bodySolarAbsorptanceFactor(base, same); err == nil || !strings.Contains(err.Error(), "没有变化") {
		t.Fatalf("没有变化应拒绝: %v", err)
	}

	oneFace := cloneScheme(other)
	oneFace.Body.Faces[0].SolarAbsorptance = base.Body.Faces[0].SolarAbsorptance
	if err := bodySolarAbsorptanceFactor(base, oneFace); err == nil || !strings.Contains(err.Error(), "不相同") {
		t.Fatalf("只改一面应拒绝: %v", err)
	}

	irOther, _ := load(t, "../../configs/schemes/scheme-body-ir-emissivity.json")
	if err := bodyIREmissivityFactor(base, irOther); err != nil {
		t.Fatalf("已发表本体红外发射率方案应通过单因素核对: %v", err)
	}
	if got := bodySolarAbsorptancePaths(2); len(got) != 2 || got[0] != "body.faces[0].solar_absorptance" {
		t.Fatalf("路径 = %v", got)
	}
	if got := bodyIREmissivityPaths(1); len(got) != 1 || got[0] != "body.faces[0].ir_emissivity" {
		t.Fatalf("发射率路径 = %v", got)
	}
}

func dropUnchangedName(names []string, drop string) []string {
	kept := make([]string, 0, len(names))
	for _, name := range names {
		if name != drop {
			kept = append(kept, name)
		}
	}
	return kept
}

func TestSharedBodyFaceChangeRejectsMismatchedPathsAndValues(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-body-solar-absorptance.json")
	changed, err := changedInputs(base, other)
	if err != nil {
		t.Fatal(err)
	}
	if !sharedBodySolarAbsorptanceChange(base, other, changed) {
		t.Fatal("共同本体太阳吸收率变化应识别为单因素")
	}
	if sharedBodyFaceChange(base, other, []string{"orbit.altitude_m.value"}, func(face core.BodyFace) float64 { return face.SolarAbsorptance }, bodySolarAbsorptancePaths) {
		t.Fatal("路径名单不对时不应识别")
	}
	empty := cloneScheme(base)
	empty.Body.Faces = nil
	if sharedBodyFaceChange(empty, other, changed, func(face core.BodyFace) float64 { return face.SolarAbsorptance }, bodySolarAbsorptancePaths) {
		t.Fatal("空本体面不应识别")
	}
	same := cloneScheme(base)
	if sharedBodySolarAbsorptanceChange(base, same, bodySolarAbsorptancePaths(len(base.Body.Faces))) {
		t.Fatal("数值未变不应识别")
	}
	unequal := cloneScheme(other)
	unequal.Body.Faces[1].SolarAbsorptance = 0.9
	if sharedBodySolarAbsorptanceChange(base, unequal, changed) {
		t.Fatal("各面数值不同不应识别")
	}
}
