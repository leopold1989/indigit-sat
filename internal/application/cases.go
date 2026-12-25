package application

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

const (
	CaseHottest   = "hottest"
	CaseColdest   = "coldest"
	CaseUnpowered = "unpowered"

	caseHeadline = "indigit-sat apply-case"
)

// CaseFactorRecord 是命名工况里的一项已经授权的因素和它的假定值。
// Source 只能是 assumed。这不是新的物理量。
type CaseFactorRecord struct {
	Factor string
	Path   string
	Value  float64
	Unit   string
	Source string
}

// AnalysisCase 是由已授权因素组成的命名工况。
// 它不新增求解器，也不把多因素差值说成 SAT-REQ-005 的单因素结论。
type AnalysisCase struct {
	ID      string
	Label   string
	BaseID  string
	Note    string
	Factors []CaseFactorRecord
}

// AnalysisCases 返回三份内置工况的副本。调用方改返回值不会改预设。
func AnalysisCases() []AnalysisCase {
	out := make([]AnalysisCase, len(builtinCases))
	for i, item := range builtinCases {
		item.Factors = append([]CaseFactorRecord(nil), item.Factors...)
		out[i] = item
	}
	return out
}

// FormatCaseList 列出命名工况、所改因素和假定值。
// 这一列表不运行求解器。输出标记仍是 simulated，科学状态仍是 unverified。
func FormatCaseList() string {
	cases := AnalysisCases()
	var b []byte
	b = fmt.Appendf(b, "indigit-sat cases\n")
	b = fmt.Appendf(b, "scientific_status: %s\n", core.ScientificStatusUnverified)
	b = fmt.Appendf(b, "output_marking: %s\n", core.OutputMarkingSimulated)
	b = fmt.Appendf(b, "case_count: %d\n", len(cases))
	for _, item := range cases {
		b = fmt.Appendf(b, "case\t%s\t%s\t%s\n", item.ID, item.Label, item.BaseID)
		for _, factor := range item.Factors {
			b = fmt.Appendf(b, "case_factor\t%s\t%s\t%s\t%s\t%s\n", factor.Factor, factor.Path, formatAssumed(factor.Value), factor.Unit, factor.Source)
		}
		b = fmt.Appendf(b, "note: %s\n", item.Note)
	}
	return string(b)
}

// CompareAnalysisCase 把命名工况套到初态上，并与初态对照。
// 方案 A 是初态，方案 B 是套用后的派生方案。difference_class 是 named_case。
// 发表路径使用 DefaultPorts 的三份第一方内核。
func CompareAnalysisCase(base core.Scheme, baseHash, id string) (Comparison, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return Comparison{}, err
	}
	return CompareAnalysisCaseWithPorts(base, baseHash, id, ports)
}

// CompareAnalysisCaseWithPorts 用调用方给出的内核端口套用命名工况并对照。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份对照。
func CompareAnalysisCaseWithPorts(base core.Scheme, baseHash, id string, ports Ports) (Comparison, error) {
	if err := requirePorts(ports); err != nil {
		return Comparison{}, err
	}
	derived, spec, err := ApplyAnalysisCase(base, id)
	if err != nil {
		return Comparison{}, err
	}
	derivedHash, err := CanonicalSource(derived)
	if err != nil {
		return Comparison{}, err
	}
	baseResult, err := RunWithPorts(base, baseHash, ports)
	if err != nil {
		return Comparison{}, err
	}
	derivedResult, err := RunWithPorts(derived, derivedHash, ports)
	if err != nil {
		return Comparison{}, err
	}
	cmp, err := Compare(base, baseResult, derived, derivedResult)
	if err != nil {
		return Comparison{}, err
	}
	cmp.Headline = caseHeadline
	cmp.Class = ClassNamedCase
	cmp.SingleFactor = ""
	cmp.AnalysisCase = spec.ID
	cmp.AnalysisCaseLabel = spec.Label
	cmp.CaseBase = spec.BaseID
	cmp.CaseFactors = append([]CaseFactorRecord(nil), spec.Factors...)
	cmp.UnchangedQuantities = nil
	cmp.Notes = namedCaseNotes(spec, cmp.Notes)
	if err := publishCase(spec, base, derived, cmp); err != nil {
		return Comparison{}, err
	}
	return cmp, nil
}

