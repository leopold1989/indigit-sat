package application

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

// busLoadMatchW 是一致性记录与合成结果允许的绝对差，单位 W。
// 它只用来拒绝写错的记录，不是功率裕度的可读门槛。
const busLoadMatchW = 1e-9

// ComposeBusLoadW 用已经发表的日照分数合成轨道平均母线负载。
// bus_load_w = sunlit_load_w × sunlit_fraction + eclipse_load_w × (1 - sunlit_fraction)。
// sunlit_fraction 必须是 illumination_sunlit_fraction，不另建照度模型。
// 返回值是 simulated 派生量，不是假定输入。
func ComposeBusLoadW(sunlitLoadW, eclipseLoadW, sunlitFraction float64) (float64, error) {
	if !umath.Finite(sunlitLoadW) || !umath.Finite(eclipseLoadW) || !umath.Finite(sunlitFraction) {
		return 0, fmt.Errorf("日照负载、地影负载或日照分数不是有限数")
	}
	if sunlitFraction < 0 || sunlitFraction > 1 {
		return 0, fmt.Errorf("日照分数必须在 [0, 1]")
	}
	if sunlitLoadW < 0 || eclipseLoadW < 0 {
		return 0, fmt.Errorf("区间负载不能为负")
	}
	load := sunlitLoadW*sunlitFraction + eclipseLoadW*(1-sunlitFraction)
	if !umath.Finite(load) || load < 0 {
		return 0, fmt.Errorf("合成的轨道平均母线负载不是有限的非负数")
	}
	return load, nil
}

// CheckRecordedBusLoad 在方案 JSON 写了 bus_load_w 时核对它与合成结果一致。
// 没有这条记录时直接通过。不一致则拒绝，不把记录当成独立输入。
func CheckRecordedBusLoad(s core.Scheme) error {
	if s.Assumptions.RecordedBusLoadW == nil {
		return nil
	}
	est, err := estimateOf(s)
	if err != nil {
		return err
	}
	load, err := ComposeBusLoadW(s.Assumptions.SunlitLoadW.Value, s.Assumptions.EclipseLoadW.Value, est.SunlitFraction)
	if err != nil {
		return err
	}
	return matchBusLoadRecord(s.Assumptions.RecordedBusLoadW, load)
}

func resolveBusLoad(s core.Scheme, sunlitFraction float64) (float64, error) {
	load, err := ComposeBusLoadW(s.Assumptions.SunlitLoadW.Value, s.Assumptions.EclipseLoadW.Value, sunlitFraction)
	if err != nil {
		return 0, err
	}
	if err := matchBusLoadRecord(s.Assumptions.RecordedBusLoadW, load); err != nil {
		return 0, err
	}
	return load, nil
}

func matchBusLoadRecord(rec *core.Quantity, load float64) error {
	if rec == nil {
		return nil
	}
	if rec.Unit != "W" {
		return fmt.Errorf("assumptions.bus_load_w 只是合成结果的一致性记录，单位必须是 W")
	}
	if rec.Source != core.OutputMarkingSimulated {
		return fmt.Errorf("assumptions.bus_load_w 只是合成结果的一致性记录，来源必须是 simulated")
	}
	if !umath.Finite(rec.Value) || math.Abs(rec.Value-load) > busLoadMatchW {
		return fmt.Errorf("assumptions.bus_load_w 与日照负载和地影负载按日照分数的合成不一致")
	}
	return nil
}

func estimateOf(s core.Scheme) (environment.Estimate, error) {
	return environment.Evaluate(environment.Inputs{
		AltitudeM:           s.Orbit.AltitudeM.Value,
		NodalLocalTimeH:     s.Orbit.NodalLocalTimeH.Value,
		EarthRadiusM:        s.Assumptions.EarthRadiusM.Value,
		Mu:                  s.Assumptions.MuM3S2.Value,
		J2:                  s.Assumptions.J2.Value,
		SunSyncPeriodS:      s.Assumptions.SunSyncPeriodS.Value,
		SolarDeclinationRad: s.Assumptions.SolarDeclinationRad.Value,
	})
}
