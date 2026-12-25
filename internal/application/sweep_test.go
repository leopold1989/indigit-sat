package application

import (
	"encoding/csv"
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestRunSweepLTANCopiesPublishedRun(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	before, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	report, err := RunSweep(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamLTANHours,
		From:         6,
		To:           12,
		Step:         1.5,
	})
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("扫频改写了源方案文件")
	}
	if scheme.Orbit.NodalLocalTimeH.Value != 6 || scheme.Orbit.AltitudeM.Value != 500000 {
		t.Fatal("扫频改写了输入方案")
	}
	if report.BaselineFrozenIdentity != "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("基线冻结身份 = %s", report.BaselineFrozenIdentity)
	}
	if report.BaselineName != "方案 A" || report.BaselineID != "scheme-a" {
		t.Fatalf("基线名称 = %s %s", report.BaselineName, report.BaselineID)
	}
	if report.PointCount != 5 || len(report.Points) != 5 {
		t.Fatalf("点数 = %d", report.PointCount)
	}
	if report.Points[0].ParamValue != "6.000000" || report.Points[4].ParamValue != "12.000000" {
		t.Fatalf("端点 = %s %s", report.Points[0].ParamValue, report.Points[4].ParamValue)
	}

	base, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	assertSweepMatchesRun(t, report.Points[0], base)
	if report.Points[0].TempMinC == "missing" || report.Points[0].TempMaxC == "missing" {
		t.Fatalf("方案 A 温度应齐全: %#v", report.Points[0])
	}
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
		t.Fatalf("扫频后方案 A 身份 = %s", identity)
	}
}

func TestRunSweepAltitudeMatchesPublishedRun(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	report, err := RunSweep(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamAltitudeM,
		From:         500000,
		To:           600000,
		Step:         50000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.PointCount != 3 {
		t.Fatalf("点数 = %d", report.PointCount)
	}
	base, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	assertSweepMatchesRun(t, report.Points[0], base)

	other, otherHash := load(t, "../../configs/schemes/scheme-b.json")
	derived := cloneScheme(scheme)
	derived.Orbit.AltitudeM.Value = 600000
	derivedHash, err := CanonicalSource(derived)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Run(derived, derivedHash)
	if err != nil {
		t.Fatal(err)
	}
	assertSweepMatchesRun(t, report.Points[2], got)
	if other.Orbit.AltitudeM.Value != 600000 || otherHash == "" {
		t.Fatal("方案 B 高度应保持 600000 m")
	}
	if report.BaselineFrozenIdentity != "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("基线冻结身份 = %s", report.BaselineFrozenIdentity)
	}
}

func TestSweepReportMarkdownAndJSON(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	report, err := RunSweep(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamLTANHours,
		From:         6,
		To:           12,
		Step:         1.5,
	})
	if err != nil {
		t.Fatal(err)
	}
	md, err := FormatSweepReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# 参数扫频报告",
		"方案 A",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"`ltan_hours`",
		"6.000000",
		"12.000000",
		"1.500000",
		"1.000000",
		"0.000000",
		"43.728951",
		"13.728951",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}

	js, err := FormatSweepReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	again, err := FormatSweepReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if js != again {
		t.Fatal("JSON 两次输出不一致")
	}
	var decoded SweepReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Honesty.SatReq007 != "not_satisfied" || decoded.Honesty.StageF != "not_met" {
		t.Fatalf("JSON 边界 = %#v", decoded.Honesty)
	}
	if decoded.Points[0].ArrayGenerationW != "43.728951" || decoded.Points[0].PowerMarginW != "13.728951" {
		t.Fatalf("JSON 首点 = %#v", decoded.Points[0])
	}
	if !strings.Contains(js, `"output_marking": "simulated"`) || !strings.Contains(js, `"scientific_status": "unverified"`) {
		t.Fatalf("JSON 缺少 simulated/unverified\n%s", js)
	}
	if !strings.Contains(js, `"sat_req_007": "not_satisfied"`) || !strings.Contains(js, `"stage_f": "not_met"`) {
		t.Fatalf("JSON 缺少阶段边界\n%s", js)
	}
}

