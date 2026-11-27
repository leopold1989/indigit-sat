package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestFrozenConfigReplays(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	first, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	if first.FrozenIdentity != second.FrozenIdentity || FormatRun(first) != FormatRun(second) {
		t.Fatal("同一冻结配置的两次运行应该相同")
	}
	if first.ScientificStatus != "unverified" || first.OutputMarking != "simulated" || first.NodeKind != "ltan" {
		t.Fatalf("状态 = %s %s %s", first.ScientificStatus, first.OutputMarking, first.NodeKind)
	}
	for _, row := range first.Values {
		switch row.Name {
		case "illumination_sunlit_fraction", "eclipse_duration_s", "power_margin_w", ledger.NameBodyTemperatureLow, ledger.NameBodyTemperatureHigh, ledger.NameArrayTemperatureLow, ledger.NameArrayTemperatureHigh:
			if row.Marking != "simulated" {
				t.Fatalf("%s 标记 = %s", row.Name, row.Marking)
			}
		case "nodal_local_time_h":
			if row.Marking != "ltan" {
				t.Fatalf("节点地方时标记 = %s", row.Marking)
			}
		}
	}
}

func TestMarginIsGenerationMinusLoad(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	result, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	got := mustRow(t, result.Values, "power_margin_w")
	gen := mustRow(t, result.Auxiliary, "generated_power_w")
	load := mustRow(t, result.Auxiliary, "bus_load_w")
	if math.Abs(got-(gen-load)) > 1e-9 {
		t.Fatalf("裕度 %g，发电 %g，负载 %g", got, gen, load)
	}
	if load != 30 || s.Assumptions.SunlitLoadW.Value != 30 || s.Assumptions.EclipseLoadW.Value != 30 {
		t.Fatalf("默认两段负载合成后应为 30 W，得到 %g", load)
	}
}

func TestTwoSchemeDifferenceIsNotSingleFactor(t *testing.T) {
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
	if cmp.Class != ClassScheme {
		t.Fatalf("分类 = %s，变化 = %v", cmp.Class, cmp.Changed)
	}
	for _, path := range cmp.Changed {
		if strings.Contains(path, "attitude") || strings.Contains(path, "array_pointing") {
			t.Fatalf("方案 A 与方案 B 的姿态和帆板指向应当相同: %v", cmp.Changed)
		}
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"node_kind: ltan",
		"beta_mapping: ltan",
		"difference_class: scheme",
		"illumination_sunlit_fraction\t1\tsimulated\t",
		"nodal_local_time_h\th\tltan\t",
		"高度与升交点地方时 LTAN 同时变化",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatalf("节点地方时不应再标为 pending\n%s", text)
	}
	alt := mustCompare(t, cmp.Rows, "orbit_altitude_m")
	if !alt.DiffPresent || alt.Diff != 100000 {
		t.Fatalf("高度差 = %g present %v", alt.Diff, alt.DiffPresent)
	}
}

