package application

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

func TestEachPortErrorStopsWithZeroResult(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	coeffScheme, coeffHash := load(t, "../../configs/schemes/scheme-array-efficiency-temperature-coeff.json")

	cases := []struct {
		name   string
		scheme core.Scheme
		hash   string
		ports  func(*portCallLog) Ports
		want   error
		after  []string
	}{
		{
			name:   "illumination",
			scheme: scheme,
			hash:   hash,
			ports: func(log *portCallLog) Ports {
				ports, light, _, _ := successfulStubPorts(log)
				light.err = errStubIllumination
				return ports
			},
			want:  errStubIllumination,
			after: []string{"illumination.Evaluate"},
		},
		{
			name:   "thermal-steady",
			scheme: scheme,
			hash:   hash,
			ports: func(log *portCallLog) Ports {
				ports, _, heat, _ := successfulStubPorts(log)
				heat.err = errStubThermal
				return ports
			},
			want:  errStubThermal,
			after: []string{"illumination.Evaluate", "thermal.Steady:360"},
		},
		{
			name:   "thermal-array-samples",
			scheme: coeffScheme,
			hash:   coeffHash,
			ports: func(log *portCallLog) Ports {
				ports, _, heat, _ := successfulStubPorts(log)
				heat.arrayErr = errStubThermal
				return ports
			},
			want:  errStubThermal,
			after: []string{"illumination.Evaluate", "thermal.ArraySamples:360"},
		},
		{
			name:   "ledger",
			scheme: scheme,
			hash:   hash,
			ports: func(log *portCallLog) Ports {
				ports, _, _, book := successfulStubPorts(log)
				book.err = errStubLedger
				return ports
			},
			want:  errStubLedger,
			after: []string{"illumination.Evaluate", "thermal.Steady:360", "thermal.Steady:720", "ledger.Compose"},
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			log := &portCallLog{}
			result, err := RunWithPorts(item.scheme, item.hash, item.ports(log))
			if !errors.Is(err, item.want) {
				t.Fatalf("错误 = %v，期望 %v", err, item.want)
			}
			assertZeroResult(t, result)
			if fmt.Sprint(log.snapshot()) != fmt.Sprint(item.after) {
				t.Fatalf("失败后仍继续调用: %v", log.snapshot())
			}
		})
	}

	t.Run("nil-illumination", func(t *testing.T) {
		ports := mustSuccessfulStubPorts()
		ports.Illumination = nil
		result, err := RunWithPorts(scheme, hash, ports)
		if err == nil {
			t.Fatal("空光照端口应拒绝")
		}
		assertZeroResult(t, result)
	})
	t.Run("nil-thermal", func(t *testing.T) {
		ports := mustSuccessfulStubPorts()
		ports.Thermal = nil
		result, err := RunWithPorts(scheme, hash, ports)
		if err == nil {
			t.Fatal("空热包络端口应拒绝")
		}
		assertZeroResult(t, result)
	})
	t.Run("nil-ledger", func(t *testing.T) {
		ports := mustSuccessfulStubPorts()
		ports.Ledger = nil
		result, err := RunWithPorts(scheme, hash, ports)
		if err == nil {
			t.Fatal("空账本端口应拒绝")
		}
		assertZeroResult(t, result)
	})
}

func TestRunSweepPortErrorReturnsZeroReport(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	params := SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamAltitudeM,
		From:         500000,
		To:           550000,
		Step:         50000,
	}

	ports, light, _, _ := successfulStubPorts(&portCallLog{})
	light.err = errStubIllumination
	report, err := RunSweepWithPorts(params, ports)
	if !errors.Is(err, errStubIllumination) {
		t.Fatalf("扫频错误 = %v", err)
	}
	assertZeroSweepReport(t, report)

	ports, _, heat, _ := successfulStubPorts(&portCallLog{})
	heat.err = errStubThermal
	report, err = RunSweepWithPorts(params, ports)
	if !errors.Is(err, errStubThermal) {
		t.Fatalf("扫频热包络错误 = %v", err)
	}
	assertZeroSweepReport(t, report)

	ports, _, _, book := successfulStubPorts(&portCallLog{})
	book.err = errStubLedger
	report, err = RunSweepWithPorts(params, ports)
	if !errors.Is(err, errStubLedger) {
		t.Fatalf("扫频账本错误 = %v", err)
	}
	assertZeroSweepReport(t, report)
}

