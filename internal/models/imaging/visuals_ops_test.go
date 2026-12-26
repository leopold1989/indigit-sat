package imaging

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestDisplayBlockUsesPublishedScalesAndSunMarker(t *testing.T) {
	sun := sunFixed(-0.4)
	block := displayBlock(7e6, 6e5, sun)
	if block.AxisMap != DisplayAxisMap || block.GltfAxisMap != GltfAxisMap {
		t.Fatalf("axis maps = %#v", block)
	}
	if block.SatelliteScale != 500000 || block.SatelliteScaleMarking != "display_only" {
		t.Fatalf("scale = %#v", block)
	}
	if !almostEqual(block.AxisLengthM, 6e5*0.25, 1e-12) {
		t.Fatalf("axis length = %g", block.AxisLengthM)
	}
	marker := umath.Vec3{X: block.SunMarkerM[0], Y: block.SunMarkerM[1], Z: block.SunMarkerM[2]}
	if !vecAlmostEqual(marker, sun.Scale(7e6*1.5), 1e-6) {
		t.Fatalf("sun marker = %v", marker)
	}
	cam := umath.Vec3{X: block.WideCameraM[0], Y: block.WideCameraM[1], Z: block.WideCameraM[2]}
	if cam.Len() <= 7e6 {
		t.Fatalf("wide camera should sit outside the orbit: %g", cam.Len())
	}
	if !strings.Contains(block.Note, "不是几何权威") {
		t.Fatalf("display note = %q", block.Note)
	}
}

func TestLightingOfElevationBoundaries(t *testing.T) {
	const poor = 0.2
	zero := lightingOf(0, poor)
	if zero.Verdict != verdictEclipse || !zero.LightingPoor {
		t.Fatalf("zero elevation = %#v", zero)
	}
	atPoor := lightingOf(poor, poor)
	if atPoor.Verdict != verdictSunAdequate || atPoor.LightingPoor {
		t.Fatalf("threshold elevation = %#v", atPoor)
	}
	if atPoor.PoorThresholdRad != poor || atPoor.GeometryReachable != true {
		t.Fatalf("threshold block = %#v", atPoor)
	}
}

func TestFootprintCornersLieOnEarthAndMissWhenRaysLeave(t *testing.T) {
	origin := umath.Vec3{X: 7e6}
	bore := umath.Vec3{X: -1}
	pts, ok := footprint(origin, bore, 6378137, 0.04)
	if !ok || len(pts) != 4 {
		t.Fatalf("footprint = %#v ok=%v", pts, ok)
	}
	for i, p := range pts {
		r := math.Hypot(p[0], math.Hypot(p[1], p[2]))
		if math.Abs(r-6378137) > 1e-3 {
			t.Fatalf("corner %d radius = %g", i, r)
		}
	}
	if _, ok := footprint(origin, umath.Vec3{Y: 1}, 6378137, 0.04); ok {
		t.Fatal("sideways boresight should miss the Earth")
	}
	if _, ok := footprint(origin, bore, 6378137, 1.2); ok {
		t.Fatal("wide half-angle near a miss should fail when a corner ray leaves Earth")
	}
}

func TestMagnifyPathFollowsPublishedLookAndRejectsMissingHit(t *testing.T) {
	if _, err := magnifyPath(Sample{}); err == nil || !strings.Contains(err.Error(), "缺少地面交点") {
		t.Fatalf("missing hit: %v", err)
	}
	same := Sample{
		IntersectionPresent: true,
		PositionM:           [3]float64{7e6, 0, 0},
		IntersectionM:       [3]float64{7e6, 0, 0},
	}
	if _, err := magnifyPath(same); err == nil || !strings.Contains(err.Error(), "视线长度无效") {
		t.Fatalf("zero slant: %v", err)
	}

	settle := Sample{
		IntersectionPresent: true,
		PositionM:           [3]float64{7e6, 0, 0},
		IntersectionM:       [3]float64{6378137, 0, 0},
	}
	block, err := magnifyPath(settle)
	if err != nil {
		t.Fatal(err)
	}
	if block.Marking != "display_only" || len(block.CameraM) != 9 {
		t.Fatalf("magnify = %#v", block)
	}
	if block.LookAtM != settle.IntersectionM {
		t.Fatalf("look-at = %v", block.LookAtM)
	}
	first := umath.Vec3{X: block.CameraM[0][0], Y: block.CameraM[0][1], Z: block.CameraM[0][2]}
	sat := umath.Vec3{X: 7e6}
	if first.Sub(sat).Len() <= 0 {
		t.Fatal("first camera should be laterally offset from the satellite")
	}
	last := umath.Vec3{X: block.CameraM[8][0], Y: block.CameraM[8][1], Z: block.CameraM[8][2]}
	hit := umath.Vec3{X: 6378137}
	if last.Sub(hit).Len() >= sat.Sub(hit).Len() {
		t.Fatal("magnify path should approach the ground hit")
	}
}

func TestSchematicGridPointsStayOnEarth(t *testing.T) {
	target, _ := umath.Vec3{X: 1, Y: 0.1, Z: 0.2}.Normalize()
	block, err := schematicGrid(target, 6378137)
	if err != nil {
		t.Fatal(err)
	}
	if block.Marking != core.OutputMarkingSimulated || !strings.Contains(block.Note, "不是测量影像") {
		t.Fatalf("schematic labels = %#v", block)
	}
	if len(block.Lines) != 14 {
		t.Fatalf("lines = %d", len(block.Lines))
	}
	for i, line := range block.Lines {
		if len(line.PointsM) != 7 {
			t.Fatalf("line %d points = %d", i, len(line.PointsM))
		}
		for _, p := range line.PointsM {
			r := math.Hypot(p[0], math.Hypot(p[1], p[2]))
			if math.Abs(r-6378137) > 1e-6 {
				t.Fatalf("grid radius = %g", r)
			}
		}
	}
}

func TestWideCameraFallsBackWhenSunIsAlongY(t *testing.T) {
	cam := wideCamera(7e6, umath.Vec3{Y: 1})
	if cam.Len() <= 0 || math.IsNaN(cam.X) || math.IsInf(cam.Len(), 0) {
		t.Fatalf("fallback camera = %#v", cam)
	}
	if math.Abs(cam.Len()-7e6*4.2) > 1e-6 {
		t.Fatalf("camera radius = %g", cam.Len())
	}
}
