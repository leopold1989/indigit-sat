package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAssumptionsUnmarshalRecordsOptionalBusLoadWithoutFreezingIt(t *testing.T) {
	raw := []byte(`{
		"note": "假定假设。",
		"attitude": "nadir_body_axes",
		"attitude_mode": {"mode": "nadir_pointing", "source": "assumed", "note": "天底指向。"},
		"array_pointing": {"mode": "body_fixed", "source": "assumed", "note": "本体固定。"},
		"earth_radius_m": {"value": 6378137, "unit": "m", "source": "assumed"},
		"mu_m3_s2": {"value": 3.986004418e14, "unit": "m3/s2", "source": "assumed"},
		"j2": {"value": 0.00108263, "unit": "1", "source": "assumed"},
		"sun_sync_period_s": {"value": 31556925.2, "unit": "s", "source": "assumed"},
		"solar_constant_w_m2": {"value": 1361, "unit": "W/m2", "source": "assumed"},
		"solar_declination_rad": {"value": 0, "unit": "rad", "source": "assumed"},
		"albedo": {"value": 0.3, "unit": "1", "source": "assumed"},
		"earth_ir_w_m2": {"value": 230, "unit": "W/m2", "source": "assumed"},
		"sunlit_load_w": {"value": 30, "unit": "W", "source": "assumed", "note": "日照负载。"},
		"eclipse_load_w": {"value": 30, "unit": "W", "source": "assumed", "note": "地影负载。"},
		"bus_load_w": {"value": 30, "unit": "W", "source": "assumed"},
		"battery": {
			"energy_capacity_j": {"value": 54000, "unit": "J", "source": "assumed"},
			"usable_fraction": {"value": 0.8, "unit": "1", "source": "assumed"},
			"charge_discharge_efficiency": {"value": 1, "unit": "1", "source": "assumed"},
			"note": "一次地影可用能量。"
		}
	}`)
	var got Assumptions
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.RecordedBusLoadW == nil {
		t.Fatal("可选 bus_load_w 应留在 RecordedBusLoadW，供运行时核对")
	}
	if got.RecordedBusLoadW.Value != 30 || got.RecordedBusLoadW.Unit != "W" || got.RecordedBusLoadW.Source != SourceAssumed {
		t.Fatalf("记录的母线负载 = %+v", got.RecordedBusLoadW)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "bus_load_w") || strings.Contains(string(encoded), "RecordedBusLoadW") {
		t.Fatalf("记录负载进入了冻结 JSON: %s", encoded)
	}
}

func TestAssumptionsUnmarshalRejectsBrokenBusLoadAndUnknownFields(t *testing.T) {
	base := `{
		"note": "假定假设。",
		"attitude": "nadir_body_axes",
		"attitude_mode": {"mode": "nadir_pointing", "source": "assumed", "note": "天底指向。"},
		"array_pointing": {"mode": "body_fixed", "source": "assumed", "note": "本体固定。"},
		"earth_radius_m": {"value": 6378137, "unit": "m", "source": "assumed"},
		"mu_m3_s2": {"value": 3.986004418e14, "unit": "m3/s2", "source": "assumed"},
		"j2": {"value": 0.00108263, "unit": "1", "source": "assumed"},
		"sun_sync_period_s": {"value": 31556925.2, "unit": "s", "source": "assumed"},
		"solar_constant_w_m2": {"value": 1361, "unit": "W/m2", "source": "assumed"},
		"solar_declination_rad": {"value": 0, "unit": "rad", "source": "assumed"},
		"albedo": {"value": 0.3, "unit": "1", "source": "assumed"},
		"earth_ir_w_m2": {"value": 230, "unit": "W/m2", "source": "assumed"},
		"sunlit_load_w": {"value": 30, "unit": "W", "source": "assumed", "note": "日照负载。"},
		"eclipse_load_w": {"value": 30, "unit": "W", "source": "assumed", "note": "地影负载。"},
		"battery": {
			"energy_capacity_j": {"value": 54000, "unit": "J", "source": "assumed"},
			"usable_fraction": {"value": 0.8, "unit": "1", "source": "assumed"},
			"charge_discharge_efficiency": {"value": 1, "unit": "1", "source": "assumed"},
			"note": "一次地影可用能量。"
		}`

	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "null bus load", raw: base + `,"bus_load_w": null}`, want: "不能为空"},
		{name: "bus load unknown field", raw: base + `,"bus_load_w": {"value": 30, "unit": "W", "source": "assumed", "extra": 1}}`, want: "bus_load_w"},
		{name: "bus load trailing junk", raw: base + `,"bus_load_w": {"value": 30, "unit": "W", "source": "assumed"} 1}`, want: ""},
		{name: "unknown assumptions field", raw: base + `,"ltdn_hours": 18}`, want: "unknown field"},
		{name: "malformed json", raw: `{`, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got Assumptions
			err := json.Unmarshal([]byte(tc.raw), &got)
			if err == nil {
				t.Fatal("应拒绝")
			}
			if tc.want != "" && !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误 %v，想要包含 %q", err, tc.want)
			}
			if got.RecordedBusLoadW != nil {
				t.Fatalf("失败时不应留下记录负载: %+v", got.RecordedBusLoadW)
			}
		})
	}
}

