package power

import (
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func coeffWing() geometry.Surface {
	return geometry.Surface{
		Name:                           "wing",
		Role:                           geometry.RoleSolarArray,
		Area:                           1,
		Normal:                         umath.Vec3{Z: -1},
		CellEfficiency:                 0.3,
		PackingFactor:                  1,
		EfficiencyTemperatureCoeffPerK: -0.005,
		GeneratesPower:                 true,
	}
}

func TestSharedEfficiencyTemperatureCoeffRejectsMismatchAndRange(t *testing.T) {
	passive := coeffWing()
	passive.GeneratesPower = false
	passive.EfficiencyTemperatureCoeffPerK = -0.004
	got, err := SharedEfficiencyTemperatureCoeff([]geometry.Surface{passive, coeffWing()})
	if err != nil || got != -0.005 {
		t.Fatalf("非发电表面不应参与共同系数: %g %v", got, err)
	}
	unequal := []geometry.Surface{coeffWing(), coeffWing()}
	unequal[1].EfficiencyTemperatureCoeffPerK = -0.004
	if _, err := SharedEfficiencyTemperatureCoeff(unequal); err == nil {
		t.Fatal("两翼温度系数不同应拒绝")
	}
	bad := coeffWing()
	bad.EfficiencyTemperatureCoeffPerK = -0.007
	if _, err := SharedEfficiencyTemperatureCoeff([]geometry.Surface{bad}); err == nil {
		t.Fatal("低于 -0.006 的系数应拒绝")
	}
	bad.EfficiencyTemperatureCoeffPerK = 0.001
	if _, err := SharedEfficiencyTemperatureCoeff([]geometry.Surface{bad}); err == nil {
		t.Fatal("正温度系数应拒绝")
	}
	none, err := SharedEfficiencyTemperatureCoeff(nil)
	if err != nil || none != 0 {
		t.Fatalf("空表面共同系数 = %g %v", none, err)
	}
}

func TestEfficiencyAtArrayTemperatureRejectsOutOfRangeEta(t *testing.T) {
	hot, err := EfficiencyAtArrayTemperature(0.3, -0.005, 320, true)
	if err != nil {
		t.Fatal(err)
	}
	want := 0.3 * (1 + -0.005*(320-AssumedEfficiencyReferenceK))
	if math.Abs(hot-want) > 1e-15 {
		t.Fatalf("320 K 效率 = %g，想要 %g", hot, want)
	}
	if hot >= 0.3 {
		t.Fatal("负系数在参考温度以上应降低效率")
	}
	cold, err := EfficiencyAtArrayTemperature(0.3, -0.005, 280, true)
	if err != nil {
		t.Fatal(err)
	}
	if cold <= 0.3 {
		t.Fatal("负系数在参考温度以下的线性外推会提高效率；这不是可靠冷况增益")
	}
	if _, err := EfficiencyAtArrayTemperature(1, -0.006, 100, true); err == nil {
		t.Fatal("修正后效率超过 1 应拒绝，不钳位")
	}
	if _, err := EfficiencyAtArrayTemperature(0.3, -0.006, 500, true); err == nil {
		t.Fatal("修正后效率低于 0 应拒绝，不钳位")
	}
	if _, err := EfficiencyAtArrayTemperature(0.3, -0.005, math.NaN(), true); err == nil {
		t.Fatal("非有限温度应拒绝")
	}
}

func TestOrbitAverageCorrectedNUsesArrayTemperatureOnce(t *testing.T) {
	surfaces := []geometry.Surface{coeffWing()}
	sunlit := environment.Estimate{}
	temps := []ArrayNodeSample{{Kelvin: AssumedEfficiencyReferenceK, Present: true}}
	got, err := OrbitAverageCorrectedN(surfaces, sunlit, 1000, 1, core.ArrayPointingSunFacing, temps)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-300) > 1e-9 {
		t.Fatalf("参考温度上的对日发电 = %g，想要 300", got)
	}

	hot := []ArrayNodeSample{{Kelvin: 320, Present: true}}
	gotHot, err := OrbitAverageCorrectedN(surfaces, sunlit, 1000, 1, core.ArrayPointingSunFacing, hot)
	if err != nil {
		t.Fatal(err)
	}
	wantHot := 1000 * 0.3 * (1 + -0.005*(320-AssumedEfficiencyReferenceK))
	if math.Abs(gotHot-wantHot) > 1e-9 {
		t.Fatalf("320 K 修正发电 = %g，想要 %g", gotHot, wantHot)
	}
	if gotHot >= got {
		t.Fatal("高于 300 K 时负系数应降低发电")
	}

	withEOL := []geometry.Surface{coeffWing()}
	withEOL[0].EOLDegradation = 0.03
	gotEOL, err := OrbitAverageCorrectedN(withEOL, sunlit, 1000, 1, core.ArrayPointingSunFacing, hot)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(gotEOL-gotHot*0.97) > 1e-9 {
		t.Fatalf("温度修正后再乘寿命末期 = %g，想要 %g", gotEOL, gotHot*0.97)
	}

	back := []geometry.Surface{coeffWing()}
	back[0].Normal = umath.Vec3{Z: 1}
	miss, err := OrbitAverageCorrectedN(back, sunlit, 1000, 1, core.ArrayPointingBodyFixed, []ArrayNodeSample{{Present: false}})
	if err != nil || miss != 0 {
		t.Fatalf("背面入射不要求温度，发电 = %g %v", miss, err)
	}

	if _, err := OrbitAverageCorrectedN(surfaces, sunlit, 1000, 0, core.ArrayPointingSunFacing, nil); err == nil {
		t.Fatal("空样本应拒绝")
	}
	if _, err := OrbitAverageCorrectedN(surfaces, sunlit, 1000, 2, core.ArrayPointingSunFacing, temps); err == nil {
		t.Fatal("温度样本数不一致应拒绝")
	}
	if _, err := OrbitAverageCorrectedN(surfaces, sunlit, 1000, 1, "tracking_law", temps); err == nil {
		t.Fatal("未知指向应拒绝")
	}
	unequal := []geometry.Surface{coeffWing(), coeffWing()}
	unequal[1].EfficiencyTemperatureCoeffPerK = -0.004
	if _, err := OrbitAverageCorrectedN(unequal, sunlit, 1000, 1, core.ArrayPointingSunFacing, temps); err == nil {
		t.Fatal("两翼温度系数不同应拒绝")
	}
	unequalIAM := []geometry.Surface{coeffWing()}
	unequalIAM[0].IamB0 = 6
	if _, err := OrbitAverageCorrectedN(unequalIAM, sunlit, 1000, 1, core.ArrayPointingSunFacing, temps); err == nil {
		t.Fatal("超范围 IAM 应拒绝")
	}
}
