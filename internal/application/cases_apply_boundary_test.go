package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestApplyCaseFactorRejectsUnknownPathUnitAndUnchangedValues(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	scheme := cloneScheme(base)

	if err := applyCaseFactor(&scheme, CaseFactorRecord{Factor: "not-a-factor", Path: "x", Unit: "1", Value: 1, Source: core.SourceAssumed}); err == nil || !strings.Contains(err.Error(), "不是已授权因素") {
		t.Fatalf("未知因素应拒绝: %v", err)
	}
	if err := applyCaseFactor(&scheme, CaseFactorRecord{Factor: FactorAlbedo, Path: AlbedoPath, Unit: "1", Value: math.NaN(), Source: core.SourceAssumed}); err == nil || !strings.Contains(err.Error(), "有限数") {
		t.Fatalf("非有限假定值应拒绝: %v", err)
	}
	if err := applyCaseFactor(&scheme, CaseFactorRecord{Factor: FactorArrayArea, Path: "solar_arrays[0].width_m", Unit: "m", Value: 0.8, Source: core.SourceAssumed}); err == nil || !strings.Contains(err.Error(), "路径或单位") {
		t.Fatalf("错误路径应拒绝: %v", err)
	}
	if err := applyCaseFactor(&scheme, CaseFactorRecord{Factor: FactorAlbedo, Path: EarthIRPath, Unit: "1", Value: 0.5, Source: core.SourceAssumed}); err == nil || !strings.Contains(err.Error(), "路径与授权的反照率不一致") {
		t.Fatalf("反照率路径错配应拒绝: %v", err)
	}
	if err := applyCaseFactor(&scheme, CaseFactorRecord{Factor: FactorSunlitLoad, Path: SunlitLoadPath, Unit: "kW", Value: 40, Source: core.SourceAssumed}); err == nil || !strings.Contains(err.Error(), "路径或单位") {
		t.Fatalf("日照负载单位错配应拒绝: %v", err)
	}

	noRad := cloneScheme(base)
	noRad.Radiators = nil
	if err := setRadiatorWidth(&noRad, CaseFactorRecord{Factor: FactorRadiatorArea, Path: "radiators[0].width_m", Unit: "m", Value: 0.4}); err == nil || !strings.Contains(err.Error(), "没有散热面") {
		t.Fatalf("没有散热面应拒绝: %v", err)
	}
	measured := cloneScheme(base)
	measured.Radiators[0].Source = core.SourceMeasured
	if err := setRadiatorFloat(&measured, CaseFactorRecord{Factor: FactorRadiatorEmissivity, Path: RadiatorEmissivityPath, Unit: "1", Value: 0.5}, func(r core.Radiator) float64 { return r.IREmissivity }, func(r *core.Radiator, v float64) { r.IREmissivity = v }); err == nil || !strings.Contains(err.Error(), "不是 assumed") {
		t.Fatalf("非 assumed 散热面应拒绝: %v", err)
	}
	if err := setRadiatorFloat(&scheme, CaseFactorRecord{Factor: FactorRadiatorEmissivity, Path: RadiatorEmissivityPath, Unit: "W", Value: 0.5}, func(r core.Radiator) float64 { return r.IREmissivity }, func(r *core.Radiator, v float64) { r.IREmissivity = v }); err == nil || !strings.Contains(err.Error(), "单位必须是 1") {
		t.Fatalf("发射率单位错误应拒绝: %v", err)
	}
	if err := setRadiatorWidth(&scheme, CaseFactorRecord{Factor: FactorRadiatorArea, Path: "radiators[0].width_m", Unit: "m", Value: scheme.Radiators[0].WidthM}); err == nil || !strings.Contains(err.Error(), "与初态相同") {
		t.Fatalf("宽度未变应拒绝: %v", err)
	}

	noArray := cloneScheme(base)
	noArray.SolarArrays = nil
	if err := setSharedArray(&noArray, CaseFactorRecord{Factor: FactorArrayArea, Path: ArrayWidthPath, Unit: "m", Value: 0.8}, func(a core.SolarArray) float64 { return a.WidthM }, func(a *core.SolarArray, v float64) { a.WidthM = v }); err == nil || !strings.Contains(err.Error(), "没有帆板") {
		t.Fatalf("没有帆板应拒绝: %v", err)
	}
	unequal := cloneScheme(base)
	unequal.SolarArrays[1].WidthM = 0.9
	if err := setSharedArray(&unequal, CaseFactorRecord{Factor: FactorArrayArea, Path: ArrayWidthPath, Unit: "m", Value: 0.8}, func(a core.SolarArray) float64 { return a.WidthM }, func(a *core.SolarArray, v float64) { a.WidthM = v }); err == nil || !strings.Contains(err.Error(), "各翼不相同") {
		t.Fatalf("各翼宽度不同应拒绝: %v", err)
	}

	q := base.Assumptions.Albedo
	q.Source = core.SourceMeasured
	if err := setAssumedQuantity(AlbedoPath, &q, CaseFactorRecord{Unit: "1", Value: 0.5}); err == nil || !strings.Contains(err.Error(), "来源不是 assumed") {
		t.Fatalf("非 assumed 反照率应拒绝: %v", err)
	}
	q = base.Assumptions.Albedo
	if err := setAssumedQuantity(AlbedoPath, &q, CaseFactorRecord{Unit: "W", Value: 0.5}); err == nil || !strings.Contains(err.Error(), "单位与工况不一致") {
		t.Fatalf("反照率单位错配应拒绝: %v", err)
	}
	if err := setAssumedQuantity(AlbedoPath, &q, CaseFactorRecord{Unit: "1", Value: q.Value}); err == nil || !strings.Contains(err.Error(), "与初态相同") {
		t.Fatalf("反照率未变应拒绝: %v", err)
	}
}

