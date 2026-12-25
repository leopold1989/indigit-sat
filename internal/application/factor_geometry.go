package application

import (
	"fmt"
	"math"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// radiatorEnvelopeMoved 要求温度包络的低值和高值都出现可读差值。
// 可读是指绝对差至少 1 K。差值为 0 时不发布这一单因素。
func radiatorEnvelopeMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.BodyTemperatureNames(), "散热面积"); err != nil {
		return err
	}
	if err := requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "散热面积"); err != nil {
		return err
	}
	if len(cmp.UnchangedQuantities) == 0 {
		return fmt.Errorf("散热面积对照没有写明不变的发电、功率裕度和地影焦耳")
	}
	return nil
}

// arrayGenerationMoved 要求轨道平均发电和功率裕度都出现可读差值。
// 可读是指绝对差至少 1 W。差得不够时不发布这一单因素。
func arrayGenerationMoved(cmp Comparison) error {
	for _, name := range []string{"array_generation_w", "power_margin_w"} {
		diff, ok := quantityDiff(name, cmp.Rows, cmp.Auxiliary, cmp.Ledger, cmp.Eclipse)
		if !ok || math.Abs(diff) < readableWatt {
			return fmt.Errorf("帆板面积没有让 %s 出现可读差值", name)
		}
	}
	return nil
}

// arrayWidthFactor 确认 other 只提供发电表面的新共同宽度。
// 面积是 width_m 乘 height_m。高度保持初态。两翼宽度必须相同，不是两个独立尺寸。
func arrayWidthFactor(base, other core.Scheme) error {
	if len(base.SolarArrays) == 0 || len(other.SolarArrays) == 0 {
		return fmt.Errorf("没有发电表面，不能只改面积")
	}
	if len(base.SolarArrays) != len(other.SolarArrays) {
		return fmt.Errorf("发电表面数量不一致，不能只改共同宽度")
	}
	baseWidth := base.SolarArrays[0].WidthM
	otherWidth := other.SolarArrays[0].WidthM
	sawChange := false
	sawSame := false
	for i := range base.SolarArrays {
		left := base.SolarArrays[i]
		right := other.SolarArrays[i]
		if left.LengthUnit != right.LengthUnit {
			return fmt.Errorf("帆板长度单位不一致，不能只改宽度")
		}
		if left.HeightM != right.HeightM {
			return fmt.Errorf("帆板高度不一致，不能只改决定面积的宽度")
		}
		if left.Source != right.Source {
			return fmt.Errorf("帆板的来源类别不一致，不能只改宽度")
		}
		if left.WidthM != baseWidth || right.WidthM != otherWidth {
			return fmt.Errorf("两翼宽度不相同，不能改成两个独立尺寸")
		}
		if left.WidthM == right.WidthM {
			sawSame = true
		} else {
			sawChange = true
		}
		right.WidthM = left.WidthM
		if left != right {
			return fmt.Errorf("除发电表面的共同宽度外还有几何或光学差异，不能只改面积")
		}
	}
	if !sawChange {
		return fmt.Errorf("帆板宽度没有变化")
	}
	if sawSame {
		return fmt.Errorf("各翼宽度必须一起改变，不能只改其中一翼")
	}
	return nil
}

// radiatorEmissivityEnvelopeMoved 要求温度包络的低值和高值都出现可读差值。
// 可读是指绝对差至少 1 K，与 radiator_area 同一用意。差得不够时不发布这一单因素。
// 发电、功率裕度和地影焦耳若差值为 0，已经写在 unchanged_quantities；有差值的量留在对照表里。
func radiatorEmissivityEnvelopeMoved(cmp Comparison) error {
	if err := requireBothEndsMoved(cmp, ledger.BodyTemperatureNames(), "散热发射率"); err != nil {
		return err
	}
	return requireNodeStays(cmp, ledger.ArrayTemperatureNames(), "散热发射率")
}