func TestSingleAltitudeChange(t *testing.T) {
	a, hash := load(t, "../../configs/schemes/scheme-a.json")
	b := a
	b.ID = "scheme-a-altitude"
	b.Name = "只改高度"
	b.Orbit.AltitudeM.Value = 600000
	bHash := core.HashBytes([]byte("scheme-a-altitude"))
	ar, err := Run(a, hash)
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
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != "orbit.altitude_m.value" {
		t.Fatalf("分类 = %s %s，变化 = %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
}

func TestUnrealSunSyncDoesNotPublish(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	s.Orbit.AltitudeM.Value = 20000000
	got, err := Run(s, hash)
	if err == nil {
		t.Fatal("没有实数倾角时不应返回结果")
	}
	if got.SchemeID != "" || len(got.Ledger.Terms) != 0 || len(got.Eclipse.Terms) != 0 || got.Eclipse.Verdict != "" || len(got.SampleTimes) != 0 || len(got.Refinement) != 0 {
		t.Fatal("失败运行留下了已接受状态")
	}
}

func TestLedgerBalancesWithoutDoubleCounting(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	result, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := result.Ledger.Audit(); err != nil {
		t.Fatal(err)
	}
	gen := mustLedger(t, result.Ledger, "array_generation_w")
	load := mustLedger(t, result.Ledger, "bus_load_w")
	margin := mustLedger(t, result.Ledger, "power_margin_w")
	if gen.Role != ledger.RolePowerPort || gen.Sign != ledger.SignPositiveSupply {
		t.Fatalf("发电端口 = %+v", gen)
	}
	if load.Role != ledger.RolePowerPort || load.Sign != ledger.SignNegativeDraw || load.Owner != ledger.OwnerComposedBusLoad || load.Value != -30 {
		t.Fatalf("负载端口 = %+v", load)
	}
	if margin.Role != ledger.RoleSystemTotal || margin.Sign != ledger.SignSumOfPowerPorts {
		t.Fatalf("合计 = %+v", margin)
	}
	if math.Abs(gen.Value+load.Value-margin.Value) > 1e-9 || math.Abs(margin.Value-result.Ledger.PowerTotalW) > 1e-9 {
		t.Fatalf("端口 %g %g，合计 %g", gen.Value, load.Value, margin.Value)
	}
	if math.Abs(mustRow(t, result.Values, "power_margin_w")-margin.Value) > 1e-12 {
		t.Fatal("对照表里的功率裕度不是账本合计")
	}
	if math.Abs(mustRow(t, result.Auxiliary, "generated_power_w")-gen.Value) > 1e-12 {
		t.Fatal("辅助发电与账本发电不是同一个端口")
	}
	if math.Abs(mustRow(t, result.Auxiliary, "bus_load_w")+load.Value) > 1e-12 {
		t.Fatal("辅助负载与账本负载符号没有成对")
	}
	text := FormatRun(result)
	for _, want := range []string{"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t", "ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t", "domain\tenvironment\t", "circular SSO approximation", "no epoch", "assumed nadir_body_axes", "refinement\tarray_generation_w\tW\t360\t720\t"} {
		if !strings.Contains(text, want) {
			t.Fatalf("运行输出缺少 %q", want)
		}
	}
}

func TestRefinementAndSharedSamples(t *testing.T) {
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
	if ar.SamplesPerOrbit != 360 || ar.RefinementSamples != 720 || ar.SampleSpan != "one_nodal_orbit" {
		t.Fatalf("样本 = %d / %d %s", ar.SamplesPerOrbit, ar.RefinementSamples, ar.SampleSpan)
	}
	if len(ar.SampleTimes) != 360 || !slices.Equal(ar.SampleTimes, br.SampleTimes) || ar.SampleTimesSHA256 != br.SampleTimesSHA256 {
		t.Fatal("两个方案没有共用同一组 ψ")
	}
	for _, row := range ar.Refinement {
		if row.BaseSamples != 360 || row.FineSamples != 720 {
			t.Fatalf("细化行样本数 %+v", row)
		}
		if row.Name == "array_generation_w" || row.Name == "power_margin_w" || row.Name == "sampled_eclipse_fraction" {
			if !row.DeltaPresent {
				t.Fatalf("%s 没有细化差", row.Name)
			}
		}
	}
	for _, line := range ar.Domains {
		for _, phrase := range []string{"circular SSO approximation", "no epoch", "assumed nadir_body_axes"} {
			if !strings.Contains(line.Text, phrase) {
				t.Fatalf("%s 缺少 %s", line.Model, phrase)
			}
		}
	}
}

func TestMismatchedSamplesPublishNothing(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	result, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	other := result
	other.SampleTimes = append([]float64(nil), result.SampleTimes...)
	other.SampleTimes[0] += 0.01
	cmp, err := Compare(s, result, s, other)
	if err == nil {
		t.Fatal("采样时刻不同仍返回了对照")
	}
	if cmp.Class != "" || len(cmp.Rows) != 0 || len(cmp.Ledger) != 0 || cmp.A.SchemeID != "" {
		t.Fatal("失败的对照留下了已接受状态")
	}
}

func TestDerivedFactorsAreSingleFactor(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, otherHash := load(t, "../../configs/schemes/scheme-b.json")
	baseResult, err := Run(base, baseHash)
	if err != nil {
		t.Fatal(err)
	}
	otherResult, err := Run(other, otherHash)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := Compare(base, baseResult, other, otherResult)
	if err != nil {
		t.Fatal(err)
	}
	if pair.Class != ClassScheme {
		t.Fatalf("原方案对照分类 = %s", pair.Class)
	}
	for _, factor := range []string{FactorAltitude, FactorLTAN} {
		derived, err := DeriveSingleFactor(base, other, factor)
		if err != nil {
			t.Fatal(err)
		}
		sum, err := CanonicalSource(derived)
		if err != nil {
			t.Fatal(err)
		}
		if sum != derivedIdentity(t, derived) {
			t.Fatal("派生方案的源哈希不是由规范字节算出的")
		}
		derivedResult, err := Run(derived, sum)
		if err != nil {
			t.Fatal(err)
		}
		cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, factor)
		if err != nil {
			t.Fatal(err)
		}
		if cmp.Class != ClassSingleFactor || len(cmp.Changed) != 1 {
			t.Fatalf("%s 分类 = %s %v", factor, cmp.Class, cmp.Changed)
		}
		if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
			t.Fatal("单因素对照没有共享采样时刻")
		}
		text := FormatCompare(cmp)
		for _, want := range []string{
			"difference_class: single_factor",
			"derived_factor: " + factor,
			"derived_source: canonical_bytes",
			"shared_sample_times: psi",
			"ledger\tpower_margin_w\tW\tsystem_total\t",
			"scientific_status: unverified",
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("%s 输出缺少 %q", factor, want)
			}
		}
	}
	if _, err := DeriveSingleFactor(base, other, "both"); err == nil {
		t.Fatal("未授权参数不应派生")
	}
	if _, err := DeriveSingleFactor(base, other, FactorAttitude); err == nil {
		t.Fatal("两份示例方案的姿态模式相同，不应派生")
	}
	if _, err := DeriveSingleFactor(base, other, FactorArrayPointing); err == nil {
		t.Fatal("两份示例方案的帆板指向相同，不应派生")
	}
	if _, err := DeriveSingleFactor(base, other, FactorBatteryCapacity); err == nil {
		t.Fatal("两份示例方案的蓄电池容量相同，不应派生")
	}
	if _, err := DeriveSingleFactor(base, other, FactorRadiatorArea); err == nil {
		t.Fatal("两份示例方案的散热面宽度相同，不应派生")
	}
}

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

