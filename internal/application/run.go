// Package application 冻结方案、运行未验证估算，并比较两个方案。
//
// 科学状态保持 unverified。计算量标记为 simulated。
package application

import (
	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// Marked 是一行可打印的量。Present 为 false 时不得把 Value 当成结果。
type Marked struct {
	Name    string
	Unit    string
	Marking string
	Value   float64
	Present bool
}

// DomainLine 是一个参与模型写下的适用域。它不是领域评审通过。
type DomainLine struct {
	Model string
	Text  string
}

// RefinementRow 是同一方案在两个样本数下的绝对差。
// 这是一轨上的时间细化证据，不是精度门。
type RefinementRow struct {
	Name         string
	Unit         string
	BaseSamples  int
	FineSamples  int
	Base         float64
	Fine         float64
	AbsDelta     float64
	BasePresent  bool
	FinePresent  bool
	DeltaPresent bool
}

// Result 是一次已跑完的估算。ScientificStatus 不是验收通过。
// 失败时调用方得到的是零值，而不是带部分账本的结果。
type Result struct {
	SchemeID          string
	FrozenIdentity    string
	SourceSHA256      string
	ScientificStatus  string
	OutputMarking     string
	NodeKind          string
	ModelID           string
	Values            []Marked
	Auxiliary         []Marked
	Notes             []string
	SamplesPerOrbit   int
	RefinementSamples int
	SampleSpan        string
	SampleFormula     string
	SampleTimesSHA256 string
	SamplePsiFirst    float64
	SamplePsiLast     float64
	SampleTimes       []float64
	Domains           []DomainLine
	Ledger            ledger.Ledger
	Eclipse           battery.Balance
	Refinement        []RefinementRow
}

// Run 校验方案并计算对照量、账本和时间细化。任一步失败都不返回可发布的结果。
// 发表路径使用 DefaultPorts 的三份第一方内核。
func Run(s core.Scheme, sourceSHA256 string) (Result, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return Result{}, err
	}
	return RunWithPorts(s, sourceSHA256, ports)
}

// RunWithPorts 用调用方给出的内核端口组装一次运行。
// 它与 Run 走同一条路径。任一步失败都不返回可发布的结果。
// 这不是插件加载器。发表入口 Run 仍只使用第一方权威内核。
func RunWithPorts(s core.Scheme, sourceSHA256 string, ports Ports) (Result, error) {
	if err := requireSourceSHA256(sourceSHA256); err != nil {
		return Result{}, err
	}
	if err := requirePorts(ports); err != nil {
		return Result{}, err
	}
	if err := core.Validate(s); err != nil {
		return Result{}, err
	}
	return runAccepted(s, sourceSHA256, ports)
}
