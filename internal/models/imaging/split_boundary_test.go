package imaging

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestPhaseAtBoundaries(t *testing.T) {
	t.Parallel()
	const enter, slew = 100.0, 10.0
	slewEnd := enter + slew
	settleEnd := slewEnd + 5
	returnEnd := settleEnd + slew

	cases := []struct {
		t    float64
		want string
	}{
		{t: enter - 1, want: phaseCruiseBefore},
		{t: enter, want: phaseSlewToImaging},
		{t: slewEnd - 1e-9, want: phaseSlewToImaging},
		{t: slewEnd, want: phaseSettle},
		{t: returnEnd - 1e-9, want: phaseSlewToCruise},
		{t: returnEnd, want: phaseCruiseAfter},
		{t: returnEnd + 100, want: phaseCruiseAfter},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(phaseLabel(tc.want), func(t *testing.T) {
			t.Parallel()
			if got := phaseAt(tc.t, enter, slewEnd, settleEnd, returnEnd); got != tc.want {
				t.Fatalf("phaseAt(%g) = %q, want %q", tc.t, got, tc.want)
			}
		})
	}
}

func TestBlendAtBoundaries(t *testing.T) {
	t.Parallel()
	const enter, slew, settle = 50.0, 10.0, 4.0
	if got := blendAt(enter-1, enter, slew, settle); got != 0 {
		t.Fatalf("before enter = %g", got)
	}
	midSlew := enter + slew/2
	wantMid := 0.5
	if got := blendAt(midSlew, enter, slew, settle); math.Abs(got-wantMid) > 1e-12 {
		t.Fatalf("mid slew = %g, want %g", got, wantMid)
	}
	if got := blendAt(enter+slew, enter, slew, settle); got != 1 {
		t.Fatalf("settle start = %g", got)
	}
	afterReturn := enter + slew + settle + slew + 1
	if got := blendAt(afterReturn, enter, slew, settle); got != 0 {
		t.Fatalf("after return slew = %g", got)
	}
}

func TestGimbalAtLimitBoundaries(t *testing.T) {
	t.Parallel()
	if !gimbalAtLimit(0.1, 0.05, 0.1, 0.05) {
		t.Fatal("along at limit should be true")
	}
	if !gimbalAtLimit(-0.1, 0.04, 0.1, 0.05) {
		t.Fatal("negative along at limit should be true")
	}
	if gimbalAtLimit(0.09, 0.04, 0.1, 0.05) {
		t.Fatal("inside limit should be false")
	}
}

func TestPhaseLabelBoundaries(t *testing.T) {
	t.Parallel()
	if phaseLabel(phaseCruiseBefore) == "" || !strings.Contains(phaseLabel(phaseSlewToImaging), "成像") {
		t.Fatalf("labels = %q / %q", phaseLabel(phaseCruiseBefore), phaseLabel(phaseSlewToImaging))
	}
	if phaseLabel("unknown") != "巡航：过境后" {
		t.Fatalf("default label = %q", phaseLabel("unknown"))
	}
}

func TestAngleBetweenBoundaries(t *testing.T) {
	t.Parallel()
	if got := angleBetween(umath.Vec3{X: 1}, umath.Vec3{X: 1}); math.Abs(got) > 1e-12 {
		t.Fatalf("parallel = %g", got)
	}
	if got := angleBetween(umath.Vec3{X: 1}, umath.Vec3{X: -1}); math.Abs(got-math.Pi) > 1e-12 {
		t.Fatalf("opposite = %g", got)
	}
	if !math.IsNaN(angleBetween(umath.Vec3{}, umath.Vec3{X: 1})) {
		t.Fatal("zero vector should yield NaN")
	}
}

func TestSampleTimesBoundaries(t *testing.T) {
	t.Parallel()
	const period = 6000.0
	const enter = 120.0
	const returnEnd = 150.0
	const settleMid = 132.5
	times := sampleTimes(period, enter, returnEnd, settleMid)
	if len(times) == 0 {
		t.Fatal("expected sample times")
	}
	for i := 1; i < len(times); i++ {
		if times[i] <= times[i-1] {
			t.Fatalf("times not strictly increasing: %v", times)
		}
	}
	hasDense := false
	for _, t := range times {
		if t >= enter && t <= returnEnd && math.Mod(t, 1) < 1e-9 {
			hasDense = true
			break
		}
	}
	if !hasDense {
		t.Fatalf("missing 1 s samples in access window: %v", times)
	}
}

func TestLightingOfBoundaries(t *testing.T) {
	t.Parallel()
	const poor = 0.2
	eclipse := lightingOf(-0.1, poor)
	if eclipse.Verdict != verdictEclipse || !eclipse.LightingPoor {
		t.Fatalf("eclipse block = %#v", eclipse)
	}
	low := lightingOf(0.05, poor)
	if low.Verdict != verdictSunLow || !low.LightingPoor {
		t.Fatalf("low sun block = %#v", low)
	}
	ok := lightingOf(0.5, poor)
	if ok.Verdict != verdictSunAdequate || ok.LightingPoor || ok.SunElevationMarking != core.OutputMarkingSimulated {
		t.Fatalf("adequate block = %#v", ok)
	}
}

func TestWideCameraBoundaries(t *testing.T) {
	t.Parallel()
	sun, _ := umath.Vec3{X: 1, Y: 0.1}.Normalize()
	cam := wideCamera(7e6, sun)
	if cam.Len() <= 0 || math.IsNaN(cam.X) {
		t.Fatalf("camera = %#v", cam)
	}
	zeroSun := wideCamera(7e6, umath.Vec3{})
	if zeroSun.Len() <= 0 {
		t.Fatalf("fallback camera = %#v", zeroSun)
	}
}

func TestFootprintBoundaries(t *testing.T) {
	t.Parallel()
	origin := umath.Vec3{X: 7e6}
	bore := umath.Vec3{X: -1}
	radius := 6371000.0
	half := 0.04
	pts, ok := footprint(origin, bore, radius, half)
	if !ok || len(pts) != 4 {
		t.Fatalf("footprint = %#v ok=%v", pts, ok)
	}
	if _, bad := footprint(origin, umath.Vec3{}, radius, half); bad {
		t.Fatal("zero bore should fail")
	}
}

func TestSchematicGridBoundaries(t *testing.T) {
	t.Parallel()
	target, _ := umath.Vec3{X: 1, Y: 0.1, Z: 0.2}.Normalize()
	block, err := schematicGrid(target, 6371000)
	if err != nil {
		t.Fatalf("schematicGrid: %v", err)
	}
	if block.Marking != core.OutputMarkingSimulated || len(block.Lines) != 14 {
		t.Fatalf("block = %#v", block)
	}
	if _, err := schematicGrid(umath.Vec3{}, 1); err == nil {
		t.Fatal("zero target should fail")
	}
}
