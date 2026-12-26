package application

import (
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestClassifyBoundaryPaths(t *testing.T) {
	t.Parallel()
	baseA, _ := load(t, "../../configs/schemes/scheme-a.json")
	baseB, _ := load(t, "../../configs/schemes/scheme-b.json")

	cases := []struct {
		name       string
		a          core.Scheme
		b          core.Scheme
		wantClass  string
		wantFactor string
		wantEmpty  bool
	}{
		{
			name:       "identical inputs",
			a:          baseA,
			b:          baseA,
			wantClass:  ClassNone,
			wantEmpty:  true,
		},
		{
			name: "metadata only",
			a:    baseA,
			b: func() core.Scheme {
				s := cloneScheme(baseA)
				s.ID = "copy-id"
				s.Name = "拷贝"
				s.Note = "说明"
				return s
			}(),
			wantClass: ClassNone,
			wantEmpty: true,
		},
		{
			name: "single altitude",
			a:    baseA,
			b: func() core.Scheme {
				s := cloneScheme(baseA)
				s.Orbit.AltitudeM.Value += 1000
				return s
			}(),
			wantClass:  ClassSingleFactor,
			wantFactor: "orbit.altitude_m.value",
		},
		{
			name:       "scheme delta",
			a:          baseA,
			b:          baseB,
			wantClass:  ClassScheme,
			wantFactor: "",
		},
		{
			name: "shared array width",
			a:    baseA,
			b: func() core.Scheme {
				s := cloneScheme(baseA)
				for i := range s.SolarArrays {
					s.SolarArrays[i].WidthM = 0.85
				}
				return s
			}(),
			wantClass:  ClassSingleFactor,
			wantFactor: ArrayWidthPath,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			changed, err := changedInputs(tc.a, tc.b)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantEmpty {
				if len(changed) != 0 {
					t.Fatalf("changed = %v", changed)
				}
			}
			class, factor := classify(tc.a, tc.b, changed)
			if class != tc.wantClass || factor != tc.wantFactor {
				t.Fatalf("classify = %s %q, want %s %q; changed=%v", class, factor, tc.wantClass, tc.wantFactor, changed)
			}
		})
	}
}

func TestConductanceNetworkOnlyNotes(t *testing.T) {
	t.Parallel()
	changed := []string{
		"assumptions.conductance_network.couplings[0].conductance_w_per_k",
		"assumptions.conductance_network.note",
	}
	if !conductanceNetworkOnly(changed) {
		t.Fatal("导热网络路径应判定为仅网络变化")
	}
	if conductanceNetworkOnly(append(changed, "orbit.altitude_m.value")) {
		t.Fatal("混入轨道高度时不应视为仅网络变化")
	}
	notes := compareNotes(ClassScheme, "", changed, nil, nil)
	found := false
	for _, note := range notes {
		if strings.Contains(note, "线性导热网络") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("notes = %v", notes)
	}
}

func TestChangedInputsFlattenAndIgnore(t *testing.T) {
	t.Parallel()
	for _, item := range []struct {
		path string
		want bool
	}{
		{"id", true},
		{"name", true},
		{"note", true},
		{"body.faces[0].note", true},
		{"orbit.altitude_m.value", false},
	} {
		if got := ignoreInput(item.path); got != item.want {
			t.Fatalf("ignoreInput(%q) = %v, want %v", item.path, got, item.want)
		}
	}
	out := map[string]string{}
	flatten("", map[string]any{
		"orbit": map[string]any{
			"altitude_m": map[string]any{"value": 500000.0, "unit": "m"},
		},
		"items": []any{map[string]any{"x": true}},
	}, out)
	for key, want := range map[string]string{
		"orbit.altitude_m.value": "500000",
		"orbit.altitude_m.unit":  "m",
		"items[0].x":             "true",
	} {
		if out[key] != want {
			t.Fatalf("%s = %q, want %q", key, out[key], want)
		}
	}

	baseA, _ := load(t, "../../configs/schemes/scheme-a.json")
	meta := cloneScheme(baseA)
	meta.Name = "另一名称"
	changed, err := changedInputs(baseA, meta)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("只改元数据时 changed = %v", changed)
	}
}