// ApplyAnalysisCase 复制初态，只写入该工况列出的授权因素。
// 初态编号必须与工况声明的初态一致。来源保持 assumed，不改成 simulated。
func ApplyAnalysisCase(base core.Scheme, id string) (core.Scheme, AnalysisCase, error) {
	spec, err := analysisCase(id)
	if err != nil {
		return core.Scheme{}, AnalysisCase{}, err
	}
	if base.ID != spec.BaseID {
		return core.Scheme{}, AnalysisCase{}, inputErr("id", "工况 "+spec.ID+" 的初态必须是 "+spec.BaseID+"，得到 "+base.ID)
	}
	derived := cloneScheme(base)
	seen := map[string]bool{}
	for _, factor := range spec.Factors {
		if seen[factor.Factor] {
			return core.Scheme{}, AnalysisCase{}, inputErr(factor.Factor, "同一工况里重复")
		}
		seen[factor.Factor] = true
		if factor.Source != core.SourceAssumed {
			return core.Scheme{}, AnalysisCase{}, inputErr(factor.Factor, "工况假定值的来源必须是 assumed")
		}
		if err := applyCaseFactor(&derived, factor); err != nil {
			return core.Scheme{}, AnalysisCase{}, err
		}
	}
	derived.ID = base.ID + "-case-" + spec.ID
	derived.Name = spec.Label
	derived.Note = "从 " + base.ID + " 套用命名工况 " + spec.ID + "（" + spec.Label + "）。只改该工况列出的授权因素，假定值来源 assumed。这不是单因素结论。"
	if err := core.Validate(derived); err != nil {
		return core.Scheme{}, AnalysisCase{}, err
	}
	return derived, spec, nil
}

func analysisCase(id string) (AnalysisCase, error) {
	for _, item := range builtinCases {
		if item.ID == id {
			item.Factors = append([]CaseFactorRecord(nil), item.Factors...)
			return item, nil
		}
	}
	return AnalysisCase{}, inputErr("case", "未知工况 "+id)
}

func namedCaseNotes(spec AnalysisCase, existing []string) []string {
	notes := []string{spec.Note}
	for _, note := range existing {
		if len(note) >= 10 && (note[:10] == "scheme_a: " || note[:10] == "scheme_b: ") {
			notes = append(notes, note)
		}
	}
	return notes
}

func publishCase(spec AnalysisCase, base, derived core.Scheme, cmp Comparison) error {
	switch spec.ID {
	case CaseHottest:
		return requireTemperatureDirection(spec.ID, cmp, 1, ledger.TemperatureNames())
	case CaseColdest:
		return requireTemperatureDirection(spec.ID, cmp, -1, ledger.TemperatureNames())
	case CaseUnpowered:
		return requireUnpowered(base, derived, cmp)
	default:
		return inputErr("case", "未知工况 "+spec.ID)
	}
}

func requireTemperatureDirection(id string, cmp Comparison, sign int, names []string) error {
	for _, name := range names {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok {
			return fmt.Errorf("工况 %s 的 %s 没有可发表的差值", id, name)
		}
		if sign > 0 && diff < readableKelvin {
			return fmt.Errorf("工况 %s 没有把 %s 升高至少 1 K，差值 %.6f", id, name, diff)
		}
		if sign < 0 && diff > -readableKelvin {
			return fmt.Errorf("工况 %s 没有把 %s 降低至少 1 K，差值 %.6f", id, name, diff)
		}
	}
	return nil
}

