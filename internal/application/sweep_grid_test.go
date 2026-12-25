package application

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestRunSweepGrid2x2CopiesPublishedRun(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	before, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	report, err := RunSweepGrid(SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         600000,
		XSteps:       2,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         10.5,
		YSteps:       2,
	})
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("二维网格改写了源方案文件")
	}
	if scheme.Orbit.AltitudeM.Value != 500000 || scheme.Orbit.NodalLocalTimeH.Value != 6 {
		t.Fatal("二维网格改写了输入方案")
	}
	if report.BaselineFrozenIdentity != "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("基线冻结身份 = %s", report.BaselineFrozenIdentity)
	}
	if report.PointCount != 4 || len(report.Points) != 4 {
		t.Fatalf("点数 = %d", report.PointCount)
	}
	if report.XValues[0] != "500000.000000" || report.XValues[1] != "600000.000000" {
		t.Fatalf("X 轴 = %v", report.XValues)
	}
	if report.YValues[0] != "6.000000" || report.YValues[1] != "10.500000" {
		t.Fatalf("Y 轴 = %v", report.YValues)
	}

	base, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	assertSweepGridMatchesRun(t, report.Points[0], base)
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", report.Honesty)
	}
	if report.Honesty.SatReq007 != "not_satisfied" || report.Honesty.StageF != "not_met" {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}

	identity, _, err := core.Identity(scheme)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("网格后方案 A 身份 = %s", identity)
	}
}

func TestRunSweepGrid3x3MatchesPublishedRun(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	report, err := RunSweepGrid(SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         600000,
		XSteps:       3,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         10.5,
		YSteps:       3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.PointCount != 9 {
		t.Fatalf("点数 = %d", report.PointCount)
	}
	if report.XValues[1] != "550000.000000" || report.YValues[1] != "8.250000" {
		t.Fatalf("中点 = %s %s", report.XValues[1], report.YValues[1])
	}
	base, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	assertSweepGridMatchesRun(t, report.Points[0], base)

	derived := cloneScheme(scheme)
	derived.Orbit.AltitudeM.Value = 600000
	derived.Orbit.NodalLocalTimeH.Value = 10.5
	derivedHash, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Run(derived, derivedHash)
	if err != nil {
		t.Fatal(err)
	}
	assertSweepGridMatchesRun(t, report.Points[8], got)
}

func TestSweepGridReportMarkdownJSONCSVDeterministic(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	report, err := RunSweepGrid(SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         600000,
		XSteps:       3,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         10.5,
		YSteps:       3,
	})
	if err != nil {
		t.Fatal(err)
	}

	md, err := FormatSweepGridReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	mdAgain, err := FormatSweepGridReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if md != mdAgain {
		t.Fatal("Markdown 两次输出不一致")
	}
	for _, want := range []string{
		"# 二维参数权衡网格报告",
		"方案 A",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"`altitude_m`",
		"`ltan_hours`",
		"500000.000000",
		"600000.000000",
		"6.000000",
		"10.500000",
		"43.728951",
		"13.728951",
		"## 功率裕度 W",
		"## 网格汇总表",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}

	js, err := FormatSweepGridReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	jsAgain, err := FormatSweepGridReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if js != jsAgain {
		t.Fatal("JSON 两次输出不一致")
	}
	var decoded SweepGridReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Honesty.SatReq007 != "not_satisfied" || decoded.Honesty.StageF != "not_met" {
		t.Fatalf("JSON 边界 = %#v", decoded.Honesty)
	}
	if decoded.Points[0].ArrayGenerationW != "43.728951" || decoded.Points[0].PowerMarginW != "13.728951" {
		t.Fatalf("JSON 首点 = %#v", decoded.Points[0])
	}
	if len(decoded.XValues) != 3 || len(decoded.YValues) != 3 || decoded.PointCount != 9 {
		t.Fatalf("JSON 网格尺寸 = %d %d %d", len(decoded.XValues), len(decoded.YValues), decoded.PointCount)
	}
	if !strings.Contains(js, `"output_marking": "simulated"`) || !strings.Contains(js, `"scientific_status": "unverified"`) {
		t.Fatalf("JSON 缺少 simulated/unverified\n%s", js)
	}
	if !strings.Contains(js, `"sat_req_007": "not_satisfied"`) || !strings.Contains(js, `"stage_f": "not_met"`) {
		t.Fatalf("JSON 缺少阶段边界\n%s", js)
	}

	csvText, err := FormatSweepGridReport(report, ReportFormatCSV)
	if err != nil {
		t.Fatal(err)
	}
	csvAgain, err := FormatSweepGridReportCSV(report)
	if err != nil {
		t.Fatal(err)
	}
	if csvText != csvAgain {
		t.Fatal("CSV 两次输出不一致")
	}
	records, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 10 {
		t.Fatalf("CSV 行数 = %d", len(records))
	}
	if records[0][0] != "x_param" || records[0][2] != "y_param" || records[0][15] != "output_marking" {
		t.Fatalf("CSV 表头 = %v", records[0])
	}
	if records[1][0] != "altitude_m" || records[1][1] != "500000.000000" || records[1][3] != "6.000000" {
		t.Fatalf("CSV 首点 = %v", records[1])
	}
	if records[1][7] != "43.728951" {
		t.Fatalf("CSV 基线发电 = %s", records[1][7])
	}
	for i, row := range records[1:] {
		if row[15] != "simulated" || row[16] != "unverified" || row[17] != "not_satisfied" || row[18] != "not_met" {
			t.Fatalf("CSV 第 %d 行诚实列 = %v", i+1, row)
		}
	}
}

