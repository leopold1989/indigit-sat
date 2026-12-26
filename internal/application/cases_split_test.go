package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestCloneSchemeDoesNotShareMutableFields(t *testing.T) {
	t.Parallel()
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	if len(base.Body.Faces) == 0 || len(base.SolarArrays) == 0 || len(base.Radiators) == 0 {
		t.Fatal("方案 A 缺少可克隆的几何切片")
	}
	base.Launch = &core.LaunchConstraint{Note: "clone-launch"}
	base.Assumptions.ConductanceNetwork = &core.ConductanceNetwork{
		Couplings: []core.ConductanceCoupling{{From: "array", To: "radiator", ConductanceWPerK: 0.04}},
	}
	recorded := core.Quantity{Value: 12.5, Unit: "W", Source: core.SourceAssumed}
	base.Assumptions.RecordedBusLoadW = &recorded

	derived := cloneScheme(base)
	derived.Body.Faces[0].SolarAbsorptance = base.Body.Faces[0].SolarAbsorptance + 0.1
	derived.SolarArrays[0].WidthM = base.SolarArrays[0].WidthM + 0.1
	derived.Radiators[0].WidthM = base.Radiators[0].WidthM + 0.1
	derived.Launch.Note = "mutated-launch"
	derived.Assumptions.ConductanceNetwork.Couplings[0].ConductanceWPerK = 0.08
	derived.Assumptions.RecordedBusLoadW.Value = 99

	if base.Body.Faces[0].SolarAbsorptance == derived.Body.Faces[0].SolarAbsorptance {
		t.Fatal("cloneScheme 共享了 Body.Faces")
	}
	if base.SolarArrays[0].WidthM == derived.SolarArrays[0].WidthM {
		t.Fatal("cloneScheme 共享了 SolarArrays")
	}
	if base.Radiators[0].WidthM == derived.Radiators[0].WidthM {
		t.Fatal("cloneScheme 共享了 Radiators")
	}
	if base.Launch.Note != "clone-launch" {
		t.Fatal("cloneScheme 共享了 Launch")
	}
	if base.Assumptions.ConductanceNetwork.Couplings[0].ConductanceWPerK != 0.04 {
		t.Fatal("cloneScheme 共享了 ConductanceNetwork.Couplings")
	}
	if base.Assumptions.RecordedBusLoadW.Value != 12.5 {
		t.Fatal("cloneScheme 共享了 RecordedBusLoadW")
	}
}

func TestApplyCaseFactorRejectsUnauthorizedAndNonFinite(t *testing.T) {
	t.Parallel()
	scheme, _ := load(t, "../../configs/schemes/scheme-a.json")

	unknown := assumedCaseFactor("not_authorized", "assumptions.albedo.value", 0.5, "1")
	if err := applyCaseFactor(&scheme, unknown); err == nil || !strings.Contains(err.Error(), "不是已授权因素") {
		t.Fatalf("unauthorized error = %v", err)
	}

	nan := assumedCaseFactor(FactorAlbedo, AlbedoPath, math.NaN(), "1")
	if err := applyCaseFactor(&scheme, nan); err == nil || !strings.Contains(err.Error(), "必须是有限数") {
		t.Fatalf("nan error = %v", err)
	}

	ok := assumedCaseFactor(FactorAlbedo, AlbedoPath, 0.5, "1")
	if err := applyCaseFactor(&scheme, ok); err != nil {
		t.Fatal(err)
	}
	if scheme.Assumptions.Albedo.Value != 0.5 {
		t.Fatalf("albedo = %v", scheme.Assumptions.Albedo.Value)
	}
}

func TestNamedCaseNotesKeepSchemeComments(t *testing.T) {
	t.Parallel()
	spec := AnalysisCase{ID: CaseHottest, Note: "hottest-note"}
	got := namedCaseNotes(spec, []string{
		"scheme_a: keep-a",
		"unrelated note",
		"scheme_b: keep-b",
		"short",
	})
	if len(got) != 3 || got[0] != "hottest-note" || got[1] != "scheme_a: keep-a" || got[2] != "scheme_b: keep-b" {
		t.Fatalf("notes = %#v", got)
	}
}

func TestMarkedPresentRequiresPublishedValue(t *testing.T) {
	t.Parallel()
	rows := []Marked{
		{Name: "eclipse_duration_s", Value: 0, Present: false},
		{Name: "illumination_sunlit_fraction", Value: 0.6, Present: true},
	}
	if _, ok := markedPresent(rows, "eclipse_duration_s"); ok {
		t.Fatal("缺值行被当成已发表")
	}
	got, ok := markedPresent(rows, "illumination_sunlit_fraction")
	if !ok || got != 0.6 {
		t.Fatalf("published = %v ok=%v", got, ok)
	}
	if _, ok := markedPresent(rows, "missing"); ok {
		t.Fatal("未知量被当成已发表")
	}
}
