package imaging

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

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
