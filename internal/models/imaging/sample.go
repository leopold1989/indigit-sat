package imaging

import (
	"fmt"
	"math"
	"sort"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/power"
)

func inFieldOfRegard(t float64, est environment.Estimate, radius float64, target umath.Vec3, limit float64) (bool, error) {
	psi := psiAtTime(t, est.PeriodS)
	sat := satPosition(psi, est.SemiMajorAxisM)
	look := target.Sub(sat)
	if _, ok := look.Normalize(); !ok {
		return false, nil
	}
	hat, ok := target.Normalize()
	if !ok {
		return false, fmt.Errorf("目标方向无效")
	}
	if hat.Dot(sat) <= radius {
		return false, nil
	}
	nadir := sat.Scale(-1)
	off := angleBetween(look, nadir)
	if !umath.Finite(off) {
		return false, fmt.Errorf("离底角不是有限数")
	}
	return off <= limit, nil
}

func accessWindow(period, targetT float64, inside func(float64) (bool, error)) (float64, float64, error) {
	enter, err := edge(0, targetT, true, inside)
	if err != nil {
		return 0, 0, err
	}
	exit, err := edge(targetT, period, false, inside)
	if err != nil {
		return 0, 0, err
	}
	return enter, exit, nil
}

func edge(lo, hi float64, wantEnter bool, inside func(float64) (bool, error)) (float64, error) {
	for i := 0; i < 50; i++ {
		mid := (lo + hi) / 2
		ok, err := inside(mid)
		if err != nil {
			return 0, err
		}
		if wantEnter {
			if ok {
				hi = mid
			} else {
				lo = mid
			}
		} else if ok {
			lo = mid
		} else {
			hi = mid
		}
	}
	if wantEnter {
		return hi, nil
	}
	return lo, nil
}

func sampleTimes(period, enter, returnEnd, settleMid float64) []float64 {
	times := make([]float64, 0, 240)
	for t := 0.0; t < period-1e-3; t += 60 {
		if t > enter-1e-6 && t < returnEnd+1e-6 {
			continue
		}
		times = append(times, t)
	}
	for t := enter; t <= returnEnd+1e-9; t += 1 {
		if t > returnEnd {
			break
		}
		times = append(times, t)
	}
	times = append(times, returnEnd, settleMid)
	sort.Float64s(times)
	out := make([]float64, 0, len(times))
	for _, t := range times {
		if len(out) == 0 || t-out[len(out)-1] > 1e-6 {
			out = append(out, t)
		}
	}
	return out
}

