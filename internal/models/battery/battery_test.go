package battery

import (
	"math"
	"strings"
	"testing"
)

func TestMarginCoversOrMissesTheEclipse(t *testing.T) {
	// 30 W × 2000 s = 60000 J。可用 0.8 × 108000 J = 86400 J，余量为正。
	// 发电保持 0 J，对应地影样本 0 W。这不是测量。
	carries, err := Evaluate(30, 2000, 0, 108000, 0.8, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := carries.Audit(); err != nil {
		t.Fatal(err)
	}
	load, _ := carries.Value("eclipse_load_energy_j")
	gen, _ := carries.Value("eclipse_generation_energy_j")
	usable, _ := carries.Value("battery_usable_energy_j")
	margin, _ := carries.Value("eclipse_energy_margin_j")
	if load != 60000 || gen != 0 || usable != 86400 || math.Abs(margin-26400) > 1e-9 {
		t.Fatalf("收支 = %g %g %g %g", load, gen, usable, margin)
	}
	if carries.Verdict != VerdictCarries {
		t.Fatalf("结论 = %s", carries.Verdict)
	}
	for _, item := range carries.Terms {
		if item.Unit != "J" || item.Role != RoleEclipseJoule || item.Sign != SignNotInPowerTotal || item.Marking != "simulated" || item.Name == "power_margin_w" {
			t.Fatalf("项不符合账本旁的焦耳合同: %+v", item)
		}
	}

	deficit, err := Evaluate(30, 2000, 0, 54000, 0.8, 1)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := deficit.Value("eclipse_energy_margin_j")
	if deficit.Verdict != VerdictDeficit || got >= 0 {
		t.Fatalf("亏缺 = %s %g", deficit.Verdict, got)
	}
}

func TestZeroEclipseIsCarriedWithoutTurningWattsIntoOrbitJoules(t *testing.T) {
	got, err := Evaluate(30, 0, 0, 54000, 0.8, 1)
	if err != nil {
		t.Fatal(err)
	}
	load, _ := got.Value("eclipse_load_energy_j")
	margin, _ := got.Value("eclipse_energy_margin_j")
	if load != 0 || margin != 43200 || got.Verdict != VerdictCarries {
		t.Fatalf("无地影时抽取 %g，余量 %g，结论 %s", load, margin, got.Verdict)
	}
	// 整轨焦耳会是 30 W 乘周期。这里的余量只等于可用能量，不是那个数。
	if margin == 30*5400 {
		t.Fatal("无地影的余量不应等于把负载乘上一个轨道周期")
	}
}

func TestRejectsEfficiencyStandIns(t *testing.T) {
	if _, err := Evaluate(30, 10, 0, 1000, 0, 1); err == nil {
		t.Fatal("可用比例 0 不应组装收支")
	}
	if _, err := Evaluate(30, 10, -1, 1000, 1, 1); err == nil {
		t.Fatal("负的地影发电不应组装收支")
	}
	if _, err := Evaluate(math.NaN(), 10, 0, 1000, 1, 1); err == nil {
		t.Fatal("非有限输入不应组装收支")
	}
	if _, err := Evaluate(30, 10, 0, 1000, 1, 0); err == nil {
		t.Fatal("充放电效率 0 不应组装收支")
	}
	if _, err := Evaluate(30, 10, 0, 1000, 1, 1.1); err == nil {
		t.Fatal("充放电效率大于 1 不应组装收支")
	}
}

func TestChargeDischargeEfficiencyScalesUsableEnergyOnly(t *testing.T) {
	// 30 W × 2000 s = 60000 J。容量 108000 J × 可用比例 0.8 × 效率 0.8 = 69120 J。
	// 地影发电保持 0。效率不进入负载抽取。
	got, err := Evaluate(30, 2000, 0, 108000, 0.8, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	load, _ := got.Value("eclipse_load_energy_j")
	gen, _ := got.Value("eclipse_generation_energy_j")
	usable, _ := got.Value("battery_usable_energy_j")
	margin, _ := got.Value("eclipse_energy_margin_j")
	if load != 60000 || gen != 0 || usable != 69120 || math.Abs(margin-9120) > 1e-9 {
		t.Fatalf("收支 = %g %g %g %g", load, gen, usable, margin)
	}
	if got.Verdict != VerdictCarries {
		t.Fatalf("结论 = %s", got.Verdict)
	}
}

func TestApplicabilityKeepsJoulesOutOfTheWattTotal(t *testing.T) {
	text := Applicability()
	for _, phrase := range []string{
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"not added to power_margin_w",
		"eclipse samples to 0 W",
		"not Peukert",
		"not state of health",
		"not a charge controller",
		"assumptions.eclipse_load_w",
		"does not use assumptions.sunlit_load_w",
		"composed bus_load_w stays 30 W",
		"only through the composed bus_load_w",
		"battery_usable_fraction changes only assumptions.battery.usable_fraction.value",
		"does not enter the watt ledger or the temperature envelope",
		"one shared factor on usable energy",
		"battery_charge_discharge_efficiency changes only assumptions.battery.charge_discharge_efficiency.value",
		"keeps energy_capacity_j and usable_fraction",
		"at least 1 J",
	} {
		if !strings.Contains(text, phrase) {
			t.Fatalf("适用域缺少 %q", phrase)
		}
	}
}