func TestRunSweepGridPortErrorReturnsZeroReport(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	params := SweepGridParams{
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

	ports, light, _, _ := successfulStubPorts(&portCallLog{})
	light.err = errStubIllumination
	report, err := RunSweepGridWithPorts(params, ports)
	if !errors.Is(err, errStubIllumination) {
		t.Fatalf("二维网格错误 = %v", err)
	}
	assertZeroSweepGridReport(t, report)

	ports, _, heat, _ := successfulStubPorts(&portCallLog{})
	heat.err = errStubThermal
	report, err = RunSweepGridWithPorts(params, ports)
	if !errors.Is(err, errStubThermal) {
		t.Fatalf("二维网格热包络错误 = %v", err)
	}
	assertZeroSweepGridReport(t, report)

	ports, _, _, book := successfulStubPorts(&portCallLog{})
	book.err = errStubLedger
	report, err = RunSweepGridWithPorts(params, ports)
	if !errors.Is(err, errStubLedger) {
		t.Fatalf("二维网格账本错误 = %v", err)
	}
	assertZeroSweepGridReport(t, report)
}

func TestConcurrentRunAndSweepStayByteIdentical(t *testing.T) {
	schemes := []struct {
		path     string
		identity string
	}{
		{"../../configs/schemes/scheme-a.json", schemeAIdentity},
		{"../../configs/schemes/scheme-b.json", schemeBIdentity},
		{"../../configs/schemes/scheme-6u-dd.json", ""},
		{"../../configs/schemes/scheme-6u-am.json", ""},
	}

	type loaded struct {
		scheme   core.Scheme
		hash     string
		identity string
		runText  string
		sweepJS  string
	}
	baselines := make([]loaded, len(schemes))
	for i, item := range schemes {
		scheme, hash := load(t, item.path)
		identity, _, err := core.Identity(scheme)
		if err != nil {
			t.Fatal(err)
		}
		if item.identity != "" && identity != item.identity {
			t.Fatalf("%s 冻结身份 = %s", item.path, identity)
		}
		run, err := Run(scheme, hash)
		if err != nil {
			t.Fatal(err)
		}
		if run.FrozenIdentity != identity {
			t.Fatalf("%s 运行身份 = %s", item.path, run.FrozenIdentity)
		}
		sweep, err := RunSweep(SweepParams{
			Scheme:       scheme,
			SourceSHA256: hash,
			Param:        SweepParamLTANHours,
			From:         scheme.Orbit.NodalLocalTimeH.Value,
			To:           scheme.Orbit.NodalLocalTimeH.Value + 1.5,
			Step:         1.5,
		})
		if err != nil {
			t.Fatal(err)
		}
		js, err := FormatSweepReportJSON(sweep)
		if err != nil {
			t.Fatal(err)
		}
		baselines[i] = loaded{
			scheme:   scheme,
			hash:     hash,
			identity: identity,
			runText:  FormatRun(run),
			sweepJS:  js,
		}
	}

	const workers = 8
	var wg sync.WaitGroup
	errCh := make(chan error, workers*len(baselines)*2)
	for worker := 0; worker < workers; worker++ {
		for i := range baselines {
			wg.Add(1)
			go func(base loaded) {
				defer wg.Done()
				run, err := Run(base.scheme, base.hash)
				if err != nil {
					errCh <- err
					return
				}
				if run.FrozenIdentity != base.identity {
					errCh <- fmt.Errorf("并发运行改写冻结身份 %s", run.FrozenIdentity)
					return
				}
				if FormatRun(run) != base.runText {
					errCh <- fmt.Errorf("并发 Run 输出与基线不一致")
					return
				}
				sweep, err := RunSweep(SweepParams{
					Scheme:       base.scheme,
					SourceSHA256: base.hash,
					Param:        SweepParamLTANHours,
					From:         base.scheme.Orbit.NodalLocalTimeH.Value,
					To:           base.scheme.Orbit.NodalLocalTimeH.Value + 1.5,
					Step:         1.5,
				})
				if err != nil {
					errCh <- err
					return
				}
				js, err := FormatSweepReportJSON(sweep)
				if err != nil {
					errCh <- err
					return
				}
				if js != base.sweepJS {
					errCh <- fmt.Errorf("并发 RunSweep 输出与基线不一致")
				}
			}(baselines[i])
		}
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	if baselines[0].identity != schemeAIdentity || baselines[1].identity != schemeBIdentity {
		t.Fatal("方案 A/B 冻结身份被改写")
	}
}

func TestDefaultPortsMatchPublishedTradePackAndDoctor(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")

	wantPack, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	gotPack, err := BuildTradePackWithPorts(specPath, "", ports)
	if err != nil {
		t.Fatal(err)
	}
	assertTradePackBytesEqual(t, wantPack, gotPack)

	wantDoctor := RunDoctor(root)
	gotDoctor := RunDoctorWithPorts(root, ports)
	assertDoctorReportsEqual(t, wantDoctor, gotDoctor)
	if !gotDoctor.OK {
		t.Fatalf("默认端口自检应通过: %#v", gotDoctor)
	}

	aScheme, aHash := load(t, "../../configs/schemes/scheme-a.json")
	bScheme, bHash := load(t, "../../configs/schemes/scheme-b.json")
	aRun, err := Run(aScheme, aHash)
	if err != nil {
		t.Fatal(err)
	}
	bRun, err := Run(bScheme, bHash)
	if err != nil {
		t.Fatal(err)
	}
	wantCmp, err := Compare(aScheme, aRun, bScheme, bRun)
	if err != nil {
		t.Fatal(err)
	}
	gotCmp, err := CompareWithPorts(aScheme, aHash, bScheme, bHash, ports)
	if err != nil {
		t.Fatal(err)
	}
	if FormatCompare(wantCmp) != FormatCompare(gotCmp) {
		t.Fatal("CompareWithPorts 使用默认端口时与 Compare 的输出不一致")
	}
	wantReport, err := BuildCompareReport(aScheme, bScheme, wantCmp)
	if err != nil {
		t.Fatal(err)
	}
	gotReport, err := BuildCompareReportWithPorts(aScheme, aHash, bScheme, bHash, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatCompareReportJSON(wantReport)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatCompareReportJSON(gotReport)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("BuildCompareReportWithPorts 使用默认端口时与 BuildCompareReport 的输出不一致")
	}
}

func TestTradePackAndDoctorInjectedPortsAreCalledAndErrorsPropagate(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	log := &portCallLog{}
	ports, _, _, _ := successfulStubPorts(log)

	pack, err := BuildTradePackWithPorts(specPath, "", ports)
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Files) == 0 {
		t.Fatal("桩端口资料包没有产物")
	}
	if !strings.Contains(string(tradePackFileBytes(t, pack, "compare.md")), "0.600000") {
		t.Fatal("资料包对照没有采用光照桩的日照分数")
	}
	calls := log.snapshot()
	if len(calls) == 0 {
		t.Fatal("资料包没有调用注入端口")
	}
	if !containsPortCall(calls, "illumination.Evaluate") || !containsPortCall(calls, "ledger.Compose") {
		t.Fatalf("资料包端口调用 = %v", calls)
	}

	published, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if string(tradePackFileBytes(t, published, "compare.md")) == string(tradePackFileBytes(t, pack, "compare.md")) {
		t.Fatal("发表路径不应采用光照桩的对照产物")
	}

	failLog := &portCallLog{}
	failPorts, light, _, _ := successfulStubPorts(failLog)
	light.err = errStubIllumination
	failedPack, err := BuildTradePackWithPorts(specPath, "", failPorts)
	if !errors.Is(err, errStubIllumination) {
		t.Fatalf("资料包光照错误 = %v", err)
	}
	assertZeroTradePack(t, failedPack)
	if !containsPortCall(failLog.snapshot(), "illumination.Evaluate") {
		t.Fatal("故障光照端口没有被调用")
	}

	heatLog := &portCallLog{}
	heatPorts, _, heat, _ := successfulStubPorts(heatLog)
	heat.err = errStubThermal
	failedPack, err = BuildTradePackWithPorts(specPath, "", heatPorts)
	if !errors.Is(err, errStubThermal) {
		t.Fatalf("资料包热包络错误 = %v", err)
	}
	assertZeroTradePack(t, failedPack)

	ledgerLog := &portCallLog{}
	ledgerPorts, _, _, book := successfulStubPorts(ledgerLog)
	book.err = errStubLedger
	failedPack, err = BuildTradePackWithPorts(specPath, "", ledgerPorts)
	if !errors.Is(err, errStubLedger) {
		t.Fatalf("资料包账本错误 = %v", err)
	}
	assertZeroTradePack(t, failedPack)

	stubDoctorLog := &portCallLog{}
	stubDoctorPorts, _, _, _ := successfulStubPorts(stubDoctorLog)
	stubDoctor := RunDoctorWithPorts(root, stubDoctorPorts)
	if stubDoctor.OK {
		t.Fatal("桩端口自检不应与已发表夹具逐字节一致")
	}
	assertDoctorCheckFailed(t, stubDoctor, DoctorCheckFixtureBytes)
	if len(stubDoctorLog.snapshot()) == 0 {
		t.Fatal("自检没有调用注入端口")
	}

	faultDoctorPorts, faultLight, _, _ := successfulStubPorts(&portCallLog{})
	faultLight.err = errStubIllumination
	faultDoctor := RunDoctorWithPorts(root, faultDoctorPorts)
	if faultDoctor.OK {
		t.Fatal("故障端口自检应失败")
	}
	assertDoctorCheckFailed(t, faultDoctor, DoctorCheckFixtureBytes)
	detail := doctorCheckDetail(t, faultDoctor, DoctorCheckFixtureBytes)
	if !strings.Contains(detail, errStubIllumination.Error()) {
		t.Fatalf("自检没有透传端口错误: %s", detail)
	}

	aScheme, aHash := load(t, "../../configs/schemes/scheme-a.json")
	bScheme, bHash := load(t, "../../configs/schemes/scheme-b.json")
	cmpPorts, cmpLight, _, _ := successfulStubPorts(&portCallLog{})
	cmpLight.err = errStubIllumination
	cmp, err := CompareWithPorts(aScheme, aHash, bScheme, bHash, cmpPorts)
	if !errors.Is(err, errStubIllumination) {
		t.Fatalf("对照端口错误 = %v", err)
	}
	if cmp.Class != "" || len(cmp.Rows) != 0 {
		t.Fatal("失败后仍带回半份对照")
	}
	report, err := BuildCompareReportWithPorts(aScheme, aHash, bScheme, bHash, cmpPorts)
	if !errors.Is(err, errStubIllumination) {
		t.Fatalf("报告端口错误 = %v", err)
	}
	if report.Headline != "" || len(report.Core) != 0 {
		t.Fatal("失败后仍带回半份报告")
	}
}

func TestEmptyPortsRejectedByTradePackDoctorAndCompare(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	aScheme, aHash := load(t, "../../configs/schemes/scheme-a.json")
	bScheme, bHash := load(t, "../../configs/schemes/scheme-b.json")

	cases := []struct {
		name  string
		ports Ports
		want  string
	}{
		{name: "nil-illumination", ports: Ports{Thermal: mustSuccessfulStubPorts().Thermal, Ledger: mustSuccessfulStubPorts().Ledger}, want: kernel.IlluminationID},
		{name: "nil-thermal", ports: Ports{Illumination: mustSuccessfulStubPorts().Illumination, Ledger: mustSuccessfulStubPorts().Ledger}, want: kernel.ThermalEnvelopeID},
		{name: "nil-ledger", ports: Ports{Illumination: mustSuccessfulStubPorts().Illumination, Thermal: mustSuccessfulStubPorts().Thermal}, want: kernel.PowerLedgerID},
		{name: "all-nil", ports: Ports{}, want: kernel.IlluminationID},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			pack, err := BuildTradePackWithPorts(specPath, "", item.ports)
			if err == nil {
				t.Fatal("空端口资料包应拒绝")
			}
			if !strings.Contains(err.Error(), item.want) {
				t.Fatalf("资料包错误 = %v，期望含 %s", err, item.want)
			}
			assertZeroTradePack(t, pack)

			cmp, err := CompareWithPorts(aScheme, aHash, bScheme, bHash, item.ports)
			if err == nil {
				t.Fatal("空端口对照应拒绝")
			}
			if !strings.Contains(err.Error(), item.want) {
				t.Fatalf("对照错误 = %v，期望含 %s", err, item.want)
			}
			if cmp.Class != "" || len(cmp.Rows) != 0 {
				t.Fatal("空端口失败后仍带回半份对照")
			}

			report, err := BuildCompareReportWithPorts(aScheme, aHash, bScheme, bHash, item.ports)
			if err == nil {
				t.Fatal("空端口报告应拒绝")
			}
			if !strings.Contains(err.Error(), item.want) {
				t.Fatalf("报告错误 = %v，期望含 %s", err, item.want)
			}
			if report.Headline != "" {
				t.Fatal("空端口失败后仍带回半份报告")
			}

			doctor := RunDoctorWithPorts(root, item.ports)
			if doctor.OK {
				t.Fatal("空端口自检应失败")
			}
			assertDoctorCheckFailed(t, doctor, DoctorCheckFixtureBytes)
			detail := doctorCheckDetail(t, doctor, DoctorCheckFixtureBytes)
			if !strings.Contains(detail, item.want) {
				t.Fatalf("自检没有报告空端口: %s", detail)
			}
			if doctor.Passed != 4 || doctor.Failed != 1 || doctor.Total != 5 {
				t.Fatalf("空端口自检计数 passed=%d failed=%d total=%d", doctor.Passed, doctor.Failed, doctor.Total)
			}
		})
	}
}

