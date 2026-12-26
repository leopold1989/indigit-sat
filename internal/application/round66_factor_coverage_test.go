package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestDeriveSingleFactorRejectsMismatchedCompanions(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")

	cases := []struct {
		name   string
		factor string
		mutate func(*core.Scheme)
		want   string
	}{
		{"altitude-unit", FactorAltitude, func(s *core.Scheme) { s.Orbit.AltitudeM.Unit = "km" }, "高度单位不一致"},
		{"altitude-same", FactorAltitude, func(s *core.Scheme) {}, "轨道高度没有变化"},
		{"ltan-unit", FactorLTAN, func(s *core.Scheme) { s.Orbit.NodalLocalTimeH.Unit = "min" }, "升交点地方时的单位或 node_kind 不一致"},
		{"attitude-frame", FactorAttitude, func(s *core.Scheme) { s.Assumptions.Attitude = "other" }, "本体坐标不一致，不能只改姿态模式"},
		{"attitude-source", FactorAttitude, func(s *core.Scheme) { s.Assumptions.AttitudeMode.Source = core.SourceEstimated }, "姿态模式的来源类别不一致"},
		{"pointing-frame", FactorArrayPointing, func(s *core.Scheme) { s.Assumptions.Attitude = "other" }, "本体坐标不一致，不能只改帆板指向"},
		{"pointing-mode", FactorArrayPointing, func(s *core.Scheme) { s.Assumptions.AttitudeMode.Mode = core.AttitudeModeVelocityRollToZenith }, "姿态模式不一致，不能只改帆板指向"},
		{"pointing-source", FactorArrayPointing, func(s *core.Scheme) { s.Assumptions.ArrayPointing.Source = core.SourceEstimated }, "帆板指向的来源类别不一致"},
		{"battery-usable", FactorBatteryCapacity, func(s *core.Scheme) { s.Assumptions.Battery.UsableFraction.Value = 0.5 }, "可用比例不一致"},
		{"battery-efficiency", FactorBatteryCapacity, func(s *core.Scheme) { s.Assumptions.Battery.ChargeDischargeEfficiency.Value = 0.8 }, "充放电效率不一致"},
		{"battery-unit", FactorBatteryCapacity, func(s *core.Scheme) { s.Assumptions.Battery.EnergyCapacityJ.Unit = "kJ" }, "蓄电池容量单位不一致"},
		{"battery-source", FactorBatteryCapacity, func(s *core.Scheme) { s.Assumptions.Battery.EnergyCapacityJ.Source = core.SourceEstimated }, "蓄电池容量的来源类别不一致"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			other := base
			tc.mutate(&other)
			_, err := DeriveSingleFactor(base, other, tc.factor)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误 = %v，期望包含 %q", err, tc.want)
			}
		})
	}
}

func TestAlbedoAndEarthIRRejectSolarConstantMismatch(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")

	albedo := base
	albedo.Assumptions.Albedo.Value = 0.4
	albedo.Assumptions.SolarConstantWM2.Value = base.Assumptions.SolarConstantWM2.Value + 1
	if err := albedoFactor(base, albedo); err == nil || !strings.Contains(err.Error(), "太阳常数不一致，不能只改反照率") {
		t.Fatalf("反照率太阳常数错误 = %v", err)
	}

	earthIR := base
	earthIR.Assumptions.EarthIRWM2.Value = base.Assumptions.EarthIRWM2.Value + 1
	earthIR.Assumptions.SolarConstantWM2.Value = base.Assumptions.SolarConstantWM2.Value + 1
	if err := earthIRFactor(base, earthIR); err == nil || !strings.Contains(err.Error(), "太阳常数不一致，不能只改地球红外通量") {
		t.Fatalf("地球红外太阳常数错误 = %v", err)
	}
}

func TestSoleArrayFieldRejectsEmptyCountAndPartialWing(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	if len(base.SolarArrays) == 0 {
		t.Fatal("方案 A 应有发电表面")
	}

	empty := base
	empty.SolarArrays = nil
	if err := arrayIREmissivityFactor(empty, base); err == nil || !strings.Contains(err.Error(), "没有发电表面") {
		t.Fatalf("空帆板错误 = %v", err)
	}

	if len(base.SolarArrays) < 2 {
		extra := base.SolarArrays[0]
		base.SolarArrays = append(append([]core.SolarArray{}, base.SolarArrays...), extra)
	}
	short := base
	short.SolarArrays = append([]core.SolarArray{}, base.SolarArrays[:1]...)
	if err := arrayIREmissivityFactor(base, short); err == nil || !strings.Contains(err.Error(), "发电表面数量不一致") {
		t.Fatalf("数量不一致错误 = %v", err)
	}

	partial := base
	partial.SolarArrays = append([]core.SolarArray{}, base.SolarArrays...)
	partial.SolarArrays[0].IREmissivity = 0.7
	if err := arrayIREmissivityFactor(base, partial); err == nil {
		t.Fatal("只改一翼应拒绝")
	}

	outOfRange := base
	outOfRange.SolarArrays = append([]core.SolarArray{}, base.SolarArrays...)
	for i := range outOfRange.SolarArrays {
		outOfRange.SolarArrays[i].IREmissivity = 1.2
	}
	if err := arrayIREmissivityFactor(base, outOfRange); err == nil || !strings.Contains(err.Error(), "帆板红外发射率必须在 [0, 1]") {
		t.Fatalf("发射率越界错误 = %v", err)
	}
}

func TestRequireReadableMoveRejectsListedDiff(t *testing.T) {
	cmp := Comparison{
		Rows:                []Row{{Name: "array_generation_w", Diff: 2, DiffPresent: true}},
		UnchangedQuantities: []string{"array_generation_w"},
	}
	err := requireReadableMove(cmp, []string{"array_generation_w"}, 1, "反照率")
	if err == nil || !strings.Contains(err.Error(), "有差值，却被写成不变") {
		t.Fatalf("列入不变的可读差值错误 = %v", err)
	}
}
