package environment

import (
	"math"
	"testing"
)

func TestSunDirectionAtNoon(t *testing.T) {
	sun := SunDirection(0, 0)
	if math.Abs(sun.X) > 1e-12 || math.Abs(sun.Y) > 1e-12 || math.Abs(sun.Z+1) > 1e-12 {
		t.Fatalf("β=0、轨道正午时太阳应在天顶，得到 %+v", sun)
	}
}

func TestEclipseFormulaAtBetaZero(t *testing.T) {
	// 小时参数是 LTAN。数字来自本文件所写公式的独立演算，不是在轨测量。
	est, err := Evaluate(Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     12,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(est.BetaRad) > 1e-12 {
		t.Fatalf("分点、小时 12 的 beta 应为 0，得到 %g", est.BetaRad)
	}
	if math.Abs(est.EclipseFraction-0.37788152119137147) > 1e-9 {
		t.Fatalf("地影分数 = %g", est.EclipseFraction)
	}
	wantInc := 97.40178492000697 * math.Pi / 180
	if math.Abs(est.InclinationRad-wantInc) > 1e-9 {
		t.Fatalf("倾角 = %g", est.InclinationRad)
	}
}

func TestTerminatorHourHasNoEclipse(t *testing.T) {
	noon := mustEval(t, 500000, 12)
	terminator := mustEval(t, 500000, 6)
	if terminator.EclipseFraction != 0 {
		t.Fatalf("小时 6 在这个估算里不应有地影，得到 %g", terminator.EclipseFraction)
	}
	if terminator.SunlitFraction <= noon.SunlitFraction {
		t.Fatal("这个估算里，小时 6 的日照分数应高于小时 12。这不是科学验收。")
	}
}

func TestHighAltitudeHasNoRealSunSyncInclination(t *testing.T) {
	_, err := Evaluate(Inputs{
		AltitudeM:           20000000,
		NodalLocalTimeH:     6,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	})
	if err == nil {
		t.Fatal("20000 km 在这些假设下不应给出实数太阳同步倾角")
	}
}

func mustEval(t *testing.T, altitude, hour float64) Estimate {
	t.Helper()
	est, err := Evaluate(Inputs{
		AltitudeM:           altitude,
		NodalLocalTimeH:     hour,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	return est
}
