package application

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestRunBatchCompareFourBuiltInSchemes(t *testing.T) {
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
		"../../configs/schemes/scheme-6u-dd.json",
		"../../configs/schemes/scheme-6u-am.json",
	)
	beforeA, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	report, err := RunBatchCompare(inputs)
	if err != nil {
		t.Fatal(err)
	}
	afterA, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(beforeA) != string(afterA) {
		t.Fatal("批量权衡改写了源方案文件")
	}
	if report.SchemeCount != 4 || len(report.Rows) != 4 {
		t.Fatalf("方案数 = %d", report.SchemeCount)
	}
	wantIDs := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for i, id := range wantIDs {
		if report.Rows[i].SchemeID != id {
			t.Fatalf("第 %d 行方案编号 = %s，期望 %s", i, report.Rows[i].SchemeID, id)
		}
		if report.Rows[i].Index != i {
			t.Fatalf("第 %d 行 index = %d", i, report.Rows[i].Index)
		}
		result, err := Run(inputs[i].Scheme, inputs[i].SourceSHA256)
		if err != nil {
			t.Fatal(err)
		}
		assertBatchRowMatchesRun(t, report.Rows[i], inputs[i], result)
	}
	if report.Rows[0].FrozenIdentity != "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("方案 A 冻结身份 = %s", report.Rows[0].FrozenIdentity)
	}
	if report.Rows[1].FrozenIdentity != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("方案 B 冻结身份 = %s", report.Rows[1].FrozenIdentity)
	}
	if report.Rows[0].ArrayGenerationW != "43.728951" || report.Rows[0].PowerMarginW != "13.728951" {
		t.Fatalf("方案 A 发电或裕度 = %s %s", report.Rows[0].ArrayGenerationW, report.Rows[0].PowerMarginW)
	}
	if report.Rows[1].ArrayTemperatureEnvelopeLowK != "missing" {
		t.Fatalf("方案 B 帆板低值应保持 missing，得到 %s", report.Rows[1].ArrayTemperatureEnvelopeLowK)
	}
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", report.Honesty)
	}
	if report.Honesty.SatReq007 != "not_satisfied" || report.Honesty.StageF != "not_met" {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
	if !strings.Contains(report.Honesty.Note, "不排名") || !strings.Contains(report.Honesty.Note, "不写推荐方案") {
		t.Fatalf("诚实说明应保持中立: %s", report.Honesty.Note)
	}

	identity, _, err := core.Identity(inputs[0].Scheme)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("批量权衡后方案 A 身份 = %s", identity)
	}
}

func TestRunBatchComparePreservesInputOrder(t *testing.T) {
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-b.json",
		"../../configs/schemes/scheme-a.json",
	)
	report, err := RunBatchCompare(inputs)
	if err != nil {
		t.Fatal(err)
	}
	if report.Rows[0].SchemeID != "scheme-b" || report.Rows[1].SchemeID != "scheme-a" {
		t.Fatalf("输入顺序被改写: %s %s", report.Rows[0].SchemeID, report.Rows[1].SchemeID)
	}
}

