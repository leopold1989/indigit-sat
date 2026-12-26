package application

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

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

func assertZeroSweepGridReport(t *testing.T, report SweepGridReport) {
	t.Helper()
	if report.Headline != "" || report.BaselineFrozenIdentity != "" || report.PointCount != 0 || len(report.Points) != 0 {
		t.Fatalf("失败后仍带回半份二维网格报告: %+v", report)
	}
	if report.Honesty.SatReq007 != "" || report.Honesty.StageF != "" {
		t.Fatal("失败后仍带回二维网格诚实字段")
	}
}
