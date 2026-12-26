package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestExtractPublishedRunQuantitiesRejectsMissingAndNonFiniteRows(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	result, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	got, err := extractPublishedRunQuantities(result)
	if err != nil {
		t.Fatal(err)
	}
	if got.IlluminationSunlitFraction == "" || got.ArrayGenerationW == "" || got.EclipseVerdict == "" {
		t.Fatalf("发表量 = %#v", got)
	}
	if result.OutputMarking != "simulated" || result.ScientificStatus != "unverified" {
		t.Fatalf("运行标记 = %s %s", result.OutputMarking, result.ScientificStatus)
	}

	missingSunlit := result
	missingSunlit.Values = dropMarked(result.Values, "illumination_sunlit_fraction")
	if _, err := extractPublishedRunQuantities(missingSunlit); err == nil || !strings.Contains(err.Error(), "illumination_sunlit_fraction") {
		t.Fatalf("缺少日照分数应拒绝: %v", err)
	}
	missingEclipse := result
	missingEclipse.Values = dropMarked(result.Values, "eclipse_duration_s")
	if _, err := extractPublishedRunQuantities(missingEclipse); err == nil || !strings.Contains(err.Error(), "eclipse_duration_s") {
		t.Fatalf("缺少地影时长应拒绝: %v", err)
	}
	missingGen := result
	missingGen.Ledger.Terms = dropLedgerTerm(result.Ledger.Terms, "array_generation_w")
	if _, err := extractPublishedRunQuantities(missingGen); err == nil || !strings.Contains(err.Error(), "array_generation_w") {
		t.Fatalf("缺少发电应拒绝: %v", err)
	}
	missingBus := result
	missingBus.Auxiliary = dropMarked(result.Auxiliary, "bus_load_w")
	if _, err := extractPublishedRunQuantities(missingBus); err == nil || !strings.Contains(err.Error(), "bus_load_w") {
		t.Fatalf("缺少合成负载应拒绝: %v", err)
	}
	missingBody := result
	missingBody.Values = dropMarked(result.Values, ledger.NameBodyTemperatureLow)
	if _, err := extractPublishedRunQuantities(missingBody); err == nil || !strings.Contains(err.Error(), ledger.NameBodyTemperatureLow) {
		t.Fatalf("缺少本体低温应拒绝: %v", err)
	}
	missingArray := result
	missingArray.Values = dropMarked(result.Values, ledger.NameArrayTemperatureHigh)
	if _, err := extractPublishedRunQuantities(missingArray); err == nil || !strings.Contains(err.Error(), ledger.NameArrayTemperatureHigh) {
		t.Fatalf("缺少帆板高温应拒绝: %v", err)
	}

	nanSunlit := result
	nanSunlit.Values = append([]Marked(nil), result.Values...)
	for i := range nanSunlit.Values {
		if nanSunlit.Values[i].Name == "illumination_sunlit_fraction" {
			nanSunlit.Values[i].Value = math.NaN()
		}
	}
	if _, err := publishedMarked(nanSunlit.Values, "illumination_sunlit_fraction"); err == nil || !strings.Contains(err.Error(), "不是有限数") {
		t.Fatalf("非有限日照分数应拒绝: %v", err)
	}
	nanGen := result.Ledger
	nanGen.Terms = append([]ledger.Term(nil), result.Ledger.Terms...)
	for i := range nanGen.Terms {
		if nanGen.Terms[i].Name == "array_generation_w" {
			nanGen.Terms[i].Value = math.Inf(-1)
		}
	}
	if _, err := publishedLedger(nanGen, "array_generation_w"); err == nil || !strings.Contains(err.Error(), "不是有限数") {
		t.Fatalf("非有限发电应拒绝: %v", err)
	}
	if _, err := publishedMarked(result.Values, "missing_row"); err == nil || !strings.Contains(err.Error(), "缺少") {
		t.Fatalf("缺少输出行应拒绝: %v", err)
	}
}

func dropMarked(rows []Marked, name string) []Marked {
	kept := make([]Marked, 0, len(rows))
	for _, row := range rows {
		if row.Name != name {
			kept = append(kept, row)
		}
	}
	return kept
}

func dropLedgerTerm(rows []ledger.Term, name string) []ledger.Term {
	kept := make([]ledger.Term, 0, len(rows))
	for _, row := range rows {
		if row.Name != name {
			kept = append(kept, row)
		}
	}
	return kept
}