func TestBatchCompareReportMarkdownJSONAndCSV(t *testing.T) {
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
		"../../configs/schemes/scheme-6u-dd.json",
		"../../configs/schemes/scheme-6u-am.json",
	)
	report, err := RunBatchCompare(inputs)
	if err != nil {
		t.Fatal(err)
	}

	md, err := FormatBatchCompareReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# 多方案权衡汇总",
		"scheme-a",
		"scheme-b",
		"scheme-6u-dd",
		"scheme-6u-am",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"43.728951",
		"13.728951",
		"missing",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
		"不排名",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}
	for _, banned := range []string{"评分", "排名第", "最佳方案"} {
		if strings.Contains(md, banned) {
			t.Fatalf("Markdown 不应含主观判定 %q\n%s", banned, md)
		}
	}

	js, err := FormatBatchCompareReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	again, err := FormatBatchCompareReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if js != again {
		t.Fatal("JSON 两次输出不一致")
	}
	var decoded BatchCompareReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Honesty.SatReq007 != "not_satisfied" || decoded.Honesty.StageF != "not_met" {
		t.Fatalf("JSON 边界 = %#v", decoded.Honesty)
	}
	if decoded.Rows[0].ArrayGenerationW != "43.728951" || decoded.Rows[1].ArrayTemperatureEnvelopeLowK != "missing" {
		t.Fatalf("JSON 行 = %#v %#v", decoded.Rows[0], decoded.Rows[1])
	}
	if !strings.Contains(js, `"output_marking": "simulated"`) || !strings.Contains(js, `"scientific_status": "unverified"`) {
		t.Fatalf("JSON 缺少 simulated/unverified\n%s", js)
	}
	if !strings.Contains(js, `"sat_req_007": "not_satisfied"`) || !strings.Contains(js, `"stage_f": "not_met"`) {
		t.Fatalf("JSON 缺少阶段边界\n%s", js)
	}

	text, err := FormatBatchCompareReport(report, ReportFormatCSV)
	if err != nil {
		t.Fatal(err)
	}
	csvAgain, err := FormatBatchCompareReportCSV(report)
	if err != nil {
		t.Fatal(err)
	}
	if text != csvAgain {
		t.Fatal("CSV 两次输出不一致")
	}
	records, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 5 {
		t.Fatalf("CSV 行数 = %d", len(records))
	}
	wantHeader := []string{
		"index",
		"label",
		"scheme_id",
		"scheme_name",
		"source_sha256",
		"frozen_identity",
		"altitude_m",
		"ltan_hours",
		"illumination_sunlit_fraction",
		"eclipse_duration_s",
		"array_generation_w",
		"bus_load_w",
		"power_margin_w",
		"eclipse_verdict",
		"body_temperature_envelope_low_k",
		"body_temperature_envelope_high_k",
		"array_temperature_envelope_low_k",
		"array_temperature_envelope_high_k",
		"output_marking",
		"scientific_status",
		"sat_req_007",
		"stage_f",
	}
	if strings.Join(records[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("CSV 表头 = %v", records[0])
	}
	if records[1][2] != "scheme-a" || records[1][5] != report.Rows[0].FrozenIdentity {
		t.Fatalf("CSV 方案 A 行 = %v", records[1])
	}
	if records[2][2] != "scheme-b" || records[2][16] != "missing" {
		t.Fatalf("CSV 方案 B 帆板低值应保持 missing: %v", records[2])
	}
	for i, row := range records[1:] {
		if row[18] != "simulated" || row[19] != "unverified" || row[20] != "not_satisfied" || row[21] != "not_met" {
			t.Fatalf("CSV 第 %d 行诚实列 = %v", i+1, row)
		}
	}
}

