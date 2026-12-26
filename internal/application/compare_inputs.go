package application

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func changedInputs(a, b core.Scheme) ([]string, error) {
	left, err := leaves(a)
	if err != nil {
		return nil, err
	}
	right, err := leaves(b)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var changed []string
	for key, value := range left {
		if ignoreInput(key) {
			continue
		}
		if right[key] != value {
			changed = append(changed, key)
			seen[key] = true
		}
	}
	for key := range right {
		if ignoreInput(key) || seen[key] {
			continue
		}
		if _, ok := left[key]; !ok {
			changed = append(changed, key)
		}
	}
	sort.Strings(changed)
	return changed, nil
}

// unchangedStay 是单因素对照里 unchanged_quantities 的候选名单。
// requireZero 只用于散热面积：七项发电、功率裕度和地影焦耳必须有数且差值为 0，
// 然后再收录差值为 0 的温度端。其余因素只收录两侧都有数且差值为 0 的候选。
type unchangedStay struct {
	names       []string
	requireZero bool
}

var (
	generationStayPrefix = []string{
		"array_generation_w",
		"generated_power_w",
		"power_margin_w",
	}
	opticalAndTempStayNames = append(append([]string{}, opticalStayNames...),
		ledger.NameBodyTemperatureLow,
		ledger.NameBodyTemperatureHigh,
		ledger.NameArrayTemperatureLow,
		ledger.NameArrayTemperatureHigh,
	)
	bodyRadiatorStayNames = append(append([]string{}, opticalStayNames...),
		ledger.NameArrayTemperatureLow,
		ledger.NameArrayTemperatureHigh,
	)
	batteryStayNames = []string{
		"array_generation_w",
		"generated_power_w",
		"power_margin_w",
		ledger.NameBodyTemperatureLow,
		ledger.NameBodyTemperatureHigh,
		ledger.NameArrayTemperatureLow,
		ledger.NameArrayTemperatureHigh,
		"eclipse_load_energy_j",
		"eclipse_generation_energy_j",
	}
	eclipseLoadStayNames = []string{
		"array_generation_w",
		"generated_power_w",
		"power_margin_w",
		ledger.NameBodyTemperatureLow,
		ledger.NameBodyTemperatureHigh,
		ledger.NameArrayTemperatureLow,
		ledger.NameArrayTemperatureHigh,
		"eclipse_generation_energy_j",
		"battery_usable_energy_j",
	}
	declinationStayNames = append(append([]string{}, generationStayPrefix...),
		ledger.NameBodyTemperatureLow,
		ledger.NameBodyTemperatureHigh,
		ledger.NameArrayTemperatureLow,
		ledger.NameArrayTemperatureHigh,
		"eclipse_load_energy_j",
		"eclipse_generation_energy_j",
		"battery_usable_energy_j",
		"eclipse_energy_margin_j",
	)
	sunlitStayNames = []string{
		"array_generation_w",
		"generated_power_w",
		"eclipse_load_energy_j",
		"eclipse_generation_energy_j",
		"battery_usable_energy_j",
		"eclipse_energy_margin_j",
		ledger.NameBodyTemperatureLow,
		ledger.NameBodyTemperatureHigh,
		ledger.NameArrayTemperatureLow,
		ledger.NameArrayTemperatureHigh,
	}
	packingStayNames = []string{
		ledger.NameBodyTemperatureLow,
		ledger.NameBodyTemperatureHigh,
		ledger.NameArrayTemperatureLow,
		ledger.NameArrayTemperatureHigh,
		"eclipse_load_energy_j",
		"eclipse_generation_energy_j",
		"battery_usable_energy_j",
		"eclipse_energy_margin_j",
	}
)

// unchangedByPath 按对照路径给出候选名单。高度、地方时、姿态、帆板指向和蓄电池容量不写不变的量。
var unchangedByPath = map[string]unchangedStay{
	"radiators[0].width_m":               {names: opticalStayNames, requireZero: true},
	RadiatorEmissivityPath:               {names: opticalAndTempStayNames},
	RadiatorSolarAbsorptancePath:         {names: opticalAndTempStayNames},
	ArrayWidthPath:                       {names: packingStayNames},
	ArrayCellEfficiencyPath:              {names: packingStayNames},
	ArrayEfficiencyTemperatureCoeffPath:  {names: packingStayNames},
	IamB0Path:                            {names: packingStayNames},
	EOLDegradationPath:                   {names: packingStayNames},
	LineLossFractionPath:                 {names: packingStayNames},
	DesignMarginFractionPath:             {names: packingStayNames},
	BodyRadiatorConductancePath:          {names: bodyRadiatorStayNames},
	ArrayBodyConductancePath:             {names: opticalAndTempStayNames},
	ArrayPackingFactorPath:               {names: packingStayNames},
	ArraySolarAbsorptancePath:            {names: declinationStayNames},
	ArraySubstrateSolarAbsorptancePath:   {names: declinationStayNames},
	ArrayIREmissivityPath:                {names: opticalAndTempStayNames},
	BodyIREmissivityPath:                 {names: opticalAndTempStayNames},
	BodySolarAbsorptancePath:             {names: opticalAndTempStayNames},
	BatteryUsableFractionPath:            {names: batteryStayNames},
	BatteryChargeDischargeEfficiencyPath: {names: batteryStayNames},
	EclipseLoadPath:                      {names: eclipseLoadStayNames},
	SunlitLoadPath:                       {names: sunlitStayNames},
	SolarDeclinationPath:                 {names: declinationStayNames},
	AlbedoPath:                           {names: opticalAndTempStayNames},
	EarthIRPath:                          {names: opticalAndTempStayNames},
}