// radiatorEmissivityFactor 确认 other 只提供第一块散热面的新红外发射率。
// 太阳吸收率、宽度、高度、法向和其余光学或几何属性必须与初态相同。
func radiatorEmissivityFactor(base, other core.Scheme) error {
	return soleRadiatorField(base, other, "没有散热面，不能只改红外发射率", "散热面数量不一致，不能只改第一块的红外发射率", "除第一块散热面的红外发射率外还有几何或光学差异，不能只改发射率", func(left, right core.Radiator) error {
		if left.LengthUnit != right.LengthUnit {
			return fmt.Errorf("散热面长度单位不一致，不能只改红外发射率")
		}
		if left.WidthM != right.WidthM || left.HeightM != right.HeightM {
			return fmt.Errorf("散热面尺寸不一致，不能只改红外发射率")
		}
		if left.SolarAbsorptance != right.SolarAbsorptance {
			return fmt.Errorf("太阳吸收率不一致，不能只改红外发射率")
		}
		if left.NormalBody != right.NormalBody {
			return fmt.Errorf("散热面法向不一致，不能只改红外发射率")
		}
		if left.Source != right.Source {
			return fmt.Errorf("散热面的来源类别不一致，不能只改红外发射率")
		}
		if left.IREmissivity == right.IREmissivity {
			return fmt.Errorf("红外发射率没有变化")
		}
		return nil
	}, func(right *core.Radiator, left core.Radiator) { right.IREmissivity = left.IREmissivity })
}

// radiatorSolarAbsorptanceFactor 确认 other 只提供第一块散热面的新太阳吸收率。
// 红外发射率、宽度、高度、法向和其余光学或几何属性必须与初态相同。
func radiatorSolarAbsorptanceFactor(base, other core.Scheme) error {
	return soleRadiatorField(base, other, "没有散热面，不能只改太阳吸收率", "散热面数量不一致，不能只改第一块的太阳吸收率", "除第一块散热面的太阳吸收率外还有几何或光学差异，不能只改吸收率", func(left, right core.Radiator) error {
		if left.LengthUnit != right.LengthUnit {
			return fmt.Errorf("散热面长度单位不一致，不能只改太阳吸收率")
		}
		if left.WidthM != right.WidthM || left.HeightM != right.HeightM {
			return fmt.Errorf("散热面尺寸不一致，不能只改太阳吸收率")
		}
		if left.IREmissivity != right.IREmissivity {
			return fmt.Errorf("红外发射率不一致，不能只改太阳吸收率")
		}
		if left.NormalBody != right.NormalBody {
			return fmt.Errorf("散热面法向不一致，不能只改太阳吸收率")
		}
		if left.Source != right.Source {
			return fmt.Errorf("散热面的来源类别不一致，不能只改太阳吸收率")
		}
		if left.SolarAbsorptance == right.SolarAbsorptance {
			return fmt.Errorf("太阳吸收率没有变化")
		}
		return nil
	}, func(right *core.Radiator, left core.Radiator) { right.SolarAbsorptance = left.SolarAbsorptance })
}

// radiatorWidthFactor 确认 other 只提供第一块散热面的新宽度。
// 面积是 width_m 乘 height_m。高度保持初态，所以这一宽度是改变面积所必需的那一个几何尺寸。
func radiatorWidthFactor(base, other core.Scheme) error {
	return soleRadiatorField(base, other, "没有散热面，不能只改面积", "散热面数量不一致，不能只改第一块的宽度", "除第一块散热面的宽度外还有几何或光学差异，不能只改面积", func(left, right core.Radiator) error {
		if left.LengthUnit != right.LengthUnit {
			return fmt.Errorf("散热面长度单位不一致，不能只改宽度")
		}
		if left.HeightM != right.HeightM {
			return fmt.Errorf("散热面高度不一致，不能只改决定面积的宽度")
		}
		if left.Source != right.Source {
			return fmt.Errorf("散热面的来源类别不一致，不能只改宽度")
		}
		if left.WidthM == right.WidthM {
			return fmt.Errorf("散热面宽度没有变化")
		}
		return nil
	}, func(right *core.Radiator, left core.Radiator) { right.WidthM = left.WidthM })
}

func soleRadiatorField(base, other core.Scheme, emptyErr, countErr, extraErr string, change func(core.Radiator, core.Radiator) error, restore func(*core.Radiator, core.Radiator)) error {
	if len(base.Radiators) == 0 || len(other.Radiators) == 0 {
		return fmt.Errorf("%s", emptyErr)
	}
	if len(base.Radiators) != len(other.Radiators) {
		return fmt.Errorf("%s", countErr)
	}
	for i := range base.Radiators {
		left := base.Radiators[i]
		right := other.Radiators[i]
		if i == 0 {
			if err := change(left, right); err != nil {
				return err
			}
			restore(&right, left)
		}
		if left != right {
			return fmt.Errorf("%s", extraErr)
		}
	}
	return nil
}