func TestSweepGridKeepsMissingTemperature(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-b.json")
	report, err := RunSweepGrid(SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         600000,
		XMax:         600000,
		XSteps:       2,
		YParam:       SweepParamLTANHours,
		YMin:         10.5,
		YMax:         10.5,
		YSteps:       2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.BaselineFrozenIdentity != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("方案 B 冻结身份 = %s", report.BaselineFrozenIdentity)
	}
	if report.Points[0].TempMinC != "missing" {
		t.Fatalf("方案 B 帆板低值缺失时 temp_min_c 应是 missing，得到 %s", report.Points[0].TempMinC)
	}
	if report.Points[0].ArrayTemperatureEnvelopeLowK != "missing" {
		t.Fatalf("方案 B 帆板低值应保持 missing，得到 %s", report.Points[0].ArrayTemperatureEnvelopeLowK)
	}
	csvText, err := FormatSweepGridReportCSV(report)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(csvText, "missing") {
		t.Fatal("CSV 应诚实写出 missing")
	}
}

func TestRunSweepGridRejectsInvalidInputs(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	valid := SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         600000,
		XSteps:       3,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         10.5,
		YSteps:       3,
	}
	cases := []struct {
		name   string
		mutate func(*SweepGridParams)
		want   string
	}{
		{
			name: "same axis",
			mutate: func(p *SweepGridParams) {
				p.YParam = SweepParamAltitudeM
			},
			want: "两轴参数不能同名",
		},
		{
			name: "unknown x",
			mutate: func(p *SweepGridParams) {
				p.XParam = "albedo"
			},
			want: "altitude_m、ltan_hours、battery_capacity_j、array_cell_efficiency、sunlit_load_w、eclipse_load_w",
		},
		{
			name: "unknown y",
			mutate: func(p *SweepGridParams) {
				p.YParam = "albedo"
			},
			want: "altitude_m、ltan_hours、battery_capacity_j、array_cell_efficiency、sunlit_load_w、eclipse_load_w",
		},
		{
			name: "x steps low",
			mutate: func(p *SweepGridParams) {
				p.XSteps = 1
			},
			want: "必须在 2 到 11 之间",
		},
		{
			name: "y steps high",
			mutate: func(p *SweepGridParams) {
				p.YSteps = 12
			},
			want: "必须在 2 到 11 之间",
		},
		{
			name: "too many points",
			mutate: func(p *SweepGridParams) {
				p.XSteps = 9
				p.YSteps = 8
			},
			want: "超过上限",
		},
		{
			name: "x min greater than max",
			mutate: func(p *SweepGridParams) {
				p.XMin = 600000
				p.XMax = 500000
			},
			want: "必须小于或等于 x-max",
		},
		{
			name: "invalid altitude",
			mutate: func(p *SweepGridParams) {
				p.XMin = -1
			},
			want: "必须大于 0",
		},
		{
			name: "invalid ltan",
			mutate: func(p *SweepGridParams) {
				p.YMax = 24
			},
			want: "[0, 24)",
		},
		{
			name: "nan x min",
			mutate: func(p *SweepGridParams) {
				p.XMin = math.NaN()
			},
			want: "必须是有限数",
		},
	}
	for _, item := range cases {
		params := valid
		item.mutate(&params)
		_, err := RunSweepGrid(params)
		if err == nil {
			t.Fatalf("%s 应拒绝", item.name)
		}
		if !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s 错误 = %v，期望含 %q", item.name, err, item.want)
		}
	}
}

