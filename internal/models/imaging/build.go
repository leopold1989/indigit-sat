// Package imaging 生成一次近地轨道成像访问的采样序列。
//
// 本体姿态和相机万向架分开。万向架有假定限度；目标超出限度时，本体补足剩下的角。
// 姿态和万向架角只在假定时长里插值。没有控制力矩，没有六自由度积分，没有姿态控制。
// 样本上的发电和功率裕度是 simulated。它们不是轨道平均账本，也不进入那本账。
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

const (
	outputSchema = "indigit-sat.imaging-access-sequence/v0"
	// DisplayAxisMap 是工作台把帧 F 放进 Y 轴向上的显示坐标时用的固定置换。
	// 它不是第二套轨道解。
	DisplayAxisMap = "three_xyz = (frame_f_x, frame_f_z, -frame_f_y)"
	// GltfAxisMap 与 glTF 导出的本体轴置换相同。网格仍是显示副本。
	GltfAxisMap = "gltf_xyz = (body_x, -body_z, body_y)"

	phaseCruiseBefore   = "cruise_before"
	phaseSlewToImaging  = "slew_to_imaging"
	phaseSettle         = "settle"
	phaseSlewToCruise   = "slew_to_cruise"
	phaseCruiseAfter    = "cruise_after"
	verdictEclipse      = "target_eclipse"
	verdictSunLow       = "sun_low"
	verdictSunAdequate  = "sun_above_assumed_threshold"
	footprintResolution = "missing"
)

// Access 是这一次演示的假定输入。来源必须是 assumed。
type Access struct {
	ID                   string
	TargetOrbitAngleRad  float64
	TargetCrossTrackRad  float64
	GimbalLimitAlongRad  float64
	GimbalLimitCrossRad  float64
	FieldOfRegardRad     float64
	SlewDurationS        float64
	SettleDurationS      float64
	FOVHalfAngleRad      float64
	SunElevationPoorRad  float64
	TargetOrbitAngleNote string
	TargetCrossTrackNote string
	GimbalLimitAlongNote string
	GimbalLimitCrossNote string
	FieldOfRegardNote    string
	SlewDurationNote     string
	SettleDurationNote   string
	FOVHalfAngleNote     string
	SunElevationPoorNote string
}

// Request 是已校验方案里这一次访问要用的量。方案本身不被改写。
type Request struct {
	SchemeID         string
	FrozenIdentity   string
	SourceSHA256     string
	AttitudeMode     string
	ArrayPointing    string
	AltitudeM        float64
	EarthRadiusM     float64
	Mu               float64
	J2               float64
	SunSyncPeriodS   float64
	SolarDeclination float64
	NodalLocalTimeH  float64
	SolarConstant    float64
	SunlitLoadW      float64
	EclipseLoadW     float64
	Surfaces         []geometry.Surface
	Access           Access
}

// AssumedQuantity 在输出里保持来源和说明。
type AssumedQuantity struct {
	Name   string  `json:"name"`
	Value  float64 `json:"value"`
	Unit   string  `json:"unit"`
	Source string  `json:"source"`
	Note   string  `json:"note"`
}

// Document 是命令行发表的一次访问。工作台只播放它。
type Document struct {
	Schema              string            `json:"schema"`
	Command             string            `json:"command"`
	ScientificStatus    string            `json:"scientific_status"`
	OutputMarking       string            `json:"output_marking"`
	SchemeID            string            `json:"scheme_id"`
	AccessID            string            `json:"access_id"`
	FrozenIdentity      string            `json:"frozen_identity"`
	SourceSHA256        string            `json:"source_sha256"`
	NodeKind            string            `json:"node_kind"`
	Applicability       string            `json:"applicability"`
	FrameNote           string            `json:"frame_note"`
	Notes               []string          `json:"notes"`
	Assumed             []AssumedQuantity `json:"assumed"`
	Orbit               OrbitBlock        `json:"orbit"`
	Target              TargetBlock       `json:"target"`
	Lighting            LightingBlock     `json:"lighting"`
	Summary             SummaryBlock      `json:"summary"`
	Display             DisplayBlock      `json:"display"`
	OrbitArc            []ArcPoint        `json:"orbit_arc"`
	Samples             []Sample          `json:"samples"`
	Beats               []Beat            `json:"beats"`
	Magnify             MagnifyBlock      `json:"magnify"`
	SchematicMap        SchematicBlock    `json:"schematic_map"`
	FootprintResolution string            `json:"footprint_resolution"`
	FootprintNote       string            `json:"footprint_note"`
}

