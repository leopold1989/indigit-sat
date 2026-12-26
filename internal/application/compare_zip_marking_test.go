package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestZipRowsKeepsSplitMarkingAndRejectsUnitDrift(t *testing.T) {
	left := Marked{Name: "power_margin_w", Unit: "W", Marking: "simulated", Value: 10, Present: true}
	right := left
	right.Marking = "assumed"
	right.Value = 12
	rows, err := zipRows([]Marked{left}, []Marked{right})
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Marking != "a:simulated,b:assumed" || !rows[0].DiffPresent || rows[0].Diff != 2 {
		t.Fatalf("标记分列 = %#v", rows[0])
	}

	unitDrift := right
	unitDrift.Unit = "kW"
	unitDrift.Marking = "simulated"
	if _, err := zipRows([]Marked{left}, []Marked{unitDrift}); err == nil || !strings.Contains(err.Error(), "输出行不一致") {
		t.Fatalf("同名不同单位应拒绝: %v", err)
	}

	alignedLeft := []Marked{
		{Name: "x", Unit: "K", Marking: "simulated", Value: 1, Present: true},
		{Name: ledger.NameRadiatorTemperatureHigh, Unit: "K", Marking: "simulated", Value: 250, Present: true},
	}
	alignedRight := []Marked{
		{Name: "x", Unit: "C", Marking: "simulated", Value: 1, Present: true},
	}
	if _, err := zipRows(alignedLeft, alignedRight); err == nil || !strings.Contains(err.Error(), "输出行不一致") {
		t.Fatalf("对齐后单位不一致应拒绝: %v", err)
	}

	onlyRight, err := zipRows(
		[]Marked{{Name: "x", Unit: "K", Marking: "simulated", Value: 1, Present: true}},
		[]Marked{
			{Name: "x", Unit: "K", Marking: "simulated", Value: 1, Present: true},
			{Name: ledger.NameRadiatorTemperatureLow, Unit: "K", Marking: "", Value: 240, Present: true},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(onlyRight) != 2 || onlyRight[1].APresent || !onlyRight[1].BPresent {
		t.Fatalf("右侧独有散热温度 = %#v", onlyRight)
	}

	split := markedRow(
		Marked{Name: "x", Unit: "K", Marking: "simulated", Value: 1, Present: true},
		Marked{Name: "x", Unit: "K", Marking: "unverified", Value: 2, Present: true},
	)
	if split.Marking != "a:simulated,b:unverified" {
		t.Fatalf("markedRow 标记 = %s", split.Marking)
	}
	fallback := markedRow(
		Marked{Name: "x", Unit: "K", Marking: "", Present: false},
		Marked{Name: "x", Unit: "K", Marking: "simulated", Value: 2, Present: true},
	)
	if fallback.Marking != "simulated" {
		t.Fatalf("空标记应回退到右侧，得到 %s", fallback.Marking)
	}
}

func TestZipLedgerAndEclipseKeepSplitMarkingAndRejectRoleDrift(t *testing.T) {
	term := func(name, marking string, value float64) ledger.Term {
		return ledger.Term{
			Name: name, Unit: "W", Role: ledger.RolePowerPort, Sign: ledger.SignNegativeDraw,
			Owner: "bus", Marking: marking, Value: value, Present: true,
		}
	}
	rows, err := zipLedger([]ledger.Term{term("bus_load_w", "simulated", -30)}, []ledger.Term{term("bus_load_w", "assumed", -40)})
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Marking != "a:simulated,b:assumed" || rows[0].Diff != -10 {
		t.Fatalf("账本标记 = %#v", rows[0])
	}

	roleDrift := term("bus_load_w", "simulated", -30)
	roleDrift.Role = ledger.RoleContext
	if _, err := zipLedger([]ledger.Term{term("bus_load_w", "simulated", -30)}, []ledger.Term{roleDrift}); err == nil || !strings.Contains(err.Error(), "账本行不一致") {
		t.Fatalf("同名角色漂移应拒绝: %v", err)
	}

	alignedLeft := []ledger.Term{
		term("bus_load_w", "simulated", -30),
		{Name: ledger.NameRadiatorTemperatureLow, Unit: "K", Role: ledger.RoleThermal, Sign: ledger.SignNotInPowerTotal, Owner: "radiator", Marking: "simulated", Value: 250, Present: true},
	}
	alignedRight := []ledger.Term{term("bus_load_w", "simulated", -30)}
	alignedRight[0].Unit = "kW"
	if _, err := zipLedger(alignedLeft, alignedRight); err == nil || !strings.Contains(err.Error(), "账本行不一致") {
		t.Fatalf("对齐账本单位漂移应拒绝: %v", err)
	}

	onlyRight, err := zipLedger(
		[]ledger.Term{term("bus_load_w", "simulated", -30)},
		[]ledger.Term{
			term("bus_load_w", "simulated", -30),
			{Name: ledger.NameRadiatorTemperatureHigh, Unit: "K", Role: ledger.RoleThermal, Sign: ledger.SignNotInPowerTotal, Owner: "radiator", Marking: "simulated", Value: 260, Present: true},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(onlyRight) != 2 || onlyRight[1].APresent || !onlyRight[1].BPresent {
		t.Fatalf("右侧独有散热账本行 = %#v", onlyRight)
	}

	if sameLedgerNames(nil, []ledger.Term{term("a", "simulated", 1)}) {
		t.Fatal("空账本不应视为同名")
	}
	if sameLedgerNames([]ledger.Term{term("a", "simulated", 1)}, []ledger.Term{term("b", "simulated", 1)}) {
		t.Fatal("不同名账本不应视为同名")
	}

	eclipse := func(name, marking string, value float64) battery.Term {
		return battery.Term{
			Name: name, Unit: "J", Role: battery.RoleEclipseJoule, Sign: battery.SignNotInPowerTotal,
			Owner: "battery", Marking: marking, Value: value, Present: true,
		}
	}
	eclipseRows, err := zipEclipse(
		[]battery.Term{eclipse("eclipse_load_energy_j", "simulated", 10)},
		[]battery.Term{eclipse("eclipse_load_energy_j", "assumed", 12)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if eclipseRows[0].Marking != "a:simulated,b:assumed" || eclipseRows[0].Diff != 2 {
		t.Fatalf("地影标记 = %#v", eclipseRows[0])
	}
	if _, err := zipEclipse(
		[]battery.Term{eclipse("eclipse_load_energy_j", "simulated", 10)},
		[]battery.Term{eclipse("eclipse_energy_margin_j", "simulated", 10)},
	); err == nil || !strings.Contains(err.Error(), "地影能量行不一致") {
		t.Fatalf("地影行名错配应拒绝: %v", err)
	}
}
