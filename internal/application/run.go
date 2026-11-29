// Package application 冻结方案、运行未验证估算，并比较两个方案。
//
// 科学状态保持 unverified。计算量标记为 simulated。
package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/attitude"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
	"github.com/leopold1989/indigit-sat/internal/models/power"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

// Marked 是一行可打印的量。Present 为 false 时不得把 Value 当成结果。
type Marked struct {
	Name    string
	Unit    string
	Marking string
	Value   float64
	Present bool
}

// DomainLine 是一个参与模型写下的适用域。它不是领域评审通过。
type DomainLine struct {
	Model string
	Text  string
}

// RefinementRow 是同一方案在两个样本数下的绝对差。
// 这是一轨上的时间细化证据，不是精度门。
type RefinementRow struct {
	Name         string
	Unit         string
	BaseSamples  int
	FineSamples  int
	Base         float64
	Fine         float64
	AbsDelta     float64
	BasePresent  bool
	FinePresent  bool
	DeltaPresent bool
}

// Result 是一次已跑完的估算。ScientificStatus 不是验收通过。
// 失败时调用方得到的是零值，而不是带部分账本的结果。
type Result struct {
	SchemeID          string
	FrozenIdentity    string
	SourceSHA256      string
	ScientificStatus  string
	OutputMarking     string
	NodeKind          string
	ModelID           string
	Values            []Marked
	Auxiliary         []Marked
	Notes             []string
	SamplesPerOrbit   int
	RefinementSamples int
	SampleSpan        string
	SampleFormula     string
	SampleTimesSHA256 string
	SamplePsiFirst    float64
	SamplePsiLast     float64
	SampleTimes       []float64
	Domains           []DomainLine
	Ledger            ledger.Ledger
	Eclipse           battery.Balance
	Refinement        []RefinementRow
}

