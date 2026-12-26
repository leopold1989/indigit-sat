package application

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// pathConstantByFactor 覆盖 factor_paths.go 中由命名常量挂接的授权路径。
var pathConstantByFactor = map[string]string{
	FactorBatteryUsableFraction:            BatteryUsableFractionPath,
	FactorBatteryChargeDischargeEfficiency: BatteryChargeDischargeEfficiencyPath,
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

func TestFactorPathConstantsMatchFactorPathsTable(t *testing.T) {
	t.Parallel()
	for factor, want := range pathConstantByFactor {
		factor, want := factor, want
		t.Run(factor, func(t *testing.T) {
			t.Parallel()
			if want == "" {
				t.Fatal("期望路径常量不应为空")
			}
			if got := factorPaths[factor]; got != want {
				t.Fatalf("factorPaths[%q] = %q, want %q", factor, got, want)
			}
			if got := factorPath(factor); got != want {
				t.Fatalf("factorPath(%q) = %q, want %q", factor, got, want)
			}
		})
	}
}

func TestFactorPathConstantsAreNonempty(t *testing.T) {
	t.Parallel()
	paths := []string{
		ArrayWidthPath, ArrayCellEfficiencyPath, ArrayEfficiencyTemperatureCoeffPath,
		IamB0Path, LineLossFractionPath, EOLDegradationPath, DesignMarginFractionPath,
		BodyRadiatorConductancePath, ArrayBodyConductancePath, ArrayPackingFactorPath,
		ArraySolarAbsorptancePath, ArraySubstrateSolarAbsorptancePath, ArrayIREmissivityPath,
		BodySolarAbsorptancePath, BodyIREmissivityPath,
		RadiatorEmissivityPath, RadiatorSolarAbsorptancePath,
		EclipseLoadPath, SunlitLoadPath, SolarDeclinationPath, AlbedoPath, EarthIRPath,
		BatteryUsableFractionPath, BatteryChargeDischargeEfficiencyPath,
	}
	seen := make(map[string]string, len(paths))
	for _, path := range paths {
		if path == "" {
			t.Fatal("路径常量不应为空")
		}
		if prev, ok := seen[path]; ok {
			t.Fatalf("路径 %q 重复出现在 %q", path, prev)
		}
		seen[path] = path
	}
}

func TestReadablePublicationThresholds(t *testing.T) {
	t.Parallel()
	if readableKelvin != 1 || readableWatt != 1 || readableJoule != 1 {
		t.Fatalf("可读差门槛 = (%d, %d, %d)", readableKelvin, readableWatt, readableJoule)
	}
}

func bodyTemperatureComparison(lowDiff, highDiff float64, unchanged ...string) Comparison {
	rows := []Row{
		{Name: ledger.NameBodyTemperatureLow, Diff: lowDiff, DiffPresent: true, APresent: true, BPresent: true},
		{Name: ledger.NameBodyTemperatureHigh, Diff: highDiff, DiffPresent: true, APresent: true, BPresent: true},
	}
	if lowDiff == 0 && !slices.Contains(unchanged, ledger.NameBodyTemperatureLow) {
		unchanged = append(unchanged, ledger.NameBodyTemperatureLow)
	}
	if highDiff == 0 && !slices.Contains(unchanged, ledger.NameBodyTemperatureHigh) {
		unchanged = append(unchanged, ledger.NameBodyTemperatureHigh)
	}
	return Comparison{Rows: rows, UnchangedQuantities: unchanged}
}

func TestAccountEndsBoundaries(t *testing.T) {
	t.Parallel()
	names := ledger.BodyTemperatureNames()
	cases := []struct {
		name    string
		cmp     Comparison
		wantSub string
	}{
		{
			name:    "ok zero diff listed",
			cmp:     bodyTemperatureComparison(0, 0),
			wantSub: "",
		},
		{
			name:    "ok moved not listed",
			cmp:     bodyTemperatureComparison(2, 0),
			wantSub: "",
		},
		{
			name: "missing quantity",
			cmp: Comparison{
				Rows:                []Row{{Name: ledger.NameBodyTemperatureLow, Diff: 0, DiffPresent: true, APresent: true, BPresent: true}},
				UnchangedQuantities: []string{ledger.NameBodyTemperatureLow},
			},
			wantSub: "缺少",
		},
		{
			name: "diff missing but unchanged",
			cmp: Comparison{
				Rows: []Row{
					{Name: ledger.NameBodyTemperatureLow, Diff: 2, DiffPresent: false, APresent: true, BPresent: true},
					{Name: ledger.NameBodyTemperatureHigh, Diff: 0, DiffPresent: true, APresent: true, BPresent: true},
				},
				UnchangedQuantities: []string{ledger.NameBodyTemperatureLow, ledger.NameBodyTemperatureHigh},
			},
			wantSub: "差值缺失，却被写成不变",
		},
		{
			name: "zero diff not listed",
			cmp: Comparison{
				Rows: []Row{
					{Name: ledger.NameBodyTemperatureLow, Diff: 0, DiffPresent: true, APresent: true, BPresent: true},
					{Name: ledger.NameBodyTemperatureHigh, Diff: 2, DiffPresent: true, APresent: true, BPresent: true},
				},
				UnchangedQuantities: []string{ledger.NameBodyTemperatureHigh},
			},
			wantSub: "差值为 0，却没有列入不变的量",
		},
		{
			name:    "moved but listed unchanged",
			cmp:     bodyTemperatureComparison(2, 0, ledger.NameBodyTemperatureLow, ledger.NameBodyTemperatureHigh),
			wantSub: "有差值，却被写成不变",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := accountEnds(tc.cmp, names)
			if tc.wantSub == "" {
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantSub)
			}
		})
	}
}

