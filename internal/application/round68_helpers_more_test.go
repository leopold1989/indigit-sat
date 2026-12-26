package application

import (
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestRound68HelpersRejectAlignedRowsPathsAndCaseGates(t *testing.T) {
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

	extraRight := append([]Marked(nil), b.Values...)
	extraRight = append(extraRight, Marked{Name: "only_on_b", Unit: "1", Marking: "simulated", Present: true, Value: 1})
	if _, err := zipRows(a.Values, extraRight); err == nil || !strings.Contains(err.Error(), "只在一侧") {
		t.Fatalf("只在右侧的输出行应拒绝: %v", err)
	}

	unitDrift := append([]ledger.Term(nil), b.Ledger.Terms...)
	renamed := append([]ledger.Term(nil), a.Ledger.Terms...)
	renamed[0].Name = "zzz_left_only_name"
	unitDrift[0].Unit = "K"
	if renamed[0].Unit == "K" {
		unitDrift[0].Unit = "W"
	}
	if _, err := zipLedger(renamed, unitDrift); err == nil {
		t.Fatal("对不齐且单位漂移的账本应拒绝")
	}

	markA := a.Ledger.Terms[0]
	markB := markA
	markB.Marking = "assumed"
	row := ledgerRow(markA, markB)
	if row.Marking != "a:"+markA.Marking+",b:assumed" {
		t.Fatalf("账本标记合并 = %s", row.Marking)
	}

	if err := validateTradePackRelPath("foo/../../etc/passwd"); err == nil || !strings.Contains(err.Error(), "路径穿越") {
		t.Fatalf("含 .. 的路径应拒绝: %v", err)
	}
	if err := validateTradePackRelPath("foo/../bar"); err == nil || !strings.Contains(err.Error(), "路径穿越") {
		t.Fatalf("清洗后的穿越路径应拒绝: %v", err)
	}
	if err := validateTradePackRelPath("./compare.md"); err != nil {
		t.Fatalf("可清洗的相对路径应接受: %v", err)
	}

	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	extra := ValidateSchemeBytes(append(append([]byte{}, raw...), []byte("\n{}")...))
	if extra.OK || len(extra.Errors) == 0 || extra.Errors[0].Reason != "JSON 含有多余内容" {
		t.Fatalf("多余 JSON 诊断 = %#v", extra)
	}
	badJSON := ValidateSchemeBytes([]byte("{"))
	if badJSON.OK || len(badJSON.Errors) == 0 {
		t.Fatalf("残缺 JSON 诊断 = %#v", badJSON)
	}

	accessA, err := accessjson.Load("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	accessB, err := accessjson.Load("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}
	accessB.SchemeID = bScheme.ID
	accessB.Access.TargetOrbitAngleRad = accessA.Access.TargetOrbitAngleRad + 0.2
	if _, err := FormatCoverage([]CoverageInput{
		{Scheme: aScheme, SourceSHA256: aHash, Access: accessA},
		{Scheme: bScheme, SourceSHA256: bHash, Access: accessB},
	}); err == nil || !strings.Contains(err.Error(), "同一个假定区域") {
		t.Fatalf("不同假定区域应拒绝覆盖报告: %v", err)
	}

	scheme := cloneScheme(aScheme)
	scheme.Radiators[0].LengthUnit = "km"
	if err := setRadiatorWidth(&scheme, CaseFactorRecord{Factor: FactorRadiatorArea, Path: "radiators[0].width_m", Unit: "m", Value: 0.4}); err == nil || !strings.Contains(err.Error(), "必须是 m") {
		t.Fatalf("散热面长度单位错误应拒绝: %v", err)
	}
	scheme = cloneScheme(aScheme)
	scheme.SolarArrays[0].Source = core.SourceMeasured
	if err := setSharedArray(&scheme, CaseFactorRecord{Factor: FactorArrayArea, Path: ArrayWidthPath, Unit: "m", Value: 0.8}, func(a core.SolarArray) float64 { return a.WidthM }, func(a *core.SolarArray, v float64) { a.WidthM = v }); err == nil || !strings.Contains(err.Error(), "不是 assumed") {
		t.Fatalf("非 assumed 帆板应拒绝: %v", err)
	}
	scheme = cloneScheme(aScheme)
	scheme.SolarArrays[1].LengthUnit = "km"
	if err := setSharedArray(&scheme, CaseFactorRecord{Factor: FactorArrayArea, Path: ArrayWidthPath, Unit: "m", Value: 0.8}, func(a core.SolarArray) float64 { return a.WidthM }, func(a *core.SolarArray, v float64) { a.WidthM = v }); err == nil || !strings.Contains(err.Error(), "必须是 m") {
		t.Fatalf("帆板长度单位错误应拒绝: %v", err)
	}
	scheme = cloneScheme(aScheme)
	if err := setSharedArray(&scheme, CaseFactorRecord{Factor: FactorArrayArea, Path: ArrayWidthPath, Unit: "m", Value: scheme.SolarArrays[0].WidthM}, func(a core.SolarArray) float64 { return a.WidthM }, func(a *core.SolarArray, v float64) { a.WidthM = v }); err == nil || !strings.Contains(err.Error(), "与初态相同") {
		t.Fatalf("共同宽度未变应拒绝: %v", err)
	}
	sunlitLoad := aScheme.Assumptions.SunlitLoadW.Value
	if err := applyAssumedLoadFactor(CaseFactorRecord{Path: SunlitLoadPath, Unit: "W", Value: sunlitLoad}, SunlitLoadPath, "路径不一致", &sunlitLoad, "W", core.SourceAssumed, &scheme.Assumptions.SunlitLoadW.Note, "note"); err == nil || !strings.Contains(err.Error(), "与初态相同") {
		t.Fatalf("负载未变应拒绝: %v", err)
	}

	if _, err := CompareDerived(aScheme, bScheme, aScheme, a, a, FactorLTAN); err == nil || !strings.Contains(err.Error(), "不是单因素") {
		t.Fatalf("方案差值不应通过单因素门: %v", err)
	}

	hottest, err := CompareAnalysisCase(aScheme, aHash, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	if err := requireTemperatureDirection(CaseColdest, hottest, -1, ledger.TemperatureNames()); err == nil || !strings.Contains(err.Error(), "降低至少 1 K") {
		t.Fatalf("升温对照不应通过降温门槛: %v", err)
	}

	unpoweredScheme, unpoweredHash := load(t, "../../configs/schemes/scheme-b.json")
	unpowered, err := CompareAnalysisCase(unpoweredScheme, unpoweredHash, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	derived, spec, err := ApplyAnalysisCase(unpoweredScheme, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	broken := unpowered
	broken.A.Values = append([]Marked(nil), unpowered.A.Values...)
	for i := range broken.A.Values {
		if broken.A.Values[i].Name == "illumination_sunlit_fraction" {
			broken.A.Values[i].Value = 1
		}
	}
	if err := requireUnpowered(unpoweredScheme, derived, broken); err == nil || !strings.Contains(err.Error(), "日照和地影") {
		t.Fatalf("整轨日照分数为 1 应拒绝: %v", err)
	}
	broken = unpowered
	broken.B.Auxiliary = append([]Marked(nil), unpowered.B.Auxiliary...)
	for i := range broken.B.Auxiliary {
		if broken.B.Auxiliary[i].Name == "bus_load_w" {
			broken.B.Auxiliary[i].Value = 1
		}
	}
	if err := requireUnpowered(unpoweredScheme, derived, broken); err == nil || !strings.Contains(err.Error(), "bus_load_w") {
		t.Fatalf("非零合成负载应拒绝: %v", err)
	}
	broken = unpowered
	broken.Changed = []string{SunlitLoadPath}
	if err := requireUnpowered(unpoweredScheme, derived, broken); err == nil || !strings.Contains(err.Error(), "只能改") {
		t.Fatalf("少改一项负载应拒绝: %v", err)
	}
	if err := publishCase(AnalysisCase{ID: "no-such"}, unpoweredScheme, derived, unpowered); err == nil || !strings.Contains(err.Error(), "未知工况") {
		t.Fatalf("未知工况发表应拒绝: %v", err)
	}
	if spec.ID != CaseUnpowered {
		t.Fatalf("整轨断电工况编号 = %s", spec.ID)
	}

	original := builtinCases
	t.Cleanup(func() { builtinCases = original })
	mildAlbedo := aScheme.Assumptions.Albedo.Value + 0.01
	if mildAlbedo == aScheme.Assumptions.Albedo.Value {
		t.Fatal("反照率微调必须不同于初态")
	}
	mild := original[1]
	mild.Factors = []CaseFactorRecord{
		assumedCaseFactor(FactorAlbedo, AlbedoPath, mildAlbedo, "1"),
	}
	builtinCases = []AnalysisCase{original[0], mild, original[2]}
	if _, err := CompareAnalysisCase(aScheme, aHash, CaseColdest); err == nil || !strings.Contains(err.Error(), "降低至少 1 K") {
		t.Fatalf("降温不足 1 K 的工况应拒绝发表: %v", err)
	}
}