func TestRunBatchCompareRejectsInvalidInputs(t *testing.T) {
	a, hashA := load(t, "../../configs/schemes/scheme-a.json")
	b, hashB := load(t, "../../configs/schemes/scheme-b.json")
	valid := []BatchSchemeInput{
		{Scheme: a, SourceSHA256: hashA, Label: "a"},
		{Scheme: b, SourceSHA256: hashB, Label: "b"},
	}

	cases := []struct {
		name   string
		inputs []BatchSchemeInput
		want   string
	}{
		{name: "empty", inputs: nil, want: "至少需要两份方案"},
		{name: "one scheme", inputs: valid[:1], want: "至少需要两份方案"},
		{name: "short hash", inputs: []BatchSchemeInput{
			{Scheme: a, SourceSHA256: "abc", Label: "a"},
			{Scheme: b, SourceSHA256: hashB, Label: "b"},
		}, want: "64 位十六进制"},
		{name: "non hex hash", inputs: []BatchSchemeInput{
			{Scheme: a, SourceSHA256: strings.Repeat("z", 64), Label: "a"},
			{Scheme: b, SourceSHA256: hashB, Label: "b"},
		}, want: "64 位十六进制"},
	}
	tooMany := make([]BatchSchemeInput, 0, MaxBatchCompareSchemes+1)
	for i := 0; i < MaxBatchCompareSchemes+1; i++ {
		tooMany = append(tooMany, BatchSchemeInput{Scheme: a, SourceSHA256: hashA, Label: fmt.Sprintf("copy-%d", i)})
	}
	cases = append(cases, struct {
		name   string
		inputs []BatchSchemeInput
		want   string
	}{name: "too many", inputs: tooMany, want: "超过上限"})

	invalid := cloneScheme(a)
	invalid.Orbit.AltitudeM.Value = -1
	cases = append(cases, struct {
		name   string
		inputs []BatchSchemeInput
		want   string
	}{
		name: "invalid scheme",
		inputs: []BatchSchemeInput{
			{Scheme: a, SourceSHA256: hashA, Label: "a"},
			{Scheme: invalid, SourceSHA256: hashA, Label: "bad"},
		},
		want: "必须大于 0",
	})

	for _, item := range cases {
		report, err := RunBatchCompare(item.inputs)
		if err == nil {
			t.Fatalf("%s 应拒绝", item.name)
		}
		if !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s 错误 = %v，期望含 %q", item.name, err, item.want)
		}
		assertZeroBatchCompareReport(t, report)
	}
}

func TestFormatBatchCompareReportRejectsUnknownFormat(t *testing.T) {
	_, err := FormatBatchCompareReport(BatchCompareReport{}, "xml")
	if err == nil {
		t.Fatal("未知格式应拒绝")
	}
	var input *core.InputError
	if !asInputError(err, &input) {
		t.Fatalf("错误类型 = %T %v", err, err)
	}
}

func TestRunBatchCompareWithPortsParityAndStub(t *testing.T) {
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
	)
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	want, err := RunBatchCompare(inputs)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunBatchCompareWithPorts(inputs, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatBatchCompareReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatBatchCompareReportJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("RunBatchCompareWithPorts 与 RunBatchCompare 的输出不一致")
	}

	stub, err := RunBatchCompareWithPorts(inputs, mustSuccessfulStubPorts())
	if err != nil {
		t.Fatal(err)
	}
	if stub.SchemeCount != 2 {
		t.Fatalf("桩端口方案数 = %d", stub.SchemeCount)
	}
	for _, row := range stub.Rows {
		if row.IlluminationSunlitFraction != "0.600000" {
			t.Fatalf("桩端口日照分数 = %s", row.IlluminationSunlitFraction)
		}
		if row.EclipseDurationS != "2000.000000" {
			t.Fatalf("桩端口地影时长 = %s", row.EclipseDurationS)
		}
		if row.PowerMarginW != "90.000000" {
			t.Fatalf("桩端口功率裕度 = %s", row.PowerMarginW)
		}
	}
	if stub.Honesty.SatReq007 != SatReq007NotSatisfied || stub.Honesty.StageF != StageFNotMet {
		t.Fatalf("桩端口阶段边界 = %#v", stub.Honesty)
	}
}

func TestRunBatchComparePortErrorReturnsZeroReport(t *testing.T) {
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
	)

	ports, light, _, _ := successfulStubPorts(&portCallLog{})
	light.err = errStubIllumination
	report, err := RunBatchCompareWithPorts(inputs, ports)
	if !errors.Is(err, errStubIllumination) {
		t.Fatalf("光照错误 = %v", err)
	}
	assertZeroBatchCompareReport(t, report)

	ports, _, heat, _ := successfulStubPorts(&portCallLog{})
	heat.err = errStubThermal
	report, err = RunBatchCompareWithPorts(inputs, ports)
	if !errors.Is(err, errStubThermal) {
		t.Fatalf("热包络错误 = %v", err)
	}
	assertZeroBatchCompareReport(t, report)

	ports, _, _, book := successfulStubPorts(&portCallLog{})
	book.err = errStubLedger
	report, err = RunBatchCompareWithPorts(inputs, ports)
	if !errors.Is(err, errStubLedger) {
		t.Fatalf("账本错误 = %v", err)
	}
	assertZeroBatchCompareReport(t, report)

	ports = mustSuccessfulStubPorts()
	ports.Illumination = nil
	report, err = RunBatchCompareWithPorts(inputs, ports)
	if err == nil {
		t.Fatal("空光照端口应拒绝")
	}
	assertZeroBatchCompareReport(t, report)
}

