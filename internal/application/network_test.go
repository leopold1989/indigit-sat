package application

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestConductanceNetworkStaysOffTheDefaultPath(t *testing.T) {
	base, hash := load(t, "../../configs/schemes/scheme-a.json")
	canonical, err := core.Canonical(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(canonical), "conductance_network") {
		t.Fatal("缺省网络进入了冻结身份")
	}
	identity, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("方案 A 冻结身份变了: %s", identity)
	}
	zero := base
	zero.Assumptions.ConductanceNetwork = &core.ConductanceNetwork{
		Note: "全零",
		Couplings: []core.ConductanceCoupling{
			{From: "radiator", To: "array", ConductanceWPerK: 0},
			{From: "body", To: "array", ConductanceWPerK: 0},
		},
	}
	raw, err := core.Canonical(zero)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "conductance_network") {
		t.Fatal("全零网络进入了冻结身份")
	}
	reloaded := core.Scheme{}
	if err := json.Unmarshal(raw, &reloaded); err != nil {
		t.Fatal(err)
	}
	same, _, err := core.Identity(reloaded)
	if err != nil {
		t.Fatal(err)
	}
	if same != identity {
		t.Fatal("全零网络与缺省不是同一个冻结身份")
	}
	plain, err := Run(base, hash)
	if err != nil {
		t.Fatal(err)
	}
	if formatSix(termValue(t, plain, "array_generation_w")) != "43.728951" {
		t.Fatal("发电被改了")
	}
}

