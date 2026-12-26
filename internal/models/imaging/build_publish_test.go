package imaging

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestBuildSchemeBPublishesAssumedAccessGeometry(t *testing.T) {
	req := schemeBRequest()
	doc, err := Build(req)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Schema != outputSchema || doc.Command != "sat access" {
		t.Fatalf("schema/command = %s %s", doc.Schema, doc.Command)
	}
	if doc.ScientificStatus != core.ScientificStatusUnverified || doc.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("honesty = %s %s", doc.ScientificStatus, doc.OutputMarking)
	}
	if doc.NodeKind != core.NodeKindLTAN || doc.SchemeID != "scheme-b" || doc.AccessID != "imaging-access-b" {
		t.Fatalf("identity = %#v", doc)
	}
	if doc.FootprintResolution != "missing" {
		t.Fatalf("footprint_resolution = %q, want missing", doc.FootprintResolution)
	}
	if !strings.Contains(doc.FootprintNote, "不是已验证的地面采样距离") {
		t.Fatalf("footprint note = %q", doc.FootprintNote)
	}
	if doc.Applicability != Applicability() {
		t.Fatal("applicability text drifted")
	}
	if !strings.Contains(doc.Applicability, "footprint_resolution is missing, not a verified GSD") {
		t.Fatal("applicability must keep GSD missing")
	}
	if !strings.Contains(doc.Applicability, "one assumed ground target") {
		t.Fatal("applicability must stay a single assumed target")
	}

	est := mustEstimate(t, req)
	if !almostEqual(doc.Orbit.SemiMajorAxisM, est.SemiMajorAxisM, 1e-9) || !almostEqual(doc.Orbit.PeriodS, est.PeriodS, 1e-9) {
		t.Fatalf("orbit = %#v estimate = %#v", doc.Orbit, est)
	}
	if doc.Orbit.Marking != core.OutputMarkingSimulated {
		t.Fatalf("orbit marking = %q", doc.Orbit.Marking)
	}
	horizon := math.Asin(req.EarthRadiusM / est.SemiMajorAxisM)
	if req.Access.FieldOfRegardRad >= horizon {
		t.Fatal("published field of regard must stay inside the horizon")
	}

	wantTarget := targetHat(req.Access.TargetOrbitAngleRad, req.Access.TargetCrossTrackRad).Scale(req.EarthRadiusM)
	gotTarget := umath.Vec3{X: doc.Target.PositionM[0], Y: doc.Target.PositionM[1], Z: doc.Target.PositionM[2]}
	if !vecAlmostEqual(gotTarget, wantTarget, 1e-6) {
		t.Fatalf("target = %v want %v", gotTarget, wantTarget)
	}
	if math.Abs(gotTarget.Len()-req.EarthRadiusM) > 1e-6 {
		t.Fatalf("target radius = %g", gotTarget.Len())
	}
	if doc.Target.Source != core.SourceAssumed || doc.Target.Marking != core.OutputMarkingSimulated {
		t.Fatalf("target labels = %#v", doc.Target)
	}

	if !almostEqual(doc.Lighting.SunElevationRad, -0.279078856, 5e-10) {
		t.Fatalf("sun elevation = %.12f", doc.Lighting.SunElevationRad)
	}
	if doc.Lighting.Verdict != verdictEclipse || !doc.Lighting.GeometryReachable || !doc.Lighting.LightingPoor {
		t.Fatalf("lighting = %#v", doc.Lighting)
	}
	if doc.Lighting.SunElevationMarking != core.OutputMarkingSimulated || doc.Lighting.PoorThresholdSource != core.SourceAssumed {
		t.Fatalf("lighting labels = %#v", doc.Lighting)
	}

	s := doc.Summary
	if !almostEqual(s.OffNadirRad, 0.789134523, 5e-10) {
		t.Fatalf("off-nadir = %.12f", s.OffNadirRad)
	}
	if !almostEqual(s.GimbalAlongRad, -0.1, 1e-12) || !almostEqual(s.GimbalCrossRad, -0.1, 1e-12) {
		t.Fatalf("gimbal = %g %g", s.GimbalAlongRad, s.GimbalCrossRad)
	}
	if !almostEqual(s.BodySlewRad, 0.651278253, 5e-10) || !almostEqual(s.BodyBoresightSeparationRad, 0.141303299, 5e-10) {
		t.Fatalf("body slew/sep = %g %g", s.BodySlewRad, s.BodyBoresightSeparationRad)
	}
	if !almostEqual(s.SampleGenerationW, 15.506426655, 5e-10) || !almostEqual(s.CruiseGenerationW, 16.719325299, 5e-10) {
		t.Fatalf("generation = %g %g", s.SampleGenerationW, s.CruiseGenerationW)
	}
	if !almostEqual(s.GenerationChangeW, -1.212898644, 5e-10) || !almostEqual(s.PowerMarginChangeW, -1.212898644, 5e-10) {
		t.Fatalf("deltas = %g %g", s.GenerationChangeW, s.PowerMarginChangeW)
	}
	if !almostEqual(s.SamplePowerMarginW, s.SampleGenerationW-req.SunlitLoadW, 1e-12) {
		t.Fatalf("sample margin = %g", s.SamplePowerMarginW)
	}
	if s.Marking != core.OutputMarkingSimulated || !s.NotOrbitAverageLedger {
		t.Fatalf("summary labels = %#v", s)
	}

	if len(doc.Samples) < 5 || len(doc.Beats) != 5 || len(doc.OrbitArc) != 181 {
		t.Fatalf("counts samples=%d beats=%d arc=%d", len(doc.Samples), len(doc.Beats), len(doc.OrbitArc))
	}
	if len(doc.Assumed) != 9 {
		t.Fatalf("assumed count = %d", len(doc.Assumed))
	}
	for _, q := range doc.Assumed {
		if q.Source != core.SourceAssumed || q.Note == "" {
			t.Fatalf("assumed quantity = %#v", q)
		}
	}
	if doc.Display.AxisMap != DisplayAxisMap || doc.Display.GltfAxisMap != GltfAxisMap {
		t.Fatalf("display maps = %#v", doc.Display)
	}
	if doc.Display.SatelliteScaleMarking != "display_only" {
		t.Fatalf("display scale marking = %q", doc.Display.SatelliteScaleMarking)
	}
	if doc.Magnify.Marking != "display_only" || len(doc.Magnify.CameraM) != 9 {
		t.Fatalf("magnify = %#v", doc.Magnify)
	}
	if doc.SchematicMap.Marking != core.OutputMarkingSimulated || len(doc.SchematicMap.Lines) != 14 {
		t.Fatalf("schematic = %#v", doc.SchematicMap)
	}

	settle := settleSample(t, doc)
	if !settle.IntersectionPresent || !settle.FootprintPresent || len(settle.FootprintM) != 4 {
		t.Fatalf("settle footprint = %#v", settle)
	}
	if !settle.GimbalSaturated {
		t.Fatal("scheme B settle should saturate the gimbal")
	}
	hit := umath.Vec3{X: settle.IntersectionM[0], Y: settle.IntersectionM[1], Z: settle.IntersectionM[2]}
	if math.Abs(hit.Len()-req.EarthRadiusM) > 1e-4 {
		t.Fatalf("intersection radius = %g", hit.Len())
	}
	if !almostEqual(settle.BoresightOffNadirRad, s.OffNadirRad, 1e-12) {
		t.Fatalf("settle off-nadir drifted: %g vs %g", settle.BoresightOffNadirRad, s.OffNadirRad)
	}
}

