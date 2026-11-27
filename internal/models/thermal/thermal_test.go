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
	nodes := SteadyNodes(surfaces, environment.Estimate{}, 0, 0, 0, 100, core.ArrayPointingBodyFixed)
	want := math.Pow(100/stefanBoltzmann, 0.25)
	env := nodes.Body
	if !env.LowPresent || !env.HighPresent {
		t.Fatal("恒定热流应给出本体节点温度")
	}
	if math.Abs(env.LowK-want) > 1e-6 || math.Abs(env.HighK-want) > 1e-6 {
		t.Fatalf("本体温度 %g %g，公式值 %g", env.LowK, env.HighK, want)
	}
	if nodes.Array.LowPresent || nodes.Array.HighPresent {
		t.Fatal("没有帆板时帆板节点应保持缺失")
	}
}

func TestDoublingRadiatorAreaLowersTheBalance(t *testing.T) {
	// 只有负载时，面积加倍使平衡温度按 2^(-1/4) 下降。这不是热真空试验。
	base := SteadyNodes([]geometry.Surface{{
		Name:         "rad",
		Role:         geometry.RoleRadiator,
		Area:         0.2,
		Normal:       umath.Vec3{Z: -1},
		IREmissivity: 0.85,
	}}, environment.Estimate{}, 0, 0, 0, 30, core.ArrayPointingBodyFixed).Body
	wide := SteadyNodes([]geometry.Surface{{
		Name:         "rad",
		Role:         geometry.RoleRadiator,
		Area:         0.4,
		Normal:       umath.Vec3{Z: -1},
		IREmissivity: 0.85,
	}}, environment.Estimate{}, 0, 0, 0, 30, core.ArrayPointingBodyFixed).Body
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
		return SteadyNodes([]geometry.Surface{{
			Name:         "rad",
			Role:         geometry.RoleRadiator,
			Area:         0.2,
			Normal:       umath.Vec3{Z: -1},
			IREmissivity: eps,
		}}, environment.Estimate{}, 0, 0, 230, 30, core.ArrayPointingBodyFixed).Body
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
		return SteadyNodes([]geometry.Surface{{
			Name:         "rad",
			Role:         geometry.RoleRadiator,
			Area:         0.2,
			Normal:       umath.Vec3{Z: 1},
			IREmissivity: eps,
		}}, environment.Estimate{}, 0, 0, 230, 30, core.ArrayPointingBodyFixed).Body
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
	// β = π/2 时太阳一直沿 +Y，没有地影。帆板法向 +Y，天底分量为 0，反照不进入。
	// 天顶散热面的太阳余弦和天底分量都是 0，不吸收外热流。
	// 直射残差是电池区 α_sc*(1-η)*F_p 加基板区 α_k*(1-F_p)，不再减去功率账的电功率，也不再钳成 0。
	est := environment.Estimate{BetaRad: math.Pi / 2}
	radiator := geometry.Surface{
		Name: "rad", Role: geometry.RoleRadiator, Area: 0.2,
		Normal: umath.Vec3{Z: -1}, SolarAbsorptance: 0.2, IREmissivity: 0.85,
	}
	array := func(alpha float64) geometry.Surface {
		return geometry.Surface{
			Name: "wing", Role: geometry.RoleSolarArray, Area: 0.12,
			Normal: umath.Vec3{Y: 1}, SolarAbsorptance: alpha, IREmissivity: 0.85,
			CellEfficiency: 0.3, PackingFactor: 0.9, SubstrateSolarAbsorptance: 0.4, GeneratesPower: true,
		}
	}
	balance := func(alpha float64) float64 {
		coeff := alpha*(1-0.3)*0.9 + 0.4*(1-0.9)
		q := 1361 * 0.12 * coeff
		epsA := 0.12 * 0.85
		return math.Pow(q/(stefanBoltzmann*epsA), 0.25)
	}
	high, err := SteadyNodesN([]geometry.Surface{array(0.92), radiator}, est, 1361, 0.3, 230, 30, 1, core.ArrayPointingBodyFixed, 0)
	if err != nil {
		t.Fatal(err)
	}
	low, err := SteadyNodesN([]geometry.Surface{array(0.6), radiator}, est, 1361, 0.3, 230, 30, 1, core.ArrayPointingBodyFixed, 0)
	if err != nil {
		t.Fatal(err)
	}
	wantHigh := balance(0.92)
	wantLow := balance(0.6)
	if !high.Array.LowPresent || !low.Array.LowPresent {
		t.Fatalf("吸收率 0.92 与 0.6 都应给出帆板温度: %+v %+v", high.Array, low.Array)
	}
	if math.Abs(high.Array.LowK-wantHigh) > 1e-6 || math.Abs(high.Array.HighK-wantHigh) > 1e-6 {
		t.Fatalf("0.92 的帆板温度 %g %g，拆分公式 %g", high.Array.LowK, high.Array.HighK, wantHigh)
	}
	if math.Abs(low.Array.LowK-wantLow) > 1e-6 || math.Abs(low.Array.HighK-wantLow) > 1e-6 {
		t.Fatalf("0.6 的帆板温度 %g %g，拆分公式 %g", low.Array.LowK, low.Array.HighK, wantLow)
	}
	if high.Array.LowK-low.Array.LowK < 1 {
		t.Fatalf("降低帆板太阳吸收率没有让帆板温度下降至少 1 K: %g -> %g", high.Array.LowK, low.Array.LowK)
	}
	bodyWant := math.Pow(30/(stefanBoltzmann*0.2*0.85), 0.25)
	if !high.Body.LowPresent || math.Abs(high.Body.LowK-bodyWant) > 1e-6 || math.Abs(low.Body.LowK-bodyWant) > 1e-6 {
		t.Fatalf("帆板吸收率不应改变本体节点: %g %g，公式 %g", high.Body.LowK, low.Body.LowK, bodyWant)
	}
}

