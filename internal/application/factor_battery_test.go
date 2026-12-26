package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
)

func TestBatteryCapacityChangesEclipseJoulesOnly(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-battery.json")
	if base.Assumptions.Battery.EnergyCapacityJ.Value != 54000 || other.Assumptions.Battery.EnergyCapacityJ.Value != 108000 {
		t.Fatalf("容量 = %g %g", base.Assumptions.Battery.EnergyCapacityJ.Value, other.Assumptions.Battery.EnergyCapacityJ.Value)
	}
	if base.Assumptions.Battery.UsableFraction.Value != other.Assumptions.Battery.UsableFraction.Value {
		t.Fatal("可用比例应当相同")
	}
	dawn, dawnHash := load(t, "../../configs/schemes/scheme-a.json")
	dawnResult, err := Run(dawn, dawnHash)
	if err != nil {
		t.Fatal(err)
	}
	if dawnResult.Eclipse.Verdict != battery.VerdictCarries {
		t.Fatalf("方案 A 无地影时结论 = %s", dawnResult.Eclipse.Verdict)
	}
	dawnLoad, _ := dawnResult.Eclipse.Value("eclipse_load_energy_j")
	dawnGen, _ := dawnResult.Eclipse.Value("eclipse_generation_energy_j")
	if dawnLoad != 0 || dawnGen != 0 {
		t.Fatalf("方案 A 地影能量 = 抽取 %g，发电 %g", dawnLoad, dawnGen)
	}
	derived, err := DeriveSingleFactor(base, other, FactorBatteryCapacity)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	baseResult, err := Run(base, baseHash)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, sum)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorBatteryCapacity)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != "assumptions.battery.energy_capacity_j.value" || !slices.Equal(cmp.Changed, []string{"assumptions.battery.energy_capacity_j.value"}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("蓄电池单因素没有共享采样时刻")
	}
	for _, name := range []string{"orbit_altitude_m", "nodal_local_time_h", "illumination_sunlit_fraction", "eclipse_duration_s", "power_margin_w"} {
		row := mustCompare(t, cmp.Rows, name)
		if !row.DiffPresent || row.Diff != 0 {
			t.Fatalf("%s 差值 = %g present %v", name, row.Diff, row.DiffPresent)
		}
	}
	wattMargin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if wattMargin.Unit != "W" || !wattMargin.DiffPresent || wattMargin.Diff != 0 {
		t.Fatalf("功率裕度被容量改动: %+v", wattMargin)
	}
	for _, row := range cmp.Ledger {
		if row.Unit == "J" || strings.Contains(row.Name, "energy_j") {
			t.Fatalf("账本含有焦耳项 %s", row.Name)
		}
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	usableJ := mustEclipse(t, cmp.Eclipse, "battery_usable_energy_j")
	marginJ := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if loadJ.Unit != "J" || loadJ.Role != battery.RoleEclipseJoule || loadJ.Sign != battery.SignNotInPowerTotal || loadJ.Marking != "simulated" {
		t.Fatalf("负载抽取行 = %+v", loadJ)
	}
	if base.Assumptions.EclipseLoadW.Value != 30 || base.Assumptions.SunlitLoadW.Value != 30 {
		t.Fatal("默认两段负载都应是 30 W，地影焦耳才与原先一致")
	}
	if mustRow(t, baseResult.Auxiliary, "bus_load_w") != 30 {
		t.Fatal("两段负载同为 30 W 时，合成的轨道平均负载应为 30 W")
	}
	if loadJ.Owner != "assumptions.eclipse_load_w" {
		t.Fatalf("负载抽取所有者 = %s", loadJ.Owner)
	}
	if !loadJ.DiffPresent || loadJ.Diff != 0 || math.Abs(loadJ.A-base.Assumptions.EclipseLoadW.Value*duration.A) > 1e-6 {
		t.Fatalf("负载抽取 %g，时长 %g，差值 %g", loadJ.A, duration.A, loadJ.Diff)
	}
	if genJ.A != 0 || genJ.B != 0 || genJ.Diff != 0 {
		t.Fatalf("地影发电不是 0: %+v", genJ)
	}
	if math.Abs(usableJ.A-54000*0.8) > 1e-9 || math.Abs(usableJ.B-108000*0.8) > 1e-9 || usableJ.Diff <= 0 {
		t.Fatalf("可用能量 = %g %g %g", usableJ.A, usableJ.B, usableJ.Diff)
	}
	if math.Abs(marginJ.A-(usableJ.A+genJ.A-loadJ.A)) > 1e-6 || math.Abs(marginJ.Diff-(usableJ.Diff)) > 1e-6 {
		t.Fatalf("余量 %g 差值 %g，可用差值 %g", marginJ.A, marginJ.Diff, usableJ.Diff)
	}
	if marginJ.A >= 0 || marginJ.B < 0 {
		t.Fatalf("余量没有从亏缺变成可携带: %g %g", marginJ.A, marginJ.B)
	}
	if cmp.VerdictA != battery.VerdictDeficit || cmp.VerdictB != battery.VerdictCarries {
		t.Fatalf("结论 = %s %s", cmp.VerdictA, cmp.VerdictB)
	}
	if math.Abs(wattMargin.A-(mustLedgerCompare(t, cmp.Ledger, "array_generation_w").A+mustLedgerCompare(t, cmp.Ledger, "bus_load_w").A)) > 1e-9 {
		t.Fatal("功率裕度不是瓦特端口之和")
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"derived_factor: battery_capacity",
		"derived_base: scheme-b",
		"derived_other: scheme-battery",
		"derived_source: canonical_bytes",
		"changed_inputs: assumptions.battery.energy_capacity_j.value",
		"仅蓄电池能量容量发生变化",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_verdict\tscheme_a\tdeficit\tsimulated",
		"eclipse_verdict\tscheme_b\tcarries\tsimulated",
		"scientific_status: unverified",
		"domain\tbattery\t",
		"不进入 power_margin_w",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "ledger\teclipse_load_energy_j") || strings.Contains(text, "ledger\teclipse_energy_margin_j") {
		t.Fatal("焦耳项进入了账本段")
	}
}

