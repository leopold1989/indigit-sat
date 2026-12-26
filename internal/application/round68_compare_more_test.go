package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestRound68CompareRejectsLedgerEclipseAndUnchangedGaps(t *testing.T) {
	aScheme, aHash := load(t, "../../configs/schemes/scheme-a.json")
	bScheme, bHash := load(t, "../../configs/schemes/scheme-b.json")
	a, err := Run(aScheme, aHash)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Run(bScheme, bHash)
	if err != nil {
		t.Fatal(err)
	}

	nanB := bScheme
	nanB.Orbit.AltitudeM.Value = math.NaN()
	if _, err := Compare(aScheme, a, nanB, b); err == nil {
		t.Fatal("对照侧非有限高度不应列出输入差")
	}

	ownerDrift := b
	ownerDrift.Ledger.Terms = append([]ledger.Term(nil), b.Ledger.Terms...)
	ownerDrift.Ledger.Terms[0].Owner = "other-owner"
	if err := ownerDrift.Ledger.Audit(); err != nil {
		t.Fatalf("只改账本所有者仍应通过审计: %v", err)
	}
	if _, err := Compare(aScheme, a, bScheme, ownerDrift); err == nil || !strings.Contains(err.Error(), "账本行不一致") {
		t.Fatalf("账本所有者漂移应拒绝: %v", err)
	}

	eclipseOwner := b
	eclipseOwner.Eclipse.Terms = append([]battery.Term(nil), b.Eclipse.Terms...)
	eclipseOwner.Eclipse.Terms[0].Owner = "other-owner"
	if err := eclipseOwner.Eclipse.Audit(); err != nil {
		t.Fatalf("只改地影所有者仍应通过审计: %v", err)
	}
	if _, err := Compare(aScheme, a, bScheme, eclipseOwner); err == nil || !strings.Contains(err.Error(), "地影能量行不一致") {
		t.Fatalf("地影所有者漂移应拒绝: %v", err)
	}

	other := cloneScheme(aScheme)
	other.Radiators[0].WidthM = aScheme.Radiators[0].WidthM + 0.05
	derived, err := DeriveSingleFactor(aScheme, other, FactorRadiatorArea)
	if err != nil {
		t.Fatal(err)
	}
	derivedHash, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, derivedHash)
	if err != nil {
		t.Fatal(err)
	}
	missingStay := derivedResult
	missingStay.Auxiliary = append([]Marked(nil), derivedResult.Auxiliary...)
	found := false
	for i := range missingStay.Auxiliary {
		if missingStay.Auxiliary[i].Name == "generated_power_w" {
			missingStay.Auxiliary[i].Present = false
			found = true
		}
	}
	if !found {
		t.Fatal("派生结果缺少 generated_power_w")
	}
	if _, err := Compare(aScheme, a, derived, missingStay); err == nil || !strings.Contains(err.Error(), "缺少应保持不变的量") {
		t.Fatalf("散热面积对照缺少不变发电量应拒绝: %v", err)
	}

	if _, err := zipLedger(a.Ledger.Terms, append([]ledger.Term(nil), b.Ledger.Terms[1:]...)); err == nil {
		t.Fatal("账本缺行应对不齐")
	}
	leftOnly := append([]ledger.Term(nil), a.Ledger.Terms...)
	leftOnly = append(leftOnly, ledger.Term{Name: "only_left", Unit: "K", Role: ledger.RoleThermal, Sign: ledger.SignNotInPowerTotal, Marking: "simulated", Present: true, Value: 1})
	if _, err := zipLedger(leftOnly, b.Ledger.Terms); err == nil || !strings.Contains(err.Error(), "只在一侧") {
		t.Fatalf("只在左侧的非散热温度账本行应拒绝: %v", err)
	}
	rightOnly := append([]ledger.Term(nil), b.Ledger.Terms...)
	rightOnly = append(rightOnly, ledger.Term{Name: "only_right", Unit: "K", Role: ledger.RoleThermal, Sign: ledger.SignNotInPowerTotal, Marking: "simulated", Present: true, Value: 1})
	if _, err := zipLedger(a.Ledger.Terms, rightOnly); err == nil || !strings.Contains(err.Error(), "只在一侧") {
		t.Fatalf("只在右侧的非散热温度账本行应拒绝: %v", err)
	}

	alignedLeft := append([]Marked(nil), a.Values...)
	alignedRight := append([]Marked(nil), b.Values...)
	alignedRight[0].Name = "renamed_row"
	if _, err := zipRows(alignedLeft, alignedRight); err == nil || !strings.Contains(err.Error(), "只在一侧") {
		t.Fatalf("对不齐的输出行应拒绝: %v", err)
	}
}

func TestRound68ClassifyHelpersRejectPartialSharedChanges(t *testing.T) {
	aScheme, _ := load(t, "../../configs/schemes/scheme-a.json")
	bScheme := cloneScheme(aScheme)
	if sharedArrayFieldChange(aScheme, bScheme, nil, "cell_efficiency", func(a core.SolarArray) float64 { return a.CellEfficiency }) {
		t.Fatal("没有帆板路径变化时不应判成共同电池效率")
	}
	if sharedArrayWidthChange(aScheme, bScheme, []string{ArrayWidthPath}) {
		t.Fatal("路径名单不完整时不应判成共同帆板宽度")
	}
	empty := cloneScheme(aScheme)
	empty.SolarArrays = nil
	if sharedArrayWidthChange(empty, empty, nil) {
		t.Fatal("没有帆板时不应判成共同宽度变化")
	}
	if sharedBodyFaceChange(aScheme, bScheme, nil, func(face core.BodyFace) float64 { return face.SolarAbsorptance }, bodySolarAbsorptancePaths) {
		t.Fatal("没有本体吸收率路径时不应判成共同变化")
	}
	if conductanceNetworkOnly(nil) {
		t.Fatal("空路径不应判成只改导热网络")
	}
	if conductanceNetworkOnly([]string{"orbit.altitude_m.value"}) {
		t.Fatal("高度路径不应判成只改导热网络")
	}
}

func TestRound68ComposeBusLoadRejectsOverflowAndRecordedMismatch(t *testing.T) {
	if _, err := ComposeBusLoadW(math.Inf(1), 30, 0.5); err == nil || !strings.Contains(err.Error(), "有限") {
		t.Fatalf("非有限日照负载应拒绝: %v", err)
	}
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	if _, err := Run(scheme, hash); err != nil {
		t.Fatal(err)
	}
	recorded := scheme.Assumptions.SunlitLoadW
	recorded.Value = scheme.Assumptions.SunlitLoadW.Value + 5
	scheme.Assumptions.RecordedBusLoadW = &core.Quantity{Value: recorded.Value, Unit: "W", Source: core.OutputMarkingSimulated}
	if err := CheckRecordedBusLoad(scheme); err == nil || !strings.Contains(err.Error(), "合成不一致") {
		t.Fatalf("记录母线负载不一致应拒绝: %v", err)
	}
}
