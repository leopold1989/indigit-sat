// Package ledger 把第一切片的光照、地影、发电、负载、功率裕度和温度包络记成一份账。
//
// 功率以送入母线为正。系统功率合计只加功率端口。
// 光照、地影和温度不进入瓦特合计。功率裕度是合计本身，不再加一次。
// 轨道平均功率已经覆盖一个交点周期，这里不再另列同一功率的焦耳数。
// 地影区间的焦耳收支在 battery 包，写在账本旁边，不进入本合计。
// 这些数是 simulated。本包不表示科学验收。
package ledger

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

const (
	RoleContext     = "context"
	RolePowerPort   = "power_port"
	RoleSystemTotal = "system_total"
	RoleThermal     = "thermal"

	SignNotInPowerTotal = "not_in_power_total"
	SignPositiveSupply  = "positive_supply"
	SignNegativeDraw    = "negative_draw"
	SignSumOfPowerPorts = "sum_of_power_ports"
)

// Term 是账本上的一行。Present 为 false 时不得把 Value 当成结果。
type Term struct {
	Name    string
	Unit    string
	Role    string
	Sign    string
	Owner   string
	Marking string
	Value   float64
	Present bool
}

// Ledger 是一次可以审计的能量/功率账。
// PowerTotalW 与名为 power_margin_w 的系统合计是同一个数。
type Ledger struct {
	Terms             []Term
	PowerTotalW       float64
	PowerTotalPresent bool
}

// Inputs 是已经算完的量。BusLoadW 是合成后的轨道平均母线负载，账本会把它记成负的功率端口。

// OwnerComposedBusLoad 是账本里 bus_load_w 的所有者。它不是 assumptions.bus_load_w。
const OwnerComposedBusLoad = "composed.bus_load_w"

const (
	NameBodyTemperatureLow      = "body_temperature_envelope_low_k"
	NameBodyTemperatureHigh     = "body_temperature_envelope_high_k"
	NameArrayTemperatureLow     = "array_temperature_envelope_low_k"
	NameArrayTemperatureHigh    = "array_temperature_envelope_high_k"
	NameRadiatorTemperatureLow  = "radiator_temperature_envelope_low_k"
	NameRadiatorTemperatureHigh = "radiator_temperature_envelope_high_k"
	OwnerBodyNode               = "body_node"
	OwnerArrayNode              = "array_node"
	OwnerRadiatorNode           = "radiator_node"
)

// BodyTemperatureNames 是本体节点温度包络的低值和高值，按这个顺序。
func BodyTemperatureNames() []string {
	return []string{NameBodyTemperatureLow, NameBodyTemperatureHigh}
}

// ArrayTemperatureNames 是帆板节点温度包络的低值和高值，按这个顺序。
func ArrayTemperatureNames() []string {
	return []string{NameArrayTemperatureLow, NameArrayTemperatureHigh}
}

// TemperatureNames 先本体、后帆板，每一节点先低值、后高值。
// 可选散热节点不在这张默认名单里。它只在导热为正时另行列出。
func TemperatureNames() []string {
	return append(BodyTemperatureNames(), ArrayTemperatureNames()...)
}

// RadiatorTemperatureNames 是可选散热节点的低值和高值。
func RadiatorTemperatureNames() []string {
	return []string{NameRadiatorTemperatureLow, NameRadiatorTemperatureHigh}
}

type Inputs struct {
	SunlitFraction                 float64
	EclipseDurationS               float64
	ArrayGenerationW               float64
	BusLoadW                       float64
	BodyTemperatureLowK            float64
	BodyTemperatureHighK           float64
	BodyTemperatureLowPresent      bool
	BodyTemperatureHighPresent     bool
	ArrayTemperatureLowK           float64
	ArrayTemperatureHighK          float64
	ArrayTemperatureLowPresent     bool
	ArrayTemperatureHighPresent    bool
	RadiatorNode                   bool
	RadiatorTemperatureLowK        float64
	RadiatorTemperatureHighK       float64
	RadiatorTemperatureLowPresent  bool
	RadiatorTemperatureHighPresent bool
}

// SignConvention 是打印和文档共用的符号说明。
func SignConvention() string {
	return "能量/功率账本以送入母线为正。array_generation_w 是正的功率端口。bus_load_w 是日照负载与地影负载按 illumination_sunlit_fraction 合成的轨道平均，标记 simulated，在账本里记为这一合成负载的相反数，表示从母线取走。它不是方案里的第三个假定输入。power_margin_w 的符号是 sum_of_power_ports：它只等于各 power_port 之和，自己不再加一次。illumination_sunlit_fraction、eclipse_duration_s、本体节点温度包络和帆板节点温度包络的符号是 not_in_power_total，不进入瓦特合计。本体节点的所有者是 body_node，帆板节点的所有者是 array_node。默认路径上两个节点不交换热量，散热面留在本体节点，账本不另列散热节点。可选本体到散热面导热为正时，散热节点的所有者是 radiator_node，温度同样是 not_in_power_total，不进入瓦特合计；单项路径上这一节点只与本体节点做假定线性导热。已发表网络里帆板到散热面的导体为正时，才多这一条线性导热，温度仍不进入瓦特合计。可选帆板到本体导热为正时，帆板节点与本体节点按 Q = G (T_array - T_body) 耦合，没有视角系数；0 或 JSON 缺省时帆板节点仍不交换热量。缺温度不写成 0 K。轨道平均功率已经覆盖一个交点周期，账本不再另列同一功率的焦耳数。地影区间的负载抽取使用 assumptions.eclipse_load_w，不使用日照负载，也不使用账本里的合成 bus_load_w。地影发电、可用能量和余量与它一起写在账本旁边，单位 J，符号 not_in_power_total，不加入 power_margin_w。辅助输出和对照表里的同名功率是这一账的视图，不另外加入合计。"
}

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