func TestBatteryUsableFractionSchemeADoesNotMoveWattsOrTemperature(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-battery-usable-fraction.json")
	if base.Assumptions.Battery.UsableFraction.Value != 0.8 || other.Assumptions.Battery.UsableFraction.Value != 0.5 {
		t.Fatalf("可用比例 = %g %g", base.Assumptions.Battery.UsableFraction.Value, other.Assumptions.Battery.UsableFraction.Value)
	}
	derived, err := DeriveSingleFactor(base, other, FactorBatteryUsableFraction)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	baseResult, err := Run(base, baseHash)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, sum)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorBatteryUsableFraction)
	if err != nil {
		t.Fatal(err)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if math.Abs(generation.Diff) >= 1 || math.Abs(margin.Diff) >= 1 || math.Abs(low.Diff) >= 1 || math.Abs(high.Diff) >= 1 {
		t.Fatalf("方案 A 出现了至少 1 W 或 1 K 的差，不应改用方案 B：发电 %g 裕度 %g 温度 %g %g", generation.Diff, margin.Diff, low.Diff, high.Diff)
	}
	if generation.Diff != 0 || margin.Diff != 0 || low.Diff != 0 || high.Diff != 0 {
		t.Fatalf("方案 A 的瓦特或温度被可用比例改动: %g %g %g %g", generation.Diff, margin.Diff, low.Diff, high.Diff)
	}
	usable := mustEclipse(t, cmp.Eclipse, "battery_usable_energy_j")
	energyMargin := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	if math.Abs(usable.Diff-(-16200)) > 1e-6 || math.Abs(energyMargin.Diff-(-16200)) > 1e-6 {
		t.Fatalf("方案 A 的焦耳差 = %g %g", usable.Diff, energyMargin.Diff)
	}
}

