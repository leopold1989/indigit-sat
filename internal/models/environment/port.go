package environment

import "github.com/leopold1989/indigit-sat/internal/kernel"

// Illumination 是光照端口。
// Evaluate 给出发表用的日照分数、地影分数和圆柱本影半角。
// 太阳方向与样本地影计数仍是本包里的函数，供第一方热和电源使用。它们不是第二套光照内核。
type Illumination interface {
	kernel.Identity
	Evaluate(Inputs) (Estimate, error)
}

// CylindricalUmbra 是编译进核心的第一方圆柱本影。
// 它是发表光照的权威实现，Evaluate 调用已有函数，不另写地影公式。
type CylindricalUmbra struct{}

func (CylindricalUmbra) ID() string   { return kernel.IlluminationID }
func (CylindricalUmbra) Role() string { return kernel.RoleAuthoritative }

func (CylindricalUmbra) Evaluate(in Inputs) (Estimate, error) {
	return Evaluate(in)
}

var _ Illumination = CylindricalUmbra{}