func TestRequireBothEndsMovedBoundaries(t *testing.T) {
	t.Parallel()
	names := ledger.BodyTemperatureNames()
	cases := []struct {
		name    string
		low     float64
		high    float64
		wantSub string
	}{
		{name: "ok both ends", low: 1, high: 2},
		{name: "low below kelvin", low: 0.5, high: 2, wantSub: "至少 1 K"},
		{name: "high below kelvin", low: 2, high: 0, wantSub: "至少 1 K"},
		{name: "negative diff counts", low: -1.5, high: -2},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cmp := bodyTemperatureComparison(tc.low, tc.high)
			err := requireBothEndsMoved(cmp, names, "测试因素")
			if tc.wantSub == "" {
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantSub)
			}
		})
	}
}

func TestRequireEitherEndMovedBoundaries(t *testing.T) {
	t.Parallel()
	names := ledger.TemperatureNames()
	cases := []struct {
		name    string
		cmp     Comparison
		wantSub string
	}{
		{
			name: "one end readable",
			cmp: Comparison{
				Rows: []Row{
					{Name: ledger.NameBodyTemperatureLow, Diff: 0, DiffPresent: true, APresent: true, BPresent: true},
					{Name: ledger.NameBodyTemperatureHigh, Diff: 0, DiffPresent: true, APresent: true, BPresent: true},
					{Name: ledger.NameArrayTemperatureLow, Diff: 1.2, DiffPresent: true, APresent: true, BPresent: true},
					{Name: ledger.NameArrayTemperatureHigh, Diff: 0, DiffPresent: true, APresent: true, BPresent: true},
				},
				UnchangedQuantities: []string{
					ledger.NameBodyTemperatureLow, ledger.NameBodyTemperatureHigh,
					ledger.NameArrayTemperatureHigh,
				},
			},
		},
		{
			name: "sub kelvin everywhere",
			cmp: Comparison{
				Rows: []Row{
					{Name: ledger.NameBodyTemperatureLow, Diff: 0.2, DiffPresent: true},
					{Name: ledger.NameBodyTemperatureHigh, Diff: 0.2, DiffPresent: true},
					{Name: ledger.NameArrayTemperatureLow, Diff: 0.2, DiffPresent: true},
					{Name: ledger.NameArrayTemperatureHigh, Diff: 0.2, DiffPresent: true},
				},
			},
			wantSub: "可读差值",
		},
		{
			name: "account ends failure propagates",
			cmp: Comparison{
				Rows: []Row{
					{Name: ledger.NameBodyTemperatureLow, Diff: 2, DiffPresent: true},
				},
			},
			wantSub: "缺少",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := requireEitherEndMoved(tc.cmp, names, "测试因素")
			if tc.wantSub == "" {
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantSub)
			}
		})
	}
}

