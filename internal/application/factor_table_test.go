package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// expectedFactorPaths 与 factorPaths 表和 compare 登记一致；改表时必须同步这里。
var expectedFactorPaths = map[string]string{
	FactorAltitude:                         "orbit.altitude_m.value",
	FactorLTAN:                             "orbit.nodal_local_time_h.value",
	FactorAttitude:                         "assumptions.attitude_mode.mode",
	FactorArrayPointing:                    "assumptions.array_pointing.mode",
	FactorBatteryCapacity:                  "assumptions.battery.energy_capacity_j.value",
	FactorBatteryUsableFraction:            BatteryUsableFractionPath,
	FactorBatteryChargeDischargeEfficiency: BatteryChargeDischargeEfficiencyPath,
	FactorRadiatorArea:                     "radiators[0].width_m",
	FactorRadiatorEmissivity:               RadiatorEmissivityPath,
	FactorRadiatorSolarAbsorptance:         RadiatorSolarAbsorptancePath,
	FactorArrayArea:                        ArrayWidthPath,
	FactorArrayCellEfficiency:              ArrayCellEfficiencyPath,
	FactorArrayEfficiencyTemperatureCoeff:  ArrayEfficiencyTemperatureCoeffPath,
	FactorArrayPackingFactor:               ArrayPackingFactorPath,
	FactorIAM:                              IamB0Path,
	FactorEOL:                              EOLDegradationPath,
	FactorLineLoss:                         LineLossFractionPath,
	FactorDesignMargin:                     DesignMarginFractionPath,
	FactorBodyRadiatorConductance:          BodyRadiatorConductancePath,
	FactorArrayBodyConductance:             ArrayBodyConductancePath,
	FactorArraySolarAbsorptance:            ArraySolarAbsorptancePath,
	FactorArraySubstrateSolarAbsorptance:   ArraySubstrateSolarAbsorptancePath,
	FactorArrayIREmissivity:                ArrayIREmissivityPath,
	FactorBodySolarAbsorptance:             BodySolarAbsorptancePath,
	FactorBodyIREmissivity:                 BodyIREmissivityPath,
	FactorEclipseLoad:                      EclipseLoadPath,
	FactorSunlitLoad:                       SunlitLoadPath,
	FactorSolarDeclination:                 SolarDeclinationPath,
	FactorAlbedo:                           AlbedoPath,
	FactorEarthIR:                          EarthIRPath,
}

var factorsWithoutUnchanged = []string{
	FactorAltitude,
	FactorLTAN,
	FactorAttitude,
	FactorArrayPointing,
	FactorBatteryCapacity,
}

var factorsWithoutDerivedMoveCheck = factorsWithoutUnchanged

func TestFactorPathMapsAllAuthorizedFactors(t *testing.T) {
	t.Parallel()
	if len(AuthorizedFactorNames) != 30 {
		t.Fatalf("授权因素数 = %d", len(AuthorizedFactorNames))
	}
	if len(factorPaths) != 30 {
		t.Fatalf("factorPaths 条目数 = %d", len(factorPaths))
	}
	if len(expectedFactorPaths) != 30 {
		t.Fatalf("期望路径表条目数 = %d", len(expectedFactorPaths))
	}
	for _, factor := range AuthorizedFactorNames {
		factor := factor
		t.Run(factor, func(t *testing.T) {
			t.Parallel()
			want := expectedFactorPaths[factor]
			if want == "" {
				t.Fatal("测试表缺少期望路径")
			}
			if got := factorPath(factor); got != want {
				t.Fatalf("factorPath(%q) = %q, want %q", factor, got, want)
			}
			if table, ok := factorPaths[factor]; !ok || table != want {
				t.Fatalf("factorPaths[%q] = %q, want %q", factor, table, want)
			}
		})
	}
}

func TestFactorPathRejectsIllegalFactors(t *testing.T) {
	t.Parallel()
	cases := []string{"", "altitude_m", "conductance_network", "battery", FactorAltitude + " ", "电池容量"}
	for _, factor := range cases {
		factor := factor
		t.Run(factor, func(t *testing.T) {
			t.Parallel()
			if got := factorPath(factor); got != "" {
				t.Fatalf("非法因素 %q 应返回空路径，得到 %q", factor, got)
			}
		})
	}
}

