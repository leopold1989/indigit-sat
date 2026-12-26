package application

import (
	"encoding/csv"
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestSweepScreeningBoundaries(t *testing.T) {
	zero, low, high := 0.0, -10.0, 12.25
	limits := SweepLimits{&zero, &low, &high}
	s, err := limits.start()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ power, min, max, status string }{
		{"0.000000", "-10.000000", "12.250000", "pass"},
		{"-0.000001", "missing", "missing", "fail"},
		{"missing", "-10.000001", "12.25", "fail"},
		{"0", "-10", "12.250001", "fail"},
		{"0", "missing", "12", "unknown"},
	} {
		p := sweepPublishedMetrics{PowerMarginW: test.power, TempMinC: test.min, TempMaxC: test.max}
		if err := s.assess(&p); err != nil || p.Screening.Status != test.status || len(p.Screening.Checks) != 3 {
			t.Fatalf("%v: %+v %v", test, p.Screening, err)
		}
	}
	if s.Pass != 1 || s.Fail != 3 || s.Unknown != 1 {
		t.Fatalf("%+v", s)
	}
	for _, raw := range []string{"", "NaN", "Inf"} {
		if err := s.assess(&sweepPublishedMetrics{PowerMarginW: raw}); err == nil {
			t.Fatal(raw)
		}
	}
	nan, inf := math.NaN(), math.Inf(1)
	for _, limits := range []SweepLimits{{MinTempC: &high, MaxTempC: &low}, {MinPowerMarginW: &nan}, {MaxTempC: &inf}} {
		if _, err := limits.start(); err == nil {
			t.Fatal(limits)
		}
	}
}

func TestSweepScreeningGridParityAndFormats(t *testing.T) {
	src := SweepSchemeSource{Preset: "scheme-3u-dd"}
	minPower, minTemp, maxTemp := 0.0, -60.0, 70.0
	limits := SweepLimits{&minPower, &minTemp, &maxTemp}
	params := SweepParams{Param: "ltan_hours", From: 6, To: 12, Step: 1, Limits: limits}
	series, err := RunSweepFromSource(src, params)
	if err != nil {
		t.Fatal(err)
	}
	grid, err := RunSweepGridFromSource(src, SweepGridParams{XParam: "ltan_hours", XMin: 6, XMax: 12, XSteps: 7, YParam: "altitude_m", YMin: 520000, YMax: 530000, YSteps: 2, Limits: limits})
	if err != nil {
		t.Fatal(err)
	}
	if s := series.Screening; s.Pass != 2 || s.Fail != 3 || s.Unknown != 2 {
		t.Fatalf("%+v", s)
	}
	if s := grid.Screening; s.Pass+s.Fail+s.Unknown != grid.PointCount {
		t.Fatalf("%+v", s)
	}
	for i, p := range series.Points {
		if !reflect.DeepEqual(p.sweepPublishedMetrics, grid.Points[i].sweepPublishedMetrics) {
			t.Fatalf("point %d", i)
		}
	}
	for _, format := range []string{"csv", "markdown", "json"} {
		a, err := FormatSweepReport(series, format)
		if err != nil {
			t.Fatal(err)
		}
		b, err := FormatSweepGridReport(grid, format)
		if err != nil {
			t.Fatal(err)
		}
		for _, body := range []string{a, b} {
			for _, token := range []string{"unknown", "temp_min_c", "pass", "fail", "missing", "unverified"} {
				if !strings.Contains(body, token) {
					t.Fatalf("%s 缺少 %s", format, token)
				}
			}
			if format == "csv" {
				rows, err := csv.NewReader(strings.NewReader(body)).ReadAll()
				if err != nil || (len(rows) != 8 && len(rows) != 15) {
					t.Fatalf("%v %d", err, len(rows))
				}
			}
		}
	}
	for _, bound := range []float64{-100, 100} {
		params.Limits = SweepLimits{MinPowerMarginW: &bound}
		result, err := RunSweepFromSource(src, params)
		if err != nil {
			t.Fatal(err)
		}
		if (bound < 0 && result.Screening.Pass != 7) || (bound > 0 && result.Screening.Fail != 7) {
			t.Fatal(result.Screening)
		}
	}
}

func TestScreenedSweepRoundTrip(t *testing.T) {
	v := 0.0
	report, err := RunSweepFromSource(SweepSchemeSource{Preset: "scheme-a"}, SweepParams{Param: "ltan_hours", From: 6, To: 7, Step: 1, Limits: SweepLimits{MinPowerMarginW: &v}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := ParseSweepReportJSON(raw)
	if err != nil || !reflect.DeepEqual(decoded, report) {
		t.Fatal(err)
	}
	summary, err := AttachCompareReportSweeps(CompareReport{}, []SweepReport{decoded})
	if err != nil || summary.Sweeps[0].Screening.Pass != 2 {
		t.Fatal(err)
	}
	var text strings.Builder
	writeCompareSweepAppendix(&text, summary.Sweeps)
	if !strings.Contains(text.String(), "power_margin_w >= 0 W") {
		t.Fatal(text.String())
	}
	for _, mutate := range []func(*SweepReport){
		func(r *SweepReport) { r.Screening = nil },
		func(r *SweepReport) { r.Screening.Pass++ },
		func(r *SweepReport) { r.Screening.Constraints[0].Unit = "K" },
		func(r *SweepReport) { r.Points[0].Screening.Status = "unknown" },
		func(r *SweepReport) { r.Points[0].Screening = nil },
	} {
		r, err := ParseSweepReportJSON(raw)
		if err != nil {
			t.Fatal(err)
		}
		mutate(&r)
		if validateSweepReportJSON(r) == nil {
			t.Fatal("接受了不一致的筛选结果")
		}
	}
}