func TestTemperatureContributionBoundaries(t *testing.T) {
	t.Parallel()
	names := ledger.ArrayTemperatureNames()
	cmp := Comparison{
		Rows: []Row{
			{Name: ledger.NameArrayTemperatureLow, Diff: 0.5, DiffPresent: true, APresent: true, BPresent: true},
			{Name: ledger.NameArrayTemperatureHigh, Diff: 0, DiffPresent: true, APresent: true, BPresent: true},
		},
		UnchangedQuantities: []string{ledger.NameArrayTemperatureHigh},
	}
	moved, err := temperatureContribution(cmp, names)
	if err != nil {
		t.Fatal(err)
	}
	if moved {
		t.Fatal("低于 1 K 不应算作可读温度贡献")
	}
	cmp.Rows[0].Diff = 1
	moved, err = temperatureContribution(cmp, names)
	if err != nil {
		t.Fatal(err)
	}
	if !moved {
		t.Fatal("达到 1 K 应为可读温度贡献")
	}
}

func TestRequireNodeStaysBoundaries(t *testing.T) {
	t.Parallel()
	names := []string{"power_margin_w"}
	cases := []struct {
		name    string
		cmp     Comparison
		wantSub string
	}{
		{
			name: "ok listed zero diff",
			cmp: Comparison{
				Rows:                []Row{{Name: "power_margin_w", Diff: 0, DiffPresent: true, APresent: true, BPresent: true}},
				UnchangedQuantities: []string{"power_margin_w"},
			},
		},
		{
			name: "moved quantity",
			cmp: Comparison{
				Rows: []Row{{Name: "power_margin_w", Diff: 1, DiffPresent: true, APresent: true, BPresent: true}},
			},
			wantSub: "不应改动",
		},
		{
			name: "zero diff not listed",
			cmp: Comparison{
				Rows: []Row{{Name: "power_margin_w", Diff: 0, DiffPresent: true, APresent: true, BPresent: true}},
			},
			wantSub: "却没有列入不变的量",
		},
		{
			name: "both sides missing but listed",
			cmp: Comparison{
				Rows: []Row{
					{Name: "power_margin_w", DiffPresent: false, APresent: false, BPresent: false},
				},
				UnchangedQuantities: []string{"power_margin_w"},
			},
			wantSub: "两侧都缺失，却被写成不变",
		},
		{
			name:    "missing row",
			cmp:     Comparison{},
			wantSub: "缺少",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := requireNodeStays(tc.cmp, names, "测试因素")
			if tc.wantSub == "" {
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantSub)
			}
		})
	}
}

func TestDerivedMoveCheckRadiatorEmissivityRejectsSubKelvin(t *testing.T) {
	check := derivedMoveCheck(FactorRadiatorEmissivity)
	if check == nil {
		t.Fatal("missing check")
	}
	rows := []Row{{Name: "power_margin_w", Diff: 5, DiffPresent: true}}
	for _, name := range ledger.TemperatureNames() {
		rows = append(rows, Row{Name: name, Diff: 0.5, DiffPresent: true, APresent: true, BPresent: true})
	}
	cmp := Comparison{
		Rows:                rows,
		UnchangedQuantities: []string{"array_generation_w"},
		Ledger:              []LedgerRow{{Name: "array_generation_w", Diff: 0, DiffPresent: true}},
		Auxiliary:           []Row{{Name: "generated_power_w", Diff: 0, DiffPresent: true}},
		Eclipse:             allZeroEclipseJouleRows(),
	}
	if err := check(cmp); err == nil {
		t.Fatal("亚开尔文温度差应拒绝发表")
	} else if !strings.Contains(err.Error(), "至少 1 K") {
		t.Fatalf("error = %v", err)
	}
}

