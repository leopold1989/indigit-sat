package application

import (
	"os"
	"strings"
	"testing"
)

func TestEclipseReferenceKeepsPublishedDuration(t *testing.T) {
	fixture := readReference(t)
	for _, item := range []struct {
		path       string
		identity   string
		published  string
		reference  string
		difference string
		events     string
		check      string
	}{
		{
			path:       "../../configs/schemes/scheme-a.json",
			identity:   "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
			published:  "0.000000",
			reference:  "0.000000",
			difference: "0.000000",
			events:     "0",
			check:      "0.000000",
		},
		{
			path:       "../../configs/schemes/scheme-b.json",
			published:  "2062.580341",
			reference:  "2053.227009",
			difference: "-9.353332",
			events:     "2",
			check:      "2062.580341",
		},
	} {
		s, hash := load(t, item.path)
		result, err := Run(s, hash)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := markedByName(result.Values, "eclipse_duration_s")
		if !ok || formatSeconds(got) != item.published {
			t.Fatalf("%s 已发表地影时长 = %s", item.path, formatSeconds(got))
		}
		if item.identity != "" && result.FrozenIdentity != item.identity {
			t.Fatalf("冻结身份 = %s", result.FrozenIdentity)
		}
		text, err := FormatEclipseReference(s, hash, fixture)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			"role: reference_only",
			"authority: published_cylindrical_umbra",
			"replaces_published_output: false",
			"scientific_status: unverified",
			"output_marking: simulated",
			"reference_shadow: conical_umbra",
			"published_model: cylindrical_umbra",
			"published_eclipse_duration_s: " + item.published,
			"reference_eclipse_duration_s: " + item.reference,
			"difference_reference_minus_published_s: " + item.difference,
			"reference_events: " + item.events,
			"setup_check_cylindrical_detector_s: " + item.check,
			"setup_check_role: not_published",
			"unchanged_quantities: none",
			"illumination_sunlit_fraction: not_rewritten",
			"orbit_altitude_m: not_rewritten",
			"bus_load_w: not_rewritten",
			"energy_ledger: not_rewritten",
			"temperature: not_in_this_report",
			"reference_fixture_sha256: sha256:" + EclipseReferenceSHA256,
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("%s 缺少 %q\n%s", item.path, want, text)
			}
		}
		if strings.Count(text, "unchanged_quantities:") != 1 {
			t.Fatalf("unchanged_quantities 出现了不止一次\n%s", text)
		}
		if strings.Contains(text, "unchanged_quantities: illumination_sunlit_fraction") || strings.Contains(text, "unchanged_quantities: eclipse_duration_s") {
			t.Fatalf("把地影或日照写成了不变\n%s", text)
		}
	}
}

func TestEclipseReferenceFollowsOrbitNotPower(t *testing.T) {
	s, hash := load(t, "../../configs/schemes/scheme-sunlit-load.json")
	base, _ := load(t, "../../configs/schemes/scheme-b.json")
	baseResult, err := Run(base, hash)
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatEclipseReference(s, hash, readReference(t))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "case_id: scheme-b") || !strings.Contains(text, "published_eclipse_duration_s: 2062.580341") {
		t.Fatalf("同一轨道、不同负载没有沿用方案 B 的参考\n%s", text)
	}
	if strings.Contains(text, "frozen_identity: sha256:"+baseResult.FrozenIdentity) {
		t.Fatal("负载不同的方案不应沿用方案 B 的冻结身份")
	}
}

func TestEclipseReferenceRejectsOtherOrbitAndBadBytes(t *testing.T) {
	fixture := readReference(t)
	s, hash := load(t, "../../configs/schemes/scheme-solar-declination.json")
	if _, err := FormatEclipseReference(s, hash, fixture); err == nil {
		t.Fatal("赤纬不在记录里时不应给出参考时长")
	}
	bad := append([]byte(nil), fixture...)
	bad[len(bad)-3] ^= 0x01
	if _, err := FormatEclipseReference(s, hash, bad); err == nil {
		t.Fatal("改过的夹具不应被接受")
	}
}

func readReference(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile("../../configs/reference/orekit-eclipse-umbra.json")
	if err != nil {
		t.Fatal(err)
	}
	sums, err := os.ReadFile("../../configs/reference/SHA256SUMS")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sums), EclipseReferenceSHA256+"  orekit-eclipse-umbra.json") {
		t.Fatalf("SHA256SUMS 与已记录散列不一致\n%s", sums)
	}
	return body
}
