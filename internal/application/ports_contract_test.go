package application

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/kernel"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

const (
	stubSunlitFraction      = 0.600000
	stubEclipseFraction     = 0.400000
	stubPeriodS             = 5000.0
	stubEclipseHalfAngleRad = 0.400000
	stubBetaRad             = 0.200000
	stubBodyLowK            = 211.111000
	stubBodyHighK           = 222.222000
	stubArrayLowK           = 233.333000
	stubArrayHighK          = 244.444000
	stubArraySampleK        = 300.000000
	stubGenerationW         = 100.000000
	stubBusLoadW            = 10.000000
	stubPowerMarginW        = 90.000000
)

var (
	errStubIllumination = errors.New("stub illumination failed")
	errStubThermal      = errors.New("stub thermal failed")
	errStubLedger       = errors.New("stub ledger failed")
)

type portCallLog struct {
	mu    sync.Mutex
	calls []string
}

func (l *portCallLog) add(name string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls = append(l.calls, name)
}

func (l *portCallLog) snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]string, len(l.calls))
	copy(out, l.calls)
	return out
}

type stubIllumination struct {
	log      *portCallLog
	estimate environment.Estimate
	err      error
	inputs   []environment.Inputs
}

func (s *stubIllumination) ID() string   { return "stub.illumination" }
func (s *stubIllumination) Role() string { return kernel.RoleAuthoritative }

func (s *stubIllumination) Evaluate(in environment.Inputs) (environment.Estimate, error) {
	if s.log != nil {
		s.log.add("illumination.Evaluate")
	}
	s.inputs = append(s.inputs, in)
	if s.err != nil {
		return environment.Estimate{}, s.err
	}
	return s.estimate, nil
}

type stubThermal struct {
	log      *portCallLog
	nodes    thermal.Nodes
	sampleK  float64
	err      error
	arrayErr error
	steady   []thermal.Request
	samples  []thermal.Request
}

func (s *stubThermal) ID() string   { return "stub.thermal" }
func (s *stubThermal) Role() string { return kernel.RoleAuthoritative }

func (s *stubThermal) Steady(in thermal.Request) (thermal.Nodes, error) {
	if s.log != nil {
		s.log.add(fmt.Sprintf("thermal.Steady:%d", in.Samples))
	}
	s.steady = append(s.steady, in)
	if s.err != nil {
		return thermal.Nodes{}, s.err
	}
	return s.nodes, nil
}

func (s *stubThermal) ArraySamples(in thermal.Request) ([]thermal.SampleTemperature, error) {
	if s.log != nil {
		s.log.add(fmt.Sprintf("thermal.ArraySamples:%d", in.Samples))
	}
	s.samples = append(s.samples, in)
	if s.arrayErr != nil {
		return nil, s.arrayErr
	}
	if s.err != nil {
		return nil, s.err
	}
	out := make([]thermal.SampleTemperature, in.Samples)
	for i := range out {
		out[i] = thermal.SampleTemperature{K: s.sampleK, Present: true}
	}
	return out, nil
}

type stubLedger struct {
	log    *portCallLog
	err    error
	inputs []ledger.Inputs
}

func (s *stubLedger) ID() string   { return "stub.ledger" }
func (s *stubLedger) Role() string { return kernel.RoleAuthoritative }

func (s *stubLedger) Compose(in ledger.Inputs) (ledger.Ledger, error) {
	if s.log != nil {
		s.log.add("ledger.Compose")
	}
	s.inputs = append(s.inputs, in)
	if s.err != nil {
		return ledger.Ledger{}, s.err
	}
	return stubLedgerFromInputs(in), nil
}

func stubEstimate() environment.Estimate {
	return environment.Estimate{
		SemiMajorAxisM:      6878137,
		PeriodS:             stubPeriodS,
		InclinationRad:      1.7,
		BetaRad:             stubBetaRad,
		EclipseHalfAngleRad: stubEclipseHalfAngleRad,
		EclipseFraction:     stubEclipseFraction,
		SunlitFraction:      stubSunlitFraction,
	}
}

func stubNodes() thermal.Nodes {
	return thermal.Nodes{
		Body: thermal.Envelope{
			LowK: stubBodyLowK, HighK: stubBodyHighK, LowPresent: true, HighPresent: true,
		},
		Array: thermal.Envelope{
			LowK: stubArrayLowK, HighK: stubArrayHighK, LowPresent: true, HighPresent: true,
		},
	}
}

