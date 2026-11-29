package core

import (
	"fmt"
	"sort"

	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// compactConductanceNetwork 把全零或空网络收成 nil，使它不进入冻结身份。
// 非法导体保持原样，留给 Validate 拒绝。合法导体按无向端点排序，0 值条目去掉。
func compactConductanceNetwork(n *ConductanceNetwork) *ConductanceNetwork {
	if n == nil {
		return nil
	}
	kept := make([]ConductanceCoupling, 0, len(n.Couplings))
	for _, c := range n.Couplings {
		if !umath.Finite(c.ConductanceWPerK) || c.ConductanceWPerK < 0 || c.ConductanceWPerK > ConductanceNetworkMaxWPerK {
			return n
		}
		from, to, ok := canonicalEndpoints(c.From, c.To)
		if !ok {
			return n
		}
		if c.ConductanceWPerK == 0 {
			continue
		}
		kept = append(kept, ConductanceCoupling{From: from, To: to, ConductanceWPerK: c.ConductanceWPerK})
	}
	if len(kept) == 0 {
		return nil
	}
	sort.Slice(kept, func(i, j int) bool {
		if kept[i].From != kept[j].From {
			return kept[i].From < kept[j].From
		}
		return kept[i].To < kept[j].To
	})
	return &ConductanceNetwork{Note: n.Note, Couplings: kept}
}

func canonicalEndpoints(from, to string) (string, string, bool) {
	if !authorizedThermalNode(from) || !authorizedThermalNode(to) || from == to {
		return "", "", false
	}
	if from > to {
		from, to = to, from
	}
	return from, to, true
}

func authorizedThermalNode(name string) bool {
	return name == NodeArray || name == NodeBody || name == NodeRadiator
}

func pairKey(from, to string) string {
	return from + "-" + to
}

// EffectiveConductances 合并两项单项导热和已发表网络。
// 网络缺省或全零时，返回值与只读两项单项字段相同，第三条为 0。
// 同一条边不能同时写在单项字段和网络里。
func EffectiveConductances(a Assumptions) (arrayBody, bodyRadiator, arrayRadiator float64, err error) {
	arrayBody = a.ArrayBodyConductanceWPerK
	bodyRadiator = a.BodyRadiatorConductanceWPerK
	if a.ConductanceNetwork == nil {
		return arrayBody, bodyRadiator, 0, nil
	}
	seen := map[string]bool{}
	for i, c := range a.ConductanceNetwork.Couplings {
		path := fmt.Sprintf("assumptions.conductance_network.couplings[%d]", i)
		from, to, ok := canonicalEndpoints(c.From, c.To)
		if !ok {
			if c.From == c.To {
				return 0, 0, 0, reject(path, "一条导热的两端必须是不同的已授权节点")
			}
			return 0, 0, 0, reject(path, "节点只能是 array、body 或 radiator")
		}
		if !umath.Finite(c.ConductanceWPerK) || c.ConductanceWPerK < 0 || c.ConductanceWPerK > ConductanceNetworkMaxWPerK {
			return 0, 0, 0, reject(path+".conductance_w_per_k", "必须在 [0, 20]，单位 W/K")
		}
		if c.ConductanceWPerK == 0 {
			continue
		}
		key := pairKey(from, to)
		if seen[key] {
			return 0, 0, 0, reject(path, "同一对节点不能写两条导热")
		}
		seen[key] = true
		switch key {
		case pairKey(NodeArray, NodeBody):
			if arrayBody != 0 {
				return 0, 0, 0, reject(path, "帆板到本体的导热已经写在 assumptions.array_body_conductance_w_per_k")
			}
			arrayBody = c.ConductanceWPerK
		case pairKey(NodeBody, NodeRadiator):
			if bodyRadiator != 0 {
				return 0, 0, 0, reject(path, "本体到散热面的导热已经写在 assumptions.body_radiator_conductance_w_per_k")
			}
			bodyRadiator = c.ConductanceWPerK
		case pairKey(NodeArray, NodeRadiator):
			arrayRadiator = c.ConductanceWPerK
		default:
			return 0, 0, 0, reject(path, "这一对节点不在已授权的导热网络里")
		}
	}
	return arrayBody, bodyRadiator, arrayRadiator, nil
}
