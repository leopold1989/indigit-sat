package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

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