func stubLedgerFromInputs(in ledger.Inputs) ledger.Ledger {
	return ledger.Ledger{
		Terms: []ledger.Term{
			{Name: "illumination_sunlit_fraction", Unit: "1", Role: ledger.RoleContext, Sign: ledger.SignNotInPowerTotal, Owner: "environment", Marking: core.OutputMarkingSimulated, Value: in.SunlitFraction, Present: true},
			{Name: "eclipse_duration_s", Unit: "s", Role: ledger.RoleContext, Sign: ledger.SignNotInPowerTotal, Owner: "environment", Marking: core.OutputMarkingSimulated, Value: in.EclipseDurationS, Present: true},
			{Name: "array_generation_w", Unit: "W", Role: ledger.RolePowerPort, Sign: ledger.SignPositiveSupply, Owner: "solar_arrays", Marking: core.OutputMarkingSimulated, Value: stubGenerationW, Present: true},
			{Name: "bus_load_w", Unit: "W", Role: ledger.RolePowerPort, Sign: ledger.SignNegativeDraw, Owner: ledger.OwnerComposedBusLoad, Marking: core.OutputMarkingSimulated, Value: -stubBusLoadW, Present: true},
			{Name: "power_margin_w", Unit: "W", Role: ledger.RoleSystemTotal, Sign: ledger.SignSumOfPowerPorts, Owner: "ledger", Marking: core.OutputMarkingSimulated, Value: stubPowerMarginW, Present: true},
			{Name: ledger.NameBodyTemperatureLow, Unit: "K", Role: ledger.RoleThermal, Sign: ledger.SignNotInPowerTotal, Owner: ledger.OwnerBodyNode, Marking: core.OutputMarkingSimulated, Value: in.BodyTemperatureLowK, Present: in.BodyTemperatureLowPresent},
			{Name: ledger.NameBodyTemperatureHigh, Unit: "K", Role: ledger.RoleThermal, Sign: ledger.SignNotInPowerTotal, Owner: ledger.OwnerBodyNode, Marking: core.OutputMarkingSimulated, Value: in.BodyTemperatureHighK, Present: in.BodyTemperatureHighPresent},
			{Name: ledger.NameArrayTemperatureLow, Unit: "K", Role: ledger.RoleThermal, Sign: ledger.SignNotInPowerTotal, Owner: ledger.OwnerArrayNode, Marking: core.OutputMarkingSimulated, Value: in.ArrayTemperatureLowK, Present: in.ArrayTemperatureLowPresent},
			{Name: ledger.NameArrayTemperatureHigh, Unit: "K", Role: ledger.RoleThermal, Sign: ledger.SignNotInPowerTotal, Owner: ledger.OwnerArrayNode, Marking: core.OutputMarkingSimulated, Value: in.ArrayTemperatureHighK, Present: in.ArrayTemperatureHighPresent},
		},
		PowerTotalW:       stubPowerMarginW,
		PowerTotalPresent: true,
	}
}

func successfulStubPorts(log *portCallLog) (Ports, *stubIllumination, *stubThermal, *stubLedger) {
	light := &stubIllumination{log: log, estimate: stubEstimate()}
	heat := &stubThermal{log: log, nodes: stubNodes(), sampleK: stubArraySampleK}
	book := &stubLedger{log: log}
	return Ports{Illumination: light, Thermal: heat, Ledger: book}, light, heat, book
}

func TestDefaultPortsMatchPublishedRunAndSweep(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	if ports.Illumination.ID() != kernel.IlluminationID || ports.Thermal.ID() != kernel.ThermalEnvelopeID || ports.Ledger.ID() != kernel.PowerLedgerID {
		t.Fatalf("默认端口标识 %s %s %s", ports.Illumination.ID(), ports.Thermal.ID(), ports.Ledger.ID())
	}
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	want, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunWithPorts(scheme, hash, ports)
	if err != nil {
		t.Fatal(err)
	}
	if FormatRun(want) != FormatRun(got) {
		t.Fatal("RunWithPorts 使用默认端口时与 Run 的输出不一致")
	}
	if got.FrozenIdentity != schemeAIdentity {
		t.Fatalf("方案 A 冻结身份 = %s", got.FrozenIdentity)
	}

	params := SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamLTANHours,
		From:         6,
		To:           7.5,
		Step:         1.5,
	}
	wantSweep, err := RunSweep(params)
	if err != nil {
		t.Fatal(err)
	}
	gotSweep, err := RunSweepWithPorts(params, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatSweepReportJSON(wantSweep)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatSweepReportJSON(gotSweep)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("RunSweepWithPorts 使用默认端口时与 RunSweep 的输出不一致")
	}

	gridParams := SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         550000,
		XSteps:       2,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         7.5,
		YSteps:       2,
	}
	wantGrid, err := RunSweepGrid(gridParams)
	if err != nil {
		t.Fatal(err)
	}
	gotGrid, err := RunSweepGridWithPorts(gridParams, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantGridJSON, err := FormatSweepGridReportJSON(wantGrid)
	if err != nil {
		t.Fatal(err)
	}
	gotGridJSON, err := FormatSweepGridReportJSON(gotGrid)
	if err != nil {
		t.Fatal(err)
	}
	if wantGridJSON != gotGridJSON {
		t.Fatal("RunSweepGridWithPorts 使用默认端口时与 RunSweepGrid 的输出不一致")
	}
}