// Run 校验方案并计算对照量、账本和时间细化。任一步失败都不返回可发布的结果。
func Run(s core.Scheme, sourceSHA256 string) (Result, error) {
	if len(sourceSHA256) != 64 {
		return Result{}, fmt.Errorf("缺少源文件 SHA-256")
	}
	if err := core.Validate(s); err != nil {
		return Result{}, err
	}
	identity, _, err := core.Identity(s)
	if err != nil {
		return Result{}, err
	}
	model, err := geometry.Build(s)
	if err != nil {
		return Result{}, err
	}
	est, err := estimateOf(s)
	if err != nil {
		return Result{}, err
	}
	_, heat, ledgerPort, err := authoritativeKernels()
	if err != nil {
		return Result{}, err
	}
	baseGrid, err := environment.SampleGrid(environment.SamplesPerOrbit)
	if err != nil {
		return Result{}, err
	}
	fineN := environment.RefinementSamplesPerOrbit
	if fineN <= baseGrid.Count {
		return Result{}, fmt.Errorf("时间细化的样本数必须多于发表样本")
	}
	solar := s.Assumptions.SolarConstantWM2.Value
	load, err := resolveBusLoad(s, est.SunlitFraction)
	if err != nil {
		return Result{}, err
	}
	eclipseLoad := s.Assumptions.EclipseLoadW.Value
	sunlitLoad := s.Assumptions.SunlitLoadW.Value
	surfaces, err := attitude.Express(model.Surfaces, s.Assumptions.AttitudeMode.Mode)
	if err != nil {
		return Result{}, err
	}
	pointing := s.Assumptions.ArrayPointing.Mode
	coeff, err := power.SharedEfficiencyTemperatureCoeff(surfaces)
	if err != nil {
		return Result{}, err
	}
	arrayBody, conductance, arrayRadiator, err := core.EffectiveConductances(s.Assumptions)
	if err != nil {
		return Result{}, err
	}
	baseHeat := thermal.Request{
		Surfaces:          surfaces,
		Estimate:          est,
		Solar:             solar,
		Albedo:            s.Assumptions.Albedo.Value,
		EarthIR:           s.Assumptions.EarthIRWM2.Value,
		BusLoad:           load,
		Samples:           baseGrid.Count,
		Pointing:          pointing,
		ArrayBodyWPerK:    arrayBody,
		BodyRadiatorWPerK: conductance,
	}
	fineHeat := baseHeat
	fineHeat.Samples = fineN
	var generated, fineGenerated float64
	if coeff == 0 {
		// 系数为 0 时不读取温度，与端口加入之前相同。
		generated, err = power.OrbitAverageWattsN(surfaces, est, solar, baseGrid.Count, pointing)
		if err != nil {
			return Result{}, err
		}
		fineGenerated, err = power.OrbitAverageWattsN(surfaces, est, solar, fineN, pointing)
		if err != nil {
			return Result{}, err
		}
	} else if arrayRadiator > 0 {
		// 一次电修正：所读温度是该样本上网络求解后的帆板节点。
		// 修正后的效率仍不写回直射残差，也不再解一次温度。
		baseTemps, err := thermal.NetworkArraySampleTemperatures(surfaces, est, solar, s.Assumptions.Albedo.Value, s.Assumptions.EarthIRWM2.Value, load, baseGrid.Count, pointing, arrayBody, conductance, arrayRadiator)
		if err != nil {
			return Result{}, err
		}
		generated, err = power.OrbitAverageCorrectedN(surfaces, est, solar, baseGrid.Count, pointing, arrayNodeSamples(baseTemps))
		if err != nil {
			return Result{}, err
		}
		fineTemps, err := thermal.NetworkArraySampleTemperatures(surfaces, est, solar, s.Assumptions.Albedo.Value, s.Assumptions.EarthIRWM2.Value, load, fineN, pointing, arrayBody, conductance, arrayRadiator)
		if err != nil {
			return Result{}, err
		}
		fineGenerated, err = power.OrbitAverageCorrectedN(surfaces, est, solar, fineN, pointing, arrayNodeSamples(fineTemps))
		if err != nil {
			return Result{}, err
		}
	} else {
		// 一次电修正：温度来自常效率残差，不把修正后的效率写回热账，也不再解温度。
		// 帆板到本体导热为 0 时，所读温度仍是孤立帆板节点。
		// 导热为正时，所读温度是该样本上耦合后的帆板节点。
		baseTemps, err := heat.ArraySamples(baseHeat)
		if err != nil {
			return Result{}, err
		}
		generated, err = power.OrbitAverageCorrectedN(surfaces, est, solar, baseGrid.Count, pointing, arrayNodeSamples(baseTemps))
		if err != nil {
			return Result{}, err
		}
		fineTemps, err := heat.ArraySamples(fineHeat)
		if err != nil {
			return Result{}, err
		}
		fineGenerated, err = power.OrbitAverageCorrectedN(surfaces, est, solar, fineN, pointing, arrayNodeSamples(fineTemps))
		if err != nil {
			return Result{}, err
		}
	}
	var nodes thermal.Nodes
	var fineNodes thermal.Nodes
	if arrayRadiator > 0 {
		nodes, err = thermal.SteadyNetwork(surfaces, est, solar, s.Assumptions.Albedo.Value, s.Assumptions.EarthIRWM2.Value, load, baseGrid.Count, pointing, arrayBody, conductance, arrayRadiator)
		if err != nil {
			return Result{}, err
		}
		fineNodes, err = thermal.SteadyNetwork(surfaces, est, solar, s.Assumptions.Albedo.Value, s.Assumptions.EarthIRWM2.Value, load, fineN, pointing, arrayBody, conductance, arrayRadiator)
		if err != nil {
			return Result{}, err
		}
	} else {
		nodes, err = heat.Steady(baseHeat)
		if err != nil {
			return Result{}, err
		}
		fineNodes, err = heat.Steady(fineHeat)
		if err != nil {
			return Result{}, err
		}
	}
	baseEclipse, err := environment.SampledEclipseFraction(est.EclipseHalfAngleRad, baseGrid.Count)
	if err != nil {
		return Result{}, err
	}
	fineEclipse, err := environment.SampledEclipseFraction(est.EclipseHalfAngleRad, fineN)
	if err != nil {
		return Result{}, err
	}
	eclipseDuration := est.EclipseFraction * est.PeriodS
	if !umath.Finite(generated) || !umath.Finite(fineGenerated) || !umath.Finite(est.PeriodS) || !umath.Finite(est.SunlitFraction) || !umath.Finite(eclipseDuration) || !umath.Finite(baseEclipse) || !umath.Finite(fineEclipse) {
		return Result{}, fmt.Errorf("估算没有得到有限数")
	}
	book, err := ledgerPort.Compose(ledger.Inputs{
		SunlitFraction:                 est.SunlitFraction,
		EclipseDurationS:               eclipseDuration,
		ArrayGenerationW:               generated,
		BusLoadW:                       load,
		BodyTemperatureLowK:            nodes.Body.LowK,
		BodyTemperatureHighK:           nodes.Body.HighK,
		BodyTemperatureLowPresent:      nodes.Body.LowPresent,
		BodyTemperatureHighPresent:     nodes.Body.HighPresent,
		ArrayTemperatureLowK:           nodes.Array.LowK,
		ArrayTemperatureHighK:          nodes.Array.HighK,
		ArrayTemperatureLowPresent:     nodes.Array.LowPresent,
		ArrayTemperatureHighPresent:    nodes.Array.HighPresent,
		RadiatorNode:                   nodes.RadiatorNode,
		RadiatorTemperatureLowK:        nodes.Radiator.LowK,
		RadiatorTemperatureHighK:       nodes.Radiator.HighK,
		RadiatorTemperatureLowPresent:  nodes.Radiator.LowPresent,
		RadiatorTemperatureHighPresent: nodes.Radiator.HighPresent,
	})
	if err != nil {
		return Result{}, err
	}
	generationJ, err := power.EclipseGenerationEnergyJ(surfaces, est, solar, baseGrid.Count, pointing, eclipseDuration)
	if err != nil {
		return Result{}, err
	}
	eclipse, err := battery.Evaluate(eclipseLoad, eclipseDuration, generationJ, s.Assumptions.Battery.EnergyCapacityJ.Value, s.Assumptions.Battery.UsableFraction.Value, s.Assumptions.Battery.ChargeDischargeEfficiency.Value)
	if err != nil {
		return Result{}, err
	}
	if err := joulesStayOutOfWatts(book, eclipse); err != nil {
		return Result{}, err
	}
	fineMargin := fineGenerated - load
	if !umath.Finite(fineMargin) {
		return Result{}, fmt.Errorf("细化后的功率裕度不是有限数")
	}
	refinement, err := refinementRows(baseGrid.Count, fineN, baseEclipse, fineEclipse, generated, fineGenerated, book.PowerTotalW, fineMargin, nodes, fineNodes)
	if err != nil {
		return Result{}, err
	}
	domains, err := domains()
	if err != nil {
		return Result{}, err
	}

	values := []Marked{
		{Name: "orbit_altitude_m", Unit: "m", Marking: s.Orbit.AltitudeM.Source, Value: s.Orbit.AltitudeM.Value, Present: true},
		{Name: "nodal_local_time_h", Unit: "h", Marking: s.Orbit.NodalLocalTimeH.NodeKind, Value: s.Orbit.NodalLocalTimeH.Value, Present: true},
		{Name: "illumination_sunlit_fraction", Unit: "1", Marking: core.OutputMarkingSimulated, Value: est.SunlitFraction, Present: true},
		{Name: "eclipse_duration_s", Unit: "s", Marking: core.OutputMarkingSimulated, Value: eclipseDuration, Present: true},
		{Name: "power_margin_w", Unit: "W", Marking: core.OutputMarkingSimulated, Value: book.PowerTotalW, Present: true},
		{Name: ledger.NameBodyTemperatureLow, Unit: "K", Marking: core.OutputMarkingSimulated, Value: nodes.Body.LowK, Present: nodes.Body.LowPresent},
		{Name: ledger.NameBodyTemperatureHigh, Unit: "K", Marking: core.OutputMarkingSimulated, Value: nodes.Body.HighK, Present: nodes.Body.HighPresent},
		{Name: ledger.NameArrayTemperatureLow, Unit: "K", Marking: core.OutputMarkingSimulated, Value: nodes.Array.LowK, Present: nodes.Array.LowPresent},
		{Name: ledger.NameArrayTemperatureHigh, Unit: "K", Marking: core.OutputMarkingSimulated, Value: nodes.Array.HighK, Present: nodes.Array.HighPresent},
	}
	if nodes.RadiatorNode {
		values = append(values,
			Marked{Name: ledger.NameRadiatorTemperatureLow, Unit: "K", Marking: core.OutputMarkingSimulated, Value: nodes.Radiator.LowK, Present: nodes.Radiator.LowPresent},
			Marked{Name: ledger.NameRadiatorTemperatureHigh, Unit: "K", Marking: core.OutputMarkingSimulated, Value: nodes.Radiator.HighK, Present: nodes.Radiator.HighPresent},
		)
	}
	auxiliary := []Marked{
		{Name: "orbit_period_s", Unit: "s", Marking: core.OutputMarkingSimulated, Value: est.PeriodS, Present: true},
		{Name: "inclination_rad", Unit: "rad", Marking: core.OutputMarkingSimulated, Value: est.InclinationRad, Present: true},
		{Name: "beta_rad", Unit: "rad", Marking: core.OutputMarkingSimulated, Value: est.BetaRad, Present: true},
		{Name: "eclipse_fraction", Unit: "1", Marking: core.OutputMarkingSimulated, Value: est.EclipseFraction, Present: true},
		{Name: "generated_power_w", Unit: "W", Marking: core.OutputMarkingSimulated, Value: generated, Present: true},
		{Name: "sunlit_load_w", Unit: "W", Marking: s.Assumptions.SunlitLoadW.Source, Value: sunlitLoad, Present: true},
		{Name: "bus_load_w", Unit: "W", Marking: core.OutputMarkingSimulated, Value: load, Present: true},
		{Name: "eclipse_load_w", Unit: "W", Marking: s.Assumptions.EclipseLoadW.Source, Value: eclipseLoad, Present: true},
		{Name: "battery_energy_capacity_j", Unit: "J", Marking: s.Assumptions.Battery.EnergyCapacityJ.Source, Value: s.Assumptions.Battery.EnergyCapacityJ.Value, Present: true},
		{Name: "battery_usable_fraction", Unit: "1", Marking: s.Assumptions.Battery.UsableFraction.Source, Value: s.Assumptions.Battery.UsableFraction.Value, Present: true},
		{Name: "battery_charge_discharge_efficiency", Unit: "1", Marking: s.Assumptions.Battery.ChargeDischargeEfficiency.Source, Value: s.Assumptions.Battery.ChargeDischargeEfficiency.Value, Present: true},
	}
	modeNote, err := attitude.Summary(s.Assumptions.AttitudeMode.Mode)
	if err != nil {
		return Result{}, err
	}
	pointNote, err := arraypoint.Summary(pointing)
	if err != nil {
		return Result{}, err
	}
	verdictNote, err := battery.VerdictNote(eclipse.Verdict)
	if err != nil {
		return Result{}, err
	}
	notes := []string{
		modeNote + "来源类别是 " + s.Assumptions.AttitudeMode.Source + "。",
		pointNote + "来源类别是 " + s.Assumptions.ArrayPointing.Source + "。",
		verdictNote,
	}
	if !nodes.Body.LowPresent || !nodes.Body.HighPresent || !nodes.Array.LowPresent || !nodes.Array.HighPresent || (nodes.RadiatorNode && (!nodes.Radiator.LowPresent || !nodes.Radiator.HighPresent)) {
		notes = append(notes, "温度包络有缺失。没有把缺值写成 0 K。")
	}
	if arrayRadiator > 0 {
		notes = append(notes, "已发表线性导热网络。节点只是帆板、本体和散热面。每条导体是 Q = G (T_i - T_j)，单位 W，G 的单位是 W/K。没有视角系数，也没有辐射导体。输出标记 simulated，科学状态 unverified。缺温度不写成 0 K。")
	} else if arrayBody > 0 && nodes.RadiatorNode {
		notes = append(notes, "三个稳态节点：帆板、本体、散热面。帆板到本体是 Q = G (T_array - T_body)，本体到散热面是 Q = G (T_body - T_radiator)。没有视角系数，也没有辐射导体。输出标记 simulated，科学状态 unverified。缺温度不写成 0 K。")
	} else if arrayBody > 0 {
		notes = append(notes, "帆板节点与本体节点按 Q = G (T_array - T_body) 耦合。散热面仍留在本体节点。没有视角系数，也没有辐射导体。输出标记 simulated，科学状态 unverified。缺温度不写成 0 K。")
	} else if nodes.RadiatorNode {
		notes = append(notes, "散热面是第三个稳态节点 radiator_node。它与本体节点之间只有假定线性导热，没有视角系数。帆板节点仍不交换热量。输出标记 simulated，科学状态 unverified。缺温度不写成 0 K。")
	}
	return Result{
		SchemeID:          s.ID,
		FrozenIdentity:    identity,
		SourceSHA256:      sourceSHA256,
		ScientificStatus:  core.ScientificStatusUnverified,
		OutputMarking:     core.OutputMarkingSimulated,
		NodeKind:          s.Orbit.NodalLocalTimeH.NodeKind,
		ModelID:           core.EstimateModelID,
		Values:            values,
		Auxiliary:         auxiliary,
		Notes:             notes,
		SamplesPerOrbit:   baseGrid.Count,
		RefinementSamples: fineN,
		SampleSpan:        baseGrid.Span,
		SampleFormula:     baseGrid.Formula,
		SampleTimesSHA256: baseGrid.SHA256,
		SamplePsiFirst:    baseGrid.Times[0],
		SamplePsiLast:     baseGrid.Times[len(baseGrid.Times)-1],
		SampleTimes:       baseGrid.Times,
		Domains:           domains,
		Ledger:            book,
		Eclipse:           eclipse,
		Refinement:        refinement,
	}, nil
}

