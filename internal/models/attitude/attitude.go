// Package attitude 把冻结的姿态模式词变成假定 nadir_body_axes 里的表面法向。
//
// 这不是六自由度积分，也不是姿态控制律。没有角速度，没有力矩，没有历元。
// 每个 ψ 使用同一个旋转。表面中心不平移。glTF 网格仍留在本体坐标。
package attitude

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// Express 返回法向已经写进假定 nadir_body_axes 的表面副本。
// 输入表面保持本体坐标，不被改写。
func Express(surfaces []geometry.Surface, mode string) ([]geometry.Surface, error) {
	if _, err := expressNormal(mode, umath.Vec3{X: 1}); err != nil {
		return nil, err
	}
	out := make([]geometry.Surface, len(surfaces))
	for i, surface := range surfaces {
		normal, err := expressNormal(mode, surface.Normal)
		if err != nil {
			return nil, err
		}
		if !normal.Finite() {
			return nil, fmt.Errorf("姿态模式没有得到有限法向")
		}
		out[i] = surface
		out[i].Normal = normal
	}
	return out, nil
}

// expressNormal 把本体法向写到假定的 nadir_body_axes。
// velocity_roll_to_zenith 是绕 +X 的固定右手旋转 −π/2：(x, y, z) → (x, z, −y)。
// 因此本体 +Y 落到假定天顶，也就是 nadir_body_axes 的 −Z。
func expressNormal(mode string, normal umath.Vec3) (umath.Vec3, error) {
	switch mode {
	case core.AttitudeModeNadirPointing:
		return normal, nil
	case core.AttitudeModeVelocityRollToZenith:
		return umath.Vec3{X: normal.X, Y: normal.Z, Z: -normal.Y}, nil
	default:
		return umath.Vec3{}, fmt.Errorf("未知姿态模式")
	}
}

// Summary 是命令行注释里的一行运动学说明。它不是验收结论。
func Summary(mode string) (string, error) {
	switch mode {
	case core.AttitudeModeNadirPointing:
		return "attitude_mode: nadir_pointing。本体轴与假定的 nadir_body_axes 重合，表面法向不旋转。不是姿态控制，也不是六自由度。", nil
	case core.AttitudeModeVelocityRollToZenith:
		return "attitude_mode: velocity_roll_to_zenith。本体向量 (x, y, z) 在假定的 nadir_body_axes 中写成 (x, z, -y)，即绕沿迹 +X 的固定右手旋转 −π/2，本体 +Y 指向假定天顶。每个 ψ 使用同一个旋转。不是姿态控制，也不是六自由度。", nil
	default:
		return "", fmt.Errorf("未知姿态模式")
	}
}
