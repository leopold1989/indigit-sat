package application

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func loadPublishedSweepReport(t *testing.T) SweepReport {
	t.Helper()
	raw, err := os.ReadFile("../../workbench/public/fixtures/sweep-altitude.json")
	if err != nil {
		t.Fatal(err)
	}
	report, err := ParseSweepReportJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if report.OutputMarking != "simulated" || report.ScientificStatus != "unverified" {
		t.Fatalf("扫频标记 = %s %s", report.OutputMarking, report.ScientificStatus)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("扫频阶段边界 = %#v", report.Honesty)
	}
	return report
}

func TestValidateSweepReportJSONRejectsHonestyAndIdentityDrift(t *testing.T) {
	base := loadPublishedSweepReport(t)
	cases := []struct {
		name string
		edit func(*SweepReport)
		want string
	}{
		{"headline", func(r *SweepReport) { r.Headline = "other" }, "headline"},
		{"model", func(r *SweepReport) { r.ModelID = " " }, "model_id"},
		{"status", func(r *SweepReport) { r.ScientificStatus = "verified" }, "scientific_status"},
		{"marking", func(r *SweepReport) { r.OutputMarking = "measured" }, "output_marking"},
		{"node", func(r *SweepReport) { r.NodeKind = "ltdn" }, "node_kind"},
		{"baseline name", func(r *SweepReport) { r.BaselineName = "" }, "baseline_name"},
		{"baseline id", func(r *SweepReport) { r.BaselineID = "" }, "baseline_id"},
		{"identity", func(r *SweepReport) { r.BaselineFrozenIdentity = "abc" }, "baseline_frozen_identity"},
		{"source", func(r *SweepReport) { r.BaselineSourceSHA256 = "sha256:zz" }, "baseline_source_sha256"},
		{"param", func(r *SweepReport) { r.Param = "mass_kg" }, "param"},
		{"from", func(r *SweepReport) { r.From = "" }, "from"},
		{"to", func(r *SweepReport) { r.To = "nope" }, "to"},
		{"step missing word", func(r *SweepReport) { r.Step = "missing" }, ""},
		{"empty points", func(r *SweepReport) { r.Points = nil; r.PointCount = 0 }, "points"},
		{"count mismatch", func(r *SweepReport) { r.PointCount = 1 }, "point_count"},
		{"notes", func(r *SweepReport) { r.Notes = nil }, "notes"},
		{"honesty marking", func(r *SweepReport) { r.Honesty.OutputMarking = "measured" }, "honesty.output_marking"},
		{"honesty status", func(r *SweepReport) { r.Honesty.ScientificStatus = "verified" }, "honesty.scientific_status"},
		{"honesty req", func(r *SweepReport) { r.Honesty.SatReq007 = "satisfied" }, "sat_req_007"},
		{"honesty stage", func(r *SweepReport) { r.Honesty.StageF = "met" }, "stage_f"},
		{"honesty note", func(r *SweepReport) { r.Honesty.Note = " " }, "honesty.note"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			report := cloneSweepReport(base)
			item.edit(&report)
			err := validateSweepReportJSON(report)
			if item.want == "" {
				if err != nil {
					t.Fatalf("missing 格子应接受: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("应拒绝")
			}
			if !strings.Contains(err.Error(), item.want) {
				t.Fatalf("error = %v, want %q", err, item.want)
			}
		})
	}
}

func TestValidateSweepPointJSONRejectsIndexCellsAndVerdict(t *testing.T) {
	base := loadPublishedSweepReport(t)
	point := base.Points[0]
	if err := validateSweepPointJSON(0, point); err != nil {
		t.Fatal(err)
	}
	badIndex := point
	badIndex.Index = 3
	if err := validateSweepPointJSON(0, badIndex); err == nil || !strings.Contains(err.Error(), "index") {
		t.Fatalf("错位 index 应拒绝: %v", err)
	}
	badHash := point
	badHash.FrozenIdentity = "nope"
	if err := validateSweepPointJSON(0, badHash); err == nil {
		t.Fatal("坏冻结身份应拒绝")
	}
	emptyCell := point
	emptyCell.PowerMarginW = ""
	if err := validateSweepPointJSON(0, emptyCell); err == nil {
		t.Fatal("空功率裕度应拒绝")
	}
	badNumber := point
	badNumber.BusLoadW = "inf"
	if err := validateSweepPointJSON(0, badNumber); err == nil {
		t.Fatal("非数值母线负载应拒绝")
	}
	emptyVerdict := point
	emptyVerdict.EclipseEnergyVerdict = ""
	if err := validateSweepPointJSON(0, emptyVerdict); err == nil {
		t.Fatal("空地影结论应拒绝")
	}
	badVerdict := point
	badVerdict.EclipseEnergyVerdict = "ok"
	if err := validateSweepPointJSON(0, badVerdict); err == nil || !strings.Contains(err.Error(), "carries") {
		t.Fatalf("非法地影结论应拒绝: %v", err)
	}
	missingOK := point
	missingOK.EclipseEnergyVerdict = reportMissing
	missingOK.ArrayTemperatureEnvelopeLowK = reportMissing
	if err := validateSweepPointJSON(0, missingOK); err != nil {
		t.Fatalf("missing 格子应接受: %v", err)
	}

	if _, err := ParseSweepReportJSON([]byte("{")); err == nil {
		t.Fatal("坏 JSON 应拒绝")
	}
	raw, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseSweepReportJSON(append(raw, []byte("\n{}")...)); err == nil || !strings.Contains(err.Error(), "多余内容") {
		t.Fatalf("多余内容应拒绝: %v", err)
	}
}

func cloneSweepReport(report SweepReport) SweepReport {
	out := report
	out.Points = append([]SweepPoint(nil), report.Points...)
	out.Notes = append([]string(nil), report.Notes...)
	return out
}
