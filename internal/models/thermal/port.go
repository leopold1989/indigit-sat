package thermal

import (
	"github.com/leopold1989/indigit-sat/internal/kernel"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

// NodeEnvelope 是热包络端口。
// 第一方实现计算现有稳态节点的温度包络，以及效率修正要读的帆板样本温度。
// 默认仍是两个节点。可选导热和已发表线性网络沿用已经发表的公式。本端口不另写平衡方程。
type NodeEnvelope interface {
	kernel.Identity
	Steady(Request) (Nodes, error)
	ArraySamples(Request) ([]SampleTemperature, error)
}

// Request 是热包络端口的输入，字段与现有函数参数相同。
// ArrayBodyWPerK 为 0 时帆板节点仍不交换热量。
// BodyRadiatorWPerK 为 0 时散热面仍留在本体节点。
// ArrayRadiatorWPerK 大于 0 时走已发表的线性导热网络；0 仍走原来的单项导热路径。
type Request struct {
	Surfaces           []geometry.Surface
	Estimate           environment.Estimate
	Solar              float64
	Albedo             float64
	EarthIR            float64
	BusLoad            float64
	Samples            int
	Pointing           string
	ArrayBodyWPerK     float64
	BodyRadiatorWPerK  float64
	ArrayRadiatorWPerK float64
}

// SteadyNodesEnvelope 是编译进核心的第一方热包络。
// 帆板到散热面导热为正时调用已发表网络。导热为 0 时调用孤立节点函数。
// 帆板到本体导热为正时调用已有的耦合函数。
type SteadyNodesEnvelope struct{}

func (SteadyNodesEnvelope) ID() string   { return kernel.ThermalEnvelopeID }
func (SteadyNodesEnvelope) Role() string { return kernel.RoleAuthoritative }

func (SteadyNodesEnvelope) Steady(in Request) (Nodes, error) {
	if in.ArrayRadiatorWPerK > 0 {
		return SteadyNetwork(in.Surfaces, in.Estimate, in.Solar, in.Albedo, in.EarthIR, in.BusLoad, in.Samples, in.Pointing, in.ArrayBodyWPerK, in.BodyRadiatorWPerK, in.ArrayRadiatorWPerK)
	}
	if in.ArrayBodyWPerK == 0 {
		return SteadyNodesN(in.Surfaces, in.Estimate, in.Solar, in.Albedo, in.EarthIR, in.BusLoad, in.Samples, in.Pointing, in.BodyRadiatorWPerK)
	}
	return SteadyNodesArrayBody(in.Surfaces, in.Estimate, in.Solar, in.Albedo, in.EarthIR, in.BusLoad, in.Samples, in.Pointing, in.ArrayBodyWPerK, in.BodyRadiatorWPerK)
}

func (SteadyNodesEnvelope) ArraySamples(in Request) ([]SampleTemperature, error) {
	if in.ArrayRadiatorWPerK > 0 {
		return NetworkArraySampleTemperatures(in.Surfaces, in.Estimate, in.Solar, in.Albedo, in.EarthIR, in.BusLoad, in.Samples, in.Pointing, in.ArrayBodyWPerK, in.BodyRadiatorWPerK, in.ArrayRadiatorWPerK)
	}
	if in.ArrayBodyWPerK == 0 {
		return ArraySampleTemperatures(in.Surfaces, in.Estimate, in.Solar, in.Albedo, in.EarthIR, in.BusLoad, in.Samples, in.Pointing)
	}
	return CoupledArraySampleTemperatures(in.Surfaces, in.Estimate, in.Solar, in.Albedo, in.EarthIR, in.BusLoad, in.Samples, in.Pointing, in.ArrayBodyWPerK, in.BodyRadiatorWPerK)
}

var _ NodeEnvelope = SteadyNodesEnvelope{}
