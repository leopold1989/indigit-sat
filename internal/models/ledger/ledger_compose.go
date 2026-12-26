package ledger

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// Compose 组装账本。审计不通过时返回空账，不带回半份合计。
func Compose(in Inputs) (Ledger, error) {
	if !umath.Finite(in.SunlitFraction) || !umath.Finite(in.EclipseDurationS) || !umath.Finite(in.ArrayGenerationW) || !umath.Finite(in.BusLoadW) {
		return Ledger{}, fmt.Errorf("账本输入不是有限数")
	}
	signedLoad := -in.BusLoadW
	total := in.ArrayGenerationW + signedLoad
	if !umath.Finite(total) {
		return Ledger{}, fmt.Errorf("功率合计不是有限数")
	}
	bodyLow := term(NameBodyTemperatureLow, "K", RoleThermal, SignNotInPowerTotal, OwnerBodyNode, in.BodyTemperatureLowK, in.BodyTemperatureLowPresent)
	bodyHigh := term(NameBodyTemperatureHigh, "K", RoleThermal, SignNotInPowerTotal, OwnerBodyNode, in.BodyTemperatureHighK, in.BodyTemperatureHighPresent)
	arrayLow := term(NameArrayTemperatureLow, "K", RoleThermal, SignNotInPowerTotal, OwnerArrayNode, in.ArrayTemperatureLowK, in.ArrayTemperatureLowPresent)
	arrayHigh := term(NameArrayTemperatureHigh, "K", RoleThermal, SignNotInPowerTotal, OwnerArrayNode, in.ArrayTemperatureHighK, in.ArrayTemperatureHighPresent)
	terms := []Term{
		term("illumination_sunlit_fraction", "1", RoleContext, SignNotInPowerTotal, "environment", in.SunlitFraction, true),
		term("eclipse_duration_s", "s", RoleContext, SignNotInPowerTotal, "environment", in.EclipseDurationS, true),
		term("array_generation_w", "W", RolePowerPort, SignPositiveSupply, "solar_arrays", in.ArrayGenerationW, true),
		term("bus_load_w", "W", RolePowerPort, SignNegativeDraw, OwnerComposedBusLoad, signedLoad, true),
		term("power_margin_w", "W", RoleSystemTotal, SignSumOfPowerPorts, "ledger", total, true),
		bodyLow,
		bodyHigh,
		arrayLow,
		arrayHigh,
	}
	if in.RadiatorNode {
		terms = append(terms,
			term(NameRadiatorTemperatureLow, "K", RoleThermal, SignNotInPowerTotal, OwnerRadiatorNode, in.RadiatorTemperatureLowK, in.RadiatorTemperatureLowPresent),
			term(NameRadiatorTemperatureHigh, "K", RoleThermal, SignNotInPowerTotal, OwnerRadiatorNode, in.RadiatorTemperatureHighK, in.RadiatorTemperatureHighPresent),
		)
	}
	out := Ledger{
		Terms:             terms,
		PowerTotalW:       total,
		PowerTotalPresent: true,
	}
	if err := out.Audit(); err != nil {
		return Ledger{}, err
	}
	return out, nil
}

func term(name, unit, role, sign, owner string, value float64, present bool) Term {
	item := Term{
		Name:    name,
		Unit:    unit,
		Role:    role,
		Sign:    sign,
		Owner:   owner,
		Marking: core.OutputMarkingSimulated,
		Present: present,
	}
	if present {
		item.Value = value
	}
	return item
}
