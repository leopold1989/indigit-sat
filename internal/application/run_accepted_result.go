package application

import (
	"fmt"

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

func runAcceptedResult(
	s core.Scheme,
	identity string,
	sourceSHA256 string,
	heat thermal.NodeEnvelope,
	ledgerPort ledger.PowerLedger,
	baseGrid environment.Grid,
	fineN int,
	load float64,
	eclipseLoad float64,
	sunlitLoad float64,
	surfaces []geometry.Surface,
	pointing string,
	solar float64,
	est environment.Estimate,
	baseHeat thermal.Request,
	fineHeat thermal.Request,
	generated float64,
	fineGenerated float64,
	arrayBody float64,
	arrayRadiator float64,
) (Result, error) {
	nodes, err := heat.Steady(baseHeat)
	if err != nil {
		return Result{}, err
	}
	fineNodes, err := heat.Steady(fineHeat)
	if err != nil {
		return Result{}, err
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