func TestPublishedConductanceNetworkSolvesOnlyAuthorizedNodes(t *testing.T) {
	pathsScheme, pathsHash := load(t, "../../configs/schemes/scheme-conductance-paths.json")
	networkScheme, networkHash := load(t, "../../configs/schemes/scheme-conductance-network.json")
	if pathsScheme.Assumptions.ConductanceNetwork != nil {
		t.Fatal("两条单项导热不该带网络")
	}
	if networkScheme.Assumptions.ArrayBodyConductanceWPerK != 0.04 || networkScheme.Assumptions.BodyRadiatorConductanceWPerK != 1 {
		t.Fatal("网络方案改了两条单项导热")
	}
	if len(networkScheme.Assumptions.ConductanceNetwork.Couplings) != 1 {
		t.Fatal("发表的网络应该只有一条新导体")
	}
	edge := networkScheme.Assumptions.ConductanceNetwork.Couplings[0]
	if edge.From != "array" || edge.To != "radiator" || edge.ConductanceWPerK != 0.04 {
		t.Fatalf("导体 = %+v", edge)
	}
	paths, err := Run(pathsScheme, pathsHash)
	if err != nil {
		t.Fatal(err)
	}
	network, err := Run(networkScheme, networkHash)
	if err != nil {
		t.Fatal(err)
	}
	assertPresent(t, paths, ledger.NameBodyTemperatureLow, 271.703093)
	assertPresent(t, paths, ledger.NameBodyTemperatureHigh, 274.746738)
	assertPresent(t, paths, ledger.NameArrayTemperatureLow, 304.195855)
	assertPresent(t, paths, ledger.NameArrayTemperatureHigh, 304.286505)
	assertPresent(t, paths, ledger.NameRadiatorTemperatureLow, 239.817996)
	assertPresent(t, paths, ledger.NameRadiatorTemperatureHigh, 246.045721)
	assertPresent(t, network, ledger.NameBodyTemperatureLow, 273.031096)
	assertPresent(t, network, ledger.NameBodyTemperatureHigh, 275.886106)
	assertPresent(t, network, ledger.NameArrayTemperatureLow, 302.427273)
	assertPresent(t, network, ledger.NameArrayTemperatureHigh, 302.679933)
	assertPresent(t, network, ledger.NameRadiatorTemperatureLow, 242.243634)
	assertPresent(t, network, ledger.NameRadiatorTemperatureHigh, 248.139790)
	if termValue(t, paths, "array_generation_w") != termValue(t, network, "array_generation_w") || formatSix(termValue(t, network, "array_generation_w")) != "43.728951" {
		t.Fatalf("发电进入了网络: %v %v", termValue(t, paths, "array_generation_w"), termValue(t, network, "array_generation_w"))
	}
	if termValue(t, paths, "power_margin_w") != termValue(t, network, "power_margin_w") {
		t.Fatal("功率裕度随网络改变")
	}
	for _, name := range []string{"eclipse_load_energy_j", "eclipse_generation_energy_j", "battery_usable_energy_j", "eclipse_energy_margin_j"} {
		if eclipseValue(t, paths, name) != eclipseValue(t, network, name) {
			t.Fatalf("%s 随网络改变", name)
		}
	}
	cmp, err := Compare(pathsScheme, paths, networkScheme, network)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassScheme || cmp.SingleFactor != "" {
		t.Fatalf("网络对照被写成了因素: %s %s", cmp.Class, cmp.SingleFactor)
	}
	joined := strings.Join(cmp.Changed, " ")
	if strings.Contains(joined, "array_body_conductance") || strings.Contains(joined, "body_radiator_conductance") || !strings.Contains(joined, "assumptions.conductance_network.couplings[0].conductance_w_per_k") {
		t.Fatalf("changed = %v", cmp.Changed)
	}
	text := FormatCompare(cmp)
	for _, phrase := range []string{"simulated", "unverified", "不是第三十一个授权因素", "不是 Thermal Desktop", "已发表的线性导热网络"} {
		if !strings.Contains(text, phrase) {
			t.Fatalf("对照缺少 %s", phrase)
		}
	}
	if strings.Contains(text, "single_factor: assumptions.conductance_network") || strings.Contains(text, "unchanged_quantities:") {
		t.Fatal("网络被写成了单因素，或把差值为 0 的量改写成不变")
	}

	unknown := networkScheme
	unknown.Assumptions.ConductanceNetwork = &core.ConductanceNetwork{
		Note:      "非法节点",
		Couplings: []core.ConductanceCoupling{{From: "array", To: "battery", ConductanceWPerK: 0.04}},
	}
	if err := core.Validate(unknown); err == nil {
		t.Fatal("未授权节点应被拒绝")
	}
	loop := networkScheme
	loop.Assumptions.ConductanceNetwork = &core.ConductanceNetwork{
		Note:      "自环",
		Couplings: []core.ConductanceCoupling{{From: "body", To: "body", ConductanceWPerK: 0.04}},
	}
	if err := core.Validate(loop); err == nil {
		t.Fatal("自环应被拒绝")
	}
	dup := networkScheme
	dup.Assumptions.ConductanceNetwork = &core.ConductanceNetwork{
		Note: "重复",
		Couplings: []core.ConductanceCoupling{
			{From: "array", To: "body", ConductanceWPerK: 0.01},
		},
	}
	if err := core.Validate(dup); err == nil {
		t.Fatal("与单项字段重复的边应被拒绝")
	}
	noRad := networkScheme
	noRad.Radiators = nil
	noRad.Assumptions.BodyRadiatorConductanceWPerK = 0
	noRad.Assumptions.ArrayBodyConductanceWPerK = 0
	if err := core.Validate(noRad); err == nil {
		t.Fatal("没有散热面时不能发表到散热面的导热")
	}
}

func TestNetworkEfficiencyReadsTheNetworkArrayTemperature(t *testing.T) {
	networkScheme, networkHash := load(t, "../../configs/schemes/scheme-conductance-network.json")
	plain, err := Run(networkScheme, networkHash)
	if err != nil {
		t.Fatal(err)
	}
	coupled := networkScheme
	for i := range coupled.SolarArrays {
		coupled.SolarArrays[i].EfficiencyTemperatureCoeffPerK = -0.005
	}
	if err := core.Validate(coupled); err != nil {
		t.Fatal(err)
	}
	run, err := Run(coupled, networkHash)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		ledger.NameArrayTemperatureLow,
		ledger.NameArrayTemperatureHigh,
		ledger.NameBodyTemperatureLow,
		ledger.NameRadiatorTemperatureLow,
	} {
		if formatSix(valueOf(t, plain, name)) != formatSix(valueOf(t, run, name)) {
			t.Fatalf("%s 被效率系数写回了残差", name)
		}
	}
	if formatSix(termValue(t, run, "array_generation_w")) == "43.728951" {
		t.Fatal("网络温度没有进入效率修正")
	}
}