func TestSweepKeepsMissingTemperature(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-b.json")
	report, err := RunSweep(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamLTANHours,
		From:         10.5,
		To:           10.5,
		Step:         1,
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
	if report.Points[0].TempMaxC == "missing" {
		t.Fatal("方案 B 高值齐全时 temp_max_c 不应缺失")
	}
	base, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	assertSweepMatchesRun(t, report.Points[0], base)
}

func TestRunSweepRejectsInvalidInputs(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	cases := []struct {
		name   string
		params SweepParams
		want   string
	}{
		{
			name:   "bad param",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: "albedo", From: 1, To: 2, Step: 1},
			want:   "altitude_m、ltan_hours、battery_capacity_j、array_cell_efficiency、sunlit_load_w、eclipse_load_w",
		},
		{
			name:   "step zero",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamLTANHours, From: 6, To: 12, Step: 0},
			want:   "必须大于 0",
		},
		{
			name:   "step negative",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamLTANHours, From: 6, To: 12, Step: -1},
			want:   "必须大于 0",
		},
		{
			name:   "from greater than to",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamLTANHours, From: 12, To: 6, Step: 1},
			want:   "必须小于或等于 to",
		},
		{
			name:   "too many points",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamAltitudeM, From: 500000, To: 550000, Step: 1000},
			want:   "超过上限",
		},
		{
			name:   "invalid altitude",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamAltitudeM, From: -1, To: 1, Step: 1},
			want:   "必须大于 0",
		},
		{
			name:   "invalid ltan",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamLTANHours, From: 23, To: 24, Step: 1},
			want:   "[0, 24)",
		},
		{
			name:   "nan from",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamLTANHours, From: math.NaN(), To: 12, Step: 1},
			want:   "必须是有限数",
		},
	}
	for _, item := range cases {
		_, err := RunSweep(item.params)
		if err == nil {
			t.Fatalf("%s 应拒绝", item.name)
		}
		if !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s 错误 = %v，期望含 %q", item.name, err, item.want)
		}
	}
}

func TestFormatSweepReportRejectsUnknownFormat(t *testing.T) {
	_, err := FormatSweepReport(SweepReport{}, "xml")
	if err == nil {
		t.Fatal("未知格式应拒绝")
	}
	var input *core.InputError
	if !asInputError(err, &input) {
		t.Fatalf("错误类型 = %T %v", err, err)
	}
}

