package application

import (
	"encoding/csv"
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestRunSweepAllAuthorizedParams(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	cases := []struct {
		name   string
		scheme core.Scheme
		hash   string
		param  string
		from   float64
		to     float64
		step   float64
		points int
	}{
		{name: "altitude", scheme: schemeA, hash: hashA, param: SweepParamAltitudeM, from: 500000, to: 550000, step: 50000, points: 2},
		{name: "ltan", scheme: schemeA, hash: hashA, param: SweepParamLTANHours, from: 6, to: 7.5, step: 1.5, points: 2},
		{name: "battery", scheme: schemeB, hash: hashB, param: SweepParamBatteryCapacityJ, from: 54000, to: 108000, step: 54000, points: 2},
		{name: "array efficiency", scheme: schemeA, hash: hashA, param: SweepParamArrayCellEfficiency, from: 0.3, to: 0.4, step: 0.1, points: 2},
		{name: "sunlit load", scheme: schemeB, hash: hashB, param: SweepParamSunlitLoadW, from: 30, to: 60, step: 30, points: 2},
		{name: "eclipse load", scheme: schemeB, hash: hashB, param: SweepParamEclipseLoadW, from: 30, to: 60, step: 30, points: 2},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			before := cloneScheme(item.scheme)
			report, err := RunSweep(SweepParams{
				Scheme:       item.scheme,
				SourceSHA256: item.hash,
				Param:        item.param,
				From:         item.from,
				To:           item.to,
				Step:         item.step,
			})
			if err != nil {
				t.Fatal(err)
			}
			if report.Param != item.param || report.PointCount != item.points {
				t.Fatalf("报告参数或点数 = %s %d", report.Param, report.PointCount)
			}
			if item.scheme.Orbit.AltitudeM.Value != before.Orbit.AltitudeM.Value ||
				item.scheme.Orbit.NodalLocalTimeH.Value != before.Orbit.NodalLocalTimeH.Value ||
				item.scheme.Assumptions.Battery.EnergyCapacityJ.Value != before.Assumptions.Battery.EnergyCapacityJ.Value ||
				item.scheme.Assumptions.SunlitLoadW.Value != before.Assumptions.SunlitLoadW.Value ||
				item.scheme.Assumptions.EclipseLoadW.Value != before.Assumptions.EclipseLoadW.Value {
				t.Fatal("扫频改写了输入方案标量")
			}
			if len(item.scheme.SolarArrays) != len(before.SolarArrays) {
				t.Fatal("扫频改写了帆板数量")
			}
			for i := range item.scheme.SolarArrays {
				if item.scheme.SolarArrays[i].CellEfficiency != before.SolarArrays[i].CellEfficiency {
					t.Fatalf("扫频改写了 solar_arrays[%d].cell_efficiency", i)
				}
			}
			base, err := Run(item.scheme, item.hash)
			if err != nil {
				t.Fatal(err)
			}
			assertSweepMatchesRun(t, report.Points[0], base)

			derived := cloneScheme(item.scheme)
			if err := applySweepValue(&derived, item.param, item.to); err != nil {
				t.Fatal(err)
			}
			derivedHash, err := CanonicalSource(derived)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Run(derived, derivedHash)
			if err != nil {
				t.Fatal(err)
			}
			assertSweepMatchesRun(t, report.Points[len(report.Points)-1], got)
			if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
				t.Fatalf("诚实标记 = %#v", report.Honesty)
			}
			if report.Honesty.SatReq007 != "not_satisfied" || report.Honesty.StageF != "not_met" {
				t.Fatalf("阶段边界 = %#v", report.Honesty)
			}
		})
	}
}

func TestRunSweepDoesNotMutateNestedSolarArrays(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	if len(scheme.SolarArrays) < 2 {
		t.Fatal("方案 A 应有两翼")
	}
	orig0 := scheme.SolarArrays[0]
	orig1 := scheme.SolarArrays[1]
	report, err := RunSweep(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamArrayCellEfficiency,
		From:         0.3,
		To:           0.4,
		Step:         0.1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if scheme.SolarArrays[0] != orig0 || scheme.SolarArrays[1] != orig1 {
		t.Fatal("扫频改写了源方案的帆板切片")
	}
	if report.Points[0].ArrayGenerationW != "43.728951" {
		t.Fatalf("基线发电 = %s", report.Points[0].ArrayGenerationW)
	}
	if report.Points[1].ArrayGenerationW == report.Points[0].ArrayGenerationW {
		t.Fatal("共同电池效率扫到 0.4 后发电应变化")
	}
	if scheme.SolarArrays[0].CellEfficiency != 0.3 || scheme.SolarArrays[1].CellEfficiency != 0.3 {
		t.Fatal("源方案两翼效率应保持 0.3")
	}
}

func TestRunSweepRejectsOutOfRangePowerParams(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	cases := []struct {
		name   string
		params SweepParams
		want   string
	}{
		{
			name:   "negative battery",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamBatteryCapacityJ, From: -1, To: 0, Step: 1},
			want:   "不能为负",
		},
		{
			name:   "efficiency above 1",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamArrayCellEfficiency, From: 0.3, To: 1.1, Step: 0.8},
			want:   "[0, 1]",
		},
		{
			name:   "negative sunlit load",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamSunlitLoadW, From: -1, To: 0, Step: 1},
			want:   "不能为负",
		},
		{
			name:   "negative eclipse load",
			params: SweepParams{Scheme: scheme, SourceSHA256: hash, Param: SweepParamEclipseLoadW, From: -5, To: 0, Step: 5},
			want:   "不能为负",
		},
	}
	for _, item := range cases {
		_, err := RunSweep(item.params)
		if err == nil {
			t.Fatalf("%s 应拒绝", item.name)
		}
		if !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s 错误 = %v，期望含 %q", item.name, err, item.want)
		}
	}
}

