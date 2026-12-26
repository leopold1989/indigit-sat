package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestArrayWidthChangesGenerationAndMargin(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-area.json")
	if len(base.SolarArrays) != 2 || len(other.SolarArrays) != 2 {
		t.Fatal("示例应各有两翼")
	}
	for i := range base.SolarArrays {
		if base.SolarArrays[i].WidthM != 0.4 || other.SolarArrays[i].WidthM != 0.8 || base.SolarArrays[i].HeightM != 0.3 || other.SolarArrays[i].HeightM != base.SolarArrays[i].HeightM {
			t.Fatalf("翼 %d 宽度 %g %g，高度 %g %g", i, base.SolarArrays[i].WidthM, other.SolarArrays[i].WidthM, base.SolarArrays[i].HeightM, other.SolarArrays[i].HeightM)
		}
		if base.SolarArrays[i].Source != core.SourceAssumed || other.SolarArrays[i].Source != core.SourceAssumed {
			t.Fatal("示例帆板的来源不是 assumed")
		}
	}
	mismatched := other
	mismatched.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	mismatched.SolarArrays[0].HeightM = 0.2
	if _, err := DeriveSingleFactor(base, mismatched, FactorArrayArea); err == nil {
		t.Fatal("高度不一致时不应只改宽度")
	}
	unequal := other
	unequal.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	unequal.SolarArrays[1].WidthM = 0.5
	if _, err := DeriveSingleFactor(base, unequal, FactorArrayArea); err == nil {
		t.Fatal("两翼宽度不同时不应当成一个尺寸")
	}
	derived, err := DeriveSingleFactor(base, other, FactorArrayArea)
	if err != nil {
		t.Fatal(err)
	}
	for i := range derived.SolarArrays {
		if derived.SolarArrays[i].WidthM != 0.8 || derived.SolarArrays[i].HeightM != 0.3 {
			t.Fatalf("派生尺寸 = %g × %g", derived.SolarArrays[i].WidthM, derived.SolarArrays[i].HeightM)
		}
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArrayArea)
	if err != nil {
		t.Fatal(err)
	}
	wantChanged := []string{"solar_arrays[0].width_m", "solar_arrays[1].width_m"}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != ArrayWidthPath || !slices.Equal(cmp.Changed, wantChanged) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("帆板面积单因素没有共享采样时刻")
	}
	for _, name := range []string{"orbit_altitude_m", "nodal_local_time_h", "illumination_sunlit_fraction", "eclipse_duration_s"} {
		row := mustCompare(t, cmp.Rows, name)
		if !row.DiffPresent || row.Diff != 0 {
			t.Fatalf("%s 差值 = %g present %v", name, row.Diff, row.DiffPresent)
		}
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Unit != "W" || margin.Unit != "W" || generation.Marking != "simulated" || margin.Marking != "simulated" {
		t.Fatalf("发电或功率裕度标记不对: %+v %+v", generation, margin)
	}
	if !generation.DiffPresent || !margin.DiffPresent || math.Abs(generation.Diff) < 1 || math.Abs(margin.Diff) < 1 {
		t.Fatalf("发电或功率裕度没有可读差值: %g %g", generation.Diff, margin.Diff)
	}
	if math.Abs(generation.Diff-margin.Diff) > 1e-9 {
		t.Fatalf("功率裕度差 %g 与发电差 %g 不一致", margin.Diff, generation.Diff)
	}
	if generation.B <= generation.A {
		t.Fatalf("加宽帆板没有提高发电: %g -> %g", generation.A, generation.B)
	}
	aux := mustCompare(t, cmp.Auxiliary, "generated_power_w")
	if !aux.DiffPresent || math.Abs(aux.Diff-generation.Diff) > 1e-9 {
		t.Fatalf("辅助发电差 %g 与账本发电差 %g 不一致", aux.Diff, generation.Diff)
	}
	if slices.Contains(cmp.UnchangedQuantities, "array_generation_w") || slices.Contains(cmp.UnchangedQuantities, "power_margin_w") || slices.Contains(cmp.UnchangedQuantities, "generated_power_w") {
		t.Fatalf("变化的发电被写成不变: %v", cmp.UnchangedQuantities)
	}
	assertWatched(t, cmp)
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.width_m",
		"derived_factor: array_area",
		"derived_base: scheme-a",
		"derived_other: scheme-array-area",
		"derived_source: canonical_bytes",
		"changed_inputs: solar_arrays[0].width_m solar_arrays[1].width_m",
		"仅发电表面共同的宽度发生变化",
		"若差值为 0，列在 unchanged_quantities，不是变化",
		"scientific_status: unverified",
		"domain\tpower\t",
		"width_m times height_m",
		"authorized geometric size for generation",
		"shared solar-array width_m",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	if len(cmp.UnchangedQuantities) > 0 && !strings.Contains(text, "unchanged_quantities: "+strings.Join(cmp.UnchangedQuantities, " ")) {
		t.Fatalf("不变的量没有按原样打印: %v\n%s", cmp.UnchangedQuantities, text)
	}
}

