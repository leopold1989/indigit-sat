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