// OrbitBlock 是这一圈的圆轨道几何。标记为 simulated。
type OrbitBlock struct {
	SemiMajorAxisM      float64    `json:"semi_major_axis_m"`
	EarthRadiusM        float64    `json:"earth_radius_m"`
	PeriodS             float64    `json:"period_s"`
	BetaRad             float64    `json:"beta_rad"`
	EclipseHalfAngleRad float64    `json:"eclipse_half_angle_rad"`
	SunDirectionF       [3]float64 `json:"sun_direction_f"`
	Marking             string     `json:"marking"`
}

// TargetBlock 是假定地面点。位置是 simulated 几何，输入是 assumed。
type TargetBlock struct {
	PositionM [3]float64 `json:"position_f_m"`
	Source    string     `json:"source"`
	Marking   string     `json:"marking"`
}

// LightingBlock 是目标处的几何日照。它不是测量辐照。
type LightingBlock struct {
	SunElevationRad     float64 `json:"sun_elevation_rad"`
	SunElevationMarking string  `json:"sun_elevation_marking"`
	PoorThresholdRad    float64 `json:"poor_threshold_rad"`
	PoorThresholdSource string  `json:"poor_threshold_source"`
	Verdict             string  `json:"verdict"`
	Label               string  `json:"label"`
	GeometryReachable   bool    `json:"geometry_reachable"`
	LightingPoor        bool    `json:"lighting_poor"`
}

// SummaryBlock 取稳住中点的已发表样本。差值已在 Go 里算好。
type SummaryBlock struct {
	SettleTimeS                float64 `json:"settle_time_s"`
	SettlePsiRad               float64 `json:"settle_psi_rad"`
	OffNadirRad                float64 `json:"off_nadir_rad"`
	GimbalAlongRad             float64 `json:"gimbal_along_rad"`
	GimbalCrossRad             float64 `json:"gimbal_cross_rad"`
	BodySlewRad                float64 `json:"body_slew_rad"`
	BodyBoresightSeparationRad float64 `json:"body_boresight_separation_rad"`
	SampleGenerationW          float64 `json:"sample_generation_w"`
	CruiseGenerationW          float64 `json:"cruise_generation_w"`
	GenerationChangeW          float64 `json:"generation_change_w"`
	SamplePowerMarginW         float64 `json:"sample_power_margin_w"`
	CruisePowerMarginW         float64 `json:"cruise_power_margin_w"`
	PowerMarginChangeW         float64 `json:"power_margin_change_w"`
	Marking                    string  `json:"marking"`
	NotOrbitAverageLedger      bool    `json:"not_orbit_average_ledger"`
}

// DisplayBlock 只给工作台摆放视口。这些长度不是飞行器尺寸。
type DisplayBlock struct {
	AxisMap               string     `json:"axis_map"`
	GltfAxisMap           string     `json:"gltf_axis_map"`
	SatelliteScale        float64    `json:"satellite_scale"`
	SatelliteScaleMarking string     `json:"satellite_scale_marking"`
	AxisLengthM           float64    `json:"body_axis_length_m"`
	TargetMarkerRadiusM   float64    `json:"target_marker_radius_m"`
	SurfaceLineLiftM      float64    `json:"surface_line_lift_m"`
	WideCameraM           [3]float64 `json:"wide_camera_f_m"`
	SlewCameraOffsetM     [3]float64 `json:"slew_camera_offset_f_m"`
	SunMarkerM            [3]float64 `json:"sun_marker_f_m"`
	Note                  string     `json:"note"`
}

// ArcPoint 是轨道弧上的一个显示点。地影旗来自圆柱本影。
type ArcPoint struct {
	PsiRad    float64    `json:"psi_rad"`
	PositionM [3]float64 `json:"position_f_m"`
	InEclipse bool       `json:"in_eclipse"`
	Marking   string     `json:"marking"`
}