func TestConcurrentTradePackAndDoctorStayByteIdentical(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	baselinePack, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	baselineDoctor := RunDoctor(root)
	baselineDoctorJSON, err := FormatDoctorReportJSON(baselineDoctor)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 6
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)
	for worker := 0; worker < workers; worker++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			pack, err := BuildTradePackWithPorts(specPath, "", ports)
			if err != nil {
				errCh <- err
				return
			}
			if err := tradePackBytesMismatch(baselinePack, pack); err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			report := RunDoctorWithPorts(root, ports)
			js, err := FormatDoctorReportJSON(report)
			if err != nil {
				errCh <- err
				return
			}
			if js != baselineDoctorJSON {
				errCh <- fmt.Errorf("并发 RunDoctorWithPorts 输出与基线不一致")
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

func mustSuccessfulStubPorts() Ports {
	ports, _, _, _ := successfulStubPorts(nil)
	return ports
}

func assertTradePackBytesEqual(t *testing.T, want, got TradePack) {
	t.Helper()
	if err := tradePackBytesMismatch(want, got); err != nil {
		t.Fatal(err)
	}
}

func tradePackBytesMismatch(want, got TradePack) error {
	if want.Title != got.Title || want.Readme != got.Readme {
		return fmt.Errorf("资料包标题或 README 不一致")
	}
	if len(want.Files) != len(got.Files) {
		return fmt.Errorf("资料包产物数 %d != %d", len(got.Files), len(want.Files))
	}
	for i := range want.Files {
		if want.Files[i].Name != got.Files[i].Name {
			return fmt.Errorf("第 %d 份产物名 %s != %s", i, got.Files[i].Name, want.Files[i].Name)
		}
		if string(want.Files[i].Bytes) != string(got.Files[i].Bytes) {
			return fmt.Errorf("%s 不是逐字节一致", want.Files[i].Name)
		}
	}
	return nil
}

func tradePackFileBytes(t *testing.T, pack TradePack, name string) []byte {
	t.Helper()
	for _, file := range pack.Files {
		if file.Name == name {
			return file.Bytes
		}
	}
	t.Fatalf("资料包缺少 %s", name)
	return nil
}

func assertZeroTradePack(t *testing.T, pack TradePack) {
	t.Helper()
	if pack.Title != "" || pack.Readme != "" || len(pack.Files) != 0 {
		t.Fatalf("失败后仍带回半份资料包: %+v", pack)
	}
	if pack.Manifest.Title != "" || len(pack.Manifest.Artifacts) != 0 || len(pack.Manifest.Schemes) != 0 {
		t.Fatal("失败后仍带回半份清单")
	}
}

func assertDoctorReportsEqual(t *testing.T, want, got DoctorReport) {
	t.Helper()
	wantJSON, err := FormatDoctorReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatDoctorReportJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("RunDoctorWithPorts 使用默认端口时与 RunDoctor 的报告不一致")
	}
	if FormatDoctorReportMarkdown(want) != FormatDoctorReportMarkdown(got) {
		t.Fatal("RunDoctorWithPorts 使用默认端口时与 RunDoctor 的 Markdown 不一致")
	}
}

