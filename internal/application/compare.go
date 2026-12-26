package application

import (
	"fmt"
	"slices"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
)

const (
	ClassNone         = "none"
	ClassSingleFactor = "single_factor"
	ClassScheme       = "scheme"
	ClassNamedCase    = "named_case"
)

// Row 是方案 B 减去方案 A。两个值缺一则差值缺失。
type Row struct {
	Name        string
	Unit        string
	Marking     string
	A           float64
	B           float64
	Diff        float64
	APresent    bool
	BPresent    bool
	DiffPresent bool
}

// EclipseRow 是账本旁地影焦耳项上方案 B 减方案 A 的一行。
// 这些差不进入 power_margin_w。
type EclipseRow struct {
	Name        string
	Unit        string
	Role        string
	Sign        string
	Owner       string
	Marking     string
	A           float64
	B           float64
	Diff        float64
	APresent    bool
	BPresent    bool
	DiffPresent bool
}

// LedgerRow 是账本上方案 B 减方案 A 的一行。
type LedgerRow struct {
	Name        string
	Unit        string
	Role        string
	Sign        string
	Owner       string
	Marking     string
	A           float64
	B           float64
	Diff        float64
	APresent    bool
	BPresent    bool
	DiffPresent bool
}

// Comparison 是两个已运行方案的差值。Class 不是科学结论。
// 派生字段只在单因素派生对照里填写。
type Comparison struct {
	Class               string
	SingleFactor        string
	Changed             []string
	Rows                []Row
	Auxiliary           []Row
	Ledger              []LedgerRow
	Eclipse             []EclipseRow
	VerdictA            string
	VerdictB            string
	Notes               []string
	A                   Result
	B                   Result
	SamplesPerOrbit     int
	RefinementSamples   int
	SampleSpan          string
	SampleFormula       string
	SampleTimesSHA256   string
	SamplePsiFirst      float64
	SamplePsiLast       float64
	Domains             []DomainLine
	DerivedFactor       string
	DerivedBase         string
	DerivedOther        string
	DerivedSource       string
	UnchangedQuantities []string
	// Headline 为空时，对照文本仍以 indigit-sat compare 开头。
	// 命名工况使用 indigit-sat apply-case，避免被读成单因素或方案差值。
	Headline          string
	AnalysisCase      string
	AnalysisCaseLabel string
	CaseBase          string
	CaseFactors       []CaseFactorRecord
}

// CompareWithPorts 用调用方给出的内核端口运行两份方案并对照。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份对照。
func CompareWithPorts(aScheme core.Scheme, aSourceSHA256 string, bScheme core.Scheme, bSourceSHA256 string, ports Ports) (Comparison, error) {
	if err := requirePorts(ports); err != nil {
		return Comparison{}, err
	}
	a, err := RunWithPorts(aScheme, aSourceSHA256, ports)
	if err != nil {
		return Comparison{}, err
	}
	b, err := RunWithPorts(bScheme, bSourceSHA256, ports)
	if err != nil {
		return Comparison{}, err
	}
	return Compare(aScheme, a, bScheme, b)
}

// Compare 列出物理输入差，并按 SAT-REQ-005 区分单因素和方案差值。
// 方案编号、名称和说明文字不参与这个区分。
func Compare(aScheme core.Scheme, a Result, bScheme core.Scheme, b Result) (Comparison, error) {
	if err := sameSampleGrid(a, b); err != nil {
		return Comparison{}, err
	}
	if err := a.Ledger.Audit(); err != nil {
		return Comparison{}, err
	}
	if err := b.Ledger.Audit(); err != nil {
		return Comparison{}, err
	}
	if err := a.Eclipse.Audit(); err != nil {
		return Comparison{}, err
	}
	if err := b.Eclipse.Audit(); err != nil {
		return Comparison{}, err
	}
	if err := battery.KnownVerdict(a.Eclipse.Verdict); err != nil {
		return Comparison{}, err
	}
	if err := battery.KnownVerdict(b.Eclipse.Verdict); err != nil {
		return Comparison{}, err
	}
	if !sameDomains(a.Domains, b.Domains) {
		return Comparison{}, fmt.Errorf("两个方案的适用域不一致")
	}
	changed, err := changedInputs(aScheme, bScheme)
	if err != nil {
		return Comparison{}, err
	}
	class, factor := classify(aScheme, bScheme, changed)
	rows, err := zipRows(a.Values, b.Values)
	if err != nil {
		return Comparison{}, err
	}
	aux, err := zipRows(a.Auxiliary, b.Auxiliary)
	if err != nil {
		return Comparison{}, err
	}
	book, err := zipLedger(a.Ledger.Terms, b.Ledger.Terms)
	if err != nil {
		return Comparison{}, err
	}
	eclipse, err := zipEclipse(a.Eclipse.Terms, b.Eclipse.Terms)
	if err != nil {
		return Comparison{}, err
	}
	var unchanged []string
	if class == ClassSingleFactor {
		unchanged, err = unchangedQuantitiesFor(factor, rows, aux, book, eclipse)
		if err != nil {
			return Comparison{}, err
		}
	}
	return Comparison{
		Class:               class,
		SingleFactor:        factor,
		Changed:             changed,
		Rows:                rows,
		Auxiliary:           aux,
		Ledger:              book,
		Eclipse:             eclipse,
		VerdictA:            a.Eclipse.Verdict,
		VerdictB:            b.Eclipse.Verdict,
		Notes:               compareNotes(class, factor, changed, a.Notes, b.Notes),
		A:                   a,
		B:                   b,
		SamplesPerOrbit:     a.SamplesPerOrbit,
		RefinementSamples:   a.RefinementSamples,
		SampleSpan:          a.SampleSpan,
		SampleFormula:       a.SampleFormula,
		SampleTimesSHA256:   a.SampleTimesSHA256,
		SamplePsiFirst:      a.SamplePsiFirst,
		SamplePsiLast:       a.SamplePsiLast,
		Domains:             a.Domains,
		UnchangedQuantities: unchanged,
	}, nil
}

func sameSampleGrid(a, b Result) error {
	if len(a.SampleTimes) == 0 || a.SamplesPerOrbit != len(a.SampleTimes) || !slices.Equal(a.SampleTimes, b.SampleTimes) {
		return fmt.Errorf("对照没有共享采样时刻")
	}
	if a.SamplesPerOrbit != b.SamplesPerOrbit || a.SampleTimesSHA256 == "" || a.SampleTimesSHA256 != b.SampleTimesSHA256 || a.SampleFormula != b.SampleFormula || a.SampleSpan != b.SampleSpan {
		return fmt.Errorf("对照没有共享采样时刻")
	}
	if a.RefinementSamples <= a.SamplesPerOrbit || a.RefinementSamples != b.RefinementSamples {
		return fmt.Errorf("时间细化样本不一致")
	}
	if len(a.Refinement) == 0 || len(b.Refinement) == 0 {
		return fmt.Errorf("缺少时间细化证据")
	}
	return nil
}

func sameDomains(a, b []DomainLine) bool {
	return len(a) > 0 && slices.Equal(a, b)
}
