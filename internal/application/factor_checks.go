package application

import (
	"fmt"
	"math"
	"slices"
)

// readableKelvin 是温度单因素可以发表前，温度包络某一端的绝对差至少要达到的开尔文数。
// radiator_area 与 radiator_emissivity 要求低值和高值都达到。radiator_solar_absorptance 要求低值或高值达到。
const readableKelvin = 1

// readableWatt 是 array_area、array_cell_efficiency、array_efficiency_temperature_coeff、array_packing_factor、iam、eol、line_loss 与 design_margin 可以发表前，发电和功率裕度绝对差至少要达到的瓦数。
// array_solar_absorptance 用同一瓦数，或温度端的 readableKelvin：发电、功率裕度或任一温度端有可读差才发表。
// array_substrate_solar_absorptance 要求温度包络两端都至少 1 K；瓦特量若同时移动，绝对差也至少 1 W。
// 这与 radiator_area 的 1 K 规则同一用意：差值得读，才发布这一单因素。
const readableWatt = 1

// readableJoule 是 eclipse_load 可以发表前，地影负载抽取和地影能量余量的绝对差至少要达到的焦耳数。
// battery_usable_fraction 用同一焦耳数：可用能量和地影能量余量的绝对差至少 1 J 才发表。
// 这一比例已经进入可用能量，不进入瓦特账或温度包络，所以不用 1 W 或 1 K 当作它的发表门槛。
// 这与 radiator_area 的 1 K、array_area 的 1 W 同一用意：差值得读，才发布这一单因素。
const readableJoule = 1

func accountEnds(cmp Comparison, names []string) error {
	for _, name := range names {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !view.found {
			return fmt.Errorf("缺少 %s", name)
		}
		listed := slices.Contains(cmp.UnchangedQuantities, name)
		if !view.diffPresent {
			if listed {
				return fmt.Errorf("%s 差值缺失，却被写成不变", name)
			}
			continue
		}
		if view.diff == 0 && !listed {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
		if view.diff != 0 && listed {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	return nil
}

func temperatureContribution(cmp Comparison, names []string) (bool, error) {
	if err := accountEnds(cmp, names); err != nil {
		return false, err
	}
	for _, name := range names {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if view.diffPresent && math.Abs(view.diff) >= readableKelvin {
			return true, nil
		}
	}
	return false, nil
}

func requireBothEndsMoved(cmp Comparison, names []string, what string) error {
	for _, name := range names {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !view.found || !view.diffPresent || math.Abs(view.diff) < readableKelvin {
			return fmt.Errorf("%s没有让 %s 出现至少 1 K 的差值", what, name)
		}
		if slices.Contains(cmp.UnchangedQuantities, name) {
			return fmt.Errorf("%s 有差值，却被写成不变", name)
		}
	}
	return nil
}

func requireEitherEndMoved(cmp Comparison, names []string, what string) error {
	if err := accountEnds(cmp, names); err != nil {
		return err
	}
	moved, err := temperatureContribution(cmp, names)
	if err != nil {
		return err
	}
	if !moved {
		return fmt.Errorf("%s没有让温度包络出现可读差值", what)
	}
	return nil
}

func requireNodeStays(cmp Comparison, names []string, what string) error {
	for _, name := range names {
		view := viewQuantity(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !view.found {
			return fmt.Errorf("缺少 %s", name)
		}
		listed := slices.Contains(cmp.UnchangedQuantities, name)
		if !view.aPresent && !view.bPresent {
			if listed {
				return fmt.Errorf("%s 两侧都缺失，却被写成不变", name)
			}
			continue
		}
		if !view.diffPresent || view.diff != 0 {
			return fmt.Errorf("%s不应改动 %s", what, name)
		}
		if !listed {
			return fmt.Errorf("%s 差值为 0，却没有列入不变的量", name)
		}
	}
	return nil
}
