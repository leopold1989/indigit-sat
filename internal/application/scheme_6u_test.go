package application

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/gltf"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	schemeAIdentity = "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"
	schemeBIdentity = "fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"
)

func TestSchemeABIdentitiesAndThirtyFactorsUntouched(t *testing.T) {
	a, _ := load(t, "../../configs/schemes/scheme-a.json")
	b, _ := load(t, "../../configs/schemes/scheme-b.json")
	idA, _, err := core.Identity(a)
	if err != nil {
		t.Fatal(err)
	}
	idB, _, err := core.Identity(b)
	if err != nil {
		t.Fatal(err)
	}
	if idA != schemeAIdentity {
		t.Fatalf("方案 A 冻结身份 = %s", idA)
	}
	if idB != schemeBIdentity {
		t.Fatalf("方案 B 冻结身份 = %s", idB)
	}
	if a.ID != "scheme-a" || b.ID != "scheme-b" {
		t.Fatalf("方案编号被改写: %s %s", a.ID, b.ID)
	}
	allowed := map[string]bool{
		FactorAltitude: true, FactorLTAN: true, FactorAttitude: true, FactorArrayPointing: true,
		FactorBatteryCapacity: true, FactorBatteryUsableFraction: true, FactorBatteryChargeDischargeEfficiency: true,
		FactorRadiatorArea: true, FactorRadiatorEmissivity: true, FactorRadiatorSolarAbsorptance: true,
		FactorArrayArea: true, FactorArrayCellEfficiency: true, FactorArrayEfficiencyTemperatureCoeff: true, FactorArrayPackingFactor: true, FactorIAM: true, FactorEOL: true, FactorLineLoss: true, FactorDesignMargin: true,
		FactorArraySolarAbsorptance: true, FactorArraySubstrateSolarAbsorptance: true, FactorBodyRadiatorConductance: true, FactorArrayBodyConductance: true,
		FactorEclipseLoad: true, FactorSunlitLoad: true, FactorSolarDeclination: true,
		FactorAlbedo: true, FactorEarthIR: true,
		FactorArrayIREmissivity: true, FactorBodySolarAbsorptance: true, FactorBodyIREmissivity: true,
	}
	if len(allowed) != 30 {
		t.Fatalf("授权因素应是 30 项，得到 %d", len(allowed))
	}
}

func TestSixUSchemesLoadRunCompareReportAndGLTF(t *testing.T) {
	dd, ddHash := load(t, "../../configs/schemes/scheme-6u-dd.json")
	am, amHash := load(t, "../../configs/schemes/scheme-6u-am.json")
	assertSixUHonesty(t, dd, "scheme-6u-dd", 6)
	assertSixUHonesty(t, am, "scheme-6u-am", 10.5)
	if dd.Body.SizeM.X != 0.3 || dd.Body.SizeM.Y != 0.1 || dd.Body.SizeM.Z != 0.2 {
		t.Fatalf("晨昏轨本体尺寸 = %+v", dd.Body.SizeM)
	}
	if am.Body.SizeM != dd.Body.SizeM {
		t.Fatal("两份 6U 预设的本体尺寸应当相同")
	}
	if dd.Orbit.AltitudeM.Value != 520000 || am.Orbit.AltitudeM.Value != 520000 {
		t.Fatal("两份 6U 预设的轨道高度应当都是 520000 m")
	}

	ddRun, err := Run(dd, ddHash)
	if err != nil {
		t.Fatal(err)
	}
	amRun, err := Run(am, amHash)
	if err != nil {
		t.Fatal(err)
	}
	if ddRun.ScientificStatus != "unverified" || ddRun.OutputMarking != "simulated" {
		t.Fatalf("晨昏轨标记 = %s %s", ddRun.ScientificStatus, ddRun.OutputMarking)
	}
	if amRun.ScientificStatus != "unverified" || amRun.OutputMarking != "simulated" {
		t.Fatalf("上午轨标记 = %s %s", amRun.ScientificStatus, amRun.OutputMarking)
	}
	ddEclipse := mustRow(t, ddRun.Values, "eclipse_duration_s")
	amEclipse := mustRow(t, amRun.Values, "eclipse_duration_s")
	if ddEclipse != 0 {
		t.Fatalf("晨昏轨地影时长 = %g，期望 0", ddEclipse)
	}
	if amEclipse <= 0 {
		t.Fatalf("上午轨地影时长 = %g，期望大于 0", amEclipse)
	}

	cmp, err := Compare(dd, ddRun, am, amRun)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassScheme {
		t.Fatalf("分类 = %s，变化 = %v", cmp.Class, cmp.Changed)
	}
	if len(cmp.Changed) < 2 {
		t.Fatalf("6U 对照应同时改 LTAN 与电源/热尺寸: %v", cmp.Changed)
	}

	report, err := BuildCompareReport(dd, am, cmp)
	if err != nil {
		t.Fatal(err)
	}
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", report.Honesty)
	}
	if report.Honesty.SatReq007 != "not_satisfied" || report.Honesty.StageF != "not_met" {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
	eclipse := mustReportQuantity(t, report, "eclipse_duration_s")
	if eclipse.SchemeA != "0.000000" {
		t.Fatalf("报告里晨昏轨地影 = %s", eclipse.SchemeA)
	}
	if eclipse.SchemeB == "0.000000" || eclipse.SchemeB == "missing" {
		t.Fatalf("报告里上午轨地影应大于 0: %#v", eclipse)
	}

	md, err := FormatCompareReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# 方案对比报告",
		"scheme-6u-dd",
		"scheme-6u-am",
		"`simulated`",
		"`unverified`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
		"`eclipse_duration_s`",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}

	js, err := FormatCompareReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	again, err := FormatCompareReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if js != again {
		t.Fatal("JSON 两次输出不一致")
	}
	var decoded CompareReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Honesty.SatReq007 != "not_satisfied" || decoded.Honesty.StageF != "not_met" {
		t.Fatalf("JSON 边界 = %#v", decoded.Honesty)
	}
	if decoded.Honesty.OutputMarking != "simulated" || decoded.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("JSON 诚实标记 = %#v", decoded.Honesty)
	}

	assertDeterministicGLTF(t, dd)
	assertDeterministicGLTF(t, am)
}

