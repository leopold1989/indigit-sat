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

func coupledSurfaces() []geometry.Surface {
	return []geometry.Surface{exposedBody(), zenithRadiator(), zenithArray()}
}

func TestArrayBodyAndCoupledSamplesRejectInvalidInputs(t *testing.T) {
	surfaces := coupledSurfaces()
	est := environment.Estimate{}
	for _, arrayBody := range []float64{0, -0.1, math.NaN(), math.Inf(-1)} {
		if _, err := SteadyNodesArrayBody(surfaces, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, arrayBody, 0); err == nil {
			t.Fatalf("帆板到本体导热 %g 应拒绝", arrayBody)
		}
		if _, err := CoupledArraySampleTemperatures(surfaces, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, arrayBody, 0); err == nil {
			t.Fatalf("耦合帆板样本在导热 %g 时应拒绝", arrayBody)
		}
	}
	for _, bodyRadiator := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := SteadyNodesArrayBody(surfaces, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, bodyRadiator); err == nil {
			t.Fatalf("本体到散热面导热 %g 应拒绝", bodyRadiator)
		} else if !strings.Contains(err.Error(), "本体到散热面的导热必须是有限的非负数") {
			t.Fatalf("本体到散热面导热错误 = %v", err)
		}
		if _, err := CoupledArraySampleTemperatures(surfaces, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, bodyRadiator); err == nil {
			t.Fatalf("耦合帆板样本在本体导热 %g 时应拒绝", bodyRadiator)
		}
	}
	if _, err := SteadyNodesArrayBody(surfaces, est, 0, 0, 0, 30, 0, core.ArrayPointingBodyFixed, 0.05, 0); err == nil {
		t.Fatal("耦合求解样本数 0 应拒绝")
	}
	if _, err := CoupledArraySampleTemperatures(surfaces, est, 0, 0, 0, 30, 0, core.ArrayPointingBodyFixed, 0.05, 0); err == nil {
		t.Fatal("耦合帆板样本数 0 应拒绝")
	}
	if _, err := SteadyNodesArrayBody(surfaces, est, 0, 0, 0, 30, 1, "spinning", 0.05, 0); err == nil {
		t.Fatal("耦合求解未知指向应拒绝")
	}
	if _, err := CoupledArraySampleTemperatures(surfaces, est, 0, 0, 0, 30, 1, "spinning", 0.05, 2); err == nil {
		t.Fatal("耦合帆板样本未知指向应拒绝")
	}

	left := zenithArray()
	right := zenithArray()
	right.IamB0 = 0.2
	if _, err := CoupledArraySampleTemperatures([]geometry.Surface{left, right, zenithRadiator(), exposedBody()}, est, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, 0); err == nil {
		t.Fatal("耦合帆板样本应拒绝不一致的入射角修正")
	}
	right = zenithArray()
	right.EOLDegradation = 0.1
	if _, err := SteadyNodesArrayBody([]geometry.Surface{left, right, zenithRadiator(), exposedBody()}, est, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, 2); err == nil {
		t.Fatal("三节点求解应拒绝不一致的寿命末期退化")
	}
	unknown := geometry.Surface{Name: "payload", Role: "payload", Area: 0.01, Normal: umath.Vec3{X: 1}}
	if _, err := SteadyNodesArrayBody([]geometry.Surface{unknown, exposedBody(), zenithRadiator(), zenithArray()}, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, 0); err == nil {
		t.Fatal("耦合求解应拒绝未知角色")
	}
	if _, err := CoupledArraySampleTemperatures([]geometry.Surface{unknown, exposedBody(), zenithRadiator(), zenithArray()}, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, 2); err == nil {
		t.Fatal("三节点帆板样本应拒绝未知角色")
	}
}

