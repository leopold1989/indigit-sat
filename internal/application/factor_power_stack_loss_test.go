package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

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