func assertSweepMatchesRun(t *testing.T, point SweepPoint, result Result) {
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
	if point.BodyTemperatureEnvelopeHighK != publishedOrMissing(result.Values, "body_temperature_envelope_high_k") {
		t.Fatalf("本体高值 %s 与 Run 不一致", point.BodyTemperatureEnvelopeHighK)
	}
	if point.ArrayTemperatureEnvelopeLowK != publishedOrMissing(result.Values, "array_temperature_envelope_low_k") {
		t.Fatalf("帆板低值 %s 与 Run 不一致", point.ArrayTemperatureEnvelopeLowK)
	}
	if point.ArrayTemperatureEnvelopeHighK != publishedOrMissing(result.Values, "array_temperature_envelope_high_k") {
		t.Fatalf("帆板高值 %s 与 Run 不一致", point.ArrayTemperatureEnvelopeHighK)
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

func publishedOrMissing(rows []Marked, name string) string {
	for _, row := range rows {
		if row.Name == name {
			return cell(row.Present, row.Value)
		}
	}
	return "missing"
}

func TestRunSweepAllAuthorizedParams(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	cases := []struct {
		name   string
		scheme core.Scheme
		hash   string
		param  string
		from   float64
		to     float64
		step   float64
		points int
	}{
		{name: "altitude", scheme: schemeA, hash: hashA, param: SweepParamAltitudeM, from: 500000, to: 550000, step: 50000, points: 2},
		{name: "ltan", scheme: schemeA, hash: hashA, param: SweepParamLTANHours, from: 6, to: 7.5, step: 1.5, points: 2},
		{name: "battery", scheme: schemeB, hash: hashB, param: SweepParamBatteryCapacityJ, from: 54000, to: 108000, step: 54000, points: 2},
		{name: "array efficiency", scheme: schemeA, hash: hashA, param: SweepParamArrayCellEfficiency, from: 0.3, to: 0.4, step: 0.1, points: 2},
		{name: "sunlit load", scheme: schemeB, hash: hashB, param: SweepParamSunlitLoadW, from: 30, to: 60, step: 30, points: 2},
		{name: "eclipse load", scheme: schemeB, hash: hashB, param: SweepParamEclipseLoadW, from: 30, to: 60, step: 30, points: 2},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			before := cloneScheme(item.scheme)
			report, err := RunSweep(SweepParams{
				Scheme:       item.scheme,
				SourceSHA256: item.hash,
				Param:        item.param,
				From:         item.from,
				To:           item.to,
				Step:         item.step,
			})
			if err != nil {
				t.Fatal(err)
			}
			if report.Param != item.param || report.PointCount != item.points {
				t.Fatalf("报告参数或点数 = %s %d", report.Param, report.PointCount)
			}
			if item.scheme.Orbit.AltitudeM.Value != before.Orbit.AltitudeM.Value ||
				item.scheme.Orbit.NodalLocalTimeH.Value != before.Orbit.NodalLocalTimeH.Value ||
				item.scheme.Assumptions.Battery.EnergyCapacityJ.Value != before.Assumptions.Battery.EnergyCapacityJ.Value ||
				item.scheme.Assumptions.SunlitLoadW.Value != before.Assumptions.SunlitLoadW.Value ||
				item.scheme.Assumptions.EclipseLoadW.Value != before.Assumptions.EclipseLoadW.Value {
				t.Fatal("扫频改写了输入方案标量")
			}
			if len(item.scheme.SolarArrays) != len(before.SolarArrays) {
				t.Fatal("扫频改写了帆板数量")
			}
			for i := range item.scheme.SolarArrays {
				if item.scheme.SolarArrays[i].CellEfficiency != before.SolarArrays[i].CellEfficiency {
					t.Fatalf("扫频改写了 solar_arrays[%d].cell_efficiency", i)
				}
			}
			base, err := Run(item.scheme, item.hash)
			if err != nil {
				t.Fatal(err)
			}
			assertSweepMatchesRun(t, report.Points[0], base)

			derived := cloneScheme(item.scheme)
			if err := applySweepValue(&derived, item.param, item.to); err != nil {
				t.Fatal(err)
			}
			derivedHash, err := CanonicalSource(derived)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Run(derived, derivedHash)
			if err != nil {
				t.Fatal(err)
			}
			assertSweepMatchesRun(t, report.Points[len(report.Points)-1], got)
			if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
				t.Fatalf("诚实标记 = %#v", report.Honesty)
			}
			if report.Honesty.SatReq007 != "not_satisfied" || report.Honesty.StageF != "not_met" {
				t.Fatalf("阶段边界 = %#v", report.Honesty)
			}
		})
	}
}

func TestRunSweepDoesNotMutateNestedSolarArrays(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	if len(scheme.SolarArrays) < 2 {
		t.Fatal("方案 A 应有两翼")
	}
	orig0 := scheme.SolarArrays[0]
	orig1 := scheme.SolarArrays[1]
	report, err := RunSweep(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamArrayCellEfficiency,
		From:         0.3,
		To:           0.4,
		Step:         0.1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if scheme.SolarArrays[0] != orig0 || scheme.SolarArrays[1] != orig1 {
		t.Fatal("扫频改写了源方案的帆板切片")
	}
	if report.Points[0].ArrayGenerationW != "43.728951" {
		t.Fatalf("基线发电 = %s", report.Points[0].ArrayGenerationW)
	}
	if report.Points[1].ArrayGenerationW == report.Points[0].ArrayGenerationW {
		t.Fatal("共同电池效率扫到 0.4 后发电应变化")
	}
	if scheme.SolarArrays[0].CellEfficiency != 0.3 || scheme.SolarArrays[1].CellEfficiency != 0.3 {
		t.Fatal("源方案两翼效率应保持 0.3")
	}
}

func TestRunSweepRejectsOutOfRangePowerParams(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	cases := []struct {
		name   string
		params SweepParams
		want   string
	}{
		{
			name:   "negative battery",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamBatteryCapacityJ, From: -1, To: 0, Step: 1},
			want:   "不能为负",
		},
		{
			name:   "efficiency above 1",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamArrayCellEfficiency, From: 0.3, To: 1.1, Step: 0.8},
			want:   "[0, 1]",
		},
		{
			name:   "negative sunlit load",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamSunlitLoadW, From: -1, To: 0, Step: 1},
			want:   "不能为负",
		},
		{
			name:   "negative eclipse load",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamEclipseLoadW, From: -5, To: 0, Step: 5},
			want:   "不能为负",
		},
	}
	for _, item := range cases {
		_, err := RunSweep(item.params)
		if err == nil {
			t.Fatalf("%s 应拒绝", item.name)
		}
		if !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s 错误 = %v，期望含 %q", item.name, err, item.want)
		}
	}
}