// Sample 是访问序列上的一个已发表状态。
type Sample struct {
	TimeS                      float64      `json:"time_s"`
	PsiRad                     float64      `json:"psi_rad"`
	Phase                      string       `json:"phase"`
	PhaseLabel                 string       `json:"phase_label"`
	SatelliteInEclipse         bool         `json:"satellite_in_eclipse"`
	PositionM                  [3]float64   `json:"position_f_m"`
	BodyX                      [3]float64   `json:"body_x_f"`
	BodyY                      [3]float64   `json:"body_y_f"`
	BodyZ                      [3]float64   `json:"body_z_f"`
	GimbalAlongRad             float64      `json:"gimbal_along_rad"`
	GimbalCrossRad             float64      `json:"gimbal_cross_rad"`
	GimbalSaturated            bool         `json:"gimbal_saturated"`
	BodySlewRad                float64      `json:"body_slew_rad"`
	BodyBoresightSeparationRad float64      `json:"body_boresight_separation_rad"`
	BoresightF                 [3]float64   `json:"boresight_f"`
	BoresightOffNadirRad       float64      `json:"boresight_off_nadir_rad"`
	TargetOffNadirRad          float64      `json:"target_off_nadir_rad"`
	TargetOffNadirPresent      bool         `json:"target_off_nadir_present"`
	IntersectionPresent        bool         `json:"intersection_present"`
	IntersectionM              [3]float64   `json:"intersection_f_m"`
	FootprintPresent           bool         `json:"footprint_present"`
	FootprintM                 [][3]float64 `json:"footprint_f_m"`
	DrawBoresight              bool         `json:"draw_boresight"`
	DrawFootprint              bool         `json:"draw_footprint"`
	SampleGenerationW          float64      `json:"sample_generation_w"`
	CruiseGenerationW          float64      `json:"cruise_generation_w"`
	GenerationChangeW          float64      `json:"generation_change_w"`
	IntervalLoadName           string       `json:"interval_load_name"`
	IntervalLoadW              float64      `json:"interval_load_w"`
	IntervalLoadSource         string       `json:"interval_load_source"`
	SamplePowerMarginW         float64      `json:"sample_power_margin_w"`
	CruisePowerMarginW         float64      `json:"cruise_power_margin_w"`
	PowerMarginChangeW         float64      `json:"power_margin_change_w"`
	PowerMarking               string       `json:"power_marking"`
	NotOrbitAverageLedger      bool         `json:"not_orbit_average_ledger"`
}

// Beat 是工作台的一拍。display_s 只控制播放时长，不是轨道时间。
type Beat struct {
	ID            string  `json:"id"`
	Label         string  `json:"label"`
	OrbitT0S      float64 `json:"orbit_t0_s"`
	OrbitT1S      float64 `json:"orbit_t1_s"`
	DisplayS      float64 `json:"display_s"`
	Viewpoint     string  `json:"viewpoint"`
	ShowSatellite bool    `json:"show_satellite"`
	ShowSchematic bool    `json:"show_schematic"`
}

// MagnifyBlock 的相机点已经落在视线上。工作台只在这些点之间插值。
type MagnifyBlock struct {
	CameraM [][3]float64 `json:"camera_f_m"`
	LookAtM [3]float64   `json:"look_at_f_m"`
	Note    string       `json:"note"`
	Marking string       `json:"marking"`
}

// SchematicBlock 是目标附近的示意格网，不是测量影像。
type SchematicBlock struct {
	Marking string          `json:"marking"`
	Note    string          `json:"note"`
	Lines   []SchematicLine `json:"lines"`
}

// SchematicLine 是格网上的一条折线。
type SchematicLine struct {
	PointsM [][3]float64 `json:"points_f_m"`
}

