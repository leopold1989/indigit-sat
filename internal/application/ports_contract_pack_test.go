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
)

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
