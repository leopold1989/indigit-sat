package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestRound68SweepGridRejectsOverflowAndEmptyArrays(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports := mustDefaultPorts(t)

	if _, err := sweepGrid(-math.MaxFloat64, math.MaxFloat64, 1); err == nil || !strings.Contains(err.Error(), "有限数") {
		t.Fatalf("from/to 差溢出应拒绝: %v", err)
	}
	if _, err := sweepGrid(0, math.MaxFloat64, math.SmallestNonzeroFloat64); err == nil {
		t.Fatal("过密步长应拒绝")
	}
	if _, err := sweepGrid(0, 100, 1); err == nil {
		t.Fatal("超过 50 个采样点应拒绝")
	}

	if _, err := RunSweepWithPorts(SweepParams{
		Scheme: scheme, SourceSHA256: hash, Param: SweepParamLTANHours,
		From: -math.MaxFloat64, To: math.MaxFloat64, Step: 1,
	}, ports); err == nil || !strings.Contains(err.Error(), "有限数") {
		t.Fatalf("扫频跨度溢出应拒绝: %v", err)
	}
	if _, err := RunSweepWithPorts(SweepParams{
		Scheme: scheme, SourceSHA256: hash, Param: SweepParamLTANHours,
		From: 0, To: math.MaxFloat64, Step: math.SmallestNonzeroFloat64,
	}, ports); err == nil {
		t.Fatal("扫频过密步长应拒绝")
	}

	if err := applySweepValue(&core.Scheme{}, SweepParamArrayCellEfficiency, 0.2); err == nil || !strings.Contains(err.Error(), "没有发电表面") {
		t.Fatalf("没有帆板时不能改共同电池效率: %v", err)
	}
	if err := applySweepValue(&scheme, "not_a_param", 1); err == nil {
		t.Fatal("未知扫频参数应拒绝")
	}
	if err := applySweepValue(&scheme, SweepParamAltitudeM, math.NaN()); err == nil {
		t.Fatal("非有限扫频值应拒绝")
	}

	if _, err := sweepGridAxisValues(-math.MaxFloat64, math.MaxFloat64, 3, "x"); err == nil || !strings.Contains(err.Error(), "有限数") {
		t.Fatalf("网格轴跨度溢出应拒绝: %v", err)
	}
	if _, err := sweepGridAxisValues(0, 1, 1, "y"); err == nil || !strings.Contains(err.Error(), "必须在") {
		t.Fatalf("网格轴步数 1 应拒绝: %v", err)
	}

	noArray := cloneScheme(scheme)
	noArray.SolarArrays = nil
	if err := core.Validate(noArray); err != nil {
		t.Fatalf("没有帆板的方案仍应通过校验: %v", err)
	}
	if _, err := RunSweepGridWithPorts(SweepGridParams{
		Scheme: noArray, SourceSHA256: hash,
		XParam: SweepParamArrayCellEfficiency, XMin: 0.2, XMax: 0.3, XSteps: 2,
		YParam: SweepParamLTANHours, YMin: 6, YMax: 10.5, YSteps: 2,
	}, ports); err == nil || !strings.Contains(err.Error(), "没有发电表面") {
		t.Fatalf("没有帆板的效率网格应拒绝: %v", err)
	}
}

func TestRound68NamedCaseAndFactorRejectOrbitWithoutSSO(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports := mustDefaultPorts(t)
	high := cloneScheme(scheme)
	high.Orbit.AltitudeM.Value = 1e7
	if err := core.Validate(high); err != nil {
		t.Fatalf("1e7 m 高度仍应通过校验: %v", err)
	}
	if _, err := Run(high, hash); err == nil {
		t.Fatal("1e7 m 高度应没有实数太阳同步倾角")
	}
	if _, err := CompareAnalysisCaseWithPorts(high, hash, CaseHottest, ports); err == nil {
		t.Fatal("没有太阳同步倾角的初态不应发表命名工况")
	}
	other := cloneScheme(high)
	other.Orbit.NodalLocalTimeH.Value = 13
	if _, err := CompareFactorWithPorts(high, other, hash, FactorLTAN, ports); err == nil {
		t.Fatal("没有太阳同步倾角的初态不应发表单因素对照")
	}
	if _, err := RunBatchCompareWithPorts([]BatchSchemeInput{
		{Scheme: scheme, SourceSHA256: hash, Label: "a"},
		{Scheme: high, SourceSHA256: hash, Label: "high"},
	}, ports); err == nil || !strings.Contains(err.Error(), "估算未完成") {
		t.Fatalf("批量权衡遇到无同步倾角方案应拒绝: %v", err)
	}

	if _, err := CompareAnalysisCase(scheme, hash, CaseHottest); err != nil {
		t.Fatal(err)
	}
	coldBase := cloneScheme(scheme)
	coldBase.Radiators[0].IREmissivity = 0.95
	coldBase.Radiators[0].WidthM = 1
	coldBase.Radiators[0].SolarAbsorptance = 0.05
	for i := range coldBase.SolarArrays {
		coldBase.SolarArrays[i].WidthM = 0.2
		coldBase.SolarArrays[i].CellEfficiency = 0.4
		coldBase.SolarArrays[i].PackingFactor = 0.7
		coldBase.SolarArrays[i].SolarAbsorptance = 0.6
		coldBase.SolarArrays[i].SubstrateSolarAbsorptance = 0.2
	}
	coldBase.Assumptions.Albedo.Value = 0.1
	coldBase.Assumptions.EarthIRWM2.Value = 100
	if err := core.Validate(coldBase); err != nil {
		t.Fatal(err)
	}
	coldHash, err := CanonicalSource(coldBase)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompareAnalysisCase(coldBase, coldHash, CaseColdest); err == nil {
		t.Fatal("已经接近最冷假定的初态不应再发表降温工况")
	}
}

func TestRound68ApplyAnalysisCaseRejectsBrokenBuiltinFactors(t *testing.T) {
	scheme, _ := load(t, "../../configs/schemes/scheme-a.json")
	original := builtinCases
	t.Cleanup(func() { builtinCases = original })

	dup := original[0]
	dup.Factors = append([]CaseFactorRecord(nil), original[0].Factors...)
	dup.Factors = append(dup.Factors, dup.Factors[0])
	builtinCases = []AnalysisCase{dup}
	if _, _, err := ApplyAnalysisCase(scheme, CaseHottest); err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("重复工况因素应拒绝: %v", err)
	}

	badSource := original[0]
	badSource.Factors = append([]CaseFactorRecord(nil), original[0].Factors...)
	badSource.Factors[0].Source = core.SourceMeasured
	builtinCases = []AnalysisCase{badSource}
	if _, _, err := ApplyAnalysisCase(scheme, CaseHottest); err == nil || !strings.Contains(err.Error(), "assumed") {
		t.Fatalf("非 assumed 工况因素应拒绝: %v", err)
	}

	badValue := original[0]
	badValue.Factors = append([]CaseFactorRecord(nil), original[0].Factors...)
	badValue.Factors[0].Value = 2
	builtinCases = []AnalysisCase{badValue}
	if _, _, err := ApplyAnalysisCase(scheme, CaseHottest); err == nil {
		t.Fatal("越界工况假定值应拒绝")
	}
}