// Applicability 写明这一次访问没有做的事。它不是领域评审通过。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; one assumed ground target fixed in the orbit geometric frame, not a geodetic coordinate and not an ephemeris; body attitude and camera gimbal stay separate; gimbal angles stay inside assumed limits and the body rotation supplies only the residual; assumed-duration interpolation of body attitude and gimbal angles; no control torque; no angular rate state; no 6-DOF integrator; no ACS; no CCSDS; no precise ephemeris; sample_generation_w uses the existing array model at that psi after the body rotation; the gimbal does not rotate array normals; sample_power_margin_w subtracts the sunlit or eclipse interval load at that sample; neither sample watt is the orbit-average ledger and neither is added into power_margin_w; footprint is a schematic ray intersection and footprint_resolution is missing, not a verified GSD; target illumination is the spherical-Earth elevation of the existing sun direction"
}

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

func notes() []string {
	return []string{
		"这是一次成像访问的演示，不是永续绕地，也不是飞行操作。巡航只作为进入和离开的背景。",
		"本体姿态与相机万向架分开。万向架角限制在假定限度内；超出的部分由本体旋转补足。不要把万向架偏转读成本体在转。",
		"本体姿态和万向架角在假定时长里插值。没有控制力矩，没有角速度状态，没有六自由度积分，没有姿态控制。",
		"目标位置、万向架限度、可成像范围、机动时长、稳住时长、视场半角和日照过低阈值都是 assumed。",
		"sample_generation_w 与 sample_power_margin_w 是该样本的 simulated 瞬时量。巡航对照是同一 ψ、巡航姿态下的同一发电模型。差值来自本体旋转改变了 body_fixed 帆板法向。万向架不转帆板。这些瓦特不是轨道平均账本，也不加入 power_margin_w。",
		"地面格网是示意，标记 simulated。不是测量影像。足迹分辨率缺失，不是已验证的 GSD。",
		"科学状态保持 unverified。已登记文献不是这一次访问的验证参考。",
	}
}

func assumedList(a Access) []AssumedQuantity {
	return []AssumedQuantity{
		{Name: "target_orbit_angle_rad", Value: a.TargetOrbitAngleRad, Unit: "rad", Source: core.SourceAssumed, Note: a.TargetOrbitAngleNote},
		{Name: "target_cross_track_rad", Value: a.TargetCrossTrackRad, Unit: "rad", Source: core.SourceAssumed, Note: a.TargetCrossTrackNote},
		{Name: "gimbal_limit_along_rad", Value: a.GimbalLimitAlongRad, Unit: "rad", Source: core.SourceAssumed, Note: a.GimbalLimitAlongNote},
		{Name: "gimbal_limit_cross_rad", Value: a.GimbalLimitCrossRad, Unit: "rad", Source: core.SourceAssumed, Note: a.GimbalLimitCrossNote},
		{Name: "field_of_regard_rad", Value: a.FieldOfRegardRad, Unit: "rad", Source: core.SourceAssumed, Note: a.FieldOfRegardNote},
		{Name: "slew_duration_s", Value: a.SlewDurationS, Unit: "s", Source: core.SourceAssumed, Note: a.SlewDurationNote},
		{Name: "settle_duration_s", Value: a.SettleDurationS, Unit: "s", Source: core.SourceAssumed, Note: a.SettleDurationNote},
		{Name: "fov_half_angle_rad", Value: a.FOVHalfAngleRad, Unit: "rad", Source: core.SourceAssumed, Note: a.FOVHalfAngleNote},
		{Name: "sun_elevation_poor_rad", Value: a.SunElevationPoorRad, Unit: "rad", Source: core.SourceAssumed, Note: a.SunElevationPoorNote},
	}
}

// wideCamera 站在与太阳大致垂直的方向上，让远景同时看见地球、轨道弧和太阳标记。
// 这是显示机位，不是轨道解。
func wideCamera(semi float64, sun umath.Vec3) umath.Vec3 {
	side := sun.Cross(umath.Vec3{Y: 1})
	side, ok := side.Normalize()
	if !ok {
		side = umath.Vec3{Z: 1}
	}
	dir, ok := side.Add(umath.Vec3{Y: 0.45}).Normalize()
	if !ok {
		dir = side
	}
	return dir.Scale(semi * 4.2)
}

