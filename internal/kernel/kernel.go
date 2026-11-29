// Package kernel 保存计算内核端口的共同身份。
//
// 这里的端口是 Go interface，不是网络 API。光照、热包络和功率账本的接口写在各自的模型包里。
// 第一方实现满足那些接口，并且是发表路径上唯一的权威输出。
// 本包不放置求解，不扫描目录，不调用 plugin.Open，也不加载进程外模块。
package kernel

import "fmt"

const (
	// RoleAuthoritative 是可以写入方案对照的角色。同一个量只保留这一份输出。
	RoleAuthoritative = "authoritative"
	// RoleReference 是单独标记的参考或替换实现。它不得覆盖权威输出。
	RoleReference = "reference"

	// IlluminationID 是第一方圆柱本影光照内核。
	IlluminationID = "environment.cylindrical_umbra"
	// ThermalEnvelopeID 是第一方稳态节点热包络。
	ThermalEnvelopeID = "thermal.steady_nodes"
	// PowerLedgerID 是第一方功率账本。
	PowerLedgerID = "ledger.power"
)

// Identity 是每个计算内核都要声明的名字和角色。
type Identity interface {
	ID() string
	Role() string
}

// RequireAuthoritative 在发表前核对内核。
// 标识必须是第一方名字，角色必须是 authoritative。
// 参考实现、空实现和其他名字都拒绝。调用方不得发布半份结果。
func RequireAuthoritative(id Identity, want string) error {
	if want == "" {
		return fmt.Errorf("发表路径缺少内核标识")
	}
	if id == nil {
		return fmt.Errorf("发表路径缺少内核 %s", want)
	}
	if id.Role() == RoleReference {
		return fmt.Errorf("内核 %s 的角色是 reference，已单独标记，不得写回已发表输出", id.ID())
	}
	if id.ID() != want || id.Role() != RoleAuthoritative {
		return fmt.Errorf("发表路径只接受第一方权威内核 %s", want)
	}
	return nil
}
