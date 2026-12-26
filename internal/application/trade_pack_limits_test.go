package application

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestTradePackLimits(t *testing.T) {
	const template = `{"title":"test","sweeps":[
		{"id":"plain","scheme":"a","param":"altitude_m","from":500000,"to":540000,"step":10000},
		{"id":"zero","scheme":"a","param":"ltan_hours","from":6,"to":8,"step":1,"limits":%s}
	]}`
	for _, raw := range []string{
		`null`, `{}`, `0`, `[]`, `{"other":1}`, `{"min_temp_c":1,"min_temp_c":2}`,
		`{"max_temp_c":1e500}`, `{"max_temp_c":true}`, `{"min_power_margin_w":"0"}`,
		`{"min_power_margin_w":null,"max_temp_c":2}`, `{"min_temp_c":1,"max_temp_c":0}`,
	} {
		if _, err := ParseTradePackSpec([]byte(fmt.Sprintf(template, raw))); err == nil || !strings.Contains(err.Error(), "limits") {
			t.Errorf("未拒绝 %s 或缺少字段提示: %v", raw, err)
		}
	}
	spec, err := ParseTradePackSpec([]byte(fmt.Sprintf(template, `{"min_power_margin_w":0}`)))
	if err != nil {
		t.Fatal(err)
	}
	l := spec.Sweeps[1].Limits
	if l.MinPowerMarginW == nil || *l.MinPowerMarginW != 0 || l.MinTempC != nil || l.MaxTempC != nil {
		t.Fatalf("零值和省略项应有区别: %+v", l)
	}
	out, err := json.Marshal(spec)
	if err != nil || strings.Count(string(out), `"limits"`) != 1 || !strings.Contains(string(out), `"limits":{"min_power_margin_w":0}`) {
		t.Fatalf("可选条件重新编码错误: %s %v", out, err)
	}
}