func TestUnchangedByPathAlignsWithFactorPaths(t *testing.T) {
	t.Parallel()
	if len(unchangedByPath) != 25 {
		t.Fatalf("unchangedByPath 条目数 = %d", len(unchangedByPath))
	}
	for _, factor := range factorsWithoutUnchanged {
		path := factorPath(factor)
		if _, ok := unchangedByPath[path]; ok {
			t.Fatalf("%s (%s) 不应登记不变量", factor, path)
		}
	}
	for _, factor := range AuthorizedFactorNames {
		if slices.Contains(factorsWithoutUnchanged, factor) {
			continue
		}
		path := factorPath(factor)
		spec, ok := unchangedByPath[path]
		if !ok {
			t.Fatalf("%s (%s) 缺少 unchangedByPath 登记", factor, path)
		}
		if len(spec.names) == 0 {
			t.Fatalf("%s 的候选名单为空", path)
		}
	}
}

func TestUnchangedQuantitiesForUnknownPathReturnsNil(t *testing.T) {
	t.Parallel()
	got, err := unchangedQuantitiesFor("orbit.altitude_m.value", nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("高度路径不应收集不变量: %v", got)
	}
}

func TestUnchangedQuantitiesForRadiatorAreaRequiresSevenOpticalZeros(t *testing.T) {
	rows, aux, book, eclipse := opticalStayAllZeroRows()
	for _, name := range ledger.TemperatureNames() {
		rows = append(rows, Row{Name: name, Diff: 0, DiffPresent: true})
	}
	got, err := unchangedQuantitiesFor("radiators[0].width_m", rows, aux, book, eclipse)
	if err != nil {
		t.Fatal(err)
	}
	wantPrefix := append([]string{}, opticalStayNames...)
	want := append(wantPrefix, ledger.TemperatureNames()...)
	if !slices.Equal(got, want) {
		t.Fatalf("不变量顺序 = %v, want %v", got, want)
	}
	if len(got) != 7+len(ledger.TemperatureNames()) {
		t.Fatalf("散热面积应有七项光学/焦耳再加零差温度，得到 %d 项", len(got))
	}
}

func TestUnchangedQuantitiesForRadiatorAreaRejectsMovingOptical(t *testing.T) {
	rows, aux, book, eclipse := opticalStayAllZeroRows()
	book[0].Diff = 2
	for _, name := range ledger.TemperatureNames() {
		rows = append(rows, Row{Name: name, Diff: 0, DiffPresent: true})
	}
	if _, err := unchangedQuantitiesFor("radiators[0].width_m", rows, aux, book, eclipse); err == nil {
		t.Fatal("发电移动时散热面积路径应拒绝")
	} else if !strings.Contains(err.Error(), "array_generation_w") {
		t.Fatalf("error = %v", err)
	}
}

func TestUnchangedQuantitiesForRadiatorAreaRejectsMissingOptical(t *testing.T) {
	rows, aux, book, eclipse := opticalStayAllZeroRows()
	deleteRow := func(slice *[]LedgerRow, name string) {
		out := (*slice)[:0]
		for _, row := range *slice {
			if row.Name != name {
				out = append(out, row)
			}
		}
		*slice = out
	}
	deleteRow(&book, "array_generation_w")
	for _, name := range ledger.TemperatureNames() {
		rows = append(rows, Row{Name: name, Diff: 0, DiffPresent: true})
	}
	if _, err := unchangedQuantitiesFor("radiators[0].width_m", rows, aux, book, eclipse); err == nil {
		t.Fatal("缺少七项之一时应拒绝")
	} else if !strings.Contains(err.Error(), "array_generation_w") {
		t.Fatalf("error = %v", err)
	}
}

