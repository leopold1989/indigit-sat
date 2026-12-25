package application

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestCompareReportWithoutSweepsOmitsAppendix(t *testing.T) {
	report := mustSchemeReport(t)
	md, err := FormatCompareReport(report, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	js, err := FormatCompareReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(md, "参数扫频摘要") {
		t.Fatalf("未传扫频时 Markdown 不应追加扫频章节\n%s", md)
	}
	if strings.Contains(js, `"sweeps"`) {
		t.Fatalf("未传扫频时 JSON 不应含 sweeps 字段\n%s", js)
	}
	attached, err := AttachCompareReportSweeps(report, nil)
	if err != nil {
		t.Fatal(err)
	}
	mdAgain, err := FormatCompareReport(attached, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	jsAgain, err := FormatCompareReport(attached, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if md != mdAgain || js != jsAgain {
		t.Fatal("空扫频切片改变了对照简报字节")
	}
}

func TestParseSweepReportJSONAndAttachOneOrTwo(t *testing.T) {
	altitude := mustSweepJSON(t, SweepParamAltitudeM, 450000, 650000, 25000)
	ltan := mustSweepJSON(t, SweepParamLTANHours, 6, 12, 1)
	parsedAlt, err := ParseSweepReportJSON([]byte(altitude))
	if err != nil {
		t.Fatal(err)
	}
	parsedLTAN, err := ParseSweepReportJSON([]byte(ltan))
	if err != nil {
		t.Fatal(err)
	}
	if parsedAlt.Param != SweepParamAltitudeM || parsedAlt.PointCount != 9 {
		t.Fatalf("高度扫频 = %#v", parsedAlt)
	}
	if parsedLTAN.Param != SweepParamLTANHours || parsedLTAN.PointCount != 7 {
		t.Fatalf("LTAN 扫频 = %#v", parsedLTAN)
	}

	report := mustSchemeReport(t)
	one, err := AttachCompareReportSweeps(report, []SweepReport{parsedAlt})
	if err != nil {
		t.Fatal(err)
	}
	two, err := AttachCompareReportSweeps(report, []SweepReport{parsedAlt, parsedLTAN})
	if err != nil {
		t.Fatal(err)
	}
	if len(one.Sweeps) != 1 || one.Sweeps[0].Param != SweepParamAltitudeM {
		t.Fatalf("一份扫频摘要 = %#v", one.Sweeps)
	}
	if len(two.Sweeps) != 2 || two.Sweeps[0].Param != SweepParamAltitudeM || two.Sweeps[1].Param != SweepParamLTANHours {
		t.Fatalf("两份扫频顺序 = %#v", two.Sweeps)
	}
	if two.Sweeps[0].BaselineID != "scheme-a" || two.Sweeps[0].BaselineSourceSHA256 != parsedAlt.BaselineSourceSHA256 {
		t.Fatalf("源方案身份 = %#v", two.Sweeps[0])
	}
	if two.Sweeps[0].OrbitPeriodS != reportMissing {
		t.Fatalf("轨道周期应保持 missing: %s", two.Sweeps[0].OrbitPeriodS)
	}

	md, err := FormatCompareReport(two, ReportFormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	js, err := FormatCompareReport(two, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	again, err := FormatCompareReport(two, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	if js != again {
		t.Fatal("带扫频的 JSON 两次输出不一致")
	}
	for _, want := range []string{
		"## 附：参数扫频摘要",
		"### 扫频 1: `altitude_m`",
		"### 扫频 2: `ltan_hours`",
		"源方案 ID: `scheme-a`",
		parsedAlt.BaselineSourceSHA256,
		"`orbit_period_s`",
		"missing",
		"`eclipse_duration_s`",
		"`array_generation_w`",
		"`power_margin_w`",
		"`array_temperature_envelope_low_k`",
		"`body_temperature_envelope_low_k`",
		"`simulated`",
		"`unverified`",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
		"不重算、不排名、不涂通过或失败",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}
	if strings.Contains(md, "通过") && strings.Contains(md, "失败判定") {
		t.Fatal("扫频摘要不应涂通过或失败")
	}
	for _, want := range []string{
		`"sweeps": [`,
		`"param": "altitude_m"`,
		`"param": "ltan_hours"`,
		`"orbit_period_s": "missing"`,
		`"sat_req_007": "not_satisfied"`,
		`"stage_f": "not_met"`,
		`"output_marking": "simulated"`,
		`"scientific_status": "unverified"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("JSON 缺少 %q\n%s", want, js)
		}
	}

	var decoded CompareReport
	if err := json.Unmarshal([]byte(js), &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Sweeps) != 2 {
		t.Fatalf("JSON sweeps = %d", len(decoded.Sweeps))
	}
	low := namedSweepMetric(t, decoded.Sweeps[1], "array_temperature_envelope_low_k")
	if low.Last != "missing" || low.MissingCount == 0 {
		t.Fatalf("LTAN 帆板低值应保持缺失: %#v", low)
	}
	if decoded.Sweeps[1].Points[len(decoded.Sweeps[1].Points)-1].TempMaxC != "missing" {
		t.Fatalf("LTAN 末点最高温度应保持 missing")
	}
}

func TestParseSweepReportJSONRejectsInvalid(t *testing.T) {
	valid := mustSweepJSON(t, SweepParamLTANHours, 6, 12, 1.5)
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "broken", raw: "{", want: "JSON 无法解析"},
		{name: "empty-points", raw: mutateSweepJSON(t, valid, func(r *SweepReport) { r.Points = nil; r.PointCount = 0 }), want: "点集不能为空"},
		{name: "missing-param", raw: mutateSweepJSON(t, valid, func(r *SweepReport) { r.Param = "" }), want: "param"},
		{name: "bad-param", raw: mutateSweepJSON(t, valid, func(r *SweepReport) { r.Param = "period_s" }), want: "只能是"},
		{name: "missing-id", raw: mutateSweepJSON(t, valid, func(r *SweepReport) { r.BaselineID = "" }), want: "baseline_id"},
		{name: "bad-sha", raw: mutateSweepJSON(t, valid, func(r *SweepReport) { r.BaselineSourceSHA256 = "sha256:zz" }), want: "baseline_source_sha256"},
		{name: "count-mismatch", raw: mutateSweepJSON(t, valid, func(r *SweepReport) { r.PointCount = 1 }), want: "point_count"},
		{name: "unknown-field", raw: strings.Replace(valid, `"headline":`, `"extra": true, "headline":`, 1), want: "JSON 无法解析"},
		{name: "trailing", raw: valid + "{}\n", want: "多余内容"},
		{name: "honesty", raw: mutateSweepJSON(t, valid, func(r *SweepReport) { r.Honesty.SatReq007 = "satisfied" }), want: "sat_req_007"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseSweepReportJSON([]byte(tc.raw))
			if err == nil {
				t.Fatal("非法扫频应拒绝")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误 = %v，期望包含 %q", err, tc.want)
			}
			var input *core.InputError
			if !asInputError(err, &input) {
				t.Fatalf("错误类型 = %T %v", err, err)
			}
		})
	}
}

func mustSweepJSON(t *testing.T, param string, from, to, step float64) string {
	t.Helper()
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	report, err := RunSweep(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        param,
		From:         from,
		To:           to,
		Step:         step,
	})
	if err != nil {
		t.Fatal(err)
	}
	js, err := FormatSweepReport(report, ReportFormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	return js
}

func mutateSweepJSON(t *testing.T, raw string, mutate func(*SweepReport)) string {
	t.Helper()
	var report SweepReport
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		t.Fatal(err)
	}
	mutate(&report)
	out, err := FormatSweepReportJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func namedSweepMetric(t *testing.T, sweep CompareSweepSummary, name string) CompareSweepMetricRange {
	t.Helper()
	for _, metric := range sweep.Metrics {
		if metric.Name == name {
			return metric
		}
	}
	t.Fatalf("扫频摘要缺少 %s", name)
	return CompareSweepMetricRange{}
}

func TestParseSweepReportJSONAcceptsFixtureShape(t *testing.T) {
	raw, err := os.ReadFile("../../workbench/public/fixtures/sweep-ltan.json")
	if err != nil {
		t.Fatal(err)
	}
	report, err := ParseSweepReportJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if report.Param != SweepParamLTANHours || report.PointCount != 7 {
		t.Fatalf("夹具扫频 = %#v", report)
	}
	if report.Points[6].ArrayTemperatureEnvelopeLowK != "missing" {
		t.Fatalf("夹具末点帆板低值 = %s", report.Points[6].ArrayTemperatureEnvelopeLowK)
	}
}
