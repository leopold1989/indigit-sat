package application

import (
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestArraySolarAbsorptanceChangesTheTemperatureEnvelope(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-solar-absorptance.json")
	if len(base.SolarArrays) != 2 || len(other.SolarArrays) != 2 {
		t.Fatal("示例应各有两翼")
	}
	for i := range base.SolarArrays {
		if base.SolarArrays[i].SolarAbsorptance != 0.92 || other.SolarArrays[i].SolarAbsorptance != 0.6 {
			t.Fatalf("翼 %d 太阳吸收率 %g %g", i, base.SolarArrays[i].SolarAbsorptance, other.SolarArrays[i].SolarAbsorptance)
		}
		if base.SolarArrays[i].CellEfficiency != other.SolarArrays[i].CellEfficiency || base.SolarArrays[i].PackingFactor != other.SolarArrays[i].PackingFactor || base.SolarArrays[i].IREmissivity != other.SolarArrays[i].IREmissivity || base.SolarArrays[i].WidthM != other.SolarArrays[i].WidthM || base.SolarArrays[i].HeightM != other.SolarArrays[i].HeightM || base.SolarArrays[i].NormalBody != other.SolarArrays[i].NormalBody {
			t.Fatal("对照改动了电池效率、装填因子、发射率、尺寸或法向")
		}
		if base.SolarArrays[i].Source != core.SourceAssumed || other.SolarArrays[i].Source != core.SourceAssumed {
			t.Fatal("示例太阳吸收率的来源不是 assumed")
		}
	}
	if base.Assumptions.ArrayPointing != other.Assumptions.ArrayPointing {
		t.Fatal("对照改动了帆板指向")
	}
	efficient := other
	efficient.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	efficient.SolarArrays[0].CellEfficiency = 0.4
	efficient.SolarArrays[1].CellEfficiency = 0.4
	if _, err := DeriveSingleFactor(base, efficient, FactorArraySolarAbsorptance); err == nil {
		t.Fatal("电池效率不一致时不应只改太阳吸收率")
	}
	packed := other
	packed.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	packed.SolarArrays[0].PackingFactor = 0.7
	packed.SolarArrays[1].PackingFactor = 0.7
	if _, err := DeriveSingleFactor(base, packed, FactorArraySolarAbsorptance); err == nil {
		t.Fatal("装填因子不一致时不应只改太阳吸收率")
	}
	emissive := other
	emissive.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	emissive.SolarArrays[0].IREmissivity = 0.5
	emissive.SolarArrays[1].IREmissivity = 0.5
	if _, err := DeriveSingleFactor(base, emissive, FactorArraySolarAbsorptance); err == nil {
		t.Fatal("红外发射率不一致时不应只改太阳吸收率")
	}
	wide := other
	wide.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	wide.SolarArrays[0].WidthM = 0.8
	wide.SolarArrays[1].WidthM = 0.8
	if _, err := DeriveSingleFactor(base, wide, FactorArraySolarAbsorptance); err == nil {
		t.Fatal("宽度不一致时不应只改太阳吸收率")
	}
	unequal := other
	unequal.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	unequal.SolarArrays[1].SolarAbsorptance = 0.4
	if _, err := DeriveSingleFactor(base, unequal, FactorArraySolarAbsorptance); err == nil {
		t.Fatal("两翼太阳吸收率不同时不应当成一个参数")
	}
	oneWing := other
	oneWing.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	oneWing.SolarArrays[1].SolarAbsorptance = base.SolarArrays[1].SolarAbsorptance
	if _, err := DeriveSingleFactor(base, oneWing, FactorArraySolarAbsorptance); err == nil {
		t.Fatal("只改一翼时不应派生")
	}
	same := other
	same.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	same.SolarArrays[0].SolarAbsorptance = 0.92
	same.SolarArrays[1].SolarAbsorptance = 0.92
	if _, err := DeriveSingleFactor(base, same, FactorArraySolarAbsorptance); err == nil {
		t.Fatal("太阳吸收率没有变化时不应派生")
	}
	tiny := other
	tiny.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	tiny.SolarArrays[0].SolarAbsorptance = 0.921
	tiny.SolarArrays[1].SolarAbsorptance = 0.921
	tinyDerived, err := DeriveSingleFactor(base, tiny, FactorArraySolarAbsorptance)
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
	if _, err := CompareDerived(base, tiny, tinyDerived, baseResult, tinyResult, FactorArraySolarAbsorptance); err == nil {
		t.Fatal("发电、功率裕度和温度端都不到可读差时不应发表帆板太阳吸收率对照")
	}
	derived, err := DeriveSingleFactor(base, other, FactorArraySolarAbsorptance)
	if err != nil {
		t.Fatal(err)
	}
	for i := range derived.SolarArrays {
		if derived.SolarArrays[i].SolarAbsorptance != 0.6 || derived.SolarArrays[i].CellEfficiency != base.SolarArrays[i].CellEfficiency || derived.SolarArrays[i].PackingFactor != base.SolarArrays[i].PackingFactor || derived.SolarArrays[i].WidthM != base.SolarArrays[i].WidthM {
			t.Fatalf("派生太阳吸收率或其余光学几何不对: %+v", derived.SolarArrays[i])
		}
	}
	if derived.Assumptions.ArrayPointing != base.Assumptions.ArrayPointing || derived.Radiators[0].SolarAbsorptance != base.Radiators[0].SolarAbsorptance {
		t.Fatal("派生方案改动了帆板指向或散热面太阳吸收率")
	}
	sum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, sum)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArraySolarAbsorptance)
	if err != nil {
		t.Fatal(err)
	}
	wantChanged := []string{"solar_arrays[0].solar_absorptance", "solar_arrays[1].solar_absorptance"}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != ArraySolarAbsorptancePath || !slices.Equal(cmp.Changed, wantChanged) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("帆板太阳吸收率单因素没有共享采样时刻")
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Unit != "W" || margin.Unit != "W" || generation.Marking != "simulated" || margin.Marking != "simulated" {
		t.Fatalf("发电或功率裕度标记不对: %+v %+v", generation, margin)
	}
	if cell(true, generation.A) != "43.728951" || cell(true, generation.B) != "43.728951" || cell(true, generation.Diff) != "0.000000" {
		t.Fatalf("发电 = %s %s %s", cell(true, generation.A), cell(true, generation.B), cell(true, generation.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "13.728951" || cell(true, margin.Diff) != "0.000000" {
		t.Fatalf("功率裕度 = %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	aux := mustCompare(t, cmp.Auxiliary, "generated_power_w")
	if aux.Diff != 0 || aux.Marking != "simulated" || !slices.Contains(cmp.UnchangedQuantities, "generated_power_w") {
		t.Fatalf("辅助发电被改写: %+v，不变量 %v", aux, cmp.UnchangedQuantities)
	}
	bus := mustCompare(t, cmp.Auxiliary, "bus_load_w")
	if bus.Diff != 0 || bus.A != 30 || bus.Marking != "simulated" || slices.Contains(cmp.UnchangedQuantities, "bus_load_w") {
		t.Fatalf("合成负载被改写: %+v，不变量 %v", bus, cmp.UnchangedQuantities)
	}
	low := mustCompare(t, cmp.Rows, "array_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "array_temperature_envelope_high_k")
	if cell(true, low.A) != "305.188877" || cell(true, low.B) != "276.589009" || cell(true, low.Diff) != "-28.599867" || low.Marking != "simulated" {
		t.Fatalf("温度低值 = %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff))
	}
	if cell(true, high.A) != "305.188877" || cell(true, high.B) != "276.589009" || cell(true, high.Diff) != "-28.599867" || high.Marking != "simulated" {
		t.Fatalf("温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	if !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_low_k") || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_high_k") || slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_low_k") || slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_high_k") {
		t.Fatalf("本体节点应保持不变，帆板节点应留在对照表: %v", cmp.UnchangedQuantities)
	}
	wantUnchanged := []string{"array_generation_w", "generated_power_w", "power_margin_w", "body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" {
			t.Fatalf("%s = %+v", name, row)
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	sun := mustCompare(t, cmp.Rows, "illumination_sunlit_fraction")
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if sun.Diff != 0 || duration.Diff != 0 || duration.A != 0 {
		t.Fatalf("方案 A 的日照或地影被吸收率改动: %+v %+v", sun, duration)
	}
	assertWatched(t, cmp)
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.solar_absorptance",
		"derived_factor: array_solar_absorptance",
		"derived_base: scheme-a",
		"derived_other: scheme-array-solar-absorptance",
		"derived_source: canonical_bytes",
		"changed_inputs: solar_arrays[0].solar_absorptance solar_arrays[1].solar_absorptance",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t13.728951\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t276.589009\t-28.599867",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t276.589009\t-28.599867",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"仅发电表面共同的太阳吸收率发生变化",
		"不进入帆板发电",
		"不把发电余量当作热输入",
		"scientific_status: unverified",
		"domain\tpower\t",
		"does not scale electrical generation",
		"array_solar_absorptance changes only the shared solar-array solar_absorptance",
		"split coefficient is nonnegative",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func TestArraySolarAbsorptanceKeepsEclipseJoulesOnSchemeB(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-solar-absorptance.json")
	for i := range base.SolarArrays {
		if base.SolarArrays[i].SolarAbsorptance != 0.92 || base.SolarArrays[i].CellEfficiency != 0.3 || base.SolarArrays[i].PackingFactor != 0.9 {
			t.Fatalf("方案 B 翼 %d 的吸收率、电池效率或装填因子不是默认值", i)
		}
	}
	derived, err := DeriveSingleFactor(base, other, FactorArraySolarAbsorptance)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArraySolarAbsorptance)
	if err != nil {
		t.Fatal(err)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A <= 0 || duration.Diff != 0 || slices.Contains(cmp.UnchangedQuantities, "eclipse_duration_s") {
		t.Fatalf("方案 B 的地影时长 = %g，差值 %g，不变量 %v", duration.A, duration.Diff, cmp.UnchangedQuantities)
	}
	sun := mustCompare(t, cmp.Rows, "illumination_sunlit_fraction")
	if sun.Diff != 0 || slices.Contains(cmp.UnchangedQuantities, "illumination_sunlit_fraction") {
		t.Fatalf("有地影时日照分数被改写成不变: %+v %v", sun, cmp.UnchangedQuantities)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Diff != 0 || margin.Diff != 0 || !slices.Contains(cmp.UnchangedQuantities, "array_generation_w") || !slices.Contains(cmp.UnchangedQuantities, "power_margin_w") {
		t.Fatalf("有地影时发电或功率裕度不应变化: %g %g，不变量 %v", generation.Diff, margin.Diff, cmp.UnchangedQuantities)
	}
	bus := mustLedgerCompare(t, cmp.Ledger, "bus_load_w")
	if bus.Diff != 0 || slices.Contains(cmp.UnchangedQuantities, "bus_load_w") {
		t.Fatalf("有地影时合成负载被改写: %+v，不变量 %v", bus, cmp.UnchangedQuantities)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("有地影时 %s 的差值不是 0: %+v，不变量 %v", name, row, cmp.UnchangedQuantities)
		}
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	marginJ := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	if cell(true, loadJ.A) != "61877.410238" || cell(true, loadJ.Diff) != "0.000000" || genJ.A != 0 {
		t.Fatalf("方案 B 的地影抽取 %s，地影发电 %g", cell(true, loadJ.A), genJ.A)
	}
	if cell(true, marginJ.A) != "-18677.410238" || cell(true, marginJ.Diff) != "0.000000" {
		t.Fatalf("方案 B 的地影余量 %s %s", cell(true, marginJ.A), cell(true, marginJ.Diff))
	}
	if cell(true, generation.A) != "10.774676" || cell(true, margin.A) != "-19.225324" {
		t.Fatalf("有地影时发电 %s，功率裕度 %s", cell(true, generation.A), cell(true, margin.A))
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if cell(true, low.A) != "205.973620" || cell(true, low.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_low_k") || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_high_k") {
		t.Fatalf("有地影时本体温度低值 = %s %s %s，不变量 %v", cell(true, low.A), cell(true, low.B), cell(true, low.Diff), cmp.UnchangedQuantities)
	}
	high = mustCompare(t, cmp.Rows, "array_temperature_envelope_high_k")
	if cell(true, high.A) != "239.983356" || cell(true, high.B) != "217.494030" || cell(true, high.Diff) != "-22.489326" || slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_high_k") {
		t.Fatalf("有地影时温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	assertWatched(t, cmp)
}

func TestArraySubstrateSolarAbsorptanceOnSchemeA(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-substrate-solar-absorptance.json")
	if len(base.SolarArrays) != 2 || len(other.SolarArrays) != 2 {
		t.Fatal("示例应各有两翼")
	}
	for i := range base.SolarArrays {
		if base.SolarArrays[i].SubstrateSolarAbsorptance != 0.4 || other.SolarArrays[i].SubstrateSolarAbsorptance != 0.9 {
			t.Fatalf("翼 %d 基板太阳吸收率 %g %g", i, base.SolarArrays[i].SubstrateSolarAbsorptance, other.SolarArrays[i].SubstrateSolarAbsorptance)
		}
		if base.SolarArrays[i].SolarAbsorptance != 0.92 || other.SolarArrays[i].SolarAbsorptance != 0.92 || base.SolarArrays[i].CellEfficiency != 0.3 || base.SolarArrays[i].PackingFactor != 0.9 {
			t.Fatal("对照改动了电池区太阳吸收率、电池效率或装填因子")
		}
		if base.SolarArrays[i].Source != core.SourceAssumed || other.SolarArrays[i].Source != core.SourceAssumed {
			t.Fatal("示例基板太阳吸收率的来源不是 assumed")
		}
	}
	absorptance := other
	absorptance.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	absorptance.SolarArrays[0].SolarAbsorptance = 0.6
	absorptance.SolarArrays[1].SolarAbsorptance = 0.6
	if _, err := DeriveSingleFactor(base, absorptance, FactorArraySubstrateSolarAbsorptance); err == nil {
		t.Fatal("帆板太阳吸收率不一致时不应只改基板太阳吸收率")
	}
	efficient := other
	efficient.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	efficient.SolarArrays[0].CellEfficiency = 0.4
	efficient.SolarArrays[1].CellEfficiency = 0.4
	if _, err := DeriveSingleFactor(base, efficient, FactorArraySubstrateSolarAbsorptance); err == nil {
		t.Fatal("电池效率不一致时不应只改基板太阳吸收率")
	}
	packed := other
	packed.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	packed.SolarArrays[0].PackingFactor = 0.7
	packed.SolarArrays[1].PackingFactor = 0.7
	if _, err := DeriveSingleFactor(base, packed, FactorArraySubstrateSolarAbsorptance); err == nil {
		t.Fatal("装填因子不一致时不应只改基板太阳吸收率")
	}
	unequal := other
	unequal.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	unequal.SolarArrays[1].SubstrateSolarAbsorptance = 0.5
	if _, err := DeriveSingleFactor(base, unequal, FactorArraySubstrateSolarAbsorptance); err == nil {
		t.Fatal("两翼基板太阳吸收率不同时不应当成一个参数")
	}
	oneWing := other
	oneWing.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	oneWing.SolarArrays[1].SubstrateSolarAbsorptance = base.SolarArrays[1].SubstrateSolarAbsorptance
	if _, err := DeriveSingleFactor(base, oneWing, FactorArraySubstrateSolarAbsorptance); err == nil {
		t.Fatal("只改一翼时不应派生")
	}
	same := other
	same.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	same.SolarArrays[0].SubstrateSolarAbsorptance = 0.4
	same.SolarArrays[1].SubstrateSolarAbsorptance = 0.4
	if _, err := DeriveSingleFactor(base, same, FactorArraySubstrateSolarAbsorptance); err == nil {
		t.Fatal("基板太阳吸收率没有变化时不应派生")
	}
	tiny := other
	tiny.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	tiny.SolarArrays[0].SubstrateSolarAbsorptance = 0.401
	tiny.SolarArrays[1].SubstrateSolarAbsorptance = 0.401
	tinyDerived, err := DeriveSingleFactor(base, tiny, FactorArraySubstrateSolarAbsorptance)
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
	if _, err := CompareDerived(base, tiny, tinyDerived, baseResult, tinyResult, FactorArraySubstrateSolarAbsorptance); err == nil {
		t.Fatal("温度包络两端不到 1 K 时不应发表基板太阳吸收率对照")
	}
	derived, err := DeriveSingleFactor(base, other, FactorArraySubstrateSolarAbsorptance)
	if err != nil {
		t.Fatal(err)
	}
	for i := range derived.SolarArrays {
		if derived.SolarArrays[i].SubstrateSolarAbsorptance != 0.9 || derived.SolarArrays[i].SolarAbsorptance != base.SolarArrays[i].SolarAbsorptance || derived.SolarArrays[i].CellEfficiency != base.SolarArrays[i].CellEfficiency || derived.SolarArrays[i].PackingFactor != base.SolarArrays[i].PackingFactor {
			t.Fatalf("派生基板太阳吸收率或其余光学不对: %+v", derived.SolarArrays[i])
		}
	}
	sum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, sum)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArraySubstrateSolarAbsorptance)
	if err != nil {
		t.Fatal(err)
	}
	wantChanged := []string{"solar_arrays[0].substrate_solar_absorptance", "solar_arrays[1].substrate_solar_absorptance"}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != ArraySubstrateSolarAbsorptancePath || !slices.Equal(cmp.Changed, wantChanged) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if cell(true, generation.A) != "43.728951" || cell(true, generation.Diff) != "0.000000" || cell(true, margin.A) != "13.728951" || cell(true, margin.Diff) != "0.000000" {
		t.Fatalf("发电 %s %s，功率裕度 %s %s", cell(true, generation.A), cell(true, generation.Diff), cell(true, margin.A), cell(true, margin.Diff))
	}
	low := mustCompare(t, cmp.Rows, "array_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "array_temperature_envelope_high_k")
	if cell(true, low.A) != "305.188877" || cell(true, low.B) != "311.167843" || cell(true, low.Diff) != "5.978967" || low.Marking != "simulated" {
		t.Fatalf("温度低值 = %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff))
	}
	if cell(true, high.A) != "305.188877" || cell(true, high.B) != "311.167843" || cell(true, high.Diff) != "5.978967" || high.Marking != "simulated" {
		t.Fatalf("温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	wantUnchanged := []string{"array_generation_w", "generated_power_w", "power_margin_w", "body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.substrate_solar_absorptance",
		"derived_factor: array_substrate_solar_absorptance",
		"derived_base: scheme-a",
		"derived_other: scheme-array-substrate-solar-absorptance",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t311.167843\t5.978967",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t311.167843\t5.978967",
		"不进入帆板发电",
		"至少 1 K",
		"array_substrate_solar_absorptance changes only that shared substrate_solar_absorptance",
		"not a scientifically accepted input",
		"no view factor",
		"no multi-node thermal network",
		"scientific_status: unverified",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}
