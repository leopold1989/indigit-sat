package thermal

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func zenithArray() geometry.Surface {
	return geometry.Surface{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 0.12,
		Normal: umath.Vec3{Z: -1}, SolarAbsorptance: 0.92, IREmissivity: 0.85,
		CellEfficiency: 0.3, PackingFactor: 0.9, SubstrateSolarAbsorptance: 0.4,
		GeneratesPower: true, ThermalRole: core.ThermalExposed,
	}
}

func zenithRadiator() geometry.Surface {
	return geometry.Surface{
		Name: "rad", Role: geometry.RoleRadiator, Area: 0.2,
		Normal: umath.Vec3{Z: -1}, SolarAbsorptance: 0.2, IREmissivity: 0.85,
		ThermalRole: core.ThermalExposed,
	}
}

func exposedBody() geometry.Surface {
	return geometry.Surface{
		Name: "+Y", Role: geometry.RoleBody, Area: 0.06,
		Normal: umath.Vec3{Y: 1}, SolarAbsorptance: 0.5, IREmissivity: 0.8,
		ThermalRole: core.ThermalExposed,
	}
}

func TestApplicabilityKeepsThermalHonestyLabels(t *testing.T) {
	text := Applicability()
	for _, phrase := range []string{
		"circular SSO approximation",
		"two steady nodes",
		"not a flight prediction",
		"not a Thermal Desktop replacement",
		"SAT-REQ-005",
		"missing rather than 0 K",
		"source assumed",
	} {
		if !strings.Contains(text, phrase) {
			t.Fatalf("热适用域缺少 %s", phrase)
		}
	}
	if strings.Contains(text, "SAT-REQ-007") {
		t.Fatal("热适用域不应写成 SAT-REQ-007 已满足")
	}
	if strings.Contains(text, "scientifically accepted input") && !strings.Contains(text, "not a scientifically accepted input") {
		t.Fatal("热适用域应保持未验证措辞")
	}
}

