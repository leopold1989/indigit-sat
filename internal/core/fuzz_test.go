package core

import (
	"math"
	"os"
	"strings"
	"testing"
)

func FuzzValidateNumericBounds(f *testing.F) {
	for i, name := range []string{
		"scheme-a.json",
		"scheme-b.json",
		"scheme-6u-dd.json",
		"scheme-6u-am.json",
	} {
		raw, err := os.ReadFile("../../configs/schemes/" + name)
		if err != nil {
			f.Fatal(err)
		}
		s, err := unmarshalScheme(raw)
		if err != nil {
			f.Fatal(err)
		}
		if err := Validate(s); err != nil {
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
		s := fuzzPresetScheme(t, schemeIdx)
		mutateSchemeNumeric(&s, field, value)
		err := Validate(s)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("非法参数应返回可读错误")
			}
			return
		}
	})
}

func TestValidateRejectsNaNAltitude(t *testing.T) {
	s := exampleScheme(t)
	s.Orbit.AltitudeM.Value = math.NaN()
	if err := Validate(s); err == nil {
		t.Fatal("NaN 轨道高度应被拒绝")
	}
}

func TestValidateRejectsInfLTAN(t *testing.T) {
	s := exampleScheme(t)
	s.Orbit.NodalLocalTimeH.Value = math.Inf(1)
	if err := Validate(s); err == nil {
		t.Fatal("Inf 升交点地方时应被拒绝")
	}
}

func fuzzPresetScheme(t *testing.T, schemeIdx uint8) Scheme {
	t.Helper()
	names := []string{
		"scheme-a.json",
		"scheme-b.json",
		"scheme-6u-dd.json",
		"scheme-6u-am.json",
	}
	raw, err := os.ReadFile("../../configs/schemes/" + names[int(schemeIdx)%len(names)])
	if err != nil {
		t.Fatal(err)
	}
	s, err := unmarshalScheme(raw)
	if err != nil {
		t.Fatal(err)
	}
	return cloneScheme(s)
}

func cloneScheme(s Scheme) Scheme {
	out := s
	out.SolarArrays = append([]SolarArray(nil), s.SolarArrays...)
	out.Radiators = append([]Radiator(nil), s.Radiators...)
	out.Body.Faces = append([]BodyFace(nil), s.Body.Faces...)
	if s.Launch != nil {
		launch := *s.Launch
		out.Launch = &launch
	}
	if s.Assumptions.ConductanceNetwork != nil {
		net := *s.Assumptions.ConductanceNetwork
		net.Couplings = append([]ConductanceCoupling(nil), s.Assumptions.ConductanceNetwork.Couplings...)
		out.Assumptions.ConductanceNetwork = &net
	}
	if s.Assumptions.RecordedBusLoadW != nil {
		rec := *s.Assumptions.RecordedBusLoadW
		out.Assumptions.RecordedBusLoadW = &rec
	}
	return out
}

func mutateSchemeNumeric(s *Scheme, field uint8, value float64) {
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
