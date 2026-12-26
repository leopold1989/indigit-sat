package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestRadiatorWidthChangesOnlyTheTemperatureEnvelope(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-radiator.json")
	if len(base.Radiators) != 1 || len(other.Radiators) != 1 {
		t.Fatal("示例应各有一块散热面")
	}
	if base.Radiators[0].WidthM != 0.5 || other.Radiators[0].WidthM != 1 || base.Radiators[0].HeightM != 0.4 || other.Radiators[0].HeightM != base.Radiators[0].HeightM {
		t.Fatalf("宽度 %g %g，高度 %g %g", base.Radiators[0].WidthM, other.Radiators[0].WidthM, base.Radiators[0].HeightM, other.Radiators[0].HeightM)
	}
	if base.Radiators[0].Source != core.SourceAssumed || other.Radiators[0].Source != core.SourceAssumed {
		t.Fatal("示例散热面的来源不是 assumed")
	}
	mismatched := other
	mismatched.Radiators = append([]core.Radiator(nil), other.Radiators...)
	mismatched.Radiators[0].HeightM = 0.2
	if _, err := DeriveSingleFactor(base, mismatched, FactorRadiatorArea); err == nil {
		t.Fatal("高度不一致时不应只改宽度")
	}
	derived, err := DeriveSingleFactor(base, other, FactorRadiatorArea)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Radiators[0].WidthM != 1 || derived.Radiators[0].HeightM != 0.4 {
		t.Fatalf("派生尺寸 = %g × %g", derived.Radiators[0].WidthM, derived.Radiators[0].HeightM)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorRadiatorArea)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != "radiators[0].width_m" || !slices.Equal(cmp.Changed, []string{"radiators[0].width_m"}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("散热面积单因素没有共享采样时刻")
	}
	for _, name := range []string{"orbit_altitude_m", "nodal_local_time_h", "illumination_sunlit_fraction", "eclipse_duration_s", "power_margin_w"} {
		row := mustCompare(t, cmp.Rows, name)
		if !row.DiffPresent || row.Diff != 0 {
			t.Fatalf("%s 差值 = %g present %v", name, row.Diff, row.DiffPresent)
		}
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if low.Unit != "K" || high.Unit != "K" || low.Marking != "simulated" || high.Marking != "simulated" {
		t.Fatalf("温度行 = %+v %+v", low, high)
	}
	if !low.DiffPresent || !high.DiffPresent || math.Abs(low.Diff) < 1 || math.Abs(high.Diff) < 1 {
		t.Fatalf("温度包络没有可读差值: 低 %g 高 %g", low.Diff, high.Diff)
	}
	if low.B >= low.A || high.B >= high.A {
		t.Fatalf("加宽散热面没有降低温度: 低 %g -> %g，高 %g -> %g", low.A, low.B, high.A, high.B)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Diff != 0 || margin.Diff != 0 || margin.Unit != "W" {
		t.Fatalf("发电或功率裕度被面积改动: %+v %+v", generation, margin)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" {
			t.Fatalf("%s 被面积改动: %+v", name, row)
		}
	}
	wantUnchanged := []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: radiators[0].width_m",
		"derived_factor: radiator_area",
		"derived_base: scheme-a",
		"derived_other: scheme-radiator",
		"derived_source: canonical_bytes",
		"changed_inputs: radiators[0].width_m",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"仅第一块散热面的宽度发生变化",
		"差值为 0，不是变化",
		"scientific_status: unverified",
		"domain\tthermal\t",
		"width_m times height_m",
		"the array node owns solar-array planforms",
		"the two nodes do not exchange heat",
		"not a scientifically accepted input",
		"不是热有限元",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func TestRadiatorWidthLeavesEclipseJoulesUnchangedWhenEclipseExists(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-radiator.json")
	derived, err := DeriveSingleFactor(base, other, FactorRadiatorArea)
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
	if _, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorRadiatorArea); err != nil {
		t.Fatalf("方案 B 的本体节点两端现在都至少差 1 K，应发表散热面积对照，得到 %v", err)
	}
	cmp, err := Compare(base, baseResult, derived, derivedResult)
	if err != nil {
		t.Fatal(err)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A <= 0 || duration.Diff != 0 {
		t.Fatalf("方案 B 的地影时长 = %g，差值 %g", duration.A, duration.Diff)
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	marginJ := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	if loadJ.A <= 0 || loadJ.Diff != 0 || genJ.Diff != 0 || marginJ.Diff != 0 {
		t.Fatalf("有地影时焦耳被面积改动: 抽取 %+v 发电 %+v 余量 %+v", loadJ, genJ, marginJ)
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if cell(true, low.A) != "205.973620" || cell(true, low.B) != "185.651125" || cell(true, low.Diff) != "-20.322495" {
		t.Fatalf("有地影时温度低值 = %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff))
	}
	if cell(true, high.A) != "275.017099" || cell(true, high.B) != "272.245896" || cell(true, high.Diff) != "-2.771204" {
		t.Fatalf("有地影时温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
}

func TestRadiatorEmissivityChangesTheTemperatureEnvelope(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-radiator-emissivity.json")
	peer, _ := load(t, "../../configs/schemes/scheme-b.json")
	if len(base.Radiators) != 1 || len(other.Radiators) != 1 || len(peer.Radiators) != 1 {
		t.Fatal("示例应各有一块散热面")
	}
	if base.Radiators[0].IREmissivity != 0.85 || peer.Radiators[0].IREmissivity != 0.85 || other.Radiators[0].IREmissivity != 0.5 {
		t.Fatalf("发射率 = %g %g %g", base.Radiators[0].IREmissivity, peer.Radiators[0].IREmissivity, other.Radiators[0].IREmissivity)
	}
	if other.Radiators[0].Source != core.SourceAssumed || other.Radiators[0].SolarAbsorptance != base.Radiators[0].SolarAbsorptance || other.Radiators[0].WidthM != base.Radiators[0].WidthM || other.Radiators[0].HeightM != base.Radiators[0].HeightM || other.Radiators[0].NormalBody != base.Radiators[0].NormalBody {
		t.Fatal("发射率对照改了太阳吸收率、尺寸、法向或来源")
	}
	same := other
	same.Radiators = append([]core.Radiator(nil), other.Radiators...)
	same.Radiators[0].IREmissivity = base.Radiators[0].IREmissivity
	if _, err := DeriveSingleFactor(base, same, FactorRadiatorEmissivity); err == nil {
		t.Fatal("发射率没有变化时不应派生")
	}
	absorptance := other
	absorptance.Radiators = append([]core.Radiator(nil), other.Radiators...)
	absorptance.Radiators[0].SolarAbsorptance = 0.4
	if _, err := DeriveSingleFactor(base, absorptance, FactorRadiatorEmissivity); err == nil {
		t.Fatal("太阳吸收率不一致时不应只改发射率")
	}
	wide := other
	wide.Radiators = append([]core.Radiator(nil), other.Radiators...)
	wide.Radiators[0].WidthM = 1
	if _, err := DeriveSingleFactor(base, wide, FactorRadiatorEmissivity); err == nil {
		t.Fatal("宽度不一致时不应只改发射率")
	}
	short := other
	short.Radiators = append([]core.Radiator(nil), other.Radiators...)
	short.Radiators[0].HeightM = 0.2
	if _, err := DeriveSingleFactor(base, short, FactorRadiatorEmissivity); err == nil {
		t.Fatal("高度不一致时不应只改发射率")
	}
	turned := other
	turned.Radiators = append([]core.Radiator(nil), other.Radiators...)
	turned.Radiators[0].NormalBody = [3]float64{0, 0, 1}
	if _, err := DeriveSingleFactor(base, turned, FactorRadiatorEmissivity); err == nil {
		t.Fatal("法向不一致时不应只改发射率")
	}
	derived, err := DeriveSingleFactor(base, other, FactorRadiatorEmissivity)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Radiators[0].IREmissivity != 0.5 || derived.Radiators[0].SolarAbsorptance != 0.2 || derived.Radiators[0].WidthM != 0.5 || derived.Radiators[0].HeightM != 0.4 {
		t.Fatalf("派生散热面 = %+v", derived.Radiators[0])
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorRadiatorEmissivity)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != RadiatorEmissivityPath || !slices.Equal(cmp.Changed, []string{RadiatorEmissivityPath}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("散热发射率单因素没有共享采样时刻")
	}
	for _, name := range []string{"orbit_altitude_m", "nodal_local_time_h", "illumination_sunlit_fraction", "eclipse_duration_s"} {
		row := mustCompare(t, cmp.Rows, name)
		if !row.DiffPresent || row.Diff != 0 {
			t.Fatalf("%s 差值 = %g present %v", name, row.Diff, row.DiffPresent)
		}
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if low.Unit != "K" || high.Unit != "K" || low.Marking != "simulated" || high.Marking != "simulated" {
		t.Fatalf("温度行 = %+v %+v", low, high)
	}
	if !low.DiffPresent || !high.DiffPresent || math.Abs(low.Diff) < readableKelvin || math.Abs(high.Diff) < readableKelvin {
		t.Fatalf("温度包络没有可读差值: 低 %g 高 %g", low.Diff, high.Diff)
	}
	if low.B <= low.A || high.B <= high.A {
		t.Fatalf("降低发射率没有升高温度: 低 %g -> %g，高 %g -> %g", low.A, low.B, high.A, high.B)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	aux := mustCompare(t, cmp.Auxiliary, "generated_power_w")
	if generation.Diff != 0 || margin.Diff != 0 || aux.Diff != 0 || margin.Unit != "W" {
		t.Fatalf("发电或功率裕度被发射率改动: %+v %+v %+v", generation, margin, aux)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" {
			t.Fatalf("%s 被发射率改动: %+v", name, row)
		}
	}
	wantUnchanged := []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	if slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_low_k") || slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_high_k") {
		t.Fatal("有差值的温度包络被写成不变")
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: radiators[0].ir_emissivity",
		"derived_factor: radiator_emissivity",
		"derived_base: scheme-a",
		"derived_other: scheme-radiator-emissivity",
		"derived_source: canonical_bytes",
		"changed_inputs: radiators[0].ir_emissivity",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"仅第一块散热面的红外发射率发生变化",
		"同时用于该散热面的热辐射和地球红外吸收",
		"温度包络是这两项一起算出的净结果",
		"若差值为 0，列在 unchanged_quantities，不是变化",
		"scientific_status: unverified",
		"domain\tthermal\t",
		"used both for that radiator's heat rejection and for its Earth-infrared absorption",
		"published temperature envelope is the net",
		"no coatings suite",
		"no multi-node thermal network",
		"no view factor",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	t.Logf("温度低值 %g -> %g，差值 %g；高值 %g -> %g，差值 %g", low.A, low.B, low.Diff, high.A, high.B, high.Diff)
	t.Logf("发电 %g 差值 %g；功率裕度 %g 差值 %g", generation.A, generation.Diff, margin.A, margin.Diff)
}

func TestRadiatorEmissivityLeavesEclipseJoulesUnchangedWhenEclipseExists(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-radiator-emissivity.json")
	derived, err := DeriveSingleFactor(base, other, FactorRadiatorEmissivity)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorRadiatorEmissivity)
	if err != nil {
		t.Fatal(err)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A <= 0 || duration.Diff != 0 {
		t.Fatalf("方案 B 的地影时长 = %g，差值 %g", duration.A, duration.Diff)
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	marginJ := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	if loadJ.A <= 0 || loadJ.Diff != 0 || genJ.Diff != 0 || marginJ.Diff != 0 {
		t.Fatalf("有地影时焦耳被发射率改动: 抽取 %+v 发电 %+v 余量 %+v", loadJ, genJ, marginJ)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Diff != 0 || margin.Diff != 0 {
		t.Fatalf("有地影时发电或功率裕度被发射率改动: %+v %+v", generation, margin)
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if math.Abs(low.Diff) < readableKelvin || math.Abs(high.Diff) < readableKelvin {
		t.Fatalf("有地影时温度包络没有可读差值: %g %g", low.Diff, high.Diff)
	}
}

func TestRadiatorEmissivityRefusesAnUnreadableTemperatureChange(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other := base
	other.ID = "scheme-tiny-emissivity"
	other.Radiators = append([]core.Radiator(nil), base.Radiators...)
	other.Radiators[0].IREmissivity = 0.849
	derived, err := DeriveSingleFactor(base, other, FactorRadiatorEmissivity)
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
	if _, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorRadiatorEmissivity); err == nil {
		t.Fatal("温度包络差不到 1 K 时不应发表散热发射率对照")
	}
}

func TestUnchangedRadiatorEmissivityOmitsAMovingQuantity(t *testing.T) {
	rows := []Row{
		{Name: "power_margin_w", Diff: 2, DiffPresent: true},
		{Name: ledger.NameBodyTemperatureLow, Diff: 2, DiffPresent: true},
		{Name: ledger.NameBodyTemperatureHigh, Diff: 3, DiffPresent: true},
		{Name: ledger.NameArrayTemperatureLow, Diff: 0, DiffPresent: true},
		{Name: ledger.NameArrayTemperatureHigh, Diff: 0, DiffPresent: true},
	}
	aux := []Row{{Name: "generated_power_w", Diff: 0, DiffPresent: true}}
	book := []LedgerRow{{Name: "array_generation_w", Diff: 2, DiffPresent: true}}
	eclipse := []EclipseRow{
		{Name: "eclipse_load_energy_j", Diff: 0, DiffPresent: true},
		{Name: "eclipse_generation_energy_j", Diff: 0, DiffPresent: true},
		{Name: "battery_usable_energy_j", Diff: 0, DiffPresent: true},
		{Name: "eclipse_energy_margin_j", Diff: 0, DiffPresent: true},
	}
	got, err := unchangedRadiatorEmissivityQuantities(rows, aux, book, eclipse)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"generated_power_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j", ledger.NameArrayTemperatureLow, ledger.NameArrayTemperatureHigh}
	if !slices.Equal(got, want) {
		t.Fatalf("不变量 = %v", got)
	}
	if slices.Contains(got, "array_generation_w") || slices.Contains(got, "power_margin_w") {
		t.Fatal("有差值的发电或功率裕度被写成不变")
	}
}
