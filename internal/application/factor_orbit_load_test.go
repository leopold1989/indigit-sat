package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestSolarDeclinationOnSchemeA(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-solar-declination.json")
	schemeB, _ := load(t, "../../configs/schemes/scheme-b.json")
	if base.Assumptions.SolarDeclinationRad.Value != 0 || schemeB.Assumptions.SolarDeclinationRad.Value != 0 || other.Assumptions.SolarDeclinationRad.Value != 0.4 {
		t.Fatalf("赤纬 = %g %g %g", base.Assumptions.SolarDeclinationRad.Value, schemeB.Assumptions.SolarDeclinationRad.Value, other.Assumptions.SolarDeclinationRad.Value)
	}
	if base.Assumptions.SolarDeclinationRad.Unit != "rad" || other.Assumptions.SolarDeclinationRad.Unit != "rad" || base.Assumptions.SolarDeclinationRad.Source != core.SourceAssumed || other.Assumptions.SolarDeclinationRad.Source != core.SourceAssumed {
		t.Fatal("赤纬的单位或来源不是 rad / assumed")
	}
	if base.Orbit.AltitudeM.Value != other.Orbit.AltitudeM.Value || base.Orbit.NodalLocalTimeH.Value != other.Orbit.NodalLocalTimeH.Value || base.Assumptions.AttitudeMode != other.Assumptions.AttitudeMode || base.Assumptions.ArrayPointing != other.Assumptions.ArrayPointing {
		t.Fatal("对照改动了高度、LTAN、姿态或帆板指向")
	}
	measured := other
	measured.Assumptions.SolarDeclinationRad.Source = core.SourceMeasured
	if _, err := DeriveSingleFactor(base, measured, FactorSolarDeclination); err == nil {
		t.Fatal("来源类别不一致时不应只改赤纬")
	}
	degrees := other
	degrees.Assumptions.SolarDeclinationRad.Unit = "deg"
	if _, err := DeriveSingleFactor(base, degrees, FactorSolarDeclination); err == nil {
		t.Fatal("单位不一致时不应只改赤纬")
	}
	same := other
	same.Assumptions.SolarDeclinationRad.Value = 0
	if _, err := DeriveSingleFactor(base, same, FactorSolarDeclination); err == nil {
		t.Fatal("赤纬没有变化时不应派生")
	}
	baseResult, err := Run(base, baseHash)
	if err != nil {
		t.Fatal(err)
	}
	tiny := other
	tiny.Assumptions.SolarDeclinationRad.Value = 1e-4
	tinyDerived, err := DeriveSingleFactor(base, tiny, FactorSolarDeclination)
	if err != nil {
		t.Fatal(err)
	}
	tinySum, err := CanonicalSource(tinyDerived)
	if err != nil {
		t.Fatal(err)
	}
	tinyResult, err := Run(tinyDerived, tinySum)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompareDerived(base, tiny, tinyDerived, baseResult, tinyResult, FactorSolarDeclination); err == nil {
		t.Fatal("发电、功率裕度、温度、日照分数和地影时长都没有可读差时不应发表赤纬对照")
	}
	derived, err := DeriveSingleFactor(base, other, FactorSolarDeclination)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.SolarDeclinationRad.Value != 0.4 || derived.Orbit.AltitudeM != base.Orbit.AltitudeM || derived.Orbit.NodalLocalTimeH.Value != base.Orbit.NodalLocalTimeH.Value || derived.Assumptions.AttitudeMode != base.Assumptions.AttitudeMode || derived.Assumptions.ArrayPointing != base.Assumptions.ArrayPointing {
		t.Fatal("派生方案改动了赤纬以外的轨道或姿态")
	}
	if derived.SolarArrays[0] != base.SolarArrays[0] || derived.Radiators[0] != base.Radiators[0] {
		t.Fatal("派生方案改动了帆板或散热面")
	}
	sum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, sum)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorSolarDeclination)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != SolarDeclinationPath || !slices.Equal(cmp.Changed, []string{SolarDeclinationPath}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if cell(true, generation.A) != "43.728951" || cell(true, generation.B) != "42.489233" || cell(true, generation.Diff) != "-1.239718" || generation.Marking != "simulated" {
		t.Fatalf("发电 = %s %s %s", cell(true, generation.A), cell(true, generation.B), cell(true, generation.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "12.489233" || cell(true, margin.Diff) != "-1.239718" || margin.Marking != "simulated" {
		t.Fatalf("功率裕度 = %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	sun := mustCompare(t, cmp.Rows, "illumination_sunlit_fraction")
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if sun.Diff != 0 || duration.Diff != 0 || sun.A != 1 || duration.A != 0 {
		t.Fatalf("方案 A 的日照分数 %g %g，地影时长 %g %g", sun.A, sun.Diff, duration.A, duration.Diff)
	}
	if slices.Contains(cmp.UnchangedQuantities, "illumination_sunlit_fraction") || slices.Contains(cmp.UnchangedQuantities, "eclipse_duration_s") || slices.Contains(cmp.UnchangedQuantities, "orbit_altitude_m") || slices.Contains(cmp.UnchangedQuantities, "bus_load_w") {
		t.Fatalf("差值为 0 的日照、地影、高度或合成负载被改写成不变: %v", cmp.UnchangedQuantities)
	}
	bus := mustCompare(t, cmp.Auxiliary, "bus_load_w")
	if bus.Diff != 0 || bus.A != 30 || bus.Marking != "simulated" {
		t.Fatalf("合成负载 = %+v", bus)
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if cell(true, low.A) != "255.729250" || cell(true, low.B) != "256.337661" || cell(true, low.Diff) != "0.608411" {
		t.Fatalf("温度低值 = %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff))
	}
	if cell(true, high.A) != "260.176601" || cell(true, high.B) != "265.271286" || cell(true, high.Diff) != "5.094685" {
		t.Fatalf("温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	wantUnchanged := []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	for _, name := range wantUnchanged {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Diff != 0 || row.Unit != "J" || row.Marking != "simulated" {
			t.Fatalf("%s = %+v", name, row)
		}
	}
	assertWatched(t, cmp)
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.solar_declination_rad.value",
		"changed_inputs: assumptions.solar_declination_rad.value",
		"derived_factor: solar_declination",
		"derived_base: scheme-a",
		"derived_other: scheme-solar-declination",
		"unchanged_quantities: eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.489233\t-1.239718",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.489233\t-1.239718",
		"value\tillumination_sunlit_fraction\t1\tsimulated\t1.000000\t1.000000\t0.000000",
		"value\teclipse_duration_s\ts\tsimulated\t0.000000\t0.000000\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t256.337661\t0.608411",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t260.176601\t265.271286\t5.094685",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"不是精密星历，不是带日期的季节模型，也不引入历元",
		"bus_load_w = sunlit_load_w × illumination_sunlit_fraction + eclipse_load_w × (1 - illumination_sunlit_fraction)",
		"assumed solar_declination_rad in rad enters that existing beta mapping",
		"scientific_status: unverified",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q", want)
		}
	}
}

func TestSolarDeclinationMovesEclipseJoulesOnSchemeB(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-solar-declination.json")
	derived, err := DeriveSingleFactor(base, other, FactorSolarDeclination)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Orbit.AltitudeM.Value != base.Orbit.AltitudeM.Value || derived.Orbit.NodalLocalTimeH.Value != base.Orbit.NodalLocalTimeH.Value {
		t.Fatal("方案 B 核对改动了高度或 LTAN")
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorSolarDeclination)
	if err != nil {
		t.Fatal(err)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	sun := mustCompare(t, cmp.Rows, "illumination_sunlit_fraction")
	if cell(true, duration.A) != "2062.580341" || cell(true, duration.B) != "2053.036056" || cell(true, duration.Diff) != "-9.544285" {
		t.Fatalf("地影时长 = %s %s %s", cell(true, duration.A), cell(true, duration.B), cell(true, duration.Diff))
	}
	if cell(true, sun.A) != "0.644458" || cell(true, sun.B) != "0.646103" || cell(true, sun.Diff) != "0.001645" {
		t.Fatalf("日照分数 = %s %s %s", cell(true, sun.A), cell(true, sun.B), cell(true, sun.Diff))
	}
	if slices.Contains(cmp.UnchangedQuantities, "illumination_sunlit_fraction") || slices.Contains(cmp.UnchangedQuantities, "eclipse_duration_s") || slices.Contains(cmp.UnchangedQuantities, "orbit_altitude_m") || slices.Contains(cmp.UnchangedQuantities, "bus_load_w") {
		t.Fatalf("日照、地影、高度或合成负载被改写成不变: %v", cmp.UnchangedQuantities)
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	marginJ := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	if cell(true, loadJ.A) != "61877.410238" || cell(true, loadJ.B) != "61591.081691" || cell(true, loadJ.Diff) != "-286.328547" || slices.Contains(cmp.UnchangedQuantities, "eclipse_load_energy_j") {
		t.Fatalf("地影抽取 = %s %s %s，不变量 %v", cell(true, loadJ.A), cell(true, loadJ.B), cell(true, loadJ.Diff), cmp.UnchangedQuantities)
	}
	if cell(true, marginJ.A) != "-18677.410238" || cell(true, marginJ.B) != "-18391.081691" || cell(true, marginJ.Diff) != "286.328547" {
		t.Fatalf("地影余量 = %s %s %s", cell(true, marginJ.A), cell(true, marginJ.B), cell(true, marginJ.Diff))
	}
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	usable := mustEclipse(t, cmp.Eclipse, "battery_usable_energy_j")
	if genJ.Diff != 0 || usable.Diff != 0 || !slices.Contains(cmp.UnchangedQuantities, "eclipse_generation_energy_j") || !slices.Contains(cmp.UnchangedQuantities, "battery_usable_energy_j") {
		t.Fatalf("地影发电 %g，可用能量 %g，不变量 %v", genJ.Diff, usable.Diff, cmp.UnchangedQuantities)
	}
	bus := mustCompare(t, cmp.Auxiliary, "bus_load_w")
	if bus.Diff != 0 || bus.A != 30 {
		t.Fatalf("两段负载相等时合成负载不应随日照分数改变: %+v", bus)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if cell(true, generation.A) != "10.774676" || cell(true, generation.B) != "11.423648" || cell(true, generation.Diff) != "0.648972" {
		t.Fatalf("有地影时发电 = %s %s %s", cell(true, generation.A), cell(true, generation.B), cell(true, generation.Diff))
	}
	if cell(true, margin.A) != "-19.225324" || cell(true, margin.B) != "-18.576352" || cell(true, margin.Diff) != "0.648972" {
		t.Fatalf("有地影时功率裕度 = %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if cell(true, low.A) != "205.973620" || cell(true, low.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_low_k") {
		t.Fatalf("有地影时温度低值 = %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff))
	}
	if cell(true, high.A) != "275.017099" || cell(true, high.B) != "275.253827" || cell(true, high.Diff) != "0.236727" || slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_high_k") {
		t.Fatalf("有地影时温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	arrayHigh := mustCompare(t, cmp.Rows, "array_temperature_envelope_high_k")
	if cell(true, arrayHigh.A) != "239.983356" || cell(true, arrayHigh.B) != "243.518112" || cell(true, arrayHigh.Diff) != "3.534756" {
		t.Fatalf("有地影时帆板温度高值 = %s %s %s", cell(true, arrayHigh.A), cell(true, arrayHigh.B), cell(true, arrayHigh.Diff))
	}
	assertWatched(t, cmp)
}

func TestEclipseLoadChangesEclipseJoulesOnly(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-eclipse-load.json")
	if base.Assumptions.EclipseLoadW.Value != 30 || other.Assumptions.EclipseLoadW.Value != 60 {
		t.Fatalf("地影负载 = %g %g", base.Assumptions.EclipseLoadW.Value, other.Assumptions.EclipseLoadW.Value)
	}
	if base.Assumptions.SunlitLoadW.Value != other.Assumptions.SunlitLoadW.Value || base.Assumptions.EclipseLoadW.Source != core.SourceAssumed || other.Assumptions.SunlitLoadW.Source != core.SourceAssumed {
		t.Fatal("日照负载或来源不应跟着变")
	}
	dawn, _ := load(t, "../../configs/schemes/scheme-a.json")
	if _, err := DeriveSingleFactor(dawn, other, FactorEclipseLoad); err != nil {
		t.Fatal(err)
	}
	same := other
	same.Assumptions.EclipseLoadW.Value = base.Assumptions.EclipseLoadW.Value
	if _, err := DeriveSingleFactor(base, same, FactorEclipseLoad); err == nil {
		t.Fatal("地影负载没有变化时不应派生")
	}
	wrongUnit := other
	wrongUnit.Assumptions.EclipseLoadW.Unit = "kW"
	if _, err := DeriveSingleFactor(base, wrongUnit, FactorEclipseLoad); err == nil {
		t.Fatal("单位不一致时不应只改数值")
	}
	derived, err := DeriveSingleFactor(base, other, FactorEclipseLoad)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.EclipseLoadW.Value != 60 || derived.Assumptions.SunlitLoadW.Value != 30 {
		t.Fatalf("派生负载 = 地影 %g，日照 %g", derived.Assumptions.EclipseLoadW.Value, derived.Assumptions.SunlitLoadW.Value)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorEclipseLoad)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != EclipseLoadPath || !slices.Equal(cmp.Changed, []string{EclipseLoadPath}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A <= 0 || duration.Diff != 0 {
		t.Fatalf("初态地影时长 = %g，差值 %g", duration.A, duration.Diff)
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	usableJ := mustEclipse(t, cmp.Eclipse, "battery_usable_energy_j")
	marginJ := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	if loadJ.Owner != "assumptions.eclipse_load_w" || loadJ.Unit != "J" || loadJ.Role != battery.RoleEclipseJoule || loadJ.Sign != battery.SignNotInPowerTotal || loadJ.Marking != "simulated" {
		t.Fatalf("负载抽取行 = %+v", loadJ)
	}
	if !loadJ.DiffPresent || math.Abs(loadJ.Diff) < 1 || math.Abs(loadJ.A-30*duration.A) > 1e-6 || math.Abs(loadJ.B-60*duration.A) > 1e-6 {
		t.Fatalf("负载抽取 %g -> %g，差值 %g，时长 %g", loadJ.A, loadJ.B, loadJ.Diff, duration.A)
	}
	if !marginJ.DiffPresent || math.Abs(marginJ.Diff) < 1 || math.Abs(marginJ.Diff+loadJ.Diff) > 1e-6 {
		t.Fatalf("余量差值 %g 与抽取差值 %g 没有对消", marginJ.Diff, loadJ.Diff)
	}
	if genJ.Diff != 0 || usableJ.Diff != 0 || genJ.A != 0 || genJ.B != 0 {
		t.Fatalf("地影发电或可用能量被改动: %+v %+v", genJ, usableJ)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	bus := mustLedgerCompare(t, cmp.Ledger, "bus_load_w")
	if generation.Diff != 0 || margin.Unit != "W" || bus.Owner != ledger.OwnerComposedBusLoad {
		t.Fatalf("发电被改动或负载所有者不对: %+v %+v %+v", generation, margin, bus)
	}
	if !margin.DiffPresent || math.Abs(margin.Diff) < 1 {
		t.Fatalf("地影负载应通过合成 bus_load_w 让功率裕度出现可读差值: %g", margin.Diff)
	}
	if math.Abs(margin.Diff-bus.Diff) > 1e-9 {
		t.Fatalf("功率裕度差 %g 与账本里记负号的合成负载差 %g 不一致", margin.Diff, bus.Diff)
	}
	if math.Abs(margin.A-(generation.A+bus.A)) > 1e-9 {
		t.Fatal("功率裕度不是发电减轨道平均负载")
	}
	for _, row := range cmp.Ledger {
		if row.Unit == "J" || strings.Contains(row.Name, "energy_j") {
			t.Fatalf("账本含有焦耳项 %s", row.Name)
		}
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	for _, row := range []Row{low, high} {
		listed := slices.Contains(cmp.UnchangedQuantities, row.Name)
		if row.Diff == 0 && !listed {
			t.Fatalf("%s 差值为 0，却没有列入不变的量", row.Name)
		}
		if row.Diff != 0 && listed {
			t.Fatalf("%s 差值 %g 被写成不变", row.Name, row.Diff)
		}
	}
	auxLoad := mustCompare(t, cmp.Auxiliary, "eclipse_load_w")
	if auxLoad.Marking != "assumed" || auxLoad.Diff != 30 {
		t.Fatalf("辅助地影负载 = %+v", auxLoad)
	}
	auxBus := mustCompare(t, cmp.Auxiliary, "bus_load_w")
	if auxBus.Marking != "simulated" || math.Abs(auxBus.Diff+bus.Diff) > 1e-9 {
		t.Fatalf("合成负载 = %+v，账本差 %g", auxBus, bus.Diff)
	}
	if slices.Contains(cmp.UnchangedQuantities, "power_margin_w") || slices.Contains(cmp.UnchangedQuantities, "bus_load_w") {
		t.Fatal("有差值的功率裕度或合成负载被写成不变")
	}
	for _, name := range []string{"array_generation_w", "generated_power_w", "eclipse_generation_energy_j", "battery_usable_energy_j"} {
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("差值为 0 的 %s 没有列入不变的量: %v", name, cmp.UnchangedQuantities)
		}
	}
	if slices.Contains(cmp.UnchangedQuantities, "eclipse_load_energy_j") || slices.Contains(cmp.UnchangedQuantities, "eclipse_energy_margin_j") {
		t.Fatal("有差值的地影焦耳被写成不变")
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.eclipse_load_w.value",
		"derived_factor: eclipse_load",
		"derived_base: scheme-b",
		"derived_other: scheme-eclipse-load",
		"derived_source: canonical_bytes",
		"changed_inputs: assumptions.eclipse_load_w.value",
		"unchanged_quantities: " + strings.Join(cmp.UnchangedQuantities, " "),
		"仅地影区间负载发生变化",
		"通过合成后的轨道平均 bus_load_w 改变 power_margin_w",
		"差值为 0 的量列在 unchanged_quantities，不是变化",
		"value\tpower_margin_w\tW\tsimulated\t-19.225324\t-29.891577\t-10.666254",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t40.666254\t10.666254",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t205.973620\t220.639272\t14.665652",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t275.017099\t281.625931\t6.608832",
		"unchanged_quantities: array_generation_w generated_power_w array_temperature_envelope_high_k eclipse_generation_energy_j battery_usable_energy_j",
		"不进入 power_margin_w",
		"不是充电控制器，也不是多圈荷电状态",
		"scientific_status: unverified",
		"domain\tbattery\t",
		"assumptions.eclipse_load_w",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "ledger\teclipse_load_energy_j") || strings.Contains(text, "ledger\teclipse_energy_margin_j") {
		t.Fatal("焦耳项进入了账本段")
	}
}

func TestEclipseLoadOnSchemeADoesNotPublish(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-eclipse-load.json")
	derived, err := DeriveSingleFactor(base, other, FactorEclipseLoad)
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
	if mustRow(t, baseResult.Values, "eclipse_duration_s") != 0 {
		t.Fatal("方案 A 的地影时长应为 0")
	}
	if _, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorEclipseLoad); err == nil {
		t.Fatal("地影时长为 0 时不应发表地影负载对照")
	}
}

func TestSunlitLoadMovesMarginAndLeavesEclipseJoules(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-sunlit-load.json")
	if base.Assumptions.SunlitLoadW.Value != 30 || other.Assumptions.SunlitLoadW.Value != 60 {
		t.Fatalf("日照负载 = %g %g", base.Assumptions.SunlitLoadW.Value, other.Assumptions.SunlitLoadW.Value)
	}
	if other.Assumptions.EclipseLoadW.Value != base.Assumptions.EclipseLoadW.Value || other.Assumptions.SunlitLoadW.Source != core.SourceAssumed {
		t.Fatal("地影负载或来源不应跟着变")
	}
	dawn, dawnHash := load(t, "../../configs/schemes/scheme-a.json")
	dawnResult, err := Run(dawn, dawnHash)
	if err != nil {
		t.Fatal(err)
	}
	if mustRow(t, dawnResult.Values, "eclipse_duration_s") != 0 || mustRow(t, dawnResult.Values, "illumination_sunlit_fraction") != 1 {
		t.Fatal("方案 A 的地影时长应为 0，日照分数应为 1")
	}
	same := other
	same.Assumptions.SunlitLoadW.Value = base.Assumptions.SunlitLoadW.Value
	if _, err := DeriveSingleFactor(base, same, FactorSunlitLoad); err == nil {
		t.Fatal("日照负载没有变化时不应派生")
	}
	wrongUnit := other
	wrongUnit.Assumptions.SunlitLoadW.Unit = "kW"
	if _, err := DeriveSingleFactor(base, wrongUnit, FactorSunlitLoad); err == nil {
		t.Fatal("单位不一致时不应只改数值")
	}
	derived, err := DeriveSingleFactor(base, other, FactorSunlitLoad)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.SunlitLoadW.Value != 60 || derived.Assumptions.EclipseLoadW.Value != 30 || derived.Assumptions.RecordedBusLoadW != nil {
		t.Fatalf("派生日照负载 = %+v", derived.Assumptions.SunlitLoadW)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorSunlitLoad)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != SunlitLoadPath || !slices.Equal(cmp.Changed, []string{SunlitLoadPath}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Diff != 0 || math.Abs(margin.Diff) < 1 {
		t.Fatalf("发电差 %g，功率裕度差 %g", generation.Diff, margin.Diff)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Diff != 0 || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值 %g，不变量 %v", name, row.Diff, cmp.UnchangedQuantities)
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "bus_load_w", "sunlit_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("未被点名的 %s 被写成不变", name)
		}
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if low.Diff == 0 || high.Diff == 0 || slices.Contains(cmp.UnchangedQuantities, low.Name) || slices.Contains(cmp.UnchangedQuantities, high.Name) {
		t.Fatalf("温度包络应留在对照表: %g %g，不变量 %v", low.Diff, high.Diff, cmp.UnchangedQuantities)
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"single_factor: assumptions.sunlit_load_w.value",
		"changed_inputs: assumptions.sunlit_load_w.value",
		"derived_factor: sunlit_load",
		"derived_base: scheme-b",
		"derived_other: scheme-sunlit-load",
		"unchanged_quantities: array_generation_w generated_power_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_high_k",
		"value\tpower_margin_w\tW\tsimulated\t-19.225324\t-38.559070\t-19.333746",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t49.333746\t19.333746",
		"auxiliary\tsunlit_load_w\tW\tassumed\t30.000000\t60.000000\t30.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t205.973620\t230.709620\t24.736001",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t275.017099\t286.672930\t11.655830",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t61877.410238\t61877.410238\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t-18677.410238\t-18677.410238\t0.000000",
		"仅日照区间负载发生变化",
		"不是工作模式库，也不是负载调度器",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func TestSunlitLoadRejectsUnreadableMargin(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other := base
	other.Assumptions.SunlitLoadW.Value = 30.001
	derived, err := DeriveSingleFactor(base, other, FactorSunlitLoad)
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
	if _, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorSunlitLoad); err == nil {
		t.Fatal("功率裕度差不足 1 W 时不应发表日照负载对照")
	}
}

func TestRecordedBusLoadMustMatchComposition(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-b.json")
	if s.Assumptions.RecordedBusLoadW != nil {
		t.Fatal("默认方案不应把 bus_load_w 留在输入里")
	}
	match := core.Quantity{Value: 30, Unit: "W", Source: core.OutputMarkingSimulated}
	s.Assumptions.RecordedBusLoadW = &match
	got, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	if mustRow(t, got.Auxiliary, "bus_load_w") != 30 {
		t.Fatal("一致的记录不应改变合成负载")
	}
	badValue := match
	badValue.Value = 31
	s.Assumptions.RecordedBusLoadW = &badValue
	if _, err := Run(s, hash); err == nil {
		t.Fatal("与合成不一致的 bus_load_w 应被拒绝")
	}
	badSource := match
	badSource.Source = core.SourceAssumed
	s.Assumptions.RecordedBusLoadW = &badSource
	if _, err := Run(s, hash); err == nil {
		t.Fatal("把合成记录写成 assumed 应被拒绝")
	}
	idWithout, _, err := core.Identity(loadSchemeOnly(t))
	if err != nil {
		t.Fatal(err)
	}
	withRecord := loadSchemeOnly(t)
	withRecord.Assumptions.RecordedBusLoadW = &match
	idWith, canonical, err := core.Identity(withRecord)
	if err != nil {
		t.Fatal(err)
	}
	if idWithout != idWith {
		t.Fatalf("一致性记录改变了冻结身份: %s %s", idWithout, idWith)
	}
	if strings.Contains(string(canonical), `"bus_load_w"`) {
		t.Fatal("一致性记录不应进入冻结身份")
	}
}
