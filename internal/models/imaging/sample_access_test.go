package imaging

import (
	"fmt"
	"math"
	"strings"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestInFieldOfRegardHorizonOffNadirAndInvalidTarget(t *testing.T) {
	req := schemeBRequest()
	est := mustEstimate(t, req)
	target := targetHat(req.Access.TargetOrbitAngleRad, req.Access.TargetCrossTrackRad).Scale(req.EarthRadiusM)
	targetT := timeAtPsi(req.Access.TargetOrbitAngleRad, est.PeriodS)

	ok, err := inFieldOfRegard(targetT, est, req.EarthRadiusM, target, req.Access.FieldOfRegardRad)
	if err != nil || !ok {
		t.Fatalf("target epoch should be inside FOR: %v %v", ok, err)
	}
	ok, err = inFieldOfRegard(targetT, est, req.EarthRadiusM, target, 0.05)
	if err != nil || ok {
		t.Fatalf("tight FOR should exclude the published off-nadir: %v %v", ok, err)
	}
	ok, err = inFieldOfRegard(0, est, req.EarthRadiusM, target, req.Access.FieldOfRegardRad)
	if err != nil || ok {
		t.Fatalf("orbit start should not see the scheme B target: %v %v", ok, err)
	}

	if _, err := inFieldOfRegard(targetT, est, req.EarthRadiusM, umath.Vec3{}, req.Access.FieldOfRegardRad); err == nil {
		t.Fatal("zero target should fail")
	}
	sat := satPosition(psiAtTime(targetT, est.PeriodS), est.SemiMajorAxisM)
	ok, err = inFieldOfRegard(targetT, est, req.EarthRadiusM, sat, req.Access.FieldOfRegardRad)
	if err != nil || ok {
		t.Fatalf("look from satellite to itself should be invisible: %v %v", ok, err)
	}

	far := targetHat(req.Access.TargetOrbitAngleRad+math.Pi, 0).Scale(req.EarthRadiusM)
	ok, err = inFieldOfRegard(targetT, est, req.EarthRadiusM, far, math.Pi/2-1e-3)
	if err != nil || ok {
		t.Fatalf("antipodal target should sit below the horizon: %v %v", ok, err)
	}
}

func TestAccessWindowBracketsTargetAndHonorsInsideErrors(t *testing.T) {
	req := schemeBRequest()
	est := mustEstimate(t, req)
	target := targetHat(req.Access.TargetOrbitAngleRad, req.Access.TargetCrossTrackRad).Scale(req.EarthRadiusM)
	targetT := timeAtPsi(req.Access.TargetOrbitAngleRad, est.PeriodS)
	inside := func(tm float64) (bool, error) {
		return inFieldOfRegard(tm, est, req.EarthRadiusM, target, req.Access.FieldOfRegardRad)
	}
	enter, exit, err := accessWindow(est.PeriodS, targetT, inside)
	if err != nil {
		t.Fatal(err)
	}
	if !(enter < targetT && targetT < exit) {
		t.Fatalf("window [%g, %g] does not contain target %g", enter, exit, targetT)
	}
	if exit-enter < 2*req.Access.SlewDurationS+req.Access.SettleDurationS {
		t.Fatalf("published window too short: %g", exit-enter)
	}
	before, err := inside(enter - 0.05)
	if err != nil || before {
		t.Fatalf("just before enter should be outside: %v %v", before, err)
	}
	after, err := inside(exit + 0.05)
	if err != nil || after {
		t.Fatalf("just after exit should be outside: %v %v", after, err)
	}
	mid, err := inside((enter + exit) / 2)
	if err != nil || !mid {
		t.Fatalf("window midpoint should be inside: %v %v", mid, err)
	}

	boom := func(float64) (bool, error) { return false, fmt.Errorf("inside failed") }
	if _, _, err := accessWindow(est.PeriodS, targetT, boom); err == nil {
		t.Fatal("accessWindow should surface inside errors")
	}
	if _, err := edge(0, targetT, true, boom); err == nil {
		t.Fatal("enter edge should surface inside errors")
	}
	if _, err := edge(targetT, est.PeriodS, false, boom); err == nil {
		t.Fatal("exit edge should surface inside errors")
	}
	calls := 0
	failExit := func(tm float64) (bool, error) {
		calls++
		if tm > targetT {
			return false, fmt.Errorf("exit probe failed")
		}
		return inside(tm)
	}
	if _, _, err := accessWindow(est.PeriodS, targetT, failExit); err == nil || !strings.Contains(err.Error(), "exit probe failed") {
		t.Fatalf("exit window error: %v calls=%d", err, calls)
	}
}

func TestEvalSampleCruiseSettleAndErrorPaths(t *testing.T) {
	req := schemeBRequest()
	est := mustEstimate(t, req)
	qCruise, ok := cruiseQuat(req.AttitudeMode)
	if !ok {
		t.Fatal("cruise quat")
	}
	target := targetHat(req.Access.TargetOrbitAngleRad, req.Access.TargetCrossTrackRad).Scale(req.EarthRadiusM)
	targetT := timeAtPsi(req.Access.TargetOrbitAngleRad, est.PeriodS)
	inside := func(tm float64) (bool, error) {
		return inFieldOfRegard(tm, est, req.EarthRadiusM, target, req.Access.FieldOfRegardRad)
	}
	enter, exit, err := accessWindow(est.PeriodS, targetT, inside)
	if err != nil {
		t.Fatal(err)
	}
	slewEnd := enter + req.Access.SlewDurationS
	settleEnd := slewEnd + req.Access.SettleDurationS
	returnEnd := settleEnd + req.Access.SlewDurationS
	settleMid := slewEnd + req.Access.SettleDurationS/2
	if returnEnd >= exit {
		t.Fatalf("return %g exit %g", returnEnd, exit)
	}

	cruise, err := evalSample(0, est, req, qCruise, target, enter, slewEnd, settleEnd, returnEnd)
	if err != nil {
		t.Fatal(err)
	}
	if cruise.Phase != phaseCruiseBefore || cruise.GimbalAlongRad != 0 || cruise.GimbalCrossRad != 0 {
		t.Fatalf("cruise sample = %#v", cruise)
	}
	if cruise.BodySlewRad > 1e-9 {
		t.Fatalf("cruise body slew = %g", cruise.BodySlewRad)
	}
	if cruise.DrawBoresight {
		t.Fatal("cruise should not draw the imaging boresight")
	}

	settle, err := evalSample(settleMid, est, req, qCruise, target, enter, slewEnd, settleEnd, returnEnd)
	if err != nil {
		t.Fatal(err)
	}
	if settle.Phase != phaseSettle || !settle.DrawBoresight || !settle.IntersectionPresent || !settle.FootprintPresent {
		t.Fatalf("settle sample = %#v", settle)
	}
	if !settle.GimbalSaturated {
		t.Fatal("settle should saturate the published gimbal limits")
	}
	if math.Abs(settle.GimbalAlongRad) > req.Access.GimbalLimitAlongRad+1e-12 || math.Abs(settle.GimbalCrossRad) > req.Access.GimbalLimitCrossRad+1e-12 {
		t.Fatalf("gimbal left limits: %g %g", settle.GimbalAlongRad, settle.GimbalCrossRad)
	}
	if settle.TargetOffNadirRad <= req.Access.GimbalLimitCrossRad {
		t.Fatalf("off-nadir %g should exceed the gimbal so the body supplies the rest", settle.TargetOffNadirRad)
	}

	bad := req
	bad.ArrayPointing = "tracking"
	if _, err := evalSample(settleMid, est, bad, qCruise, target, enter, slewEnd, settleEnd, returnEnd); err == nil {
		t.Fatal("invalid pointing should fail watts")
	}

	sat := satPosition(psiAtTime(slewEnd-1, est.PeriodS), est.SemiMajorAxisM)
	if _, err := evalSample(slewEnd-1, est, req, qCruise, sat, enter, slewEnd, settleEnd, returnEnd); err == nil || !strings.Contains(err.Error(), "看不到假定目标") {
		t.Fatalf("coincident target during slew: %v", err)
	}
	satHat, ok := sat.Normalize()
	if !ok {
		t.Fatal("satellite direction")
	}
	zenithTarget := sat.Add(satHat)
	if _, err := evalSample(slewEnd-1, est, req, qCruise, zenithTarget, enter, slewEnd, settleEnd, returnEnd); err == nil || !strings.Contains(err.Error(), "不在本体前方") {
		t.Fatalf("zenith target during slew: %v", err)
	}
}

func TestWattsUsesRotatedNormalsAndEclipseZero(t *testing.T) {
	req := schemeBRequest()
	est := mustEstimate(t, req)
	q := quatIdentity()
	sunlit, err := watts(req.Surfaces, q, est.BetaRad, 0, req.SolarConstant, req.ArrayPointing, false)
	if err != nil {
		t.Fatal(err)
	}
	if sunlit <= 0 {
		t.Fatalf("sunlit watts = %g", sunlit)
	}
	eclipsed, err := watts(req.Surfaces, q, est.BetaRad, 0, req.SolarConstant, req.ArrayPointing, true)
	if err != nil {
		t.Fatal(err)
	}
	if eclipsed != 0 {
		t.Fatalf("eclipse watts = %g", eclipsed)
	}
	if _, err := watts(req.Surfaces, q, est.BetaRad, 0, req.SolarConstant, "tracking", false); err == nil {
		t.Fatal("unknown pointing should fail")
	}
}

func TestBlendAtReturnSlewAndPhaseSettleEnd(t *testing.T) {
	const enter, slew, settle = 50.0, 10.0, 4.0
	slewEnd := enter + slew
	settleEnd := slewEnd + settle
	returnEnd := settleEnd + slew
	if got := phaseAt(settleEnd, enter, slewEnd, settleEnd, returnEnd); got != phaseSlewToCruise {
		t.Fatalf("settle end phase = %s", got)
	}
	backMid := settleEnd + slew/2
	if got := blendAt(backMid, enter, slew, settle); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("return slew blend = %g", got)
	}
	if got := blendAt(enter, enter, slew, settle); got != 0 {
		t.Fatalf("enter blend = %g", got)
	}
}

func TestSampleTimesKeepsSettleMidAndDropsWindowCruiseTicks(t *testing.T) {
	times := sampleTimes(6000, 120, 150, 132.5)
	foundMid := false
	foundReturn := false
	for _, tm := range times {
		if math.Abs(tm-132.5) < 1e-9 {
			foundMid = true
		}
		if math.Abs(tm-150) < 1e-9 {
			foundReturn = true
		}
		if tm > 120 && tm < 150 && math.Mod(tm, 60) == 0 && math.Abs(tm-120) > 1e-9 && math.Abs(tm-150) > 1e-9 {
			t.Fatalf("60 s cruise tick leaked into the access window: %g", tm)
		}
	}
	if !foundMid || !foundReturn {
		t.Fatalf("missing settle mid or return end: %v", times)
	}
}