func TestUnchangedQuantitiesForFiltersZeroDiffInCandidateOrder(t *testing.T) {
	rows := []Row{
		{Name: ledger.NameBodyTemperatureLow, Diff: 2, DiffPresent: true},
		{Name: ledger.NameBodyTemperatureHigh, Diff: 0, DiffPresent: true},
		{Name: ledger.NameArrayTemperatureLow, Diff: 0, DiffPresent: true},
		{Name: ledger.NameArrayTemperatureHigh, Diff: 0, DiffPresent: true},
	}
	aux := []Row{{Name: "generated_power_w", Diff: 0, DiffPresent: true}}
	book := []LedgerRow{{Name: "array_generation_w", Diff: 0, DiffPresent: true}}
	rows = append([]Row{{Name: "power_margin_w", Diff: 0, DiffPresent: true}}, rows...)
	eclipse := []EclipseRow{
		{Name: "eclipse_load_energy_j", Diff: 0, DiffPresent: true},
		{Name: "eclipse_generation_energy_j", Diff: 0, DiffPresent: true},
		{Name: "battery_usable_energy_j", Diff: 0, DiffPresent: true},
		{Name: "eclipse_energy_margin_j", Diff: 0, DiffPresent: true},
	}
	got, err := unchangedQuantitiesFor(RadiatorEmissivityPath, rows, aux, book, eclipse)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"array_generation_w", "generated_power_w", "power_margin_w",
		"eclipse_load_energy_j", "eclipse_generation_energy_j",
		"battery_usable_energy_j", "eclipse_energy_margin_j",
		ledger.NameBodyTemperatureHigh, ledger.NameArrayTemperatureLow, ledger.NameArrayTemperatureHigh,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("不变量 = %v", got)
	}
	if slices.Contains(got, ledger.NameBodyTemperatureLow) {
		t.Fatal("有差值的低值被收录")
	}
}

func TestUnchangedQuantitiesForErrorsOnMissingCandidate(t *testing.T) {
	rows := []Row{
		{Name: ledger.NameBodyTemperatureLow, Diff: 0, DiffPresent: true},
		{Name: ledger.NameBodyTemperatureHigh, Diff: 0, DiffPresent: true},
		{Name: ledger.NameArrayTemperatureLow, Diff: 0, DiffPresent: true},
		{Name: ledger.NameArrayTemperatureHigh, Diff: 0, DiffPresent: true},
		{Name: "power_margin_w", Diff: 0, DiffPresent: true},
	}
	aux := []Row{{Name: "generated_power_w", Diff: 0, DiffPresent: true}}
	eclipse := allZeroEclipseJouleRows()
	if _, err := unchangedQuantitiesFor(AlbedoPath, rows, aux, nil, eclipse); err == nil {
		t.Fatal("账本缺 array_generation_w 时应报错")
	} else if !strings.Contains(err.Error(), "array_generation_w") {
		t.Fatalf("error = %v", err)
	}
}

func opticalStayAllZeroRows() (rows []Row, aux []Row, book []LedgerRow, eclipse []EclipseRow) {
	book = []LedgerRow{{Name: "array_generation_w", Diff: 0, DiffPresent: true}}
	aux = []Row{{Name: "generated_power_w", Diff: 0, DiffPresent: true}}
	rows = []Row{{Name: "power_margin_w", Diff: 0, DiffPresent: true}}
	eclipse = allZeroEclipseJouleRows()
	return rows, aux, book, eclipse
}

func allZeroEclipseJouleRows() []EclipseRow {
	return []EclipseRow{
		{Name: "eclipse_load_energy_j", Diff: 0, DiffPresent: true},
		{Name: "eclipse_generation_energy_j", Diff: 0, DiffPresent: true},
		{Name: "battery_usable_energy_j", Diff: 0, DiffPresent: true},
		{Name: "eclipse_energy_margin_j", Diff: 0, DiffPresent: true},
	}
}

