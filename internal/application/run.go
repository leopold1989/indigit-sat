// Package application 冻结方案、运行未验证估算，并比较两个方案。
//
// 科学状态保持 unverified。计算量标记为 simulated。
package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/power"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

// Marked 是一行可打印的量。Present 为 false 时不得把 Value 当成结果。
type Marked struct {
	Name    string
	Unit    string
	Marking string
	Value   float64
	Present bool
}

// Result 是一次已跑完的估算。ScientificStatus 不是验收通过。
type Result struct {
	SchemeID         string
	FrozenIdentity   string
	SourceSHA256     string
	ScientificStatus string
	OutputMarking    string
	NodeKind         string
	ModelID          string
	Values           []Marked
	Auxiliary        []Marked
	Notes            []string
}

// Run 校验方案并计算对照量。校验失败时不返回可发布的结果。
func Run(s core.Scheme, sourceSHA256 string) (Result, error) {
	if len(sourceSHA256) != 64 {
		return Result{}, fmt.Errorf("缺少源文件 SHA-256")
	}
	if err := core.Validate(s); err != nil {
		return Result{}, err
	}
	identity, _, err := core.Identity(s)
	if err != nil {
		return Result{}, err
	}
	model, err := geometry.Build(s)
	if err != nil {
		return Result{}, err
	}
	est, err := environment.Evaluate(environment.Inputs{
		AltitudeM:           s.Orbit.AltitudeM.Value,
		NodalLocalTimeH:     s.Orbit.NodalLocalTimeH.Value,
		EarthRadiusM:        s.Assumptions.EarthRadiusM.Value,
		Mu:                  s.Assumptions.MuM3S2.Value,
		J2:                  s.Assumptions.J2.Value,
		SunSyncPeriodS:      s.Assumptions.SunSyncPeriodS.Value,
		SolarDeclinationRad: s.Assumptions.SolarDeclinationRad.Value,
	})
	if err != nil {
		return Result{}, err
	}
	solar := s.Assumptions.SolarConstantWM2.Value
	generated := power.OrbitAverageWatts(model.Surfaces, est, solar)
	env := thermal.SteadyEnvelope(model.Surfaces, est, solar, s.Assumptions.Albedo.Value, s.Assumptions.EarthIRWM2.Value, s.Assumptions.BusLoadW.Value)
	margin := generated - s.Assumptions.BusLoadW.Value
	if !umath.Finite(generated) || !umath.Finite(margin) || !umath.Finite(est.PeriodS) || !umath.Finite(est.SunlitFraction) {
		return Result{}, fmt.Errorf("估算没有得到有限数")
	}

	values := []Marked{
		{Name: "orbit_altitude_m", Unit: "m", Marking: s.Orbit.AltitudeM.Source, Value: s.Orbit.AltitudeM.Value, Present: true},
		{Name: "nodal_local_time_h", Unit: "h", Marking: s.Orbit.NodalLocalTimeH.NodeKind, Value: s.Orbit.NodalLocalTimeH.Value, Present: true},
		{Name: "illumination_sunlit_fraction", Unit: "1", Marking: core.OutputMarkingSimulated, Value: est.SunlitFraction, Present: true},
		{Name: "eclipse_duration_s", Unit: "s", Marking: core.OutputMarkingSimulated, Value: est.EclipseFraction * est.PeriodS, Present: true},
		{Name: "power_margin_w", Unit: "W", Marking: core.OutputMarkingSimulated, Value: margin, Present: true},
		{Name: "temperature_envelope_low_k", Unit: "K", Marking: core.OutputMarkingSimulated, Value: env.LowK, Present: env.LowPresent},
		{Name: "temperature_envelope_high_k", Unit: "K", Marking: core.OutputMarkingSimulated, Value: env.HighK, Present: env.HighPresent},
	}
	auxiliary := []Marked{
		{Name: "orbit_period_s", Unit: "s", Marking: core.OutputMarkingSimulated, Value: est.PeriodS, Present: true},
		{Name: "inclination_rad", Unit: "rad", Marking: core.OutputMarkingSimulated, Value: est.InclinationRad, Present: true},
		{Name: "beta_rad", Unit: "rad", Marking: core.OutputMarkingSimulated, Value: est.BetaRad, Present: true},
		{Name: "eclipse_fraction", Unit: "1", Marking: core.OutputMarkingSimulated, Value: est.EclipseFraction, Present: true},
		{Name: "generated_power_w", Unit: "W", Marking: core.OutputMarkingSimulated, Value: generated, Present: true},
		{Name: "bus_load_w", Unit: "W", Marking: s.Assumptions.BusLoadW.Source, Value: s.Assumptions.BusLoadW.Value, Present: true},
	}
	var notes []string
	if !env.LowPresent || !env.HighPresent {
		notes = append(notes, "温度包络有缺失。没有把缺值写成 0 K。")
	}
	if env.ClampedArrayHeat {
		notes = append(notes, "有帆板的电功率超过其太阳吸收，热残差已按 0 处理。")
	}
	return Result{
		SchemeID:         s.ID,
		FrozenIdentity:   identity,
		SourceSHA256:     sourceSHA256,
		ScientificStatus: core.ScientificStatusUnverified,
		OutputMarking:    core.OutputMarkingSimulated,
		NodeKind:         s.Orbit.NodalLocalTimeH.NodeKind,
		ModelID:          core.EstimateModelID,
		Values:           values,
		Auxiliary:        auxiliary,
		Notes:            notes,
	}, nil
}