func TestAssumptionsMarshalOmitsZeroNetworkAndKeepsHTMLUnescaped(t *testing.T) {
	a := exampleAssumptions(t)
	a.Note = "方案对照 <未验证> & simulated"
	a.ConductanceNetwork = &ConductanceNetwork{
		Note: "全零网络不进入冻结身份。",
		Couplings: []ConductanceCoupling{
			{From: NodeRadiator, To: NodeArray, ConductanceWPerK: 0},
		},
	}
	encoded, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	if strings.Contains(text, "conductance_network") {
		t.Fatalf("全零网络进入了 JSON: %s", text)
	}
	s := exampleScheme(t)
	s.Note = "方案对照 <未验证> & simulated"
	canonical, err := Canonical(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(canonical), "<未验证>") || strings.Contains(string(canonical), `\u003c`) {
		t.Fatalf("规范 JSON 不应转义 HTML: %s", canonical)
	}

	a.ConductanceNetwork = &ConductanceNetwork{
		Note: "端点无向，编码前应收成规范顺序。",
		Couplings: []ConductanceCoupling{
			{From: NodeRadiator, To: NodeArray, ConductanceWPerK: 0.04},
			{From: NodeBody, To: NodeArray, ConductanceWPerK: 0.02},
		},
	}
	encoded, err = json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Assumptions
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ConductanceNetwork == nil || len(decoded.ConductanceNetwork.Couplings) != 2 {
		t.Fatalf("网络 = %+v", decoded.ConductanceNetwork)
	}
	first := decoded.ConductanceNetwork.Couplings[0]
	second := decoded.ConductanceNetwork.Couplings[1]
	if first.From != NodeArray || first.To != NodeBody || first.ConductanceWPerK != 0.02 {
		t.Fatalf("第一条导体 = %+v", first)
	}
	if second.From != NodeArray || second.To != NodeRadiator || second.ConductanceWPerK != 0.04 {
		t.Fatalf("第二条导体 = %+v", second)
	}
}

func TestCanonicalIdentityIgnoresZeroConductanceAndKeepsSchemeAHash(t *testing.T) {
	s := exampleScheme(t)
	id, canonical, err := Identity(s)
	if err != nil {
		t.Fatal(err)
	}
	if id != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("方案 A 冻结身份变化: %s", id)
	}
	if strings.Contains(string(canonical), "\n") {
		t.Fatal("规范 JSON 应是单行")
	}
	again, err := Canonical(s)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(canonical) {
		t.Fatal("Canonical 与 Identity 使用的字节不一致")
	}

	withZero := s
	withZero.Assumptions.ConductanceNetwork = &ConductanceNetwork{
		Note: "全零导体。",
		Couplings: []ConductanceCoupling{
			{From: NodeArray, To: NodeBody, ConductanceWPerK: 0},
		},
	}
	zeroID, _, err := Identity(withZero)
	if err != nil {
		t.Fatal(err)
	}
	if zeroID != id {
		t.Fatalf("全零网络改变了冻结身份: %s", zeroID)
	}
	raw := readExample(t, "../../configs/schemes/scheme-a.json")
	if HashBytes(raw) == id {
		t.Fatal("源文件字节哈希与冻结身份不是同一个数")
	}
	if HashBytes(canonical) != id {
		t.Fatal("冻结身份应等于规范 JSON 的 SHA-256")
	}
}
