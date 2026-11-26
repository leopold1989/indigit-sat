package thermal

import (
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestRadiatorBalanceUsesStefanBoltzmann(t *testing.T) {
	// 只有负载、没有外热流时，温度应等于 (Q/(σ ε A))^(1/4)。这不是热真空试验结果。
	surfaces := []geometry.Surface{{
		Name:         "rad",
		Role:         geometry.RoleRadiator,
		Area:         1,
		Normal:       umath.Vec3{Y: 1},
		IREmissivity: 1,
	}}
	env := SteadyEnvelope(surfaces, environment.Estimate{}, 0, 0, 0, 100, core.ArrayPointingBodyFixed)
	want := math.Pow(100/stefanBoltzmann, 0.25)
	if !env.LowPresent || !env.HighPresent {
		t.Fatal("恒定热流应给出温度")
	}
	if math.Abs(env.LowK-want) > 1e-6 || math.Abs(env.HighK-want) > 1e-6 {
		t.Fatalf("温度 %g %g，公式值 %g", env.LowK, env.HighK, want)
	}
}

func TestMissingRadiatorStaysMissing(t *testing.T) {
	env := SteadyEnvelope(nil, environment.Estimate{}, 1361, 0.3, 230, 30, core.ArrayPointingBodyFixed)
	if env.LowPresent || env.HighPresent {
		t.Fatal("没有辐射器时温度应保持缺失")
	}
}