func TestUnchangedQuantitiesForBoundary(t *testing.T) {
	t.Parallel()
	zeroRow := func(name string) Row {
		return Row{Name: name, Diff: 0, DiffPresent: true, APresent: true, BPresent: true}
	}
	rows := []Row{
		zeroRow("array_generation_w"),
		zeroRow("generated_power_w"),
		zeroRow("power_margin_w"),
		zeroRow(ledger.NameBodyTemperatureLow),
		{Name: ledger.NameBodyTemperatureHigh, Diff: 5, DiffPresent: true, APresent: true, BPresent: true},
		zeroRow(ledger.NameArrayTemperatureLow),
		zeroRow(ledger.NameArrayTemperatureHigh),
	}
	eclipse := []EclipseRow{
		zeroEclipseRow("eclipse_load_energy_j"),
		zeroEclipseRow("eclipse_generation_energy_j"),
		zeroEclipseRow("battery_usable_energy_j"),
		zeroEclipseRow("eclipse_energy_margin_j"),
	}
	book := []LedgerRow{}

	unchanged, err := unchangedQuantitiesFor(RadiatorEmissivityPath, rows, nil, book, eclipse)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"array_generation_w", ledger.NameBodyTemperatureLow} {
		if !slices.Contains(unchanged, name) {
			t.Fatalf("unchanged = %v, want %s", unchanged, name)
		}
	}
	if slices.Contains(unchanged, ledger.NameBodyTemperatureHigh) {
		t.Fatalf("有差值的高温端不应列入不变: %v", unchanged)
	}

	rowsBad := append([]Row{}, rows...)
	rowsBad[0].Diff = 5
	_, err = unchangedQuantitiesFor("radiators[0].width_m", rowsBad, nil, book, eclipse)
	if err == nil || !strings.Contains(err.Error(), "散热面积改变了不该随面积变化的量") {
		t.Fatalf("width 路径非零发电差应拒绝: %v", err)
	}
	for i := range rows {
		if rows[i].Name == ledger.NameBodyTemperatureHigh {
			rows[i].Diff = 0
		}
	}
	unchanged, err = unchangedQuantitiesFor("radiators[0].width_m", rows, nil, book, eclipse)
	if err != nil {
		t.Fatal(err)
	}
	if len(unchanged) < len(opticalStayNames)+2 {
		t.Fatalf("width 路径零差应收录光学与温度: %v", unchanged)
	}

	got, err := unchangedQuantitiesFor("orbit.altitude_m.value", rows, nil, book, eclipse)
	if err != nil || got != nil {
		t.Fatalf("未登记路径 = %v %v", got, err)
	}
}

func zeroEclipseRow(name string) EclipseRow {
	return EclipseRow{Name: name, Diff: 0, DiffPresent: true, APresent: true, BPresent: true}
}

