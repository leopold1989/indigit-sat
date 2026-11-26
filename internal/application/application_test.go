package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestFrozenConfigReplays(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	first, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	if first.FrozenIdentity != second.FrozenIdentity || FormatRun(first) != FormatRun(second) {
		t.Fatal("同一冻结配置的两次运行应该相同")
	}
	if first.ScientificStatus != "unverified" || first.OutputMarking != "simulated" || first.NodeKind != "ltan" {
		t.Fatalf("状态 = %s %s %s", first.ScientificStatus, first.OutputMarking, first.NodeKind)
	}
	for _, row := range first.Values {
		switch row.Name {
		case "illumination_sunlit_fraction", "eclipse_duration_s", "power_margin_w", "temperature_envelope_low_k", "temperature_envelope_high_k":
			if row.Marking != "simulated" {
				t.Fatalf("%s 标记 = %s", row.Name, row.Marking)
			}
		case "nodal_local_time_h":
			if row.Marking != "ltan" {
				t.Fatalf("节点地方时标记 = %s", row.Marking)
			}
		}
	}
}

func TestMarginIsGenerationMinusLoad(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	result, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	got := mustRow(t, result.Values, "power_margin_w")
	gen := mustRow(t, result.Auxiliary, "generated_power_w")
	if math.Abs(got-(gen-s.Assumptions.BusLoadW.Value)) > 1e-9 {
		t.Fatalf("裕度 %g，发电 %g，负载 %g", got, gen, s.Assumptions.BusLoadW.Value)
	}
}

func TestTwoSchemeDifferenceIsNotSingleFactor(t *testing.T) {
	a, aHash := load(t, "../../configs/schemes/scheme-a.json")
	b, bHash := load(t, "../../configs/schemes/scheme-b.json")
	ar, err := Run(a, aHash)
	if err != nil {
		t.Fatal(err)
	}
	br, err := Run(b, bHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := Compare(a, ar, b, br)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassScheme {
		t.Fatalf("分类 = %s，变化 = %v", cmp.Class, cmp.Changed)
	}
	text := FormatCompare(cmp)
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"node_kind: ltan",
		"beta_mapping: ltan",
		"difference_class: scheme",
		"illumination_sunlit_fraction\t1\tsimulated\t",
		"nodal_local_time_h\th\tltan\t",
		"高度与升交点地方时 LTAN 同时变化",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatalf("节点地方时不应再标为 pending\n%s", text)
	}
	alt := mustCompare(t, cmp.Rows, "orbit_altitude_m")
	if !alt.DiffPresent || alt.Diff != 100000 {
		t.Fatalf("高度差 = %g present %v", alt.Diff, alt.DiffPresent)
	}
}

func TestSingleAltitudeChange(t *testing.T) {
	a, hash := load(t, "../../configs/schemes/scheme-a.json")
	b := a
	b.ID = "scheme-a-altitude"
	b.Name = "只改高度"
	b.Orbit.AltitudeM.Value = 600000
	bHash := core.HashBytes([]byte("scheme-a-altitude"))
	ar, err := Run(a, hash)
	if err != nil {
		t.Fatal(err)
	}
	br, err := Run(b, bHash)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := Compare(a, ar, b, br)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.Class != ClassSingleFactor || cmp.SingleFactor != "orbit.altitude_m.value" {
		t.Fatalf("分类 = %s %s，变化 = %v", cmp.Class, cmp.SingleFactor, cmp.Changed)
	}
}

func TestUnrealSunSyncDoesNotPublish(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	s.Orbit.AltitudeM.Value = 20000000
	if _, err := Run(s, hash); err == nil {
		t.Fatal("没有实数倾角时不应返回结果")
	}
}

func load(t *testing.T, path string) (core.Scheme, string) {
	t.Helper()
	s, hash, err := schemejson.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return s, hash
}

func mustRow(t *testing.T, rows []Marked, name string) float64 {
	t.Helper()
	for _, row := range rows {
		if row.Name == name && row.Present {
			return row.Value
		}
	}
	t.Fatalf("缺少 %s", name)
	return 0
}

func mustCompare(t *testing.T, rows []Row, name string) Row {
	t.Helper()
	for _, row := range rows {
		if row.Name == name {
			return row
		}
	}
	t.Fatalf("缺少 %s", name)
	return Row{}
}