func TestArrayWidthReportsEclipseJoulesFromSchemeB(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-area.json")
	derived, err := DeriveSingleFactor(base, other, FactorArrayArea)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArrayArea)
	if err != nil {
		t.Fatal(err)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A <= 0 || duration.Diff != 0 {
		t.Fatalf("方案 B 的地影时长 = %g，差值 %g", duration.A, duration.Diff)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if math.Abs(generation.Diff) < 1 || math.Abs(margin.Diff) < 1 {
		t.Fatalf("有地影时发电或功率裕度没有可读差值: %g %g", generation.Diff, margin.Diff)
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if cell(true, low.A) != "205.973620" || cell(true, low.B) != "205.973620" || cell(true, low.Diff) != "0.000000" || cell(true, high.A) != "275.017099" || cell(true, high.B) != "275.017099" || cell(true, high.Diff) != "0.000000" {
		t.Fatalf("有地影时温度低值 %s %s %s，高值 %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff), cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	arrayHigh := mustCompare(t, cmp.Rows, "array_temperature_envelope_high_k")
	if cell(true, arrayHigh.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_low_k") || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_high_k") || !slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_high_k") {
		t.Fatalf("帆板面积在两节点温度里应相消: %s，不变量 %v", cell(true, arrayHigh.Diff), cmp.UnchangedQuantities)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" {
			t.Fatalf("有地影时 %s 的差值不是 0: %+v", name, row)
		}
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	if loadJ.A <= 0 || genJ.A != 0 {
		t.Fatalf("方案 B 的地影抽取 %g，地影发电 %g", loadJ.A, genJ.A)
	}
	assertWatched(t, cmp)
}

func TestArrayCellEfficiencyChangesGenerationAndMargin(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-cell-efficiency.json")
	if len(base.SolarArrays) != 2 || len(other.SolarArrays) != 2 {
		t.Fatal("示例应各有两翼")
	}
	for i := range base.SolarArrays {
		if base.SolarArrays[i].CellEfficiency != 0.3 || other.SolarArrays[i].CellEfficiency != 0.4 {
			t.Fatalf("翼 %d 电池效率 %g %g", i, base.SolarArrays[i].CellEfficiency, other.SolarArrays[i].CellEfficiency)
		}
		if base.SolarArrays[i].PackingFactor != other.SolarArrays[i].PackingFactor || base.SolarArrays[i].SolarAbsorptance != other.SolarArrays[i].SolarAbsorptance || base.SolarArrays[i].WidthM != other.SolarArrays[i].WidthM || base.SolarArrays[i].HeightM != other.SolarArrays[i].HeightM || base.SolarArrays[i].NormalBody != other.SolarArrays[i].NormalBody {
			t.Fatal("对照改动了装填因子、吸收率、尺寸或法向")
		}
		if base.SolarArrays[i].Source != core.SourceAssumed || other.SolarArrays[i].Source != core.SourceAssumed {
			t.Fatal("示例电池效率的来源不是 assumed")
		}
	}
	if base.Assumptions.ArrayPointing != other.Assumptions.ArrayPointing {
		t.Fatal("对照改动了帆板指向")
	}
	packed := other
	packed.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	packed.SolarArrays[0].PackingFactor = 0.8
	packed.SolarArrays[1].PackingFactor = 0.8
	if _, err := DeriveSingleFactor(base, packed, FactorArrayCellEfficiency); err == nil {
		t.Fatal("装填因子不一致时不应只改电池效率")
	}
	wide := other
	wide.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	wide.SolarArrays[0].WidthM = 0.8
	wide.SolarArrays[1].WidthM = 0.8
	if _, err := DeriveSingleFactor(base, wide, FactorArrayCellEfficiency); err == nil {
		t.Fatal("宽度不一致时不应只改电池效率")
	}
	unequal := other
	unequal.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	unequal.SolarArrays[1].CellEfficiency = 0.5
	if _, err := DeriveSingleFactor(base, unequal, FactorArrayCellEfficiency); err == nil {
		t.Fatal("两翼电池效率不同时不应当成一个参数")
	}
	oneWing := other
	oneWing.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	oneWing.SolarArrays[1].CellEfficiency = base.SolarArrays[1].CellEfficiency
	if _, err := DeriveSingleFactor(base, oneWing, FactorArrayCellEfficiency); err == nil {
		t.Fatal("只改一翼时不应派生")
	}
	same := other
	same.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	same.SolarArrays[0].CellEfficiency = 0.3
	same.SolarArrays[1].CellEfficiency = 0.3
	if _, err := DeriveSingleFactor(base, same, FactorArrayCellEfficiency); err == nil {
		t.Fatal("电池效率没有变化时不应派生")
	}
	tiny := other
	tiny.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	tiny.SolarArrays[0].CellEfficiency = 0.301
	tiny.SolarArrays[1].CellEfficiency = 0.301
	tinyDerived, err := DeriveSingleFactor(base, tiny, FactorArrayCellEfficiency)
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
	if _, err := CompareDerived(base, tiny, tinyDerived, baseResult, tinyResult, FactorArrayCellEfficiency); err == nil {
		t.Fatal("发电或功率裕度差不到 1 W 时不应发表电池效率对照")
	}
	derived, err := DeriveSingleFactor(base, other, FactorArrayCellEfficiency)
	if err != nil {
		t.Fatal(err)
	}
	for i := range derived.SolarArrays {
		if derived.SolarArrays[i].CellEfficiency != 0.4 || derived.SolarArrays[i].PackingFactor != base.SolarArrays[i].PackingFactor || derived.SolarArrays[i].WidthM != base.SolarArrays[i].WidthM {
			t.Fatalf("派生效率或尺寸不对: %+v", derived.SolarArrays[i])
		}
	}
	if derived.Assumptions.ArrayPointing != base.Assumptions.ArrayPointing {
		t.Fatal("派生方案改动了帆板指向")
	}
	sum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, sum)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArrayCellEfficiency)
	if err != nil {
		t.Fatal(err)
	}
	wantChanged := []string{"solar_arrays[0].cell_efficiency", "solar_arrays[1].cell_efficiency"}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != ArrayCellEfficiencyPath || !slices.Equal(cmp.Changed, wantChanged) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("电池效率单因素没有共享采样时刻")
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Unit != "W" || margin.Unit != "W" || generation.Marking != "simulated" || margin.Marking != "simulated" {
		t.Fatalf("发电或功率裕度标记不对: %+v %+v", generation, margin)
	}
	if cell(true, generation.A) != "43.728951" || cell(true, generation.B) != "58.305268" || cell(true, generation.Diff) != "14.576317" {
		t.Fatalf("发电 = %s %s %s", cell(true, generation.A), cell(true, generation.B), cell(true, generation.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "28.305268" || cell(true, margin.Diff) != "14.576317" {
		t.Fatalf("功率裕度 = %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	if math.Abs(generation.Diff-margin.Diff) > 1e-9 {
		t.Fatalf("功率裕度差 %g 与发电差 %g 不一致", margin.Diff, generation.Diff)
	}
	aux := mustCompare(t, cmp.Auxiliary, "generated_power_w")
	if !aux.DiffPresent || math.Abs(aux.Diff-generation.Diff) > 1e-9 || aux.Marking != "simulated" {
		t.Fatalf("辅助发电差 %g 与账本发电差 %g 不一致", aux.Diff, generation.Diff)
	}
	bus := mustCompare(t, cmp.Auxiliary, "bus_load_w")
	if bus.Diff != 0 || bus.A != 30 || bus.Marking != "simulated" || slices.Contains(cmp.UnchangedQuantities, "bus_load_w") {
		t.Fatalf("合成负载被改写: %+v，不变量 %v", bus, cmp.UnchangedQuantities)
	}
	low := mustCompare(t, cmp.Rows, "array_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "array_temperature_envelope_high_k")
	if cell(true, low.A) != "305.188877" || cell(true, low.B) != "294.438079" || cell(true, low.Diff) != "-10.750798" || low.Marking != "simulated" {
		t.Fatalf("温度低值 = %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff))
	}
	if cell(true, high.A) != "305.188877" || cell(true, high.B) != "294.438079" || cell(true, high.Diff) != "-10.750798" || high.Marking != "simulated" {
		t.Fatalf("温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	if slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_low_k") || slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_high_k") {
		t.Fatalf("有差值的温度被写成不变: %v", cmp.UnchangedQuantities)
	}
	wantUnchanged := []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" {
			t.Fatalf("%s = %+v", name, row)
		}
	}
	if slices.Contains(cmp.UnchangedQuantities, "array_generation_w") || slices.Contains(cmp.UnchangedQuantities, "power_margin_w") || slices.Contains(cmp.UnchangedQuantities, "generated_power_w") {
		t.Fatalf("变化的发电被写成不变: %v", cmp.UnchangedQuantities)
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	assertWatched(t, cmp)
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.cell_efficiency",
		"derived_factor: array_cell_efficiency",
		"derived_base: scheme-a",
		"derived_other: scheme-array-cell-efficiency",
		"derived_source: canonical_bytes",
		"changed_inputs: solar_arrays[0].cell_efficiency solar_arrays[1].cell_efficiency",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t58.305268\t14.576317",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t28.305268\t14.576317",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t294.438079\t-10.750798",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t294.438079\t-10.750798",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"仅发电表面共同的电池效率发生变化",
		"不把发电余量当作热输入",
		"四项地影焦耳差值为 0",
		"scientific_status: unverified",
		"domain\tpower\t",
		"shared solar-array cell_efficiency",
		"not a cell I-V library",
		"generation leftover is not a heat input",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func TestArrayCellEfficiencyKeepsEclipseJoulesOnSchemeB(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-cell-efficiency.json")
	for i := range base.SolarArrays {
		if base.SolarArrays[i].CellEfficiency != 0.3 {
			t.Fatalf("方案 B 翼 %d 的电池效率不是 0.3", i)
		}
	}
	derived, err := DeriveSingleFactor(base, other, FactorArrayCellEfficiency)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArrayCellEfficiency)
	if err != nil {
		t.Fatal(err)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A <= 0 || duration.Diff != 0 {
		t.Fatalf("方案 B 的地影时长 = %g，差值 %g", duration.A, duration.Diff)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if math.Abs(generation.Diff) < 1 || math.Abs(margin.Diff) < 1 || math.Abs(generation.Diff-margin.Diff) > 1e-9 {
		t.Fatalf("有地影时发电或功率裕度没有可读差值: %g %g", generation.Diff, margin.Diff)
	}
	bus := mustLedgerCompare(t, cmp.Ledger, "bus_load_w")
	if bus.Diff != 0 {
		t.Fatalf("有地影时合成负载差值 = %g", bus.Diff)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("有地影时 %s 的差值不是 0: %+v，不变量 %v", name, row, cmp.UnchangedQuantities)
		}
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	if loadJ.A <= 0 || genJ.A != 0 {
		t.Fatalf("方案 B 的地影抽取 %g，地影发电 %g", loadJ.A, genJ.A)
	}
	if cell(true, generation.A) != "10.774676" || cell(true, generation.B) != "14.366235" || cell(true, generation.Diff) != "3.591559" {
		t.Fatalf("有地影时发电 = %s %s %s", cell(true, generation.A), cell(true, generation.B), cell(true, generation.Diff))
	}
	if cell(true, margin.A) != "-19.225324" || cell(true, margin.B) != "-15.633765" || cell(true, margin.Diff) != "3.591559" {
		t.Fatalf("有地影时功率裕度 = %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "array_temperature_envelope_high_k")
	if cell(true, low.A) != "205.973620" || cell(true, low.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_low_k") || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_high_k") {
		t.Fatalf("有地影时本体温度低值 = %s %s %s，不变量 %v", cell(true, low.A), cell(true, low.B), cell(true, low.Diff), cmp.UnchangedQuantities)
	}
	if cell(true, high.A) != "239.983356" || cell(true, high.B) != "231.529533" || cell(true, high.Diff) != "-8.453822" || slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_high_k") {
		t.Fatalf("有地影时帆板温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	assertWatched(t, cmp)
}

func TestArrayPackingFactorChangesGenerationAndMargin(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-packing-factor.json")
	if len(base.SolarArrays) != 2 || len(other.SolarArrays) != 2 {
		t.Fatal("示例应各有两翼")
	}
	for i := range base.SolarArrays {
		if base.SolarArrays[i].PackingFactor != 0.9 || other.SolarArrays[i].PackingFactor != 0.7 {
			t.Fatalf("翼 %d 装填因子 %g %g", i, base.SolarArrays[i].PackingFactor, other.SolarArrays[i].PackingFactor)
		}
		if base.SolarArrays[i].CellEfficiency != other.SolarArrays[i].CellEfficiency || base.SolarArrays[i].SolarAbsorptance != other.SolarArrays[i].SolarAbsorptance || base.SolarArrays[i].WidthM != other.SolarArrays[i].WidthM || base.SolarArrays[i].HeightM != other.SolarArrays[i].HeightM || base.SolarArrays[i].NormalBody != other.SolarArrays[i].NormalBody {
			t.Fatal("对照改动了电池效率、吸收率、尺寸或法向")
		}
		if base.SolarArrays[i].Source != core.SourceAssumed || other.SolarArrays[i].Source != core.SourceAssumed {
			t.Fatal("示例装填因子的来源不是 assumed")
		}
	}
	if base.Assumptions.ArrayPointing != other.Assumptions.ArrayPointing {
		t.Fatal("对照改动了帆板指向")
	}
	efficient := other
	efficient.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	efficient.SolarArrays[0].CellEfficiency = 0.4
	efficient.SolarArrays[1].CellEfficiency = 0.4
	if _, err := DeriveSingleFactor(base, efficient, FactorArrayPackingFactor); err == nil {
		t.Fatal("电池效率不一致时不应只改装填因子")
	}
	wide := other
	wide.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	wide.SolarArrays[0].WidthM = 0.8
	wide.SolarArrays[1].WidthM = 0.8
	if _, err := DeriveSingleFactor(base, wide, FactorArrayPackingFactor); err == nil {
		t.Fatal("宽度不一致时不应只改装填因子")
	}
	unequal := other
	unequal.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	unequal.SolarArrays[1].PackingFactor = 0.5
	if _, err := DeriveSingleFactor(base, unequal, FactorArrayPackingFactor); err == nil {
		t.Fatal("两翼装填因子不同时不应当成一个参数")
	}
	oneWing := other
	oneWing.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	oneWing.SolarArrays[1].PackingFactor = base.SolarArrays[1].PackingFactor
	if _, err := DeriveSingleFactor(base, oneWing, FactorArrayPackingFactor); err == nil {
		t.Fatal("只改一翼时不应派生")
	}
	same := other
	same.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	same.SolarArrays[0].PackingFactor = 0.9
	same.SolarArrays[1].PackingFactor = 0.9
	if _, err := DeriveSingleFactor(base, same, FactorArrayPackingFactor); err == nil {
		t.Fatal("装填因子没有变化时不应派生")
	}
	zero := other
	zero.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	zero.SolarArrays[0].PackingFactor = 0
	zero.SolarArrays[1].PackingFactor = 0
	if _, err := DeriveSingleFactor(base, zero, FactorArrayPackingFactor); err == nil {
		t.Fatal("装填因子为 0 时不应通过 (0, 1]")
	}
	tiny := other
	tiny.SolarArrays = append([]core.SolarArray(nil), other.SolarArrays...)
	tiny.SolarArrays[0].PackingFactor = 0.901
	tiny.SolarArrays[1].PackingFactor = 0.901
	tinyDerived, err := DeriveSingleFactor(base, tiny, FactorArrayPackingFactor)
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
	if _, err := CompareDerived(base, tiny, tinyDerived, baseResult, tinyResult, FactorArrayPackingFactor); err == nil {
		t.Fatal("发电或功率裕度差不到 1 W 时不应发表装填因子对照")
	}
	derived, err := DeriveSingleFactor(base, other, FactorArrayPackingFactor)
	if err != nil {
		t.Fatal(err)
	}
	for i := range derived.SolarArrays {
		if derived.SolarArrays[i].PackingFactor != 0.7 || derived.SolarArrays[i].CellEfficiency != base.SolarArrays[i].CellEfficiency || derived.SolarArrays[i].WidthM != base.SolarArrays[i].WidthM || derived.SolarArrays[i].SolarAbsorptance != base.SolarArrays[i].SolarAbsorptance {
			t.Fatalf("派生装填因子或其余光学几何不对: %+v", derived.SolarArrays[i])
		}
	}
	if derived.Assumptions.ArrayPointing != base.Assumptions.ArrayPointing {
		t.Fatal("派生方案改动了帆板指向")
	}
	sum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, sum)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArrayPackingFactor)
	if err != nil {
		t.Fatal(err)
	}
	wantChanged := []string{"solar_arrays[0].packing_factor", "solar_arrays[1].packing_factor"}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != ArrayPackingFactorPath || !slices.Equal(cmp.Changed, wantChanged) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("装填因子单因素没有共享采样时刻")
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Unit != "W" || margin.Unit != "W" || generation.Marking != "simulated" || margin.Marking != "simulated" {
		t.Fatalf("发电或功率裕度标记不对: %+v %+v", generation, margin)
	}
	if cell(true, generation.A) != "43.728951" || cell(true, generation.B) != "34.011407" || cell(true, generation.Diff) != "-9.717545" {
		t.Fatalf("发电 = %s %s %s", cell(true, generation.A), cell(true, generation.B), cell(true, generation.Diff))
	}
	if cell(true, margin.A) != "13.728951" || cell(true, margin.B) != "4.011407" || cell(true, margin.Diff) != "-9.717545" {
		t.Fatalf("功率裕度 = %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	if math.Abs(generation.Diff-margin.Diff) > 1e-9 {
		t.Fatalf("功率裕度差 %g 与发电差 %g 不一致", margin.Diff, generation.Diff)
	}
	aux := mustCompare(t, cmp.Auxiliary, "generated_power_w")
	if !aux.DiffPresent || math.Abs(aux.Diff-generation.Diff) > 1e-9 || aux.Marking != "simulated" {
		t.Fatalf("辅助发电差 %g 与账本发电差 %g 不一致", aux.Diff, generation.Diff)
	}
	bus := mustCompare(t, cmp.Auxiliary, "bus_load_w")
	if bus.Diff != 0 || bus.A != 30 || bus.Marking != "simulated" || slices.Contains(cmp.UnchangedQuantities, "bus_load_w") {
		t.Fatalf("合成负载被改写: %+v，不变量 %v", bus, cmp.UnchangedQuantities)
	}
	low := mustCompare(t, cmp.Rows, "array_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "array_temperature_envelope_high_k")
	if cell(true, low.A) != "305.188877" || cell(true, low.B) != "298.993564" || cell(true, low.Diff) != "-6.195313" || low.Marking != "simulated" {
		t.Fatalf("温度低值 = %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff))
	}
	if cell(true, high.A) != "305.188877" || cell(true, high.B) != "298.993564" || cell(true, high.Diff) != "-6.195313" || high.Marking != "simulated" {
		t.Fatalf("温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	if slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_low_k") || slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_high_k") {
		t.Fatalf("有差值的温度被写成不变: %v", cmp.UnchangedQuantities)
	}
	wantUnchanged := []string{"body_temperature_envelope_low_k", "body_temperature_envelope_high_k", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" {
			t.Fatalf("%s = %+v", name, row)
		}
	}
	if slices.Contains(cmp.UnchangedQuantities, "array_generation_w") || slices.Contains(cmp.UnchangedQuantities, "power_margin_w") || slices.Contains(cmp.UnchangedQuantities, "generated_power_w") {
		t.Fatalf("变化的发电被写成不变: %v", cmp.UnchangedQuantities)
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值为 0 时也不改写成不变", name)
		}
	}
	assertWatched(t, cmp)
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.packing_factor",
		"derived_factor: array_packing_factor",
		"derived_base: scheme-a",
		"derived_other: scheme-array-packing-factor",
		"derived_source: canonical_bytes",
		"changed_inputs: solar_arrays[0].packing_factor solar_arrays[1].packing_factor",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t34.011407\t-9.717545",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t4.011407\t-9.717545",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t298.993564\t-6.195313",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t298.993564\t-6.195313",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"仅发电表面共同的装填因子发生变化",
		"不把发电余量当作热输入",
		"四项地影焦耳差值为 0",
		"scientific_status: unverified",
		"domain\tpower\t",
		"shared solar-array packing_factor",
		"not a shadowing model",
		"generation leftover is not a heat input",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func TestArrayPackingFactorKeepsEclipseJoulesOnSchemeB(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-packing-factor.json")
	for i := range base.SolarArrays {
		if base.SolarArrays[i].PackingFactor != 0.9 || base.SolarArrays[i].CellEfficiency != 0.3 {
			t.Fatalf("方案 B 翼 %d 的装填因子或电池效率不是默认值", i)
		}
	}
	derived, err := DeriveSingleFactor(base, other, FactorArrayPackingFactor)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArrayPackingFactor)
	if err != nil {
		t.Fatal(err)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A <= 0 || duration.Diff != 0 {
		t.Fatalf("方案 B 的地影时长 = %g，差值 %g", duration.A, duration.Diff)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if math.Abs(generation.Diff) < 1 || math.Abs(margin.Diff) < 1 || math.Abs(generation.Diff-margin.Diff) > 1e-9 {
		t.Fatalf("有地影时发电或功率裕度没有可读差值: %g %g", generation.Diff, margin.Diff)
	}
	bus := mustLedgerCompare(t, cmp.Ledger, "bus_load_w")
	if bus.Diff != 0 {
		t.Fatalf("有地影时合成负载差值 = %g", bus.Diff)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" || !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("有地影时 %s 的差值不是 0: %+v，不变量 %v", name, row, cmp.UnchangedQuantities)
		}
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	if loadJ.A <= 0 || genJ.A != 0 {
		t.Fatalf("方案 B 的地影抽取 %g，地影发电 %g", loadJ.A, genJ.A)
	}
	if cell(true, generation.A) != "10.774676" || cell(true, generation.B) != "8.380304" || cell(true, generation.Diff) != "-2.394373" {
		t.Fatalf("有地影时发电 = %s %s %s", cell(true, generation.A), cell(true, generation.B), cell(true, generation.Diff))
	}
	if cell(true, margin.A) != "-19.225324" || cell(true, margin.B) != "-21.619696" || cell(true, margin.Diff) != "-2.394373" {
		t.Fatalf("有地影时功率裕度 = %s %s %s", cell(true, margin.A), cell(true, margin.B), cell(true, margin.Diff))
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if cell(true, low.A) != "205.973620" || cell(true, low.Diff) != "0.000000" || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_low_k") || !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_high_k") {
		t.Fatalf("有地影时本体温度低值 = %s %s %s，不变量 %v", cell(true, low.A), cell(true, low.B), cell(true, low.Diff), cmp.UnchangedQuantities)
	}
	high = mustCompare(t, cmp.Rows, "array_temperature_envelope_high_k")
	if cell(true, high.A) != "239.983356" || cell(true, high.B) != "235.111710" || cell(true, high.Diff) != "-4.871645" || slices.Contains(cmp.UnchangedQuantities, "array_temperature_envelope_high_k") {
		t.Fatalf("有地影时温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
	assertWatched(t, cmp)
}
