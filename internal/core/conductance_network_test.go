package core

import (
	"math"
	"strings"
	"testing"
)

func TestCompactConductanceNetworkCanonicalizesAndDropsZeros(t *testing.T) {
	if compactConductanceNetwork(nil) != nil {
		t.Fatal("缺省网络应保持 nil")
	}
	empty := compactConductanceNetwork(&ConductanceNetwork{Note: "全零。", Couplings: []ConductanceCoupling{
		{From: NodeBody, To: NodeArray, ConductanceWPerK: 0},
	}})
	if empty != nil {
		t.Fatalf("全零网络应收到 nil，得到 %+v", empty)
	}

	got := compactConductanceNetwork(&ConductanceNetwork{
		Note: "无向导体。",
		Couplings: []ConductanceCoupling{
			{From: NodeRadiator, To: NodeBody, ConductanceWPerK: 1},
			{From: NodeRadiator, To: NodeArray, ConductanceWPerK: 0.04},
			{From: NodeBody, To: NodeArray, ConductanceWPerK: 0.02},
			{From: NodeArray, To: NodeRadiator, ConductanceWPerK: 0},
		},
	})
	if got == nil || len(got.Couplings) != 3 {
		t.Fatalf("紧凑网络 = %+v", got)
	}
	want := []ConductanceCoupling{
		{From: NodeArray, To: NodeBody, ConductanceWPerK: 0.02},
		{From: NodeArray, To: NodeRadiator, ConductanceWPerK: 0.04},
		{From: NodeBody, To: NodeRadiator, ConductanceWPerK: 1},
	}
	for i, c := range want {
		if got.Couplings[i] != c {
			t.Fatalf("couplings[%d] = %+v，想要 %+v", i, got.Couplings[i], c)
		}
	}

	illegal := &ConductanceNetwork{Note: "非法导体留给 Validate。", Couplings: []ConductanceCoupling{
		{From: "payload", To: NodeBody, ConductanceWPerK: 0.1},
	}}
	if compactConductanceNetwork(illegal) != illegal {
		t.Fatal("非法节点应保持原对象，不在编码阶段改写")
	}
	tooBig := &ConductanceNetwork{Note: "超上界。", Couplings: []ConductanceCoupling{
		{From: NodeArray, To: NodeBody, ConductanceWPerK: ConductanceNetworkMaxWPerK + 0.1},
	}}
	if compactConductanceNetwork(tooBig) != tooBig {
		t.Fatal("超上界导体应保持原对象")
	}
	nan := &ConductanceNetwork{Note: "非有限。", Couplings: []ConductanceCoupling{
		{From: NodeArray, To: NodeBody, ConductanceWPerK: math.NaN()},
	}}
	if compactConductanceNetwork(nan) != nan {
		t.Fatal("NaN 导体应保持原对象")
	}
}

func TestCanonicalEndpointsAndAuthorizedNodes(t *testing.T) {
	from, to, ok := canonicalEndpoints(NodeRadiator, NodeArray)
	if !ok || from != NodeArray || to != NodeRadiator {
		t.Fatalf("规范端点 = %s %s %v", from, to, ok)
	}
	if _, _, ok := canonicalEndpoints(NodeBody, NodeBody); ok {
		t.Fatal("同一节点不应成为一条导体")
	}
	if _, _, ok := canonicalEndpoints("payload", NodeBody); ok {
		t.Fatal("未授权节点应拒绝")
	}
	if !authorizedThermalNode(NodeArray) || !authorizedThermalNode(NodeBody) || !authorizedThermalNode(NodeRadiator) {
		t.Fatal("三个热节点都应授权")
	}
	if authorizedThermalNode("array_node") {
		t.Fatal("发表词以外的节点名不应授权")
	}
	if pairKey(NodeArray, NodeBody) != "array-body" {
		t.Fatalf("pairKey = %s", pairKey(NodeArray, NodeBody))
	}
}

