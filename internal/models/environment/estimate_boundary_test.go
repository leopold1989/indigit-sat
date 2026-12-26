package environment

import (
	"math"
	"strings"
	"testing"
)

func TestApplicabilityKeepsCylindricalUmbraAndLTANScope(t *testing.T) {
	text := Applicability()
	for _, want := range []string{
		"circular SSO approximation",
		"cylindrical umbra",
		"no penumbra",
		"LTAN beta mapping",
		"LTDN is not computed",
		"solar_declination_rad",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("适用域缺少 %q: %s", want, text)
		}
	}
	if strings.Contains(text, "verified") || strings.Contains(text, "SAT-REQ-007") {
		t.Fatal("适用域文字不应写成科学验收结论")
	}
}

func TestEvaluateRejectsIncompleteAndNonFiniteOrbitAssumptions(t *testing.T) {
	base := Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     12,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	}
	if _, err := Evaluate(base); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		mut  func(*Inputs)
		want string
	}{
		{name: "zero altitude", mut: func(in *Inputs) { in.AltitudeM = 0 }, want: "轨道假设不完整"},
		{name: "zero radius", mut: func(in *Inputs) { in.EarthRadiusM = 0 }, want: "轨道假设不完整"},
		{name: "zero mu", mut: func(in *Inputs) { in.Mu = 0 }, want: "轨道假设不完整"},
		{name: "zero j2", mut: func(in *Inputs) { in.J2 = 0 }, want: "轨道假设不完整"},
		{name: "zero period", mut: func(in *Inputs) { in.SunSyncPeriodS = 0 }, want: "轨道假设不完整"},
		{name: "overflow axis", mut: func(in *Inputs) {
			in.AltitudeM = math.MaxFloat64
			in.EarthRadiusM = math.MaxFloat64
		}, want: "平均运动不是有限正数"},
		{name: "infinite mu", mut: func(in *Inputs) { in.Mu = math.Inf(1) }, want: "平均运动不是有限正数"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			tc.mut(&in)
			got, err := Evaluate(in)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Evaluate = %+v %v，想要 %q", got, err, tc.want)
			}
			if got != (Estimate{}) {
				t.Fatalf("失败时不应带回半份估算: %+v", got)
			}
		})
	}
}

func TestBetaFromLTANClampsRoundoffAndKeepsTerminatorGeometry(t *testing.T) {
	over, err := betaFromLTAN(0.10471975511965977, 1.4660765716752369, 18)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(over-math.Pi/2) > 1e-12 {
		t.Fatalf("略大于 1 的正弦应夹到 +pi/2，得到 %g", over)
	}
	under, err := betaFromLTAN(0.10471975511965977, -1.4660765716752369, 6)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(under+math.Pi/2) > 1e-12 {
		t.Fatalf("略小于 -1 的正弦应夹到 -pi/2，得到 %g", under)
	}

	noon := mustEval(t, 500000, 12)
	dawn := mustEval(t, 500000, 6)
	dusk := mustEval(t, 500000, 18)
	if math.Abs(noon.BetaRad) > 1e-12 {
		t.Fatalf("LTAN 12 h、赤纬 0 的 beta = %g", noon.BetaRad)
	}
	if dawn.EclipseFraction != 0 || dusk.EclipseFraction != 0 {
		t.Fatalf("晨昏轨地影分数 dawn=%g dusk=%g", dawn.EclipseFraction, dusk.EclipseFraction)
	}
	if math.Abs(dawn.BetaRad+dusk.BetaRad) > 1e-12 {
		t.Fatalf("LTAN 6 h 与 18 h 的 beta 应反号: %g %g", dawn.BetaRad, dusk.BetaRad)
	}
	if noon.SunlitFraction+noon.EclipseFraction != 1 {
		t.Fatalf("日照分数与地影分数应互补: %+v", noon)
	}
	if noon.PeriodS <= 0 || noon.SemiMajorAxisM != 6878137 {
		t.Fatalf("500 km 圆轨道周期或半长轴 = %+v", noon)
	}
}

func TestEclipseFractionAndInEclipseCoverCylinderBoundaries(t *testing.T) {
	fraction, half, err := eclipseFraction(6378137, 500000, math.Pi/2)
	if err != nil || fraction != 0 || half != 0 {
		t.Fatalf("|beta|=pi/2 时圆柱本影应无地影: %g %g %v", fraction, half, err)
	}
	fraction, half, err = eclipseFraction(math.Inf(1), 500000, 0)
	if err == nil || !strings.Contains(err.Error(), "有限数") {
		t.Fatalf("非有限半径应拒绝，得到 %g %g %v", fraction, half, err)
	}

	noon := mustEval(t, 500000, 12)
	if noon.EclipseHalfAngleRad <= 0 {
		t.Fatal("LTAN 12 h 应有正的地影半角")
	}
	if InEclipse(0, noon.EclipseHalfAngleRad) {
		t.Fatal("轨道正午不应在地影里")
	}
	if !InEclipse(math.Pi, noon.EclipseHalfAngleRad) {
		t.Fatal("轨道午夜应在地影里")
	}
	if !InEclipse(-math.Pi, noon.EclipseHalfAngleRad) {
		t.Fatal("psi=-pi 应折回午夜并判为地影")
	}
	if !InEclipse(3*math.Pi, noon.EclipseHalfAngleRad) {
		t.Fatal("超出 (−π, π] 的午夜样本仍应判为地影")
	}
	if InEclipse(0, 0) || InEclipse(math.Pi, -0.1) {
		t.Fatal("半角不为正时没有地影")
	}

	sun := SunDirection(noon.BetaRad, math.Pi)
	if math.Abs(sun.X) > 1e-12 || math.Abs(sun.Y) > 1e-12 || math.Abs(sun.Z-1) > 1e-12 {
		t.Fatalf("beta=0、午夜太阳应在天底，得到 %+v", sun)
	}
}