func evalSample(t float64, est environment.Estimate, req Request, qCruise Quat, target umath.Vec3, enter, slewEnd, settleEnd, returnEnd float64) (Sample, error) {
	psi := psiAtTime(t, est.PeriodS)
	sat := satPosition(psi, est.SemiMajorAxisM)
	inEclipse := environment.InEclipse(psi, est.EclipseHalfAngleRad)
	phase := phaseAt(t, enter, slewEnd, settleEnd, returnEnd)
	blend := blendAt(t, enter, req.Access.SlewDurationS, req.Access.SettleDurationS)
	look := target.Sub(sat)
	lookUnit, lookOK := look.Normalize()
	var along, cross float64
	var saturated bool
	q := qCruise
	targetOff := 0.0
	targetOffOK := false
	if lookOK {
		nadir := sat.Scale(-1)
		targetOff = angleBetween(look, nadir)
		targetOffOK = umath.Finite(targetOff)
		u := fToNadir(psi, lookUnit)
		alongImg, crossImg, qImage, satd, ok := splitLook(u, req.Access.GimbalLimitAlongRad, req.Access.GimbalLimitCrossRad)
		if blend > 0 && !ok {
			return Sample{}, fmt.Errorf("目标不在本体前方，不能拆成万向架和本体")
		}
		if ok {
			qNow, okS := slerp(qCruise, qImage, blend)
			if !okS {
				return Sample{}, fmt.Errorf("姿态插值失败")
			}
			q = qNow
			along = alongImg * blend
			cross = crossImg * blend
			saturated = gimbalAtLimit(along, cross, req.Access.GimbalLimitAlongRad, req.Access.GimbalLimitCrossRad) && satd
		}
	}
	if blend > 0 && !lookOK {
		return Sample{}, fmt.Errorf("机动期间看不到假定目标")
	}
	boreBody := gimbalBoresight(along, cross)
	boreNadir := q.rotate(boreBody)
	boreF := nadirToF(psi, boreNadir)
	bodyZ := q.rotate(umath.Vec3{Z: 1})
	sep := angleBetween(bodyZ, boreNadir)
	offNadir := angleBetween(boreNadir, umath.Vec3{Z: 1})
	qRel := q.mul(qCruise.inverse())
	gen, err := watts(req.Surfaces, q, est.BetaRad, psi, req.SolarConstant, req.ArrayPointing, inEclipse)
	if err != nil {
		return Sample{}, err
	}
	cruiseGen, err := watts(req.Surfaces, qCruise, est.BetaRad, psi, req.SolarConstant, req.ArrayPointing, inEclipse)
	if err != nil {
		return Sample{}, err
	}
	loadName := "sunlit_load_w"
	load := req.SunlitLoadW
	if inEclipse {
		loadName = "eclipse_load_w"
		load = req.EclipseLoadW
	}
	hit, hitOK := intersectSphere(sat, boreF, req.EarthRadiusM)
	foot, footOK := footprint(sat, boreF, req.EarthRadiusM, req.Access.FOVHalfAngleRad)
	draw := phase == phaseSlewToImaging || phase == phaseSettle || phase == phaseSlewToCruise
	sample := Sample{
		TimeS:                      t,
		PsiRad:                     psi,
		Phase:                      phase,
		PhaseLabel:                 phaseLabel(phase),
		SatelliteInEclipse:         inEclipse,
		PositionM:                  vec3(sat),
		BodyX:                      vec3(nadirToF(psi, q.rotate(umath.Vec3{X: 1}))),
		BodyY:                      vec3(nadirToF(psi, q.rotate(umath.Vec3{Y: 1}))),
		BodyZ:                      vec3(nadirToF(psi, bodyZ)),
		GimbalAlongRad:             along,
		GimbalCrossRad:             cross,
		GimbalSaturated:            saturated,
		BodySlewRad:                qRel.angle(),
		BodyBoresightSeparationRad: sep,
		BoresightF:                 vec3(boreF),
		BoresightOffNadirRad:       offNadir,
		TargetOffNadirRad:          targetOff,
		TargetOffNadirPresent:      targetOffOK,
		IntersectionPresent:        hitOK,
		FootprintPresent:           footOK,
		FootprintM:                 foot,
		DrawBoresight:              draw,
		DrawFootprint:              draw && footOK,
		SampleGenerationW:          gen,
		CruiseGenerationW:          cruiseGen,
		GenerationChangeW:          gen - cruiseGen,
		IntervalLoadName:           loadName,
		IntervalLoadW:              load,
		IntervalLoadSource:         core.SourceAssumed,
		SamplePowerMarginW:         gen - load,
		CruisePowerMarginW:         cruiseGen - load,
		PowerMarginChangeW:         gen - cruiseGen,
		PowerMarking:               core.OutputMarkingSimulated,
		NotOrbitAverageLedger:      true,
	}
	if hitOK {
		sample.IntersectionM = vec3(hit)
	}
	if !footOK {
		sample.FootprintM = [][3]float64{}
	}
	return sample, nil
}

func watts(surfaces []geometry.Surface, q Quat, beta, psi, solar float64, pointing string, inEclipse bool) (float64, error) {
	turned := make([]geometry.Surface, len(surfaces))
	for i, surface := range surfaces {
		turned[i] = surface
		turned[i].Normal = q.rotate(surface.Normal)
	}
	sun := sunAt(beta, psi)
	return power.InstantWatts(turned, sun, solar, pointing, inEclipse)
}

func phaseAt(t, enter, slewEnd, settleEnd, returnEnd float64) string {
	switch {
	case t < enter:
		return phaseCruiseBefore
	case t < slewEnd:
		return phaseSlewToImaging
	case t < settleEnd:
		return phaseSettle
	case t < returnEnd:
		return phaseSlewToCruise
	default:
		return phaseCruiseAfter
	}
}

func blendAt(t, enter, slew, settle float64) float64 {
	if t <= enter {
		return 0
	}
	if t < enter+slew {
		return (t - enter) / slew
	}
	if t <= enter+slew+settle {
		return 1
	}
	back := t - (enter + slew + settle)
	if back < slew {
		return 1 - back/slew
	}
	return 0
}

func gimbalAtLimit(along, cross, limitAlong, limitCross float64) bool {
	return math.Abs(math.Abs(along)-limitAlong) <= 1e-6 || math.Abs(math.Abs(cross)-limitCross) <= 1e-6
}

func phaseLabel(phase string) string {
	switch phase {
	case phaseCruiseBefore:
		return "巡航：过境前"
	case phaseSlewToImaging:
		return "本体转向成像姿态，万向架在限度内对准"
	case phaseSettle:
		return "稳住"
	case phaseSlewToCruise:
		return "回到巡航姿态"
	default:
		return "巡航：过境后"
	}
}

func angleBetween(a, b umath.Vec3) float64 {
	au, okA := a.Normalize()
	bu, okB := b.Normalize()
	if !okA || !okB {
		return math.NaN()
	}
	return math.Acos(clamp(au.Dot(bu), -1, 1))
}