func TestDerivedMoveCheckAlbedoUsesEitherEndRule(t *testing.T) {
	check := derivedMoveCheck(FactorAlbedo)
	if check == nil {
		t.Fatal("missing check")
	}
	build := func(bodyLow float64) Comparison {
		rows := []Row{{Name: "power_margin_w", Diff: 0, DiffPresent: true, APresent: true, BPresent: true}}
		rows = append(rows, Row{Name: ledger.NameBodyTemperatureLow, Diff: bodyLow, DiffPresent: true, APresent: true, BPresent: true})
		rows = append(rows, Row{Name: ledger.NameBodyTemperatureHigh, Diff: 0, DiffPresent: true, APresent: true, BPresent: true})
		for _, name := range []string{ledger.NameArrayTemperatureLow, ledger.NameArrayTemperatureHigh} {
			rows = append(rows, Row{Name: name, Diff: 0, DiffPresent: true, APresent: true, BPresent: true})
		}
		unchanged := []string{
			"array_generation_w", "generated_power_w", "power_margin_w",
			"eclipse_load_energy_j", "eclipse_generation_energy_j",
			"battery_usable_energy_j", "eclipse_energy_margin_j",
			ledger.NameBodyTemperatureHigh,
			ledger.NameArrayTemperatureLow, ledger.NameArrayTemperatureHigh,
		}
		if bodyLow == 0 {
			unchanged = append(unchanged, ledger.NameBodyTemperatureLow)
		}
		return Comparison{
			Rows:                rows,
			UnchangedQuantities: unchanged,
			Ledger:              []LedgerRow{{Name: "array_generation_w", Diff: 0, DiffPresent: true, APresent: true, BPresent: true}},
			Auxiliary:           []Row{{Name: "generated_power_w", Diff: 0, DiffPresent: true, APresent: true, BPresent: true}},
			Eclipse:             allZeroEclipseJouleRows(),
		}
	}
	if err := check(build(1.5)); err != nil {
		t.Fatalf("单端达到 1 K 应通过: %v", err)
	}
	if err := check(build(0.2)); err == nil {
		t.Fatal("两端均低于 1 K 应拒绝")
	}
}

func TestFactorPathsKeysAlignWithAuthorizedFactors(t *testing.T) {
	t.Parallel()
	if !slices.Equal(sortedFactorKeys(factorPaths), sortedFactorKeys(fromSlice(AuthorizedFactorNames))) {
		t.Fatalf("factorPaths 键与 AuthorizedFactorNames 不一致")
	}
	for _, factor := range AuthorizedFactorNames {
		if path := factorPaths[factor]; path == "" {
			t.Fatalf("%q 缺少路径", factor)
		}
	}
}

func sortedFactorKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func fromSlice(names []string) map[string]string {
	out := make(map[string]string, len(names))
	for _, n := range names {
		out[n] = ""
	}
	return out
}

func TestAccountEndsIgnoresNaNAsNonzeroDiff(t *testing.T) {
	t.Parallel()
	cmp := Comparison{
		Rows: []Row{
			{Name: ledger.NameBodyTemperatureLow, Diff: math.NaN(), DiffPresent: true},
			{Name: ledger.NameBodyTemperatureHigh, Diff: 0, DiffPresent: true},
		},
		UnchangedQuantities: []string{ledger.NameBodyTemperatureLow},
	}
	err := accountEnds(cmp, ledger.BodyTemperatureNames())
	if err == nil || !strings.Contains(err.Error(), "有差值，却被写成不变") {
		t.Fatalf("NaN 差值应按非零处理: %v", err)
	}
}
