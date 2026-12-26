package attitude

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestSummaryDescribesBothAttitudeModes(t *testing.T) {
	nadir, err := Summary(core.AttitudeModeNadirPointing)
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{
		"attitude_mode: nadir_pointing",
		"本体轴与假定的 nadir_body_axes 重合",
		"表面法向不旋转",
		"不是姿态控制",
		"不是六自由度",
	} {
		if !strings.Contains(nadir, phrase) {
			t.Fatalf("nadir_pointing 说明缺少 %s: %s", phrase, nadir)
		}
	}

	roll, err := Summary(core.AttitudeModeVelocityRollToZenith)
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{
		"attitude_mode: velocity_roll_to_zenith",
		"(x, y, z)",
		"(x, z, -y)",
		"绕沿迹 +X 的固定右手旋转 −π/2",
		"本体 +Y 指向假定天顶",
		"每个 ψ 使用同一个旋转",
		"不是姿态控制",
		"不是六自由度",
	} {
		if !strings.Contains(roll, phrase) {
			t.Fatalf("velocity_roll_to_zenith 说明缺少 %s: %s", phrase, roll)
		}
	}
	if nadir == roll {
		t.Fatal("两种姿态模式说明不应相同")
	}
	if strings.Contains(nadir, "SAT-REQ-007") || strings.Contains(roll, "SAT-REQ-007") {
		t.Fatal("姿态说明不应写成 SAT-REQ-007 已满足")
	}
}

func TestExpressCopiesSurfacesAndKeepsKinematicInvariants(t *testing.T) {
	in := []geometry.Surface{
		{
			Name: "plus_z", Role: geometry.RoleBody, Area: 0.06,
			Normal: umath.Vec3{Z: 1}, SolarAbsorptance: 0.5, IREmissivity: 0.8,
			ThermalRole: core.ThermalExposed,
		},
		{
			Name: "minus_z", Role: geometry.RoleBody, Area: 0.06,
			Normal: umath.Vec3{Z: -1}, SolarAbsorptance: 0.5, IREmissivity: 0.8,
			ThermalRole: core.ThermalOccluded,
		},
		{
			Name: "wing", Role: geometry.RoleSolarArray, Area: 0.12,
			Normal: umath.Vec3{Y: 1}, SolarAbsorptance: 0.92, IREmissivity: 0.85,
			CellEfficiency: 0.3, PackingFactor: 0.9, GeneratesPower: true,
		},
	}
	original := append([]geometry.Surface(nil), in...)

	empty, err := Express(nil, core.AttitudeModeNadirPointing)
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("空表面列表应保持为空, got %d", len(empty))
	}

	nadir, err := Express(in, core.AttitudeModeNadirPointing)
	if err != nil {
		t.Fatal(err)
	}
	if len(nadir) != len(in) {
		t.Fatalf("表面数 %d, 想要 %d", len(nadir), len(in))
	}
	for i := range in {
		if nadir[i] != in[i] {
			t.Fatalf("nadir_pointing 改写了表面 %d: %+v", i, nadir[i])
		}
	}

	rolled, err := Express(in, core.AttitudeModeVelocityRollToZenith)
	if err != nil {
		t.Fatal(err)
	}
	want := []umath.Vec3{
		{Y: 1},
		{Y: -1},
		{Z: -1},
	}
	for i := range in {
		if rolled[i].Normal != want[i] {
			t.Fatalf("%s 旋转后法向 %+v, 想要 %+v", in[i].Name, rolled[i].Normal, want[i])
		}
		if rolled[i].Name != in[i].Name || rolled[i].Area != in[i].Area || rolled[i].Role != in[i].Role {
			t.Fatalf("旋转改写了 %s 的身份字段: %+v", in[i].Name, rolled[i])
		}
		if rolled[i].SolarAbsorptance != in[i].SolarAbsorptance || rolled[i].IREmissivity != in[i].IREmissivity {
			t.Fatalf("旋转改写了 %s 的光学属性", in[i].Name)
		}
		if math.Abs(rolled[i].Normal.Len()-in[i].Normal.Len()) > 1e-12 {
			t.Fatalf("%s 旋转后法向长度改变: %g -> %g", in[i].Name, in[i].Normal.Len(), rolled[i].Normal.Len())
		}
		if in[i] != original[i] {
			t.Fatalf("输入表面 %s 被改写", in[i].Name)
		}
	}

	sun := environment.SunDirection(0, 0)
	if math.Abs(rolled[2].Normal.Dot(sun)-1) > 1e-12 {
		t.Fatalf("β=0、ψ=0 时旋转后的 +Y 帆板入射余弦 = %g", rolled[2].Normal.Dot(sun))
	}
	if math.Abs(rolled[0].Normal.Dot(umath.Vec3{Z: -1})) > 1e-12 {
		t.Fatal("本体 +Z 旋转后不应仍指向假定天底以外的原方向")
	}

	twice, err := Express(rolled, core.AttitudeModeVelocityRollToZenith)
	if err != nil {
		t.Fatal(err)
	}
	for i := range in {
		wantTwice := umath.Vec3{X: in[i].Normal.X, Y: -in[i].Normal.Y, Z: -in[i].Normal.Z}
		if twice[i].Normal != wantTwice {
			t.Fatalf("%s 两次 −π/2 旋转后 %+v, 想要 %+v", in[i].Name, twice[i].Normal, wantTwice)
		}
	}
}

func TestExpressRejectsNonFiniteNormals(t *testing.T) {
	cases := []struct {
		name   string
		mode   string
		normal umath.Vec3
	}{
		{name: "nadir nan y", mode: core.AttitudeModeNadirPointing, normal: umath.Vec3{Y: math.NaN()}},
		{name: "nadir inf z", mode: core.AttitudeModeNadirPointing, normal: umath.Vec3{Z: math.Inf(1)}},
		{name: "roll nan y", mode: core.AttitudeModeVelocityRollToZenith, normal: umath.Vec3{Y: math.NaN()}},
		{name: "roll inf x", mode: core.AttitudeModeVelocityRollToZenith, normal: umath.Vec3{X: math.Inf(-1), Y: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := []geometry.Surface{{Name: "wing", Normal: tc.normal, Area: 0.12}}
			got, err := Express(in, tc.mode)
			if err == nil {
				t.Fatalf("非有限法向应拒绝, got %+v", got)
			}
			if !strings.Contains(err.Error(), "姿态模式没有得到有限法向") {
				t.Fatalf("错误 = %v", err)
			}
			if got != nil {
				t.Fatalf("失败时不应返回表面副本: %+v", got)
			}
			if in[0].Area != 0.12 {
				t.Fatal("失败路径改写了输入表面")
			}
		})
	}

	if _, err := Express([]geometry.Surface{{Name: "wing", Normal: umath.Vec3{Y: 1}}}, ""); err == nil {
		t.Fatal("空模式词应拒绝")
	}
	if _, err := Summary(""); err == nil {
		t.Fatal("空模式词不应有说明")
	}
}