func displayBlock(semi, altitude float64, sunF umath.Vec3) DisplayBlock {
	return DisplayBlock{
		AxisMap:               DisplayAxisMap,
		GltfAxisMap:           GltfAxisMap,
		SatelliteScale:        500000,
		SatelliteScaleMarking: "display_only",
		AxisLengthM:           altitude * 0.25,
		TargetMarkerRadiusM:   10000,
		SurfaceLineLiftM:      12000,
		WideCameraM:           vec3(wideCamera(semi, sunF)),
		SlewCameraOffsetM:     [3]float64{0.22 * semi, -0.55 * semi, 0.28 * semi},
		SunMarkerM:            vec3(sunF.Scale(semi * 1.5)),
		Note:                  "卫星缩放、相机位置、太阳标记、目标标记，以及足迹折线沿径向抬起的距离，只用于显示。它们不是几何权威，也不改变采样序列。",
	}
}

func lightingOf(elev, poor float64) LightingBlock {
	block := LightingBlock{
		SunElevationRad:     elev,
		SunElevationMarking: core.OutputMarkingSimulated,
		PoorThresholdRad:    poor,
		PoorThresholdSource: core.SourceAssumed,
		GeometryReachable:   true,
	}
	switch {
	case elev <= 0:
		block.Verdict = verdictEclipse
		block.Label = "几何可达，但目标在地影里，光照差"
		block.LightingPoor = true
	case elev < poor:
		block.Verdict = verdictSunLow
		block.Label = "几何可达，但目标处太阳过低，光照差"
		block.LightingPoor = true
	default:
		block.Verdict = verdictSunAdequate
		block.Label = "几何可达，目标处太阳高于假定的过低阈值"
		block.LightingPoor = false
	}
	return block
}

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

func footprint(origin, bore umath.Vec3, radius, half float64) ([][3]float64, bool) {
	e1, e2, ok := tangentBasis(bore)
	if !ok {
		return nil, false
	}
	shift := math.Tan(half)
	signs := [][2]float64{{1, 1}, {1, -1}, {-1, -1}, {-1, 1}}
	points := make([][3]float64, 0, 4)
	for _, s := range signs {
		dir := bore.Add(e1.Scale(shift * s[0])).Add(e2.Scale(shift * s[1]))
		hit, hitOK := intersectSphere(origin, dir, radius)
		if !hitOK {
			return nil, false
		}
		points = append(points, vec3(hit))
	}
	return points, true
}

func magnifyPath(settle Sample) (MagnifyBlock, error) {
	if !settle.IntersectionPresent {
		return MagnifyBlock{}, fmt.Errorf("放大路径缺少地面交点")
	}
	sat := umath.Vec3{X: settle.PositionM[0], Y: settle.PositionM[1], Z: settle.PositionM[2]}
	hit := umath.Vec3{X: settle.IntersectionM[0], Y: settle.IntersectionM[1], Z: settle.IntersectionM[2]}
	delta := hit.Sub(sat)
	slant := delta.Len()
	dir, ok := delta.Normalize()
	if !ok || slant <= 0 {
		return MagnifyBlock{}, fmt.Errorf("放大路径的视线长度无效")
	}
	e1, _, ok := tangentBasis(dir)
	if !ok {
		return MagnifyBlock{}, fmt.Errorf("放大路径没有侧向")
	}
	lateral := e1.Scale(slant * 0.06)
	path := make([][3]float64, 0, 9)
	for i := 0; i <= 8; i++ {
		f := float64(i) / 8
		pos := sat.Add(dir.Scale(slant * 0.88 * f)).Add(lateral)
		path = append(path, vec3(pos))
	}
	return MagnifyBlock{
		CameraM: path,
		LookAtM: settle.IntersectionM,
		Note:    "相机点沿已发表视线前进，并带一条显示用的平行侧移，以免视点贴在射线上。这是显示路径，不是第二套轨迹。",
		Marking: "display_only",
	}, nil
}

