package application

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/kernel"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

type recordingIllumination struct {
	inner environment.Illumination
	log   *portCallLog
}

func (r recordingIllumination) ID() string   { return r.inner.ID() }
func (r recordingIllumination) Role() string { return r.inner.Role() }
func (r recordingIllumination) Evaluate(in environment.Inputs) (environment.Estimate, error) {
	if r.log != nil {
		r.log.add("illumination.Evaluate")
	}
	return r.inner.Evaluate(in)
}

type recordingThermal struct {
	inner thermal.NodeEnvelope
	log   *portCallLog
}

func (r recordingThermal) ID() string   { return r.inner.ID() }
func (r recordingThermal) Role() string { return r.inner.Role() }
func (r recordingThermal) Steady(in thermal.Request) (thermal.Nodes, error) {
	if r.log != nil {
		r.log.add("thermal.Steady")
	}
	return r.inner.Steady(in)
}
func (r recordingThermal) ArraySamples(in thermal.Request) ([]thermal.SampleTemperature, error) {
	if r.log != nil {
		r.log.add("thermal.ArraySamples")
	}
	return r.inner.ArraySamples(in)
}

type recordingLedger struct {
	inner ledger.PowerLedger
	log   *portCallLog
}

func (r recordingLedger) ID() string   { return r.inner.ID() }
func (r recordingLedger) Role() string { return r.inner.Role() }
func (r recordingLedger) Compose(in ledger.Inputs) (ledger.Ledger, error) {
	if r.log != nil {
		r.log.add("ledger.Compose")
	}
	return r.inner.Compose(in)
}

func recordingDefaultPorts(t *testing.T, log *portCallLog) Ports {
	t.Helper()
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	return Ports{
		Illumination: recordingIllumination{inner: ports.Illumination, log: log},
		Thermal:      recordingThermal{inner: ports.Thermal, log: log},
		Ledger:       recordingLedger{inner: ports.Ledger, log: log},
	}
}

func assertPortsCalled(t *testing.T, log *portCallLog) {
	t.Helper()
	got := strings.Join(log.snapshot(), ",")
	for _, want := range []string{"illumination.Evaluate", "thermal.Steady", "ledger.Compose"} {
		if !strings.Contains(got, want) {
			t.Fatalf("注入端口没有被调用 %s，实际 %v", want, log.snapshot())
		}
	}
}