func TestGeneratingSurfaceAlbedoStaysWholeFace(t *testing.T) {
	// 法向同时有 +Y 与天底分量。直射用拆分系数，反照仍用整面 α_sc，不乘 (1-η)。
	est := environment.Estimate{BetaRad: math.Pi / 2}
	normal := umath.Vec3{Y: 0.6, Z: 0.8}
	array := geometry.Surface{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 0.12,
		Normal: normal, SolarAbsorptance: 0.92, IREmissivity: 0.85,
		CellEfficiency: 0.3, PackingFactor: 0.9, SubstrateSolarAbsorptance: 0.4, GeneratesPower: true,
	}
	radiator := geometry.Surface{
		Name: "rad", Role: geometry.RoleRadiator, Area: 0.2,
		Normal: umath.Vec3{Z: -1}, SolarAbsorptance: 0.2, IREmissivity: 0.85,
	}
	coeff := 0.92*(1-0.3)*0.9 + 0.4*(1-0.9)
	direct := 1361 * 0.12 * coeff * 0.6
	albedo := 0.3 * 1361 * 0.12 * 0.92 * 0.8
	splitAlbedo := 0.3 * 1361 * 0.12 * coeff * 0.8
	earth := 230 * 0.12 * 0.85 * 0.8
	if math.Abs(albedo-splitAlbedo) < 1e-6 {
		t.Fatal("这个样本应能区分整面反照和拆分反照")
	}
	q := direct + albedo + earth
	epsA := 0.12 * 0.85
	want := math.Pow(q/(stefanBoltzmann*epsA), 0.25)
	nodes, err := SteadyNodesN([]geometry.Surface{array, radiator}, est, 1361, 0.3, 230, 30, 1, core.ArrayPointingBodyFixed, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !nodes.Array.LowPresent || math.Abs(nodes.Array.LowK-want) > 1e-6 || math.Abs(nodes.Array.HighK-want) > 1e-6 {
		t.Fatalf("帆板温度 %g %g，整面反照公式 %g", nodes.Array.LowK, nodes.Array.HighK, want)
	}
	bodyWant := math.Pow(30/(stefanBoltzmann*0.2*0.85), 0.25)
	if !nodes.Body.LowPresent || math.Abs(nodes.Body.LowK-bodyWant) > 1e-6 {
		t.Fatalf("本体温度 %g，负载公式 %g", nodes.Body.LowK, bodyWant)
	}
}

func TestLowCellAbsorptanceIsNotClampedToZero(t *testing.T) {
	// 旧式 α-η*F_p 在这里是负的，会钳成 0。拆分系数 α*(1-η)*F_p 仍为正，不再钳制。
	est := environment.Estimate{BetaRad: math.Pi / 2}
	array := geometry.Surface{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 0.12,
		Normal: umath.Vec3{Y: 1}, SolarAbsorptance: 0.2, IREmissivity: 0.85,
		CellEfficiency: 0.9, PackingFactor: 1, SubstrateSolarAbsorptance: 0.4, GeneratesPower: true,
	}
	radiator := geometry.Surface{
		Name: "rad", Role: geometry.RoleRadiator, Area: 0.2,
		Normal: umath.Vec3{Z: -1}, IREmissivity: 0.85,
	}
	coeff := 0.2 * (1 - 0.9) * 1
	if 0.2-0.9*1 >= 0 || coeff <= 0 {
		t.Fatal("这个样本应落在旧钳制区，并且新系数为正")
	}
	q := 1361 * 0.12 * coeff
	epsA := 0.12 * 0.85
	want := math.Pow(q/(stefanBoltzmann*epsA), 0.25)
	nodes, err := SteadyNodesN([]geometry.Surface{array, radiator}, est, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !nodes.Array.LowPresent || math.Abs(nodes.Array.LowK-want) > 1e-6 {
		t.Fatalf("帆板温度 %g，未钳制公式 %g", nodes.Array.LowK, want)
	}
	bodyWant := math.Pow(30/(stefanBoltzmann*0.2*0.85), 0.25)
	if !nodes.Body.LowPresent || math.Abs(nodes.Body.LowK-bodyWant) > 1e-6 {
		t.Fatalf("本体温度 %g，负载公式 %g", nodes.Body.LowK, bodyWant)
	}
}

func TestMissingEmittingAreaStaysMissing(t *testing.T) {
	nodes := SteadyNodes(nil, environment.Estimate{}, 1361, 0.3, 230, 30, core.ArrayPointingBodyFixed)
	if nodes.Body.LowPresent || nodes.Body.HighPresent || nodes.Array.LowPresent || nodes.Array.HighPresent {
		t.Fatal("没有发射面时两个节点都应保持缺失")
	}
	occluded := SteadyNodes([]geometry.Surface{{
		Name: "-Z", Role: geometry.RoleBody, Area: 0.02,
		Normal: umath.Vec3{Z: -1}, IREmissivity: 0.8, ThermalRole: core.ThermalOccluded,
	}}, environment.Estimate{}, 0, 0, 0, 30, core.ArrayPointingBodyFixed)
	if occluded.Body.LowPresent || occluded.Body.HighPresent || occluded.Array.LowPresent || occluded.Array.HighPresent {
		t.Fatal("只有遮挡本体面时两个节点都应保持缺失")
	}
}

func TestExposedBodyAndArrayRejectHeat(t *testing.T) {
	// 只有负载。天顶散热面、朝 +Y 的帆板和暴露的 +Y 本体面都发射。
	// 遮挡的 -Z 面积不进入 εA。这不是热真空试验。
	radiator := geometry.Surface{
		Name: "rad", Role: geometry.RoleRadiator, Area: 0.2,
		Normal: umath.Vec3{Z: -1}, IREmissivity: 0.85, ThermalRole: core.ThermalExposed,
	}
	array := geometry.Surface{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 0.12,
		Normal: umath.Vec3{Y: 1}, IREmissivity: 0.85, ThermalRole: core.ThermalExposed,
		GeneratesPower: true,
	}
	body := geometry.Surface{
		Name: "+Y", Role: geometry.RoleBody, Area: 0.06,
		Normal: umath.Vec3{Y: 1}, SolarAbsorptance: 0.5, IREmissivity: 0.8,
		ThermalRole: core.ThermalExposed,
	}
	occluded := geometry.Surface{
		Name: "-Z", Role: geometry.RoleBody, Area: 0.02,
		Normal: umath.Vec3{Z: -1}, IREmissivity: 0.8, ThermalRole: core.ThermalOccluded,
	}
	bodyEps := 0.2*0.85 + 0.06*0.8
	want := math.Pow(30/(stefanBoltzmann*bodyEps), 0.25)
	nodes := SteadyNodes([]geometry.Surface{array, body, occluded, radiator}, environment.Estimate{}, 0, 0, 230, 30, core.ArrayPointingBodyFixed)
	if !nodes.Body.LowPresent || math.Abs(nodes.Body.LowK-want) > 1e-6 || math.Abs(nodes.Body.HighK-want) > 1e-6 {
		t.Fatalf("本体温度 %g %g，含暴露本体面的公式 %g", nodes.Body.LowK, nodes.Body.HighK, want)
	}
	if nodes.Array.LowPresent || nodes.Array.HighPresent {
		t.Fatal("没有外热流时帆板节点应保持缺失，不写成 0 K")
	}
	radiatorOnly := SteadyNodes([]geometry.Surface{radiator}, environment.Estimate{}, 0, 0, 230, 30, core.ArrayPointingBodyFixed)
	withArray := SteadyNodes([]geometry.Surface{array, radiator}, environment.Estimate{}, 0, 0, 230, 30, core.ArrayPointingBodyFixed)
	if !radiatorOnly.Body.LowPresent || math.Abs(withArray.Body.LowK-radiatorOnly.Body.LowK) > 1e-9 {
		t.Fatalf("帆板发射改变了本体节点: %g -> %g", radiatorOnly.Body.LowK, withArray.Body.LowK)
	}
	if nodes.Body.LowK >= radiatorOnly.Body.LowK-1 {
		t.Fatalf("加入暴露本体面发射后本体温度没有下降至少 1 K: %g -> %g", radiatorOnly.Body.LowK, nodes.Body.LowK)
	}
	occluded.IREmissivity = 0.2
	same := SteadyNodes([]geometry.Surface{array, body, occluded, radiator}, environment.Estimate{}, 0, 0, 230, 30, core.ArrayPointingBodyFixed)
	if math.Abs(same.Body.LowK-nodes.Body.LowK) > 1e-9 {
		t.Fatalf("遮挡面发射率改变了本体温度: %g -> %g", nodes.Body.LowK, same.Body.LowK)
	}
}

func TestEOLRaisesCellRegionResidualOnly(t *testing.T) {
	surface := geometry.Surface{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 2, Normal: umath.Vec3{Y: 1},
		SolarAbsorptance: 0.92, SubstrateSolarAbsorptance: 0.4, IREmissivity: 0.85,
		CellEfficiency: 0.3, PackingFactor: 0.9, GeneratesPower: true,
	}
	est := environment.Estimate{BetaRad: math.Pi / 2}
	plain := SteadyNodes([]geometry.Surface{surface}, est, 1000, 0, 0, 0, core.ArrayPointingBodyFixed)
	aged := surface
	aged.EOLDegradation = 0.03
	moved := SteadyNodes([]geometry.Surface{aged}, est, 1000, 0, 0, 0, core.ArrayPointingBodyFixed)
	if !plain.Array.HighPresent || !moved.Array.HighPresent {
		t.Fatal("直射残差应给出帆板温度")
	}
	plainCell := 0.92 * (1 - 0.3) * 0.9
	agedCell := 0.92 * (1 - 0.3*0.97) * 0.9
	substrate := 0.4 * (1 - 0.9)
	want := (agedCell + substrate) / (plainCell + substrate)
	ratio := math.Pow(moved.Array.HighK/plain.Array.HighK, 4)
	if math.Abs(ratio-want) > 1e-9 {
		t.Fatalf("直射残差比 %g，期望 %g", ratio, want)
	}
	if moved.Array.HighK <= plain.Array.HighK {
		t.Fatal("有效效率下降后帆板温度没有上升")
	}
	if plain.Body.LowPresent || moved.Body.LowPresent {
		t.Fatal("帆板直射不应进入本体节点")
	}
}

func TestIAMScalesGeneratingDirectResidualOnly(t *testing.T) {
	surface := geometry.Surface{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 2, Normal: umath.Vec3{Y: 1},
		SolarAbsorptance: 0.7, IREmissivity: 0.85, CellEfficiency: 0.3, PackingFactor: 0.8, GeneratesPower: true,
	}
	est := environment.Estimate{BetaRad: math.Asin(0.8)}
	plain := SteadyNodes([]geometry.Surface{surface}, est, 1000, 0, 0, 0, core.ArrayPointingBodyFixed)
	scaled := surface
	scaled.IamB0 = 0.5
	moved := SteadyNodes([]geometry.Surface{scaled}, est, 1000, 0, 0, 0, core.ArrayPointingBodyFixed)
	iam := 1 - 0.5*(1/0.8-1)
	if !plain.Array.LowPresent || !moved.Array.LowPresent {
		t.Fatal("直射残差应给出帆板温度")
	}
	ratio := math.Pow(moved.Array.LowK/plain.Array.LowK, 4)
	if math.Abs(ratio-iam) > 1e-9 {
		t.Fatalf("直射残差缩放 %g，期望修正 %g", ratio, iam)
	}
	if plain.Body.LowPresent || moved.Body.LowPresent {
		t.Fatal("帆板直射不应进入本体节点")
	}
	face := geometry.Surface{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 1, Normal: umath.Vec3{Y: 0.6, Z: 0.8},
		SolarAbsorptance: 1, CellEfficiency: 0.3, PackingFactor: 1, GeneratesPower: true,
	}
	dimmed := face
	dimmed.IamB0 = 3
	_, plainQ, err := heatAt([]geometry.Surface{face}, environment.Estimate{}, 0, 1000, 0.2, 0, 0, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	_, movedQ, err := heatAt([]geometry.Surface{dimmed}, environment.Estimate{}, 0, 1000, 0.2, 0, 0, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	if plainQ == 0 || math.Abs(movedQ-plainQ) > 1e-9 {
		t.Fatalf("直射余弦为 0 时反照被入射角修正改写: %g -> %g", plainQ, movedQ)
	}
}