func TestBatteryUsableFractionChangesEclipseJoulesOnly(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-battery-usable-fraction.json")
	if base.Assumptions.Battery.UsableFraction.Value != 0.8 || other.Assumptions.Battery.UsableFraction.Value != 0.5 {
		t.Fatalf("可用比例 = %g %g", base.Assumptions.Battery.UsableFraction.Value, other.Assumptions.Battery.UsableFraction.Value)
	}
	if base.Assumptions.Battery.EnergyCapacityJ.Value != 54000 || other.Assumptions.Battery.EnergyCapacityJ.Value != 54000 {
		t.Fatal("容量应当保持 54000 J")
	}
	if base.Assumptions.Battery.UsableFraction.Source != core.SourceAssumed || other.Assumptions.Battery.UsableFraction.Source != core.SourceAssumed {
		t.Fatal("可用比例的来源不是 assumed")
	}
	same := other
	same.Assumptions.Battery.UsableFraction.Value = 0.8
	if _, err := DeriveSingleFactor(base, same, FactorBatteryUsableFraction); err == nil {
		t.Fatal("可用比例没有变化时不应派生")
	}
	resized := other
	resized.Assumptions.Battery.EnergyCapacityJ.Value = 108000
	if _, err := DeriveSingleFactor(base, resized, FactorBatteryUsableFraction); err == nil {
		t.Fatal("容量不一致时不应只改可用比例")
	}
	relabeled := other
	relabeled.Assumptions.Battery.UsableFraction.Source = core.SourceEstimated
	if _, err := DeriveSingleFactor(base, relabeled, FactorBatteryUsableFraction); err == nil {
		t.Fatal("来源类别不一致时不应只改可用比例")
	}
	tiny := other
	tiny.Assumptions.Battery.UsableFraction.Value = 0.80001
	tinyDerived, err := DeriveSingleFactor(base, tiny, FactorBatteryUsableFraction)
	if err != nil {
		t.Fatal(err)
	}
	tinySum, err := CanonicalSource(tinyDerived)
	if err != nil {
		t.Fatal(err)
	}
	baseResult, err := Run(base, baseHash)
	if err != nil {
		t.Fatal(err)
	}
	tinyResult, err := Run(tinyDerived, tinySum)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompareDerived(base, tiny, tinyDerived, baseResult, tinyResult, FactorBatteryUsableFraction); err == nil {
		t.Fatal("可用能量和地影能量余量不到 1 J 时不应发表可用比例对照")
	}
	derived, err := DeriveSingleFactor(base, other, FactorBatteryUsableFraction)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.Battery.UsableFraction.Value != 0.5 || derived.Assumptions.Battery.EnergyCapacityJ.Value != 54000 {
		t.Fatalf("派生蓄电池 = %+v", derived.Assumptions.Battery)
	}
	sum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, sum)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorBatteryUsableFraction)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != BatteryUsableFractionPath || !slices.Equal(cmp.Changed, []string{BatteryUsableFractionPath}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("可用比例单因素没有共享采样时刻")
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Unit != "W" || margin.Unit != "W" || generation.Marking != "simulated" || margin.Marking != "simulated" {
		t.Fatalf("发电或功率裕度标记不对: %+v %+v", generation, margin)
	}
	if cell(true, generation.A) != "10.774676" || cell(true, generation.B) != "10.774676" || cell(true, generation.Diff) != "0.000000" {
		t.Fatalf("发电 = %s %s %s", cell(true, generation.A), cell(true, generation.B), cell(true, generation.Diff))
	}
	if cell(true, margin.A) != "-19.225324" || cell(true, margin.B) != "-19.225324" || cell(true, margin.Diff) != "0.000000" {
		t.Fatalf("功率裕度 = %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if cell(true, low.A) != "205.973620" || cell(true, low.B) != "205.973620" || cell(true, low.Diff) != "0.000000" || low.Marking != "simulated" {
		t.Fatalf("温度低值 = %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff))
	}
	if cell(true, high.A) != "275.017099" || cell(true, high.B) != "275.017099" || cell(true, high.Diff) != "0.000000" || high.Marking != "simulated" {
		t.Fatalf("温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	if math.Abs(generation.Diff) >= 1 || math.Abs(margin.Diff) >= 1 || math.Abs(low.Diff) >= 1 || math.Abs(high.Diff) >= 1 {
		t.Fatal("方案 B 出现了至少 1 W 或 1 K 的差")
	}
	bus := mustCompare(t, cmp.Auxiliary, "bus_load_w")
	if bus.Diff != 0 || bus.A != 30 || bus.Marking != "simulated" || slices.Contains(cmp.UnchangedQuantities, "bus_load_w") {
		t.Fatalf("合成负载被改写: %+v，不变量 %v", bus, cmp.UnchangedQuantities)
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	usableJ := mustEclipse(t, cmp.Eclipse, "battery_usable_energy_j")
	marginJ := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	if loadJ.Unit != "J" || usableJ.Unit != "J" || loadJ.Marking != "simulated" || usableJ.Marking != "simulated" {
		t.Fatalf("焦耳标记不对: %+v %+v", loadJ, usableJ)
	}
	if cell(true, loadJ.A) != "61877.410238" || cell(true, loadJ.B) != "61877.410238" || cell(true, loadJ.Diff) != "0.000000" {
		t.Fatalf("地影抽取 = %s %s %s", cell(true, loadJ.A), cell(true, loadJ.B), cell(true, loadJ.Diff))
	}
	if genJ.A != 0 || genJ.B != 0 || genJ.Diff != 0 {
		t.Fatalf("地影发电不是 0: %+v", genJ)
	}
	if cell(true, usableJ.A) != "43200.000000" || cell(true, usableJ.B) != "27000.000000" || cell(true, usableJ.Diff) != "-16200.000000" {
		t.Fatalf("可用能量 = %s %s %s", cell(true, usableJ.A), cell(true, usableJ.B), cell(true, usableJ.Diff))
	}
	if cell(true, marginJ.A) != "-18677.410238" || cell(true, marginJ.B) != "-34877.410238" || cell(true, marginJ.Diff) != "-16200.000000" {
		t.Fatalf("地影能量余量 = %s %s %s", cell(true, marginJ.A), cell(true, marginJ.B), cell(true, marginJ.Diff))
	}
	if cmp.VerdictA != battery.VerdictDeficit || cmp.VerdictB != battery.VerdictDeficit {
		t.Fatalf("结论 = %s %s", cmp.VerdictA, cmp.VerdictB)
	}
	wantUnchanged := []string{"array_generation_w", "generated_power_w", "power_margin_w", "body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "array_temperature_envelope_high_k", "eclipse_load_energy_j", "eclipse_generation_energy_j"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 被写成不变", name)
		}
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A <= 0 || duration.Diff != 0 {
		t.Fatalf("方案 B 的地影时长 = %g，差值 %g", duration.A, duration.Diff)
	}
	assertWatched(t, cmp)
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.battery.usable_fraction.value",
		"changed_inputs: assumptions.battery.usable_fraction.value",
		"derived_factor: battery_usable_fraction",
		"derived_base: scheme-b",
		"derived_other: scheme-battery-usable-fraction",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t10.774676\t10.774676\t0.000000",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t-19.225324\t-19.225324\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t205.973620\t205.973620\t0.000000",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t275.017099\t275.017099\t0.000000",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t61877.410238\t61877.410238\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t27000.000000\t-16200.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t-18677.410238\t-34877.410238\t-16200.000000",
		"eclipse_verdict\tscheme_a\tdeficit\tsimulated",
		"eclipse_verdict\tscheme_b\tdeficit\tsimulated",
		"仅蓄电池可用比例发生变化",
		"不进入 power_margin_w",
		"不是充放电效率",
		"scientific_status: unverified",
		"domain\tbattery\t",
		"battery_usable_fraction changes only assumptions.battery.usable_fraction.value",
		"does not enter the watt ledger or the temperature envelope",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "ledger\teclipse_load_energy_j") || strings.Contains(text, "ledger\tbattery_usable_energy_j") {
		t.Fatal("焦耳项进入了账本段")
	}
}

func TestBatteryChargeDischargeEfficiencyChangesEclipseJoulesOnly(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-battery-charge-discharge-efficiency.json")
	if base.Assumptions.Battery.ChargeDischargeEfficiency.Value != 1 || other.Assumptions.Battery.ChargeDischargeEfficiency.Value != 0.8 {
		t.Fatalf("充放电效率 = %g %g", base.Assumptions.Battery.ChargeDischargeEfficiency.Value, other.Assumptions.Battery.ChargeDischargeEfficiency.Value)
	}
	if base.Assumptions.Battery.EnergyCapacityJ.Value != 54000 || other.Assumptions.Battery.EnergyCapacityJ.Value != 54000 {
		t.Fatal("容量应当保持 54000 J")
	}
	if base.Assumptions.Battery.UsableFraction.Value != 0.8 || other.Assumptions.Battery.UsableFraction.Value != 0.8 {
		t.Fatal("可用比例应当保持 0.8")
	}
	if base.Assumptions.Battery.ChargeDischargeEfficiency.Source != core.SourceAssumed || other.Assumptions.Battery.ChargeDischargeEfficiency.Source != core.SourceAssumed {
		t.Fatal("充放电效率的来源不是 assumed")
	}
	same := other
	same.Assumptions.Battery.ChargeDischargeEfficiency.Value = 1
	if _, err := DeriveSingleFactor(base, same, FactorBatteryChargeDischargeEfficiency); err == nil {
		t.Fatal("充放电效率没有变化时不应派生")
	}
	resized := other
	resized.Assumptions.Battery.EnergyCapacityJ.Value = 108000
	if _, err := DeriveSingleFactor(base, resized, FactorBatteryChargeDischargeEfficiency); err == nil {
		t.Fatal("容量不一致时不应只改充放电效率")
	}
	refraction := other
	refraction.Assumptions.Battery.UsableFraction.Value = 0.5
	if _, err := DeriveSingleFactor(base, refraction, FactorBatteryChargeDischargeEfficiency); err == nil {
		t.Fatal("可用比例不一致时不应只改充放电效率")
	}
	relabeled := other
	relabeled.Assumptions.Battery.ChargeDischargeEfficiency.Source = core.SourceEstimated
	if _, err := DeriveSingleFactor(base, relabeled, FactorBatteryChargeDischargeEfficiency); err == nil {
		t.Fatal("来源类别不一致时不应只改充放电效率")
	}
	tiny := other
	tiny.Assumptions.Battery.ChargeDischargeEfficiency.Value = 0.99999
	tinyDerived, err := DeriveSingleFactor(base, tiny, FactorBatteryChargeDischargeEfficiency)
	if err != nil {
		t.Fatal(err)
	}
	tinySum, err := CanonicalSource(tinyDerived)
	if err != nil {
		t.Fatal(err)
	}
	baseResult, err := Run(base, baseHash)
	if err != nil {
		t.Fatal(err)
	}
	tinyResult, err := Run(tinyDerived, tinySum)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompareDerived(base, tiny, tinyDerived, baseResult, tinyResult, FactorBatteryChargeDischargeEfficiency); err == nil {
		t.Fatal("可用能量和地影能量余量不到 1 J 时不应发表充放电效率对照")
	}
	derived, err := DeriveSingleFactor(base, other, FactorBatteryChargeDischargeEfficiency)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.Battery.ChargeDischargeEfficiency.Value != 0.8 || derived.Assumptions.Battery.EnergyCapacityJ.Value != 54000 || derived.Assumptions.Battery.UsableFraction.Value != 0.8 {
		t.Fatalf("派生蓄电池 = %+v", derived.Assumptions.Battery)
	}
	sum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, sum)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorBatteryChargeDischargeEfficiency)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != BatteryChargeDischargeEfficiencyPath || !slices.Equal(cmp.Changed, []string{BatteryChargeDischargeEfficiencyPath}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A != 0 || duration.Diff != 0 {
		t.Fatalf("方案 A 的地影时长 = %g，差值 %g", duration.A, duration.Diff)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if math.Abs(generation.Diff) >= 1 || math.Abs(margin.Diff) >= 1 {
		t.Fatal("方案 A 出现了至少 1 W 的差，这一因素不应进入瓦特账")
	}
	if cell(true, generation.A) != "43.728951" || cell(true, generation.B) != "43.728951" || cell(true, generation.Diff) != "0.000000" {
		t.Fatalf("发电 = %s %s %s", cell(true, generation.A), cell(true, generation.B), cell(true, generation.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "13.728951" || cell(true, margin.Diff) != "0.000000" {
		t.Fatalf("功率裕度 = %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if cell(true, low.A) != "255.729250" || cell(true, low.Diff) != "0.000000" || cell(true, high.A) != "260.176601" || cell(true, high.Diff) != "0.000000" {
		t.Fatalf("温度 = %s %s / %s %s", cell(true, low.A), cell(true, low.Diff), cell(true, high.A), cell(true, high.Diff))
	}
	bus := mustCompare(t, cmp.Auxiliary, "bus_load_w")
	if bus.Diff != 0 || bus.A != 30 || slices.Contains(cmp.UnchangedQuantities, "bus_load_w") {
		t.Fatalf("合成负载被改写: %+v，不变量 %v", bus, cmp.UnchangedQuantities)
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	usableJ := mustEclipse(t, cmp.Eclipse, "battery_usable_energy_j")
	marginJ := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	if cell(true, loadJ.A) != "0.000000" || cell(true, loadJ.Diff) != "0.000000" || genJ.Diff != 0 {
		t.Fatalf("地影抽取或发电被改动: %+v %+v", loadJ, genJ)
	}
	if cell(true, usableJ.A) != "43200.000000" || cell(true, usableJ.B) != "34560.000000" || cell(true, usableJ.Diff) != "-8640.000000" {
		t.Fatalf("可用能量 = %s %s %s", cell(true, usableJ.A), cell(true, usableJ.B), cell(true, usableJ.Diff))
	}
	if cell(true, marginJ.A) != "43200.000000" || cell(true, marginJ.B) != "34560.000000" || cell(true, marginJ.Diff) != "-8640.000000" {
		t.Fatalf("地影能量余量 = %s %s %s", cell(true, marginJ.A), cell(true, marginJ.B), cell(true, marginJ.Diff))
	}
	if cmp.VerdictA != battery.VerdictCarries || cmp.VerdictB != battery.VerdictCarries {
		t.Fatalf("结论 = %s %s", cmp.VerdictA, cmp.VerdictB)
	}
	wantUnchanged := []string{"array_generation_w", "generated_power_w", "power_margin_w", "body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k", "eclipse_load_energy_j", "eclipse_generation_energy_j"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 被写成不变", name)
		}
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.battery.charge_discharge_efficiency.value",
		"changed_inputs: assumptions.battery.charge_discharge_efficiency.value",
		"derived_factor: battery_charge_discharge_efficiency",
		"derived_base: scheme-a",
		"derived_other: scheme-battery-charge-discharge-efficiency",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t13.728951\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t255.729250\t0.000000",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t260.176601\t260.176601\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t34560.000000\t-8640.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t34560.000000\t-8640.000000",
		"eclipse_verdict\tscheme_a\tcarries\tsimulated",
		"eclipse_verdict\tscheme_b\tcarries\tsimulated",
		"仅蓄电池充放电效率发生变化",
		"合成一个因素",
		"至少 1 J",
		"不用 1 W 或 1 K",
		"scientific_status: unverified",
		"battery_charge_discharge_efficiency changes only assumptions.battery.charge_discharge_efficiency.value",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "ledger\tbattery_usable_energy_j") || strings.Contains(text, "ledger\teclipse_energy_margin_j") {
		t.Fatal("焦耳项进入了账本段")
	}
}
