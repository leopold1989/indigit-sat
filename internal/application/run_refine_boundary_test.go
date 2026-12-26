package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

func TestJoulesStayOutOfWattsRejectsJouleTermsAndMissingMargin(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	result, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := joulesStayOutOfWatts(result.Ledger, result.Eclipse); err != nil {
		t.Fatalf("已发表运行的焦耳项应留在瓦特账外: %v", err)
	}

	withJoule := result.Ledger
	withJoule.Terms = append([]ledger.Term(nil), result.Ledger.Terms...)
	withJoule.Terms = append(withJoule.Terms, ledger.Term{
		Name: "eclipse_load_energy_j", Unit: "J", Role: battery.RoleEclipseJoule,
		Sign: ledger.SignNotInPowerTotal, Owner: "battery", Marking: "simulated", Value: 1, Present: true,
	})
	if err := joulesStayOutOfWatts(withJoule, result.Eclipse); err == nil {
		t.Fatal("账本混入焦耳项应拒绝")
	}

	missing := result.Eclipse
	kept := missing.Terms[:0]
	for _, item := range result.Eclipse.Terms {
		if item.Name != "eclipse_energy_margin_j" {
			kept = append(kept, item)
		}
	}
	missing.Terms = kept
	if err := joulesStayOutOfWatts(result.Ledger, missing); err == nil {
		t.Fatal("缺少地影能量余量应拒绝")
	}

	nanMargin := result.Eclipse
	nanMargin.Terms = append([]battery.Term(nil), result.Eclipse.Terms...)
	for i := range nanMargin.Terms {
		if nanMargin.Terms[i].Name == "eclipse_energy_margin_j" {
			nanMargin.Terms[i].Value = math.NaN()
		}
	}
	if err := joulesStayOutOfWatts(result.Ledger, nanMargin); err == nil {
		t.Fatal("非有限地影余量应拒绝")
	}
}

func TestRefineRejectsNonFiniteSamplesAndRadiatorSwitchMismatch(t *testing.T) {
	if _, err := refine("array_generation_w", "W", 360, 720, math.NaN(), 1, true, true); err == nil || !strings.Contains(err.Error(), "粗样本不是有限数") {
		t.Fatalf("非有限粗样本应拒绝: %v", err)
	}
	if _, err := refine("array_generation_w", "W", 360, 720, 1, math.Inf(1), true, true); err == nil || !strings.Contains(err.Error(), "细样本不是有限数") {
		t.Fatalf("非有限细样本应拒绝: %v", err)
	}
	row, err := refine("array_generation_w", "W", 360, 720, 1, 1.5, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if !row.DeltaPresent || row.AbsDelta != 0.5 {
		t.Fatalf("细化差 = %#v", row)
	}
	missingFine, err := refine("array_temperature_envelope_low_k", "K", 360, 720, 300, 0, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if missingFine.DeltaPresent || !missingFine.BasePresent || missingFine.FinePresent {
		t.Fatalf("缺细样本不应给出细化差: %#v", missingFine)
	}

	base := thermal.Nodes{
		Body:  thermal.Envelope{LowK: 250, HighK: 260, LowPresent: true, HighPresent: true},
		Array: thermal.Envelope{LowK: 300, HighK: 305, LowPresent: true, HighPresent: true},
	}
	fine := base
	rows, err := refinementRows(360, 720, 0, 0, 40, 40.1, 10, 10.1, base, fine)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 7 {
		t.Fatalf("两节点细化行数 = %d", len(rows))
	}

	split := base
	split.RadiatorNode = true
	split.Radiator = thermal.Envelope{LowK: 240, HighK: 255, LowPresent: true, HighPresent: true}
	if _, err := refinementRows(360, 720, 0, 0, 40, 40, 10, 10, split, fine); err == nil || !strings.Contains(err.Error(), "散热节点开关不一致") {
		t.Fatalf("散热节点开关不一致应拒绝: %v", err)
	}
	splitRows, err := refinementRows(360, 720, 0, 0, 40, 40, 10, 10, split, split)
	if err != nil {
		t.Fatal(err)
	}
	if len(splitRows) != 9 {
		t.Fatalf("三节点细化行数 = %d", len(splitRows))
	}

	lines, err := domains()
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 7 {
		t.Fatalf("适用域行数 = %d", len(lines))
	}
	for _, line := range lines {
		if !strings.Contains(line.Text, "circular SSO approximation") || !strings.Contains(line.Text, "no epoch") {
			t.Fatalf("%s 适用域缺少合同短语: %s", line.Model, line.Text)
		}
	}
}
