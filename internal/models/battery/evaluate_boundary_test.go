package battery

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestEvaluateRejectsEachNonFiniteAndOutOfRangeInput(t *testing.T) {
	finite := []float64{30, 2000, 0, 54000, 0.8, 1}
	nonFinite := []struct {
		name string
		idx  int
		val  float64
	}{
		{name: "nan load", idx: 0, val: math.NaN()},
		{name: "inf duration", idx: 1, val: math.Inf(1)},
		{name: "nan generation", idx: 2, val: math.NaN()},
		{name: "inf capacity", idx: 3, val: math.Inf(-1)},
		{name: "nan usable", idx: 4, val: math.NaN()},
		{name: "inf efficiency", idx: 5, val: math.Inf(1)},
	}
	for _, tc := range nonFinite {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]float64(nil), finite...)
			args[tc.idx] = tc.val
			got, err := Evaluate(args[0], args[1], args[2], args[3], args[4], args[5])
			if err == nil || !strings.Contains(err.Error(), "不是有限数") {
				t.Fatalf("Evaluate = %v, want 非有限数", err)
			}
			if len(got.Terms) != 0 || got.Verdict != "" {
				t.Fatalf("失败时不应带回半份收支: %+v", got)
			}
		})
	}

	outOfRange := []struct {
		name string
		args [6]float64
	}{
		{name: "negative load", args: [6]float64{-1, 2000, 0, 54000, 0.8, 1}},
		{name: "negative duration", args: [6]float64{30, -1, 0, 54000, 0.8, 1}},
		{name: "negative generation", args: [6]float64{30, 2000, -0.1, 54000, 0.8, 1}},
		{name: "negative capacity", args: [6]float64{30, 2000, 0, -1, 0.8, 1}},
		{name: "usable above 1", args: [6]float64{30, 2000, 0, 54000, 1.01, 1}},
		{name: "usable negative", args: [6]float64{30, 2000, 0, 54000, -0.1, 1}},
		{name: "efficiency negative", args: [6]float64{30, 2000, 0, 54000, 0.8, -0.2}},
	}
	for _, tc := range outOfRange {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Evaluate(tc.args[0], tc.args[1], tc.args[2], tc.args[3], tc.args[4], tc.args[5])
			if err == nil || !strings.Contains(err.Error(), "超出本切片接受的范围") {
				t.Fatalf("Evaluate = %v, want 超出范围", err)
			}
			if len(got.Terms) != 0 || got.Verdict != "" {
				t.Fatalf("失败时不应带回半份收支: %+v", got)
			}
		})
	}
}

