package application

import (
	"fmt"
	"slices"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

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
