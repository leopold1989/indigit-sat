package imaging

import (
	"math"
	"testing"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

const assumedNote = "假定输入，不是测量。"

func schemeBSurfaces() []geometry.Surface {
	return []geometry.Surface{
		{
			Name: "wing_pos_y", Role: geometry.RoleSolarArray, Area: 0.12,
			Normal: umath.Vec3{Y: 1}, SolarAbsorptance: 0.92, IREmissivity: 0.85,
			CellEfficiency: 0.3, PackingFactor: 0.9, SubstrateSolarAbsorptance: 0.4,
			GeneratesPower: true,
		},
		{
			Name: "wing_neg_y", Role: geometry.RoleSolarArray, Area: 0.12,
			Normal: umath.Vec3{Y: -1}, SolarAbsorptance: 0.92, IREmissivity: 0.85,
			CellEfficiency: 0.3, PackingFactor: 0.9, SubstrateSolarAbsorptance: 0.4,
			GeneratesPower: true,
		},
	}
}

func schemeBAccess() Access {
	return Access{
		ID:                   "imaging-access-b",
		TargetOrbitAngleRad:  1.85,
		TargetCrossTrackRad:  0.055,
		GimbalLimitAlongRad:  0.1,
		GimbalLimitCrossRad:  0.1,
		FieldOfRegardRad:     0.85,
		SlewDurationS:        12,
		SettleDurationS:      8,
		FOVHalfAngleRad:      0.04,
		SunElevationPoorRad:  0.175,
		TargetOrbitAngleNote: assumedNote,
		TargetCrossTrackNote: assumedNote,
		GimbalLimitAlongNote: assumedNote,
		GimbalLimitCrossNote: assumedNote,
		FieldOfRegardNote:    assumedNote,
		SlewDurationNote:     assumedNote,
		SettleDurationNote:   assumedNote,
		FOVHalfAngleNote:     assumedNote,
		SunElevationPoorNote: assumedNote,
	}
}

func schemeBRequest() Request {
	return Request{
		SchemeID:         "scheme-b",
		FrozenIdentity:   "sha256:test-identity",
		SourceSHA256:     "sha256:test-source",
		AttitudeMode:     "nadir_pointing",
		ArrayPointing:    "body_fixed",
		AltitudeM:        600000,
		EarthRadiusM:     6378137,
		Mu:               3.986004418e14,
		J2:               0.00108263,
		SunSyncPeriodS:   31556925.2,
		SolarDeclination: 0,
		NodalLocalTimeH:  10.5,
		SolarConstant:    1361,
		SunlitLoadW:      30,
		EclipseLoadW:     30,
		Surfaces:         schemeBSurfaces(),
		Access:           schemeBAccess(),
	}
}

func schemeARequest() Request {
	req := schemeBRequest()
	req.SchemeID = "scheme-a"
	req.AltitudeM = 500000
	req.NodalLocalTimeH = 6
	req.Access.ID = "imaging-access-a"
	return req
}

func mustEstimate(t *testing.T, req Request) environment.Estimate {
	t.Helper()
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
		t.Fatalf("Evaluate: %v", err)
	}
	return est
}

func almostEqual(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol
}

func vecAlmostEqual(got, want umath.Vec3, tol float64) bool {
	return got.Sub(want).Len() <= tol
}