func TestDefaultPortsMatchRemainingPublishedEntries(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")

	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
	)
	wantBatch, err := RunBatchCompare(inputs)
	if err != nil {
		t.Fatal(err)
	}
	gotBatch, err := RunBatchCompareWithPorts(inputs, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantBatchJSON, err := FormatBatchCompareReportJSON(wantBatch)
	if err != nil {
		t.Fatal(err)
	}
	gotBatchJSON, err := FormatBatchCompareReportJSON(gotBatch)
	if err != nil {
		t.Fatal(err)
	}
	if wantBatchJSON != gotBatchJSON {
		t.Fatal("RunBatchCompareWithPorts 使用默认端口时与 RunBatchCompare 的输出不一致")
	}

	params := SweepParams{
		Scheme:       schemeA,
		SourceSHA256: hashA,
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
	wantSweepJSON, err := FormatSweepReportJSON(wantSweep)
	if err != nil {
		t.Fatal(err)
	}
	gotSweepJSON, err := FormatSweepReportJSON(gotSweep)
	if err != nil {
		t.Fatal(err)
	}
	if wantSweepJSON != gotSweepJSON {
		t.Fatal("RunSweepWithPorts 使用默认端口时与 RunSweep 的输出不一致")
	}

	gridParams := SweepGridParams{
		Scheme:       schemeA,
		SourceSHA256: hashA,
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

	wantFactor, err := CompareFactor(schemeA, schemeB, hashA, FactorAltitude)
	if err != nil {
		t.Fatal(err)
	}
	gotFactor, err := CompareFactorWithPorts(schemeA, schemeB, hashA, FactorAltitude, ports)
	if err != nil {
		t.Fatal(err)
	}
	if FormatCompare(wantFactor) != FormatCompare(gotFactor) {
		t.Fatal("CompareFactorWithPorts 使用默认端口时与 CompareFactor 的输出不一致")
	}

	wantCase, err := CompareAnalysisCase(schemeA, hashA, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	gotCase, err := CompareAnalysisCaseWithPorts(schemeA, hashA, CaseHottest, ports)
	if err != nil {
		t.Fatal(err)
	}
	if FormatCompare(wantCase) != FormatCompare(gotCase) {
		t.Fatal("CompareAnalysisCaseWithPorts 使用默认端口时与 CompareAnalysisCase 的输出不一致")
	}

	validationInputs := []ValidationInput{
		{Scheme: schemeA, SourceSHA256: hashA},
		{Scheme: schemeB, SourceSHA256: hashB},
	}
	wantRecord, err := FormatValidationRecord(validationInputs)
	if err != nil {
		t.Fatal(err)
	}
	gotRecord, err := FormatValidationRecordWithPorts(validationInputs, ports)
	if err != nil {
		t.Fatal(err)
	}
	if wantRecord != gotRecord {
		t.Fatal("FormatValidationRecordWithPorts 使用默认端口时与 FormatValidationRecord 的输出不一致")
	}

	fixture, err := os.ReadFile("../../configs/reference/orekit-eclipse-umbra.json")
	if err != nil {
		t.Fatal(err)
	}
	wantRef, err := FormatEclipseReference(schemeA, hashA, fixture)
	if err != nil {
		t.Fatal(err)
	}
	gotRef, err := FormatEclipseReferenceWithPorts(schemeA, hashA, fixture, ports)
	if err != nil {
		t.Fatal(err)
	}
	if wantRef != gotRef {
		t.Fatal("FormatEclipseReferenceWithPorts 使用默认端口时与 FormatEclipseReference 的输出不一致")
	}

	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	wantDir := t.TempDir()
	gotDir := t.TempDir()
	wantPack, err := RunTradePack(specPath, "", filepath.Join(wantDir, "pack"))
	if err != nil {
		t.Fatal(err)
	}
	gotPack, err := RunTradePackWithPorts(specPath, "", filepath.Join(gotDir, "pack"), ports)
	if err != nil {
		t.Fatal(err)
	}
	assertTradePackBytesEqual(t, wantPack, gotPack)
}

func TestRemainingWithPortsInjectCustomPorts(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, _ := load(t, "../../configs/schemes/scheme-b.json")
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
	)
	params := SweepParams{
		Scheme:       schemeA,
		SourceSHA256: hashA,
		Param:        SweepParamLTANHours,
		From:         6,
		To:           7.5,
		Step:         1.5,
	}

	stubBatch, err := RunBatchCompareWithPorts(inputs, mustSuccessfulStubPorts())
	if err != nil {
		t.Fatal(err)
	}
	if stubBatch.Rows[0].IlluminationSunlitFraction != "0.600000" || stubBatch.Rows[0].PowerMarginW != "90.000000" {
		t.Fatalf("批跑没有采用桩端口发表量: %#v", stubBatch.Rows[0])
	}

	stubSweep, err := RunSweepWithPorts(params, mustSuccessfulStubPorts())
	if err != nil {
		t.Fatal(err)
	}
	if stubSweep.Points[0].IlluminationSunlitFraction != "0.600000" || stubSweep.Points[0].PowerMarginW != "90.000000" {
		t.Fatalf("扫频没有采用桩端口发表量: %#v", stubSweep.Points[0])
	}

	stubGrid, err := RunSweepGridWithPorts(SweepGridParams{
		Scheme:       schemeA,
		SourceSHA256: hashA,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         550000,
		XSteps:       2,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         7.5,
		YSteps:       2,
	}, mustSuccessfulStubPorts())
	if err != nil {
		t.Fatal(err)
	}
	if stubGrid.Points[0].IlluminationSunlitFraction != "0.600000" || stubGrid.Points[0].PowerMarginW != "90.000000" {
		t.Fatalf("二维网格没有采用桩端口发表量: %#v", stubGrid.Points[0])
	}

	stubFactor, err := CompareFactorWithPorts(schemeA, schemeB, hashA, FactorAltitude, mustSuccessfulStubPorts())
	if err != nil {
		t.Fatal(err)
	}
	if stubFactor.Class != ClassSingleFactor {
		t.Fatalf("桩端口单因素分类 = %s", stubFactor.Class)
	}
	if !strings.Contains(FormatCompare(stubFactor), "0.600000") {
		t.Fatal("单因素对照没有采用光照桩的日照分数")
	}

	stubRecord, err := FormatValidationRecordWithPorts([]ValidationInput{
		{Scheme: schemeA, SourceSHA256: hashA},
	}, mustSuccessfulStubPorts())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stubRecord, "0.600000") || !strings.Contains(stubRecord, "90.000000") {
		t.Fatal("验证台账没有抄桩端口发表量")
	}

	fixture, err := os.ReadFile("../../configs/reference/orekit-eclipse-umbra.json")
	if err != nil {
		t.Fatal(err)
	}
	stubRef, err := FormatEclipseReferenceWithPorts(schemeA, hashA, fixture, mustSuccessfulStubPorts())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stubRef, "2000.000000") {
		t.Fatalf("地影参考没有采用桩端口地影时长\n%s", stubRef)
	}

	log := &portCallLog{}
	caseCmp, err := CompareAnalysisCaseWithPorts(schemeA, hashA, CaseHottest, recordingDefaultPorts(t, log))
	if err != nil {
		t.Fatal(err)
	}
	if caseCmp.Class != ClassNamedCase {
		t.Fatalf("命名工况分类 = %s", caseCmp.Class)
	}
	assertPortsCalled(t, log)

	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	outDir := filepath.Join(t.TempDir(), "pack")
	pack, err := RunTradePackWithPorts(specPath, "", outDir, mustSuccessfulStubPorts())
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Files) == 0 {
		t.Fatal("桩端口资料包没有产物")
	}
	if _, err := os.Stat(filepath.Join(outDir, "manifest.json")); err != nil {
		t.Fatal(err)
	}
}

