package application

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

const fuzzSourceSHA256 = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func FuzzRunNumericBounds(f *testing.F) {
	for i, name := range []string{
		"scheme-a.json",
		"scheme-b.json",
		"scheme-6u-dd.json",
		"scheme-6u-am.json",
	} {
		s, _, err := schemejson.Load("../../configs/schemes/" + name)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(uint8(i), uint8(0), s.Orbit.AltitudeM.Value)
		f.Add(uint8(i), uint8(1), s.Orbit.NodalLocalTimeH.Value)
		f.Add(uint8(i), uint8(2), 0.0)
		f.Add(uint8(i), uint8(3), -1.0)
		f.Add(uint8(i), uint8(4), math.MaxFloat64)
		f.Add(uint8(i), uint8(5), math.NaN())
		f.Add(uint8(i), uint8(6), math.Inf(1))
		f.Add(uint8(i), uint8(7), math.Inf(-1))
	}
	f.Fuzz(func(t *testing.T, schemeIdx, field uint8, value float64) {
		s := fuzzLoadPreset(t, schemeIdx)
		fuzzMutateSchemeNumeric(&s, field, value)
		result, err := Run(s, fuzzSourceSHA256)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("非法参数应返回可读错误")
			}
			return
		}
		assertFiniteRun(t, result)
	})
}

