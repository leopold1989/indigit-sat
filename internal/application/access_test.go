package application

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/imaging"
)

func TestImagingAccessOnSchemeB(t *testing.T) {
	doc := publishDemo(t)
	if doc.ScientificStatus != core.ScientificStatusUnverified || doc.OutputMarking != core.OutputMarkingSimulated {
		t.Fatalf("标记不对：%s %s", doc.ScientificStatus, doc.OutputMarking)
	}
	if doc.SchemeID != "scheme-b" || doc.NodeKind != "ltan" {
		t.Fatalf("方案或节点不对：%s %s", doc.SchemeID, doc.NodeKind)
	}
	if doc.FootprintResolution != "missing" {
		t.Fatal("足迹分辨率不应写成已验证的 GSD")
	}
	if !doc.Lighting.GeometryReachable || !doc.Lighting.LightingPoor {
		t.Fatalf("这一次演示应是几何可达但光照差：%+v", doc.Lighting)
	}
	if doc.Lighting.Label == "" || doc.Summary.NotOrbitAverageLedger != true {
		t.Fatal("光照结论或账本隔离丢失")
	}
	seenEclipse := false
	seenSun := false
	for _, point := range doc.OrbitArc {
		if point.InEclipse {
			seenEclipse = true
		} else {
			seenSun = true
		}
	}
	if !seenEclipse || !seenSun {
		t.Fatal("方案 B 的轨道弧应同时有地影和日照")
	}
	phases := map[string]int{}
	var settle int
	for _, sample := range doc.Samples {
		phases[sample.Phase]++
		if math.Abs(sample.GimbalAlongRad) > doc.Assumed[2].Value+1e-9 || math.Abs(sample.GimbalCrossRad) > doc.Assumed[3].Value+1e-9 {
			t.Fatalf("万向架超出假定限度：%+v", sample)
		}
		if sample.PowerMarginChangeW != sample.GenerationChangeW {
			t.Fatalf("同一负载下裕度变化应等于发电变化")
		}
		if math.Abs(sample.SamplePowerMarginW-(sample.SampleGenerationW-sample.IntervalLoadW)) > 1e-9 {
			t.Fatal("样本功率裕度不是发电减去该样本的区间负载")
		}
		if sample.Phase == "settle" {
			settle++
			if !sample.GimbalSaturated || sample.BodySlewRad < 0.05 || sample.BodyBoresightSeparationRad < 0.05 {
				t.Fatalf("稳住时应由本体补足万向架限度：slew %g separation %g saturated %v", sample.BodySlewRad, sample.BodyBoresightSeparationRad, sample.GimbalSaturated)
			}
			if !sample.IntersectionPresent || !sample.DrawBoresight {
				t.Fatal("稳住时应画出视线和交点")
			}
			if angle(sample.BoresightF, sub(sample.IntersectionM, sample.PositionM)) > 1e-6 {
				t.Fatal("视线没有落到发表的交点")
			}
			if angle(sample.BoresightF, sub(doc.Target.PositionM, sample.PositionM)) > 1e-5 {
				t.Fatal("稳住时视线没有对准假定目标")
			}
			if sample.SatelliteInEclipse {
				t.Fatal("这一次访问的卫星应在日照里，发电变化才来自帆板法向")
			}
		}
		if sample.Phase == "cruise_before" && (math.Abs(sample.GimbalAlongRad) > 1e-9 || sample.BodySlewRad > 1e-8) {
			t.Fatal("过境前应是巡航姿态")
		}
	}
	for _, phase := range []string{"cruise_before", "slew_to_imaging", "settle", "slew_to_cruise", "cruise_after"} {
		if phases[phase] == 0 {
			t.Fatalf("缺少阶段 %s", phase)
		}
	}
	if settle < 2 {
		t.Fatalf("稳住样本太少：%d", settle)
	}
	if math.Abs(doc.Summary.GenerationChangeW) < 0.2 {
		t.Fatalf("本体机动没有带来可读的发电变化：%g W", doc.Summary.GenerationChangeW)
	}
	if math.Abs(doc.Summary.PowerMarginChangeW-doc.Summary.GenerationChangeW) > 1e-9 {
		t.Fatal("摘要里的裕度变化和发电变化不一致")
	}
	if len(doc.Beats) != 5 || doc.Beats[0].ID != "wide" || doc.Beats[3].ID != "magnify" || doc.Beats[4].ID != "pullback" {
		t.Fatalf("五拍不完整：%+v", doc.Beats)
	}
	if doc.Beats[3].OrbitT0S != doc.Beats[3].OrbitT1S || len(doc.Magnify.CameraM) < 2 {
		t.Fatal("放大拍应停在稳住样本上，并给出沿视线的相机点")
	}
	if doc.SchematicMap.Marking != "simulated" || len(doc.SchematicMap.Lines) == 0 {
		t.Fatal("示意格网缺失或没有标成 simulated")
	}
	if doc.Display.AxisMap != imaging.DisplayAxisMap {
		t.Fatal("显示轴置换变了")
	}
}

func TestImagingAccessRejectsOversizedSlew(t *testing.T) {
	s, hash := loadSchemeB(t)
	access := loadAccess(t)
	access.SlewDurationS = 10000
	if _, err := PublishImagingAccess(s, hash, access); err == nil {
		t.Fatal("放不进可成像范围的机动应拒绝，并且不发表序列")
	}
}

func TestSmallTargetDoesNotSlewTheBody(t *testing.T) {
	s, hash := loadSchemeB(t)
	access := loadAccess(t)
	access.TargetCrossTrackRad = 0.001
	access.FieldOfRegardRad = 0.2
	access.GimbalLimitAlongRad = 0.5
	access.GimbalLimitCrossRad = 0.5
	access.SlewDurationS = 3
	access.SettleDurationS = 2
	body, err := PublishImagingAccess(s, hash, access)
	if err != nil {
		t.Fatal(err)
	}
	doc := mustDecode(t, body)
	if math.Abs(doc.Summary.BodySlewRad) > 1e-4 {
		t.Fatalf("限度内的目标不应转动本体：%+v", doc.Summary)
	}
	for _, sample := range doc.Samples {
		if sample.Phase == "settle" && sample.GimbalSaturated {
			t.Fatal("限度内的万向架不应饱和")
		}
	}
	if math.Abs(doc.Summary.GenerationChangeW) > 1e-6 {
		t.Fatalf("万向架不应改变发电：%g", doc.Summary.GenerationChangeW)
	}
}

func publishDemo(t *testing.T) imaging.Document {
	t.Helper()
	s, hash := loadSchemeB(t)
	body, err := PublishImagingAccess(s, hash, loadAccess(t))
	if err != nil {
		t.Fatal(err)
	}
	return mustDecode(t, body)
}

func loadSchemeB(t *testing.T) (core.Scheme, string) {
	t.Helper()
	s, hash, err := schemejson.Load("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	return s, hash
}

func loadAccess(t *testing.T) accessjson.File {
	t.Helper()
	access, err := accessjson.Load("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}
	return access
}

func mustDecode(t *testing.T, body []byte) imaging.Document {
	t.Helper()
	var doc imaging.Document
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func angle(a, b [3]float64) float64 {
	dot := a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
	na := math.Hypot(a[0], math.Hypot(a[1], a[2]))
	nb := math.Hypot(b[0], math.Hypot(b[1], b[2]))
	if na == 0 || nb == 0 {
		return math.Pi
	}
	c := dot / (na * nb)
	if c > 1 {
		c = 1
	}
	if c < -1 {
		c = -1
	}
	return math.Acos(c)
}

func sub(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}