func TestFormatSweepReportCSVParsesBack(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-b.json")
	report, err := RunSweep(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamLTANHours,
		From:         10.5,
		To:           10.5,
		Step:         1,
	})
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatSweepReport(report, ReportFormatCSV)
	if err != nil {
		t.Fatal(err)
	}
	again, err := FormatSweepReportCSV(report)
	if err != nil {
		t.Fatal(err)
	}
	if text != again {
		t.Fatal("CSV 两次输出不一致")
	}
	records, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("CSV 行数 = %d", len(records))
	}
	wantHeader := []string{
		"param_name",
		"param_value",
		"frozen_identity",
		"illumination_sunlit_fraction",
		"eclipse_duration_s",
		"array_generation_w",
		"bus_load_w",
		"power_margin_w",
		"eclipse_verdict",
		"body_temperature_envelope_low_k",
		"body_temperature_envelope_high_k",
		"array_temperature_envelope_low_k",
		"array_temperature_envelope_high_k",
		"output_marking",
		"scientific_status",
		"sat_req_007",
		"stage_f",
	}
	if strings.Join(records[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("CSV 表头 = %v", records[0])
	}
	row := records[1]
	if row[0] != "ltan_hours" || row[1] != "10.500000" {
		t.Fatalf("CSV 参数列 = %s %s", row[0], row[1])
	}
	if row[2] != report.Points[0].FrozenIdentity {
		t.Fatalf("CSV 冻结身份 = %s", row[2])
	}
	if row[3] != report.Points[0].IlluminationSunlitFraction || row[6] != report.Points[0].BusLoadW {
		t.Fatalf("CSV 核心量 = %v", row)
	}
	if row[11] != "missing" {
		t.Fatalf("方案 B 帆板低值应保持 missing，得到 %s", row[11])
	}
	if row[13] != "simulated" || row[14] != "unverified" || row[15] != "not_satisfied" || row[16] != "not_met" {
		t.Fatalf("CSV 诚实列 = %v", row[13:])
	}
}

func TestRunSweepWithPortsParityForNewParams(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	params := SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        SweepParamArrayCellEfficiency,
		From:         0.3,
		To:           0.4,
		Step:         0.1,
	}
	want, err := RunSweep(params)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunSweepWithPorts(params, ports)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatSweepReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatSweepReportJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("RunSweepWithPorts 与 RunSweep 的输出不一致")
	}
	wantCSV, err := FormatSweepReportCSV(want)
	if err != nil {
		t.Fatal(err)
	}
	gotCSV, err := FormatSweepReportCSV(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantCSV != gotCSV {
		t.Fatal("RunSweepWithPorts 的 CSV 与 RunSweep 不一致")
	}
}

func TestSweepWorkbenchFixtureMatchesRun(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	cases := []struct {
		file   string
		param  string
		from   float64
		to     float64
		step   float64
		points int
	}{
		{
			file:   "../../workbench/public/fixtures/sweep-altitude.json",
			param:  SweepParamAltitudeM,
			from:   450000,
			to:     650000,
			step:   25000,
			points: 9,
		},
		{
			file:   "../../workbench/public/fixtures/sweep-ltan.json",
			param:  SweepParamLTANHours,
			from:   6,
			to:     12,
			step:   1,
			points: 7,
		},
	}
	for _, item := range cases {
		report, err := RunSweep(SweepParams{
			Scheme:       scheme,
			SourceSHA256: hash,
			Param:        item.param,
			From:         item.from,
			To:           item.to,
			Step:         item.step,
		})
		if err != nil {
			t.Fatal(err)
		}
		js, err := FormatSweepReportJSON(report)
		if err != nil {
			t.Fatal(err)
		}
		published, err := os.ReadFile(item.file)
		if err != nil {
			t.Fatal(err)
		}
		if string(published) != js {
			t.Fatalf("%s 与 RunSweep 的 JSON 不一致", item.file)
		}
		if report.Param != item.param || report.PointCount != item.points || len(report.Points) != item.points {
			t.Fatalf("%s 参数或点数 = %s %d", item.file, report.Param, report.PointCount)
		}
		if report.BaselineFrozenIdentity != "sha256:"+schemeAIdentity {
			t.Fatalf("%s 方案 A 冻结身份 = %s", item.file, report.BaselineFrozenIdentity)
		}
		if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
			t.Fatalf("%s 诚实标记 = %#v", item.file, report.Honesty)
		}
		if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
			t.Fatalf("%s 阶段边界 = %#v", item.file, report.Honesty)
		}
	}
}
