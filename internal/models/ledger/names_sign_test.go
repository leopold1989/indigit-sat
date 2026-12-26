package ledger

import (
	"strings"
	"testing"
)

func TestTemperatureNameListsKeepNodeOrderAndOmitRadiatorByDefault(t *testing.T) {
	body := BodyTemperatureNames()
	if len(body) != 2 || body[0] != NameBodyTemperatureLow || body[1] != NameBodyTemperatureHigh {
		t.Fatalf("本体温度名 = %v", body)
	}
	array := ArrayTemperatureNames()
	if len(array) != 2 || array[0] != NameArrayTemperatureLow || array[1] != NameArrayTemperatureHigh {
		t.Fatalf("帆板温度名 = %v", array)
	}
	all := TemperatureNames()
	if len(all) != 4 {
		t.Fatalf("默认温度名数量 = %d", len(all))
	}
	want := []string{
		NameBodyTemperatureLow,
		NameBodyTemperatureHigh,
		NameArrayTemperatureLow,
		NameArrayTemperatureHigh,
	}
	for i, name := range want {
		if all[i] != name {
			t.Fatalf("默认温度名[%d] = %s，想要 %s", i, all[i], name)
		}
	}
	for _, name := range all {
		if name == NameRadiatorTemperatureLow || name == NameRadiatorTemperatureHigh {
			t.Fatal("默认温度名单不应包含散热节点")
		}
	}

	radiator := RadiatorTemperatureNames()
	if len(radiator) != 2 || radiator[0] != NameRadiatorTemperatureLow || radiator[1] != NameRadiatorTemperatureHigh {
		t.Fatalf("散热温度名 = %v", radiator)
	}
	if OwnerBodyNode != "body_node" || OwnerArrayNode != "array_node" || OwnerRadiatorNode != "radiator_node" {
		t.Fatalf("节点所有者 = %s %s %s", OwnerBodyNode, OwnerArrayNode, OwnerRadiatorNode)
	}
	if OwnerComposedBusLoad != "composed.bus_load_w" {
		t.Fatalf("合成负载所有者 = %s", OwnerComposedBusLoad)
	}
}

func TestSignConventionKeepsWattsJoulesAndMissingKelvinApart(t *testing.T) {
	text := SignConvention()
	for _, phrase := range []string{
		"以送入母线为正",
		"array_generation_w 是正的功率端口",
		"bus_load_w 是日照负载与地影负载按 illumination_sunlit_fraction 合成的轨道平均",
		"标记 simulated",
		"它不是方案里的第三个假定输入",
		"power_margin_w 的符号是 sum_of_power_ports",
		"自己不再加一次",
		"不进入瓦特合计",
		"本体节点的所有者是 body_node",
		"帆板节点的所有者是 array_node",
		"账本不另列散热节点",
		"radiator_node",
		"缺温度不写成 0 K",
		"账本不再另列同一功率的焦耳数",
		"assumptions.eclipse_load_w",
		"不加入 power_margin_w",
		"不另外加入合计",
	} {
		if !strings.Contains(text, phrase) {
			t.Fatalf("符号说明缺少 %q", phrase)
		}
	}
	if strings.Contains(text, "measured") || strings.Contains(text, "SAT-REQ-007") {
		t.Fatal("符号说明不应把账本写成测量或科学验收")
	}
}
