package core

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestExampleSchemeValidAndReplayable(t *testing.T) {
	raw := readExample(t, "../../configs/schemes/scheme-a.json")
	s, err := decodeForTest(t, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(s); err != nil {
		t.Fatal(err)
	}
	id1, c1, err := Identity(s)
	if err != nil {
		t.Fatal(err)
	}
	id2, c2, err := Identity(s)
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 || !bytes.Equal(c1, c2) {
		t.Fatal("同一方案的冻结身份应该相同")
	}
	again, err := decodeForTest(t, c1)
	if err != nil {
		t.Fatal(err)
	}
	id3, _, err := Identity(again)
	if err != nil {
		t.Fatal(err)
	}
	if id3 != id1 {
		t.Fatalf("重新解析规范 JSON 后身份变化: %s %s", id1, id3)
	}
	if HashBytes(raw) == HashBytes(append(append([]byte{}, raw...), '\n')) {
		t.Fatal("源文件多一个换行后，字节哈希仍应变化")
	}
}

func TestRejectsFrozenNodeKindAndWrongUnit(t *testing.T) {
	s := exampleScheme(t)
	if s.Orbit.NodalLocalTimeH.NodeKind != NodeKindLTAN {
		t.Fatalf("示例节点种类 = %s", s.Orbit.NodalLocalTimeH.NodeKind)
	}
	if err := Validate(s); err != nil {
		t.Fatal(err)
	}
	var input *InputError
	for _, kind := range []string{"pending", "ltdn", "LTAN"} {
		s = exampleScheme(t)
		s.Orbit.NodalLocalTimeH.NodeKind = kind
		if err := Validate(s); !errors.As(err, &input) {
			t.Fatalf("%s 应被拒绝，得到 %v", kind, err)
		}
	}
	s = exampleScheme(t)
	s.Orbit.AltitudeM.Unit = "km"
	if err := Validate(s); !errors.As(err, &input) {
		t.Fatalf("km 应被拒绝，得到 %v", err)
	}
	s = exampleScheme(t)
	s.ScientificStatus = "verified"
	if err := Validate(s); err == nil {
		t.Fatal("verified 不应被接受")
	}
	s = exampleScheme(t)
	s.OutputMarking = "measured"
	if err := Validate(s); err == nil {
		t.Fatal("计算标记 measured 不应被接受")
	}
	s = exampleScheme(t)
	s.Orbit.AltitudeM.Source = SourceMeasured
	if err := Validate(s); err != nil {
		t.Fatalf("输入来源 measured 本身可以记录: %v", err)
	}
}

func TestRejectsUnknownAttitudeMode(t *testing.T) {
	s := exampleScheme(t)
	if s.Assumptions.Attitude != AttitudeNadirBodyAxes || s.Assumptions.AttitudeMode.Mode != AttitudeModeNadirPointing {
		t.Fatalf("示例姿态 = %s %s", s.Assumptions.Attitude, s.Assumptions.AttitudeMode.Mode)
	}
	if s.Assumptions.AttitudeMode.Source != SourceAssumed {
		t.Fatalf("示例姿态模式来源 = %s", s.Assumptions.AttitudeMode.Source)
	}
	s.Assumptions.AttitudeMode.Mode = "controlled"
	if err := Validate(s); err == nil {
		t.Fatal("姿态控制词不应被接受")
	}
	s = exampleScheme(t)
	s.Assumptions.AttitudeMode.Mode = AttitudeModeVelocityRollToZenith
	if err := Validate(s); err != nil {
		t.Fatal(err)
	}
	s.Assumptions.AttitudeMode.Source = "simulated"
	if err := Validate(s); err == nil {
		t.Fatal("姿态模式来源不能写成 simulated")
	}
}

func TestRejectsUnknownArrayPointing(t *testing.T) {
	s := exampleScheme(t)
	if s.Assumptions.ArrayPointing.Mode != ArrayPointingBodyFixed {
		t.Fatalf("示例帆板指向 = %s", s.Assumptions.ArrayPointing.Mode)
	}
	if s.Assumptions.ArrayPointing.Source != SourceAssumed {
		t.Fatalf("示例帆板指向来源 = %s", s.Assumptions.ArrayPointing.Source)
	}
	s.Assumptions.ArrayPointing.Mode = "tracking_law"
	if err := Validate(s); err == nil {
		t.Fatal("帆板控制词不应被接受")
	}
	s = exampleScheme(t)
	s.Assumptions.ArrayPointing.Mode = ArrayPointingSunFacing
	if err := Validate(s); err != nil {
		t.Fatal(err)
	}
	s.Assumptions.ArrayPointing.Source = "simulated"
	if err := Validate(s); err == nil {
		t.Fatal("帆板指向来源不能写成 simulated")
	}
	s = exampleScheme(t)
	s.Assumptions.ArrayPointing.Note = "  "
	if err := Validate(s); err == nil {
		t.Fatal("空的帆板指向说明应被拒绝")
	}
}

func TestRejectsBatteryCapacityAndFraction(t *testing.T) {
	s := exampleScheme(t)
	if s.Assumptions.Battery.EnergyCapacityJ.Unit != "J" || s.Assumptions.Battery.EnergyCapacityJ.Source != SourceAssumed {
		t.Fatalf("示例容量 = %+v", s.Assumptions.Battery.EnergyCapacityJ)
	}
	if s.Assumptions.Battery.UsableFraction.Unit != "1" || s.Assumptions.Battery.UsableFraction.Value != 0.8 {
		t.Fatalf("示例可用比例 = %+v", s.Assumptions.Battery.UsableFraction)
	}
	s.Assumptions.Battery.EnergyCapacityJ.Unit = "Wh"
	if err := Validate(s); err == nil {
		t.Fatal("Wh 不应被接受")
	}
	s = exampleScheme(t)
	s.Assumptions.Battery.EnergyCapacityJ.Value = -1
	if err := Validate(s); err == nil {
		t.Fatal("负容量不应被接受")
	}
	s = exampleScheme(t)
	s.Assumptions.Battery.UsableFraction.Value = 0
	if err := Validate(s); err == nil {
		t.Fatal("可用比例 0 不应被接受")
	}
	s = exampleScheme(t)
	s.Assumptions.Battery.UsableFraction.Value = 1
	if err := Validate(s); err != nil {
		t.Fatal(err)
	}
	s.Assumptions.Battery.EnergyCapacityJ.Source = "simulated"
	if err := Validate(s); err == nil {
		t.Fatal("容量来源不能写成 simulated")
	}
	s = exampleScheme(t)
	s.Assumptions.Battery.Note = "  "
	if err := Validate(s); err == nil {
		t.Fatal("空的蓄电池说明应被拒绝")
	}
}

func TestRejectsEclipseLoad(t *testing.T) {
	s := exampleScheme(t)
	if s.Assumptions.EclipseLoadW.Unit != "W" || s.Assumptions.EclipseLoadW.Source != SourceAssumed {
		t.Fatalf("示例地影负载 = %+v", s.Assumptions.EclipseLoadW)
	}
	if s.Assumptions.EclipseLoadW.Value != 30 || s.Assumptions.SunlitLoadW.Value != 30 {
		t.Fatalf("默认日照负载 %g，地影负载 %g", s.Assumptions.SunlitLoadW.Value, s.Assumptions.EclipseLoadW.Value)
	}
	if s.Assumptions.SunlitLoadW.Unit != "W" || s.Assumptions.SunlitLoadW.Source != SourceAssumed || strings.TrimSpace(s.Assumptions.SunlitLoadW.Note) == "" {
		t.Fatalf("示例日照负载 = %+v", s.Assumptions.SunlitLoadW)
	}
	s.Assumptions.EclipseLoadW.Unit = "kW"
	if err := Validate(s); err == nil {
		t.Fatal("kW 不应被接受")
	}
	s = exampleScheme(t)
	s.Assumptions.EclipseLoadW.Value = -1
	if err := Validate(s); err == nil {
		t.Fatal("负的地影负载不应被接受")
	}
	s = exampleScheme(t)
	s.Assumptions.EclipseLoadW.Value = 0
	if err := Validate(s); err != nil {
		t.Fatal(err)
	}
	s.Assumptions.EclipseLoadW.Source = "simulated"
	if err := Validate(s); err == nil {
		t.Fatal("地影负载来源不能写成 simulated")
	}
	s = exampleScheme(t)
	s.Assumptions.EclipseLoadW.Note = "  "
	if err := Validate(s); err == nil {
		t.Fatal("空的地影负载说明应被拒绝")
	}
}

func TestLaunchConstraintOptionalAndRejectedWhenInvalid(t *testing.T) {
	s := exampleScheme(t)
	if s.Launch != nil {
		t.Fatal("方案 A 不应携带发射约束")
	}
	id, canonical, err := Identity(s)
	if err != nil {
		t.Fatal(err)
	}
	if id != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("冻结身份变化: %s", id)
	}
	if strings.Contains(string(canonical), "launch") {
		t.Fatal("缺省字段进入了规范 JSON")
	}
	if err := Validate(s); err != nil {
		t.Fatal(err)
	}

	carried, err := decodeForTest(t, readExample(t, "../../configs/schemes/scheme-launch-match.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(carried); err != nil {
		t.Fatal(err)
	}
	carried.Launch.MassKg.Unit = "g"
	if err := Validate(carried); err == nil {
		t.Fatal("克不应被接受")
	}
	carried, err = decodeForTest(t, readExample(t, "../../configs/schemes/scheme-launch-match.json"))
	if err != nil {
		t.Fatal(err)
	}
	carried.Launch.MassKg.Value = 0
	if err := Validate(carried); err == nil {
		t.Fatal("质量 0 不应被接受")
	}
	carried.Launch.MassKg.Value = 8
	carried.Launch.MassKg.Source = "measured"
	if err := Validate(carried); err != nil {
		t.Fatal(err)
	}
	carried.Launch.Injection.NodalLocalTimeH.NodeKind = "ltdn"
	if err := Validate(carried); err == nil {
		t.Fatal("LTDN 不应作为入轨约束")
	}
	carried.Launch.Injection.NodalLocalTimeH.NodeKind = NodeKindLTAN
	carried.Launch.EnvelopeM.X = 0
	if err := Validate(carried); err == nil {
		t.Fatal("包络边长 0 不应被接受")
	}
}

func TestRejectsNonUnitNormal(t *testing.T) {
	s := exampleScheme(t)
	s.SolarArrays[0].NormalBody = [3]float64{0, 2, 0}
	if err := Validate(s); err == nil {
		t.Fatal("未归一的法向应被拒绝")
	}
}

func exampleScheme(t *testing.T) Scheme {
	t.Helper()
	s, err := decodeForTest(t, readExample(t, "../../configs/schemes/scheme-a.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func readExample(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func decodeForTest(t *testing.T, raw []byte) (Scheme, error) {
	t.Helper()
	// 测试直接走编码包，避免 core 依赖适配器。
	return unmarshalScheme(raw)
}