func TestFormatSweepGridReportRejectsUnknownFormat(t *testing.T) {
	_, err := FormatSweepGridReport(SweepGridReport{}, "xml")
	if err == nil {
		t.Fatal("未知格式应拒绝")
	}
	var input *core.InputError
	if !asInputError(err, &input) {
		t.Fatalf("错误类型 = %T %v", err, err)
	}
}

func TestConcurrentRunSweepGridWithPortsStayByteIdentical(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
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
	want, err := RunSweepGridWithPorts(params, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatSweepGridReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 8
	errCh := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		go func() {
			got, err := RunSweepGridWithPorts(params, ports)
			if err != nil {
				errCh <- err
				return
			}
			gotJSON, err := FormatSweepGridReportJSON(got)
			if err != nil {
				errCh <- err
				return
			}
			if gotJSON != wantJSON {
				errCh <- fmt.Errorf("并发 RunSweepGridWithPorts 输出与基线不一致")
				return
			}
			errCh <- nil
		}()
	}
	for worker := 0; worker < workers; worker++ {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
}

func TestRunSweepGridWithPortsParity(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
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
	want, err := RunSweepGrid(params)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunSweepGridWithPorts(params, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatSweepGridReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatSweepGridReportJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("RunSweepGridWithPorts 与 RunSweepGrid 的输出不一致")
	}
}

func assertSweepGridMatchesRun(t *testing.T, point SweepGridPoint, result Result) {
	t.Helper()
	if point.IlluminationSunlitFraction != publishedOrMissing(result.Values, "illumination_sunlit_fraction") {
		t.Fatalf("日照分数 %s 与 Run 不一致", point.IlluminationSunlitFraction)
	}
	if point.EclipseDurationS != publishedOrMissing(result.Values, "eclipse_duration_s") {
		t.Fatalf("地影时长 %s 与 Run 不一致", point.EclipseDurationS)
	}
	if point.PowerMarginW != publishedOrMissing(result.Values, "power_margin_w") {
		t.Fatalf("功率裕度 %s 与 Run 不一致", point.PowerMarginW)
	}
	if point.BusLoadW != publishedOrMissing(result.Auxiliary, "bus_load_w") {
		t.Fatalf("母线负载 %s 与 Run 不一致", point.BusLoadW)
	}
	if point.BodyTemperatureEnvelopeLowK != publishedOrMissing(result.Values, "body_temperature_envelope_low_k") {
		t.Fatalf("本体低值 %s 与 Run 不一致", point.BodyTemperatureEnvelopeLowK)
	}
	if point.ArrayTemperatureEnvelopeLowK != publishedOrMissing(result.Values, "array_temperature_envelope_low_k") {
		t.Fatalf("帆板低值 %s 与 Run 不一致", point.ArrayTemperatureEnvelopeLowK)
	}
	gen := ""
	for _, term := range result.Ledger.Terms {
		if term.Name == "array_generation_w" {
			gen = cell(term.Present, term.Value)
		}
	}
	if point.ArrayGenerationW != gen {
		t.Fatalf("发电 %s 与账本 %s 不一致", point.ArrayGenerationW, gen)
	}
	if point.EclipseEnergyVerdict != result.Eclipse.Verdict {
		t.Fatalf("地影结论 %s 与 Run %s 不一致", point.EclipseEnergyVerdict, result.Eclipse.Verdict)
	}
}

func TestSweepGridWorkbenchFixtureMatchesRun(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	report, err := RunSweepGrid(SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         500000,
		XMax:         600000,
		XSteps:       5,
		YParam:       SweepParamLTANHours,
		YMin:         6,
		YMax:         12,
		YSteps:       5,
	})
	if err != nil {
		t.Fatal(err)
	}
	js, err := FormatSweepGridReportJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/sweep-grid-altitude-ltan.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != js {
		t.Fatal("sweep-grid-altitude-ltan.json 与 RunSweepGrid 的 JSON 不一致")
	}
	if report.PointCount != 25 || len(report.Points) != 25 {
		t.Fatalf("网格点数 = %d", report.PointCount)
	}
	if report.BaselineFrozenIdentity != "sha256:"+schemeAIdentity {
		t.Fatalf("方案 A 冻结身份 = %s", report.BaselineFrozenIdentity)
	}
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", report.Honesty)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
}