func TestEvaluateAcceptsInclusiveUpperBoundsAndZeroCapacity(t *testing.T) {
	got, err := Evaluate(0, 0, 0, 0, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Audit(); err != nil {
		t.Fatal(err)
	}
	load, loadOK := got.Value("eclipse_load_energy_j")
	usable, usableOK := got.Value("battery_usable_energy_j")
	margin, marginOK := got.Value("eclipse_energy_margin_j")
	if !loadOK || !usableOK || !marginOK {
		t.Fatal("零容量边界应发表四项焦耳")
	}
	if load != 0 || usable != 0 || margin != 0 || got.Verdict != VerdictCarries {
		t.Fatalf("零容量无地影: load=%g usable=%g margin=%g verdict=%s", load, usable, margin, got.Verdict)
	}
}

func TestEvaluateOverflowDoesNotPublishPartialBalance(t *testing.T) {
	got, err := Evaluate(math.MaxFloat64, 2, 0, 1000, 1, 1)
	if err == nil || !strings.Contains(err.Error(), "地影能量不是有限数") {
		t.Fatalf("负载焦耳溢出 = %v", err)
	}
	if len(got.Terms) != 0 || got.Verdict != "" {
		t.Fatalf("溢出时不应带回半份收支: %+v", got)
	}

	got, err = Evaluate(0, 0, math.MaxFloat64, math.MaxFloat64, 1, 1)
	if err == nil || !strings.Contains(err.Error(), "地影能量不是有限数") {
		t.Fatalf("可用能量加发电溢出 = %v", err)
	}
	if len(got.Terms) != 0 {
		t.Fatalf("溢出时不应带回半份收支: %+v", got)
	}
}

func TestZeroMarginIsCarriesAndGenerationAddsJoulesBesideTheWattLedger(t *testing.T) {
	// 30 W × 1440 s = 43200 J。容量 54000 J × 0.8 × 1 = 43200 J。余量恰好 0。
	exact, err := Evaluate(30, 1440, 0, 54000, 0.8, 1)
	if err != nil {
		t.Fatal(err)
	}
	margin, ok := exact.Value("eclipse_energy_margin_j")
	if !ok || margin != 0 || exact.Verdict != VerdictCarries {
		t.Fatalf("恰好 0 余量 = %g %v %s，应为 carries", margin, ok, exact.Verdict)
	}

	// 地影发电 1200 J 只进入焦耳余量。负载抽取仍是 30 × 2000 = 60000 J。
	withGen, err := Evaluate(30, 2000, 1200, 54000, 0.8, 1)
	if err != nil {
		t.Fatal(err)
	}
	load, _ := withGen.Value("eclipse_load_energy_j")
	gen, _ := withGen.Value("eclipse_generation_energy_j")
	usable, _ := withGen.Value("battery_usable_energy_j")
	gotMargin, _ := withGen.Value("eclipse_energy_margin_j")
	if load != 60000 || gen != 1200 || usable != 43200 {
		t.Fatalf("收支 = %g %g %g", load, gen, usable)
	}
	if math.Abs(gotMargin-(-15600)) > 1e-9 || withGen.Verdict != VerdictDeficit {
		t.Fatalf("余量 %g 结论 %s", gotMargin, withGen.Verdict)
	}
	if math.Abs((usable+gen-load)-gotMargin) > 1e-9 {
		t.Fatal("余量应等于可用能量加地影发电再减负载抽取")
	}
	for _, item := range withGen.Terms {
		if item.Unit != "J" || item.Role != RoleEclipseJoule || item.Sign != SignNotInPowerTotal {
			t.Fatalf("焦耳项进入了瓦特合同: %+v", item)
		}
		if item.Marking != core.OutputMarkingSimulated || !item.Present {
			t.Fatalf("焦耳项标记 = %+v", item)
		}
		if item.Name == "power_margin_w" {
			t.Fatal("地影焦耳账不得出现 power_margin_w")
		}
	}
	if ownerOf(t, withGen, "eclipse_load_energy_j") != "assumptions.eclipse_load_w" {
		t.Fatal("负载抽取所有者应是 assumptions.eclipse_load_w")
	}
	if ownerOf(t, withGen, "eclipse_generation_energy_j") != "solar_arrays" {
		t.Fatal("地影发电所有者应是 solar_arrays")
	}
	if ownerOf(t, withGen, "battery_usable_energy_j") != "assumptions.battery" {
		t.Fatal("可用能量所有者应是 assumptions.battery")
	}
}

func TestSchemeBPublishedEclipseJoulesStayDeficitAndSimulated(t *testing.T) {
	// 方案 B 已发表几何地影 2062.580341 s，地影负载 30 W，容量 54000 J，可用比例 0.8，效率 1。
	// 这些数是 simulated，不是测量，也不是 SAT-REQ-007 参考。
	const durationS = 2062.580341
	got, err := Evaluate(30, durationS, 0, 54000, 0.8, 1)
	if err != nil {
		t.Fatal(err)
	}
	load, _ := got.Value("eclipse_load_energy_j")
	usable, _ := got.Value("battery_usable_energy_j")
	margin, _ := got.Value("eclipse_energy_margin_j")
	if math.Abs(load-61877.41023) > 1e-6 {
		t.Fatalf("地影抽取 = %.9f J，想要 30 × 2062.580341", load)
	}
	if usable != 43200 {
		t.Fatalf("可用能量 = %g，想要 54000 × 0.8", usable)
	}
	if math.Abs(margin-(-18677.41023)) > 1e-6 || got.Verdict != VerdictDeficit {
		t.Fatalf("余量 %g 结论 %s", margin, got.Verdict)
	}
}

func TestValueDoesNotTreatMissingOrUnknownNamesAsZeroResults(t *testing.T) {
	got, err := Evaluate(30, 2000, 0, 108000, 0.8, 1)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := got.Value("power_margin_w"); ok || v != 0 {
		t.Fatalf("未知名字 = %g %v，不得把 0 当成结果", v, ok)
	}
	if v, ok := got.Value(""); ok || v != 0 {
		t.Fatalf("空名字 = %g %v", v, ok)
	}

	hidden := got
	hidden.Terms = append([]Term(nil), got.Terms...)
	hidden.Terms[0].Present = false
	if v, ok := hidden.Value("eclipse_load_energy_j"); ok || v != 0 {
		t.Fatalf("Present=false 时 = %g %v，不得把 0 当成已发表抽取", v, ok)
	}
	if v, ok := hidden.Value("battery_usable_energy_j"); !ok || v != 86400 {
		t.Fatalf("其余已出现项仍应可读: %g %v", v, ok)
	}
}

func ownerOf(t *testing.T, b Balance, name string) string {
	t.Helper()
	for _, item := range b.Terms {
		if item.Name == name {
			return item.Owner
		}
	}
	t.Fatalf("缺少 %s", name)
	return ""
}
