package ledger

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// Audit 检查单位、符号和「合计不重复计算」。
func (l Ledger) Audit() error {
	if !l.PowerTotalPresent {
		return fmt.Errorf("账本没有功率合计")
	}
	var portSum float64
	ports := 0
	totals := 0
	var total Term
	for i, item := range l.Terms {
		if item.Name == "" {
			return fmt.Errorf("账本项名称重复或为空")
		}
		for j := 0; j < i; j++ {
			if l.Terms[j].Name == item.Name {
				return fmt.Errorf("账本项名称重复或为空")
			}
		}
		if item.Marking != core.OutputMarkingSimulated {
			return fmt.Errorf("%s 的标记不是 simulated", item.Name)
		}
		if !allowedUnit(item.Unit) {
			return fmt.Errorf("%s 的单位不在数据合同里", item.Name)
		}
		switch item.Role {
		case RolePowerPort:
			if item.Unit != "W" || item.Sign == SignNotInPowerTotal || item.Sign == SignSumOfPowerPorts {
				return fmt.Errorf("%s 不是可加的功率端口", item.Name)
			}
			if !item.Present || !umath.Finite(item.Value) {
				return fmt.Errorf("%s 缺失", item.Name)
			}
			portSum += item.Value
			ports++
		case RoleSystemTotal:
			if item.Unit != "W" || item.Sign != SignSumOfPowerPorts || item.Name != "power_margin_w" {
				return fmt.Errorf("系统合计必须是 power_margin_w")
			}
			if !item.Present || !umath.Finite(item.Value) {
				return fmt.Errorf("系统合计缺失")
			}
			totals++
			total = item
		case RoleContext, RoleThermal:
			if item.Unit == "W" || item.Sign != SignNotInPowerTotal {
				return fmt.Errorf("%s 不得进入功率合计", item.Name)
			}
			if item.Present && !umath.Finite(item.Value) {
				return fmt.Errorf("%s 不是有限数", item.Name)
			}
		default:
			return fmt.Errorf("%s 的角色未知", item.Name)
		}
	}
	if ports == 0 || totals != 1 {
		return fmt.Errorf("账本必须有功率端口，且只能有一个系统合计")
	}
	if math.Abs(portSum-total.Value) > 1e-9 || math.Abs(portSum-l.PowerTotalW) > 1e-9 {
		return fmt.Errorf("功率端口之和与系统合计不一致")
	}
	for _, name := range []string{
		"illumination_sunlit_fraction",
		"eclipse_duration_s",
		"array_generation_w",
		"bus_load_w",
		"power_margin_w",
		NameBodyTemperatureLow,
		NameBodyTemperatureHigh,
		NameArrayTemperatureLow,
		NameArrayTemperatureHigh,
	} {
		found := false
		for _, item := range l.Terms {
			if item.Name == name {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("账本缺少 %s", name)
		}
	}
	return nil
}

func allowedUnit(unit string) bool {
	switch unit {
	case "1", "s", "h", "rad", "m", "m3/s2", "W/m2", "W", "K":
		return true
	default:
		return false
	}
}
