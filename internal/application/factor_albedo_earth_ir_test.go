package application

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestAlbedoChangesTheTemperatureEnvelope(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-albedo.json")
	if base.Assumptions.Albedo.Value != 0.3 || other.Assumptions.Albedo.Value != 0.5 {
		t.Fatalf("反照率 = %g %g", base.Assumptions.Albedo.Value, other.Assumptions.Albedo.Value)
	}
	same := other
	same.Assumptions.Albedo.Value = base.Assumptions.Albedo.Value
	if _, err := DeriveSingleFactor(base, same, FactorAlbedo); err == nil {
		t.Fatal("反照率没有变化时不应派生")
	}
	earthIR := other
	earthIR.Assumptions.EarthIRWM2.Value = 200
	if _, err := DeriveSingleFactor(base, earthIR, FactorAlbedo); err == nil {
		t.Fatal("地球红外通量不一致时不应只改反照率")
	}
	derived, err := DeriveSingleFactor(base, other, FactorAlbedo)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.Albedo.Value != 0.5 {
		t.Fatalf("派生反照率 = %g", derived.Assumptions.Albedo.Value)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorAlbedo)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != AlbedoPath || !slices.Equal(cmp.Changed, []string{AlbedoPath}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if !low.DiffPresent || !high.DiffPresent || math.Abs(low.Diff) < readableKelvin || math.Abs(high.Diff) < readableKelvin {
		t.Fatalf("温度包络 = 低 %g 高 %g", low.Diff, high.Diff)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Diff != 0 || margin.Diff != 0 {
		t.Fatalf("发电或功率裕度被反照率改动: %+v %+v", generation, margin)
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
		"single_factor: assumptions.albedo.value",
		"derived_factor: albedo",
		"derived_base: scheme-a",
		"derived_other: scheme-albedo",
		"derived_source: canonical_bytes",
		"changed_inputs: assumptions.albedo.value",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"仅假定地球反照率发生变化",
		"已经缩放进该面所在节点的稳态包络",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tthermal\t",
		"SAT-REQ-005 albedo changes only assumptions.albedo.value",
		"no multi-node thermal network",
		"no view factor",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func TestEarthIRChangesTheTemperatureEnvelope(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-earth-ir.json")
	if base.Assumptions.EarthIRWM2.Value != 230 || other.Assumptions.EarthIRWM2.Value != 100 {
		t.Fatalf("地球红外通量 = %g %g", base.Assumptions.EarthIRWM2.Value, other.Assumptions.EarthIRWM2.Value)
	}
	same := other
	same.Assumptions.EarthIRWM2.Value = base.Assumptions.EarthIRWM2.Value
	if _, err := DeriveSingleFactor(base, same, FactorEarthIR); err == nil {
		t.Fatal("地球红外通量没有变化时不应派生")
	}
	albedo := other
	albedo.Assumptions.Albedo.Value = 0.5
	if _, err := DeriveSingleFactor(base, albedo, FactorEarthIR); err == nil {
		t.Fatal("反照率不一致时不应只改地球红外通量")
	}
	derived, err := DeriveSingleFactor(base, other, FactorEarthIR)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.EarthIRWM2.Value != 100 {
		t.Fatalf("派生地球红外通量 = %g", derived.Assumptions.EarthIRWM2.Value)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorEarthIR)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != EarthIRPath || !slices.Equal(cmp.Changed, []string{EarthIRPath}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if !low.DiffPresent || !high.DiffPresent || math.Abs(low.Diff) < readableKelvin || math.Abs(high.Diff) < readableKelvin {
		t.Fatalf("温度包络 = 低 %g 高 %g", low.Diff, high.Diff)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Diff != 0 || margin.Diff != 0 {
		t.Fatalf("发电或功率裕度被地球红外通量改动: %+v %+v", generation, margin)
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
		"single_factor: assumptions.earth_ir_w_m2.value",
		"derived_factor: earth_ir",
		"derived_base: scheme-a",
		"derived_other: scheme-earth-ir",
		"derived_source: canonical_bytes",
		"changed_inputs: assumptions.earth_ir_w_m2.value",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"仅假定地球红外通量发生变化",
		"已经缩放进该面所在节点的稳态包络",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tthermal\t",
		"SAT-REQ-005 earth_ir changes only assumptions.earth_ir_w_m2.value",
		"no multi-node thermal network",
		"no view factor",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func TestEarthIRRefusesAnUnreadableTemperatureChange(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other := base
	other.ID = "scheme-tiny-earth-ir"
	other.Assumptions.EarthIRWM2.Value = 220
	derived, err := DeriveSingleFactor(base, other, FactorEarthIR)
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
	if _, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorEarthIR); err == nil {
		t.Fatal("温度包络差不到 1 K 时不应发表地球红外通量对照")
	}
}

func TestAlbedoRefusesAnUnreadableTemperatureChange(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other := base
	other.ID = "scheme-tiny-albedo"
	other.Assumptions.Albedo.Value = 0.301
	derived, err := DeriveSingleFactor(base, other, FactorAlbedo)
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
	if _, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorAlbedo); err == nil {
		t.Fatal("温度包络差不到 1 K 时不应发表反照率对照")
	}
}