func unchangedQuantitiesFor(path string, rows, aux []Row, book []LedgerRow, eclipse []EclipseRow) ([]string, error) {
	spec, ok := unchangedByPath[path]
	if !ok {
		return nil, nil
	}
	if spec.requireZero {
		for _, name := range spec.names {
			diff, present := quantityDiff(name, rows, aux, book, eclipse)
			if !present {
				return nil, fmt.Errorf("缺少应保持不变的量 %s", name)
			}
			if diff != 0 {
				return nil, fmt.Errorf("散热面积改变了不该随面积变化的量 %s", name)
			}
		}
		temps, err := numericZeros(ledger.TemperatureNames(), rows, aux, book, eclipse)
		if err != nil {
			return nil, err
		}
		return append(append([]string{}, spec.names...), temps...), nil
	}
	return numericZeros(spec.names, rows, aux, book, eclipse)
}

// unchangedRadiatorEmissivityQuantities 与散热太阳吸收率使用同一张候选名单，顺序相同。
// 有差值的量留在对照表里，不写进 unchanged_quantities。
func unchangedRadiatorEmissivityQuantities(rows, aux []Row, book []LedgerRow, eclipse []EclipseRow) ([]string, error) {
	return unchangedQuantitiesFor(RadiatorEmissivityPath, rows, aux, book, eclipse)
}

// unchangedRadiatorSolarAbsorptanceQuantities 只收录差值为 0 的发电、功率裕度、地影焦耳和温度包络端。
// 有差值的温度端留在对照表里，不写进 unchanged_quantities。
func unchangedRadiatorSolarAbsorptanceQuantities(rows, aux []Row, book []LedgerRow, eclipse []EclipseRow) ([]string, error) {
	return unchangedQuantitiesFor(RadiatorSolarAbsorptancePath, rows, aux, book, eclipse)
}

type quantityView struct {
	aPresent    bool
	bPresent    bool
	diff        float64
	diffPresent bool
	found       bool
}

func viewQuantity(name string, rows, aux []Row, book []LedgerRow, eclipse []EclipseRow) quantityView {
	for _, row := range rows {
		if row.Name == name {
			return quantityView{aPresent: row.APresent, bPresent: row.BPresent, diff: row.Diff, diffPresent: row.DiffPresent, found: true}
		}
	}
	for _, row := range aux {
		if row.Name == name {
			return quantityView{aPresent: row.APresent, bPresent: row.BPresent, diff: row.Diff, diffPresent: row.DiffPresent, found: true}
		}
	}
	for _, row := range book {
		if row.Name == name {
			return quantityView{aPresent: row.APresent, bPresent: row.BPresent, diff: row.Diff, diffPresent: row.DiffPresent, found: true}
		}
	}
	for _, row := range eclipse {
		if row.Name == name {
			return quantityView{aPresent: row.APresent, bPresent: row.BPresent, diff: row.Diff, diffPresent: row.DiffPresent, found: true}
		}
	}
	return quantityView{}
}

// numericZeros 收录两侧都有数且差值为 0 的量。
// 两侧都缺失或只有一侧有数时不收录，也不把缺值当成 0 K。
func numericZeros(names []string, rows, aux []Row, book []LedgerRow, eclipse []EclipseRow) ([]string, error) {
	var unchanged []string
	for _, name := range names {
		view := viewQuantity(name, rows, aux, book, eclipse)
		if !view.found {
			return nil, fmt.Errorf("缺少 %s", name)
		}
		if view.diffPresent && view.diff == 0 {
			unchanged = append(unchanged, name)
		}
	}
	return unchanged, nil
}

func quantityDiff(name string, rows, aux []Row, book []LedgerRow, eclipse []EclipseRow) (float64, bool) {
	view := viewQuantity(name, rows, aux, book, eclipse)
	if !view.found || !view.diffPresent {
		return 0, false
	}
	return view.diff, true
}

func ignoreInput(path string) bool {
	return path == "id" || path == "name" || path == "note" || strings.HasSuffix(path, ".note")
}

func leaves(s core.Scheme) (map[string]string, error) {
	raw, err := core.Canonical(s)
	if err != nil {
		return nil, err
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	out := make(map[string]string, 128)
	flatten("", value, out)
	return out, nil
}

func flatten(prefix string, value any, out map[string]string) {
	path := make([]byte, 0, 128)
	path = append(path, prefix...)
	flattenPath(path, value, out)
}

func flattenPath(path []byte, value any, out map[string]string) []byte {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			n := len(path)
			if n > 0 {
				path = append(path, '.')
			}
			path = append(path, key...)
			path = flattenPath(path, child, out)
			path = path[:n]
		}
	case []any:
		for i, child := range typed {
			n := len(path)
			path = append(path, '[')
			path = strconv.AppendInt(path, int64(i), 10)
			path = append(path, ']')
			path = flattenPath(path, child, out)
			path = path[:n]
		}
	case float64:
		out[string(path)] = strconv.FormatFloat(typed, 'g', -1, 64)
	case string:
		out[string(path)] = typed
	case bool:
		out[string(path)] = strconv.FormatBool(typed)
	case nil:
		out[string(path)] = "null"
	default:
		out[string(path)] = fmt.Sprint(typed)
	}
	return path
}