func TestArrayRadiatorConductanceSplitsTheRadiatorNode(t *testing.T) {
	base, hash := load(t, "../../configs/schemes/scheme-a.json")
	base.Assumptions.ConductanceNetwork = &core.ConductanceNetwork{
		Note: "只有帆板到散热面",
		Couplings: []core.ConductanceCoupling{
			{From: "array", To: "radiator", ConductanceWPerK: 0.04},
		},
	}
	if err := core.Validate(base); err != nil {
		t.Fatal(err)
	}
	run, err := Run(base, hash)
	if err != nil {
		t.Fatal(err)
	}
	if !run.ValuesHaveRadiator() {
		t.Fatal("正的帆板到散热面导热没有拆出散热节点")
	}
	if formatSix(valueOf(t, run, ledger.NameArrayTemperatureLow)) == "305.188877" {
		t.Fatal("帆板温度仍是孤立求解")
	}
	if formatSix(valueOf(t, run, ledger.NameBodyTemperatureLow)) == "255.729250" {
		t.Fatal("散热面离开本体之后，本体温度仍是含散热面的孤立求解")
	}
}

func TestNetworkRestatementMatchesTheSinglePathSolve(t *testing.T) {
	scalar, scalarHash := load(t, "../../configs/schemes/scheme-array-body-conductance.json")
	scalarRun, err := Run(scalar, scalarHash)
	if err != nil {
		t.Fatal(err)
	}
	viaNetwork := scalar
	viaNetwork.Assumptions.ArrayBodyConductanceWPerK = 0
	viaNetwork.Assumptions.ConductanceNetwork = &core.ConductanceNetwork{
		Note: "用网络重写已经发表的帆板到本体导热",
		Couplings: []core.ConductanceCoupling{
			{From: "body", To: "array", ConductanceWPerK: 0.04},
		},
	}
	if err := core.Validate(viaNetwork); err != nil {
		t.Fatal(err)
	}
	networkRun, err := Run(viaNetwork, scalarHash)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		ledger.NameBodyTemperatureLow,
		ledger.NameBodyTemperatureHigh,
		ledger.NameArrayTemperatureLow,
		ledger.NameArrayTemperatureHigh,
	} {
		if valueOf(t, scalarRun, name) != valueOf(t, networkRun, name) {
			t.Fatalf("%s 网络重写与单项导热不一致: %v %v", name, valueOf(t, scalarRun, name), valueOf(t, networkRun, name))
		}
	}
	if networkRun.ValuesHaveRadiator() {
		t.Fatal("只有帆板到本体时不该拆出散热节点")
	}
}

func (r Result) ValuesHaveRadiator() bool {
	for _, row := range r.Values {
		if row.Name == ledger.NameRadiatorTemperatureLow {
			return true
		}
	}
	return false
}

func assertPresent(t *testing.T, result Result, name string, want float64) {
	t.Helper()
	got := valueOf(t, result, name)
	if formatSix(got) != formatSix(want) {
		t.Fatalf("%s = %.6f，想要 %.6f", name, got, want)
	}
}

func formatSix(v float64) string {
	return fmt.Sprintf("%.6f", v)
}

func valueOf(t *testing.T, result Result, name string) float64 {
	t.Helper()
	for _, row := range result.Values {
		if row.Name == name && row.Present {
			return row.Value
		}
	}
	t.Fatalf("缺少 %s", name)
	return 0
}

func termValue(t *testing.T, result Result, name string) float64 {
	t.Helper()
	for _, term := range result.Ledger.Terms {
		if term.Name == name && term.Present {
			return term.Value
		}
	}
	t.Fatalf("账本缺少 %s", name)
	return 0
}

func eclipseValue(t *testing.T, result Result, name string) float64 {
	t.Helper()
	value, ok := result.Eclipse.Value(name)
	if !ok {
		t.Fatalf("地影账缺少 %s", name)
	}
	return value
}