func TestRemainingWithPortsRejectEmptyAndPropagateErrors(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, _ := load(t, "../../configs/schemes/scheme-b.json")
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
	)
	params := SweepParams{
		Scheme:       schemeA,
		SourceSHA256: hashA,
		Param:        SweepParamLTANHours,
		From:         6,
		To:           7.5,
		Step:         1.5,
	}
	empty := Ports{}

	if _, err := RunBatchCompareWithPorts(inputs, empty); err == nil || !strings.Contains(err.Error(), kernel.IlluminationID) {
		t.Fatalf("空端口批跑 = %v", err)
	}
	if _, err := RunSweepWithPorts(params, empty); err == nil || !strings.Contains(err.Error(), kernel.IlluminationID) {
		t.Fatalf("空端口扫频 = %v", err)
	}
	gridParams := SweepGridParams{
		Scheme:       schemeA,
		SourceSHA256: hashA,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         550000,
		XSteps:       2,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         7.5,
		YSteps:       2,
	}
	if _, err := RunSweepGridWithPorts(gridParams, empty); err == nil || !strings.Contains(err.Error(), kernel.IlluminationID) {
		t.Fatalf("空端口二维网格 = %v", err)
	}
	if cmp, err := CompareFactorWithPorts(schemeA, schemeB, hashA, FactorAltitude, empty); err == nil || cmp.Class != "" {
		t.Fatalf("空端口单因素 = %v %#v", err, cmp)
	}
	if cmp, err := CompareAnalysisCaseWithPorts(schemeA, hashA, CaseHottest, empty); err == nil || cmp.Class != "" {
		t.Fatalf("空端口工况 = %v %#v", err, cmp)
	}
	if text, err := FormatValidationRecordWithPorts([]ValidationInput{{Scheme: schemeA, SourceSHA256: hashA}}, empty); err == nil || text != "" {
		t.Fatalf("空端口台账 = %v %q", err, text)
	}

	ports, light, _, _ := successfulStubPorts(&portCallLog{})
	light.err = errStubIllumination
	if report, err := RunBatchCompareWithPorts(inputs, ports); !errors.Is(err, errStubIllumination) || report.Headline != "" {
		t.Fatalf("批跑端口错误 = %v %#v", err, report)
	}
	if report, err := RunSweepWithPorts(params, ports); !errors.Is(err, errStubIllumination) || report.Headline != "" {
		t.Fatalf("扫频端口错误 = %v %#v", err, report)
	}
	if report, err := RunSweepGridWithPorts(gridParams, ports); !errors.Is(err, errStubIllumination) || report.Headline != "" {
		t.Fatalf("二维网格端口错误 = %v %#v", err, report)
	}
	if cmp, err := CompareFactorWithPorts(schemeA, schemeB, hashA, FactorAltitude, ports); !errors.Is(err, errStubIllumination) || cmp.Class != "" {
		t.Fatalf("单因素端口错误 = %v %#v", err, cmp)
	}
	if text, err := FormatValidationRecordWithPorts([]ValidationInput{{Scheme: schemeA, SourceSHA256: hashA}}, ports); !errors.Is(err, errStubIllumination) || text != "" {
		t.Fatalf("台账端口错误 = %v %q", err, text)
	}
}

