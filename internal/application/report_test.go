package application

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestCompareReportCopiesPublishedCompare(t *testing.T) {
	a, aHash := load(t, "../../configs/schemes/scheme-a.json")
	b, bHash := load(t, "../../configs/schemes/scheme-b.json")
	ar, err := Run(a, aHash)
	if err != nil {
		t.Fatal(err)
	}
	br, err := Run(b, bHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := Compare(a, ar, b, br)
	if err != nil {
		t.Fatal(err)
	}
	report, err := BuildCompareReport(a, b, cmp)
	if err != nil {
		t.Fatal(err)
	}
	if report.SchemeA.FrozenIdentity != "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("方案 A 冻结身份 = %s", report.SchemeA.FrozenIdentity)
	}
	if report.SchemeB.FrozenIdentity != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("方案 B 冻结身份 = %s", report.SchemeB.FrozenIdentity)
	}
	if report.SchemeA.SourceSHA256 != "sha256:"+aHash || report.SchemeB.SourceSHA256 != "sha256:"+bHash {
		t.Fatalf("源哈希与方案文件不一致")
	}
	if len(report.ChangedInputs) != 2 {
		t.Fatalf("输入差 = %#v", report.ChangedInputs)
	}
	if report.ChangedInputs[0].Path != "orbit.altitude_m.value" || report.ChangedInputs[0].SchemeA != "500000.000000" || report.ChangedInputs[0].SchemeB != "600000.000000" {
		t.Fatalf("高度差 = %#v", report.ChangedInputs[0])
	}
	if report.ChangedInputs[1].Path != "orbit.nodal_local_time_h.value" || report.ChangedInputs[1].SchemeA != "6.000000" || report.ChangedInputs[1].SchemeB != "10.500000" {
		t.Fatalf("LTAN 差 = %#v", report.ChangedInputs[1])
	}

	assertPublished := func(name, wantA, wantB, wantDiff, wantDir string) {
		t.Helper()
		got := mustReportQuantity(t, report, name)
		if got.SchemeA != wantA || got.SchemeB != wantB || got.Difference != wantDiff || got.Direction != wantDir {
			t.Fatalf("%s = %#v，期望 %s %s %s %s", name, got, wantA, wantB, wantDiff, wantDir)
		}
		row := mustCompareRow(t, cmp, name)
		if got.SchemeA != cell(row.APresent, row.A) || got.SchemeB != cell(row.BPresent, row.B) || got.Difference != cell(row.DiffPresent, row.Diff) {
			t.Fatalf("%s 与 compare 发表值不一致: %#v vs %#v", name, got, row)
		}
	}
	assertPublished("illumination_sunlit_fraction", "1.000000", "0.644458", "-0.355542", DirectionDecrease)
	assertPublished("eclipse_duration_s", "0.000000", "2062.580341", "2062.580341", DirectionIncrease)
	assertPublished("power_margin_w", "13.728951", "-19.225324", "-32.954275", DirectionDecrease)
	assertPublished("body_temperature_envelope_low_k", "255.729250", "205.973620", "-49.755630", DirectionDecrease)
	assertPublished("body_temperature_envelope_high_k", "260.176601", "275.017099", "14.840499", DirectionIncrease)
	assertPublished("array_temperature_envelope_high_k", "305.188877", "239.983356", "-65.205521", DirectionDecrease)

	low := mustReportQuantity(t, report, "array_temperature_envelope_low_k")
	if low.SchemeA != "305.188877" || low.SchemeB != "missing" || low.Difference != "missing" || low.Direction != DirectionMissing {
		t.Fatalf("帆板低值应保持缺失: %#v", low)
	}
	gen := mustReportQuantity(t, report, "array_generation_w")
	if gen.SchemeA != "43.728951" || gen.SchemeB != "10.774676" || gen.Difference != "-32.954275" || gen.Direction != DirectionDecrease {
		t.Fatalf("发电 = %#v", gen)
	}
	bus := mustNamed(t, report.Auxiliary, "bus_load_w")
	if bus.SchemeA != "30.000000" || bus.SchemeB != "30.000000" || bus.Difference != "0.000000" || bus.Direction != DirectionUnchanged {
		t.Fatalf("合成负载应为不变: %#v", bus)
	}
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", report.Honesty)
	}
	if report.Honesty.SatReq007 != "not_satisfied" || report.Honesty.StageF != "not_met" {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
}

