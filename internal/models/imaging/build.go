// Package imaging 生成一次近地轨道成像访问的采样序列。
//
// 本体姿态和相机万向架分开。万向架有假定限度；目标超出限度时，本体补足剩下的角。
// 姿态和万向架角只在假定时长里插值。没有控制力矩，没有六自由度积分，没有姿态控制。
// 样本上的发电和功率裕度是 simulated。它们不是轨道平均账本，也不进入那本账。
package imaging

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

// Build 发表一次访问。任一步失败都不返回半份序列。
func Build(req Request) (Document, error) {
	if err := validateRequest(req); err != nil {
		return Document{}, err
	}
	est, err := environment.Evaluate(environment.Inputs{
		AltitudeM:           req.AltitudeM,
		NodalLocalTimeH:     req.NodalLocalTimeH,
		EarthRadiusM:        req.EarthRadiusM,
		Mu:                  req.Mu,
		J2:                  req.J2,
		SunSyncPeriodS:      req.SunSyncPeriodS,
		SolarDeclinationRad: req.SolarDeclination,
	})
	if err != nil {
		return Document{}, err
	}
	qCruise, ok := cruiseQuat(req.AttitudeMode)
	if !ok {
		return Document{}, fmt.Errorf("未知姿态模式")
	}
	access := req.Access
	horizon := math.Asin(clamp(req.EarthRadiusM/est.SemiMajorAxisM, -1, 1))
	if access.FieldOfRegardRad >= horizon {
		return Document{}, fmt.Errorf("可成像范围不小于地平角，这一次访问没有可发表的几何")
	}
	target := targetHat(access.TargetOrbitAngleRad, access.TargetCrossTrackRad)
	targetPos := target.Scale(req.EarthRadiusM)
	sunF := sunFixed(est.BetaRad)
	elev := math.Asin(clamp(target.Dot(sunF), -1, 1))
	lighting := lightingOf(elev, access.SunElevationPoorRad)

	inside := func(t float64) (bool, error) {
		return inFieldOfRegard(t, est, req.EarthRadiusM, targetPos, access.FieldOfRegardRad)
	}
	targetT := timeAtPsi(access.TargetOrbitAngleRad, est.PeriodS)
	visible, err := inside(targetT)
	if err != nil {
		return Document{}, err
	}
	if !visible {
		return Document{}, fmt.Errorf("假定目标在它的轨道角上不在可成像范围内")
	}
	enter, exit, err := accessWindow(est.PeriodS, targetT, inside)
	if err != nil {
		return Document{}, err
	}
	atStart, err := inside(0)
	if err != nil {
		return Document{}, err
	}
	atEnd, err := inside(est.PeriodS * 0.999)
	if err != nil {
		return Document{}, err
	}
	if atStart && atEnd {
		return Document{}, fmt.Errorf("可成像范围绕过了轨道拼接处，这一次演示不发表跨接窗口")
	}
	span := 2*access.SlewDurationS + access.SettleDurationS
	if enter+span >= exit {
		return Document{}, fmt.Errorf("假定机动和稳住时长放不进可成像范围（进入 %.3f s，离开 %.3f s，需要 %.3f s）", enter, exit, span)
	}
	slewEnd := enter + access.SlewDurationS
	settleEnd := slewEnd + access.SettleDurationS
	returnEnd := settleEnd + access.SlewDurationS
	settleMid := slewEnd + access.SettleDurationS/2

	times := sampleTimes(est.PeriodS, enter, returnEnd, settleMid)
	samples := make([]Sample, 0, len(times))
	var settle Sample
	settleFound := false
	for _, t := range times {
		sample, err := evalSample(t, est, req, qCruise, targetPos, enter, slewEnd, settleEnd, returnEnd)
		if err != nil {
			return Document{}, err
		}
		samples = append(samples, sample)
		if !settleFound && math.Abs(t-settleMid) < 1e-6 {
			settle = sample
			settleFound = true
		}
	}
	if !settleFound {
		return Document{}, fmt.Errorf("稳住中点没有进入采样")
	}
	if !settle.IntersectionPresent || !settle.FootprintPresent {
		return Document{}, fmt.Errorf("稳住中点没有地面交点或足迹")
	}

	arc := make([]ArcPoint, 0, 181)
	for i := 0; i <= 180; i++ {
		psi := -math.Pi + float64(i)*2*math.Pi/180
		arc = append(arc, ArcPoint{
			PsiRad:    psi,
			PositionM: vec3(satPosition(psi, est.SemiMajorAxisM)),
			InEclipse: environment.InEclipse(psi, est.EclipseHalfAngleRad),
			Marking:   core.OutputMarkingSimulated,
		})
	}
	magnify, err := magnifyPath(settle)
	if err != nil {
		return Document{}, err
	}
	grid, err := schematicGrid(target, req.EarthRadiusM)
	if err != nil {
		return Document{}, err
	}
	lastT := samples[len(samples)-1].TimeS
	doc := Document{
		Schema:           outputSchema,
		Command:          "sat access",
		ScientificStatus: core.ScientificStatusUnverified,
		OutputMarking:    core.OutputMarkingSimulated,
		SchemeID:         req.SchemeID,
		AccessID:         access.ID,
		FrozenIdentity:   req.FrozenIdentity,
		SourceSHA256:     req.SourceSHA256,
		NodeKind:         core.NodeKindLTAN,
		Applicability:    Applicability(),
		FrameNote:        "轨道几何帧 F 的原点在球地球中心。+X 从地心指向 ψ=0 的卫星。+Z 是天底指向时本体 +Y。+Y = +Z × +X。这不是地固坐标，也没有历元。目标固定在这个帧里。合同里的本体 +X 是假定沿迹轴；ψ 增大时位置导数与这个 +X 相反，采样仍用环境包的 ψ。",
		Notes:            notes(),
		Assumed:          assumedList(access),
		Orbit: OrbitBlock{
			SemiMajorAxisM:      est.SemiMajorAxisM,
			EarthRadiusM:        req.EarthRadiusM,
			PeriodS:             est.PeriodS,
			BetaRad:             est.BetaRad,
			EclipseHalfAngleRad: est.EclipseHalfAngleRad,
			SunDirectionF:       vec3(sunF),
			Marking:             core.OutputMarkingSimulated,
		},
		Target: TargetBlock{
			PositionM: vec3(targetPos),
			Source:    core.SourceAssumed,
			Marking:   core.OutputMarkingSimulated,
		},
		Lighting: lighting,
		Summary: SummaryBlock{
			SettleTimeS:                settle.TimeS,
			SettlePsiRad:               settle.PsiRad,
			OffNadirRad:                settle.BoresightOffNadirRad,
			GimbalAlongRad:             settle.GimbalAlongRad,
			GimbalCrossRad:             settle.GimbalCrossRad,
			BodySlewRad:                settle.BodySlewRad,
			BodyBoresightSeparationRad: settle.BodyBoresightSeparationRad,
			SampleGenerationW:          settle.SampleGenerationW,
			CruiseGenerationW:          settle.CruiseGenerationW,
			GenerationChangeW:          settle.GenerationChangeW,
			SamplePowerMarginW:         settle.SamplePowerMarginW,
			CruisePowerMarginW:         settle.CruisePowerMarginW,
			PowerMarginChangeW:         settle.PowerMarginChangeW,
			Marking:                    core.OutputMarkingSimulated,
			NotOrbitAverageLedger:      true,
		},
		Display:  displayBlock(est.SemiMajorAxisM, req.AltitudeM, sunF),
		OrbitArc: arc,
		Samples:  samples,
		Beats: []Beat{
			{ID: "wide", Label: "远景：地球、轨道弧、太阳与地影", OrbitT0S: 0, OrbitT1S: enter, DisplayS: 8, Viewpoint: "wide", ShowSatellite: true, ShowSchematic: false},
			{ID: "slew", Label: "目标进入可成像范围，本体转向成像姿态，万向架在限度内对准", OrbitT0S: enter, OrbitT1S: slewEnd, DisplayS: 6, Viewpoint: "slew", ShowSatellite: true, ShowSchematic: false},
			{ID: "settle", Label: "稳住：离底角和目标处光照", OrbitT0S: slewEnd, OrbitT1S: settleEnd, DisplayS: 4, Viewpoint: "settle", ShowSatellite: true, ShowSchematic: false},
			{ID: "magnify", Label: "视角沿视线落到地面足迹", OrbitT0S: settleMid, OrbitT1S: settleMid, DisplayS: 5, Viewpoint: "magnify", ShowSatellite: false, ShowSchematic: true},
			{ID: "pullback", Label: "拉回轨道，卫星回到巡航姿态", OrbitT0S: settleEnd, OrbitT1S: lastT, DisplayS: 8, Viewpoint: "wide", ShowSatellite: true, ShowSchematic: false},
		},
		Magnify:             magnify,
		SchematicMap:        grid,
		FootprintResolution: footprintResolution,
		FootprintNote:       "足迹是假定视场半角的射线与球地球的交点，标记 simulated。footprint_resolution 为 missing。这不是已验证的地面采样距离，也不是测量影像。",
	}
	if err := finiteDocument(doc); err != nil {
		return Document{}, err
	}
	return doc, nil
}
