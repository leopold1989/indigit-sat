package ledger

import (
	"math"
	"strings"
	"testing"
)

func TestAuditRejectsBrokenPowerContracts(t *testing.T) {
	base := mustLedger(t)

	cases := []struct {
		name string
		mut  func(*Ledger)
		want string
	}{
		{
			name: "missing power total flag",
			mut:  func(l *Ledger) { l.PowerTotalPresent = false },
			want: "账本没有功率合计",
		},
		{
			name: "empty name",
			mut:  func(l *Ledger) { l.Terms[0].Name = "" },
			want: "名称重复或为空",
		},
		{
			name: "duplicate name",
			mut:  func(l *Ledger) { l.Terms[1].Name = l.Terms[0].Name },
			want: "名称重复或为空",
		},
		{
			name: "measured marking",
			mut:  func(l *Ledger) { l.Terms[2].Marking = "measured" },
			want: "标记不是 simulated",
		},
		{
			name: "unknown unit",
			mut:  func(l *Ledger) { l.Terms[0].Unit = "J" },
			want: "单位不在数据合同里",
		},
		{
			name: "power port not watts",
			mut:  func(l *Ledger) { l.Terms[2].Unit = "K" },
			want: "不是可加的功率端口",
		},
		{
			name: "power port excluded from total",
			mut:  func(l *Ledger) { l.Terms[2].Sign = SignNotInPowerTotal },
			want: "不是可加的功率端口",
		},
		{
			name: "power port marked as sum",
			mut:  func(l *Ledger) { l.Terms[3].Sign = SignSumOfPowerPorts },
			want: "不是可加的功率端口",
		},
		{
			name: "power port missing",
			mut:  func(l *Ledger) { l.Terms[2].Present = false },
			want: "缺失",
		},
		{
			name: "power port nan",
			mut:  func(l *Ledger) { l.Terms[2].Value = math.NaN() },
			want: "缺失",
		},
		{
			name: "system total wrong name",
			mut:  func(l *Ledger) { l.Terms[4].Name = "power_total_w" },
			want: "系统合计必须是 power_margin_w",
		},
		{
			name: "system total wrong sign",
			mut:  func(l *Ledger) { l.Terms[4].Sign = SignPositiveSupply },
			want: "系统合计必须是 power_margin_w",
		},
		{
			name: "system total missing",
			mut:  func(l *Ledger) { l.Terms[4].Present = false },
			want: "系统合计缺失",
		},
		{
			name: "system total inf",
			mut:  func(l *Ledger) { l.Terms[4].Value = math.Inf(1) },
			want: "系统合计缺失",
		},
		{
			name: "context recorded as watts",
			mut:  func(l *Ledger) { l.Terms[0].Unit = "W" },
			want: "不得进入功率合计",
		},
		{
			name: "thermal wrong sign",
			mut:  func(l *Ledger) { l.Terms[5].Sign = SignPositiveSupply },
			want: "不得进入功率合计",
		},
		{
			name: "thermal nan",
			mut: func(l *Ledger) {
				l.Terms[5].Present = true
				l.Terms[5].Value = math.NaN()
			},
			want: "不是有限数",
		},
		{
			name: "unknown role",
			mut:  func(l *Ledger) { l.Terms[0].Role = "joule_port" },
			want: "角色未知",
		},
		{
			name: "no power ports",
			mut: func(l *Ledger) {
				l.Terms[2].Role = RoleContext
				l.Terms[2].Unit = "1"
				l.Terms[2].Sign = SignNotInPowerTotal
				l.Terms[3].Role = RoleContext
				l.Terms[3].Unit = "1"
				l.Terms[3].Sign = SignNotInPowerTotal
			},
			want: "必须有功率端口",
		},
		{
			name: "two system totals",
			mut: func(l *Ledger) {
				extra := l.Terms[4]
				extra.Name = "power_margin_again_w"
				l.Terms = append(l.Terms, extra)
			},
			want: "系统合计必须是 power_margin_w",
		},
		{
			name: "port sum disagrees with stored total",
			mut:  func(l *Ledger) { l.PowerTotalW = l.PowerTotalW + 1 },
			want: "功率端口之和与系统合计不一致",
		},
		{
			name: "missing required name",
			mut: func(l *Ledger) {
				l.Terms = append(l.Terms[:0], l.Terms[1:]...)
			},
			want: "账本缺少 illumination_sunlit_fraction",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := cloneLedger(base)
			tc.mut(&got)
			err := got.Audit()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Audit = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestAuditAllowsMissingThermalValuesAndKeepsPortSum(t *testing.T) {
	got, err := Compose(Inputs{
		SunlitFraction:   1,
		EclipseDurationS: 0,
		ArrayGenerationW: 5,
		BusLoadW:         5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Audit(); err != nil {
		t.Fatal(err)
	}
	if !got.PowerTotalPresent || math.Abs(got.PowerTotalW) > 1e-12 {
		t.Fatalf("零裕度账本 = %+v", got)
	}
	for _, name := range TemperatureNames() {
		item := must(t, got, name)
		if item.Present {
			t.Fatalf("%s 不应在缺测时变成已发表温度", name)
		}
		if item.Unit != "K" || item.Role != RoleThermal || item.Sign != SignNotInPowerTotal {
			t.Fatalf("%s 合同 = %+v", name, item)
		}
	}
}

func mustLedger(t *testing.T) Ledger {
	t.Helper()
	got, err := Compose(Inputs{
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
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func cloneLedger(in Ledger) Ledger {
	out := in
	out.Terms = append([]Term(nil), in.Terms...)
	return out
}