func TestFormatSweepReportCSVParsesBack(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-b.json")
	report, err := RunSweep(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamLTANHours,
		From:         10.5,
		To:           10.5,
		Step:         1,
	})
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatSweepReport(report, ReportFormatCSV)
	if err != nil {
		t.Fatal(err)
	}
	again, err := FormatSweepReportCSV(report)
	if err != nil {
		t.Fatal(err)
	}
	if text != again {
		t.Fatal("CSV 两次输出不一致")
	}
	records, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("CSV 行数 = %d", len(records))
	}
	wantHeader := []string{
		"param_name",
		"param_value",
		"frozen_identity",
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
	row := records[1]
	if row[0] != "ltan_hours" || row[1] != "10.500000" {
		t.Fatalf("CSV 参数列 = %s %s", row[0], row[1])
	}
	if row[2] != report.Points[0].FrozenIdentity {
		t.Fatalf("CSV 冻结身份 = %s", row[2])
	}
	if row[3] != report.Points[0].IlluminationSunlitFraction || row[6] != report.Points[0].BusLoadW {
		t.Fatalf("CSV 核心量 = %v", row)
	}
	if row[11] != "missing" {
		t.Fatalf("方案 B 帆板低值应保持 missing，得到 %s", row[11])
	}
	if row[13] != "simulated" || row[14] != "unverified" || row[15] != "not_satisfied" || row[16] != "not_met" {
		t.Fatalf("CSV 诚实列 = %v", row[13:])
	}
}

func TestRunSweepWithPortsParityForNewParams(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	params := SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamArrayCellEfficiency,
		From:         0.3,
		To:           0.4,
		Step:         0.1,
	}
	want, err := RunSweep(params)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunSweepWithPorts(params, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatSweepReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatSweepReportJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("RunSweepWithPorts 与 RunSweep 的输出不一致")
	}
	wantCSV, err := FormatSweepReportCSV(want)
	if err != nil {
		t.Fatal(err)
	}
	gotCSV, err := FormatSweepReportCSV(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantCSV != gotCSV {
		t.Fatal("RunSweepWithPorts 的 CSV 与 RunSweep 不一致")
	}
}

func TestSweepWorkbenchFixtureMatchesRun(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	cases := []struct {
		file   string
		param  string
		from   float64
		to     float64
		step   float64
		points int
	}{
		{
			file:   "../../workbench/public/fixtures/sweep-altitude.json",
			param:  SweepParamAltitudeM,
			from:   450000,
			to:     650000,
			step:   25000,
			points: 9,
		},
		{
			file:   "../../workbench/public/fixtures/sweep-ltan.json",
			param:  SweepParamLTANHours,
			from:   6,
			to:     12,
			step:   1,
			points: 7,
		},
	}
	for _, item := range cases {
		report, err := RunSweep(SweepParams{
			Scheme:       scheme,
			SourceSHA256: hash,
			Param:        item.param,
			From:         item.from,
			To:           item.to,
			Step:         item.step,
		})
		if err != nil {
			t.Fatal(err)
		}
		js, err := FormatSweepReportJSON(report)
		if err != nil {
			t.Fatal(err)
		}
		published, err := os.ReadFile(item.file)
		if err != nil {
			t.Fatal(err)
		}
		if string(published) != js {
			t.Fatalf("%s 与 RunSweep 的 JSON 不一致", item.file)
		}
		if report.Param != item.param || report.PointCount != item.points || len(report.Points) != item.points {
			t.Fatalf("%s 参数或点数 = %s %d", item.file, report.Param, report.PointCount)
		}
		if report.BaselineFrozenIdentity != "sha256:"+schemeAIdentity {
			t.Fatalf("%s 方案 A 冻结身份 = %s", item.file, report.BaselineFrozenIdentity)
		}
		if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
			t.Fatalf("%s 诚实标记 = %#v", item.file, report.Honesty)
		}
		if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
			t.Fatalf("%s 阶段边界 = %#v", item.file, report.Honesty)
		}
	}
}
