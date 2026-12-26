package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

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
		return applySharedArrayFactor(s, factor, "m", ArrayWidthPath, "路径或单位与授权的帆板宽度不一致", func(a core.SolarArray) float64 { return a.WidthM }, func(a *core.SolarArray, v float64) { a.WidthM = v })
	case FactorArrayCellEfficiency:
		return applySharedArrayFactor(s, factor, "1", ArrayCellEfficiencyPath, "路径或单位与授权的电池效率不一致", func(a core.SolarArray) float64 { return a.CellEfficiency }, func(a *core.SolarArray, v float64) { a.CellEfficiency = v })
	case FactorArrayPackingFactor:
		return applySharedArrayFactor(s, factor, "1", ArrayPackingFactorPath, "路径或单位与授权的装填因子不一致", func(a core.SolarArray) float64 { return a.PackingFactor }, func(a *core.SolarArray, v float64) { a.PackingFactor = v })
	case FactorArraySolarAbsorptance:
		return applySharedArrayFactor(s, factor, "1", ArraySolarAbsorptancePath, "路径或单位与授权的帆板太阳吸收率不一致", func(a core.SolarArray) float64 { return a.SolarAbsorptance }, func(a *core.SolarArray, v float64) { a.SolarAbsorptance = v })
	case FactorArraySubstrateSolarAbsorptance:
		return applySharedArrayFactor(s, factor, "1", ArraySubstrateSolarAbsorptancePath, "路径或单位与授权的基板太阳吸收率不一致", func(a core.SolarArray) float64 { return a.SubstrateSolarAbsorptance }, func(a *core.SolarArray, v float64) { a.SubstrateSolarAbsorptance = v })
	case FactorAlbedo:
		return applyAssumedQuantityFactor(factor, AlbedoPath, "路径与授权的反照率不一致", &s.Assumptions.Albedo)
	case FactorEarthIR:
		return applyAssumedQuantityFactor(factor, EarthIRPath, "路径与授权的地球红外不一致", &s.Assumptions.EarthIRWM2)
	case FactorSunlitLoad:
		return applyAssumedLoadFactor(factor, SunlitLoadPath, "路径或单位与授权的日照负载不一致", &s.Assumptions.SunlitLoadW.Value, s.Assumptions.SunlitLoadW.Unit, s.Assumptions.SunlitLoadW.Source, &s.Assumptions.SunlitLoadW.Note, "命名工况写入的日照区间负载，单位 W，来源 assumed。它与地影负载按已发表的日照分数合成轨道平均 bus_load_w。说明不参与分类。不是工作模式库。")
	case FactorEclipseLoad:
		return applyAssumedLoadFactor(factor, EclipseLoadPath, "路径或单位与授权的地影负载不一致", &s.Assumptions.EclipseLoadW.Value, s.Assumptions.EclipseLoadW.Unit, s.Assumptions.EclipseLoadW.Source, &s.Assumptions.EclipseLoadW.Note, "命名工况写入的地影区间负载，单位 W，来源 assumed。地影焦耳只使用它。它通过合成后的 bus_load_w 影响瓦特账。说明不参与分类。不是关机序列。")
	default:
		return inputErr(factor.Factor, "不是已授权因素，不能写入命名工况")
	}
}

func applySharedArrayFactor(s *core.Scheme, factor CaseFactorRecord, unit, path, mismatch string, get func(core.SolarArray) float64, set func(*core.SolarArray, float64)) error {
	if factor.Unit != unit || factor.Path != path {
		return inputErr(factor.Factor, mismatch)
	}
	return setSharedArray(s, factor, get, set)
}

func applyAssumedQuantityFactor(factor CaseFactorRecord, path, mismatch string, q *core.Quantity) error {
	if factor.Path != path {
		return inputErr(factor.Factor, mismatch)
	}
	return setAssumedQuantity(factor.Path, q, factor)
}

func applyAssumedLoadFactor(factor CaseFactorRecord, path, mismatch string, value *float64, unit, source string, note *string, noteText string) error {
	if factor.Path != path || factor.Unit != "W" {
		return inputErr(factor.Factor, mismatch)
	}
	if err := setAssumedLoad(factor.Path, value, unit, source, factor); err != nil {
		return err
	}
	*note = noteText
	return nil
}

func firstAssumedRadiator(s *core.Scheme) (*core.Radiator, error) {
	if len(s.Radiators) == 0 {
		return nil, inputErr("radiators", "没有散热面")
	}
	rad := &s.Radiators[0]
	if rad.Source != core.SourceAssumed {
		return nil, inputErr("radiators[0].source", "不是 assumed，不能写入工况假定值")
	}
	return rad, nil
}

func setRadiatorWidth(s *core.Scheme, factor CaseFactorRecord) error {
	if factor.Unit != "m" || factor.Path != "radiators[0].width_m" {
		return inputErr(factor.Factor, "路径或单位与授权的散热面宽度不一致")
	}
	rad, err := firstAssumedRadiator(s)
	if err != nil {
		return err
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
	rad, err := firstAssumedRadiator(s)
	if err != nil {
		return err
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
