package imaging

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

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
