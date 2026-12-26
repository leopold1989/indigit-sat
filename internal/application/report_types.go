package application

const (
	ReportFormatMarkdown = "markdown"
	ReportFormatMD       = "md"
	ReportFormatJSON     = "json"
	ReportFormatCSV      = "csv"
	ReportFormatText     = "text"

	DirectionIncrease  = "increase"
	DirectionDecrease  = "decrease"
	DirectionUnchanged = "unchanged"
	DirectionMissing   = "missing"

	SatReq007NotSatisfied = "not_satisfied"
	StageFNotMet          = "not_met"
)

// coreCompareQuantities 是方案对照报告里先列出的核心量。
// 数值只从已经发表的 Comparison 行抄出，不另算。
var coreCompareQuantities = []string{
	"illumination_sunlit_fraction",
	"eclipse_duration_s",
	"array_generation_w",
	"power_margin_w",
	"body_temperature_envelope_low_k",
	"body_temperature_envelope_high_k",
	"array_temperature_envelope_low_k",
	"array_temperature_envelope_high_k",
}

// CompareReport 是两份方案对照的可存档报告。
// 全部数值来自 Compare 已经发表的差值，不旁路求解。
type CompareReport struct {
	Headline         string                `json:"headline"`
	ModelID          string                `json:"model_id"`
	ScientificStatus string                `json:"scientific_status"`
	OutputMarking    string                `json:"output_marking"`
	NodeKind         string                `json:"node_kind"`
	DifferenceClass  string                `json:"difference_class"`
	SingleFactor     string                `json:"single_factor"`
	SchemeA          ReportScheme          `json:"scheme_a"`
	SchemeB          ReportScheme          `json:"scheme_b"`
	ChangedInputs    []ReportInputDiff     `json:"changed_inputs"`
	Core             []ReportQuantity      `json:"core"`
	Remaining        []ReportQuantity      `json:"remaining"`
	Auxiliary        []ReportQuantity      `json:"auxiliary"`
	Ledger           []ReportQuantity      `json:"ledger"`
	Eclipse          []ReportQuantity      `json:"eclipse_energy"`
	VerdictA         string                `json:"eclipse_verdict_a"`
	VerdictB         string                `json:"eclipse_verdict_b"`
	Unchanged        []string              `json:"unchanged_quantities"`
	Honesty          ReportHonesty         `json:"honesty"`
	Notes            []string              `json:"notes"`
	Sweeps           []CompareSweepSummary `json:"sweeps,omitempty"`
}

// ReportScheme 是报告里一份方案的冻结身份。
type ReportScheme struct {
	ID             string `json:"id"`
	FrozenIdentity string `json:"frozen_identity"`
	SourceSHA256   string `json:"source_sha256"`
}

// ReportInputDiff 是一项已经发表的输入差。缺一侧保持 missing。
type ReportInputDiff struct {
	Path    string `json:"path"`
	SchemeA string `json:"scheme_a"`
	SchemeB string `json:"scheme_b"`
}

// ReportQuantity 是对照表的一行。格子用已经发表的六位小数或 missing。
// Direction 只由已发表差值的符号决定。
type ReportQuantity struct {
	Name       string `json:"name"`
	Unit       string `json:"unit"`
	Marking    string `json:"marking"`
	SchemeA    string `json:"scheme_a"`
	SchemeB    string `json:"scheme_b"`
	Difference string `json:"difference"`
	Direction  string `json:"direction"`
}

// ReportHonesty 是报告必须带上的边界声明。
type ReportHonesty struct {
	OutputMarking    string `json:"output_marking"`
	ScientificStatus string `json:"scientific_status"`
	SatReq007        string `json:"sat_req_007"`
	StageF           string `json:"stage_f"`
	Note             string `json:"note"`
}
