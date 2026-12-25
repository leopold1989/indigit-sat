package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/kernel"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// markedReferenceIllumination 只在测试里出现。它的日照分数与圆柱本影不同。
// 角色是 reference，发表路径必须拒绝它。
type markedReferenceIllumination struct{}

func (markedReferenceIllumination) ID() string   { return "reference.conical_umbra" }
func (markedReferenceIllumination) Role() string { return kernel.RoleReference }
func (markedReferenceIllumination) Evaluate(environment.Inputs) (environment.Estimate, error) {
	return environment.Estimate{SunlitFraction: 0, EclipseFraction: 1, PeriodS: 1}, nil
}

type markedReferenceKernel struct {
	id string
}

func (k markedReferenceKernel) ID() string { return k.id }
func (markedReferenceKernel) Role() string { return kernel.RoleReference }

type wrongIDAuthoritative struct{}

func (wrongIDAuthoritative) ID() string   { return "other.kernel" }
func (wrongIDAuthoritative) Role() string { return kernel.RoleAuthoritative }

func TestReferenceKernelCannotOverwritePublishedSchemeA(t *testing.T) {
	light, heat, book, err := authoritativeKernels()
	if err != nil {
		t.Fatal(err)
	}
	if light.ID() != kernel.IlluminationID || heat.ID() != kernel.ThermalEnvelopeID || book.ID() != kernel.PowerLedgerID {
		t.Fatalf("发表内核 %s %s %s", light.ID(), heat.ID(), book.ID())
	}
	if light.Role() != kernel.RoleAuthoritative || heat.Role() != kernel.RoleAuthoritative || book.Role() != kernel.RoleAuthoritative {
		t.Fatal("发表内核的角色必须是 authoritative")
	}
	replacement := markedReferenceIllumination{}
	if err := kernel.RequireAuthoritative(replacement, kernel.IlluminationID); err == nil || !strings.Contains(err.Error(), "reference") {
		t.Fatalf("参考光照应被拒绝，得到 %v", err)
	}
	alt, err := replacement.Evaluate(environment.Inputs{})
	if err != nil {
		t.Fatal(err)
	}
	if alt.SunlitFraction != 0 {
		t.Fatal("参考桩的日照分数应为 0，用来证明它与发表值不同")
	}
	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	result, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	if result.FrozenIdentity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("冻结身份 = %s", result.FrozenIdentity)
	}
	if result.ScientificStatus != "unverified" || result.OutputMarking != "simulated" {
		t.Fatalf("状态 %s %s", result.ScientificStatus, result.OutputMarking)
	}
	if cell(true, mustRow(t, result.Values, "illumination_sunlit_fraction")) != "1.000000" {
		t.Fatal("方案 A 的发表日照分数被改写")
	}
	if cell(true, mustRow(t, result.Values, "eclipse_duration_s")) != "0.000000" {
		t.Fatal("方案 A 的发表地影时长被改写")
	}
	if cell(true, mustRow(t, result.Values, "power_margin_w")) != "13.728951" {
		t.Fatal("方案 A 的发表功率裕度被改写")
	}
	if cell(true, mustRow(t, result.Auxiliary, "generated_power_w")) != "43.728951" {
		t.Fatal("方案 A 的发表发电被改写")
	}
	if cell(true, mustRow(t, result.Values, ledger.NameBodyTemperatureLow)) != "255.729250" || cell(true, mustRow(t, result.Values, ledger.NameBodyTemperatureHigh)) != "260.176601" {
		t.Fatal("方案 A 的本体温度包络被改写")
	}
	if cell(true, mustRow(t, result.Values, ledger.NameArrayTemperatureLow)) != "305.188877" || cell(true, mustRow(t, result.Values, ledger.NameArrayTemperatureHigh)) != "305.188877" {
		t.Fatal("方案 A 的帆板温度包络被改写")
	}
	if err := result.Ledger.Audit(); err != nil {
		t.Fatal(err)
	}
}

func TestAuthoritativeGateRejectsNilWrongIDAndReference(t *testing.T) {
	var missing kernel.Identity
	if err := kernel.RequireAuthoritative(missing, kernel.IlluminationID); err == nil {
		t.Fatal("空光照内核不得发表")
	}
	if err := kernel.RequireAuthoritative(missing, kernel.ThermalEnvelopeID); err == nil {
		t.Fatal("空热包络内核不得发表")
	}
	if err := kernel.RequireAuthoritative(missing, kernel.PowerLedgerID); err == nil {
		t.Fatal("空功率账本不得发表")
	}
	if err := kernel.RequireAuthoritative(wrongIDAuthoritative{}, kernel.IlluminationID); err == nil {
		t.Fatal("错误标识即使自称 authoritative 也不得发表")
	}
	if err := kernel.RequireAuthoritative(wrongIDAuthoritative{}, kernel.ThermalEnvelopeID); err == nil {
		t.Fatal("错误热包络标识不得发表")
	}
	if err := kernel.RequireAuthoritative(wrongIDAuthoritative{}, kernel.PowerLedgerID); err == nil {
		t.Fatal("错误账本标识不得发表")
	}
	if err := kernel.RequireAuthoritative(markedReferenceIllumination{}, kernel.IlluminationID); err == nil || !strings.Contains(err.Error(), "reference") {
		t.Fatal("参考光照不得发表")
	}
	if err := kernel.RequireAuthoritative(markedReferenceKernel{id: "reference.thermal"}, kernel.ThermalEnvelopeID); err == nil || !strings.Contains(err.Error(), "reference") {
		t.Fatal("参考热包络不得发表")
	}
	if err := kernel.RequireAuthoritative(markedReferenceKernel{id: "reference.ledger"}, kernel.PowerLedgerID); err == nil || !strings.Contains(err.Error(), "reference") {
		t.Fatal("参考账本不得发表")
	}
}

