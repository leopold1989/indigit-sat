package imaging

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestValidateRequestRejectsIncompleteIdentityAndAccess(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*Request)
		want string
	}{
		{name: "empty scheme", mut: func(r *Request) { r.SchemeID = "" }, want: "缺少方案身份"},
		{name: "empty identity", mut: func(r *Request) { r.FrozenIdentity = "" }, want: "缺少方案身份"},
		{name: "empty source", mut: func(r *Request) { r.SourceSHA256 = "" }, want: "缺少方案身份"},
		{name: "no surfaces", mut: func(r *Request) { r.Surfaces = nil }, want: "没有表面"},
		{name: "empty access id", mut: func(r *Request) { r.Access.ID = "" }, want: "访问编号不能为空"},
		{name: "nan along", mut: func(r *Request) { r.Access.TargetOrbitAngleRad = math.NaN() }, want: "目标角度不是有限数"},
		{name: "inf cross", mut: func(r *Request) { r.Access.TargetCrossTrackRad = math.Inf(1) }, want: "目标角度不是有限数"},
		{name: "cross at pi/2", mut: func(r *Request) { r.Access.TargetCrossTrackRad = math.Pi / 2 }, want: "跨轨角超出"},
		{name: "cross below -pi/2", mut: func(r *Request) { r.Access.TargetCrossTrackRad = -math.Pi / 2 }, want: "跨轨角超出"},
		{name: "gimbal along zero", mut: func(r *Request) { r.Access.GimbalLimitAlongRad = 0 }, want: "万向架限度"},
		{name: "gimbal cross negative", mut: func(r *Request) { r.Access.GimbalLimitCrossRad = -0.1 }, want: "万向架限度"},
		{name: "gimbal along pi/2", mut: func(r *Request) { r.Access.GimbalLimitAlongRad = math.Pi / 2 }, want: "万向架限度"},
		{name: "for zero", mut: func(r *Request) { r.Access.FieldOfRegardRad = 0 }, want: "可成像范围"},
		{name: "for pi/2", mut: func(r *Request) { r.Access.FieldOfRegardRad = math.Pi / 2 }, want: "可成像范围"},
		{name: "slew zero", mut: func(r *Request) { r.Access.SlewDurationS = 0 }, want: "机动时长"},
		{name: "settle negative", mut: func(r *Request) { r.Access.SettleDurationS = -1 }, want: "稳住时长"},
		{name: "fov zero", mut: func(r *Request) { r.Access.FOVHalfAngleRad = 0 }, want: "视场半角"},
		{name: "fov 0.3", mut: func(r *Request) { r.Access.FOVHalfAngleRad = 0.3 }, want: "视场半角"},
		{name: "poor zero", mut: func(r *Request) { r.Access.SunElevationPoorRad = 0 }, want: "日照过低阈值"},
		{name: "poor pi/2", mut: func(r *Request) { r.Access.SunElevationPoorRad = math.Pi / 2 }, want: "日照过低阈值"},
		{name: "empty note", mut: func(r *Request) { r.Access.FOVHalfAngleNote = "" }, want: "说明不能为空"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := schemeBRequest()
			tc.mut(&req)
			if err := validateRequest(req); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("validateRequest = %v, want %q", err, tc.want)
			}
			doc, err := Build(req)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Build = %v, want %q", err, tc.want)
			}
			if doc.Schema != "" || len(doc.Samples) != 0 {
				t.Fatalf("failed Build returned a partial document: %#v", doc)
			}
		})
	}
}

