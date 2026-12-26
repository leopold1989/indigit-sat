package application

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestSchemeSummaryConductanceNetworkAndLaunchFields(t *testing.T) {
	if got := schemeSummaryConductanceNetwork(nil); got != reportMissing {
		t.Fatalf("空网络 = %s", got)
	}
	if got := schemeSummaryConductanceNetwork(&core.ConductanceNetwork{}); got != reportMissing {
		t.Fatalf("无耦合网络 = %s", got)
	}
	got := schemeSummaryConductanceNetwork(&core.ConductanceNetwork{
		Couplings: []core.ConductanceCoupling{
			{From: "array", To: "body", ConductanceWPerK: 0.04},
			{From: "body", To: "radiator", ConductanceWPerK: 1},
		},
	})
	if got != "array-body:0.04 W/K; body-radiator:1 W/K" {
		t.Fatalf("网络摘要 = %s", got)
	}

	network, err := BuildSchemeSummaryFromFile("../../configs/schemes/scheme-conductance-network.json")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, group := range network.Groups {
		for _, field := range group.Fields {
			if field.Path == "assumptions.conductance_network" {
				found = true
				if field.Value == reportMissing || !strings.Contains(field.Value, "W/K") {
					t.Fatalf("导热网络摘要 = %s", field.Value)
				}
			}
		}
	}
	if !found {
		t.Fatal("方案卡缺少 conductance_network")
	}
	if network.Honesty.OutputMarking != "simulated" || network.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", network.Honesty)
	}

	launch, err := BuildSchemeSummaryFromFile("../../configs/schemes/scheme-launch-match.json")
	if err != nil {
		t.Fatal(err)
	}
	wantPaths := []string{
		"launch.mass_kg",
		"launch.envelope_m.x",
		"launch.envelope_m.y",
		"launch.envelope_m.z",
		"launch.injection.altitude_m",
		"launch.injection.nodal_local_time_h.value",
	}
	have := map[string]string{}
	for _, group := range launch.Groups {
		for _, field := range group.Fields {
			have[field.Path] = field.Value
		}
	}
	for _, path := range wantPaths {
		if have[path] == "" || have[path] == reportMissing {
			t.Fatalf("发射约束字段 %s = %q", path, have[path])
		}
	}
	if have["launch.mass_kg"] != "8" {
		t.Fatalf("发射质量 = %s", have["launch.mass_kg"])
	}

	plain, err := BuildSchemeSummaryFromFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	missingLaunch := false
	for _, group := range plain.Groups {
		for _, field := range group.Fields {
			if field.Path == "launch" && field.Value == reportMissing {
				missingLaunch = true
			}
		}
	}
	if !missingLaunch {
		t.Fatal("方案 A 未发表 launch 时应写成 missing")
	}
	if plain.FrozenIdentity != validateSchemeAIdentity {
		t.Fatalf("方案 A 冻结身份 = %s", plain.FrozenIdentity)
	}
}
