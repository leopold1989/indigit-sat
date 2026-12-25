package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/kernel"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

// Ports 是发表组装路径上的三份计算内核。
// 它们是 Go interface，不是插件宿主，也不扫描目录或加载进程外模块。
type Ports struct {
	Illumination environment.Illumination
	Thermal      thermal.NodeEnvelope
	Ledger       ledger.PowerLedger
}

// DefaultPorts 返回发表路径上的三份第一方内核。
// 角色必须是 authoritative，标识必须是第一方名字。
func DefaultPorts() (Ports, error) {
	light, heat, book, err := authoritativeKernels()
	if err != nil {
		return Ports{}, err
	}
	return Ports{Illumination: light, Thermal: heat, Ledger: book}, nil
}

func requirePorts(ports Ports) error {
	if ports.Illumination == nil {
		return fmt.Errorf("发表路径缺少内核 %s", kernel.IlluminationID)
	}
	if ports.Thermal == nil {
		return fmt.Errorf("发表路径缺少内核 %s", kernel.ThermalEnvelopeID)
	}
	if ports.Ledger == nil {
		return fmt.Errorf("发表路径缺少内核 %s", kernel.PowerLedgerID)
	}
	return nil
}