func TestRunBatchCompareStopsOnSecondSchemeFailure(t *testing.T) {
	a, hashA := load(t, "../../configs/schemes/scheme-a.json")
	bad := cloneScheme(a)
	bad.Orbit.AltitudeM.Value = -1
	report, err := RunBatchCompare([]BatchSchemeInput{
		{Scheme: a, SourceSHA256: hashA, Label: "a"},
		{Scheme: bad, SourceSHA256: hashA, Label: "bad"},
	})
	if err == nil {
		t.Fatal("第二份方案失败时应中止")
	}
	if !strings.Contains(err.Error(), "第 2 份方案") {
		t.Fatalf("错误应点名第二份方案: %v", err)
	}
	assertZeroBatchCompareReport(t, report)
}

func TestConcurrentBatchCompareStayByteIdentical(t *testing.T) {
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
		"../../configs/schemes/scheme-6u-dd.json",
		"../../configs/schemes/scheme-6u-am.json",
	)
	baseline, err := RunBatchCompare(inputs)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatBatchCompareReportJSON(baseline)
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
			report, err := RunBatchCompare(inputs)
			if err != nil {
				errCh <- err
				return
			}
			js, err := FormatBatchCompareReportJSON(report)
			if err != nil {
				errCh <- err
				return
			}
			if js != wantJSON {
				errCh <- fmt.Errorf("并发 RunBatchCompare 输出与基线不一致")
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
	if baseline.Rows[0].FrozenIdentity != "sha256:"+schemeAIdentity || baseline.Rows[1].FrozenIdentity != "sha256:"+schemeBIdentity {
		t.Fatal("方案 A/B 冻结身份被改写")
	}
}

func TestBatchCompareWorkbenchFixtureMatchesRun(t *testing.T) {
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
		"../../configs/schemes/scheme-6u-dd.json",
		"../../configs/schemes/scheme-6u-am.json",
	)
	report, err := RunBatchCompare(inputs)
	if err != nil {
		t.Fatal(err)
	}
	js, err := FormatBatchCompareReportJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/batch-compare.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != js {
		t.Fatal("batch-compare.json 与 RunBatchCompare 的 JSON 不一致")
	}
	if report.SchemeCount != 4 || len(report.Rows) != 4 {
		t.Fatalf("方案数 = %d", report.SchemeCount)
	}
	if report.Rows[0].FrozenIdentity != "sha256:"+schemeAIdentity {
		t.Fatalf("方案 A 冻结身份 = %s", report.Rows[0].FrozenIdentity)
	}
	if report.Rows[1].FrozenIdentity != "sha256:"+schemeBIdentity {
		t.Fatalf("方案 B 冻结身份 = %s", report.Rows[1].FrozenIdentity)
	}
	if report.Rows[1].ArrayTemperatureEnvelopeLowK != "missing" {
		t.Fatalf("方案 B 帆板低值应保持 missing，得到 %s", report.Rows[1].ArrayTemperatureEnvelopeLowK)
	}
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", report.Honesty)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
}

func loadBatchInputs(t *testing.T, paths ...string) []BatchSchemeInput {
	t.Helper()
	out := make([]BatchSchemeInput, 0, len(paths))
	for _, path := range paths {
		scheme, hash := load(t, path)
		out = append(out, BatchSchemeInput{Scheme: scheme, SourceSHA256: hash, Label: scheme.ID})
	}
	return out
}

