package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestArrayEfficiencyTemperatureCoeffChangesGenerationOnly(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-efficiency-temperature-coeff.json")
	identity, canonical, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("常效率方案 A 的冻结身份变了: %s", identity)
	}
	if strings.Contains(string(canonical), "efficiency_temperature_coeff_per_k") {
		t.Fatal("系数为 0 时不应进入冻结身份")
	}
	for i := range base.SolarArrays {
		if base.SolarArrays[i].EfficiencyTemperatureCoeffPerK != 0 || other.SolarArrays[i].EfficiencyTemperatureCoeffPerK != -0.005 {
			t.Fatalf("翼 %d 系数 %g %g", i, base.SolarArrays[i].EfficiencyTemperatureCoeffPerK, other.SolarArrays[i].EfficiencyTemperatureCoeffPerK)
		}
	}
	positive := other
	positive.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	positive.SolarArrays[0].EfficiencyTemperatureCoeffPerK = 0.001
	positive.SolarArrays[1].EfficiencyTemperatureCoeffPerK = 0.001
	if err := core.Validate(positive); err == nil {
		t.Fatal("正的温度系数应被拒绝")
	}
	edge := other
	edge.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	edge.SolarArrays[0].EfficiencyTemperatureCoeffPerK = -0.006
	edge.SolarArrays[1].EfficiencyTemperatureCoeffPerK = -0.006
	if err := core.Validate(edge); err != nil {
		t.Fatal(err)
	}
	former := other
	former.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	former.SolarArrays[0].EfficiencyTemperatureCoeffPerK = -0.01
	former.SolarArrays[1].EfficiencyTemperatureCoeffPerK = -0.01
	if err := core.Validate(former); err == nil {
		t.Fatal("-0.01 1/K 不再允许")
	}
	steep := other
	steep.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	steep.SolarArrays[0].EfficiencyTemperatureCoeffPerK = -0.02
	steep.SolarArrays[1].EfficiencyTemperatureCoeffPerK = -0.02
	if err := core.Validate(steep); err == nil {
		t.Fatal("超出 [-0.006, 0] 的温度系数应被拒绝")
	}
	unequal := other
	unequal.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	unequal.SolarArrays[1].EfficiencyTemperatureCoeffPerK = -0.004
	if _, err := DeriveSingleFactor(base, unequal, FactorArrayEfficiencyTemperatureCoeff); err == nil {
		t.Fatal("两翼系数不同却被接受")
	}
	same := other
	same.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	same.SolarArrays[0].EfficiencyTemperatureCoeffPerK = 0
	same.SolarArrays[1].EfficiencyTemperatureCoeffPerK = 0
	if _, err := DeriveSingleFactor(base, same, FactorArrayEfficiencyTemperatureCoeff); err == nil {
		t.Fatal("系数没有变化却被接受")
	}
	derived, err := DeriveSingleFactor(base, other, FactorArrayEfficiencyTemperatureCoeff)
	if err != nil {
		t.Fatal(err)
	}
	baseResult, err := Run(base, baseHash)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	if baseResult.FrozenIdentity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("运行后的方案 A 身份变了: %s", baseResult.FrozenIdentity)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArrayEfficiencyTemperatureCoeff)
	if err != nil {
		t.Fatal(err)
	}
	wantChanged := []string{"solar_arrays[0].efficiency_temperature_coeff_per_k", "solar_arrays[1].efficiency_temperature_coeff_per_k"}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != ArrayEfficiencyTemperatureCoeffPath || !slices.Equal(cmp.Changed, wantChanged) {
		t.Fatalf("分类 %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	gen := mustLedger(t, baseResult.Ledger, "array_generation_w")
	if math.Abs(gen.Value-43.728951) > 5e-7 {
		t.Fatalf("常效率发电被改成 %g", gen.Value)
	}
	row := mustLedgerTerm(t, cmp, "array_generation_w")
	margin := mustLedgerTerm(t, cmp, "power_margin_w")
	if cell(true, row.A) != "43.728951" || cell(true, row.B) != "42.594431" || cell(true, row.Diff) != "-1.134521" {
		t.Fatalf("发电 %s %s %s", cell(true, row.A), cell(true, row.B), cell(true, row.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "12.594431" || cell(true, margin.Diff) != "-1.134521" {
		t.Fatalf("功率裕度 %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	for _, name := range []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k"} {
		temp := mustLedgerTerm(t, cmp, name)
		if cell(true, temp.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 不应随电修正变化: %s %v", name, cell(true, temp.Diff), cmp.UnchangedQuantities)
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 被写成不变", name)
		}
	}
	text := FormatCompare(cmp)
	if !strings.Contains(text, "一次电修正") || !strings.Contains(text, "不是 DET") || !strings.Contains(text, "不把修正写成 0 K") || !strings.Contains(text, "偏陡的假定灵敏度") || !strings.Contains(text, "不是可靠的冷况增益") {
		t.Fatal("对照没有写明一次电修正的边界")
	}
	assertWatched(t, cmp)

	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	derivedB, err := DeriveSingleFactor(schemeB, other, FactorArrayEfficiencyTemperatureCoeff)
	if err != nil {
		t.Fatal(err)
	}
	baseB, err := Run(schemeB, hashB)
	if err != nil {
		t.Fatal(err)
	}
	resultB, err := Run(derivedB, strings.Repeat("b", 64))
	if err != nil {
		t.Fatal(err)
	}
	cmpB, err := CompareDerived(schemeB, other, derivedB, baseB, resultB, FactorArrayEfficiencyTemperatureCoeff)
	if err != nil {
		t.Fatal(err)
	}
	genB := mustLedgerTerm(t, cmpB, "array_generation_w")
	if cell(true, genB.A) != "10.774676" || cell(true, genB.B) != "14.007976" || cell(true, genB.Diff) != "3.233300" {
		t.Fatalf("方案 B 发电 %s %s %s", cell(true, genB.A), cell(true, genB.B), cell(true, genB.Diff))
	}
	low := mustLedgerTerm(t, cmpB, "array_temperature_envelope_low_k")
	if low.APresent || low.BPresent || low.DiffPresent || slices.Contains(cmpB.UnchangedQuantities, "array_temperature_envelope_low_k") {
		t.Fatalf("方案 B 帆板低值应保持缺失: %+v %v", low, cmpB.UnchangedQuantities)
	}
	high := mustLedgerTerm(t, cmpB, "array_temperature_envelope_high_k")
	if cell(true, high.A) != "239.983356" || cell(true, high.Diff) != "0.000000" || !slices.Contains(cmpB.UnchangedQuantities, "array_temperature_envelope_high_k") {
		t.Fatalf("方案 B 帆板高值 %s %s", cell(true, high.A), cell(true, high.Diff))
	}
	loadJ := mustEclipse(t, cmpB.Eclipse, "eclipse_load_energy_j")
	marginJ := mustEclipse(t, cmpB.Eclipse, "eclipse_energy_margin_j")
	if cell(true, loadJ.A) != "61877.410238" || loadJ.Diff != 0 || cell(true, marginJ.A) != "-18677.410238" || marginJ.Diff != 0 {
		t.Fatalf("方案 B 地影焦耳变了 %s %s", cell(true, loadJ.A), cell(true, marginJ.A))
	}
}

func TestIAMScalesBeamAndArrayTemperature(t *testing.T) {
	base, hash := load(t, "../../configs/schemes/scheme-a.json")
	canonical, err := core.Canonical(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(canonical), "iam_b0") {
		t.Fatal("默认 0 进入了冻结身份")
	}
	identity, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("方案 A 冻结身份变了: %s", identity)
	}
	explicit := base
	explicit.Assumptions.IamB0 = 0
	same, _, err := core.Identity(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if same != identity {
		t.Fatal("写明的 0 与缺省字段不是同一个冻结身份")
	}
	other, _ := load(t, "../../configs/schemes/scheme-iam.json")
	if other.Assumptions.IamB0 != 3 || base.Assumptions.IamB0 != 0 || other.Assumptions.LineLossFraction != 0 {
		t.Fatalf("入射角修正 %g %g，线损 %g", base.Assumptions.IamB0, other.Assumptions.IamB0, other.Assumptions.LineLossFraction)
	}
	tooSteep := other
	tooSteep.Assumptions.IamB0 = core.IamB0Max + 1
	if _, err := DeriveSingleFactor(base, tooSteep, FactorIAM); err == nil {
		t.Fatal("超出范围的入射角修正系数应被拒绝")
	}
	negative := other
	negative.Assumptions.IamB0 = -0.1
	if _, err := DeriveSingleFactor(base, negative, FactorIAM); err == nil {
		t.Fatal("负的入射角修正系数应被拒绝")
	}
	sameValue := base
	if _, err := DeriveSingleFactor(base, sameValue, FactorIAM); err == nil {
		t.Fatal("入射角修正系数没有变化却被接受")
	}
	derived, err := DeriveSingleFactor(base, other, FactorIAM)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.IamB0 != 3 {
		t.Fatalf("派生系数 %g", derived.Assumptions.IamB0)
	}
	baseResult, err := Run(base, hash)
	if err != nil {
		t.Fatal(err)
	}
	derivedHash, _, err := core.Identity(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, derivedHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorIAM)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != IamB0Path || !slices.Equal(cmp.Changed, []string{IamB0Path}) {
		t.Fatalf("分类 %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	gen := mustLedgerTerm(t, cmp, "array_generation_w")
	margin := mustLedgerTerm(t, cmp, "power_margin_w")
	if cell(true, gen.A) != "43.728951" || cell(true, gen.B) != "42.626605" || cell(true, gen.Diff) != "-1.102346" {
		t.Fatalf("发电 %s %s %s", cell(true, gen.A), cell(true, gen.B), cell(true, gen.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "12.626605" || cell(true, margin.Diff) != "-1.102346" {
		t.Fatalf("裕度 %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	for _, name := range []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k"} {
		row := mustLedgerTerm(t, cmp, name)
		if cell(true, row.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值 %s", name, cell(true, row.Diff))
		}
	}
	for _, name := range []string{"array_temperature_envelope_low_k", "array_temperature_envelope_high_k"} {
		row := mustLedgerTerm(t, cmp, name)
		if cell(true, row.A) != "305.188877" || cell(true, row.B) != "303.247076" || cell(true, row.Diff) != "-1.941801" || slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s %s %s %s", name, cell(true, row.A), cell(true, row.B), cell(true, row.Diff))
		}
	}
	for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, banned) {
			t.Fatalf("%s 被写成不变", banned)
		}
	}
	restored := derived
	restored.Assumptions.IamB0 = 0
	restoredHash, _, err := core.Identity(restored)
	if err != nil {
		t.Fatal(err)
	}
	restoredResult, err := Run(restored, restoredHash)
	if err != nil {
		t.Fatal(err)
	}
	if mustRow(t, restoredResult.Auxiliary, "generated_power_w") != mustRow(t, baseResult.Auxiliary, "generated_power_w") {
		t.Fatal("关闭入射角修正后没有回到原发电")
	}

	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	derivedB, err := DeriveSingleFactor(schemeB, other, FactorIAM)
	if err != nil {
		t.Fatal(err)
	}
	baseB, err := Run(schemeB, hashB)
	if err != nil {
		t.Fatal(err)
	}
	hashDerivedB, _, err := core.Identity(derivedB)
	if err != nil {
		t.Fatal(err)
	}
	resultB, err := Run(derivedB, hashDerivedB)
	if err != nil {
		t.Fatal(err)
	}
	cmpB, err := CompareDerived(schemeB, other, derivedB, baseB, resultB, FactorIAM)
	if err != nil {
		t.Fatal(err)
	}
	genB := mustLedgerTerm(t, cmpB, "array_generation_w")
	marginB := mustLedgerTerm(t, cmpB, "power_margin_w")
	if cell(true, genB.A) != "10.774676" || cell(true, genB.B) != "0.000000" || cell(true, genB.Diff) != "-10.774676" {
		t.Fatalf("方案 B 发电 %s %s %s", cell(true, genB.A), cell(true, genB.B), cell(true, genB.Diff))
	}
	if cell(true, marginB.A) != "-19.225324" || cell(true, marginB.B) != "-30.000000" || cell(true, marginB.Diff) != "-10.774676" {
		t.Fatalf("方案 B 裕度 %s %s %s", cell(true, marginB.A), cell(true, marginB.B), cell(true, marginB.Diff))
	}
	arrayLow := mustLedgerTerm(t, cmpB, "array_temperature_envelope_low_k")
	arrayHigh := mustLedgerTerm(t, cmpB, "array_temperature_envelope_high_k")
	if arrayLow.APresent || arrayLow.BPresent || slices.Contains(cmpB.UnchangedQuantities, "array_temperature_envelope_low_k") {
		t.Fatal("方案 B 两侧都缺失的帆板低温被写成不变或 0 K")
	}
	if !arrayHigh.APresent || arrayHigh.BPresent || cell(true, arrayHigh.A) != "239.983356" || slices.Contains(cmpB.UnchangedQuantities, "array_temperature_envelope_high_k") {
		t.Fatalf("方案 B 帆板高温 %s present %v %v", cell(true, arrayHigh.A), arrayHigh.APresent, arrayHigh.BPresent)
	}
	for _, name := range []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k"} {
		if !slices.Contains(cmpB.UnchangedQuantities, name) {
			t.Fatalf("方案 B %s 没有保持", name)
		}
	}
}

func TestEOLScalesEffectiveEfficiencyAndArrayTemperature(t *testing.T) {
	base, hash := load(t, "../../configs/schemes/scheme-a.json")
	canonical, err := core.Canonical(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(canonical), "eol_degradation") {
		t.Fatal("默认 0 进入了冻结身份")
	}
	identity, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("方案 A 冻结身份变了: %s", identity)
	}
	explicit := base
	explicit.Assumptions.EOLDegradation = 0
	same, _, err := core.Identity(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if same != identity {
		t.Fatal("写明的 0 与缺省字段不是同一个冻结身份")
	}
	other, _ := load(t, "../../configs/schemes/scheme-eol.json")
	if other.Assumptions.EOLDegradation != 0.03 || base.Assumptions.EOLDegradation != 0 || other.Assumptions.IamB0 != 0 || other.Assumptions.LineLossFraction != 0 {
		t.Fatalf("寿命末期 %g，初态 %g，入射角 %g，线损 %g", other.Assumptions.EOLDegradation, base.Assumptions.EOLDegradation, other.Assumptions.IamB0, other.Assumptions.LineLossFraction)
	}
	full := other
	full.Assumptions.EOLDegradation = 1
	if _, err := DeriveSingleFactor(base, full, FactorEOL); err == nil {
		t.Fatal("寿命末期退化分数 1 应被拒绝")
	}
	negative := other
	negative.Assumptions.EOLDegradation = -0.01
	if _, err := DeriveSingleFactor(base, negative, FactorEOL); err == nil {
		t.Fatal("负的寿命末期退化分数应被拒绝")
	}
	sameValue := base
	if _, err := DeriveSingleFactor(base, sameValue, FactorEOL); err == nil {
		t.Fatal("寿命末期退化分数没有变化却被接受")
	}
	derived, err := DeriveSingleFactor(base, other, FactorEOL)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.EOLDegradation != 0.03 || derived.Assumptions.IamB0 != 0 || derived.Assumptions.LineLossFraction != 0 {
		t.Fatalf("派生分数 %g，入射角 %g，线损 %g", derived.Assumptions.EOLDegradation, derived.Assumptions.IamB0, derived.Assumptions.LineLossFraction)
	}
	baseResult, err := Run(base, hash)
	if err != nil {
		t.Fatal(err)
	}
	derivedHash, _, err := core.Identity(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, derivedHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorEOL)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != EOLDegradationPath || !slices.Equal(cmp.Changed, []string{EOLDegradationPath}) {
		t.Fatalf("分类 %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	gen := mustLedgerTerm(t, cmp, "array_generation_w")
	margin := mustLedgerTerm(t, cmp, "power_margin_w")
	if cell(true, gen.A) != "43.728951" || cell(true, gen.B) != "42.417083" || cell(true, gen.Diff) != "-1.311869" {
		t.Fatalf("发电 %s %s %s", cell(true, gen.A), cell(true, gen.B), cell(true, gen.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "12.417083" || cell(true, margin.Diff) != "-1.311869" {
		t.Fatalf("裕度 %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	for _, name := range []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k"} {
		row := mustLedgerTerm(t, cmp, name)
		if cell(true, row.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值 %s", name, cell(true, row.Diff))
		}
	}
	for _, name := range []string{"array_temperature_envelope_low_k", "array_temperature_envelope_high_k"} {
		row := mustLedgerTerm(t, cmp, name)
		if cell(true, row.A) != "305.188877" || cell(true, row.B) != "306.102402" || cell(true, row.Diff) != "0.913525" || slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s %s %s %s", name, cell(true, row.A), cell(true, row.B), cell(true, row.Diff))
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Diff != 0 || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值 %g", name, row.Diff)
		}
	}
	for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, banned) {
			t.Fatalf("%s 被写成不变", banned)
		}
	}
	text := FormatCompare(cmp)
	if !strings.Contains(text, "有效电池效率") || !strings.Contains(text, "不取设计裕度") || !strings.Contains(text, "不是讲义里的剩余 93%") {
		t.Fatal("对照没有写明寿命末期的边界")
	}
	restored := derived
	restored.Assumptions.EOLDegradation = 0
	restoredCanonical, err := core.Canonical(restored)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(restoredCanonical), "eol_degradation") {
		t.Fatal("关闭寿命末期后退化分数仍留在冻结身份里")
	}
	restoredHash, _, err := core.Identity(restored)
	if err != nil {
		t.Fatal(err)
	}
	restoredResult, err := Run(restored, restoredHash)
	if err != nil {
		t.Fatal(err)
	}
	if mustRow(t, restoredResult.Auxiliary, "generated_power_w") != mustRow(t, baseResult.Auxiliary, "generated_power_w") {
		t.Fatal("关闭寿命末期退化后没有回到原发电")
	}

	lecture := other
	lecture.Assumptions.EOLDegradation = 0.07
	lectureDerived, err := DeriveSingleFactor(base, lecture, FactorEOL)
	if err != nil {
		t.Fatal(err)
	}
	lectureHash, _, err := core.Identity(lectureDerived)
	if err != nil {
		t.Fatal(err)
	}
	lectureResult, err := Run(lectureDerived, lectureHash)
	if err != nil {
		t.Fatal(err)
	}
	lectureCmp, err := Compare(base, baseResult, lectureDerived, lectureResult)
	if err != nil {
		t.Fatal(err)
	}
	lectureGen := mustLedgerTerm(t, lectureCmp, "array_generation_w")
	if cell(true, lectureGen.A) != "43.728951" || cell(true, lectureGen.Diff) != "-3.061027" {
		t.Fatalf("讲义量级 0.07 的方案 A 发电 %s %s %s", cell(true, lectureGen.A), cell(true, lectureGen.B), cell(true, lectureGen.Diff))
	}
	if math.Abs(lectureGen.Diff) < 1 {
		t.Fatal("讲义量级 7% 在方案 A 上不到 1 W，文档不能说它高于发表门槛")
	}

	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	derivedB, err := DeriveSingleFactor(schemeB, other, FactorEOL)
	if err != nil {
		t.Fatal(err)
	}
	baseB, err := Run(schemeB, hashB)
	if err != nil {
		t.Fatal(err)
	}
	hashDerivedB, _, err := core.Identity(derivedB)
	if err != nil {
		t.Fatal(err)
	}
	resultB, err := Run(derivedB, hashDerivedB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompareDerived(schemeB, other, derivedB, baseB, resultB, FactorEOL); err == nil {
		t.Fatal("方案 B 上 0.03 的绝对差不到 1 W，却被发表")
	}
	raw, err := Compare(schemeB, baseB, derivedB, resultB)
	if err != nil {
		t.Fatal(err)
	}
	genB := mustLedgerTerm(t, raw, "array_generation_w")
	marginB := mustLedgerTerm(t, raw, "power_margin_w")
	if cell(true, genB.A) != "10.774676" || cell(true, genB.B) != "10.451436" || cell(true, genB.Diff) != "-0.323240" || math.Abs(genB.Diff) >= 1 {
		t.Fatalf("方案 B 发电 %s %s %s", cell(true, genB.A), cell(true, genB.B), cell(true, genB.Diff))
	}
	if cell(true, marginB.A) != "-19.225324" || cell(true, marginB.B) != "-19.548564" || cell(true, marginB.Diff) != "-0.323240" {
		t.Fatalf("方案 B 裕度 %s %s %s", cell(true, marginB.A), cell(true, marginB.B), cell(true, marginB.Diff))
	}
	arrayLow := mustLedgerTerm(t, raw, "array_temperature_envelope_low_k")
	arrayHigh := mustLedgerTerm(t, raw, "array_temperature_envelope_high_k")
	if arrayLow.APresent || arrayLow.BPresent || slices.Contains(raw.UnchangedQuantities, "array_temperature_envelope_low_k") {
		t.Fatal("方案 B 两侧都缺失的帆板低温被写成不变或 0 K")
	}
	if !arrayHigh.APresent || !arrayHigh.BPresent || cell(true, arrayHigh.A) != "239.983356" || cell(true, arrayHigh.B) != "240.701701" || cell(true, arrayHigh.Diff) != "0.718345" {
		t.Fatalf("方案 B 帆板高温 %s %s %s", cell(true, arrayHigh.A), cell(true, arrayHigh.B), cell(true, arrayHigh.Diff))
	}
	for _, name := range []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k"} {
		row := mustLedgerTerm(t, raw, name)
		if cell(true, row.Diff) != "0.000000" {
			t.Fatalf("方案 B %s 差值 %s", name, cell(true, row.Diff))
		}
	}
}

func TestLineLossScalesGenerationOnly(t *testing.T) {
	base, hash := load(t, "../../configs/schemes/scheme-a.json")
	canonical, err := core.Canonical(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(canonical), "line_loss_fraction") {
		t.Fatal("默认 0 进入了冻结身份")
	}
	identity, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("方案 A 冻结身份变了: %s", identity)
	}
	explicit := base
	explicit.Assumptions.LineLossFraction = 0
	same, _, err := core.Identity(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if same != identity {
		t.Fatal("写明的 0 与缺省字段不是同一个冻结身份")
	}
	other, _ := load(t, "../../configs/schemes/scheme-line-loss.json")
	if other.Assumptions.LineLossFraction != 0.05 || base.Assumptions.LineLossFraction != 0 {
		t.Fatalf("线损分数 %g %g", base.Assumptions.LineLossFraction, other.Assumptions.LineLossFraction)
	}
	full := other
	full.Assumptions.LineLossFraction = 1
	if _, err := DeriveSingleFactor(base, full, FactorLineLoss); err == nil {
		t.Fatal("线损分数 1 应被拒绝")
	}
	negative := other
	negative.Assumptions.LineLossFraction = -0.01
	if _, err := DeriveSingleFactor(base, negative, FactorLineLoss); err == nil {
		t.Fatal("负的线损分数应被拒绝")
	}
	sameValue := base
	if _, err := DeriveSingleFactor(base, sameValue, FactorLineLoss); err == nil {
		t.Fatal("线损分数没有变化却被接受")
	}
	derived, err := DeriveSingleFactor(base, other, FactorLineLoss)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.LineLossFraction != 0.05 {
		t.Fatalf("派生分数 %g", derived.Assumptions.LineLossFraction)
	}
	baseResult, err := Run(base, hash)
	if err != nil {
		t.Fatal(err)
	}
	derivedHash, _, err := core.Identity(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, derivedHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorLineLoss)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != LineLossFractionPath || !slices.Equal(cmp.Changed, []string{LineLossFractionPath}) {
		t.Fatalf("分类 %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	gen := mustLedgerTerm(t, cmp, "array_generation_w")
	margin := mustLedgerTerm(t, cmp, "power_margin_w")
	if cell(true, gen.A) != "43.728951" || cell(true, gen.B) != "41.542504" || cell(true, gen.Diff) != "-2.186448" {
		t.Fatalf("发电 %s %s %s", cell(true, gen.A), cell(true, gen.B), cell(true, gen.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "11.542504" || cell(true, margin.Diff) != "-2.186448" {
		t.Fatalf("裕度 %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	for _, name := range []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k"} {
		row := mustLedgerTerm(t, cmp, name)
		if cell(true, row.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值 %s", name, cell(true, row.Diff))
		}
	}
	restored := derived
	restored.Assumptions.LineLossFraction = 0
	restoredHash, _, err := core.Identity(restored)
	if err != nil {
		t.Fatal(err)
	}
	restoredResult, err := Run(restored, restoredHash)
	if err != nil {
		t.Fatal(err)
	}
	if mustRow(t, restoredResult.Auxiliary, "generated_power_w") != mustRow(t, baseResult.Auxiliary, "generated_power_w") {
		t.Fatal("关闭线损后没有回到原发电")
	}

	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	derivedB, err := DeriveSingleFactor(schemeB, other, FactorLineLoss)
	if err != nil {
		t.Fatal(err)
	}
	baseB, err := Run(schemeB, hashB)
	if err != nil {
		t.Fatal(err)
	}
	hashDerivedB, _, err := core.Identity(derivedB)
	if err != nil {
		t.Fatal(err)
	}
	resultB, err := Run(derivedB, hashDerivedB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompareDerived(schemeB, other, derivedB, baseB, resultB, FactorLineLoss); err == nil {
		t.Fatal("方案 B 上 0.05 的绝对差不到 1 W，却被发表")
	}
	raw, err := Compare(schemeB, baseB, derivedB, resultB)
	if err != nil {
		t.Fatal(err)
	}
	genB := mustLedgerTerm(t, raw, "array_generation_w")
	marginB := mustLedgerTerm(t, raw, "power_margin_w")
	if cell(true, genB.A) != "10.774676" || cell(true, genB.B) != "10.235942" || cell(true, genB.Diff) != "-0.538734" {
		t.Fatalf("方案 B 发电 %s %s %s", cell(true, genB.A), cell(true, genB.B), cell(true, genB.Diff))
	}
	if cell(true, marginB.A) != "-19.225324" || cell(true, marginB.B) != "-19.764058" || cell(true, marginB.Diff) != "-0.538734" || math.Abs(genB.Diff) >= 1 {
		t.Fatalf("方案 B 裕度 %s %s %s", cell(true, marginB.A), cell(true, marginB.B), cell(true, marginB.Diff))
	}
	for _, name := range []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "array_temperature_envelope_high_k"} {
		row := mustLedgerTerm(t, raw, name)
		if !row.APresent || !row.BPresent || cell(true, row.Diff) != "0.000000" {
			t.Fatalf("方案 B %s %s", name, cell(true, row.Diff))
		}
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		var found bool
		for _, row := range raw.Eclipse {
			if row.Name != name {
				continue
			}
			found = true
			if cell(true, row.Diff) != "0.000000" {
				t.Fatalf("方案 B 地影焦耳 %s %s", name, cell(true, row.Diff))
			}
		}
		if !found {
			t.Fatalf("缺少 %s", name)
		}
	}
}

func TestDesignMarginScalesGenerationOnly(t *testing.T) {
	base, hash := load(t, "../../configs/schemes/scheme-a.json")
	canonical, err := core.Canonical(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(canonical), "design_margin_fraction") {
		t.Fatal("默认 0 进入了冻结身份")
	}
	identity, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("方案 A 冻结身份变了: %s", identity)
	}
	explicit := base
	explicit.Assumptions.DesignMarginFraction = 0
	same, _, err := core.Identity(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if same != identity {
		t.Fatal("写明的 0 与缺省字段不是同一个冻结身份")
	}
	other, _ := load(t, "../../configs/schemes/scheme-design-margin.json")
	if other.Assumptions.DesignMarginFraction != 0.03 || base.Assumptions.DesignMarginFraction != 0 || other.Assumptions.LineLossFraction != 0 || other.Assumptions.EOLDegradation != 0 || other.Assumptions.IamB0 != 0 {
		t.Fatalf("设计裕度 %g，初态 %g，线损 %g，寿命末期 %g，入射角 %g", other.Assumptions.DesignMarginFraction, base.Assumptions.DesignMarginFraction, other.Assumptions.LineLossFraction, other.Assumptions.EOLDegradation, other.Assumptions.IamB0)
	}
	full := other
	full.Assumptions.DesignMarginFraction = 1
	if _, err := DeriveSingleFactor(base, full, FactorDesignMargin); err == nil {
		t.Fatal("设计裕度分数 1 应被拒绝")
	}
	negative := other
	negative.Assumptions.DesignMarginFraction = -0.01
	if _, err := DeriveSingleFactor(base, negative, FactorDesignMargin); err == nil {
		t.Fatal("负的设计裕度分数应被拒绝")
	}
	sameValue := base
	if _, err := DeriveSingleFactor(base, sameValue, FactorDesignMargin); err == nil {
		t.Fatal("设计裕度分数没有变化却被接受")
	}
	derived, err := DeriveSingleFactor(base, other, FactorDesignMargin)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.DesignMarginFraction != 0.03 || derived.Assumptions.LineLossFraction != 0 || derived.Assumptions.EOLDegradation != 0 {
		t.Fatalf("派生分数 %g，线损 %g，寿命末期 %g", derived.Assumptions.DesignMarginFraction, derived.Assumptions.LineLossFraction, derived.Assumptions.EOLDegradation)
	}
	baseResult, err := Run(base, hash)
	if err != nil {
		t.Fatal(err)
	}
	derivedHash, _, err := core.Identity(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, derivedHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorDesignMargin)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != DesignMarginFractionPath || !slices.Equal(cmp.Changed, []string{DesignMarginFractionPath}) {
		t.Fatalf("分类 %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	text := FormatCompare(cmp)
	if !strings.Contains(text, "规划降额") || !strings.Contains(text, "不抄讲义里的百分数") || !strings.Contains(text, "不是为了跨过门槛而故意加大的陡峭假设") {
		t.Fatal("对照没有写明设计裕度的边界")
	}
	gen := mustLedgerTerm(t, cmp, "array_generation_w")
	margin := mustLedgerTerm(t, cmp, "power_margin_w")
	if cell(true, gen.A) != "43.728951" || cell(true, gen.B) != "42.417083" || cell(true, gen.Diff) != "-1.311869" {
		t.Fatalf("发电 %s %s %s", cell(true, gen.A), cell(true, gen.B), cell(true, gen.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "12.417083" || cell(true, margin.Diff) != "-1.311869" {
		t.Fatalf("裕度 %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	for _, name := range []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k"} {
		row := mustLedgerTerm(t, cmp, name)
		if cell(true, row.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值 %s", name, cell(true, row.Diff))
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 被写成不变", name)
		}
	}
	restored := derived
	restored.Assumptions.DesignMarginFraction = 0
	restoredCanonical, err := core.Canonical(restored)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(restoredCanonical), "design_margin_fraction") {
		t.Fatal("关闭设计裕度后分数仍留在冻结身份里")
	}
	restoredHash, _, err := core.Identity(restored)
	if err != nil {
		t.Fatal(err)
	}
	restoredResult, err := Run(restored, restoredHash)
	if err != nil {
		t.Fatal(err)
	}
	if mustRow(t, restoredResult.Auxiliary, "generated_power_w") != mustRow(t, baseResult.Auxiliary, "generated_power_w") {
		t.Fatal("关闭设计裕度后没有回到原发电")
	}

	for _, item := range []struct {
		frac float64
		b    string
		diff string
	}{
		{0.10, "39.356056", "-4.372895"},
		{0.20, "34.983161", "-8.745790"},
	} {
		lecture := other
		lecture.Assumptions.DesignMarginFraction = item.frac
		lectureDerived, err := DeriveSingleFactor(base, lecture, FactorDesignMargin)
		if err != nil {
			t.Fatal(err)
		}
		lectureHash, _, err := core.Identity(lectureDerived)
		if err != nil {
			t.Fatal(err)
		}
		lectureResult, err := Run(lectureDerived, lectureHash)
		if err != nil {
			t.Fatal(err)
		}
		lectureCmp, err := Compare(base, baseResult, lectureDerived, lectureResult)
		if err != nil {
			t.Fatal(err)
		}
		lectureGen := mustLedgerTerm(t, lectureCmp, "array_generation_w")
		if cell(true, lectureGen.A) != "43.728951" || cell(true, lectureGen.B) != item.b || cell(true, lectureGen.Diff) != item.diff || math.Abs(lectureGen.Diff) < 1 {
			t.Fatalf("讲义量级 %g 的方案 A 发电 %s %s %s", item.frac, cell(true, lectureGen.A), cell(true, lectureGen.B), cell(true, lectureGen.Diff))
		}
	}

	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	derivedB, err := DeriveSingleFactor(schemeB, other, FactorDesignMargin)
	if err != nil {
		t.Fatal(err)
	}
	baseB, err := Run(schemeB, hashB)
	if err != nil {
		t.Fatal(err)
	}
	hashDerivedB, _, err := core.Identity(derivedB)
	if err != nil {
		t.Fatal(err)
	}
	resultB, err := Run(derivedB, hashDerivedB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompareDerived(schemeB, other, derivedB, baseB, resultB, FactorDesignMargin); err == nil {
		t.Fatal("方案 B 上 0.03 的绝对差不到 1 W，却被发表")
	}
	raw, err := Compare(schemeB, baseB, derivedB, resultB)
	if err != nil {
		t.Fatal(err)
	}
	genB := mustLedgerTerm(t, raw, "array_generation_w")
	marginB := mustLedgerTerm(t, raw, "power_margin_w")
	if cell(true, genB.A) != "10.774676" || cell(true, genB.B) != "10.451436" || cell(true, genB.Diff) != "-0.323240" || math.Abs(genB.Diff) >= 1 {
		t.Fatalf("方案 B 发电 %s %s %s", cell(true, genB.A), cell(true, genB.B), cell(true, genB.Diff))
	}
	if cell(true, marginB.A) != "-19.225324" || cell(true, marginB.B) != "-19.548564" || cell(true, marginB.Diff) != "-0.323240" {
		t.Fatalf("方案 B 裕度 %s %s %s", cell(true, marginB.A), cell(true, marginB.B), cell(true, marginB.Diff))
	}
	arrayLow := mustLedgerTerm(t, raw, "array_temperature_envelope_low_k")
	arrayHigh := mustLedgerTerm(t, raw, "array_temperature_envelope_high_k")
	if arrayLow.APresent || arrayLow.BPresent || slices.Contains(raw.UnchangedQuantities, "array_temperature_envelope_low_k") {
		t.Fatal("方案 B 两侧都缺失的帆板低温被写成不变或 0 K")
	}
	if !arrayHigh.APresent || !arrayHigh.BPresent || cell(true, arrayHigh.A) != "239.983356" || cell(true, arrayHigh.B) != "239.983356" || cell(true, arrayHigh.Diff) != "0.000000" {
		t.Fatalf("方案 B 帆板高温 %s %s %s", cell(true, arrayHigh.A), cell(true, arrayHigh.B), cell(true, arrayHigh.Diff))
	}
	for _, name := range []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k"} {
		row := mustLedgerTerm(t, raw, name)
		if cell(true, row.Diff) != "0.000000" {
			t.Fatalf("方案 B %s 差值 %s", name, cell(true, row.Diff))
		}
	}
}
