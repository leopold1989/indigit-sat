package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

func TestRequireFiniteInputBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		path  string
		value float64
		ok    bool
	}{
		{name: "finite", path: "from", value: 1, ok: true},
		{name: "nan", path: "from", value: math.NaN(), ok: false},
		{name: "inf", path: "step", value: math.Inf(1), ok: false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := requireFiniteInput(tc.path, tc.value)
			if tc.ok {
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				return
			}
			ie, ok := err.(*core.InputError)
			if !ok || ie.Path != tc.path || ie.Reason != "必须是有限数" {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestUnsupportedSweepParamListsAuthorizedNames(t *testing.T) {
	t.Parallel()
	err := unsupportedSweepParam("param")
	if err == nil {
		t.Fatal("expected error")
	}
	ie, ok := err.(*core.InputError)
	if !ok || ie.Path != "param" || !strings.Contains(ie.Reason, SweepParamAltitudeM) || !strings.Contains(ie.Reason, SweepParamEclipseLoadW) {
		t.Fatalf("error = %v", err)
	}
}

func TestAppendCSVHeaderAppendsPublishedColumns(t *testing.T) {
	t.Parallel()
	got := appendCSVHeader([]string{"param_name", "param_value"})
	want := []string{"param_name", "param_value"}
	want = append(want, sweepPublishedCSVColumns...)
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestFillSweepPublishedCSVAndMarkdownCells(t *testing.T) {
	t.Parallel()
	m := sweepPublishedMetrics{
		FrozenIdentity:                "sha256:abc",
		IlluminationSunlitFraction:    "0.600000",
		EclipseDurationS:              "0.000000",
		ArrayGenerationW:              "43.728951",
		BusLoadW:                      "30.000000",
		PowerMarginW:                  "13.728951",
		TempMinC:                      "-17.420750",
		TempMaxC:                      "-13.023399",
		BodyTemperatureEnvelopeLowK:   "255.729250",
		BodyTemperatureEnvelopeHighK:  "260.176601",
		ArrayTemperatureEnvelopeLowK:  "305.188877",
		ArrayTemperatureEnvelopeHighK: "305.188877",
		EclipseEnergyVerdict:          "pass",
	}
	honesty := ReportHonesty{
		OutputMarking:    "simulated",
		ScientificStatus: "unverified",
		SatReq007:        "not_satisfied",
		StageF:           "not_met",
	}
	row := make([]string, 20)
	fillSweepPublishedCSV(row, 2, m, honesty)
	if row[2] != m.FrozenIdentity || row[8] != m.EclipseEnergyVerdict || row[12] != m.ArrayTemperatureEnvelopeHighK {
		t.Fatalf("metric columns = %#v", row[2:13])
	}
	if row[13] != "simulated" || row[14] != "unverified" || row[15] != "not_satisfied" || row[16] != "not_met" {
		t.Fatalf("honesty columns = %#v", row[13:17])
	}

	var b strings.Builder
	b.WriteString("| idx | val")
	writeSweepMarkdownMetricCells(&b, m)
	line := b.String()
	for _, cell := range []string{m.IlluminationSunlitFraction, m.EclipseDurationS, m.ArrayGenerationW, m.PowerMarginW, m.TempMinC, m.TempMaxC, m.EclipseEnergyVerdict} {
		if !strings.Contains(line, " | "+cell) {
			t.Fatalf("markdown missing %q in %q", cell, line)
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(line), "|") {
		t.Fatalf("markdown line = %q", line)
	}
}

func TestBeginSweepBaselineRejectsAndRuns(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	badValidate := func() error { return &core.InputError{Path: "param", Reason: "bad"} }

	cases := []struct {
		name     string
		scheme   core.Scheme
		hash     string
		ports    Ports
		validate func() error
		wantSub  string
	}{
		{name: "short hash", scheme: scheme, hash: "abc", ports: ports, validate: badValidate, wantSub: "缺少源文件 SHA-256"},
		{name: "missing illumination", scheme: scheme, hash: hash, ports: Ports{Thermal: ports.Thermal, Ledger: ports.Ledger}, validate: badValidate, wantSub: kernelIlluminationMissing},
		{name: "validate fails", scheme: scheme, hash: hash, ports: ports, validate: badValidate, wantSub: "param: bad"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, err := beginSweepBaseline(tc.scheme, tc.hash, tc.ports, tc.validate)
			if err == nil || !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantSub)
			}
		})
	}

	broken := scheme
	broken.Schema = "not-a-schema"
	_, err = beginSweepBaseline(broken, hash, ports, func() error {
		return validateSweepParams(SweepParams{Scheme: broken, Param: SweepParamLTANHours, From: 6, To: 7, Step: 1})
	})
	if err == nil {
		t.Fatal("invalid scheme should fail validation")
	}

	result, err := beginSweepBaseline(scheme, hash, ports, func() error {
		return validateSweepParams(SweepParams{Scheme: scheme, Param: SweepParamLTANHours, From: 6, To: 7, Step: 1})
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.FrozenIdentity == "" || result.ModelID == "" {
		t.Fatalf("baseline result = %+v", result)
	}
}

const kernelIlluminationMissing = "发表路径缺少内核"

func TestRunDerivedSweepPointRejectsAndRuns(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	_, err = runDerivedSweepPoint(scheme, ports, func(*core.Scheme) error {
		return &core.InputError{Path: "orbit.altitude_m.value", Reason: "拒绝"}
	}, "采样点 altitude_m=550000.000000 未通过方案校验", "采样点 altitude_m=550000.000000 估算未完成")
	if err == nil || !strings.Contains(err.Error(), "拒绝") {
		t.Fatalf("apply error = %v", err)
	}

	invalid := cloneScheme(scheme)
	invalid.Orbit.AltitudeM.Value = -1
	_, err = runDerivedSweepPoint(scheme, ports, func(derived *core.Scheme) error {
		*derived = invalid
		return nil
	}, "采样点 bad 未通过方案校验", "采样点 bad 估算未完成")
	if err == nil || !strings.Contains(err.Error(), "未通过方案校验") {
		t.Fatalf("validate error = %v", err)
	}

	got, err := runDerivedSweepPoint(scheme, ports, func(derived *core.Scheme) error {
		return applySweepValue(derived, SweepParamAltitudeM, 550000)
	}, "采样点 altitude_m=550000.000000 未通过方案校验", "采样点 altitude_m=550000.000000 估算未完成")
	if err != nil {
		t.Fatal(err)
	}
	wantHash, err := CanonicalSource(func() core.Scheme {
		derived := cloneScheme(scheme)
		if err := applySweepValue(&derived, SweepParamAltitudeM, 550000); err != nil {
			t.Fatal(err)
		}
		return derived
	}())
	if err != nil {
		t.Fatal(err)
	}
	want, err := Run(func() core.Scheme {
		derived := cloneScheme(scheme)
		if err := applySweepValue(&derived, SweepParamAltitudeM, 550000); err != nil {
			t.Fatal(err)
		}
		return derived
	}(), wantHash)
	if err != nil {
		t.Fatal(err)
	}
	if got.FrozenIdentity != want.FrozenIdentity {
		t.Fatalf("derived run identity = %s want %s", got.FrozenIdentity, want.FrozenIdentity)
	}
	_ = hash
}

func TestExtractSweepPublishedMetricsMatchesRun(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	result, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	metrics, err := extractSweepPublishedMetrics(result)
	if err != nil {
		t.Fatal(err)
	}
	cells, err := extractSweepPublishedCells(result)
	if err != nil {
		t.Fatal(err)
	}
	if metrics.FrozenIdentity != cells.FrozenIdentity ||
		metrics.IlluminationSunlitFraction != cells.IlluminationSunlitFraction ||
		metrics.EclipseEnergyVerdict != cells.EclipseVerdict ||
		metrics.TempMinC != cells.TempMinC ||
		metrics.TempMaxC != cells.TempMaxC {
		t.Fatalf("metrics = %#v cells = %#v", metrics, cells)
	}
}

func TestValidateSweepParamsTableBoundaries(t *testing.T) {
	t.Parallel()
	scheme, _ := load(t, "../../configs/schemes/scheme-a.json")
	base := SweepParams{Scheme: scheme, SourceSHA256: "0", Param: SweepParamLTANHours, From: 6, To: 7, Step: 1}
	cases := []struct {
		name   string
		params SweepParams
		path   string
	}{
		{name: "unsupported param", params: func() SweepParams { p := base; p.Param = "bad"; return p }(), path: "param"},
		{name: "nan from", params: func() SweepParams { p := base; p.From = math.NaN(); return p }(), path: "from"},
		{name: "zero step", params: func() SweepParams { p := base; p.Step = 0; return p }(), path: "step"},
		{name: "from after to", params: func() SweepParams { p := base; p.From = 8; p.To = 7; return p }(), path: "from"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateSweepParams(tc.params)
			ie, ok := err.(*core.InputError)
			if !ok || ie.Path != tc.path {
				t.Fatalf("error = %v, want InputError path %q", err, tc.path)
			}
		})
	}
	if err := validateSweepParams(base); err != nil {
		t.Fatalf("valid params rejected: %v", err)
	}
}

func TestAssumedCaseFactorAndFirstAssumedRadiator(t *testing.T) {
	rec := assumedCaseFactor(FactorSunlitLoad, SunlitLoadPath, 60, "W")
	if rec.Factor != FactorSunlitLoad || rec.Path != SunlitLoadPath || rec.Value != 60 || rec.Unit != "W" || rec.Source != core.SourceAssumed {
		t.Fatalf("record = %#v", rec)
	}

	scheme, _ := load(t, "../../configs/schemes/scheme-a.json")
	rad, err := firstAssumedRadiator(&scheme)
	if err != nil || rad == nil || rad.Source != core.SourceAssumed {
		t.Fatalf("scheme-a radiator = %v err %v", rad, err)
	}

	empty := scheme
	empty.Radiators = nil
	if _, err := firstAssumedRadiator(&empty); err == nil || !strings.Contains(err.Error(), "没有散热面") {
		t.Fatalf("empty radiators error = %v", err)
	}

	official := scheme
	official.Radiators[0].Source = core.SourceOfficialSpec
	if _, err := firstAssumedRadiator(&official); err == nil || !strings.Contains(err.Error(), "不是 assumed") {
		t.Fatalf("official radiator error = %v", err)
	}
}

func TestSetRadiatorWidthUsesFirstAssumedRadiator(t *testing.T) {
	scheme, _ := load(t, "../../configs/schemes/scheme-a.json")
	factor := assumedCaseFactor(FactorRadiatorArea, "radiators[0].width_m", 0.25, "m")
	if err := setRadiatorWidth(&scheme, factor); err != nil {
		t.Fatal(err)
	}
	if scheme.Radiators[0].WidthM != 0.25 {
		t.Fatalf("width = %v", scheme.Radiators[0].WidthM)
	}
	badUnit := assumedCaseFactor(FactorRadiatorArea, "radiators[0].width_m", 0.3, "1")
	if err := setRadiatorWidth(&scheme, badUnit); err == nil || !strings.Contains(err.Error(), "路径或单位") {
		t.Fatalf("bad unit error = %v", err)
	}
	same := assumedCaseFactor(FactorRadiatorArea, "radiators[0].width_m", 0.25, "m")
	if err := setRadiatorWidth(&scheme, same); err == nil || !strings.Contains(err.Error(), "与初态相同") {
		t.Fatalf("same value error = %v", err)
	}
}

func TestRefinementRowsAndRefineBoundaries(t *testing.T) {
	t.Parallel()
	nodes := thermal.Nodes{Body: thermal.Envelope{LowK: 255, HighK: 260, LowPresent: true, HighPresent: true}, Array: thermal.Envelope{LowK: 305, HighK: 305, LowPresent: true, HighPresent: true}}
	fine := nodes
	rows, err := refinementRows(360, 720, 0.4, 0.401, 43.7, 43.71, 13.7, 13.71, nodes, fine)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 7 {
		t.Fatalf("row count = %d", len(rows))
	}
	if rows[0].Name != "sampled_eclipse_fraction" || !rows[0].DeltaPresent {
		t.Fatalf("first row = %+v", rows[0])
	}

	mismatch := fine
	mismatch.RadiatorNode = true
	if _, err := refinementRows(360, 720, 0.4, 0.4, 1, 1, 1, 1, nodes, mismatch); err == nil || !strings.Contains(err.Error(), "散热节点开关不一致") {
		t.Fatalf("mismatch error = %v", err)
	}

	radNodes := nodes
	radNodes.RadiatorNode = true
	radNodes.Radiator = thermal.Envelope{LowK: 200, HighK: 210, LowPresent: true, HighPresent: true}
	radFine := radNodes
	radFine.Radiator.HighK = 211
	rows, err = refinementRows(360, 720, 0.4, 0.4, 1, 1, 1, 1, radNodes, radFine)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 9 || rows[8].Name != ledger.NameRadiatorTemperatureHigh {
		t.Fatalf("radiator rows = %d last %+v", len(rows), rows[len(rows)-1])
	}

	if _, err := refine("x", "W", 1, 1, math.NaN(), 1, true, true); err == nil || !strings.Contains(err.Error(), "不是有限数") {
		t.Fatalf("nan base error = %v", err)
	}
	if _, err := refine("x", "W", 1, 1, 1, math.NaN(), true, true); err == nil || !strings.Contains(err.Error(), "不是有限数") {
		t.Fatalf("nan fine error = %v", err)
	}
	if row, err := refine("x", "W", 1, 1, 1, 3, true, true); err != nil || row.AbsDelta != 2 || !row.DeltaPresent {
		t.Fatalf("delta row = %+v err %v", row, err)
	}
}