func TestBuildSchemeAKeepsZeroEclipseAndSameAssumedRegion(t *testing.T) {
	doc, err := Build(schemeARequest())
	if err != nil {
		t.Fatal(err)
	}
	if doc.Orbit.EclipseHalfAngleRad != 0 {
		t.Fatalf("scheme A eclipse half-angle = %g, want 0", doc.Orbit.EclipseHalfAngleRad)
	}
	if !almostEqual(doc.Lighting.SunElevationRad, -0.090085636, 5e-10) {
		t.Fatalf("scheme A elevation = %.12f", doc.Lighting.SunElevationRad)
	}
	if doc.Lighting.Verdict != verdictEclipse || !doc.Lighting.GeometryReachable {
		t.Fatalf("scheme A lighting = %#v", doc.Lighting)
	}
	for _, sample := range doc.Samples {
		if sample.SatelliteInEclipse {
			t.Fatalf("scheme A sample t=%g should stay sunlit", sample.TimeS)
		}
		if sample.IntervalLoadName != "sunlit_load_w" {
			t.Fatalf("scheme A load = %s", sample.IntervalLoadName)
		}
	}
}

func TestBuildLightingVerdictsFollowTargetSunElevation(t *testing.T) {
	cases := []struct {
		psi     float64
		verdict string
		poor    bool
	}{
		{psi: 0, verdict: verdictSunAdequate, poor: false},
		{psi: 1.50, verdict: verdictSunLow, poor: true},
		{psi: 1.85, verdict: verdictEclipse, poor: true},
	}
	for _, tc := range cases {
		req := schemeBRequest()
		req.Access.TargetOrbitAngleRad = tc.psi
		doc, err := Build(req)
		if err != nil {
			t.Fatalf("psi=%g: %v", tc.psi, err)
		}
		if doc.Lighting.Verdict != tc.verdict || doc.Lighting.LightingPoor != tc.poor || !doc.Lighting.GeometryReachable {
			t.Fatalf("psi=%g lighting = %#v", tc.psi, doc.Lighting)
		}
		if tc.verdict == verdictSunAdequate && doc.Lighting.SunElevationRad < req.Access.SunElevationPoorRad {
			t.Fatalf("adequate elevation = %g", doc.Lighting.SunElevationRad)
		}
		if tc.verdict == verdictSunLow && (doc.Lighting.SunElevationRad <= 0 || doc.Lighting.SunElevationRad >= req.Access.SunElevationPoorRad) {
			t.Fatalf("low-sun elevation = %g", doc.Lighting.SunElevationRad)
		}
		if tc.verdict == verdictEclipse && doc.Lighting.SunElevationRad > 0 {
			t.Fatalf("eclipse elevation = %g", doc.Lighting.SunElevationRad)
		}
	}
}

