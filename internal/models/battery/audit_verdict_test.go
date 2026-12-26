package battery

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestKnownVerdictAndVerdictNoteStayUnverified(t *testing.T) {
	if err := KnownVerdict(VerdictCarries); err != nil {
		t.Fatal(err)
	}
	if err := KnownVerdict(VerdictDeficit); err != nil {
		t.Fatal(err)
	}
	if err := KnownVerdict("powered"); err == nil || !strings.Contains(err.Error(), "未知的地影携带结论") {
		t.Fatalf("KnownVerdict(powered) = %v", err)
	}
	if err := KnownVerdict(""); err == nil {
		t.Fatal("空结论不应被接受")
	}

	carries, err := VerdictNote(VerdictCarries)
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{
		"eclipse_verdict 为 carries",
		"大于或等于 0",
		"这不是 power_margin_w",
		"不是已验证的供电结论",
	} {
		if !strings.Contains(carries, phrase) {
			t.Fatalf("carries 注释缺少 %q: %s", phrase, carries)
		}
	}

	deficit, err := VerdictNote(VerdictDeficit)
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{
		"eclipse_verdict 为 deficit",
		"小于 0",
		"这不是 power_margin_w",
		"不是已验证的供电结论",
	} {
		if !strings.Contains(deficit, phrase) {
			t.Fatalf("deficit 注释缺少 %q: %s", phrase, deficit)
		}
	}

	note, err := VerdictNote("verified_supply")
	if err == nil || note != "" || !strings.Contains(err.Error(), "未知的地影携带结论") {
		t.Fatalf("未知结论注释 = %q %v", note, err)
	}
}

func TestAuditRejectsBrokenJouleContracts(t *testing.T) {
	base := mustBalance(t)

	cases := []struct {
		name string
		mut  func(*Balance)
		want string
	}{
		{
			name: "unknown verdict",
			mut:  func(b *Balance) { b.Verdict = "ok" },
			want: "未知的地影携带结论",
		},
		{
			name: "empty name",
			mut:  func(b *Balance) { b.Terms[0].Name = "" },
			want: "名称重复或为空",
		},
		{
			name: "duplicate name",
			mut:  func(b *Balance) { b.Terms[1].Name = b.Terms[0].Name },
			want: "名称重复或为空",
		},
		{
			name: "watt unit",
			mut:  func(b *Balance) { b.Terms[0].Unit = "W" },
			want: "不得进入瓦特合计",
		},
		{
			name: "power margin name",
			mut:  func(b *Balance) { b.Terms[3].Name = "power_margin_w" },
			want: "不得进入瓦特合计",
		},
		{
			name: "wrong role",
			mut:  func(b *Balance) { b.Terms[2].Role = "power_port" },
			want: "角色或符号会把它算进功率合计",
		},
		{
			name: "wrong sign",
			mut:  func(b *Balance) { b.Terms[2].Sign = "positive_supply" },
			want: "角色或符号会把它算进功率合计",
		},
		{
			name: "measured marking",
			mut:  func(b *Balance) { b.Terms[1].Marking = "measured" },
			want: "不是已标记的有限焦耳数",
		},
		{
			name: "absent term",
			mut:  func(b *Balance) { b.Terms[1].Present = false },
			want: "不是已标记的有限焦耳数",
		},
		{
			name: "nan value",
			mut:  func(b *Balance) { b.Terms[1].Value = math.NaN() },
			want: "不是已标记的有限焦耳数",
		},
		{
			name: "unknown joule name",
			mut:  func(b *Balance) { b.Terms[0].Name = "orbit_load_energy_j" },
			want: "不在本切片合同里",
		},
		{
			name: "missing required term",
			mut: func(b *Balance) {
				b.Terms = b.Terms[:3]
			},
			want: "地影能量缺少 eclipse_energy_margin_j",
		},
		{
			name: "margin identity broken",
			mut:  func(b *Balance) { b.Terms[3].Value = b.Terms[3].Value + 1 },
			want: "余量不等于可用能量加发电再减负载抽取",
		},
		{
			name: "verdict disagrees with margin",
			mut:  func(b *Balance) { b.Verdict = VerdictDeficit },
			want: "地影携带结论与余量不一致",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := cloneBalance(base)
			tc.mut(&got)
			err := got.Audit()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Audit = %v, want %q", err, tc.want)
			}
		})
	}

	deficit := mustBalanceFrom(t, 30, 2000, 0, 54000, 0.8, 1)
	if deficit.Verdict != VerdictDeficit {
		t.Fatalf("对照亏缺结论 = %s", deficit.Verdict)
	}
	wrong := cloneBalance(deficit)
	wrong.Verdict = VerdictCarries
	if err := wrong.Audit(); err == nil || !strings.Contains(err.Error(), "地影携带结论与余量不一致") {
		t.Fatalf("亏缺写成 carries 时 Audit = %v", err)
	}
}

func TestAuditAcceptsPublishedCarriesBalance(t *testing.T) {
	got := mustBalance(t)
	if err := got.Audit(); err != nil {
		t.Fatal(err)
	}
	if got.Verdict != VerdictCarries {
		t.Fatalf("结论 = %s", got.Verdict)
	}
	for _, item := range got.Terms {
		if item.Marking != core.OutputMarkingSimulated {
			t.Fatalf("%s 标记 = %s", item.Name, item.Marking)
		}
	}
}

func mustBalance(t *testing.T) Balance {
	t.Helper()
	return mustBalanceFrom(t, 30, 2000, 0, 108000, 0.8, 1)
}

func mustBalanceFrom(t *testing.T, loadW, durationS, generationJ, capacityJ, usable, efficiency float64) Balance {
	t.Helper()
	got, err := Evaluate(loadW, durationS, generationJ, capacityJ, usable, efficiency)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func cloneBalance(in Balance) Balance {
	out := in
	out.Terms = append([]Term(nil), in.Terms...)
	return out
}
