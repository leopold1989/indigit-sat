package ledger

import "github.com/leopold1989/indigit-sat/internal/kernel"

// PowerLedger 是功率账本端口。
// Compose 组装已经算完的量。合计只加功率端口。光照、地影和温度不进入瓦特合计。
type PowerLedger interface {
	kernel.Identity
	Compose(Inputs) (Ledger, error)
}

// Composer 是编译进核心的第一方功率账本。
// 它调用已有的 Compose，不另写合计规则。
type Composer struct{}

func (Composer) ID() string   { return kernel.PowerLedgerID }
func (Composer) Role() string { return kernel.RoleAuthoritative }

func (Composer) Compose(in Inputs) (Ledger, error) {
	return Compose(in)
}

var _ PowerLedger = Composer{}