func assertBatchRowMatchesRun(t *testing.T, row BatchCompareRow, input BatchSchemeInput, result Result) {
	t.Helper()
	if row.SchemeID != result.SchemeID {
		t.Fatalf("方案编号 %s 与 Run %s 不一致", row.SchemeID, result.SchemeID)
	}
	if row.SourceSHA256 != "sha256:"+input.SourceSHA256 {
		t.Fatalf("源哈希 %s 与输入不一致", row.SourceSHA256)
	}
	if row.FrozenIdentity != "sha256:"+result.FrozenIdentity {
		t.Fatalf("冻结身份 %s 与 Run 不一致", row.FrozenIdentity)
	}
	if row.AltitudeM != publishedOrMissing(result.Values, "orbit_altitude_m") {
		t.Fatalf("高度 %s 与 Run 不一致", row.AltitudeM)
	}
	if row.LTANHours != publishedOrMissing(result.Values, "nodal_local_time_h") {
		t.Fatalf("LTAN %s 与 Run 不一致", row.LTANHours)
	}
	if row.IlluminationSunlitFraction != publishedOrMissing(result.Values, "illumination_sunlit_fraction") {
		t.Fatalf("日照分数 %s 与 Run 不一致", row.IlluminationSunlitFraction)
	}
	if row.EclipseDurationS != publishedOrMissing(result.Values, "eclipse_duration_s") {
		t.Fatalf("地影时长 %s 与 Run 不一致", row.EclipseDurationS)
	}
	if row.PowerMarginW != publishedOrMissing(result.Values, "power_margin_w") {
		t.Fatalf("功率裕度 %s 与 Run 不一致", row.PowerMarginW)
	}
	if row.BusLoadW != publishedOrMissing(result.Auxiliary, "bus_load_w") {
		t.Fatalf("母线负载 %s 与 Run 不一致", row.BusLoadW)
	}
	if row.BodyTemperatureEnvelopeLowK != publishedOrMissing(result.Values, "body_temperature_envelope_low_k") {
		t.Fatalf("本体低值 %s 与 Run 不一致", row.BodyTemperatureEnvelopeLowK)
	}
	if row.BodyTemperatureEnvelopeHighK != publishedOrMissing(result.Values, "body_temperature_envelope_high_k") {
		t.Fatalf("本体高值 %s 与 Run 不一致", row.BodyTemperatureEnvelopeHighK)
	}
	if row.ArrayTemperatureEnvelopeLowK != publishedOrMissing(result.Values, "array_temperature_envelope_low_k") {
		t.Fatalf("帆板低值 %s 与 Run 不一致", row.ArrayTemperatureEnvelopeLowK)
	}
	if row.ArrayTemperatureEnvelopeHighK != publishedOrMissing(result.Values, "array_temperature_envelope_high_k") {
		t.Fatalf("帆板高值 %s 与 Run 不一致", row.ArrayTemperatureEnvelopeHighK)
	}
	gen := ""
	for _, term := range result.Ledger.Terms {
		if term.Name == "array_generation_w" {
			gen = cell(term.Present, term.Value)
		}
	}
	if row.ArrayGenerationW != gen {
		t.Fatalf("发电 %s 与账本 %s 不一致", row.ArrayGenerationW, gen)
	}
	if row.EclipseVerdict != result.Eclipse.Verdict {
		t.Fatalf("地影结论 %s 与 Run %s 不一致", row.EclipseVerdict, result.Eclipse.Verdict)
	}
}

func assertZeroBatchCompareReport(t *testing.T, report BatchCompareReport) {
	t.Helper()
	if report.Headline != "" || report.SchemeCount != 0 || len(report.Rows) != 0 {
		t.Fatalf("失败后仍带回半份权衡报告: %+v", report)
	}
	if report.Honesty.SatReq007 != "" || report.Honesty.StageF != "" {
		t.Fatal("失败后仍带回权衡诚实字段")
	}
}
