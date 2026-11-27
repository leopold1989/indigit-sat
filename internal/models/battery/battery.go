// Package battery 计算一次地影区间的能量收支，单位 J。
//
// 它写在轨道平均功率账本旁边。这些焦耳数不是把轨道平均功率再乘上整轨周期，
// 也不加入 power_margin_w。
//
// 可用比例是假定的一次地影可取出份额。充放电效率是另一个假定的无量纲数，
// 范围 (0, 1]，默认 1。现有账只有可用能量这一处可以乘入效率：地影发电在当前
// 模型里是 0 J，也没有日照充电能量项，所以充电与放电不分成两个因素。
// 这里没有充电控制器，没有蓄电池温度模型，没有佩克特定律，也没有健康状态。
// 科学状态不在本包里提升。
package battery

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

const (
	RoleEclipseJoule    = "eclipse_joule"
	SignNotInPowerTotal = "not_in_power_total"
	VerdictCarries      = "carries"
	VerdictDeficit      = "deficit"
)

// Term 是地影能量账上的一行。它不是瓦特端口。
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

// Balance 是一次地影的焦耳收支。Verdict 只区分余量和亏缺。
type Balance struct {
	Terms   []Term
	Verdict string
}

// Evaluate 组装地影能量。审计不通过时不返回半份收支。
//
// loadW 是地影区间负载 assumptions.eclipse_load_w，单位 W。
// 它不是轨道平均账本里的 bus_load_w。二者在默认方案里数值相同。
// eclipseDurationS 是几何地影时长，单位 s。
// generationJ 是同一地影区间里的发电能量，单位 J。当前发电模型在地影样本上为 0 W，
// 所以调用方传入的发电能量是 0。capacityJ、usableFraction 与
// chargeDischargeEfficiency 来自冻结方案。效率乘进可用能量，不另造充电项。
func Evaluate(loadW, eclipseDurationS, generationJ, capacityJ, usableFraction, chargeDischargeEfficiency float64) (Balance, error) {
	if !umath.Finite(loadW) || !umath.Finite(eclipseDurationS) || !umath.Finite(generationJ) || !umath.Finite(capacityJ) || !umath.Finite(usableFraction) || !umath.Finite(chargeDischargeEfficiency) {
		return Balance{}, fmt.Errorf("地影能量输入不是有限数")
	}
	if loadW < 0 || eclipseDurationS < 0 || generationJ < 0 || capacityJ < 0 || usableFraction <= 0 || usableFraction > 1 || chargeDischargeEfficiency <= 0 || chargeDischargeEfficiency > 1 {
		return Balance{}, fmt.Errorf("地影能量输入超出本切片接受的范围")
	}
	loadJ := loadW * eclipseDurationS
	usableJ := capacityJ * usableFraction * chargeDischargeEfficiency
	marginJ := usableJ + generationJ - loadJ
	if !umath.Finite(loadJ) || !umath.Finite(usableJ) || !umath.Finite(marginJ) {
		return Balance{}, fmt.Errorf("地影能量不是有限数")
	}
	verdict := VerdictCarries
	if marginJ < 0 {
		verdict = VerdictDeficit
	}
	out := Balance{
		Terms: []Term{
			term("eclipse_load_energy_j", "assumptions.eclipse_load_w", loadJ),
			term("eclipse_generation_energy_j", "solar_arrays", generationJ),
			term("battery_usable_energy_j", "assumptions.battery", usableJ),
			term("eclipse_energy_margin_j", "assumptions.battery", marginJ),
		},
		Verdict: verdict,
	}
	if err := out.Audit(); err != nil {
		return Balance{}, err
	}
	return out, nil
}

func term(name, owner string, value float64) Term {
	return Term{
		Name:    name,
		Unit:    "J",
		Role:    RoleEclipseJoule,
		Sign:    SignNotInPowerTotal,
		Owner:   owner,
		Marking: core.OutputMarkingSimulated,
		Value:   value,
		Present: true,
	}
}

// Value 返回已出现的焦耳项。缺名字时不得把 0 当成结果。
func (b Balance) Value(name string) (float64, bool) {
	for _, item := range b.Terms {
		if item.Name == name && item.Present {
			return item.Value, true
		}
	}
	return 0, false
}

// KnownVerdict 只接受 carries 与 deficit。
func KnownVerdict(verdict string) error {
	switch verdict {
	case VerdictCarries, VerdictDeficit:
		return nil
	default:
		return fmt.Errorf("未知的地影携带结论")
	}
}

// VerdictNote 是命令行注释。它不把结论写成已验证供电。
func VerdictNote(verdict string) (string, error) {
	switch verdict {
	case VerdictCarries:
		return "eclipse_verdict 为 carries：地影焦耳余量大于或等于 0。这不是 power_margin_w，也不是已验证的供电结论。", nil
	case VerdictDeficit:
		return "eclipse_verdict 为 deficit：地影焦耳余量小于 0。这不是 power_margin_w，也不是已验证的供电结论。", nil
	default:
		return "", fmt.Errorf("未知的地影携带结论")
	}
}

// Audit 检查焦耳项没有混进瓦特合计。
func (b Balance) Audit() error {
	if err := KnownVerdict(b.Verdict); err != nil {
		return err
	}
	seen := map[string]bool{}
	var loadJ, generationJ, usableJ, marginJ float64
	for _, item := range b.Terms {
		if item.Name == "" || seen[item.Name] {
			return fmt.Errorf("地影能量项名称重复或为空")
		}
		seen[item.Name] = true
		if item.Name == "power_margin_w" || item.Unit == "W" || item.Unit != "J" {
			return fmt.Errorf("%s 不得进入瓦特合计", item.Name)
		}
		if item.Role != RoleEclipseJoule || item.Sign != SignNotInPowerTotal {
			return fmt.Errorf("%s 的角色或符号会把它算进功率合计", item.Name)
		}
		if item.Marking != core.OutputMarkingSimulated || !item.Present || !umath.Finite(item.Value) {
			return fmt.Errorf("%s 不是已标记的有限焦耳数", item.Name)
		}
		switch item.Name {
		case "eclipse_load_energy_j":
			loadJ = item.Value
		case "eclipse_generation_energy_j":
			generationJ = item.Value
		case "battery_usable_energy_j":
			usableJ = item.Value
		case "eclipse_energy_margin_j":
			marginJ = item.Value
		default:
			return fmt.Errorf("地影能量项 %s 不在本切片合同里", item.Name)
		}
	}
	for _, name := range []string{
		"eclipse_load_energy_j",
		"eclipse_generation_energy_j",
		"battery_usable_energy_j",
		"eclipse_energy_margin_j",
	} {
		if !seen[name] {
			return fmt.Errorf("地影能量缺少 %s", name)
		}
	}
	if math.Abs(usableJ+generationJ-loadJ-marginJ) > 1e-6 {
		return fmt.Errorf("地影能量余量不等于可用能量加发电再减负载抽取")
	}
	want := VerdictCarries
	if marginJ < 0 {
		want = VerdictDeficit
	}
	if b.Verdict != want {
		return fmt.Errorf("地影携带结论与余量不一致")
	}
	return nil
}