func TestStubPortsAssembleDeterministicResultWithoutDefaultSolvers(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	log := &portCallLog{}
	ports, light, heat, book := successfulStubPorts(log)

	result, err := RunWithPorts(scheme, hash, ports)
	if err != nil {
		t.Fatal(err)
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		t.Fatal(err)
	}
	if result.FrozenIdentity != identity || result.FrozenIdentity != schemeAIdentity {
		t.Fatalf("冻结身份 = %s，方案身份 = %s", result.FrozenIdentity, identity)
	}
	if result.ScientificStatus != "unverified" || result.OutputMarking != "simulated" {
		t.Fatalf("状态 %s %s", result.ScientificStatus, result.OutputMarking)
	}

	wantCalls := []string{"illumination.Evaluate", "thermal.Steady:360", "thermal.Steady:720", "ledger.Compose"}
	gotCalls := log.snapshot()
	if fmt.Sprint(gotCalls) != fmt.Sprint(wantCalls) {
		t.Fatalf("调用顺序 = %v，期望 %v", gotCalls, wantCalls)
	}
	if len(light.inputs) != 1 {
		t.Fatalf("光照调用次数 = %d", len(light.inputs))
	}
	if light.inputs[0] != illuminationInputs(scheme) {
		t.Fatalf("光照入参未按方案转发: %+v", light.inputs[0])
	}
	if len(heat.samples) != 0 {
		t.Fatal("常效率方案不应读取帆板样本温度")
	}
	if len(heat.steady) != 2 {
		t.Fatalf("热包络调用次数 = %d", len(heat.steady))
	}
	if heat.steady[0].Estimate != stubEstimate() || heat.steady[1].Estimate != stubEstimate() {
		t.Fatal("热包络没有收到光照桩的估算")
	}
	if heat.steady[0].Samples != environment.SamplesPerOrbit || heat.steady[1].Samples != environment.RefinementSamplesPerOrbit {
		t.Fatalf("热包络样本数 = %d %d", heat.steady[0].Samples, heat.steady[1].Samples)
	}
	if heat.steady[0].Solar != scheme.Assumptions.SolarConstantWM2.Value {
		t.Fatalf("热包络太阳常数 = %g", heat.steady[0].Solar)
	}
	if heat.steady[0].Pointing != scheme.Assumptions.ArrayPointing.Mode {
		t.Fatalf("热包络指向 = %s", heat.steady[0].Pointing)
	}
	if len(book.inputs) != 1 {
		t.Fatalf("账本调用次数 = %d", len(book.inputs))
	}
	in := book.inputs[0]
	if in.SunlitFraction != stubSunlitFraction {
		t.Fatalf("账本日照分数 = %g", in.SunlitFraction)
	}
	if in.EclipseDurationS != stubEclipseFraction*stubPeriodS {
		t.Fatalf("账本地影时长 = %g", in.EclipseDurationS)
	}
	if in.BodyTemperatureLowK != stubBodyLowK || in.ArrayTemperatureHighK != stubArrayHighK {
		t.Fatalf("账本温度未转发热包络桩: %+v", in)
	}
	if !in.BodyTemperatureLowPresent || !in.ArrayTemperatureHighPresent {
		t.Fatal("账本温度在场标记未转发")
	}

	if cell(true, mustRow(t, result.Values, "illumination_sunlit_fraction")) != "0.600000" {
		t.Fatal("发表日照分数没有采用光照桩")
	}
	if cell(true, mustRow(t, result.Values, "eclipse_duration_s")) != "2000.000000" {
		t.Fatal("发表地影时长没有采用光照桩")
	}
	if cell(true, mustRow(t, result.Values, ledger.NameBodyTemperatureLow)) != "211.111000" || cell(true, mustRow(t, result.Values, ledger.NameArrayTemperatureHigh)) != "244.444000" {
		t.Fatal("发表温度没有采用热包络桩")
	}
	if cell(true, mustRow(t, result.Values, "power_margin_w")) != "90.000000" {
		t.Fatal("发表功率裕度没有采用账本桩")
	}
	if result.Ledger.PowerTotalW != stubPowerMarginW {
		t.Fatalf("账本合计 = %g", result.Ledger.PowerTotalW)
	}

	again, err := RunWithPorts(scheme, hash, mustSuccessfulStubPorts())
	if err != nil {
		t.Fatal(err)
	}
	if FormatRun(result) != FormatRun(again) {
		t.Fatal("同一组桩的两次组装结果不一致")
	}

	published, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	if cell(true, mustRow(t, published.Values, "illumination_sunlit_fraction")) == "0.600000" {
		t.Fatal("发表路径不应采用光照桩的日照分数")
	}
	if published.FrozenIdentity != result.FrozenIdentity {
		t.Fatal("桩替换改变了冻结身份")
	}
}

