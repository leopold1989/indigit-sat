package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestAttitudeModeChangesOnlyTheLedgerGeneration(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-attitude.json")
	if base.Assumptions.AttitudeMode.Mode != "nadir_pointing" || other.Assumptions.AttitudeMode.Mode != "velocity_roll_to_zenith" {
		t.Fatalf("模式 = %s %s", base.Assumptions.AttitudeMode.Mode, other.Assumptions.AttitudeMode.Mode)
	}
	if base.Assumptions.Attitude != "nadir_body_axes" || other.Assumptions.Attitude != base.Assumptions.Attitude {
		t.Fatal("替代模式离开了假定的 nadir_body_axes")
	}
	derived, err := DeriveSingleFactor(base, other, FactorAttitude)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorAttitude)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != "assumptions.attitude_mode.mode" || !slices.Equal(cmp.Changed, []string{"assumptions.attitude_mode.mode"}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("姿态单因素没有共享采样时刻")
	}
	for _, name := range []string{"orbit_altitude_m", "nodal_local_time_h", "illumination_sunlit_fraction", "eclipse_duration_s"} {
		row := mustCompare(t, cmp.Rows, name)
		if !row.DiffPresent || row.Diff != 0 {
			t.Fatalf("%s 差值 = %g present %v", name, row.Diff, row.DiffPresent)
		}
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Marking != "simulated" || margin.Marking != "simulated" {
		t.Fatalf("账本标记 = %s %s", generation.Marking, margin.Marking)
	}
	if !generation.DiffPresent || !margin.DiffPresent {
		t.Fatal("发电或功率裕度差值缺失")
	}
	if math.Abs(generation.Diff) <= 1 {
		t.Fatalf("姿态模式没有在账本上形成可见的发电差: %g", generation.Diff)
	}
	if math.Abs(generation.Diff-margin.Diff) > 1e-9 {
		t.Fatalf("功率裕度差 %g 与发电差 %g 不一致", margin.Diff, generation.Diff)
	}
	if generation.A <= generation.B {
		t.Fatalf("天底指向发电 %g 没有高于固定滚转 %g", generation.A, generation.B)
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"derived_factor: attitude",
		"derived_base: scheme-a",
		"derived_other: scheme-attitude",
		"derived_source: canonical_bytes",
		"changed_inputs: assumptions.attitude_mode.mode",
		"仅姿态模式发生变化",
		"velocity_roll_to_zenith",
		"nadir_pointing",
		"scientific_status: unverified",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"不是姿态控制，也不是六自由度",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}

func TestArrayPointingChangesOnlyTheLedgerGeneration(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-array-pointing.json")
	if base.Assumptions.ArrayPointing.Mode != "body_fixed" || other.Assumptions.ArrayPointing.Mode != "sun_facing" {
		t.Fatalf("指向 = %s %s", base.Assumptions.ArrayPointing.Mode, other.Assumptions.ArrayPointing.Mode)
	}
	if base.Assumptions.ArrayPointing.Source != core.SourceAssumed || other.Assumptions.ArrayPointing.Source != core.SourceAssumed {
		t.Fatal("示例帆板指向的来源不是 assumed")
	}
	if base.Assumptions.AttitudeMode.Mode != other.Assumptions.AttitudeMode.Mode {
		t.Fatal("替代指向改了姿态模式")
	}
	derived, err := DeriveSingleFactor(base, other, FactorArrayPointing)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArrayPointing)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != "assumptions.array_pointing.mode" || !slices.Equal(cmp.Changed, []string{"assumptions.array_pointing.mode"}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("帆板指向单因素没有共享采样时刻")
	}
	for _, name := range []string{"orbit_altitude_m", "nodal_local_time_h", "illumination_sunlit_fraction", "eclipse_duration_s"} {
		row := mustCompare(t, cmp.Rows, name)
		if !row.DiffPresent || row.Diff != 0 {
			t.Fatalf("%s 差值 = %g present %v", name, row.Diff, row.DiffPresent)
		}
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	loadRow := mustLedgerCompare(t, cmp.Ledger, "bus_load_w")
	if generation.Marking != "simulated" || margin.Marking != "simulated" || loadRow.Marking != "simulated" {
		t.Fatalf("账本标记 = %s %s %s", generation.Marking, margin.Marking, loadRow.Marking)
	}
	if !generation.DiffPresent || !margin.DiffPresent || !loadRow.DiffPresent || loadRow.Diff != 0 {
		t.Fatal("发电、功率裕度或负载差值不符合单因素")
	}
	if math.Abs(generation.Diff) <= 1 {
		t.Fatalf("帆板指向没有在账本上形成可见的发电差: %g", generation.Diff)
	}
	if math.Abs(generation.Diff-margin.Diff) > 1e-9 {
		t.Fatalf("功率裕度差 %g 与发电差 %g 不一致", margin.Diff, generation.Diff)
	}
	if generation.B <= generation.A {
		t.Fatalf("对日发电 %g 没有高于本体固定 %g", generation.B, generation.A)
	}
	for _, row := range cmp.Ledger {
		if row.Marking != "simulated" {
			t.Fatalf("账本项 %s 标记 = %s", row.Name, row.Marking)
		}
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"derived_factor: array_pointing",
		"derived_base: scheme-a",
		"derived_other: scheme-array-pointing",
		"derived_source: canonical_bytes",
		"changed_inputs: assumptions.array_pointing.mode",
		"仅帆板指向发生变化",
		"sun_facing",
		"body_fixed",
		"scientific_status: unverified",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"domain\tarray_pointing\t",
		"不是帆板驱动，也不是六自由度",
		"不是共用铰链",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}