func TestZipRowsLedgerEclipseBoundary(t *testing.T) {
	t.Parallel()
	mk := func(name string, value float64, present bool) Marked {
		return Marked{Name: name, Unit: "K", Marking: "simulated", Value: value, Present: present}
	}
	rows, err := zipRows(
		[]Marked{mk("x", 1, true), mk("y", 2, true)},
		[]Marked{mk("x", 1, true), mk("y", 4, true)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || !rows[1].DiffPresent || rows[1].Diff != 2 {
		t.Fatalf("zipRows = %#v", rows)
	}
	if _, err := zipRows(
		[]Marked{mk("x", 1, true)},
		[]Marked{mk("y", 1, true)},
	); err == nil || !strings.Contains(err.Error(), "只在一侧") {
		t.Fatalf("错排行名应拒绝: %v", err)
	}
	aligned, err := zipRows(
		[]Marked{mk("x", 1, true), mk(ledger.NameRadiatorTemperatureLow, 10, true)},
		[]Marked{mk("x", 1, true)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(aligned) != 2 || aligned[1].BPresent {
		t.Fatalf("散热低温可只在一侧: %#v", aligned)
	}
	if _, err := zipRows(
		[]Marked{mk("x", 1, true), mk("z", 1, true)},
		[]Marked{mk("x", 1, true)},
	); err == nil || !strings.Contains(err.Error(), "只在一侧") {
		t.Fatalf("非散热行只在一侧应拒绝: %v", err)
	}

	term := func(name string, value float64) ledger.Term {
		return ledger.Term{
			Name: name, Unit: "W", Role: ledger.RolePowerPort, Sign: ledger.SignNegativeDraw,
			Owner: "bus", Marking: "simulated", Value: value, Present: true,
		}
	}
	if _, err := zipLedger(nil, nil); err == nil || !strings.Contains(err.Error(), "账本行数不同") {
		t.Fatalf("双空账本应拒绝: %v", err)
	}
	ledgerRows, err := zipLedger(
		[]ledger.Term{term("a", 1), term(ledger.NameRadiatorTemperatureLow, 2)},
		[]ledger.Term{term("a", 1)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(ledgerRows) != 2 || ledgerRows[1].BPresent {
		t.Fatalf("账本散热温度可只在一侧: %#v", ledgerRows)
	}

	eclipseTerm := func(name string) battery.Term {
		return battery.Term{
			Name: name, Unit: "J", Role: battery.RoleEclipseJoule, Sign: battery.SignNotInPowerTotal,
			Owner: "battery", Marking: "simulated", Value: 1, Present: true,
		}
	}
	okA := []battery.Term{eclipseTerm("eclipse_load_energy_j"), eclipseTerm("eclipse_generation_energy_j")}
	okB := []battery.Term{eclipseTerm("eclipse_load_energy_j"), eclipseTerm("eclipse_generation_energy_j")}
	if _, err := zipEclipse(okA, okB); err != nil {
		t.Fatal(err)
	}
	if _, err := zipEclipse(okA[:1], okB); err == nil || !strings.Contains(err.Error(), "地影能量行数不同") {
		t.Fatalf("地影行数错配应拒绝: %v", err)
	}
	badA := []battery.Term{eclipseTerm("power_margin_w"), okA[1]}
	badB := []battery.Term{eclipseTerm("power_margin_w"), okB[1]}
	if _, err := zipEclipse(badA, badB); err == nil || !strings.Contains(err.Error(), "瓦特合计") {
		t.Fatalf("地影里的瓦特项应拒绝: %v", err)
	}
}

func TestAttachCompareReportSweepsBoundary(t *testing.T) {
	report := mustSchemeReport(t)
	empty, err := AttachCompareReportSweeps(report, nil)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Sweeps != nil {
		t.Fatalf("nil 扫频应保持 Sweeps=nil, got %#v", empty.Sweeps)
	}
	noSlice, err := AttachCompareReportSweeps(report, []SweepReport{})
	if err != nil {
		t.Fatal(err)
	}
	if noSlice.Sweeps != nil {
		t.Fatalf("空切片应保持 Sweeps=nil, got %#v", noSlice.Sweeps)
	}

	validRaw := mustSweepJSON(t, SweepParamAltitudeM, 450000, 650000, 25000)
	valid, err := ParseSweepReportJSON([]byte(validRaw))
	if err != nil {
		t.Fatal(err)
	}
	one, err := AttachCompareReportSweeps(report, []SweepReport{valid})
	if err != nil {
		t.Fatal(err)
	}
	if len(one.Sweeps) != 1 || one.Sweeps[0].Param != SweepParamAltitudeM {
		t.Fatalf("一份扫频 = %#v", one.Sweeps)
	}

	bad := valid
	bad.PointCount = 0
	bad.Points = nil
	_, err = AttachCompareReportSweeps(report, []SweepReport{valid, bad})
	if err == nil || !strings.Contains(err.Error(), "第 2 份扫频") {
		t.Fatalf("第二份非法扫频应带序号拒绝: %v", err)
	}
}