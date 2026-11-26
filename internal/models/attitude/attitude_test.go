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

func TestNadirPointingLeavesBodyNormal(t *testing.T) {
	in := []geometry.Surface{{Name: "wing", Normal: umath.Vec3{Y: 1}}}
	got, err := Express(in, core.AttitudeModeNadirPointing)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Normal != (umath.Vec3{Y: 1}) {
		t.Fatalf("法向 = %+v", got[0].Normal)
	}
	if in[0].Normal != (umath.Vec3{Y: 1}) {
		t.Fatal("输入法向被改写")
	}
}

func TestVelocityRollPointsPlusYAtZenith(t *testing.T) {
	in := []geometry.Surface{
		{Name: "plus_y", Normal: umath.Vec3{Y: 1}},
		{Name: "minus_y", Normal: umath.Vec3{Y: -1}},
		{Name: "plus_x", Normal: umath.Vec3{X: 1}},
	}
	got, err := Express(in, core.AttitudeModeVelocityRollToZenith)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Normal != (umath.Vec3{Z: -1}) {
		t.Fatalf("+Y 落到 %+v，假定天顶是 -Z", got[0].Normal)
	}
	if got[1].Normal != (umath.Vec3{Z: 1}) {
		t.Fatalf("-Y 落到 %+v", got[1].Normal)
	}
	if got[2].Normal != (umath.Vec3{X: 1}) {
		t.Fatalf("+X 落到 %+v", got[2].Normal)
	}
	sun := environment.SunDirection(0, 0)
	if math.Abs(got[0].Normal.Dot(sun)-1) > 1e-12 {
		t.Fatalf("β=0、ψ=0 时天顶帆板入射余弦 = %g", got[0].Normal.Dot(sun))
	}
	if math.Abs(in[0].Normal.Dot(sun)) > 1e-12 {
		t.Fatal("未旋转的 +Y 法向在这一太阳方向上不应有入射")
	}
}

func TestUnknownModeRejects(t *testing.T) {
	if _, err := Express(nil, "controlled"); err == nil {
		t.Fatal("未知模式应拒绝")
	}
	if _, err := Summary("6dof"); err == nil {
		t.Fatal("未知模式不应有说明")
	}
}

func TestApplicabilityNamesTheModes(t *testing.T) {
	text := Applicability()
	for _, phrase := range []string{
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"nadir_pointing",
		"velocity_roll_to_zenith",
		"not a 6-DOF state",
		"not a control law",
		"no attitude integrator",
	} {
		if !strings.Contains(text, phrase) {
			t.Fatalf("适用域缺少 %s", phrase)
		}
	}
}