func TestStubPortsCallArraySamplesWhenEfficiencyReadsTemperature(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-array-efficiency-temperature-coeff.json")
	log := &portCallLog{}
	ports, _, heat, _ := successfulStubPorts(log)
	result, err := RunWithPorts(scheme, hash, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantCalls := []string{
		"illumination.Evaluate",
		"thermal.ArraySamples:360",
		"thermal.ArraySamples:720",
		"thermal.Steady:360",
		"thermal.Steady:720",
		"ledger.Compose",
	}
	gotCalls := log.snapshot()
	if fmt.Sprint(gotCalls) != fmt.Sprint(wantCalls) {
		t.Fatalf("调用顺序 = %v，期望 %v", gotCalls, wantCalls)
	}
	if len(heat.samples) != 2 || heat.samples[0].Estimate != stubEstimate() || heat.samples[1].Samples != environment.RefinementSamplesPerOrbit {
		t.Fatal("帆板样本温度入参未按光照桩和细化样本转发")
	}
	if result.FrozenIdentity == "" || result.FrozenIdentity == schemeAIdentity {
		t.Fatal("效率温度系数方案的冻结身份应不同于方案 A，且必须算出")
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		t.Fatal(err)
	}
	if result.FrozenIdentity != identity {
		t.Fatalf("冻结身份 = %s", result.FrozenIdentity)
	}
}

func TestRunSweepWithPortsCopiesStubPublishedValues(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports := mustSuccessfulStubPorts()
	report, err := RunSweepWithPorts(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamLTANHours,
		From:         6,
		To:           7.5,
		Step:         1.5,
	}, ports)
	if err != nil {
		t.Fatal(err)
	}
	if report.PointCount != 2 || len(report.Points) != 2 {
		t.Fatalf("点数 = %d", report.PointCount)
	}
	if report.BaselineFrozenIdentity != "sha256:"+schemeAIdentity {
		t.Fatalf("基线冻结身份 = %s", report.BaselineFrozenIdentity)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
	for _, point := range report.Points {
		if point.IlluminationSunlitFraction != "0.600000" {
			t.Fatalf("扫频日照分数 = %s", point.IlluminationSunlitFraction)
		}
		if point.EclipseDurationS != "2000.000000" {
			t.Fatalf("扫频地影时长 = %s", point.EclipseDurationS)
		}
		if point.PowerMarginW != "90.000000" {
			t.Fatalf("扫频功率裕度 = %s", point.PowerMarginW)
		}
		if point.FrozenIdentity == "" {
			t.Fatal("扫频点缺少冻结身份")
		}
	}
	if report.Points[0].FrozenIdentity == report.Points[1].FrozenIdentity {
		t.Fatal("不同 LTAN 的扫频点应有不同冻结身份")
	}
}

func TestRunSweepGridWithPortsCopiesStubPublishedValues(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports := mustSuccessfulStubPorts()
	report, err := RunSweepGridWithPorts(SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         550000,
		XSteps:       2,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         7.5,
		YSteps:       2,
	}, ports)
	if err != nil {
		t.Fatal(err)
	}
	if report.PointCount != 4 || len(report.Points) != 4 {
		t.Fatalf("点数 = %d", report.PointCount)
	}
	if report.BaselineFrozenIdentity != "sha256:"+schemeAIdentity {
		t.Fatalf("基线冻结身份 = %s", report.BaselineFrozenIdentity)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
	for _, point := range report.Points {
		if point.IlluminationSunlitFraction != "0.600000" {
			t.Fatalf("网格日照分数 = %s", point.IlluminationSunlitFraction)
		}
		if point.EclipseDurationS != "2000.000000" {
			t.Fatalf("网格地影时长 = %s", point.EclipseDurationS)
		}
		if point.PowerMarginW != "90.000000" {
			t.Fatalf("网格功率裕度 = %s", point.PowerMarginW)
		}
		if point.FrozenIdentity == "" {
			t.Fatal("网格点缺少冻结身份")
		}
	}
	if report.Points[0].FrozenIdentity == report.Points[1].FrozenIdentity {
		t.Fatal("不同高度的网格点应有不同冻结身份")
	}
}

func mustSuccessfulStubPorts() Ports {
	ports, _, _, _ := successfulStubPorts(nil)
	return ports
}