func TestLiteratureSourceIsRejected(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-6u-dd.json")
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(raw), `"source": "assumed"`, `"source": "literature"`, 1)
	if _, err := schemejson.Decode([]byte(bad)); err == nil {
		t.Fatal("literature 不是方案合同接受的来源词，应当拒绝")
	}
}

func assertSixUHonesty(t *testing.T, s core.Scheme, id string, ltan float64) {
	t.Helper()
	if s.ID != id {
		t.Fatalf("方案编号 = %s，期望 %s", s.ID, id)
	}
	if s.ScientificStatus != "unverified" || s.OutputMarking != "simulated" {
		t.Fatalf("%s 标记 = %s %s", id, s.ScientificStatus, s.OutputMarking)
	}
	if s.Orbit.NodalLocalTimeH.Value != ltan || s.Orbit.NodalLocalTimeH.NodeKind != "ltan" {
		t.Fatalf("%s LTAN = %+v", id, s.Orbit.NodalLocalTimeH)
	}
	if !strings.Contains(s.Note, "不是任何真实型号的飞行遥测") {
		t.Fatalf("%s 说明没有写明不是飞行遥测", id)
	}
	if s.Orbit.AltitudeM.Source != core.SourceAssumed || s.Orbit.NodalLocalTimeH.Source != core.SourceAssumed {
		t.Fatalf("%s 轨道来源不是 assumed", id)
	}
	if s.Assumptions.Battery.EnergyCapacityJ.Source != core.SourceAssumed {
		t.Fatalf("%s 电池来源不是 assumed", id)
	}
	for i, array := range s.SolarArrays {
		if array.Source != core.SourceAssumed {
			t.Fatalf("%s solar_arrays[%d] 来源 = %s", id, i, array.Source)
		}
	}
	for i, rad := range s.Radiators {
		if rad.Source != core.SourceAssumed {
			t.Fatalf("%s radiators[%d] 来源 = %s", id, i, rad.Source)
		}
	}
}

func assertDeterministicGLTF(t *testing.T, s core.Scheme) {
	t.Helper()
	first, id1, err := gltf.Bytes(s)
	if err != nil {
		t.Fatal(err)
	}
	second, id2, err := gltf.Bytes(s)
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 || !bytes.Equal(first, second) {
		t.Fatalf("%s 的 glTF 不是确定性导出", s.ID)
	}
	want, _, err := core.Identity(s)
	if err != nil {
		t.Fatal(err)
	}
	if id1 != want {
		t.Fatalf("%s 导出身份 %s，方案身份 %s", s.ID, id1, want)
	}
	var doc map[string]any
	if err := json.Unmarshal(first, &doc); err != nil {
		t.Fatal(err)
	}
	extras := doc["asset"].(map[string]any)["extras"].(map[string]any)
	if extras["scientific_status"] != "unverified" || extras["output_marking"] != "simulated" {
		t.Fatalf("%s glTF 元数据 = %#v", s.ID, extras)
	}
	if extras["geometry_authority"] != "parametric_scheme" {
		t.Fatalf("%s 几何权威 = %v", s.ID, extras["geometry_authority"])
	}
}
