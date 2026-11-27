package ledger

import (
	"math"
	"testing"
)

func TestComposeSumsPortsOnce(t *testing.T) {
	got, err := Compose(Inputs{
		SunlitFraction:              0.75,
		EclipseDurationS:            1500,
		ArrayGenerationW:            10,
		BusLoadW:                    4,
		BodyTemperatureLowK:         250,
		BodyTemperatureHighK:        300,
		BodyTemperatureLowPresent:   true,
		BodyTemperatureHighPresent:  true,
		ArrayTemperatureLowK:        280,
		ArrayTemperatureHighK:       290,
		ArrayTemperatureLowPresent:  true,
		ArrayTemperatureHighPresent: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	var ports float64
	var total float64
	var wattLines int
	for _, item := range got.Terms {
		if item.Marking != "simulated" {
			t.Fatalf("%s 标记 = %s", item.Name, item.Marking)
		}
		if item.Unit == "W" {
			wattLines++
		}
		switch item.Role {
		case RolePowerPort:
			ports += item.Value
		case RoleSystemTotal:
			total = item.Value
		case RoleContext, RoleThermal:
			if item.Unit == "W" {
				t.Fatalf("%s 被记成了瓦特", item.Name)
			}
		default:
			t.Fatalf("角色 %s", item.Role)
		}
	}
	if math.Abs(ports-6) > 1e-12 || math.Abs(total-6) > 1e-12 || math.Abs(got.PowerTotalW-6) > 1e-12 {
		t.Fatalf("端口 %g，合计 %g", ports, total)
	}
	if wattLines != 3 {
		t.Fatalf("瓦特行 = %d，应只有发电、负载和合计", wattLines)
	}
	if math.Abs((ports+total)-total) < 1e-12 {
		t.Fatal("把合计再加进端口之后仍等于合计，看不出重复计算")
	}
	load := must(t, got, "bus_load_w")
	if load.Sign != SignNegativeDraw || load.Value != -4 {
		t.Fatalf("负载端口 = %+v", load)
	}
	gen := must(t, got, "array_generation_w")
	if gen.Sign != SignPositiveSupply || gen.Value != 10 {
		t.Fatalf("发电端口 = %+v", gen)
	}
}

func TestMissingTemperatureStaysOutOfThePowerTotal(t *testing.T) {
	got, err := Compose(Inputs{
		SunlitFraction:   1,
		EclipseDurationS: 0,
		ArrayGenerationW: 5,
		BusLoadW:         5,
	})
	if err != nil {
		t.Fatal(err)
	}
	low := must(t, got, NameBodyTemperatureLow)
	if low.Present || low.Unit != "K" || low.Sign != SignNotInPowerTotal || low.Owner != OwnerBodyNode {
		t.Fatalf("缺本体温度 = %+v", low)
	}
	arrayLow := must(t, got, NameArrayTemperatureLow)
	if arrayLow.Present || arrayLow.Owner != OwnerArrayNode {
		t.Fatalf("缺帆板温度 = %+v", arrayLow)
	}
	if math.Abs(got.PowerTotalW) > 1e-12 {
		t.Fatalf("合计 = %g", got.PowerTotalW)
	}
}

func TestNonFiniteInputPublishesNoLedger(t *testing.T) {
	_, err := Compose(Inputs{SunlitFraction: math.NaN(), ArrayGenerationW: 1, BusLoadW: 1})
	if err == nil {
		t.Fatal("非有限输入不应返回账本")
	}
}

func TestJouleTermIsRejectedFromTheWattLedger(t *testing.T) {
	got, err := Compose(Inputs{SunlitFraction: 1, EclipseDurationS: 10, ArrayGenerationW: 2, BusLoadW: 1})
	if err != nil {
		t.Fatal(err)
	}
	got.Terms = append(got.Terms, Term{
		Name:    "eclipse_load_energy_j",
		Unit:    "J",
		Role:    RolePowerPort,
		Sign:    SignNegativeDraw,
		Owner:   "assumptions.bus_load_w",
		Marking: "simulated",
		Value:   20,
		Present: true,
	})
	if err := got.Audit(); err == nil {
		t.Fatal("焦耳项不应进入功率账本")
	}
}

func TestExtraWattPortFailsAudit(t *testing.T) {
	got, err := Compose(Inputs{SunlitFraction: 1, ArrayGenerationW: 2, BusLoadW: 1})
	if err != nil {
		t.Fatal(err)
	}
	got.Terms = append(got.Terms, Term{
		Name:    "array_generation_again_w",
		Unit:    "W",
		Role:    RolePowerPort,
		Sign:    SignPositiveSupply,
		Owner:   "solar_arrays",
		Marking: "simulated",
		Value:   2,
		Present: true,
	})
	if err := got.Audit(); err == nil {
		t.Fatal("同一发电再记一行时审计应失败")
	}
}

func must(t *testing.T, got Ledger, name string) Term {
	t.Helper()
	for _, item := range got.Terms {
		if item.Name == name {
			return item
		}
	}
	t.Fatalf("缺少 %s", name)
	return Term{}
}
