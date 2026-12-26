package imaging

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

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
