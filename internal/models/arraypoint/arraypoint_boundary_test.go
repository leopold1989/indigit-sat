package arraypoint

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

func TestSummaryDescribesBothPointingModes(t *testing.T) {
	body, err := Summary(core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{
		"array_pointing: body_fixed",
		"存储法向",
		"不是帆板驱动",
		"不是六自由度",
	} {
		if !strings.Contains(body, phrase) {
			t.Fatalf("body_fixed 说明缺少 %s: %s", phrase, body)
		}
	}

	sun, err := Summary(core.ArrayPointingSunFacing)
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{
		"array_pointing: sun_facing",
		"入射余弦为 1",
		"不是共用铰链",
		"表面中心不移动",
		"地影样本发电仍为 0",
		"不是帆板驱动",
		"不是六自由度",
	} {
		if !strings.Contains(sun, phrase) {
			t.Fatalf("sun_facing 说明缺少 %s: %s", phrase, sun)
		}
	}
	if body == sun {
		t.Fatal("两种指向说明不应相同")
	}
}

func TestSunFacingRejectsNonUnitSunOnGeneratingSurfaces(t *testing.T) {
	stored := umath.Vec3{Y: 1}
	bad := []struct {
		name string
		sun  umath.Vec3
	}{
		{name: "zero", sun: umath.Vec3{}},
		{name: "length two", sun: umath.Vec3{Z: -2}},
		{name: "nan", sun: umath.Vec3{X: math.NaN(), Y: 0, Z: -1}},
		{name: "inf", sun: umath.Vec3{X: math.Inf(1), Y: 0, Z: 0}},
		{name: "almost unit", sun: umath.Vec3{Z: -(1 + 2e-9)}},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			got, err := IncidenceNormal(core.ArrayPointingSunFacing, true, stored, tc.sun)
			if err == nil {
				t.Fatalf("非单位太阳方向应拒绝, got %+v", got)
			}
			if !strings.Contains(err.Error(), "太阳方向不是单位向量") {
				t.Fatalf("错误 = %v", err)
			}
			if got != (umath.Vec3{}) {
				t.Fatalf("失败时法向应为空, got %+v", got)
			}

			kept, err := IncidenceNormal(core.ArrayPointingSunFacing, false, stored, tc.sun)
			if err != nil {
				t.Fatal(err)
			}
			if kept != stored {
				t.Fatalf("非发电表面应保持存储法向, got %+v", kept)
			}

			fixed, err := IncidenceNormal(core.ArrayPointingBodyFixed, true, stored, tc.sun)
			if err != nil {
				t.Fatal(err)
			}
			if fixed != stored {
				t.Fatalf("body_fixed 不应检查太阳方向, got %+v", fixed)
			}
		})
	}
}

func TestSunFacingIncidenceCosineIsOneAcrossSunAndEclipsePsi(t *testing.T) {
	storedA := umath.Vec3{Y: 1}
	storedB := umath.Vec3{Y: -1}
	samples := []struct {
		beta float64
		psi  float64
	}{
		{beta: 0, psi: 0},
		{beta: 0.4, psi: 1.2},
		{beta: -0.3, psi: -math.Pi / 2},
		{beta: 0.2, psi: math.Pi},
	}
	halfAngle := 0.5
	if !environment.InEclipse(math.Pi, halfAngle) {
		t.Fatal("ψ=π 且半角 0.5 应在地影里")
	}
	if environment.InEclipse(0, halfAngle) {
		t.Fatal("ψ=0 不应在地影里")
	}

	for _, sample := range samples {
		sun := environment.SunDirection(sample.beta, sample.psi)
		if math.Abs(sun.Len()-1) > 1e-12 {
			t.Fatalf("太阳方向长度 = %g", sun.Len())
		}
		gotA, err := IncidenceNormal(core.ArrayPointingSunFacing, true, storedA, sun)
		if err != nil {
			t.Fatal(err)
		}
		gotB, err := IncidenceNormal(core.ArrayPointingSunFacing, true, storedB, sun)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(gotA.Dot(sun)-1) > 1e-12 || math.Abs(gotB.Dot(sun)-1) > 1e-12 {
			t.Fatalf("β=%g ψ=%g 入射余弦 = %g / %g", sample.beta, sample.psi, gotA.Dot(sun), gotB.Dot(sun))
		}
		if gotA != sun || gotB != sun {
			t.Fatalf("两翼应对准同一太阳方向: %+v / %+v", gotA, gotB)
		}
		if storedA != (umath.Vec3{Y: 1}) || storedB != (umath.Vec3{Y: -1}) {
			t.Fatal("存储法向被改写")
		}

		body, err := IncidenceNormal(core.ArrayPointingSunFacing, false, storedA, sun)
		if err != nil {
			t.Fatal(err)
		}
		if body != storedA {
			t.Fatalf("非发电表面被改成 %+v", body)
		}
	}
}

func TestBodyFixedIgnoresSunAndUnknownModeRejectsEmptyNormal(t *testing.T) {
	stored := umath.Vec3{X: 0, Y: 1, Z: 0}
	sun := environment.SunDirection(0.4, 1.2)
	got, err := IncidenceNormal(core.ArrayPointingBodyFixed, false, stored, sun)
	if err != nil {
		t.Fatal(err)
	}
	if got != stored {
		t.Fatalf("body_fixed 非发电表面 = %+v", got)
	}

	empty, err := IncidenceNormal("", true, stored, sun)
	if err == nil {
		t.Fatal("空指向应拒绝")
	}
	if empty != (umath.Vec3{}) {
		t.Fatalf("失败时法向应为空, got %+v", empty)
	}
	if _, err := Summary(""); err == nil {
		t.Fatal("空指向不应有说明")
	}
}