func requireUnpowered(base, derived core.Scheme, cmp Comparison) error {
	duration, ok := markedPresent(cmp.A.Values, "eclipse_duration_s")
	if !ok || duration <= 0 {
		return fmt.Errorf("整轨断电的初态地影时长必须大于 0")
	}
	sunlit, ok := markedPresent(cmp.A.Values, "illumination_sunlit_fraction")
	if !ok || sunlit <= 0 || sunlit >= 1 {
		return fmt.Errorf("整轨断电的初态必须同时有日照和地影")
	}
	if derived.Assumptions.SunlitLoadW.Value != 0 || derived.Assumptions.EclipseLoadW.Value != 0 {
		return fmt.Errorf("整轨断电的两段负载必须是 0 W")
	}
	if base.Assumptions.SunlitLoadW.Value == 0 && base.Assumptions.EclipseLoadW.Value == 0 {
		return fmt.Errorf("整轨断电的初态负载已经是 0 W")
	}
	bus, ok := markedPresent(cmp.B.Auxiliary, "bus_load_w")
	if !ok || bus != 0 {
		return fmt.Errorf("整轨断电的合成 bus_load_w 不是 0")
	}
	generation, ok := quantityDiff("array_generation_w", cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
	if !ok || generation != 0 {
		return fmt.Errorf("整轨断电不应改动帆板发电")
	}
	want := []string{EclipseLoadPath, SunlitLoadPath}
	if !slices.Equal(cmp.Changed, want) {
		return fmt.Errorf("整轨断电只能改日照负载和地影负载，得到 %s", cmp.Changed)
	}
	if err := requireTemperatureDirection(CaseUnpowered, cmp, -1, ledger.BodyTemperatureNames()); err != nil {
		return err
	}
	for _, name := range ledger.ArrayTemperatureNames() {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !view.found {
			return fmt.Errorf("整轨断电缺少 %s", name)
		}
		if !view.aPresent && !view.bPresent {
			continue
		}
		if !view.diffPresent || view.diff != 0 {
			return fmt.Errorf("整轨断电不应改动 %s", name)
		}
	}
	return nil
}

func markedPresent(rows []Marked, name string) (float64, bool) {
	for _, row := range rows {
		if row.Name == name && row.Present {
			return row.Value, true
		}
	}
	return 0, false
}

func cloneScheme(base core.Scheme) core.Scheme {
	derived := base
	derived.Body.Faces = append([]core.BodyFace(nil), base.Body.Faces...)
	derived.SolarArrays = append([]core.SolarArray(nil), base.SolarArrays...)
	derived.Radiators = append([]core.Radiator(nil), base.Radiators...)
	if base.Launch != nil {
		launch := *base.Launch
		derived.Launch = &launch
	}
	if base.Assumptions.ConductanceNetwork != nil {
		network := *base.Assumptions.ConductanceNetwork
		network.Couplings = append([]core.ConductanceCoupling(nil), base.Assumptions.ConductanceNetwork.Couplings...)
		derived.Assumptions.ConductanceNetwork = &network
	}
	if base.Assumptions.RecordedBusLoadW != nil {
		recorded := *base.Assumptions.RecordedBusLoadW
		derived.Assumptions.RecordedBusLoadW = &recorded
	}
	return derived
}

func applyCaseFactor(s *core.Scheme, factor CaseFactorRecord) error {
	if !umath.Finite(factor.Value) {
		return inputErr(factor.Path, "必须是有限数")
	}
	switch factor.Factor {
	case FactorRadiatorArea:
		return setRadiatorWidth(s, factor)
	case FactorRadiatorEmissivity:
		return setRadiatorFloat(s, factor, func(r core.Radiator) float64 { return r.IREmissivity }, func(r *core.Radiator, v float64) { r.IREmissivity = v })
	case FactorRadiatorSolarAbsorptance:
		return setRadiatorFloat(s, factor, func(r core.Radiator) float64 { return r.SolarAbsorptance }, func(r *core.Radiator, v float64) { r.SolarAbsorptance = v })
	case FactorArrayArea:
		if factor.Unit != "m" || factor.Path != ArrayWidthPath {
			return inputErr(factor.Factor, "路径或单位与授权的帆板宽度不一致")
		}
		return setSharedArray(s, factor, func(a core.SolarArray) float64 { return a.WidthM }, func(a *core.SolarArray, v float64) { a.WidthM = v })
	case FactorArrayCellEfficiency:
		if factor.Unit != "1" || factor.Path != ArrayCellEfficiencyPath {
			return inputErr(factor.Factor, "路径或单位与授权的电池效率不一致")
		}
		return setSharedArray(s, factor, func(a core.SolarArray) float64 { return a.CellEfficiency }, func(a *core.SolarArray, v float64) { a.CellEfficiency = v })
	case FactorArrayPackingFactor:
		if factor.Unit != "1" || factor.Path != ArrayPackingFactorPath {
			return inputErr(factor.Factor, "路径或单位与授权的装填因子不一致")
		}
		return setSharedArray(s, factor, func(a core.SolarArray) float64 { return a.PackingFactor }, func(a *core.SolarArray, v float64) { a.PackingFactor = v })
	case FactorArraySolarAbsorptance:
		if factor.Unit != "1" || factor.Path != ArraySolarAbsorptancePath {
			return inputErr(factor.Factor, "路径或单位与授权的帆板太阳吸收率不一致")
		}
		return setSharedArray(s, factor, func(a core.SolarArray) float64 { return a.SolarAbsorptance }, func(a *core.SolarArray, v float64) { a.SolarAbsorptance = v })
	case FactorArraySubstrateSolarAbsorptance:
		if factor.Unit != "1" || factor.Path != ArraySubstrateSolarAbsorptancePath {
			return inputErr(factor.Factor, "路径或单位与授权的基板太阳吸收率不一致")
		}
		return setSharedArray(s, factor, func(a core.SolarArray) float64 { return a.SubstrateSolarAbsorptance }, func(a *core.SolarArray, v float64) { a.SubstrateSolarAbsorptance = v })
	case FactorAlbedo:
		if factor.Path != AlbedoPath {
			return inputErr(factor.Factor, "路径与授权的反照率不一致")
		}
		return setAssumedQuantity(factor.Path, &s.Assumptions.Albedo, factor)
	case FactorEarthIR:
		if factor.Path != EarthIRPath {
			return inputErr(factor.Factor, "路径与授权的地球红外不一致")
		}
		return setAssumedQuantity(factor.Path, &s.Assumptions.EarthIRWM2, factor)
	case FactorSunlitLoad:
		if factor.Path != SunlitLoadPath || factor.Unit != "W" {
			return inputErr(factor.Factor, "路径或单位与授权的日照负载不一致")
		}
		if err := setAssumedLoad(factor.Path, &s.Assumptions.SunlitLoadW.Value, s.Assumptions.SunlitLoadW.Unit, s.Assumptions.SunlitLoadW.Source, factor); err != nil {
			return err
		}
		s.Assumptions.SunlitLoadW.Note = "命名工况写入的日照区间负载，单位 W，来源 assumed。它与地影负载按已发表的日照分数合成轨道平均 bus_load_w。说明不参与分类。不是工作模式库。"
		return nil
	case FactorEclipseLoad:
		if factor.Path != EclipseLoadPath || factor.Unit != "W" {
			return inputErr(factor.Factor, "路径或单位与授权的地影负载不一致")
		}
		if err := setAssumedLoad(factor.Path, &s.Assumptions.EclipseLoadW.Value, s.Assumptions.EclipseLoadW.Unit, s.Assumptions.EclipseLoadW.Source, factor); err != nil {
			return err
		}
		s.Assumptions.EclipseLoadW.Note = "命名工况写入的地影区间负载，单位 W，来源 assumed。地影焦耳只使用它。它通过合成后的 bus_load_w 影响瓦特账。说明不参与分类。不是关机序列。"
		return nil
	default:
		return inputErr(factor.Factor, "不是已授权因素，不能写入命名工况")
	}
}

func setRadiatorWidth(s *core.Scheme, factor CaseFactorRecord) error {
	if factor.Unit != "m" || factor.Path != "radiators[0].width_m" {
		return inputErr(factor.Factor, "路径或单位与授权的散热面宽度不一致")
	}
	if len(s.Radiators) == 0 {
		return inputErr("radiators", "没有散热面")
	}
	rad := &s.Radiators[0]
	if rad.Source != core.SourceAssumed {
		return inputErr("radiators[0].source", "不是 assumed，不能写入工况假定值")
	}
	if rad.LengthUnit != "m" {
		return inputErr("radiators[0].length_unit", "必须是 m")
	}
	if rad.WidthM == factor.Value {
		return inputErr(factor.Path, "与初态相同")
	}
	rad.WidthM = factor.Value
	return nil
}

func setRadiatorFloat(s *core.Scheme, factor CaseFactorRecord, get func(core.Radiator) float64, set func(*core.Radiator, float64)) error {
	if factor.Unit != "1" {
		return inputErr(factor.Factor, "单位必须是 1")
	}
	if len(s.Radiators) == 0 {
		return inputErr("radiators", "没有散热面")
	}
	rad := &s.Radiators[0]
	if rad.Source != core.SourceAssumed {
		return inputErr("radiators[0].source", "不是 assumed，不能写入工况假定值")
	}
	if get(*rad) == factor.Value {
		return inputErr(factor.Path, "与初态相同")
	}
	set(rad, factor.Value)
	return nil
}

func setSharedArray(s *core.Scheme, factor CaseFactorRecord, get func(core.SolarArray) float64, set func(*core.SolarArray, float64)) error {
	if len(s.SolarArrays) == 0 {
		return inputErr("solar_arrays", "没有帆板")
	}
	first := get(s.SolarArrays[0])
	for i, wing := range s.SolarArrays {
		path := fmt.Sprintf("solar_arrays[%d]", i)
		if wing.Source != core.SourceAssumed {
			return inputErr(path+".source", "不是 assumed，不能写入工况假定值")
		}
		if wing.LengthUnit != "m" {
			return inputErr(path+".length_unit", "必须是 m")
		}
		if get(wing) != first {
			return inputErr(factor.Path, "各翼不相同，不能写成一个共同假定值")
		}
	}
	if first == factor.Value {
		return inputErr(factor.Path, "与初态相同")
	}
	for i := range s.SolarArrays {
		set(&s.SolarArrays[i], factor.Value)
	}
	return nil
}

func setAssumedQuantity(path string, q *core.Quantity, factor CaseFactorRecord) error {
	if q.Source != core.SourceAssumed {
		return inputErr(path, "来源不是 assumed，不能写入工况假定值")
	}
	if q.Unit != factor.Unit {
		return inputErr(path, "单位与工况不一致")
	}
	if q.Value == factor.Value {
		return inputErr(path, "与初态相同")
	}
	q.Value = factor.Value
	return nil
}

func setAssumedLoad(path string, value *float64, unit, source string, factor CaseFactorRecord) error {
	q := core.Quantity{Value: *value, Unit: unit, Source: source}
	if err := setAssumedQuantity(path, &q, factor); err != nil {
		return err
	}
	*value = q.Value
	return nil
}

func formatAssumed(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func inputErr(path, reason string) error {
	return &core.InputError{Path: path, Reason: reason}
}

const (
	hottestNote   = "命名工况 hottest（最热）。初态必须是 scheme-a。假定值全部来源 assumed，只改已经授权的因素：第一块散热面红外发射率 0.5、宽度 0.25 m、太阳吸收率 0.6；各翼共同宽度 0.8 m、电池效率 0.2、太阳吸收率 1、基板太阳吸收率 0.9；地球反照率 0.5；地球红外 300 W/m2；日照负载 60 W。不改高度、LTAN、赤纬、姿态、帆板指向、装填因子、地影负载和蓄电池。方案 A 在当前圆柱本影里地影时长为 0，地影负载不会进入合成 bus_load_w，也不会进入地影焦耳，所以这一工况不改它。不改装填因子：这些吸收率与效率下，电池区热系数是 solar_absorptance*(1-cell_efficiency)=1*(1-0.2)=0.8，基板太阳吸收率 0.9 高于它，降低装填因子会升温，这与默认系数下装填因子下降则降温的已发表对照方向相反，因此不放进这一工况。直射残差仍是 solar_absorptance*(1-cell_efficiency)*packing_factor 加上 substrate_solar_absorptance*(1-packing_factor)。发电不乘太阳吸收率。反照仍用整面太阳吸收率，不拆分。这不是单因素结论，也不是新的热求解器。文献只用来对照最热、最冷、断电的分法，不是已接受的科学输入。输出标记 simulated，科学状态 unverified。"
	coldestNote   = "命名工况 coldest（最冷）。初态必须是 scheme-a。假定值全部来源 assumed：第一块散热面红外发射率 0.95、宽度 1 m、太阳吸收率 0.05；各翼共同宽度 0.2 m、电池效率 0.4、装填因子 0.7、太阳吸收率 0.6、基板太阳吸收率 0.2；地球反照率 0.1；地球红外 100 W/m2。不改高度、LTAN、赤纬、姿态、帆板指向、两段负载和蓄电池，因此地影时长仍是 0。这一工况的电池区热系数是 0.6*(1-0.4)=0.36，基板太阳吸收率 0.2 仍低于它，所以装填因子从 0.9 降到 0.7 是降温方向，与默认基板吸收率低于电池区热系数时的已发表对照同号。直射残差公式不变。发电不乘太阳吸收率。反照仍用整面太阳吸收率，不拆分。这不是单因素结论，也不是新的热求解器。文献只用来对照工况分法，不是已接受的科学输入。输出标记 simulated，科学状态 unverified。"
	unpoweredNote = "命名工况 unpowered（整轨断电，亦即整轨未上电）。初态必须是 scheme-b。方案 A 在当前圆柱本影里地影时长为 0，整轨里的地影段看不见，所以不用它做初态，也不改高度或 LTAN 去制造地影。只把日照负载和地影负载都设为假定的 0 W。没有授权因素可以关掉帆板发电，所以发电仍按入射计算，这一差值应为 0。合成的 bus_load_w 因此为 0，标记 simulated。电热残差仍把这一合成负载加进每个样本的热流，温度包络会跟着下降；这不是新的热项。这不是单因素结论，也不是关机序列，也不是工作模式库，也不是新的功率求解器。地影焦耳仍只使用地影负载。输出标记 simulated，科学状态 unverified。"
)

var builtinCases = []AnalysisCase{
	{
		ID:     CaseHottest,
		Label:  "最热",
		BaseID: "scheme-a",
		Note:   hottestNote,
		Factors: []CaseFactorRecord{
			{Factor: FactorRadiatorEmissivity, Path: RadiatorEmissivityPath, Value: 0.5, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorRadiatorArea, Path: "radiators[0].width_m", Value: 0.25, Unit: "m", Source: core.SourceAssumed},
			{Factor: FactorRadiatorSolarAbsorptance, Path: RadiatorSolarAbsorptancePath, Value: 0.6, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorArrayArea, Path: ArrayWidthPath, Value: 0.8, Unit: "m", Source: core.SourceAssumed},
			{Factor: FactorArrayCellEfficiency, Path: ArrayCellEfficiencyPath, Value: 0.2, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorArraySolarAbsorptance, Path: ArraySolarAbsorptancePath, Value: 1, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorArraySubstrateSolarAbsorptance, Path: ArraySubstrateSolarAbsorptancePath, Value: 0.9, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorAlbedo, Path: AlbedoPath, Value: 0.5, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorEarthIR, Path: EarthIRPath, Value: 300, Unit: "W/m2", Source: core.SourceAssumed},
			{Factor: FactorSunlitLoad, Path: SunlitLoadPath, Value: 60, Unit: "W", Source: core.SourceAssumed},
		},
	},
	{
		ID:     CaseColdest,
		Label:  "最冷",
		BaseID: "scheme-a",
		Note:   coldestNote,
		Factors: []CaseFactorRecord{
			{Factor: FactorRadiatorEmissivity, Path: RadiatorEmissivityPath, Value: 0.95, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorRadiatorArea, Path: "radiators[0].width_m", Value: 1, Unit: "m", Source: core.SourceAssumed},
			{Factor: FactorRadiatorSolarAbsorptance, Path: RadiatorSolarAbsorptancePath, Value: 0.05, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorArrayArea, Path: ArrayWidthPath, Value: 0.2, Unit: "m", Source: core.SourceAssumed},
			{Factor: FactorArrayCellEfficiency, Path: ArrayCellEfficiencyPath, Value: 0.4, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorArrayPackingFactor, Path: ArrayPackingFactorPath, Value: 0.7, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorArraySolarAbsorptance, Path: ArraySolarAbsorptancePath, Value: 0.6, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorArraySubstrateSolarAbsorptance, Path: ArraySubstrateSolarAbsorptancePath, Value: 0.2, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorAlbedo, Path: AlbedoPath, Value: 0.1, Unit: "1", Source: core.SourceAssumed},
			{Factor: FactorEarthIR, Path: EarthIRPath, Value: 100, Unit: "W/m2", Source: core.SourceAssumed},
		},
	},
	{
		ID:     CaseUnpowered,
		Label:  "整轨断电",
		BaseID: "scheme-b",
		Note:   unpoweredNote,
		Factors: []CaseFactorRecord{
			{Factor: FactorSunlitLoad, Path: SunlitLoadPath, Value: 0, Unit: "W", Source: core.SourceAssumed},
			{Factor: FactorEclipseLoad, Path: EclipseLoadPath, Value: 0, Unit: "W", Source: core.SourceAssumed},
		},
	},
}