func TestBuildPhasesWindowsAndSampleLoads(t *testing.T) {
	req := schemeBRequest()
	doc, err := Build(req)
	if err != nil {
		t.Fatal(err)
	}
	est := mustEstimate(t, req)
	targetT := timeAtPsi(req.Access.TargetOrbitAngleRad, est.PeriodS)
	if targetT <= 0 || targetT >= est.PeriodS {
		t.Fatalf("target time = %g", targetT)
	}

	seen := map[string]int{}
	var prev float64
	eclipseSamples := 0
	for i, sample := range doc.Samples {
		if i > 0 && sample.TimeS <= prev {
			t.Fatalf("sample times not increasing at %d: %g then %g", i, prev, sample.TimeS)
		}
		prev = sample.TimeS
		seen[sample.Phase]++
		if sample.PhaseLabel != phaseLabel(sample.Phase) {
			t.Fatalf("phase label = %q", sample.PhaseLabel)
		}
		if sample.PowerMarking != core.OutputMarkingSimulated || !sample.NotOrbitAverageLedger {
			t.Fatalf("sample power labels = %#v", sample)
		}
		if sample.SatelliteInEclipse {
			eclipseSamples++
			if sample.IntervalLoadName != "eclipse_load_w" || sample.IntervalLoadW != req.EclipseLoadW {
				t.Fatalf("eclipse load = %#v", sample)
			}
			if sample.SampleGenerationW != 0 || sample.CruiseGenerationW != 0 {
				t.Fatalf("eclipse generation = %g %g", sample.SampleGenerationW, sample.CruiseGenerationW)
			}
		} else if sample.IntervalLoadName != "sunlit_load_w" || sample.IntervalLoadW != req.SunlitLoadW {
			t.Fatalf("sunlit load = %#v", sample)
		}
		if !almostEqual(sample.GenerationChangeW, sample.SampleGenerationW-sample.CruiseGenerationW, 1e-12) {
			t.Fatalf("generation change drifted")
		}
		if !almostEqual(sample.PowerMarginChangeW, sample.GenerationChangeW, 1e-12) {
			t.Fatalf("margin change should equal generation change when loads match")
		}
		pos := umath.Vec3{X: sample.PositionM[0], Y: sample.PositionM[1], Z: sample.PositionM[2]}
		if math.Abs(pos.Len()-est.SemiMajorAxisM) > 1e-6 {
			t.Fatalf("sample radius = %g", pos.Len())
		}
		draw := sample.Phase == phaseSlewToImaging || sample.Phase == phaseSettle || sample.Phase == phaseSlewToCruise
		if sample.DrawBoresight != draw {
			t.Fatalf("draw boresight phase=%s got=%v", sample.Phase, sample.DrawBoresight)
		}
	}
	for _, phase := range []string{phaseCruiseBefore, phaseSlewToImaging, phaseSettle, phaseSlewToCruise, phaseCruiseAfter} {
		if seen[phase] == 0 {
			t.Fatalf("missing phase %s in %v", phase, seen)
		}
	}
	if eclipseSamples == 0 {
		t.Fatal("scheme B sequence should include eclipse samples")
	}

	if doc.Beats[0].OrbitT1S >= doc.Beats[1].OrbitT0S+1e-9 {
		t.Fatalf("wide beat should end at enter: %#v", doc.Beats[0])
	}
	if doc.Beats[1].OrbitT0S != doc.Beats[0].OrbitT1S {
		t.Fatalf("slew should start at enter")
	}
	settleMid := doc.Summary.SettleTimeS
	if !almostEqual(doc.Beats[3].OrbitT0S, settleMid, 1e-9) || !almostEqual(doc.Beats[3].OrbitT1S, settleMid, 1e-9) {
		t.Fatalf("magnify beat = %#v settle=%g", doc.Beats[3], settleMid)
	}

	enter := doc.Beats[1].OrbitT0S
	targetPos := targetHat(req.Access.TargetOrbitAngleRad, req.Access.TargetCrossTrackRad).Scale(req.EarthRadiusM)
	inside := func(tm float64) (bool, error) {
		return inFieldOfRegard(tm, est, req.EarthRadiusM, targetPos, req.Access.FieldOfRegardRad)
	}
	gotEnter, gotExit, err := accessWindow(est.PeriodS, targetT, inside)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(gotEnter-enter) > 1e-3 {
		t.Fatalf("published enter %g != window enter %g", enter, gotEnter)
	}
	if !(gotEnter < targetT && targetT < gotExit) {
		t.Fatalf("target time %g not inside window [%g, %g]", targetT, gotEnter, gotExit)
	}
	insideEnter, err := inside(enter + 1e-3)
	if err != nil || !insideEnter {
		t.Fatalf("just after enter should be inside: %v %v", insideEnter, err)
	}
}