func TestEffectiveConductancesMergesScalarFieldsAndNetwork(t *testing.T) {
	base := exampleAssumptions(t)
	arrayBody, bodyRadiator, arrayRadiator, err := EffectiveConductances(base)
	if err != nil {
		t.Fatal(err)
	}
	if arrayBody != 0 || bodyRadiator != 0 || arrayRadiator != 0 {
		t.Fatalf("默认导热 = %g %g %g", arrayBody, bodyRadiator, arrayRadiator)
	}

	scalar := base
	scalar.ArrayBodyConductanceWPerK = 0.04
	scalar.BodyRadiatorConductanceWPerK = 1
	arrayBody, bodyRadiator, arrayRadiator, err = EffectiveConductances(scalar)
	if err != nil {
		t.Fatal(err)
	}
	if arrayBody != 0.04 || bodyRadiator != 1 || arrayRadiator != 0 {
		t.Fatalf("单项导热 = %g %g %g", arrayBody, bodyRadiator, arrayRadiator)
	}

	network := base
	network.ConductanceNetwork = &ConductanceNetwork{
		Note: "三条已授权边。",
		Couplings: []ConductanceCoupling{
			{From: NodeRadiator, To: NodeArray, ConductanceWPerK: 0.04},
			{From: NodeBody, To: NodeArray, ConductanceWPerK: 0.03},
			{From: NodeRadiator, To: NodeBody, ConductanceWPerK: 1.2},
			{From: NodeArray, To: NodeBody, ConductanceWPerK: 0},
		},
	}
	arrayBody, bodyRadiator, arrayRadiator, err = EffectiveConductances(network)
	if err != nil {
		t.Fatal(err)
	}
	if arrayBody != 0.03 || bodyRadiator != 1.2 || arrayRadiator != 0.04 {
		t.Fatalf("网络导热 = %g %g %g", arrayBody, bodyRadiator, arrayRadiator)
	}
}

func TestEffectiveConductancesRejectsConflictsAndIllegalCouplings(t *testing.T) {
	base := exampleAssumptions(t)
	cases := []struct {
		name string
		a    Assumptions
		want string
	}{
		{
			name: "same node",
			a: Assumptions{ConductanceNetwork: &ConductanceNetwork{Couplings: []ConductanceCoupling{
				{From: NodeBody, To: NodeBody, ConductanceWPerK: 0.1},
			}}},
			want: "不同的已授权节点",
		},
		{
			name: "unknown node",
			a: Assumptions{ConductanceNetwork: &ConductanceNetwork{Couplings: []ConductanceCoupling{
				{From: "payload", To: NodeBody, ConductanceWPerK: 0.1},
			}}},
			want: "array、body 或 radiator",
		},
		{
			name: "conductance above 20",
			a: Assumptions{ConductanceNetwork: &ConductanceNetwork{Couplings: []ConductanceCoupling{
				{From: NodeArray, To: NodeBody, ConductanceWPerK: 20.1},
			}}},
			want: "[0, 20]",
		},
		{
			name: "duplicate pair",
			a: Assumptions{ConductanceNetwork: &ConductanceNetwork{Couplings: []ConductanceCoupling{
				{From: NodeArray, To: NodeBody, ConductanceWPerK: 0.02},
				{From: NodeBody, To: NodeArray, ConductanceWPerK: 0.03},
			}}},
			want: "同一对节点不能写两条导热",
		},
		{
			name: "array-body already scalar",
			a: Assumptions{
				ArrayBodyConductanceWPerK: 0.04,
				ConductanceNetwork: &ConductanceNetwork{Couplings: []ConductanceCoupling{
					{From: NodeArray, To: NodeBody, ConductanceWPerK: 0.02},
				}},
			},
			want: "array_body_conductance_w_per_k",
		},
		{
			name: "body-radiator already scalar",
			a: Assumptions{
				BodyRadiatorConductanceWPerK: 1,
				ConductanceNetwork: &ConductanceNetwork{Couplings: []ConductanceCoupling{
					{From: NodeBody, To: NodeRadiator, ConductanceWPerK: 0.5},
				}},
			},
			want: "body_radiator_conductance_w_per_k",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := EffectiveConductances(tc.a)
			if err == nil {
				t.Fatal("应拒绝")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误 %v，想要包含 %q", err, tc.want)
			}
		})
	}

	ok := base
	ok.ConductanceNetwork = &ConductanceNetwork{
		Note: "只发表帆板到散热面。",
		Couplings: []ConductanceCoupling{
			{From: NodeArray, To: NodeRadiator, ConductanceWPerK: 0.04},
		},
	}
	if err := validateConductanceNetwork(ok, 1); err != nil {
		t.Fatal(err)
	}
	s := exampleScheme(t)
	s.Assumptions = ok
	if err := Validate(s); err != nil {
		t.Fatal(err)
	}
}