func FuzzParseSweepReportJSON(f *testing.F) {
	for _, path := range []string{
		"../../workbench/public/fixtures/sweep-altitude.json",
		"../../workbench/public/fixtures/sweep-ltan.json",
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(raw)
	}
	f.Add([]byte(`{}`))
	f.Add([]byte(`[]`))
	f.Add([]byte(`null`))
	f.Add([]byte(``))
	f.Add([]byte(`{"headline":"indigit-sat sweep"}`))
	f.Add([]byte(`{"headline":1,"points":"bad"}`))
	f.Add([]byte(`{"points":[]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		report, err := ParseSweepReportJSON(data)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("畸形扫频 JSON 应返回可读错误")
			}
			return
		}
		if report.PointCount != len(report.Points) {
			t.Fatalf("解析成功后 point_count = %d，points = %d", report.PointCount, len(report.Points))
		}
	})
}

func FuzzSweepGridBounds(f *testing.F) {
	f.Add(uint8(0), uint8(0), uint8(1), 500000.0, 600000.0, 5, 6.0, 12.0, 5)
	f.Add(uint8(0), uint8(0), uint8(1), 500000.0, 600000.0, 2, 6.0, 10.5, 2)
	f.Add(uint8(1), uint8(2), uint8(3), 54000.0, 108000.0, 3, 0.28, 0.32, 3)
	f.Add(uint8(0), uint8(0), uint8(0), 500000.0, 600000.0, 3, 6.0, 12.0, 3)
	f.Add(uint8(0), uint8(0), uint8(1), math.NaN(), 600000.0, 3, 6.0, 12.0, 3)
	f.Add(uint8(0), uint8(0), uint8(1), 500000.0, math.Inf(1), 3, 6.0, 12.0, 3)
	f.Add(uint8(0), uint8(0), uint8(1), 500000.0, 600000.0, 1, 6.0, 12.0, 3)
	f.Add(uint8(0), uint8(0), uint8(1), 500000.0, 600000.0, 12, 6.0, 12.0, 3)
	f.Add(uint8(0), uint8(0), uint8(1), 500000.0, 600000.0, 9, 6.0, 12.0, 8)
	f.Add(uint8(0), uint8(0), uint8(1), 600000.0, 500000.0, 3, 6.0, 12.0, 3)
	f.Add(uint8(0), uint8(0), uint8(1), -1.0, 600000.0, 2, 6.0, 12.0, 2)
	f.Add(uint8(0), uint8(0), uint8(1), 500000.0, 600000.0, 2, 6.0, 24.0, 2)
	f.Fuzz(func(t *testing.T, schemeIdx, xIdx, yIdx uint8, xMin, xMax float64, xSteps int, yMin, yMax float64, ySteps int) {
		scheme := fuzzLoadPreset(t, schemeIdx)
		params := SweepGridParams{
			Scheme:       scheme,
			SourceSHA256: fuzzSourceSHA256,
			XParam:       SweepParamNames[int(xIdx)%len(SweepParamNames)],
			XMin:         xMin,
			XMax:         xMax,
			XSteps:       xSteps,
			YParam:       SweepParamNames[int(yIdx)%len(SweepParamNames)],
			YMin:         yMin,
			YMax:         yMax,
			YSteps:       ySteps,
		}
		report, err := RunSweepGrid(params)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("非法网格参数应返回可读错误")
			}
			return
		}
		if report.PointCount != report.XSteps*report.YSteps || report.PointCount != len(report.Points) {
			t.Fatalf("成功后点数不一致: point_count=%d x_steps=%d y_steps=%d points=%d", report.PointCount, report.XSteps, report.YSteps, len(report.Points))
		}
		assertFiniteSweepGrid(t, report)
	})
}

func TestRunRejectsNaNAltitudeWithoutPanic(t *testing.T) {
	s := fuzzLoadPreset(t, 0)
	s.Orbit.AltitudeM.Value = math.NaN()
	if _, err := Run(s, fuzzSourceSHA256); err == nil {
		t.Fatal("NaN 轨道高度应被拒绝")
	}
}

func TestParseSweepReportJSONRejectsEmptyObject(t *testing.T) {
	_, err := ParseSweepReportJSON([]byte(`{}`))
	if err == nil {
		t.Fatal("空对象应被拒绝")
	}
	if strings.TrimSpace(err.Error()) == "" {
		t.Fatal("拒绝空对象时应返回可读错误")
	}
}

func fuzzLoadPreset(t *testing.T, schemeIdx uint8) core.Scheme {
	t.Helper()
	names := []string{
		"scheme-a.json",
		"scheme-b.json",
		"scheme-6u-dd.json",
		"scheme-6u-am.json",
	}
	s, _, err := schemejson.Load("../../configs/schemes/" + names[int(schemeIdx)%len(names)])
	if err != nil {
		t.Fatal(err)
	}
	return fuzzCloneScheme(s)
}

func fuzzCloneScheme(s core.Scheme) core.Scheme {
	out := s
	out.SolarArrays = append([]core.SolarArray(nil), s.SolarArrays...)
	out.Radiators = append([]core.Radiator(nil), s.Radiators...)
	out.Body.Faces = append([]core.BodyFace(nil), s.Body.Faces...)
	if s.Launch != nil {
		launch := *s.Launch
		out.Launch = &launch
	}
	if s.Assumptions.ConductanceNetwork != nil {
		net := *s.Assumptions.ConductanceNetwork
		net.Couplings = append([]core.ConductanceCoupling(nil), s.Assumptions.ConductanceNetwork.Couplings...)
		out.Assumptions.ConductanceNetwork = &net
	}
	if s.Assumptions.RecordedBusLoadW != nil {
		rec := *s.Assumptions.RecordedBusLoadW
		out.Assumptions.RecordedBusLoadW = &rec
	}
	return out
}

func fuzzMutateSchemeNumeric(s *core.Scheme, field uint8, value float64) {
	switch field % 12 {
	case 0:
		s.Orbit.AltitudeM.Value = value
	case 1:
		s.Orbit.NodalLocalTimeH.Value = value
	case 2:
		if len(s.SolarArrays) > 0 {
			s.SolarArrays[0].WidthM = value
			if len(s.SolarArrays) > 1 {
				s.SolarArrays[1].WidthM = value
			}
		}
	case 3:
		if len(s.SolarArrays) > 0 {
			s.SolarArrays[0].CellEfficiency = value
			if len(s.SolarArrays) > 1 {
				s.SolarArrays[1].CellEfficiency = value
			}
		}
	case 4:
		s.Assumptions.Battery.EnergyCapacityJ.Value = value
	case 5:
		s.Assumptions.SunlitLoadW.Value = value
	case 6:
		s.Assumptions.EclipseLoadW.Value = value
	case 7:
		if len(s.Radiators) > 0 {
			s.Radiators[0].WidthM = value
		}
	case 8:
		if len(s.Radiators) > 0 {
			s.Radiators[0].IREmissivity = value
		}
	case 9:
		s.Assumptions.SolarConstantWM2.Value = value
	case 10:
		s.Assumptions.Albedo.Value = value
	case 11:
		s.Assumptions.EarthIRWM2.Value = value
	}
}

func assertFiniteSweepGrid(t *testing.T, report SweepGridReport) {
	t.Helper()
	check := func(name, raw string) {
		if raw == "" || raw == "missing" {
			return
		}
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return
		}
		if !umath.Finite(value) {
			t.Fatalf("%s 在成功网格后不是有限数: %s", name, raw)
		}
	}
	check("x_min", report.XMin)
	check("x_max", report.XMax)
	check("y_min", report.YMin)
	check("y_max", report.YMax)
	for _, value := range report.XValues {
		check("x_value", value)
	}
	for _, value := range report.YValues {
		check("y_value", value)
	}
	for _, point := range report.Points {
		check("x_value", point.XValue)
		check("y_value", point.YValue)
		check("illumination_sunlit_fraction", point.IlluminationSunlitFraction)
		check("eclipse_duration_s", point.EclipseDurationS)
		check("array_generation_w", point.ArrayGenerationW)
		check("bus_load_w", point.BusLoadW)
		check("power_margin_w", point.PowerMarginW)
		check("temp_min_c", point.TempMinC)
		check("temp_max_c", point.TempMaxC)
		check("body_temperature_envelope_low_k", point.BodyTemperatureEnvelopeLowK)
		check("body_temperature_envelope_high_k", point.BodyTemperatureEnvelopeHighK)
		check("array_temperature_envelope_low_k", point.ArrayTemperatureEnvelopeLowK)
		check("array_temperature_envelope_high_k", point.ArrayTemperatureEnvelopeHighK)
	}
}

func assertFiniteRun(t *testing.T, result Result) {
	t.Helper()
	check := func(name string, present bool, value float64) {
		if present && !umath.Finite(value) {
			t.Fatalf("%s 在成功运行后不是有限数: %v", name, value)
		}
	}
	for _, row := range result.Values {
		check(row.Name, row.Present, row.Value)
	}
	for _, row := range result.Auxiliary {
		check(row.Name, row.Present, row.Value)
	}
	for _, row := range result.Ledger.Terms {
		check(row.Name, row.Present, row.Value)
	}
	for _, row := range result.Eclipse.Terms {
		check(row.Name, row.Present, row.Value)
	}
}