func schematicGrid(target umath.Vec3, radius float64) (SchematicBlock, error) {
	e1, e2, ok := tangentBasis(target)
	if !ok {
		return SchematicBlock{}, fmt.Errorf("示意格网没有切向")
	}
	const step = 0.02
	const n = 3
	lines := make([]SchematicLine, 0, 14)
	for i := -n; i <= n; i++ {
		line := SchematicLine{PointsM: make([][3]float64, 0, 2*n+1)}
		for j := -n; j <= n; j++ {
			dir, ok := target.Add(e1.Scale(float64(i) * step)).Add(e2.Scale(float64(j) * step)).Normalize()
			if !ok {
				return SchematicBlock{}, fmt.Errorf("示意格网点无效")
			}
			line.PointsM = append(line.PointsM, vec3(dir.Scale(radius)))
		}
		lines = append(lines, line)
	}
	for j := -n; j <= n; j++ {
		line := SchematicLine{PointsM: make([][3]float64, 0, 2*n+1)}
		for i := -n; i <= n; i++ {
			dir, ok := target.Add(e1.Scale(float64(i) * step)).Add(e2.Scale(float64(j) * step)).Normalize()
			if !ok {
				return SchematicBlock{}, fmt.Errorf("示意格网点无效")
			}
			line.PointsM = append(line.PointsM, vec3(dir.Scale(radius)))
		}
		lines = append(lines, line)
	}
	return SchematicBlock{
		Marking: core.OutputMarkingSimulated,
		Note:    "示意格网。simulated。不是测量影像，也不是已验证的地面采样距离。",
		Lines:   lines,
	}, nil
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

func validateRequest(req Request) error {
	a := req.Access
	if req.SchemeID == "" || req.FrozenIdentity == "" || req.SourceSHA256 == "" {
		return fmt.Errorf("访问序列缺少方案身份")
	}
	if len(req.Surfaces) == 0 {
		return fmt.Errorf("访问序列没有表面")
	}
	if a.ID == "" {
		return fmt.Errorf("访问编号不能为空")
	}
	if !umath.Finite(a.TargetOrbitAngleRad) || !umath.Finite(a.TargetCrossTrackRad) {
		return fmt.Errorf("目标角度不是有限数")
	}
	if math.Abs(a.TargetCrossTrackRad) >= math.Pi/2 {
		return fmt.Errorf("目标跨轨角超出这一次演示接受的范围")
	}
	if a.GimbalLimitAlongRad <= 0 || a.GimbalLimitCrossRad <= 0 || a.GimbalLimitAlongRad >= math.Pi/2 || a.GimbalLimitCrossRad >= math.Pi/2 {
		return fmt.Errorf("万向架限度必须在 (0, π/2)")
	}
	if a.FieldOfRegardRad <= 0 || a.FieldOfRegardRad >= math.Pi/2 {
		return fmt.Errorf("可成像范围必须在 (0, π/2)")
	}
	if a.SlewDurationS <= 0 || a.SettleDurationS <= 0 {
		return fmt.Errorf("机动时长和稳住时长必须为正")
	}
	if a.FOVHalfAngleRad <= 0 || a.FOVHalfAngleRad >= 0.3 {
		return fmt.Errorf("视场半角只用于示意足迹，必须在 (0, 0.3) rad")
	}
	if a.SunElevationPoorRad <= 0 || a.SunElevationPoorRad >= math.Pi/2 {
		return fmt.Errorf("日照过低阈值必须在 (0, π/2)")
	}
	for _, note := range []string{
		a.TargetOrbitAngleNote, a.TargetCrossTrackNote, a.GimbalLimitAlongNote, a.GimbalLimitCrossNote,
		a.FieldOfRegardNote, a.SlewDurationNote, a.SettleDurationNote, a.FOVHalfAngleNote, a.SunElevationPoorNote,
	} {
		if note == "" {
			return fmt.Errorf("假定输入的说明不能为空")
		}
	}
	return nil
}

func finiteDocument(doc Document) error {
	if len(doc.Samples) < 5 || len(doc.Beats) != 5 || len(doc.OrbitArc) < 2 {
		return fmt.Errorf("访问序列不完整")
	}
	for _, sample := range doc.Samples {
		if !umath.Finite(sample.SampleGenerationW) || !umath.Finite(sample.SamplePowerMarginW) || !umath.Finite(sample.BodySlewRad) {
			return fmt.Errorf("样本含有非有限数")
		}
	}
	return nil
}