func TestPublishedSchemeBIdentityAndKernelOutputsStayLocked(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-b.json")
	result, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	if result.FrozenIdentity != "fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("方案 B 冻结身份 = %s", result.FrozenIdentity)
	}
	if result.ScientificStatus != "unverified" || result.OutputMarking != "simulated" {
		t.Fatalf("状态 %s %s", result.ScientificStatus, result.OutputMarking)
	}
	if cell(true, mustRow(t, result.Values, "eclipse_duration_s")) != "2062.580341" {
		t.Fatal("方案 B 的发表地影时长被改写")
	}
	if cell(true, mustRow(t, result.Auxiliary, "generated_power_w")) != "10.774676" {
		t.Fatal("方案 B 的发表发电被改写")
	}
	if cell(true, mustRow(t, result.Values, "power_margin_w")) != "-19.225324" {
		t.Fatal("方案 B 的发表功率裕度被改写")
	}
	if cell(true, mustRow(t, result.Values, ledger.NameBodyTemperatureLow)) != "205.973620" || cell(true, mustRow(t, result.Values, ledger.NameBodyTemperatureHigh)) != "275.017099" {
		t.Fatal("方案 B 的本体温度包络被改写")
	}
	if cell(true, mustRow(t, result.Values, ledger.NameArrayTemperatureHigh)) != "239.983356" {
		t.Fatal("方案 B 的帆板温度高值被改写")
	}
}

func TestFactorAndCasePathsPublishTheSameKernelOutputsAsRun(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	runA, err := Run(schemeA, hashA)
	if err != nil {
		t.Fatal(err)
	}
	runB, err := Run(schemeB, hashB)
	if err != nil {
		t.Fatal(err)
	}

	derived, err := DeriveSingleFactor(schemeA, schemeB, FactorAltitude)
	if err != nil {
		t.Fatal(err)
	}
	derivedHash, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedRun, err := Run(derived, derivedHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareDerived(schemeA, schemeB, derived, runA, derivedRun, FactorAltitude)
	if err != nil {
		t.Fatal(err)
	}
	assertSameKernelOutputs(t, runA, cmp.A, "因素对照的初态")
	assertSameKernelOutputs(t, derivedRun, cmp.B, "因素对照的派生方案")
	if cmp.A.FrozenIdentity != runA.FrozenIdentity {
		t.Fatal("因素路径改写了方案 A 的冻结身份")
	}

	hot, err := CompareAnalysisCase(schemeA, hashA, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	assertSameKernelOutputs(t, runA, hot.A, "最热工况的初态")
	derivedHot, _, err := ApplyAnalysisCase(schemeA, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	hotHash, err := CanonicalSource(derivedHot)
	if err != nil {
		t.Fatal(err)
	}
	hotRun, err := Run(derivedHot, hotHash)
	if err != nil {
		t.Fatal(err)
	}
	assertSameKernelOutputs(t, hotRun, hot.B, "最热工况的套用结果")

	off, err := CompareAnalysisCase(schemeB, hashB, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	assertSameKernelOutputs(t, runB, off.A, "整轨断电的初态")
	if cell(true, mustRow(t, off.A.Values, "eclipse_duration_s")) != "2062.580341" {
		t.Fatal("工况路径改写了方案 B 的发表地影时长")
	}
}

func TestConductanceNetworkRunUsesTheThermalPort(t *testing.T) {
	_, heat, _, err := authoritativeKernels()
	if err != nil {
		t.Fatal(err)
	}
	if heat.ID() != kernel.ThermalEnvelopeID || heat.Role() != kernel.RoleAuthoritative {
		t.Fatalf("热包络 %s %s", heat.ID(), heat.Role())
	}
	networkScheme, networkHash := load(t, "../../configs/schemes/scheme-conductance-network.json")
	network, err := Run(networkScheme, networkHash)
	if err != nil {
		t.Fatal(err)
	}
	if cell(true, mustRow(t, network.Values, ledger.NameBodyTemperatureLow)) != "273.031096" {
		t.Fatal("网络方案的本体温度低值被改写")
	}
	if cell(true, mustRow(t, network.Values, ledger.NameArrayTemperatureHigh)) != "302.679933" {
		t.Fatal("网络方案的帆板温度高值被改写")
	}
	if cell(true, mustRow(t, network.Auxiliary, "generated_power_w")) != "43.728951" {
		t.Fatal("网络方案的发表发电被改写")
	}
}

func assertSameKernelOutputs(t *testing.T, want, got Result, label string) {
	t.Helper()
	for _, name := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "power_margin_w", ledger.NameBodyTemperatureLow, ledger.NameBodyTemperatureHigh, ledger.NameArrayTemperatureLow, ledger.NameArrayTemperatureHigh} {
		wantValue, wantOK := markedValue(want.Values, name)
		gotValue, gotOK := markedValue(got.Values, name)
		if wantOK != gotOK || (wantOK && wantValue != gotValue) {
			t.Fatalf("%s 的 %s 与 Run 不一致", label, name)
		}
	}
	if mustRow(t, want.Auxiliary, "generated_power_w") != mustRow(t, got.Auxiliary, "generated_power_w") {
		t.Fatalf("%s 的发电与 Run 不一致", label)
	}
	if want.Ledger.PowerTotalW != got.Ledger.PowerTotalW {
		t.Fatalf("%s 的功率裕度与 Run 不一致", label)
	}
}

func markedValue(rows []Marked, name string) (float64, bool) {
	for _, row := range rows {
		if row.Name == name {
			return row.Value, row.Present
		}
	}
	return 0, false
}