func containsPortCall(calls []string, want string) bool {
	for _, call := range calls {
		if call == want || strings.HasPrefix(call, want) {
			return true
		}
	}
	return false
}

func assertZeroResult(t *testing.T, result Result) {
	t.Helper()
	if result.SchemeID != "" || result.FrozenIdentity != "" || result.SourceSHA256 != "" {
		t.Fatalf("失败后仍带回身份: %+v", result)
	}
	if result.ScientificStatus != "" || result.OutputMarking != "" || result.ModelID != "" {
		t.Fatalf("失败后仍带回状态: %+v", result)
	}
	if len(result.Values) != 0 || len(result.Auxiliary) != 0 || len(result.Notes) != 0 || len(result.Domains) != 0 || len(result.Refinement) != 0 {
		t.Fatal("失败后仍带回半份发表量")
	}
	if result.Ledger.PowerTotalPresent || len(result.Ledger.Terms) != 0 || result.Ledger.PowerTotalW != 0 {
		t.Fatal("失败后仍带回半份账本")
	}
	if result.Eclipse.Verdict != "" || len(result.Eclipse.Terms) != 0 {
		t.Fatal("失败后仍带回半份地影焦耳")
	}
}

func assertZeroSweepReport(t *testing.T, report SweepReport) {
	t.Helper()
	if report.Headline != "" || report.BaselineFrozenIdentity != "" || report.PointCount != 0 || len(report.Points) != 0 {
		t.Fatalf("失败后仍带回半份扫频报告: %+v", report)
	}
	if report.Honesty.SatReq007 != "" || report.Honesty.StageF != "" {
		t.Fatal("失败后仍带回扫频诚实字段")
	}
}

