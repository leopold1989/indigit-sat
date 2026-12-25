package application

import (
	"math"
	"os"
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
