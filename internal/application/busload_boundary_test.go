package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestComposeBusLoadWRejectsNonFiniteNegativeAndOutOfRange(t *testing.T) {
	cases := []struct {
		name     string
		sunlit   float64
		eclipse  float64
		fraction float64
		want     string
	}{
		{"nan sunlit", math.NaN(), 30, 1, "不是有限数"},
		{"inf eclipse", 30, math.Inf(1), 0.5, "不是有限数"},
		{"nan fraction", 30, 30, math.NaN(), "不是有限数"},
		{"fraction below 0", 30, 30, -0.01, "日照分数必须在 [0, 1]"},
		{"fraction above 1", 30, 30, 1.01, "日照分数必须在 [0, 1]"},
		{"negative sunlit", -1, 30, 1, "区间负载不能为负"},
		{"negative eclipse", 30, -0.5, 0, "区间负载不能为负"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			got, err := ComposeBusLoadW(item.sunlit, item.eclipse, item.fraction)
			if err == nil {
				t.Fatalf("应拒绝，得到 %g", got)
			}
			if !strings.Contains(err.Error(), item.want) {
				t.Fatalf("error = %v, want %q", err, item.want)
			}
			if got != 0 {
				t.Fatalf("失败时负载 = %g", got)
			}
		})
	}
}

func TestComposeBusLoadWWeightsSunlitAndEclipseLoads(t *testing.T) {
	got, err := ComposeBusLoadW(60, 20, 0.25)
	if err != nil {
		t.Fatal(err)
	}
	want := 60*0.25 + 20*0.75
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("合成负载 = %g, want %g", got, want)
	}
	full, err := ComposeBusLoadW(30, 90, 1)
	if err != nil {
		t.Fatal(err)
	}
	if full != 30 {
		t.Fatalf("全日照会只取日照负载，得到 %g", full)
	}
	none, err := ComposeBusLoadW(30, 90, 0)
	if err != nil {
		t.Fatal(err)
	}
	if none != 90 {
		t.Fatalf("全地影应只取地影负载，得到 %g", none)
	}
}

func TestCheckRecordedBusLoadNilRecordPassesAndMismatchRejects(t *testing.T) {
	scheme, _ := load(t, "../../configs/schemes/scheme-a.json")
	if scheme.Assumptions.RecordedBusLoadW != nil {
		t.Fatal("方案 A 不应带 bus_load_w 记录")
	}
	if err := CheckRecordedBusLoad(scheme); err != nil {
		t.Fatalf("没有记录时应通过: %v", err)
	}

	est, err := estimateOf(scheme)
	if err != nil {
		t.Fatal(err)
	}
	load, err := ComposeBusLoadW(scheme.Assumptions.SunlitLoadW.Value, scheme.Assumptions.EclipseLoadW.Value, est.SunlitFraction)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(load-30) > 1e-9 {
		t.Fatalf("方案 A 合成负载 = %g", load)
	}

	matched := scheme
	matched.Assumptions.RecordedBusLoadW = &core.Quantity{Value: load, Unit: "W", Source: core.OutputMarkingSimulated}
	if err := CheckRecordedBusLoad(matched); err != nil {
		t.Fatalf("一致记录应通过: %v", err)
	}

	wrongUnit := matched
	wrongUnit.Assumptions.RecordedBusLoadW = &core.Quantity{Value: load, Unit: "kW", Source: core.OutputMarkingSimulated}
	if err := CheckRecordedBusLoad(wrongUnit); err == nil || !strings.Contains(err.Error(), "单位必须是 W") {
		t.Fatalf("错误单位应拒绝: %v", err)
	}

	wrongSource := matched
	wrongSource.Assumptions.RecordedBusLoadW = &core.Quantity{Value: load, Unit: "W", Source: core.SourceAssumed}
	if err := CheckRecordedBusLoad(wrongSource); err == nil || !strings.Contains(err.Error(), "来源必须是 simulated") {
		t.Fatalf("非 simulated 来源应拒绝: %v", err)
	}

	mismatch := matched
	mismatch.Assumptions.RecordedBusLoadW = &core.Quantity{Value: load + 1, Unit: "W", Source: core.OutputMarkingSimulated}
	if err := CheckRecordedBusLoad(mismatch); err == nil || !strings.Contains(err.Error(), "合成不一致") {
		t.Fatalf("不一致记录应拒绝: %v", err)
	}

	nanRecord := matched
	nanRecord.Assumptions.RecordedBusLoadW = &core.Quantity{Value: math.NaN(), Unit: "W", Source: core.OutputMarkingSimulated}
	if err := CheckRecordedBusLoad(nanRecord); err == nil || !strings.Contains(err.Error(), "合成不一致") {
		t.Fatalf("非有限记录应拒绝: %v", err)
	}
}

func TestCheckRecordedBusLoadPropagatesEstimateAndComposeErrors(t *testing.T) {
	scheme, _ := load(t, "../../configs/schemes/scheme-a.json")
	scheme.Assumptions.RecordedBusLoadW = &core.Quantity{Value: 30, Unit: "W", Source: core.OutputMarkingSimulated}

	brokenOrbit := scheme
	brokenOrbit.Orbit.AltitudeM.Value = 0
	if _, err := estimateOf(brokenOrbit); err == nil {
		t.Fatal("高度为 0 时估算应失败")
	}
	if err := CheckRecordedBusLoad(brokenOrbit); err == nil {
		t.Fatal("估算失败时应拒绝记录核对")
	}

	negativeLoad := scheme
	negativeLoad.Assumptions.SunlitLoadW.Value = -1
	if err := CheckRecordedBusLoad(negativeLoad); err == nil || !strings.Contains(err.Error(), "区间负载不能为负") {
		t.Fatalf("负负载应拒绝: %v", err)
	}

	if _, err := resolveBusLoad(negativeLoad, 1); err == nil || !strings.Contains(err.Error(), "区间负载不能为负") {
		t.Fatalf("resolveBusLoad 应传播合成错误: %v", err)
	}
	if err := matchBusLoadRecord(nil, 30); err != nil {
		t.Fatalf("空记录应通过: %v", err)
	}
}