func TestBuildRejectsOrbitHorizonWindowAndAttitudeErrors(t *testing.T) {
	req := schemeBRequest()
	req.AltitudeM = 0
	if _, err := Build(req); err == nil || !strings.Contains(err.Error(), "轨道假设不完整") {
		t.Fatalf("altitude 0: %v", err)
	}

	req = schemeBRequest()
	req.AttitudeMode = "controlled"
	if _, err := Build(req); err == nil || !strings.Contains(err.Error(), "未知姿态模式") {
		t.Fatalf("unknown attitude: %v", err)
	}

	req = schemeBRequest()
	est := mustEstimate(t, req)
	horizon := math.Asin(req.EarthRadiusM / est.SemiMajorAxisM)
	req.Access.FieldOfRegardRad = horizon
	if _, err := Build(req); err == nil || !strings.Contains(err.Error(), "不小于地平角") {
		t.Fatalf("FOR at horizon: %v", err)
	}

	req = schemeBRequest()
	req.Access.TargetCrossTrackRad = 1.2
	if _, err := Build(req); err == nil || !strings.Contains(err.Error(), "不在可成像范围内") {
		t.Fatalf("cross 1.2: %v", err)
	}

	req = schemeBRequest()
	req.Access.FieldOfRegardRad = 0.05
	if _, err := Build(req); err == nil || !strings.Contains(err.Error(), "不在可成像范围内") {
		t.Fatalf("FOR 0.05: %v", err)
	}

	req = schemeBRequest()
	req.Access.TargetOrbitAngleRad = -math.Pi
	req.Access.FieldOfRegardRad = 1.1
	if _, err := Build(req); err == nil || !strings.Contains(err.Error(), "跨接窗口") {
		t.Fatalf("wrap window: %v", err)
	}

	req = schemeBRequest()
	req.Access.SlewDurationS = 400
	req.Access.SettleDurationS = 400
	if _, err := Build(req); err == nil || !strings.Contains(err.Error(), "放不进可成像范围") {
		t.Fatalf("long slew: %v", err)
	}

	req = schemeBRequest()
	req.ArrayPointing = "tracking"
	if _, err := Build(req); err == nil {
		t.Fatal("unknown array pointing should fail during sample watts")
	}
}

func TestFiniteDocumentRejectsIncompleteOrNonFiniteSamples(t *testing.T) {
	ok := Document{
		Samples:  []Sample{{SampleGenerationW: 1, SamplePowerMarginW: 1, BodySlewRad: 0}, {SampleGenerationW: 1, SamplePowerMarginW: 1, BodySlewRad: 0}, {SampleGenerationW: 1, SamplePowerMarginW: 1, BodySlewRad: 0}, {SampleGenerationW: 1, SamplePowerMarginW: 1, BodySlewRad: 0}, {SampleGenerationW: 1, SamplePowerMarginW: 1, BodySlewRad: 0}},
		Beats:    make([]Beat, 5),
		OrbitArc: []ArcPoint{{}, {}},
	}
	if err := finiteDocument(ok); err != nil {
		t.Fatal(err)
	}
	short := ok
	short.Samples = short.Samples[:4]
	if err := finiteDocument(short); err == nil || !strings.Contains(err.Error(), "不完整") {
		t.Fatalf("short samples: %v", err)
	}
	beats := ok
	beats.Beats = beats.Beats[:4]
	if err := finiteDocument(beats); err == nil {
		t.Fatal("short beats should fail")
	}
	arc := ok
	arc.OrbitArc = arc.OrbitArc[:1]
	if err := finiteDocument(arc); err == nil {
		t.Fatal("short arc should fail")
	}
	nan := ok
	nan.Samples = append([]Sample{}, ok.Samples...)
	nan.Samples[2].SampleGenerationW = math.NaN()
	if err := finiteDocument(nan); err == nil || !strings.Contains(err.Error(), "非有限数") {
		t.Fatalf("nan sample: %v", err)
	}
	inf := ok
	inf.Samples = append([]Sample{}, ok.Samples...)
	inf.Samples[1].BodySlewRad = math.Inf(1)
	if err := finiteDocument(inf); err == nil {
		t.Fatal("inf slew should fail")
	}
}

func TestBuildDoesNotRewriteHonestyOnSchemeAAndB(t *testing.T) {
	for _, req := range []Request{schemeARequest(), schemeBRequest()} {
		doc, err := Build(req)
		if err != nil {
			t.Fatal(err)
		}
		if doc.ScientificStatus != core.ScientificStatusUnverified || doc.OutputMarking != core.OutputMarkingSimulated {
			t.Fatalf("%s honesty = %s %s", req.SchemeID, doc.ScientificStatus, doc.OutputMarking)
		}
		if doc.FootprintResolution != footprintResolution {
			t.Fatalf("%s footprint resolution = %q", req.SchemeID, doc.FootprintResolution)
		}
	}
}
