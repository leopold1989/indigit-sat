package application

import (
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

func TestISLPublishesNoonSampleWithoutLedger(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	identity, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("星间视线改变了方案 A 的冻结身份: %s", identity)
	}
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	identityB, _, err := core.Identity(schemeB)
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatISL([]ISLInput{
		{Scheme: base, SourceSHA256: baseHash},
		{Scheme: schemeB, SourceSHA256: hashB},
	})
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if again != identity {
		t.Fatalf("发表星间视线改写了方案 A: %s", again)
	}
	noonA, err := environment.OrbitNoon(illuminationInputs(base))
	if err != nil {
		t.Fatal(err)
	}
	noonB, err := environment.OrbitNoon(illuminationInputs(schemeB))
	if err != nil {
		t.Fatal(err)
	}
	blocked, err := environment.EarthBlocksSegment(noonA.PositionM, noonB.PositionM, base.Assumptions.EarthRadiusM.Value)
	if err != nil {
		t.Fatal(err)
	}
	if !blocked {
		t.Fatal("方案 A 与方案 B 的轨道正午线段应被球地球挡住")
	}
	for _, want := range []string{
		"role: geometric_isl",
		"scientific_status: unverified",
		"output_marking: simulated",
		"place_name: missing",
		"epoch: missing",
		"sample: orbit_noon",
		"psi_rad: 0.000000",
		"psi_source: assumed",
		"spacecraft_count: 2",
		"link_count: 1",
		"earth_radius_m: 6378137.000000",
		"earth_radius_source: assumed",
		"solar_declination_rad: 0.000000",
		"catalog: not_ingested",
		"next_pass: not_predicted",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
		"orbit_inputs: not_rewritten",
		"scheme_id: scheme-a",
		"frozen_identity: sha256:" + identity,
		"source_sha256: sha256:" + baseHash,
		"altitude_m: 500000.000000",
		"ltan_h: 6.000000",
		"node_kind: ltan",
		"altitude_source: assumed",
		"semi_major_axis_m: 6878137.000000",
		"inclination_rad: " + cell(true, noonA.InclinationRad),
		"scheme_id: scheme-b",
		"frozen_identity: sha256:" + identityB,
		"altitude_m: 600000.000000",
		"ltan_h: 10.500000",
		"semi_major_axis_m: 6978137.000000",
		"inclination_rad: " + cell(true, noonB.InclinationRad),
		"from_scheme_id: scheme-a",
		"to_scheme_id: scheme-b",
		"range_m: " + cell(true, noonB.PositionM.Sub(noonA.PositionM).Len()),
		"range_marking: simulated",
		"earth_occulted: true",
		"geometric_los: occulted",
		"geometric_los_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("星间视线原文缺少 %q\n%s", want, text)
		}
	}
	if cell(true, noonA.InclinationRad) != "1.699982" || cell(true, noonB.InclinationRad) != "1.706716" {
		t.Fatalf("倾角打印值 = %s %s", cell(true, noonA.InclinationRad), cell(true, noonB.InclinationRad))
	}
	if cell(true, noonB.PositionM.Sub(noonA.PositionM).Len()) != "8903637.954640" {
		t.Fatalf("距离打印值 = %s", cell(true, noonB.PositionM.Sub(noonA.PositionM).Len()))
	}
	if strings.Contains(text, "power_margin") || strings.Contains(text, "period_s") || strings.Contains(text, "tle") {
		t.Fatal("星间视线写进了功率、轨道周期或星历目录")
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/isl.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != text {
		t.Fatal("isl.txt 与命令行原文不一致")
	}
}

func TestISLRejectsUnsharedEarthPhaseOrCount(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	if _, err := FormatISL([]ISLInput{{Scheme: base, SourceSHA256: baseHash}}); err == nil {
		t.Fatal("一份方案应拒绝")
	}
	radius := schemeB
	radius.ID = "scheme-radius"
	radius.Assumptions.EarthRadiusM.Value = 6371000
	if _, err := FormatISL([]ISLInput{
		{Scheme: base, SourceSHA256: baseHash},
		{Scheme: radius, SourceSHA256: hashB},
	}); err == nil {
		t.Fatal("地球半径不同应拒绝")
	}
	declination := schemeB
	declination.ID = "scheme-declination"
	declination.Assumptions.SolarDeclinationRad.Value = 0.1
	if _, err := FormatISL([]ISLInput{
		{Scheme: base, SourceSHA256: baseHash},
		{Scheme: declination, SourceSHA256: hashB},
	}); err == nil {
		t.Fatal("太阳赤纬不同应拒绝")
	}
	same := base
	same.ID = "scheme-a-copy"
	if _, err := FormatISL([]ISLInput{
		{Scheme: base, SourceSHA256: baseHash},
		{Scheme: same, SourceSHA256: baseHash},
	}); err == nil {
		t.Fatal("轨道正午重合应拒绝")
	}
	duplicate := base
	if _, err := FormatISL([]ISLInput{
		{Scheme: base, SourceSHA256: baseHash},
		{Scheme: duplicate, SourceSHA256: baseHash},
	}); err == nil {
		t.Fatal("重复方案应拒绝")
	}
	third := base
	third.ID = "scheme-c"
	third.Orbit.AltitudeM.Value = 550000
	third.Orbit.NodalLocalTimeH.Value = 9
	thirdHash, err := CanonicalSource(third)
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatISL([]ISLInput{
		{Scheme: base, SourceSHA256: baseHash},
		{Scheme: schemeB, SourceSHA256: hashB},
		{Scheme: third, SourceSHA256: thirdHash},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "spacecraft_count: 3") || !strings.Contains(text, "link_count: 3") || !strings.Contains(text, "scheme_id: scheme-c") {
		t.Fatalf("三份方案没有写成三对视线\n%s", text)
	}
	fourth := base
	fourth.ID = "scheme-d"
	fourth.Orbit.AltitudeM.Value = 450000
	fourthHash, err := CanonicalSource(fourth)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FormatISL([]ISLInput{
		{Scheme: base, SourceSHA256: baseHash},
		{Scheme: schemeB, SourceSHA256: hashB},
		{Scheme: third, SourceSHA256: thirdHash},
		{Scheme: fourth, SourceSHA256: fourthHash},
	}); err == nil {
		t.Fatal("四份方案应拒绝")
	}
}
