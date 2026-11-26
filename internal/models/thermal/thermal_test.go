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

func TestDoublingRadiatorAreaLowersTheBalance(t *testing.T) {
	// 只有负载时，面积加倍使平衡温度按 2^(-1/4) 下降。这不是热真空试验。
	base := SteadyEnvelope([]geometry.Surface{{
		Name:         "rad",
		Role:         geometry.RoleRadiator,
		Area:         0.2,
		Normal:       umath.Vec3{Z: -1},
		IREmissivity: 0.85,
	}}, environment.Estimate{}, 0, 0, 0, 30, core.ArrayPointingBodyFixed)
	wide := SteadyEnvelope([]geometry.Surface{{
		Name:         "rad",
		Role:         geometry.RoleRadiator,
		Area:         0.4,
		Normal:       umath.Vec3{Z: -1},
		IREmissivity: 0.85,
	}}, environment.Estimate{}, 0, 0, 0, 30, core.ArrayPointingBodyFixed)
	if !base.LowPresent || !wide.LowPresent {
		t.Fatal("恒定负载应给出温度")
	}
	want := base.LowK / math.Pow(2, 0.25)
	if math.Abs(wide.LowK-want) > 1e-6 || math.Abs(wide.HighK-want) > 1e-6 {
		t.Fatalf("加倍面积后温度 %g %g，公式值 %g", wide.LowK, wide.HighK, want)
	}
	if base.LowK-wide.LowK < 1 {
		t.Fatalf("面积加倍没有让温度下降至少 1 K: %g -> %g", base.LowK, wide.LowK)
	}
}

func TestEmissivityEntersRejectionAndEarthInfrared(t *testing.T) {
	// 天顶法向的天底分量为 0，地球红外吸收不随发射率改变，温度只随热辐射项变化。
	zenith := func(eps float64) Envelope {
		return SteadyEnvelope([]geometry.Surface{{
			Name:         "rad",
			Role:         geometry.RoleRadiator,
			Area:         0.2,
			Normal:       umath.Vec3{Z: -1},
			IREmissivity: eps,
		}}, environment.Estimate{}, 0, 0, 230, 30, core.ArrayPointingBodyFixed)
	}
	highEps := zenith(0.85)
	lowEps := zenith(0.5)
	if !highEps.LowPresent || !lowEps.LowPresent {
		t.Fatal("恒定负载应给出温度")
	}
	want := highEps.LowK * math.Pow(0.85/0.5, 0.25)
	if math.Abs(lowEps.LowK-want) > 1e-6 || math.Abs(lowEps.HighK-want) > 1e-6 {
		t.Fatalf("天顶面降低发射率后温度 %g %g，只计热辐射的公式值 %g", lowEps.LowK, lowEps.HighK, want)
	}
	// 朝向天底时，同一发射率还乘进地球红外吸收。净温度不是只改热辐射的那个比例。
	nadir := func(eps float64) Envelope {
		return SteadyEnvelope([]geometry.Surface{{
			Name:         "rad",
			Role:         geometry.RoleRadiator,
			Area:         0.2,
			Normal:       umath.Vec3{Z: 1},
			IREmissivity: eps,
		}}, environment.Estimate{}, 0, 0, 230, 30, core.ArrayPointingBodyFixed)
	}
	nadirHigh := nadir(0.85)
	nadirLow := nadir(0.5)
	rejectionOnly := nadirHigh.LowK * math.Pow(0.85/0.5, 0.25)
	if !nadirHigh.LowPresent || !nadirLow.LowPresent {
		t.Fatal("朝向天底的恒定热流应给出温度")
	}
	if math.Abs(nadirLow.LowK-rejectionOnly) < 1e-6 {
		t.Fatalf("朝向天底时净温度 %g 不应等于只改热辐射的 %g", nadirLow.LowK, rejectionOnly)
	}
}

func TestMissingRadiatorStaysMissing(t *testing.T) {
	env := SteadyEnvelope(nil, environment.Estimate{}, 1361, 0.3, 230, 30, core.ArrayPointingBodyFixed)
	if env.LowPresent || env.HighPresent {
		t.Fatal("没有辐射器时温度应保持缺失")
	}
}
