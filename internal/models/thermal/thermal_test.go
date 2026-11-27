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

func TestGeneratingSurfaceSolarAbsorptanceScalesTheExistingResidual(t *testing.T) {
	// β = π/2 时太阳一直沿 +Y，没有地影。帆板法向 +Y，天底分量为 0，反照为 0。
	// 天顶散热面的太阳余弦和天底分量都是 0，不吸收外热流。
	// 热流应等于负载加上已经存在的吸收减电转换残差。这不是新的热项。
	est := environment.Estimate{BetaRad: math.Pi / 2}
	radiator := geometry.Surface{
		Name: "rad", Role: geometry.RoleRadiator, Area: 0.2,
		Normal: umath.Vec3{Z: -1}, SolarAbsorptance: 0.2, IREmissivity: 0.85,
	}
	array := func(alpha float64) geometry.Surface {
		return geometry.Surface{
			Name: "wing", Role: geometry.RoleSolarArray, Area: 0.12,
			Normal: umath.Vec3{Y: 1}, SolarAbsorptance: alpha, IREmissivity: 0.85,
			CellEfficiency: 0.3, PackingFactor: 0.9, GeneratesPower: true,
		}
	}
	balance := func(alpha float64) float64 {
		absorbed := 1361 * 0.12 * alpha
		electric := 1361 * 0.12 * 0.3 * 0.9
		residual := absorbed - electric
		if residual < 0 {
			residual = 0
		}
		q := 30 + residual
		return math.Pow(q/(stefanBoltzmann*0.2*0.85), 0.25)
	}
	high, err := SteadyEnvelopeN([]geometry.Surface{array(0.92), radiator}, est, 1361, 0.3, 230, 30, 1, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	low, err := SteadyEnvelopeN([]geometry.Surface{array(0.6), radiator}, est, 1361, 0.3, 230, 30, 1, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	wantHigh := balance(0.92)
	wantLow := balance(0.6)
	if !high.LowPresent || !low.LowPresent || high.ClampedArrayHeat || low.ClampedArrayHeat {
		t.Fatalf("吸收率 0.92 与 0.6 都应给出未钳制的温度: %+v %+v", high, low)
	}
	if math.Abs(high.LowK-wantHigh) > 1e-6 || math.Abs(high.HighK-wantHigh) > 1e-6 {
		t.Fatalf("0.92 的温度 %g %g，残差公式 %g", high.LowK, high.HighK, wantHigh)
	}
	if math.Abs(low.LowK-wantLow) > 1e-6 || math.Abs(low.HighK-wantLow) > 1e-6 {
		t.Fatalf("0.6 的温度 %g %g，残差公式 %g", low.LowK, low.HighK, wantLow)
	}
	if high.LowK-low.LowK < 1 {
		t.Fatalf("降低帆板太阳吸收率没有让温度下降至少 1 K: %g -> %g", high.LowK, low.LowK)
	}
}

func TestMissingRadiatorStaysMissing(t *testing.T) {
	env := SteadyEnvelope(nil, environment.Estimate{}, 1361, 0.3, 230, 30, core.ArrayPointingBodyFixed)
	if env.LowPresent || env.HighPresent {
		t.Fatal("没有辐射器时温度应保持缺失")
	}
}