func TestBuildAttitudeAndPointingChangeSampleWatts(t *testing.T) {
	base, err := Build(schemeBRequest())
	if err != nil {
		t.Fatal(err)
	}
	rollReq := schemeBRequest()
	rollReq.AttitudeMode = "velocity_roll_to_zenith"
	roll, err := Build(rollReq)
	if err != nil {
		t.Fatal(err)
	}
	if almostEqual(roll.Summary.CruiseGenerationW, base.Summary.CruiseGenerationW, 1e-6) {
		t.Fatal("velocity_roll_to_zenith should change cruise generation")
	}
	if !almostEqual(roll.Summary.SampleGenerationW, base.Summary.SampleGenerationW, 5e-10) {
		t.Fatalf("imaging sample generation should still look at the target: %g", roll.Summary.SampleGenerationW)
	}

	sunReq := schemeBRequest()
	sunReq.ArrayPointing = "sun_facing"
	sun, err := Build(sunReq)
	if err != nil {
		t.Fatal(err)
	}
	if sun.Summary.SampleGenerationW <= base.Summary.SampleGenerationW {
		t.Fatalf("sun_facing generation = %g", sun.Summary.SampleGenerationW)
	}
	if !almostEqual(sun.Summary.GenerationChangeW, 0, 1e-9) {
		t.Fatalf("sun_facing gimbal/body split should not change sun_facing watts: %g", sun.Summary.GenerationChangeW)
	}
}

func TestApplicabilityAndNotesStayHonest(t *testing.T) {
	text := Applicability()
	for _, want := range []string{
		"circular SSO approximation",
		"no epoch",
		"no 6-DOF integrator",
		"not a verified GSD",
		"neither sample watt is the orbit-average ledger",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("applicability missing %q", want)
		}
	}
	notes := notes()
	if len(notes) < 5 {
		t.Fatalf("notes = %v", notes)
	}
	joined := strings.Join(notes, "\n")
	if !strings.Contains(joined, "assumed") || !strings.Contains(joined, "unverified") || !strings.Contains(joined, "simulated") {
		t.Fatalf("notes lost honesty labels: %s", joined)
	}
	list := assumedList(schemeBAccess())
	if len(list) != 9 || list[0].Name != "target_orbit_angle_rad" || list[0].Unit != "rad" {
		t.Fatalf("assumed list = %#v", list)
	}
}

func settleSample(t *testing.T, doc Document) Sample {
	t.Helper()
	for _, sample := range doc.Samples {
		if math.Abs(sample.TimeS-doc.Summary.SettleTimeS) < 1e-6 {
			return sample
		}
	}
	t.Fatal("settle sample missing")
	return Sample{}
}
