package arraypoint

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

func TestBodyFixedKeepsStoredNormal(t *testing.T) {
	stored := umath.Vec3{Y: 1}
	sun := environment.SunDirection(0, 0)
	got, err := IncidenceNormal(core.ArrayPointingBodyFixed, true, stored, sun)
	if err != nil {
		t.Fatal(err)
	}
	if got != stored {
		t.Fatalf("法向 = %+v", got)
	}
	if math.Abs(got.Dot(sun)) > 1e-12 {
		t.Fatal("β=0、ψ=0 时本体 +Y 不应看见天顶太阳")
	}
}

func TestSunFacingUsesSunDirectionOnGeneratingSurfaces(t *testing.T) {
	stored := umath.Vec3{Y: 1}
	sun := environment.SunDirection(0.4, 1.2)
	got, err := IncidenceNormal(core.ArrayPointingSunFacing, true, stored, sun)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got.Dot(sun)-1) > 1e-12 {
		t.Fatalf("对日入射余弦 = %g", got.Dot(sun))
	}
	if stored != (umath.Vec3{Y: 1}) {
		t.Fatal("存储法向被改写")
	}
	body, err := IncidenceNormal(core.ArrayPointingSunFacing, false, stored, sun)
	if err != nil {
		t.Fatal(err)
	}
	if body != stored {
		t.Fatalf("非发电表面被改成 %+v", body)
	}
}

func TestUnknownPointingRejects(t *testing.T) {
	if _, err := IncidenceNormal("tracking_law", true, umath.Vec3{Y: 1}, umath.Vec3{Z: -1}); err == nil {
		t.Fatal("未知指向应拒绝")
	}
	if _, err := Summary("6dof"); err == nil {
		t.Fatal("未知指向不应有说明")
	}
}

func TestApplicabilityNamesTheModes(t *testing.T) {
	text := Applicability()
	for _, phrase := range []string{
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"body_fixed",
		"sun_facing",
		"not a gimbal mechanism",
		"not a 6-DOF state",
		"not a control law",
		"not a shared hinge",
		"no array-drive integrator",
		"eclipse samples still contribute 0 W",
	} {
		if !strings.Contains(text, phrase) {
			t.Fatalf("适用域缺少 %s", phrase)
		}
	}
}
