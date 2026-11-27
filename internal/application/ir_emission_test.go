package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

func TestBodyAndArrayInfraredEmissionContrasts(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	domain := thermal.Applicability()
	for _, phrase := range []string{
		"the array node owns solar-array planforms",
		"the two nodes do not exchange heat",
		"not a second face and not a back-side emissivity",
		"not a scientifically accepted input",
		"SAT-REQ-005 array_ir_emissivity changes only that shared ir_emissivity",
		"SAT-REQ-005 body_solar_absorptance changes only that shared solar_absorptance",
		"SAT-REQ-005 body_ir_emissivity changes only that shared ir_emissivity",
	} {
		if !strings.Contains(domain, phrase) {
			t.Fatalf("适用域缺少 %q", phrase)
		}
	}

	arrayOther, _ := load(t, "../../configs/schemes/scheme-array-ir-emissivity.json")
	arrayCmp, err := compareOpticalFactor(t, base, arrayOther, FactorArrayIREmissivity)
	if err != nil {
		t.Fatal(err)
	}
	assertTemperature(t, arrayCmp, "array", "305.188877", "348.482466", "43.293589", "305.188877", "348.482466", "43.293589")
	assertTemperature(t, arrayCmp, "body", "255.729250", "255.729250", "0.000000", "260.176601", "260.176601", "0.000000")
	if arrayCmp.A.OutputMarking != "simulated" || arrayCmp.A.ScientificStatus != "unverified" {
		t.Fatalf("标记 = %s %s", arrayCmp.A.OutputMarking, arrayCmp.A.ScientificStatus)
	}

	bodySolar, _ := load(t, "../../configs/schemes/scheme-body-solar-absorptance.json")
	solarCmp, err := compareOpticalFactor(t, base, bodySolar, FactorBodySolarAbsorptance)
	if err != nil {
		t.Fatal(err)
	}
	assertTemperature(t, solarCmp, "body", "255.729250", "229.840708", "-25.888541", "260.176601", "236.561801", "-23.614799")
	assertTemperature(t, solarCmp, "array", "305.188877", "305.188877", "0.000000", "305.188877", "305.188877", "0.000000")

	bodyIR, _ := load(t, "../../configs/schemes/scheme-body-ir-emissivity.json")
	irCmp, err := compareOpticalFactor(t, base, bodyIR, FactorBodyIREmissivity)
	if err != nil {
		t.Fatal(err)
	}
	assertTemperature(t, irCmp, "body", "255.729250", "267.719128", "11.989878", "260.176601", "272.454581", "12.277980")
	assertTemperature(t, irCmp, "array", "305.188877", "305.188877", "0.000000", "305.188877", "305.188877", "0.000000")

	fresh, _ := load(t, "../../configs/schemes/scheme-a.json")
	tiny := fresh
	wings := append([]core.SolarArray(nil), fresh.SolarArrays...)
	for i := range wings {
		wings[i].IREmissivity = 0.849
	}
	tiny.SolarArrays = wings
	if _, err := compareOpticalFactor(t, fresh, tiny, FactorArrayIREmissivity); err == nil || !strings.Contains(err.Error(), "至少 1 K") {
		t.Fatalf("不可读的帆板红外发射率应拒绝，得到 %v", err)
	}

	oneWingBase, _ := load(t, "../../configs/schemes/scheme-a.json")
	oneWing := oneWingBase
	oneWings := append([]core.SolarArray(nil), oneWingBase.SolarArrays...)
	oneWings[0].IREmissivity = 0.5
	oneWing.SolarArrays = oneWings
	if _, err := compareOpticalFactor(t, oneWingBase, oneWing, FactorArrayIREmissivity); err == nil {
		t.Fatal("只改一翼红外发射率不应发表")
	}

	faceBase, _ := load(t, "../../configs/schemes/scheme-a.json")
	oneFace := faceBase
	faces := append([]core.BodyFace(nil), faceBase.Body.Faces...)
	faces[0].SolarAbsorptance = 0.2
	oneFace.Body.Faces = faces
	if _, err := compareOpticalFactor(t, faceBase, oneFace, FactorBodySolarAbsorptance); err == nil {
		t.Fatal("只改一个本体面太阳吸收率不应发表")
	}

	rangeBase, _ := load(t, "../../configs/schemes/scheme-a.json")
	outOfRange := rangeBase
	rangeFaces := append([]core.BodyFace(nil), rangeBase.Body.Faces...)
	for i := range rangeFaces {
		rangeFaces[i].IREmissivity = 1.2
	}
	outOfRange.Body.Faces = rangeFaces
	if _, err := compareOpticalFactor(t, rangeBase, outOfRange, FactorBodyIREmissivity); err == nil {
		t.Fatal("超出 [0, 1] 的本体红外发射率不应发表")
	}
}

func compareOpticalFactor(t *testing.T, base, other core.Scheme, factor string) (Comparison, error) {
	t.Helper()
	derived, err := DeriveSingleFactor(base, other, factor)
	if err != nil {
		return Comparison{}, err
	}
	baseSum, err := CanonicalSource(base)
	if err != nil {
		t.Fatal(err)
	}
	baseResult, err := Run(base, baseSum)
	if err != nil {
		t.Fatal(err)
	}
	derivedSum, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	derivedResult, err := Run(derived, derivedSum)
	if err != nil {
		t.Fatal(err)
	}
	return CompareDerived(base, other, derived, baseResult, derivedResult, factor)
}

func assertTemperature(t *testing.T, cmp Comparison, node, lowA, lowB, lowDiff, highA, highB, highDiff string) {
	t.Helper()
	low := mustCompare(t, cmp.Rows, node+"_temperature_envelope_low_k")
	high := mustCompare(t, cmp.Rows, node+"_temperature_envelope_high_k")
	if cell(true, low.A) != lowA || cell(true, low.B) != lowB || cell(true, low.Diff) != lowDiff {
		t.Fatalf("温度低值 = %s %s %s", cell(true, low.A), cell(true, low.B), cell(true, low.Diff))
	}
	if cell(true, high.A) != highA || cell(true, high.B) != highB || cell(true, high.Diff) != highDiff {
		t.Fatalf("温度高值 = %s %s %s", cell(true, high.A), cell(true, high.B), cell(true, high.Diff))
	}
}