func TestTradePackFromPresetPortsMatchDefaultAndPropagateErrors(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	want, err := BuildTradePackWithPorts(specPath, "", ports)
	if err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(t.TempDir(), "preset-default")
	got, err := BuildTradePackFromPresetWithPorts("default-sso", outDir, ports)
	if err != nil {
		t.Fatal(err)
	}
	assertTradePackBytesEqual(t, want, got)

	log := &portCallLog{}
	stubPorts, _, _, _ := successfulStubPorts(log)
	stubDir := filepath.Join(t.TempDir(), "preset-stub")
	stubPack, err := BuildTradePackFromPresetWithPorts("6u-sso", stubDir, stubPorts)
	if err != nil {
		t.Fatal(err)
	}
	if len(stubPack.Files) == 0 {
		t.Fatal("桩端口资料包没有产物")
	}
	if !strings.Contains(string(tradePackFileBytes(t, stubPack, "compare.md")), "0.600000") {
		t.Fatal("资料包对照没有采用光照桩的日照分数")
	}
	if !containsPortCall(log.snapshot(), "illumination.Evaluate") || !containsPortCall(log.snapshot(), "ledger.Compose") {
		t.Fatalf("资料包端口调用 = %v", log.snapshot())
	}

	failPorts, light, _, _ := successfulStubPorts(&portCallLog{})
	light.err = errStubIllumination
	failDir := filepath.Join(t.TempDir(), "preset-fail")
	failedPack, err := BuildTradePackFromPresetWithPorts("default-sso", failDir, failPorts)
	if !errors.Is(err, errStubIllumination) {
		t.Fatalf("资料包光照错误 = %v", err)
	}
	assertZeroTradePack(t, failedPack)
	if _, statErr := os.Stat(failDir); !os.IsNotExist(statErr) {
		t.Fatal("端口失败时不应留下输出目录")
	}

	emptyDir := filepath.Join(t.TempDir(), "preset-empty")
	emptyPack, err := BuildTradePackFromPresetWithPorts("default-sso", emptyDir, Ports{})
	if err == nil {
		t.Fatal("空端口资料包应拒绝")
	}
	if !strings.Contains(err.Error(), kernel.IlluminationID) {
		t.Fatalf("空端口错误 = %v", err)
	}
	assertZeroTradePack(t, emptyPack)
	if _, statErr := os.Stat(emptyDir); !os.IsNotExist(statErr) {
		t.Fatal("空端口失败时不应留下输出目录")
	}
}

func assertZeroSweepGridReport(t *testing.T, report SweepGridReport) {
	t.Helper()
	if report.Headline != "" || report.BaselineFrozenIdentity != "" || report.PointCount != 0 || len(report.Points) != 0 {
		t.Fatalf("失败后仍带回半份二维网格报告: %+v", report)
	}
	if report.Honesty.SatReq007 != "" || report.Honesty.StageF != "" {
		t.Fatal("失败后仍带回二维网格诚实字段")
	}
}
