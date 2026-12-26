package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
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