func TestConcurrentRemainingWithPortsStayByteIdentical(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
	)
	params := SweepParams{
		Scheme:       schemeA,
		SourceSHA256: hashA,
		Param:        SweepParamLTANHours,
		From:         6,
		To:           7.5,
		Step:         1.5,
	}

	wantBatch, err := RunBatchCompareWithPorts(inputs, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantBatchJSON, err := FormatBatchCompareReportJSON(wantBatch)
	if err != nil {
		t.Fatal(err)
	}
	wantSweep, err := RunSweepWithPorts(params, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantSweepJSON, err := FormatSweepReportJSON(wantSweep)
	if err != nil {
		t.Fatal(err)
	}
	gridParams := SweepGridParams{
		Scheme:       schemeA,
		SourceSHA256: hashA,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         550000,
		XSteps:       2,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         7.5,
		YSteps:       2,
	}
	wantGrid, err := RunSweepGridWithPorts(gridParams, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantGridJSON, err := FormatSweepGridReportJSON(wantGrid)
	if err != nil {
		t.Fatal(err)
	}
	wantFactor, err := CompareFactorWithPorts(schemeA, schemeB, hashA, FactorAltitude, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantFactorText := FormatCompare(wantFactor)
	wantCase, err := CompareAnalysisCaseWithPorts(schemeA, hashA, CaseHottest, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantCaseText := FormatCompare(wantCase)
	wantRecord, err := FormatValidationRecordWithPorts([]ValidationInput{
		{Scheme: schemeA, SourceSHA256: hashA},
		{Scheme: schemeB, SourceSHA256: hashB},
	}, ports)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 8
	var wg sync.WaitGroup
	errCh := make(chan error, workers*7)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stub := mustSuccessfulStubPorts()
			batch, err := RunBatchCompareWithPorts(inputs, ports)
			if err != nil {
				errCh <- err
				return
			}
			js, err := FormatBatchCompareReportJSON(batch)
			if err != nil {
				errCh <- err
				return
			}
			if js != wantBatchJSON {
				errCh <- fmt.Errorf("并发 RunBatchCompareWithPorts 输出与基线不一致")
				return
			}
			sweep, err := RunSweepWithPorts(params, ports)
			if err != nil {
				errCh <- err
				return
			}
			sweepJS, err := FormatSweepReportJSON(sweep)
			if err != nil {
				errCh <- err
				return
			}
			if sweepJS != wantSweepJSON {
				errCh <- fmt.Errorf("并发 RunSweepWithPorts 输出与基线不一致")
				return
			}
			grid, err := RunSweepGridWithPorts(gridParams, ports)
			if err != nil {
				errCh <- err
				return
			}
			gridJS, err := FormatSweepGridReportJSON(grid)
			if err != nil {
				errCh <- err
				return
			}
			if gridJS != wantGridJSON {
				errCh <- fmt.Errorf("并发 RunSweepGridWithPorts 输出与基线不一致")
				return
			}
			factor, err := CompareFactorWithPorts(schemeA, schemeB, hashA, FactorAltitude, ports)
			if err != nil {
				errCh <- err
				return
			}
			if FormatCompare(factor) != wantFactorText {
				errCh <- fmt.Errorf("并发 CompareFactorWithPorts 输出与基线不一致")
				return
			}
			named, err := CompareAnalysisCaseWithPorts(schemeA, hashA, CaseHottest, ports)
			if err != nil {
				errCh <- err
				return
			}
			if FormatCompare(named) != wantCaseText {
				errCh <- fmt.Errorf("并发 CompareAnalysisCaseWithPorts 输出与基线不一致")
				return
			}
			record, err := FormatValidationRecordWithPorts([]ValidationInput{
				{Scheme: schemeA, SourceSHA256: hashA},
				{Scheme: schemeB, SourceSHA256: hashB},
			}, ports)
			if err != nil {
				errCh <- err
				return
			}
			if record != wantRecord {
				errCh <- fmt.Errorf("并发 FormatValidationRecordWithPorts 输出与基线不一致")
				return
			}
			stubBatch, err := RunBatchCompareWithPorts(inputs, stub)
			if err != nil {
				errCh <- err
				return
			}
			if stubBatch.Rows[0].PowerMarginW != "90.000000" {
				errCh <- fmt.Errorf("并发桩端口批跑没有采用注入发表量")
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	if wantFactor.A.FrozenIdentity != schemeAIdentity || wantFactor.B.FrozenIdentity == "" {
		t.Fatal("单因素对照改写了冻结身份")
	}
}