func joulesStayOutOfWatts(book ledger.Ledger, eclipse battery.Balance) error {
	if err := book.Audit(); err != nil {
		return err
	}
	if err := eclipse.Audit(); err != nil {
		return err
	}
	for _, item := range book.Terms {
		if item.Unit == "J" || item.Role == battery.RoleEclipseJoule {
			return fmt.Errorf("账本含有焦耳项 %s", item.Name)
		}
	}
	marginJ, ok := eclipse.Value("eclipse_energy_margin_j")
	if !ok {
		return fmt.Errorf("缺少地影能量余量")
	}
	if !umath.Finite(marginJ) {
		return fmt.Errorf("地影能量余量不是有限数")
	}
	return nil
}

func domains() ([]DomainLine, error) {
	lines := []DomainLine{
		{Model: "environment", Text: environment.Applicability()},
		{Model: "geometry", Text: geometry.Applicability()},
		{Model: "attitude", Text: attitude.Applicability()},
		{Model: "array_pointing", Text: arraypoint.Applicability()},
		{Model: "power", Text: power.Applicability()},
		{Model: "battery", Text: battery.Applicability()},
		{Model: "thermal", Text: thermal.Applicability()},
	}
	for _, line := range lines {
		if line.Model == "" || strings.Contains(line.Text, "\t") || strings.Contains(line.Text, "\n") {
			return nil, fmt.Errorf("适用域无法打印")
		}
		for _, phrase := range []string{"circular SSO approximation", "no epoch", "assumed nadir_body_axes"} {
			if !strings.Contains(line.Text, phrase) {
				return nil, fmt.Errorf("%s 的适用域缺少 %s", line.Model, phrase)
			}
		}
	}
	return lines, nil
}