func TestRadiatorSolarAbsorptanceChangesTheTemperatureEnvelope(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other, _ := load(t, "../../configs/schemes/scheme-radiator-solar-absorptance.json")
	peer, _ := load(t, "../../configs/schemes/scheme-b.json")
	if len(base.Radiators) != 1 || len(other.Radiators) != 1 || len(peer.Radiators) != 1 {
		t.Fatal("示例应各有一块散热面")
	}
	if base.Radiators[0].SolarAbsorptance != 0.2 || peer.Radiators[0].SolarAbsorptance != 0.2 || other.Radiators[0].SolarAbsorptance != 0.6 {
		t.Fatalf("太阳吸收率 = %g %g %g", base.Radiators[0].SolarAbsorptance, peer.Radiators[0].SolarAbsorptance, other.Radiators[0].SolarAbsorptance)
	}
	if other.Radiators[0].Source != core.SourceAssumed || other.Radiators[0].IREmissivity != base.Radiators[0].IREmissivity || other.Radiators[0].WidthM != base.Radiators[0].WidthM || other.Radiators[0].HeightM != base.Radiators[0].HeightM || other.Radiators[0].NormalBody != base.Radiators[0].NormalBody {
		t.Fatal("太阳吸收率对照改了红外发射率、尺寸、法向或来源")
	}
	same := other
	same.Radiators = append([]core.Radiator(nil), other.Radiators...)
	same.Radiators[0].SolarAbsorptance = base.Radiators[0].SolarAbsorptance
	if _, err := DeriveSingleFactor(base, same, FactorRadiatorSolarAbsorptance); err == nil {
		t.Fatal("太阳吸收率没有变化时不应派生")
	}
	emissivity := other
	emissivity.Radiators = append([]core.Radiator(nil), other.Radiators...)
	emissivity.Radiators[0].IREmissivity = 0.5
	if _, err := DeriveSingleFactor(base, emissivity, FactorRadiatorSolarAbsorptance); err == nil {
		t.Fatal("红外发射率不一致时不应只改太阳吸收率")
	}
	wide := other
	wide.Radiators = append([]core.Radiator(nil), other.Radiators...)
	wide.Radiators[0].WidthM = 1
	if _, err := DeriveSingleFactor(base, wide, FactorRadiatorSolarAbsorptance); err == nil {
		t.Fatal("宽度不一致时不应只改太阳吸收率")
	}
	short := other
	short.Radiators = append([]core.Radiator(nil), other.Radiators...)
	short.Radiators[0].HeightM = 0.2
	if _, err := DeriveSingleFactor(base, short, FactorRadiatorSolarAbsorptance); err == nil {
		t.Fatal("高度不一致时不应只改太阳吸收率")
	}
	turned := other
	turned.Radiators = append([]core.Radiator(nil), other.Radiators...)
	turned.Radiators[0].NormalBody = [3]float64{0, 0, 1}
	if _, err := DeriveSingleFactor(base, turned, FactorRadiatorSolarAbsorptance); err == nil {
		t.Fatal("法向不一致时不应只改太阳吸收率")
	}
	derived, err := DeriveSingleFactor(base, other, FactorRadiatorSolarAbsorptance)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Radiators[0].SolarAbsorptance != 0.6 || derived.Radiators[0].IREmissivity != 0.85 || derived.Radiators[0].WidthM != 0.5 || derived.Radiators[0].HeightM != 0.4 {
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorRadiatorSolarAbsorptance)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != RadiatorSolarAbsorptancePath || !slices.Equal(cmp.Changed, []string{RadiatorSolarAbsorptancePath}) {
		t.Fatalf("分类 = %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	if !slices.Equal(baseResult.SampleTimes, derivedResult.SampleTimes) {
		t.Fatal("太阳吸收率单因素没有共享采样时刻")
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
	if !low.DiffPresent || !high.DiffPresent || low.Diff != 0 || math.Abs(high.Diff) < readableKelvin {
		t.Fatalf("温度包络 = 低 %g 高 %g", low.Diff, high.Diff)
	}
	if high.B <= high.A {
		t.Fatalf("提高太阳吸收率没有升高温度高值: %g -> %g", high.A, high.B)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	aux := mustCompare(t, cmp.Auxiliary, "generated_power_w")
	if generation.Diff != 0 || margin.Diff != 0 || aux.Diff != 0 || margin.Unit != "W" || generation.Marking != "simulated" {
		t.Fatalf("发电或功率裕度被太阳吸收率改动: %+v %+v %+v", generation, margin, aux)
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		row := mustEclipse(t, cmp.Eclipse, name)
		if row.Unit != "J" || row.Diff != 0 || row.Marking != "simulated" {
			t.Fatalf("%s 被太阳吸收率改动: %+v", name, row)
		}
	}
	wantUnchanged := []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j", "body_temperature_envelope_low_k", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k"}
	if !slices.Equal(cmp.UnchangedQuantities, wantUnchanged) {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
	if slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_high_k") {
		t.Fatal("有差值的温度高值被写成不变")
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: radiators[0].solar_absorptance",
		"derived_factor: radiator_solar_absorptance",
		"derived_base: scheme-a",
		"derived_other: scheme-radiator-solar-absorptance",
		"derived_source: canonical_bytes",
		"changed_inputs: radiators[0].solar_absorptance",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j body_temperature_envelope_low_k array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"仅第一块散热面的太阳吸收率发生变化",
		"只缩放该散热面的太阳直射吸收和反照吸收",
		"不进入帆板发电",
		"温度包络可以只有低值或高值出现差值",
		"差值为 0 的温度包络端也列入不变的量",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tthermal\t",
		"scales that face's direct solar absorption and its albedo absorption",
		"does not scale Earth-infrared absorption or electrical generation",
		"radiator_solar_absorptance changes only radiators[0].solar_absorptance",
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

func TestRadiatorSolarAbsorptanceLeavesEclipseJoulesUnchangedWhenEclipseExists(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-b.json")
	other, _ := load(t, "../../configs/schemes/scheme-radiator-solar-absorptance.json")
	derived, err := DeriveSingleFactor(base, other, FactorRadiatorSolarAbsorptance)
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorRadiatorSolarAbsorptance)
	if err != nil {
		t.Fatal(err)
	}
	duration := mustCompare(t, cmp.Rows, "eclipse_duration_s")
	if duration.A <= 0 || duration.Diff != 0 {
		t.Fatalf("方案 B 的地影时长 = %g，差值 %g", duration.A, duration.Diff)
	}
	loadJ := mustEclipse(t, cmp.Eclipse, "eclipse_load_energy_j")
	genJ := mustEclipse(t, cmp.Eclipse, "eclipse_generation_energy_j")
	usableJ := mustEclipse(t, cmp.Eclipse, "battery_usable_energy_j")
	marginJ := mustEclipse(t, cmp.Eclipse, "eclipse_energy_margin_j")
	if loadJ.A <= 0 || loadJ.Diff != 0 || genJ.Diff != 0 || usableJ.Diff != 0 || marginJ.Diff != 0 {
		t.Fatalf("有地影时焦耳被太阳吸收率改动: 抽取 %+v 发电 %+v 可用 %+v 余量 %+v", loadJ, genJ, usableJ, marginJ)
	}
	generation := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	margin := mustLedgerCompare(t, cmp.Ledger, "power_margin_w")
	if generation.Diff != 0 || margin.Diff != 0 {
		t.Fatalf("有地影时发电或功率裕度被太阳吸收率改动: %+v %+v", generation, margin)
	}
	low := mustCompare(t, cmp.Rows, "body_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, "body_temperature_envelope_high_k")
	if low.Diff != 0 || math.Abs(high.Diff) < readableKelvin {
		t.Fatalf("有地影时温度包络 = 低 %g 高 %g", low.Diff, high.Diff)
	}
	if !slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_low_k") || slices.Contains(cmp.UnchangedQuantities, "body_temperature_envelope_high_k") {
		t.Fatalf("不变量 = %v", cmp.UnchangedQuantities)
	}
}

func TestRadiatorSolarAbsorptanceRefusesAnUnreadableTemperatureChange(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	other := base
	other.ID = "scheme-tiny-solar-absorptance"
	other.Radiators = append([]core.Radiator(nil), base.Radiators...)
	other.Radiators[0].SolarAbsorptance = 0.201
	derived, err := DeriveSingleFactor(base, other, FactorRadiatorSolarAbsorptance)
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
	if _, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorRadiatorSolarAbsorptance); err == nil {
		t.Fatal("温度包络差不到 1 K 时不应发表太阳吸收率对照")
	}
}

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

func TestUnchangedRadiatorSolarAbsorptanceOmitsAMovingQuantity(t *testing.T) {
	rows := []Row{
		{Name: "power_margin_w", Diff: 0, DiffPresent: true},
		{Name: "body_temperature_envelope_low_k", Diff: 0, DiffPresent: true},
		{Name: "body_temperature_envelope_high_k", Diff: 6, DiffPresent: true},
		{Name: "array_temperature_envelope_low_k", Diff: 0, DiffPresent: true},
		{Name: "array_temperature_envelope_high_k", Diff: 0, DiffPresent: true},
	}
	aux := []Row{{Name: "generated_power_w", Diff: 0, DiffPresent: true}}
	book := []LedgerRow{{Name: "array_generation_w", Diff: 0, DiffPresent: true}}
	eclipse := []EclipseRow{
		{Name: "eclipse_load_energy_j", Diff: 0, DiffPresent: true},
		{Name: "eclipse_generation_energy_j", Diff: 0, DiffPresent: true},
		{Name: "battery_usable_energy_j", Diff: 0, DiffPresent: true},
		{Name: "eclipse_energy_margin_j", Diff: 0, DiffPresent: true},
	}
	got, err := unchangedRadiatorSolarAbsorptanceQuantities(rows, aux, book, eclipse)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j", "body_temperature_envelope_low_k", "array_temperature_envelope_low_k", "array_temperature_envelope_high_k"}
	if !slices.Equal(got, want) {
		t.Fatalf("不变量 = %v", got)
	}
	if slices.Contains(got, "body_temperature_envelope_high_k") {
		t.Fatal("有差值的温度高值被写成不变")
	}
}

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

func loadSchemeOnly(t *testing.T) core.Scheme {
	t.Helper()
	s, _ := load(t, "../../configs/schemes/scheme-b.json")
	return s
}

// assertWatched 核对温度包络和地影焦耳：差值为 0 才进入 unchanged_quantities。
func assertWatched(t *testing.T, cmp Comparison) {
	t.Helper()
	watched := append(ledger.TemperatureNames(),
		"eclipse_load_energy_j",
		"eclipse_generation_energy_j",
		"battery_usable_energy_j",
		"eclipse_energy_margin_j",
	)
	for _, name := range watched {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !view.found {
			t.Fatalf("缺少 %s", name)
		}
		listed := slices.Contains(cmp.UnchangedQuantities, name)
		if !view.diffPresent {
			if listed {
				t.Fatalf("%s 差值缺失，却被写成不变", name)
			}
			continue
		}
		if view.diff == 0 && !listed {
			t.Fatalf("%s 差值为 0，却没有列入不变的量", name)
		}
		if view.diff != 0 && listed {
			t.Fatalf("%s 差值 %g 被写成不变", name, view.diff)
		}
	}
}

func mustEclipse(t *testing.T, rows []EclipseRow, name string) EclipseRow {
	t.Helper()
	for _, row := range rows {
		if row.Name == name {
			return row
		}
	}
	t.Fatalf("缺少地影能量行 %s", name)
	return EclipseRow{}
}

func derivedIdentity(t *testing.T, s core.Scheme) string {
	t.Helper()
	identity, _, err := core.Identity(s)
	if err != nil {
		t.Fatal(err)
	}
	return identity
}

func mustLedger(t *testing.T, book ledger.Ledger, name string) ledger.Term {
	t.Helper()
	for _, item := range book.Terms {
		if item.Name == name {
			return item
		}
	}
	t.Fatalf("缺少账本项 %s", name)
	return ledger.Term{}
}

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

func mustLedgerTerm(t *testing.T, cmp Comparison, name string) LedgerRow {
	t.Helper()
	for _, row := range cmp.Ledger {
		if row.Name == name {
			return row
		}
	}
	t.Fatalf("缺少账本行 %s", name)
	return LedgerRow{}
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

func TestBodyRadiatorConductanceSplitsTheRadiatorNode(t *testing.T) {
	base, hash := load(t, "../../configs/schemes/scheme-a.json")
	canonical, err := core.Canonical(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(canonical), "body_radiator_conductance_w_per_k") {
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
	explicit.Assumptions.BodyRadiatorConductanceWPerK = 0
	same, _, err := core.Identity(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if same != identity {
		t.Fatal("写明的 0 与缺省字段不是同一个冻结身份")
	}
	other, _ := load(t, "../../configs/schemes/scheme-body-radiator-conductance.json")
	if other.Assumptions.BodyRadiatorConductanceWPerK != 1 || base.Assumptions.BodyRadiatorConductanceWPerK != 0 || other.Assumptions.DesignMarginFraction != 0 || other.Assumptions.LineLossFraction != 0 || other.Assumptions.EOLDegradation != 0 || other.Assumptions.IamB0 != 0 {
		t.Fatalf("导热 %g，初态 %g", other.Assumptions.BodyRadiatorConductanceWPerK, base.Assumptions.BodyRadiatorConductanceWPerK)
	}
	tooBig := other
	tooBig.Assumptions.BodyRadiatorConductanceWPerK = 21
	if _, err := DeriveSingleFactor(base, tooBig, FactorBodyRadiatorConductance); err == nil {
		t.Fatal("超过 20 W/K 的导热应被拒绝")
	}
	negative := other
	negative.Assumptions.BodyRadiatorConductanceWPerK = -0.1
	if _, err := DeriveSingleFactor(base, negative, FactorBodyRadiatorConductance); err == nil {
		t.Fatal("负的导热应被拒绝")
	}
	if _, err := DeriveSingleFactor(base, base, FactorBodyRadiatorConductance); err == nil {
		t.Fatal("导热没有变化却被接受")
	}
	derived, err := DeriveSingleFactor(base, other, FactorBodyRadiatorConductance)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.BodyRadiatorConductanceWPerK != 1 || derived.Assumptions.DesignMarginFraction != 0 || derived.Assumptions.IamB0 != 0 || derived.Assumptions.EOLDegradation != 0 || derived.Assumptions.LineLossFraction != 0 {
		t.Fatal("派生方案改了不该改的假定")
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorBodyRadiatorConductance)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != BodyRadiatorConductancePath || !slices.Equal(cmp.Changed, []string{BodyRadiatorConductancePath}) {
		t.Fatalf("分类 %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	bodyLow := mustCompare(t, cmp.Rows, ledger.NameBodyTemperatureLow)
	bodyHigh := mustCompare(t, cmp.Rows, ledger.NameBodyTemperatureHigh)
	arrayLow := mustCompare(t, cmp.Rows, ledger.NameArrayTemperatureLow)
	arrayHigh := mustCompare(t, cmp.Rows, ledger.NameArrayTemperatureHigh)
	radLow := mustCompare(t, cmp.Rows, ledger.NameRadiatorTemperatureLow)
	radHigh := mustCompare(t, cmp.Rows, ledger.NameRadiatorTemperatureHigh)
	if cell(bodyLow.APresent, bodyLow.A) != "255.729250" || cell(bodyLow.BPresent, bodyLow.B) != "270.487378" || cell(bodyLow.DiffPresent, bodyLow.Diff) != "14.758128" {
		t.Fatalf("本体低值 %s %s %s", cell(bodyLow.APresent, bodyLow.A), cell(bodyLow.BPresent, bodyLow.B), cell(bodyLow.DiffPresent, bodyLow.Diff))
	}
	if cell(bodyHigh.APresent, bodyHigh.A) != "260.176601" || cell(bodyHigh.BPresent, bodyHigh.B) != "273.683286" || cell(bodyHigh.DiffPresent, bodyHigh.Diff) != "13.506685" {
		t.Fatalf("本体高值 %s %s %s", cell(bodyHigh.APresent, bodyHigh.A), cell(bodyHigh.BPresent, bodyHigh.B), cell(bodyHigh.DiffPresent, bodyHigh.Diff))
	}
	if cell(arrayLow.DiffPresent, arrayLow.Diff) != "0.000000" || cell(arrayHigh.APresent, arrayHigh.A) != "305.188877" || cell(arrayHigh.BPresent, arrayHigh.B) != "305.188877" {
		t.Fatal("帆板节点不应随导热改变")
	}
	if radLow.APresent || !radLow.BPresent || radLow.DiffPresent || cell(radLow.BPresent, radLow.B) != "239.022987" {
		t.Fatalf("散热低值应只在导热一侧出现: %+v", radLow)
	}
	if radHigh.APresent || !radHigh.BPresent || radHigh.DiffPresent || cell(radHigh.BPresent, radHigh.B) != "245.363470" {
		t.Fatalf("散热高值应只在导热一侧出现: %+v", radHigh)
	}
	for _, name := range []string{ledger.NameRadiatorTemperatureLow, ledger.NameRadiatorTemperatureHigh, "illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 被写成不变", name)
		}
	}
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w", ledger.NameArrayTemperatureLow, ledger.NameArrayTemperatureHigh} {
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	gen := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	if cell(gen.DiffPresent, gen.Diff) != "0.000000" || cell(true, gen.A) != "43.728951" {
		t.Fatal("发电不应随导热改变")
	}
	handbook := other
	handbook.Assumptions.BodyRadiatorConductanceWPerK = 1.5
	handbookDerived, err := DeriveSingleFactor(base, handbook, FactorBodyRadiatorConductance)
	if err != nil {
		t.Fatal(err)
	}
	handbookHash, _, err := core.Identity(handbookDerived)
	if err != nil {
		t.Fatal(err)
	}
	handbookResult, err := Run(handbookDerived, handbookHash)
	if err != nil {
		t.Fatal(err)
	}
	handbookCmp, err := CompareDerived(base, handbook, handbookDerived, baseResult, handbookResult, FactorBodyRadiatorConductance)
	if err != nil {
		t.Fatal(err)
	}
	hLow := mustCompare(t, handbookCmp.Rows, ledger.NameBodyTemperatureLow)
	hHigh := mustCompare(t, handbookCmp.Rows, ledger.NameBodyTemperatureHigh)
	if math.Abs(hLow.Diff) < 1 || math.Abs(hHigh.Diff) < 1 {
		t.Fatalf("1.5 W/K 在方案 A 上没有超过 1 K: %g %g", hLow.Diff, hHigh.Diff)
	}
	if cell(hLow.BPresent, hLow.B) != "266.692574" || cell(hHigh.BPresent, hHigh.B) != "270.199019" {
		t.Fatalf("1.5 W/K 本体 %s %s", cell(hLow.BPresent, hLow.B), cell(hHigh.BPresent, hHigh.B))
	}
	text := FormatCompare(cmp)
	for _, want := range []string{"simulated", "unverified", "radiator_node", "assumed", "不是 Thermal Desktop"} {
		if !strings.Contains(text, want) {
			t.Fatalf("对照缺少 %s", want)
		}
	}
}

func TestArrayBodyConductanceCouplesTheArrayNode(t *testing.T) {
	base, hash := load(t, "../../configs/schemes/scheme-a.json")
	canonical, err := core.Canonical(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(canonical), "array_body_conductance_w_per_k") {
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
	explicit.Assumptions.ArrayBodyConductanceWPerK = 0
	same, _, err := core.Identity(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if same != identity {
		t.Fatal("写明的 0 与缺省字段不是同一个冻结身份")
	}
	other, _ := load(t, "../../configs/schemes/scheme-array-body-conductance.json")
	if other.Assumptions.ArrayBodyConductanceWPerK != 0.04 || base.Assumptions.ArrayBodyConductanceWPerK != 0 || other.Assumptions.BodyRadiatorConductanceWPerK != 0 {
		t.Fatalf("导热 %g，初态 %g，本体到散热面 %g", other.Assumptions.ArrayBodyConductanceWPerK, base.Assumptions.ArrayBodyConductanceWPerK, other.Assumptions.BodyRadiatorConductanceWPerK)
	}
	tooBig := other
	tooBig.Assumptions.ArrayBodyConductanceWPerK = 21
	if _, err := DeriveSingleFactor(base, tooBig, FactorArrayBodyConductance); err == nil {
		t.Fatal("超过 20 W/K 的导热应被拒绝")
	}
	negative := other
	negative.Assumptions.ArrayBodyConductanceWPerK = -0.1
	if _, err := DeriveSingleFactor(base, negative, FactorArrayBodyConductance); err == nil {
		t.Fatal("负的导热应被拒绝")
	}
	if _, err := DeriveSingleFactor(base, base, FactorArrayBodyConductance); err == nil {
		t.Fatal("导热没有变化却被接受")
	}
	derived, err := DeriveSingleFactor(base, other, FactorArrayBodyConductance)
	if err != nil {
		t.Fatal(err)
	}
	if derived.Assumptions.ArrayBodyConductanceWPerK != 0.04 || derived.Assumptions.BodyRadiatorConductanceWPerK != 0 {
		t.Fatal("派生方案改了不该改的假定")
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
	cmp, err := CompareDerived(base, other, derived, baseResult, derivedResult, FactorArrayBodyConductance)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != ArrayBodyConductancePath || !slices.Equal(cmp.Changed, []string{ArrayBodyConductancePath}) {
		t.Fatalf("分类 %s %s %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
	bodyLow := mustCompare(t, cmp.Rows, ledger.NameBodyTemperatureLow)
	bodyHigh := mustCompare(t, cmp.Rows, ledger.NameBodyTemperatureHigh)
	arrayLow := mustCompare(t, cmp.Rows, ledger.NameArrayTemperatureLow)
	arrayHigh := mustCompare(t, cmp.Rows, ledger.NameArrayTemperatureHigh)
	if cell(bodyLow.APresent, bodyLow.A) != "255.729250" || cell(bodyLow.BPresent, bodyLow.B) != "257.204205" || cell(bodyLow.DiffPresent, bodyLow.Diff) != "1.474955" {
		t.Fatalf("本体低值 %s %s %s", cell(bodyLow.APresent, bodyLow.A), cell(bodyLow.BPresent, bodyLow.B), cell(bodyLow.DiffPresent, bodyLow.Diff))
	}
	if cell(bodyHigh.APresent, bodyHigh.A) != "260.176601" || cell(bodyHigh.BPresent, bodyHigh.B) != "261.454796" || cell(bodyHigh.DiffPresent, bodyHigh.Diff) != "1.278196" {
		t.Fatalf("本体高值 %s %s %s", cell(bodyHigh.APresent, bodyHigh.A), cell(bodyHigh.BPresent, bodyHigh.B), cell(bodyHigh.DiffPresent, bodyHigh.Diff))
	}
	if cell(arrayLow.APresent, arrayLow.A) != "305.188877" || cell(arrayLow.BPresent, arrayLow.B) != "303.762947" || cell(arrayLow.DiffPresent, arrayLow.Diff) != "-1.425930" {
		t.Fatalf("帆板低值 %s %s %s", cell(arrayLow.APresent, arrayLow.A), cell(arrayLow.BPresent, arrayLow.B), cell(arrayLow.DiffPresent, arrayLow.Diff))
	}
	if cell(arrayHigh.APresent, arrayHigh.A) != "305.188877" || cell(arrayHigh.BPresent, arrayHigh.B) != "303.890047" || cell(arrayHigh.DiffPresent, arrayHigh.Diff) != "-1.298830" {
		t.Fatalf("帆板高值 %s %s %s", cell(arrayHigh.APresent, arrayHigh.A), cell(arrayHigh.BPresent, arrayHigh.B), cell(arrayHigh.DiffPresent, arrayHigh.Diff))
	}
	for _, name := range ledger.RadiatorTemperatureNames() {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if view.found || slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 不应出现", name)
		}
	}
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		if slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 被写成不变", name)
		}
	}
	for _, name := range []string{"array_generation_w", "generated_power_w", "power_margin_w", "eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		if !slices.Contains(cmp.UnchangedQuantities, name) {
			t.Fatalf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	gen := mustLedgerCompare(t, cmp.Ledger, "array_generation_w")
	if cell(gen.DiffPresent, gen.Diff) != "0.000000" || cell(true, gen.A) != "43.728951" || cell(true, gen.B) != "43.728951" {
		t.Fatal("发电不应随导热改变")
	}
	hinge := other
	hinge.Assumptions.ArrayBodyConductanceWPerK = 0.0063
	hingeDerived, err := DeriveSingleFactor(base, hinge, FactorArrayBodyConductance)
	if err != nil {
		t.Fatal(err)
	}
	hingeHash, _, err := core.Identity(hingeDerived)
	if err != nil {
		t.Fatal(err)
	}
	hingeResult, err := Run(hingeDerived, hingeHash)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompareDerived(base, hinge, hingeDerived, baseResult, hingeResult, FactorArrayBodyConductance); err == nil {
		t.Fatal("0.0063 W/K 不到 1 K，不应发表")
	}
	hingeCmp, err := Compare(base, baseResult, hingeDerived, hingeResult)
	if err != nil {
		t.Fatal(err)
	}
	if cell(true, mustCompare(t, hingeCmp.Rows, ledger.NameBodyTemperatureLow).Diff) != "0.246146" || cell(true, mustCompare(t, hingeCmp.Rows, ledger.NameBodyTemperatureHigh).Diff) != "0.212820" || cell(true, mustCompare(t, hingeCmp.Rows, ledger.NameArrayTemperatureLow).Diff) != "-0.234877" || cell(true, mustCompare(t, hingeCmp.Rows, ledger.NameArrayTemperatureHigh).Diff) != "-0.213788" {
		t.Fatal("三铰链 0.0063 W/K 的方案 A 差值变了")
	}
	step := other
	step.Assumptions.ArrayBodyConductanceWPerK = 0.03
	stepDerived, err := DeriveSingleFactor(base, step, FactorArrayBodyConductance)
	if err != nil {
		t.Fatal(err)
	}
	stepHash, _, err := core.Identity(stepDerived)
	if err != nil {
		t.Fatal(err)
	}
	stepResult, err := Run(stepDerived, stepHash)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompareDerived(base, step, stepDerived, baseResult, stepResult, FactorArrayBodyConductance); err == nil {
		t.Fatal("0.03 W/K 的本体高值不到 1 K，不应发表")
	}
	stepCmp, err := Compare(base, baseResult, stepDerived, stepResult)
	if err != nil {
		t.Fatal(err)
	}
	if cell(true, mustCompare(t, stepCmp.Rows, ledger.NameBodyTemperatureHigh).Diff) != "0.974267" {
		t.Fatalf("0.03 W/K 本体高值差 %s", cell(true, mustCompare(t, stepCmp.Rows, ledger.NameBodyTemperatureHigh).Diff))
	}
	strap := other
	strap.Assumptions.ArrayBodyConductanceWPerK = 0.2
	strapDerived, err := DeriveSingleFactor(base, strap, FactorArrayBodyConductance)
	if err != nil {
		t.Fatal(err)
	}
	strapHash, _, err := core.Identity(strapDerived)
	if err != nil {
		t.Fatal(err)
	}
	strapResult, err := Run(strapDerived, strapHash)
	if err != nil {
		t.Fatal(err)
	}
	strapCmp, err := CompareDerived(base, strap, strapDerived, baseResult, strapResult, FactorArrayBodyConductance)
	if err != nil {
		t.Fatal(err)
	}
	if cell(true, mustCompare(t, strapCmp.Rows, ledger.NameBodyTemperatureLow).B) != "261.554995" || cell(true, mustCompare(t, strapCmp.Rows, ledger.NameBodyTemperatureHigh).B) != "265.264561" || cell(true, mustCompare(t, strapCmp.Rows, ledger.NameArrayTemperatureLow).B) != "299.282665" || cell(true, mustCompare(t, strapCmp.Rows, ledger.NameArrayTemperatureHigh).B) != "299.796613" {
		t.Fatal("0.2 W/K 的方案 A 温度变了")
	}
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	baseB, err := Run(schemeB, hashB)
	if err != nil {
		t.Fatal(err)
	}
	coupledB := schemeB
	coupledB.Assumptions.ArrayBodyConductanceWPerK = 0.04
	if _, err := CompareDerived(schemeB, coupledB, coupledB, baseB, mustRun(t, coupledB), FactorArrayBodyConductance); err == nil {
		t.Fatal("方案 B 的 0.04 W/K 不应作为单因素发表")
	}
	bCmp, err := Compare(schemeB, baseB, coupledB, mustRun(t, coupledB))
	if err != nil {
		t.Fatal(err)
	}
	bArrayLow := mustCompare(t, bCmp.Rows, ledger.NameArrayTemperatureLow)
	if bArrayLow.APresent || !bArrayLow.BPresent || bArrayLow.DiffPresent || cell(bArrayLow.BPresent, bArrayLow.B) != "126.709654" || slices.Contains(bCmp.UnchangedQuantities, ledger.NameArrayTemperatureLow) {
		t.Fatalf("方案 B 帆板低值应只在耦合一侧出现: %+v", bArrayLow)
	}
	if cell(true, mustCompare(t, bCmp.Rows, ledger.NameBodyTemperatureLow).B) != "201.255035" || cell(true, mustCompare(t, bCmp.Rows, ledger.NameBodyTemperatureHigh).B) != "274.185740" || cell(true, mustCompare(t, bCmp.Rows, ledger.NameArrayTemperatureHigh).B) != "241.973298" {
		t.Fatal("方案 B 的 0.04 W/K 温度变了")
	}
	if cell(true, mustLedgerCompare(t, bCmp.Ledger, "array_generation_w").B) != "10.774676" {
		t.Fatal("方案 B 发电不应随导热改变")
	}
	both := base
	both.Assumptions.ArrayBodyConductanceWPerK = 0.04
	both.Assumptions.BodyRadiatorConductanceWPerK = 1
	bothResult := mustRun(t, both)
	if cell(true, mustRow(t, bothResult.Values, ledger.NameBodyTemperatureLow)) != "271.703093" || cell(true, mustRow(t, bothResult.Values, ledger.NameBodyTemperatureHigh)) != "274.746738" || cell(true, mustRow(t, bothResult.Values, ledger.NameArrayTemperatureLow)) != "304.195855" || cell(true, mustRow(t, bothResult.Values, ledger.NameArrayTemperatureHigh)) != "304.286505" || cell(true, mustRow(t, bothResult.Values, ledger.NameRadiatorTemperatureLow)) != "239.817996" || cell(true, mustRow(t, bothResult.Values, ledger.NameRadiatorTemperatureHigh)) != "246.045721" {
		t.Fatal("三节点温度变了")
	}
	coeff := base
	for i := range coeff.SolarArrays {
		coeff.SolarArrays[i].EfficiencyTemperatureCoeffPerK = -0.005
	}
	coeffOnly := mustRun(t, coeff)
	if cell(true, mustRow(t, coeffOnly.Auxiliary, "generated_power_w")) != "42.594431" {
		t.Fatal("导热为 0 时效率温度系数仍应读孤立帆板温度")
	}
	coeff.Assumptions.ArrayBodyConductanceWPerK = 0.04
	coeffCoupled := mustRun(t, coeff)
	if cell(true, mustRow(t, coeffCoupled.Auxiliary, "generated_power_w")) != "42.893038" || cell(true, mustRow(t, coeffCoupled.Values, ledger.NameArrayTemperatureLow)) != "303.762947" || cell(true, mustRow(t, coeffCoupled.Values, ledger.NameArrayTemperatureHigh)) != "303.890047" {
		t.Fatal("导热为正时效率温度系数应读耦合后的帆板温度，且不写回残差")
	}
	text := FormatCompare(cmp)
	for _, want := range []string{"simulated", "unverified", "Q = G (T_array - T_body)", "0.04", "0.0063", "偏陡", "不是 Thermal Desktop", "不是 DET", "不是可靠的冷况预测"} {
		if !strings.Contains(text, want) {
			t.Fatalf("对照缺少 %s", want)
		}
	}
}

func mustRun(t *testing.T, scheme core.Scheme) Result {
	t.Helper()
	id, _, err := core.Identity(scheme)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Run(scheme, id)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func load(t *testing.T, path string) (core.Scheme, string) {
	t.Helper()
	s, hash, err := schemejson.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return s, hash
}

func mustRow(t *testing.T, rows []Marked, name string) float64 {
	t.Helper()
	for _, row := range rows {
		if row.Name == name && row.Present {
			return row.Value
		}
	}
	t.Fatalf("缺少 %s", name)
	return 0
}

func mustLedgerCompare(t *testing.T, rows []LedgerRow, name string) LedgerRow {
	t.Helper()
	for _, row := range rows {
		if row.Name == name {
			return row
		}
	}
	t.Fatalf("缺少账本行 %s", name)
	return LedgerRow{}
}

func mustCompare(t *testing.T, rows []Row, name string) Row {
	t.Helper()
	for _, row := range rows {
		if row.Name == name {
			return row
		}
	}
	t.Fatalf("缺少 %s", name)
	return Row{}
}
