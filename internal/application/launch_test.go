package application

import (
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestLaunchConstraintPublishesVerdictWithoutTouchingLedger(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	identity, canonical, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("缺省发射约束改变了方案 A 的冻结身份: %s", identity)
	}
	if strings.Contains(string(canonical), "launch") {
		t.Fatal("缺省发射约束进入了方案 A 的冻结身份")
	}
	if _, err := FormatLaunchConstraint(base, identity); err == nil {
		t.Fatal("没有发射约束的方案应被拒绝")
	}

	match, matchHash := load(t, "../../configs/schemes/scheme-launch-match.json")
	mismatch, mismatchHash := load(t, "../../configs/schemes/scheme-launch-mismatch.json")
	matchText, err := FormatLaunchConstraint(match, matchHash)
	if err != nil {
		t.Fatal(err)
	}
	mismatchText, err := FormatLaunchConstraint(mismatch, mismatchHash)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"role: design_constraint",
		"scientific_status: unverified",
		"output_marking: simulated",
		"mass_kg: 8.000000",
		"mass_source: assumed",
		"envelope_x_m: 0.300000",
		"envelope_y_m: 0.200000",
		"envelope_z_m: 0.400000",
		"envelope_source: assumed",
		"injection_altitude_m: 500000.000000",
		"injection_ltan_h: 6.000000",
		"injection_node_kind: ltan",
		"scheme_altitude_m: 500000.000000",
		"scheme_ltan_h: 6.000000",
		"altitude_agreement: match",
		"ltan_agreement: match",
		"injection_consistency: consistent",
		"disagreement: none",
		"orbit_inputs: not_rewritten",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
		"mass_properties: missing",
	} {
		if !strings.Contains(matchText, want) {
			t.Fatalf("一致报告缺少 %q\n%s", want, matchText)
		}
	}
	for _, want := range []string{
		"injection_altitude_m: 600000.000000",
		"injection_ltan_h: 10.500000",
		"scheme_altitude_m: 500000.000000",
		"scheme_ltan_h: 6.000000",
		"altitude_agreement: differ",
		"ltan_agreement: differ",
		"injection_consistency: inconsistent",
		"disagreement: altitude_m,ltan",
		"orbit_inputs: not_rewritten",
	} {
		if !strings.Contains(mismatchText, want) {
			t.Fatalf("不一致报告缺少 %q\n%s", want, mismatchText)
		}
	}
	if match.Orbit.AltitudeM.Value != base.Orbit.AltitudeM.Value || match.Orbit.NodalLocalTimeH.Value != base.Orbit.NodalLocalTimeH.Value {
		t.Fatal("发射约束改写了方案轨道")
	}
	if mismatch.Orbit.AltitudeM.Value != 500000 || mismatch.Orbit.NodalLocalTimeH.Value != 6 {
		t.Fatal("不一致示例的方案轨道不再是方案 A")
	}

	baseRun := mustRun(t, base)
	matchRun := mustRun(t, match)
	mismatchRun := mustRun(t, mismatch)
	for _, name := range []string{
		"orbit_altitude_m",
		"nodal_local_time_h",
		"illumination_sunlit_fraction",
		"eclipse_duration_s",
		"power_margin_w",
		"body_temperature_envelope_low_k",
		"body_temperature_envelope_high_k",
		"array_temperature_envelope_low_k",
		"array_temperature_envelope_high_k",
	} {
		got := mustRow(t, matchRun.Values, name)
		want := mustRow(t, baseRun.Values, name)
		if got != want {
			t.Fatalf("发射约束进入了已发表量 %s: %v != %v", name, got, want)
		}
		if mustRow(t, mismatchRun.Values, name) != want {
			t.Fatalf("不一致的入轨约束改写了 %s", name)
		}
	}
	for _, name := range []string{"array_generation_w", "power_margin_w", "bus_load_w"} {
		want := mustLedger(t, baseRun.Ledger, name).Value
		if mustLedger(t, matchRun.Ledger, name).Value != want || mustLedger(t, mismatchRun.Ledger, name).Value != want {
			t.Fatalf("发射约束进入了能量账 %s", name)
		}
	}
	if matchRun.Eclipse.Verdict != baseRun.Eclipse.Verdict || mismatchRun.Eclipse.Verdict != baseRun.Eclipse.Verdict {
		t.Fatal("发射约束改变了地影结论")
	}
	if len(matchRun.Eclipse.Terms) != len(baseRun.Eclipse.Terms) || len(mismatchRun.Eclipse.Terms) != len(baseRun.Eclipse.Terms) {
		t.Fatal("发射约束改变了地影焦耳行数")
	}
	for i, term := range baseRun.Eclipse.Terms {
		if matchRun.Eclipse.Terms[i] != term || mismatchRun.Eclipse.Terms[i] != term {
			t.Fatalf("发射约束进入了地影焦耳 %s", term.Name)
		}
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/launch-constraint.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != matchText+mismatchText {
		t.Fatal("显示夹具与命令行原文不一致")
	}

	onlyAltitude := mismatch
	onlyAltitude.Launch.Injection.NodalLocalTimeH.Value = onlyAltitude.Orbit.NodalLocalTimeH.Value
	altText, err := FormatLaunchConstraint(onlyAltitude, mismatchHash)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(altText, "injection_consistency: inconsistent") || !strings.Contains(altText, "disagreement: altitude_m\n") || strings.Contains(altText, "disagreement: altitude_m,ltan") {
		t.Fatalf("只差高度时的结论不对\n%s", altText)
	}
	if !strings.Contains(altText, "scheme_ltan_h: 6.000000") || !strings.Contains(altText, "scheme_altitude_m: 500000.000000") {
		t.Fatal("只差高度时改写了方案轨道的发表值")
	}
}

func TestCompareOmitsLaunchWhenSchemesDoNotCarryIt(t *testing.T) {
	a, aHash := load(t, "../../configs/schemes/scheme-a.json")
	b, bHash := load(t, "../../configs/schemes/scheme-b.json")
	ar, err := Run(a, aHash)
	if err != nil {
		t.Fatal(err)
	}
	br, err := Run(b, bHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := Compare(a, ar, b, br)
	if err != nil {
		t.Fatal(err)
	}
	text := FormatCompare(cmp)
	if strings.Contains(text, "launch") || strings.Contains(text, "injection_consistency") {
		t.Fatal("主对照出现了发射约束")
	}
	for _, path := range cmp.Changed {
		if strings.Contains(path, "launch") {
			t.Fatalf("主对照把发射约束当成了变化输入: %s", path)
		}
	}
}
