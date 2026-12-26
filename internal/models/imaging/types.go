package imaging

import (
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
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
