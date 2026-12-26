package ledger

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestComposeRadiatorNodeStaysOutOfTheWattTotal(t *testing.T) {
	base := Inputs{
		SunlitFraction:              0.75,
		EclipseDurationS:            1500,
		ArrayGenerationW:            10,
		BusLoadW:                    4,
		BodyTemperatureLowK:         250,
		BodyTemperatureHighK:        300,
		BodyTemperatureLowPresent:   true,
		BodyTemperatureHighPresent:  true,
		ArrayTemperatureLowK:        280,
		ArrayTemperatureHighK:       290,
		ArrayTemperatureLowPresent:  true,
		ArrayTemperatureHighPresent: true,
	}
	without, err := Compose(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(without.Terms) != 9 {
		t.Fatalf("默认账本项 = %d，应为 9", len(without.Terms))
	}
	for _, name := range RadiatorTemperatureNames() {
		if hasTerm(without, name) {
			t.Fatalf("默认路径不应列出 %s", name)
		}
	}

	withNode := base
	withNode.RadiatorNode = true
	withNode.RadiatorTemperatureLowK = 240
	withNode.RadiatorTemperatureHighK = 246
	withNode.RadiatorTemperatureLowPresent = true
	withNode.RadiatorTemperatureHighPresent = true
	got, err := Compose(withNode)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Audit(); err != nil {
		t.Fatal(err)
	}
	if len(got.Terms) != 11 {
		t.Fatalf("散热节点账本项 = %d，应为 11", len(got.Terms))
	}
	if got.PowerTotalW != without.PowerTotalW || math.Abs(got.PowerTotalW-6) > 1e-12 {
		t.Fatalf("散热温度不应改功率合计: %g vs %g", got.PowerTotalW, without.PowerTotalW)
	}
	low := must(t, got, NameRadiatorTemperatureLow)
	high := must(t, got, NameRadiatorTemperatureHigh)
	if !low.Present || low.Value != 240 || low.Unit != "K" || low.Role != RoleThermal || low.Sign != SignNotInPowerTotal || low.Owner != OwnerRadiatorNode {
		t.Fatalf("散热低值 = %+v", low)
	}
	if !high.Present || high.Value != 246 || high.Owner != OwnerRadiatorNode || high.Marking != core.OutputMarkingSimulated {
		t.Fatalf("散热高值 = %+v", high)
	}

	missing := base
	missing.RadiatorNode = true
	absent, err := Compose(missing)
	if err != nil {
		t.Fatal(err)
	}
	missLow := must(t, absent, NameRadiatorTemperatureLow)
	if missLow.Present || missLow.Value != 0 || missLow.Owner != OwnerRadiatorNode {
		t.Fatalf("缺散热温度 = %+v，不得把 0 写成已发表开尔文", missLow)
	}
	if math.Abs(absent.PowerTotalW-6) > 1e-12 {
		t.Fatalf("缺散热温度后合计 = %g", absent.PowerTotalW)
	}
}

func TestComposeRejectsNonFiniteInputsAndOverflowWithoutPublishing(t *testing.T) {
	ok := Inputs{SunlitFraction: 1, EclipseDurationS: 10, ArrayGenerationW: 2, BusLoadW: 1}
	cases := []struct {
		name string
		mut  func(*Inputs)
		want string
	}{
		{name: "nan sunlit", mut: func(in *Inputs) { in.SunlitFraction = math.NaN() }, want: "账本输入不是有限数"},
		{name: "inf duration", mut: func(in *Inputs) { in.EclipseDurationS = math.Inf(1) }, want: "账本输入不是有限数"},
		{name: "nan generation", mut: func(in *Inputs) { in.ArrayGenerationW = math.NaN() }, want: "账本输入不是有限数"},
		{name: "inf load", mut: func(in *Inputs) { in.BusLoadW = math.Inf(-1) }, want: "账本输入不是有限数"},
		{
			name: "overflow total",
			mut: func(in *Inputs) {
				in.ArrayGenerationW = math.MaxFloat64
				in.BusLoadW = -math.MaxFloat64
			},
			want: "功率合计不是有限数",
		},
		{
			name: "nan body temperature",
			mut: func(in *Inputs) {
				in.BodyTemperatureLowPresent = true
				in.BodyTemperatureLowK = math.NaN()
			},
			want: "不是有限数",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := ok
			tc.mut(&in)
			got, err := Compose(in)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Compose = %v, want %q", err, tc.want)
			}
			if len(got.Terms) != 0 || got.PowerTotalPresent || got.PowerTotalW != 0 {
				t.Fatalf("失败时不应带回半份账本: %+v", got)
			}
		})
	}
}

func TestComposeNegativeMarginAndZeroGenerationStaySimulated(t *testing.T) {
	got, err := Compose(Inputs{
		SunlitFraction:              0.634,
		EclipseDurationS:            2062.580341,
		ArrayGenerationW:            10.774676,
		BusLoadW:                    30,
		BodyTemperatureLowK:         205.973620,
		BodyTemperatureHighK:        275.017099,
		BodyTemperatureLowPresent:   true,
		BodyTemperatureHighPresent:  true,
		ArrayTemperatureHighK:       239.983356,
		ArrayTemperatureHighPresent: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got.PowerTotalW-(-19.225324)) > 1e-9 {
		t.Fatalf("功率裕度 = %g，想要 10.774676 − 30", got.PowerTotalW)
	}
	margin := must(t, got, "power_margin_w")
	if margin.Value != got.PowerTotalW || margin.Role != RoleSystemTotal || margin.Sign != SignSumOfPowerPorts {
		t.Fatalf("系统合计 = %+v", margin)
	}
	load := must(t, got, "bus_load_w")
	if load.Value != -30 || load.Owner != OwnerComposedBusLoad || load.Sign != SignNegativeDraw {
		t.Fatalf("合成负载端口 = %+v", load)
	}
	arrayLow := must(t, got, NameArrayTemperatureLow)
	if arrayLow.Present || arrayLow.Value != 0 {
		t.Fatalf("方案 B 帆板低值应保持缺失: %+v", arrayLow)
	}
	sunlit := must(t, got, "illumination_sunlit_fraction")
	if sunlit.Unit != "1" || sunlit.Role != RoleContext || sunlit.Sign != SignNotInPowerTotal || sunlit.Owner != "environment" {
		t.Fatalf("日照分数 = %+v", sunlit)
	}
	eclipse := must(t, got, "eclipse_duration_s")
	if eclipse.Unit != "s" || eclipse.Value != 2062.580341 {
		t.Fatalf("地影时长 = %+v", eclipse)
	}
	for _, item := range got.Terms {
		if item.Marking != core.OutputMarkingSimulated {
			t.Fatalf("%s 标记 = %s", item.Name, item.Marking)
		}
		if item.Name == "eclipse_load_energy_j" || item.Unit == "J" {
			t.Fatalf("瓦特账本不应出现焦耳项: %+v", item)
		}
	}
}

func TestComposerRejectsTheSameNonFiniteInputAsCompose(t *testing.T) {
	_, err := Composer{}.Compose(Inputs{SunlitFraction: math.Inf(1), ArrayGenerationW: 1, BusLoadW: 1})
	if err == nil || !strings.Contains(err.Error(), "账本输入不是有限数") {
		t.Fatalf("端口 Compose = %v", err)
	}
}

func hasTerm(got Ledger, name string) bool {
	for _, item := range got.Terms {
		if item.Name == name {
			return true
		}
	}
	return false
}
