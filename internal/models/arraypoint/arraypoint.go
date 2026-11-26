// Package arraypoint 把冻结的帆板指向词变成发电表面在假定 nadir_body_axes 里的入射法向。
//
// 这不是帆板驱动机构，也不是姿态控制律。没有角速度，没有作动力矩，没有历元。
// 表面中心不平移。glTF 网格仍留在本体坐标，法向仍是方案里存储的法向。
// 调用方应先用姿态模式把存储法向写进假定的 nadir_body_axes，再调用本包。
package arraypoint

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// IncidenceNormal 返回这一 ψ 样本上用于入射的法向。
// 非发电表面始终保持 stored。stored 与 sun 都应已经在假定的 nadir_body_axes 里。
// body_fixed 返回 stored。sun_facing 在发电表面上返回太阳方向，不改写调用方持有的表面。
func IncidenceNormal(mode string, generates bool, stored, sun umath.Vec3) (umath.Vec3, error) {
	switch mode {
	case core.ArrayPointingBodyFixed:
		return stored, nil
	case core.ArrayPointingSunFacing:
		if !generates {
			return stored, nil
		}
		if !sun.Finite() || math.Abs(sun.Len()-1) > 1e-9 {
			return umath.Vec3{}, fmt.Errorf("太阳方向不是单位向量")
		}
		return sun, nil
	default:
		return umath.Vec3{}, fmt.Errorf("未知帆板指向")
	}
}

// Summary 是命令行注释里的一行指向说明。它不是验收结论。
func Summary(mode string) (string, error) {
	switch mode {
	case core.ArrayPointingBodyFixed:
		return "array_pointing: body_fixed。发电表面继续使用姿态模式写进假定 nadir_body_axes 的存储法向。不是帆板驱动，也不是六自由度。", nil
	case core.ArrayPointingSunFacing:
		return "array_pointing: sun_facing。每个 ψ 把发电表面的法向换成假定 nadir_body_axes 里的太阳方向 (cos β sin ψ, sin β, −cos β cos ψ)，日照样本上的入射余弦为 1。两翼独立指向同一太阳方向，不是共用铰链。表面中心不移动。地影样本发电仍为 0。不是帆板驱动，也不是六自由度。", nil
	default:
		return "", fmt.Errorf("未知帆板指向")
	}
}