func refinementRows(baseN, fineN int, baseEclipse, fineEclipse, generated, fineGenerated, margin, fineMargin float64, nodes, fine thermal.Nodes) ([]RefinementRow, error) {
	rows := make([]RefinementRow, 0, 5)
	add := func(name, unit string, base, fine float64, basePresent, finePresent bool) error {
		row, err := refine(name, unit, baseN, fineN, base, fine, basePresent, finePresent)
		if err != nil {
			return err
		}
		rows = append(rows, row)
		return nil
	}
	if err := add("sampled_eclipse_fraction", "1", baseEclipse, fineEclipse, true, true); err != nil {
		return nil, err
	}
	if err := add("array_generation_w", "W", generated, fineGenerated, true, true); err != nil {
		return nil, err
	}
	if err := add("power_margin_w", "W", margin, fineMargin, true, true); err != nil {
		return nil, err
	}
	if err := add(ledger.NameBodyTemperatureLow, "K", nodes.Body.LowK, fine.Body.LowK, nodes.Body.LowPresent, fine.Body.LowPresent); err != nil {
		return nil, err
	}
	if err := add(ledger.NameBodyTemperatureHigh, "K", nodes.Body.HighK, fine.Body.HighK, nodes.Body.HighPresent, fine.Body.HighPresent); err != nil {
		return nil, err
	}
	if err := add(ledger.NameArrayTemperatureLow, "K", nodes.Array.LowK, fine.Array.LowK, nodes.Array.LowPresent, fine.Array.LowPresent); err != nil {
		return nil, err
	}
	if err := add(ledger.NameArrayTemperatureHigh, "K", nodes.Array.HighK, fine.Array.HighK, nodes.Array.HighPresent, fine.Array.HighPresent); err != nil {
		return nil, err
	}
	if nodes.RadiatorNode || fine.RadiatorNode {
		if nodes.RadiatorNode != fine.RadiatorNode {
			return nil, fmt.Errorf("粗样本和细样本的散热节点开关不一致")
		}
		if err := add(ledger.NameRadiatorTemperatureLow, "K", nodes.Radiator.LowK, fine.Radiator.LowK, nodes.Radiator.LowPresent, fine.Radiator.LowPresent); err != nil {
			return nil, err
		}
		if err := add(ledger.NameRadiatorTemperatureHigh, "K", nodes.Radiator.HighK, fine.Radiator.HighK, nodes.Radiator.HighPresent, fine.Radiator.HighPresent); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func refine(name, unit string, baseN, fineN int, base, fine float64, basePresent, finePresent bool) (RefinementRow, error) {
	row := RefinementRow{
		Name:        name,
		Unit:        unit,
		BaseSamples: baseN,
		FineSamples: fineN,
		BasePresent: basePresent,
		FinePresent: finePresent,
	}
	if basePresent {
		if !umath.Finite(base) {
			return RefinementRow{}, fmt.Errorf("%s 的粗样本不是有限数", name)
		}
		row.Base = base
	}
	if finePresent {
		if !umath.Finite(fine) {
			return RefinementRow{}, fmt.Errorf("%s 的细样本不是有限数", name)
		}
		row.Fine = fine
	}
	if basePresent && finePresent {
		delta := fine - base
		if delta < 0 {
			delta = -delta
		}
		if !umath.Finite(delta) {
			return RefinementRow{}, fmt.Errorf("%s 的细化差不是有限数", name)
		}
		row.AbsDelta = delta
		row.DeltaPresent = true
	}
	return row, nil
}

func arrayNodeSamples(samples []thermal.SampleTemperature) []power.ArrayNodeSample {
	out := make([]power.ArrayNodeSample, len(samples))
	for i, sample := range samples {
		out[i] = power.ArrayNodeSample{Kelvin: sample.K, Present: sample.Present}
	}
	return out
}