func TestScalarChangedBoundaries(t *testing.T) {
	t.Parallel()
	valid := func(v float64) bool { return v >= 0 && v < 1 }
	const invalid = "invalid"
	const same = "same"
	cases := []struct {
		name    string
		left    float64
		right   float64
		wantErr string
	}{
		{name: "nan", left: 0, right: math.NaN(), wantErr: invalid},
		{name: "pos inf", left: 0, right: math.Inf(1), wantErr: invalid},
		{name: "neg inf", left: 0, right: math.Inf(-1), wantErr: invalid},
		{name: "out of range", left: 0, right: 1, wantErr: invalid},
		{name: "unchanged", left: 0.1, right: 0.1, wantErr: same},
		{name: "ok", left: 0, right: 0.1, wantErr: ""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := scalarChanged(tc.left, tc.right, valid, invalid, same)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				return
			}
			if err == nil || err.Error() != tc.wantErr {
				t.Fatalf("error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestDerivedMoveCheckBoundaries(t *testing.T) {
	t.Parallel()
	for _, factor := range factorsWithoutDerivedMoveCheck {
		factor := factor
		t.Run("nil_"+factor, func(t *testing.T) {
			t.Parallel()
			if check := derivedMoveCheck(factor); check != nil {
				t.Fatal("不应有发表门槛")
			}
		})
	}
	withCheck := []string{FactorRadiatorArea, FactorAlbedo, FactorIAM, FactorArrayBodyConductance}
	for _, factor := range withCheck {
		factor := factor
		t.Run("nonnil_"+factor, func(t *testing.T) {
			t.Parallel()
			if check := derivedMoveCheck(factor); check == nil {
				t.Fatal("应有发表门槛")
			}
		})
	}
	if check := derivedMoveCheck("not_authorized"); check != nil {
		t.Fatal("非法因素不应返回门槛函数")
	}
}

func TestDerivedMoveCheckRadiatorAreaRequiresListedArrayTemps(t *testing.T) {
	check := derivedMoveCheck(FactorRadiatorArea)
	if check == nil {
		t.Fatal("missing check")
	}
	cmp := Comparison{
		UnchangedQuantities: []string{"array_generation_w"},
		Rows: []Row{
			{Name: ledger.NameBodyTemperatureLow, Diff: 2, DiffPresent: true},
			{Name: ledger.NameBodyTemperatureHigh, Diff: 2, DiffPresent: true},
			{Name: ledger.NameArrayTemperatureLow, Diff: 0, DiffPresent: true, APresent: true, BPresent: true},
			{Name: ledger.NameArrayTemperatureHigh, Diff: 0, DiffPresent: true, APresent: true, BPresent: true},
		},
	}
	if err := check(cmp); err == nil || !strings.Contains(err.Error(), "却没有列入不变的量") {
		t.Fatalf("error = %v", err)
	}
}

func TestDerivedMultiPathsForSchemeA(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	if len(base.SolarArrays) != 2 {
		t.Fatalf("方案 A 翼数 = %d", len(base.SolarArrays))
	}
	paths, multi := derivedMultiPaths(FactorArrayArea, base)
	if !multi {
		t.Fatal("array_area 应多路径")
	}
	want := []string{"solar_arrays[0].width_m", "solar_arrays[1].width_m"}
	if !slices.Equal(paths, want) {
		t.Fatalf("paths = %v", paths)
	}
	if _, multi := derivedMultiPaths(FactorAltitude, base); multi {
		t.Fatal("高度不应多路径")
	}
}

func TestIamFactorUsesScalarValidation(t *testing.T) {
	base, _ := load(t, "../../configs/schemes/scheme-a.json")
	other := base
	other.Assumptions.IamB0 = math.NaN()
	if err := iamFactor(base, other); err == nil || !strings.Contains(err.Error(), "[0, 5]") {
		t.Fatalf("error = %v", err)
	}
	same := base
	if err := iamFactor(base, same); err == nil || !strings.Contains(err.Error(), "没有变化") {
		t.Fatalf("error = %v", err)
	}
}

func TestQuantityValueChangedBoundaries(t *testing.T) {
	t.Parallel()
	left := core.Quantity{Unit: "1", Source: core.SourceAssumed, Value: 0.3}
	t.Run("unit mismatch", func(t *testing.T) {
		right := core.Quantity{Unit: "W/m2", Source: core.SourceAssumed, Value: 0.31}
		if err := quantityValueChanged(left, right, "1", "单位错", "来源错", "没变"); err == nil || err.Error() != "单位错" {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("source mismatch", func(t *testing.T) {
		right := core.Quantity{Unit: "1", Source: core.SourceOfficialSpec, Value: 0.31}
		if err := quantityValueChanged(left, right, "1", "单位错", "来源错", "没变"); err == nil || err.Error() != "来源错" {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("same value", func(t *testing.T) {
		right := core.Quantity{Unit: "1", Source: core.SourceAssumed, Value: 0.3}
		if err := quantityValueChanged(left, right, "1", "单位错", "来源错", "没变"); err == nil || err.Error() != "没变" {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestScalarChangedErrorIsPlainMessage(t *testing.T) {
	err := scalarChanged(0, math.NaN(), func(float64) bool { return true }, "bad", "same")
	if err == nil || err.Error() != "bad" {
		t.Fatalf("error = %v", err)
	}
}
