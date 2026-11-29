package application

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/imaging"
)

func TestCoveragePublishesSameRegionWithoutRevisitOrLedger(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	identity, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("覆盖报告改变了方案 A 的冻结身份: %s", identity)
	}
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	accessA, err := accessjson.Load("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	accessB, err := accessjson.Load("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}
	if accessA.TargetOrbitAngleRad != accessB.TargetOrbitAngleRad || accessA.TargetCrossTrackRad != accessB.TargetCrossTrackRad {
		t.Fatal("两份访问不是同一个假定区域")
	}
	text, err := FormatCoverage([]CoverageInput{
		{Scheme: base, SourceSHA256: baseHash, Access: accessA},
		{Scheme: schemeB, SourceSHA256: hashB, Access: accessB},
	})
	if err != nil {
		t.Fatal(err)
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/imaging-access.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc imaging.Document
	if err := json.Unmarshal(published, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.SchemeID != "scheme-b" || doc.Lighting.Verdict != "target_eclipse" || !doc.Lighting.GeometryReachable {
		t.Fatalf("已发表访问不是方案 B 的地影过境: %+v", doc.Lighting)
	}
	for _, want := range []string{
		"role: regional_coverage",
		"scientific_status: unverified",
		"output_marking: simulated",
		"target_region: assumed",
		"place_name: missing",
		"epoch: missing",
		"target_orbit_angle_rad: " + cell(true, accessB.TargetOrbitAngleRad),
		"target_orbit_angle_source: assumed",
		"target_cross_track_rad: " + cell(true, accessB.TargetCrossTrackRad),
		"target_cross_track_source: assumed",
		"same_target: true",
		"published_access_count: 2",
		"coverage_count: 2",
		"revisit_interval_s: missing",
		"revisit_interval_source: missing",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
		"orbit_inputs: not_rewritten",
		"scheme_id: scheme-a",
		"access_id: imaging-access-a",
		"altitude_m: 500000.000000",
		"ltan_h: 6.000000",
		"node_kind: ltan",
		"altitude_source: assumed",
		"access_source: assumed",
		"scheme_id: scheme-b",
		"access_id: imaging-access-b",
		"altitude_m: 600000.000000",
		"ltan_h: 10.500000",
		"geometry_reachable: true",
		"lighting_verdict: " + doc.Lighting.Verdict,
		"lighting_label: " + doc.Lighting.Label,
		"lighting_poor: true",
		"sun_elevation_rad: " + cell(true, doc.Lighting.SunElevationRad),
		"sun_elevation_marking: simulated",
		"coverage: covered",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("覆盖报告缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "power_margin") || strings.Contains(text, "array_generation") || strings.Contains(text, "period_s") {
		t.Fatal("覆盖报告把功率或轨道周期写进了结论")
	}
	if strings.Contains(text, "revisit_interval_s: ") && !strings.Contains(text, "revisit_interval_s: missing\n") {
		t.Fatal("重访间隔不是已发表的缺失")
	}
	if coverageWord(false) != "not_covered" || coverageWord(true) != "covered" {
		t.Fatal("覆盖词没有跟着已发表的几何可达")
	}
	again, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if again != identity {
		t.Fatal("写出覆盖报告后方案 A 的冻结身份变了")
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/coverage.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != text {
		t.Fatal("显示夹具与命令行原文不一致")
	}

	if _, err := FormatCoverage([]CoverageInput{{Scheme: base, SourceSHA256: baseHash, Access: accessA}}); err == nil {
		t.Fatal("只有一份访问时应拒绝")
	}
	other := accessA
	other.TargetCrossTrackRad = 0.2
	if _, err := FormatCoverage([]CoverageInput{
		{Scheme: base, SourceSHA256: baseHash, Access: other},
		{Scheme: schemeB, SourceSHA256: hashB, Access: accessB},
	}); err == nil {
		t.Fatal("不同区域的访问应被拒绝")
	}
	if _, err := FormatCoverage([]CoverageInput{
		{Scheme: base, SourceSHA256: baseHash, Access: accessA},
		{Scheme: base, SourceSHA256: baseHash, Access: accessA},
	}); err == nil {
		t.Fatal("重复方案应被拒绝")
	}
}