func TestPublishCaseRejectsUnknownAndBrokenDirections(t *testing.T) {
	if err := publishCase(AnalysisCase{ID: "unknown"}, core.Scheme{}, core.Scheme{}, Comparison{}); err == nil || !strings.Contains(err.Error(), "未知工况") {
		t.Fatalf("未知工况应拒绝: %v", err)
	}

	hottest, err := CompareAnalysisCase(mustLoadScheme(t, "../../configs/schemes/scheme-a.json"), mustLoadHash(t, "../../configs/schemes/scheme-a.json"), CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	if hottest.A.OutputMarking != "simulated" || hottest.A.ScientificStatus != "unverified" {
		t.Fatalf("工况标记 = %s %s", hottest.A.OutputMarking, hottest.A.ScientificStatus)
	}
	if err := requireTemperatureDirection(CaseHottest, dropComparisonRow(hottest, ledger.NameBodyTemperatureLow), 1, ledger.BodyTemperatureNames()); err == nil || !strings.Contains(err.Error(), "没有可发表的差值") {
		t.Fatalf("缺少温度差应拒绝: %v", err)
	}
	cooled := setComparisonDiff(hottest, ledger.NameBodyTemperatureHigh, -2)
	if err := requireTemperatureDirection(CaseHottest, cooled, 1, ledger.BodyTemperatureNames()); err == nil || !strings.Contains(err.Error(), "升高至少 1 K") {
		t.Fatalf("最热工况降温应拒绝: %v", err)
	}

	baseB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	unpowered, err := CompareAnalysisCase(baseB, hashB, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	derived, _, err := ApplyAnalysisCase(baseB, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	if err := requireUnpowered(baseB, derived, unpowered); err != nil {
		t.Fatalf("已发表整轨断电应通过: %v", err)
	}
	noEclipse := cloneComparison(unpowered)
	noEclipse.A.Values = append([]Marked(nil), unpowered.A.Values...)
	for i := range noEclipse.A.Values {
		if noEclipse.A.Values[i].Name == "eclipse_duration_s" {
			noEclipse.A.Values[i].Value = 0
		}
	}
	if err := requireUnpowered(baseB, derived, noEclipse); err == nil || !strings.Contains(err.Error(), "地影时长必须大于 0") {
		t.Fatalf("无地影初态应拒绝: %v", err)
	}
	stillLoaded := derived
	stillLoaded.Assumptions.SunlitLoadW.Value = 10
	if err := requireUnpowered(baseB, stillLoaded, unpowered); err == nil || !strings.Contains(err.Error(), "两段负载必须是 0 W") {
		t.Fatalf("派生负载未清零应拒绝: %v", err)
	}
	alreadyZero := baseB
	alreadyZero.Assumptions.SunlitLoadW.Value = 0
	alreadyZero.Assumptions.EclipseLoadW.Value = 0
	if err := requireUnpowered(alreadyZero, derived, unpowered); err == nil || !strings.Contains(err.Error(), "初态负载已经是 0 W") {
		t.Fatalf("初态已断电应拒绝: %v", err)
	}
	movedGen := setComparisonDiff(unpowered, "array_generation_w", 1)
	if err := requireUnpowered(baseB, derived, movedGen); err == nil || !strings.Contains(err.Error(), "不应改动帆板发电") {
		t.Fatalf("发电被改应拒绝: %v", err)
	}
}

func mustLoadScheme(t *testing.T, path string) core.Scheme {
	t.Helper()
	scheme, _ := load(t, path)
	return scheme
}

func mustLoadHash(t *testing.T, path string) string {
	t.Helper()
	_, hash := load(t, path)
	return hash
}