func TestCompareReportMarkdownAndJSON(t *testing.T) {
	report := mustSchemeReport(t)
	md, err := FormatCompareReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# 方案对比报告",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"`orbit.altitude_m.value`",
		"`illumination_sunlit_fraction`",
		"1.000000",
		"0.644458",
		"-0.355542",
		"方案 B 低于方案 A",
		"`eclipse_duration_s`",
		"2062.580341",
		"方案 B 高于方案 A",
		"`array_generation_w`",
		"43.728951",
		"`power_margin_w`",
		"13.728951",
		"`array_temperature_envelope_low_k`",
		"missing",
		"缺失",
		"`bus_load_w`",
		"不变",
		"`simulated`",
		"`unverified`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}
	if !strings.Contains(md, "| `array_temperature_envelope_low_k` | K | simulated | 305.188877 | missing | missing | 缺失 |") {
		t.Fatalf("Markdown 没有把帆板低值保持为缺失\n%s", md)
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
	low := mustNamed(t, decoded.Core, "array_temperature_envelope_low_k")
	if low.SchemeB != "missing" || low.Difference != "missing" || low.Direction != DirectionMissing {
		t.Fatalf("JSON 帆板低值 = %#v", low)
	}
	sunlit := mustNamed(t, decoded.Core, "illumination_sunlit_fraction")
	if sunlit.Difference != "-0.355542" || sunlit.Direction != DirectionDecrease {
		t.Fatalf("JSON 日照分数 = %#v", sunlit)
	}
	if !strings.Contains(js, `"output_marking": "simulated"`) || !strings.Contains(js, `"scientific_status": "unverified"`) {
		t.Fatalf("JSON 缺少 simulated/unverified\n%s", js)
	}
}

func TestCompareReportMDAliasMatchesMarkdown(t *testing.T) {
	report := mustSchemeReport(t)
	md, err := FormatCompareReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	alias, err := FormatCompareReport(report, ReportFormatMD)
	if err != nil {
		t.Fatal(err)
	}
	empty, err := FormatCompareReport(report, "")
	if err != nil {
		t.Fatal(err)
	}
	if md != alias || md != empty {
		t.Fatal("md 与空格式必须与 markdown 逐字节一致")
	}
}

func TestCompareReportConcurrentJSONAndMarkdown(t *testing.T) {
	a, aHash := load(t, "../../configs/schemes/scheme-a.json")
	b, bHash := load(t, "../../configs/schemes/scheme-b.json")
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := BuildCompareReportWithPorts(a, aHash, b, bHash, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantMD, err := FormatCompareReport(baseline, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatCompareReport(baseline, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 8
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			report, err := BuildCompareReportWithPorts(a, aHash, b, bHash, ports)
			if err != nil {
				errCh <- err
				return
			}
			md, err := FormatCompareReport(report, ReportFormatMD)
			if err != nil {
				errCh <- err
				return
			}
			js, err := FormatCompareReport(report, ReportFormatJSON)
			if err != nil {
				errCh <- err
				return
			}
			if md != wantMD {
				errCh <- fmt.Errorf("并发对照 Markdown 与基线不一致")
				return
			}
			if js != wantJSON {
				errCh <- fmt.Errorf("并发对照 JSON 与基线不一致")
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

func TestCompareReportRejectsUnknownFormat(t *testing.T) {
	_, err := FormatCompareReport(CompareReport{}, "xml")
	if err == nil {
		t.Fatal("未知格式应拒绝")
	}
	var input *core.InputError
	if !asInputError(err, &input) {
		t.Fatalf("错误类型 = %T %v", err, err)
	}
}

func TestDirectionFromPublishedDiff(t *testing.T) {
	if directionFromPublishedDiff(false, 1) != DirectionMissing {
		t.Fatal("缺失差值的方向应是 missing")
	}
	if directionFromPublishedDiff(true, 0) != DirectionUnchanged {
		t.Fatal("零差值应是 unchanged")
	}
	if directionFromPublishedDiff(true, 0.0000004) != DirectionIncrease {
		t.Fatal("正差值应是 increase")
	}
	if directionFromPublishedDiff(true, -0.1) != DirectionDecrease {
		t.Fatal("负差值应是 decrease")
	}
}

func mustSchemeReport(t *testing.T) CompareReport {
	t.Helper()
	a, aHash := load(t, "../../configs/schemes/scheme-a.json")
	b, bHash := load(t, "../../configs/schemes/scheme-b.json")
	ar, err := Run(a, aHash)
	if err != nil {
		t.Fatal(err)
	}
	br, err := Run(b, bHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := Compare(a, ar, b, br)
	if err != nil {
		t.Fatal(err)
	}
	report, err := BuildCompareReport(a, b, cmp)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func mustReportQuantity(t *testing.T, report CompareReport, name string) ReportQuantity {
	t.Helper()
	if q, ok := findNamed(report.Core, name); ok {
		return q
	}
	if q, ok := findNamed(report.Remaining, name); ok {
		return q
	}
	if q, ok := findNamed(report.Ledger, name); ok {
		return q
	}
	t.Fatalf("报告缺少 %s", name)
	return ReportQuantity{}
}

func mustNamed(t *testing.T, rows []ReportQuantity, name string) ReportQuantity {
	t.Helper()
	q, ok := findNamed(rows, name)
	if !ok {
		t.Fatalf("缺少 %s", name)
	}
	return q
}

func findNamed(rows []ReportQuantity, name string) (ReportQuantity, bool) {
	for _, row := range rows {
		if row.Name == name {
			return row, true
		}
	}
	return ReportQuantity{}, false
}

func mustCompareRow(t *testing.T, cmp Comparison, name string) Row {
	t.Helper()
	for _, row := range cmp.Rows {
		if row.Name == name {
			return row
		}
	}
	for _, row := range cmp.Auxiliary {
		if row.Name == name {
			return row
		}
	}
	for _, row := range cmp.Ledger {
		if row.Name == name {
			return Row{Name: row.Name, Unit: row.Unit, Marking: row.Marking, A: row.A, B: row.B, Diff: row.Diff, APresent: row.APresent, BPresent: row.BPresent, DiffPresent: row.DiffPresent}
		}
	}
	t.Fatalf("对照缺少 %s", name)
	return Row{}
}

func asInputError(err error, target **core.InputError) bool {
	if err == nil {
		return false
	}
	input, ok := err.(*core.InputError)
	if !ok {
		return false
	}
	*target = input
	return true
}