func TestCoupledArraySamplesStayMissingWithoutPositiveHeat(t *testing.T) {
	surfaces := coupledSurfaces()
	cold, err := CoupledArraySampleTemperatures(surfaces, environment.Estimate{}, 0, 0, 0, 0, 3, core.ArrayPointingBodyFixed, 0.05, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(cold) != 3 {
		t.Fatalf("样本数 %d", len(cold))
	}
	for i, sample := range cold {
		if sample.Present || sample.K != 0 {
			t.Fatalf("无热流样本 %d 应保持缺失: %+v", i, sample)
		}
	}
	nodes, err := SteadyNodesArrayBody(surfaces, environment.Estimate{}, 0, 0, 0, 0, 3, core.ArrayPointingBodyFixed, 0.05, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !nodes.RadiatorNode {
		t.Fatal("两条导热都为正时应标记散热节点")
	}
	if nodes.Array.LowPresent || nodes.Body.LowPresent || nodes.Radiator.LowPresent {
		t.Fatal("无正热流时三节点包络应保持缺失")
	}

	hot, err := CoupledArraySampleTemperatures(surfaces, environment.Estimate{BetaRad: 0}, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hot) != 1 || !hot[0].Present || hot[0].K <= 0 {
		t.Fatalf("有热流时应给出耦合帆板温度: %+v", hot)
	}
	coupled, err := SteadyNodesArrayBody(surfaces, environment.Estimate{BetaRad: 0}, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, 0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(hot[0].K-coupled.Array.LowK) > 1e-9 {
		t.Fatalf("单样本耦合温度 %g 与包络 %g 不一致", hot[0].K, coupled.Array.LowK)
	}
}

func TestNetworkRejectsInvalidInputsAndKeepsMissingSamples(t *testing.T) {
	surfaces := coupledSurfaces()
	est := environment.Estimate{}
	for _, arrayRadiator := range []float64{0, -0.2, math.NaN()} {
		if _, err := SteadyNetwork(surfaces, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0, 0, arrayRadiator); err == nil {
			t.Fatalf("帆板到散热面导热 %g 应拒绝", arrayRadiator)
		}
		if _, err := NetworkArraySampleTemperatures(surfaces, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0, 0, arrayRadiator); err == nil {
			t.Fatalf("网络帆板样本在导热 %g 时应拒绝", arrayRadiator)
		}
	}
	for _, pair := range [][2]float64{{-0.1, 0}, {0, -0.1}, {math.NaN(), 0}, {0, math.Inf(1)}} {
		if _, err := SteadyNetwork(surfaces, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, pair[0], pair[1], 0.04); err == nil {
			t.Fatalf("已发表导热 %g %g 应拒绝", pair[0], pair[1])
		} else if !strings.Contains(err.Error(), "已发表导热必须是有限的非负数") {
			t.Fatalf("已发表导热错误 = %v", err)
		}
		if _, err := NetworkArraySampleTemperatures(surfaces, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, pair[0], pair[1], 0.04); err == nil {
			t.Fatalf("网络帆板样本应拒绝已发表导热 %g %g", pair[0], pair[1])
		}
	}
	if _, err := SteadyNetwork(surfaces, est, 0, 0, 0, 30, 0, core.ArrayPointingBodyFixed, 0, 0, 0.04); err == nil {
		t.Fatal("网络样本数 0 应拒绝")
	}
	if _, err := NetworkArraySampleTemperatures(surfaces, est, 0, 0, 0, 30, -1, core.ArrayPointingBodyFixed, 0, 0, 0.04); err == nil {
		t.Fatal("网络帆板样本负数应拒绝")
	}
	if _, err := SteadyNetwork(surfaces, est, 0, 0, 0, 30, 1, "spinning", 0.05, 2, 0.04); err == nil {
		t.Fatal("网络未知指向应拒绝")
	}
	if _, err := NetworkArraySampleTemperatures(surfaces, est, 0, 0, 0, 30, 1, "spinning", 0, 0, 0.04); err == nil {
		t.Fatal("网络帆板样本未知指向应拒绝")
	}
	unknown := geometry.Surface{Name: "payload", Role: "payload", Area: 0.01, Normal: umath.Vec3{X: 1}}
	if _, err := SteadyNetwork([]geometry.Surface{unknown, exposedBody(), zenithRadiator(), zenithArray()}, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, 2, 0.04); err == nil {
		t.Fatal("网络求解应拒绝未知角色")
	}
	if _, err := NetworkArraySampleTemperatures([]geometry.Surface{unknown, exposedBody(), zenithRadiator(), zenithArray()}, est, 0, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0, 0, 0.04); err == nil {
		t.Fatal("网络帆板样本应拒绝未知角色")
	}

	cold, err := NetworkArraySampleTemperatures(surfaces, est, 0, 0, 0, 0, 2, core.ArrayPointingBodyFixed, 0, 0, 0.04)
	if err != nil {
		t.Fatal(err)
	}
	for i, sample := range cold {
		if sample.Present || sample.K != 0 {
			t.Fatalf("网络无热流样本 %d 应保持缺失: %+v", i, sample)
		}
	}
	missing, err := SteadyNetwork([]geometry.Surface{exposedBody(), zenithArray()}, est, 1361, 0, 0, 30, 1, core.ArrayPointingBodyFixed, 0.05, 0, 0.04)
	if err != nil {
		t.Fatal(err)
	}
	if !missing.RadiatorNode {
		t.Fatal("正的帆板到散热面导热应标记散热节点")
	}
	if missing.Array.LowPresent || missing.Body.LowPresent || missing.Radiator.LowPresent {
		t.Fatal("没有散热发射面积时网络温度应保持缺失")
	}
}

func TestDecoupledBodyNetworkConservesHeatAndIsolatesTheBody(t *testing.T) {
	surfaces := coupledSurfaces()
	est := environment.Estimate{BetaRad: 0}
	nodes, err := SteadyNetwork(surfaces, est, 1361, 0, 230, 40, 1, core.ArrayPointingBodyFixed, 0, 0, 0.04)
	if err != nil {
		t.Fatal(err)
	}
	if !nodes.RadiatorNode || !nodes.Array.LowPresent || !nodes.Body.LowPresent || !nodes.Radiator.LowPresent {
		t.Fatalf("只开帆板到散热面导热时应给出三个节点: %+v", nodes)
	}
	bodyQ, radQ, err := heatSplit(surfaces, est, 0, 1361, 0, 230, 40, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	_, arrayQ, err := heatAt(surfaces, est, 0, 1361, 0, 230, 40, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	epsA := emittingArea(surfaces, true)
	epsB := emittingAreaRole(surfaces, geometry.RoleBody)
	epsR := emittingAreaRole(surfaces, geometry.RoleRadiator)
	ta, tr := nodes.Array.LowK, nodes.Radiator.LowK
	tb := nodes.Body.LowK
	leftA := stefanBoltzmann*epsA*math.Pow(ta, 4) + 0.04*(ta-tr)
	leftR := stefanBoltzmann*epsR*math.Pow(tr, 4) + 0.04*(tr-ta)
	if math.Abs(leftA-arrayQ) > 1e-8 || math.Abs(leftR-radQ) > 1e-8 {
		t.Fatalf("帆板-散热残差 %g %g，热流 %g %g", leftA, leftR, arrayQ, radQ)
	}
	wantBody := math.Pow(bodyQ/(stefanBoltzmann*epsB), 0.25)
	if math.Abs(tb-wantBody) > 1e-6 {
		t.Fatalf("解耦本体温度 %g，孤立平衡 %g", tb, wantBody)
	}
	if math.Abs((leftA+leftR)-(arrayQ+radQ)) > 1e-8 {
		t.Fatal("帆板到散热面导热没有在这两个节点之间抵消")
	}

	direct := decoupledBody(epsA, epsB, epsR, arrayQ, bodyQ, radQ, 0.04)
	if !direct.arrayOK || !direct.bodyOK || !direct.radOK || !direct.radiator {
		t.Fatalf("decoupledBody 应给出三个正温度: %+v", direct)
	}
	if math.Abs(direct.arrayK-ta) > 1e-9 || math.Abs(direct.bodyK-tb) > 1e-9 || math.Abs(direct.radK-tr) > 1e-9 {
		t.Fatalf("decoupledBody %+v 与网络包络不一致", direct)
	}
	cold := decoupledBody(epsA, epsB, epsR, 0, 0, 0, 0.04)
	if cold.arrayOK || cold.bodyOK || cold.radOK || cold.arrayK != 0 || cold.bodyK != 0 || cold.radK != 0 {
		t.Fatalf("非正热流的解耦样本应保持缺失: %+v", cold)
	}
	noBody := decoupledBody(epsA, 0, epsR, arrayQ, bodyQ, radQ, 0.04)
	if noBody.bodyOK || !noBody.arrayOK || !noBody.radOK {
		t.Fatalf("没有本体发射面积时本体应缺失、另外两节点仍可求解: %+v", noBody)
	}

	samples, err := NetworkArraySampleTemperatures(surfaces, est, 1361, 0, 230, 40, 1, core.ArrayPointingBodyFixed, 0, 0, 0.04)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 1 || !samples[0].Present || math.Abs(samples[0].K-ta) > 1e-9 {
		t.Fatalf("解耦网络帆板样本 %+v，包络 %g", samples, ta)
	}
}

func TestPublishedNetworkWithPartialConductorsConservesHeat(t *testing.T) {
	surfaces := coupledSurfaces()
	est := environment.Estimate{BetaRad: 0}
	nodes, err := SteadyNetwork(surfaces, est, 1361, 0, 0, 40, 1, core.ArrayPointingBodyFixed, 0.05, 0, 0.04)
	if err != nil {
		t.Fatal(err)
	}
	if !nodes.Array.LowPresent || !nodes.Body.LowPresent || !nodes.Radiator.LowPresent {
		t.Fatal("帆板到本体与帆板到散热面同时为正时应给出三个节点")
	}
	bodyQ, radQ, err := heatSplit(surfaces, est, 0, 1361, 0, 0, 40, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	_, arrayQ, err := heatAt(surfaces, est, 0, 1361, 0, 0, 40, core.ArrayPointingBodyFixed)
	if err != nil {
		t.Fatal(err)
	}
	ta, tb, tr := nodes.Array.LowK, nodes.Body.LowK, nodes.Radiator.LowK
	epsA := emittingArea(surfaces, true)
	epsB := emittingAreaRole(surfaces, geometry.RoleBody)
	epsR := emittingAreaRole(surfaces, geometry.RoleRadiator)
	leftA := stefanBoltzmann*epsA*math.Pow(ta, 4) + 0.05*(ta-tb) + 0.04*(ta-tr)
	leftB := stefanBoltzmann*epsB*math.Pow(tb, 4) + 0.05*(tb-ta)
	leftR := stefanBoltzmann*epsR*math.Pow(tr, 4) + 0.04*(tr-ta)
	if math.Abs(leftA-arrayQ) > 1e-8 || math.Abs(leftB-bodyQ) > 1e-8 || math.Abs(leftR-radQ) > 1e-8 {
		t.Fatalf("部分导体残差 %g %g %g，热流 %g %g %g", leftA, leftB, leftR, arrayQ, bodyQ, radQ)
	}
	solvedA, solvedB, solvedR, ok := networkTemperatures(epsA, epsB, epsR, arrayQ, bodyQ, radQ, 0.05, 0, 0.04)
	if !ok {
		t.Fatal("部分导体网络应收敛")
	}
	if math.Abs(solvedA-ta) > 1e-9 || math.Abs(solvedB-tb) > 1e-9 || math.Abs(solvedR-tr) > 1e-9 {
		t.Fatalf("networkTemperatures %g %g %g 与包络 %g %g %g 不一致", solvedA, solvedB, solvedR, ta, tb, tr)
	}
}

func TestSolverHelpersRejectNonPhysicalInputsAndSwapPivots(t *testing.T) {
	if _, _, _, ok := threeTemperatures(0, 1, 1, 10, 10, 10, 0.05, 2); ok {
		t.Fatal("帆板 εA 为 0 时三节点不应求解")
	}
	if _, _, _, ok := threeTemperatures(1, 1, 1, -1, 0, 0, 0.05, 2); ok {
		t.Fatal("非正总热流时三节点不应求解")
	}
	if _, _, _, ok := threeTemperatures(1, 1, 1, math.NaN(), 10, 10, 0.05, 2); ok {
		t.Fatal("非有限总热流时三节点不应求解")
	}
	if _, _, _, ok := threeTemperatures(1e-320, 1e-320, 1e-320, 1e308, 1e308, 1e308, 0.05, 2); ok {
		t.Fatal("起始温度非有限时三节点不应求解")
	}
	if _, _, ok := coupledTemperatures(0, 1, 10, 10, 2); ok {
		t.Fatal("本体 εA 为 0 时两节点不应求解")
	}
	if _, _, ok := coupledTemperatures(1, 1, 0, 0, 2); ok {
		t.Fatal("非正总热流时两节点不应求解")
	}
	if _, _, ok := coupledTemperatures(1, 1, math.Inf(1), 1, 2); ok {
		t.Fatal("非有限总热流时两节点不应求解")
	}
	if _, _, ok := coupledTemperatures(1e-320, 1e-320, 1e308, 1e308, 2); ok {
		t.Fatal("起始温度非有限时两节点不应求解")
	}
	if _, _, _, ok := networkTemperatures(1, 1, 1, 10, 10, 10, -0.1, 0, 0.04); ok {
		t.Fatal("负的帆板到本体导热不应进入网络温度")
	}
	if _, _, _, ok := networkTemperatures(1, 1, 0, 10, 10, 10, 0.05, 2, 0.04); ok {
		t.Fatal("散热 εA 为 0 时网络不应求解")
	}
	if _, _, _, ok := networkTemperatures(1, 1, 1, 0, 0, 0, 0.05, 2, 0.04); ok {
		t.Fatal("非正总热流时网络不应求解")
	}
	if _, _, _, ok := networkTemperatures(1, 1, 1, math.NaN(), 1, 1, 0.05, 2, 0.04); ok {
		t.Fatal("非有限总热流时网络不应求解")
	}

	ta, tb, tr, ok := threeTemperatures(1, 1, 1, 80, 40, 20, 0.05, 2)
	if !ok || ta <= 0 || tb <= 0 || tr <= 0 {
		t.Fatalf("可解的三节点温度 %g %g %g ok=%v", ta, tb, tr, ok)
	}
	leftA := stefanBoltzmann*math.Pow(ta, 4) + 0.05*(ta-tb)
	leftB := stefanBoltzmann*math.Pow(tb, 4) + 0.05*(tb-ta) + 2*(tb-tr)
	leftR := stefanBoltzmann*math.Pow(tr, 4) + 2*(tr-tb)
	if math.Abs(leftA-80) > 1e-8 || math.Abs(leftB-40) > 1e-8 || math.Abs(leftR-20) > 1e-8 {
		t.Fatalf("三节点公式残差 %g %g %g", leftA, leftB, leftR)
	}

	x, y, z, ok := solveLinear3([3][3]float64{
		{0.1, 1, 0},
		{2, 1, 0},
		{0, 0, 1},
	}, [3]float64{1.1, 3, 4})
	if !ok {
		t.Fatal("需要主元交换的线性组应可解")
	}
	if math.Abs(x-1) > 1e-12 || math.Abs(y-1) > 1e-12 || math.Abs(z-4) > 1e-12 {
		t.Fatalf("主元交换后的解 %g %g %g", x, y, z)
	}
	if _, _, _, ok := solveLinear3([3][3]float64{
		{1, 0, 0},
		{1, 0, 0},
		{0, 0, 1},
	}, [3]float64{1, 1, 1}); ok {
		t.Fatal("奇异矩阵应拒绝")
	}
	if _, _, _, ok := solveLinear3([3][3]float64{
		{math.NaN(), 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}, [3]float64{1, 1, 1}); ok {
		t.Fatal("非有限主元应拒绝")
	}
	if _, _, _, ok := solveLinear3([3][3]float64{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}, [3]float64{math.Inf(1), 1, 1}); ok {
		t.Fatal("非有限解应拒绝")
	}

	sample, err := coupledAt([]geometry.Surface{exposedBody(), zenithArray()}, environment.Estimate{}, 0, 0, 0, 0, 0, core.ArrayPointingBodyFixed, 0.05, 0)
	if err != nil {
		t.Fatal(err)
	}
	if sample.arrayOK || sample.bodyOK {
		t.Fatalf("无热流的耦合样本应保持缺失: %+v", sample)
	}
	split, err := coupledAt([]geometry.Surface{exposedBody(), zenithArray()}, environment.Estimate{BetaRad: 0}, 0, 1361, 0, 0, 30, core.ArrayPointingBodyFixed, 0.05, 2)
	if err != nil {
		t.Fatal(err)
	}
	if split.arrayOK || split.bodyOK || split.radOK || !split.radiator {
		t.Fatalf("没有散热面时三节点样本应保持缺失: %+v", split)
	}
}