func TestArraySampleTemperaturesPresentOnZenithWingAndMissingInEclipse(t *testing.T) {
	surfaces := []geometry.Surface{zenithArray(), zenithRadiator()}
	noon := environment.Estimate{BetaRad: 0}
	got, err := ArraySampleTemperatures(surfaces, noon, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Present {
		t.Fatalf("ψ=0 的天顶帆板应给出温度: %+v", got)
	}
	coeff := 0.92*(1-0.3)*0.9 + 0.4*(1-0.9)
	q := 1361 * 0.12 * coeff
	want := math.Pow(q/(stefanBoltzmann*0.12*0.85), 0.25)
	if math.Abs(got[0].K-want) > 1e-6 {
		t.Fatalf("帆板样本温度 %g，公式 %g", got[0].K, want)
	}
	if got[0].K <= 0 {
		t.Fatal("存在的温度必须是正开尔文")
	}

	eclipsed := environment.Estimate{BetaRad: 0, EclipseHalfAngleRad: math.Pi / 2}
	samples, err := ArraySampleTemperatures(surfaces, eclipsed, 1361, 0.3, 230, 30, 4, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 4 {
		t.Fatalf("样本数 %d", len(samples))
	}
	present := 0
	missing := 0
	for i, sample := range samples {
		psi := environment.PsiAt(i, 4)
		if environment.InEclipse(psi, eclipsed.EclipseHalfAngleRad) {
			if sample.Present || sample.K != 0 {
				t.Fatalf("地影样本 %d 应保持缺失，不写成 0 K: %+v", i, sample)
			}
			missing++
			continue
		}
		if !sample.Present || sample.K <= 0 {
			t.Fatalf("日照样本 %d 应给出正温度: %+v", i, sample)
		}
		present++
	}
	if present == 0 || missing == 0 {
		t.Fatalf("这一轨应同时有日照和地影样本: present=%d missing=%d", present, missing)
	}

	nodes := SteadyNodes(surfaces, noon, 1361, 0, 0, 30, core.ArrayPointingBodyFixed)
	if !nodes.Array.HighPresent || nodes.Array.HighK <= 0 {
		t.Fatal("发表路径上的天顶帆板应给出最高温度")
	}
	if nodes.Array.LowPresent && (nodes.Array.LowK <= 0 || nodes.Array.LowK > nodes.Array.HighK) {
		t.Fatalf("帆板包络最低温度不合法: %+v", nodes.Array)
	}
	if !nodes.Array.LowPresent && nodes.Array.LowK != 0 {
		t.Fatal("缺失的帆板最低温度不应写成非零开尔文")
	}
}

func TestSteadyNodesSwallowsInvalidPointingAndRejectsBadConductance(t *testing.T) {
	surfaces := []geometry.Surface{zenithArray(), zenithRadiator()}
	empty := SteadyNodes(surfaces, environment.Estimate{}, 1361, 0, 0, 30, "spinning")
	if empty != (Nodes{}) {
		t.Fatalf("SteadyNodes 遇到未知指向应返回空节点: %+v", empty)
	}
	if _, err := SteadyNodesN(surfaces, environment.Estimate{}, 1361, 0, 0, 30, 0, core.ArrayPointingBodyFixed, 0); err == nil {
		t.Fatal("样本数 0 应拒绝")
	}
	if _, err := SteadyNodesN(surfaces, environment.Estimate{}, 1361, 0, 0, 30, -3, core.ArrayPointingBodyFixed, 0); err == nil {
		t.Fatal("负样本数应拒绝")
	}
	if _, err := SteadyNodesN(surfaces, environment.Estimate{}, 1361, 0, 0, 30, 1, "spinning", 0); err == nil {
		t.Fatal("未知帆板指向应拒绝")
	}
	if _, err := ArraySampleTemperatures(surfaces, environment.Estimate{}, 1361, 0, 0, 30, 0, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("帆板样本温度在样本数 0 时应拒绝")
	}
	if _, err := ArraySampleTemperatures(surfaces, environment.Estimate{}, 1361, 0, 0, 30, 1, "spinning"); err == nil {
		t.Fatal("帆板样本温度在未知指向时应拒绝")
	}

	ok, err := SteadyNodesN(surfaces, environment.Estimate{}, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !ok.Body.LowPresent {
		t.Fatal("只有负载时应给出本体温度")
	}
	for _, conductance := range []float64{-1, math.NaN(), math.Inf(1)} {
		got, err := SteadyNodesN(surfaces, environment.Estimate{}, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, conductance)
		if err == nil {
			t.Fatalf("导热 %g 应拒绝, got %+v", conductance, got)
		}
		if !strings.Contains(err.Error(), "本体到散热面的导热必须是有限的非负数") {
			t.Fatalf("导热 %g 错误 = %v", conductance, err)
		}
		if got != (Nodes{}) {
			t.Fatalf("失败时不应返回包络: %+v", got)
		}
	}
}

func TestAbsorbHeatRejectsSharedFactorsUnknownRolesAndInvalidEfficiency(t *testing.T) {
	left := zenithArray()
	right := zenithArray()
	right.Name = "wing-b"
	right.IamB0 = 0.4
	if _, _, err := heatAt([]geometry.Surface{left, right, zenithRadiator()}, environment.Estimate{}, 0, 1361, 0, 0, 30, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("两翼入射角修正不同应拒绝")
	}
	right = zenithArray()
	right.Name = "wing-b"
	right.EOLDegradation = 0.03
	if _, _, err := heatAt([]geometry.Surface{left, right, zenithRadiator()}, environment.Estimate{}, 0, 1361, 0, 0, 30, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("两翼寿命末期退化不同应拒绝")
	}

	aged := zenithArray()
	aged.CellEfficiency = 1.5
	aged.EOLDegradation = 0.03
	if _, _, err := heatAt([]geometry.Surface{aged, zenithRadiator()}, environment.Estimate{}, 0, 1361, 0, 0, 30, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("寿命末期之后效率超出 [0, 1] 应拒绝")
	}

	unknown := geometry.Surface{Name: "payload", Role: "payload", Area: 0.01, Normal: umath.Vec3{X: 1}, IREmissivity: 0.5}
	if _, _, err := heatAt([]geometry.Surface{unknown, zenithRadiator()}, environment.Estimate{}, 0, 0, 0, 0, 30, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("未知角色不能进入两个热节点")
	} else if !strings.Contains(err.Error(), "不能进入两个热节点") {
		t.Fatalf("未知角色错误 = %v", err)
	}
	if _, _, err := heatSplit([]geometry.Surface{unknown, zenithRadiator()}, environment.Estimate{}, 0, 0, 0, 0, 30, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("未知角色不能进入拆分热节点")
	} else if !strings.Contains(err.Error(), "不能进入热节点") {
		t.Fatalf("拆分未知角色错误 = %v", err)
	}
	if emittingArea([]geometry.Surface{unknown}, false) != 0 || emittingArea([]geometry.Surface{unknown}, true) != 0 {
		t.Fatal("未知角色不应计入任一节点的 εA")
	}
	if emitsInfrared(unknown) {
		t.Fatal("未知角色不应发射红外")
	}

	occludedRad := zenithRadiator()
	occludedRad.ThermalRole = core.ThermalOccluded
	if emitsInfrared(occludedRad) {
		t.Fatal("遮挡散热面不应发射")
	}
	if emittingAreaRole([]geometry.Surface{occludedRad}, geometry.RoleRadiator) != 0 {
		t.Fatal("遮挡散热面不应计入散热节点 εA")
	}

	if _, err := SteadyNodesN([]geometry.Surface{left, right, zenithRadiator()}, environment.Estimate{}, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0); err == nil {
		t.Fatal("孤立求解应把共同系数错误传出")
	}
	if _, err := ArraySampleTemperatures([]geometry.Surface{left, right}, environment.Estimate{}, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("帆板样本温度应拒绝不一致的寿命末期退化")
	}
}

func TestIAMClampZerosDirectBeamWithoutTouchingAlbedo(t *testing.T) {
	// β = π/2 时太阳沿 +Y。法向取小的 +Y 分量，使入射余弦为 0.1，并把 iam_b0=5 的割线式钳成 0。
	est := environment.Estimate{BetaRad: math.Pi / 2}
	normal := umath.Vec3{Y: 0.1, Z: math.Sqrt(1 - 0.01)}
	plain := geometry.Surface{
		Name: "wing", Role: geometry.RoleSolarArray, Area: 0.12,
		Normal: normal, SolarAbsorptance: 0.92, IREmissivity: 0.85,
		CellEfficiency: 0.3, PackingFactor: 0.9, SubstrateSolarAbsorptance: 0.4, GeneratesPower: true,
	}
	clamped := plain
	clamped.IamB0 = 5
	_, plainQ, err := heatAt([]geometry.Surface{plain}, est, 0, 1361, 0.3, 230, 0, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	_, clampQ, err := heatAt([]geometry.Surface{clamped}, est, 0, 1361, 0.3, 230, 0, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	nadir := normal.Z
	albedo := 0.3 * 1361 * 0.12 * 0.92 * nadir
	earth := 230 * 0.12 * 0.85 * nadir
	if math.Abs(clampQ-(albedo+earth)) > 1e-9 {
		t.Fatalf("钳成 0 的直射后帆板热流 %g，只剩反照和地球红外 %g", clampQ, albedo+earth)
	}
	if clampQ >= plainQ {
		t.Fatalf("入射角修正钳制后热流没有下降: %g -> %g", plainQ, clampQ)
	}
	if clampQ <= 0 {
		t.Fatal("反照和地球红外仍应留下正热流")
	}
}

func TestSunFacingArrayUsesSunDirectionAndKeepsBodyFixedFaces(t *testing.T) {
	array := zenithArray()
	array.Normal = umath.Vec3{Y: 1}
	body := exposedBody()
	radiator := zenithRadiator()
	surfaces := []geometry.Surface{array, body, radiator}
	est := environment.Estimate{BetaRad: 0}
	fixedBody, fixedArray, err := heatAt(surfaces, est, 0, 1361, 0, 0, 30, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	sunBody, sunArray, err := heatAt(surfaces, est, 0, 1361, 0, 0, 30, core.ArrayPointingSunFacing)
	if err != nil {
		t.Fatal(err)
	}
	if sunArray <= fixedArray {
		t.Fatalf("ψ=0 时 sun_facing 应让原先侧向的帆板得到直射: %g -> %g", fixedArray, sunArray)
	}
	if math.Abs(sunBody-fixedBody) > 1e-9 {
		t.Fatalf("sun_facing 不应改写本体面和散热面热流: %g -> %g", fixedBody, sunBody)
	}
	coeff := 0.92*(1-0.3)*0.9 + 0.4*(1-0.9)
	wantArray := 1361 * 0.12 * coeff
	if math.Abs(sunArray-wantArray) > 1e-9 {
		t.Fatalf("sun_facing 日照帆板热流 %g，入射余弦 1 的拆分公式 %g", sunArray, wantArray)
	}
}

func TestOccludedBodyFaceStaysOutOfAbsorption(t *testing.T) {
	exposed := exposedBody()
	occluded := exposed
	occluded.Name = "-Z"
	occluded.Normal = umath.Vec3{Z: -1}
	occluded.ThermalRole = core.ThermalOccluded
	est := environment.Estimate{BetaRad: 0}
	bodyOnly, _, err := heatAt([]geometry.Surface{exposed, zenithRadiator()}, est, 0, 1361, 0.3, 230, 30, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	withOccluded, _, err := heatAt([]geometry.Surface{exposed, occluded, zenithRadiator()}, est, 0, 1361, 0.3, 230, 30, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(withOccluded-bodyOnly) > 1e-12 {
		t.Fatalf("遮挡本体面改变了本体热流: %g -> %g", bodyOnly, withOccluded)
	}
	if emittingArea([]geometry.Surface{occluded}, false) != 0 {
		t.Fatal("遮挡本体面不应计入本体 εA")
	}
}

func TestSteadyRadiatorNodeRejectsGuardsAndKeepsMissingEnvelope(t *testing.T) {
	surfaces := []geometry.Surface{exposedBody(), zenithRadiator(), zenithArray()}
	if _, err := steadyRadiatorNode(surfaces, environment.Estimate{}, 0, 0, 0, 30, 0, core.ArrayPointingBodyFixed, 2); err == nil {
		t.Fatal("散热节点样本数 0 应拒绝")
	}
	if _, err := steadyRadiatorNode(surfaces, environment.Estimate{}, 0, 0, 0, 30, 1, "spinning", 2); err == nil {
		t.Fatal("散热节点未知指向应拒绝")
	}
	left := zenithArray()
	right := zenithArray()
	right.IamB0 = 1
	if _, err := steadyRadiatorNode([]geometry.Surface{left, right, zenithRadiator(), exposedBody()}, environment.Estimate{}, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 2); err == nil {
		t.Fatal("散热节点应拒绝不一致的入射角修正")
	}
	right = zenithArray()
	right.EOLDegradation = 0.2
	if _, err := steadyRadiatorNode([]geometry.Surface{left, right, zenithRadiator(), exposedBody()}, environment.Estimate{}, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 2); err == nil {
		t.Fatal("散热节点应拒绝不一致的寿命末期退化")
	}
	unknown := geometry.Surface{Name: "payload", Role: "payload", Area: 0.01, Normal: umath.Vec3{X: 1}}
	if _, err := steadyRadiatorNode([]geometry.Surface{unknown, exposedBody(), zenithRadiator()}, environment.Estimate{}, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 2); err == nil {
		t.Fatal("散热节点应拒绝未知角色")
	}

	noRadiator, err := SteadyNodesN([]geometry.Surface{exposedBody(), zenithArray()}, environment.Estimate{}, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !noRadiator.RadiatorNode {
		t.Fatal("正导热仍应标记散热节点路径")
	}
	if noRadiator.Body.LowPresent || noRadiator.Radiator.LowPresent {
		t.Fatal("没有散热发射面积时耦合温度应保持缺失")
	}

	split, err := SteadyNodesN(surfaces, environment.Estimate{BetaRad: 0}, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 2)
	if err != nil {
		t.Fatal(err)
	}
	isolated, err := SteadyNodesN(surfaces, environment.Estimate{BetaRad: 0}, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0)
	if err != nil {
		t.Fatal(err)
	}
	if split.Array != isolated.Array {
		t.Fatalf("散热节点路径应复制孤立帆板包络: %+v %+v", split.Array, isolated.Array)
	}
	if !split.Body.LowPresent || !split.Radiator.LowPresent {
		t.Fatal("正导热应给出本体和散热温度")
	}
}
