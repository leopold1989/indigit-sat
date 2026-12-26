package application

const (
	tradePackDiffHeadline = "indigit-sat diff-pack"

	// TradePackDiffUnchanged 表示两侧身份或字节一致。
	TradePackDiffUnchanged = "unchanged"
	// TradePackDiffChanged 表示两侧都有该项，但身份或字节不同。
	TradePackDiffChanged = "changed"
	// TradePackDiffAdded 表示仅 head 侧有该项。
	TradePackDiffAdded = "added"
	// TradePackDiffRemoved 表示仅 base 侧有该项。
	TradePackDiffRemoved = "removed"
)

// TradePackDiffSummary 汇总方案或产物的差异计数。
type TradePackDiffSummary struct {
	Unchanged int `json:"unchanged"`
	Changed   int `json:"changed"`
	Added     int `json:"added"`
	Removed   int `json:"removed"`
}

// TradePackSchemeDiff 是一份方案冻结身份的对照。id 对应清单里的 scheme_id。
type TradePackSchemeDiff struct {
	ID                 string `json:"id"`
	Status             string `json:"status"`
	BaseFrozenIdentity string `json:"base_frozen_identity"`
	HeadFrozenIdentity string `json:"head_frozen_identity"`
	BaseSourceSHA256   string `json:"base_source_sha256"`
	HeadSourceSHA256   string `json:"head_source_sha256"`
}

// TradePackArtifactDiff 是一份资料包产物的字节对照。path 是清单里的相对文件名。
type TradePackArtifactDiff struct {
	Path       string `json:"path"`
	Status     string `json:"status"`
	BaseSHA256 string `json:"base_sha256"`
	HeadSHA256 string `json:"head_sha256"`
	BaseBytes  int    `json:"base_bytes"`
	HeadBytes  int    `json:"head_bytes"`
}

// TradePackDiff 是两份离线权衡资料包的只读差异。
// 不含时间戳、主机名或绝对磁盘路径。
type TradePackDiff struct {
	Command          string                  `json:"command"`
	BasePackName     string                  `json:"base_pack_name"`
	HeadPackName     string                  `json:"head_pack_name"`
	PackNameStatus   string                  `json:"pack_name_status"`
	BaseSpecSHA256   string                  `json:"base_spec_sha256"`
	HeadSpecSHA256   string                  `json:"head_spec_sha256"`
	SpecSHA256Status string                  `json:"spec_sha256_status"`
	SchemeSummary    TradePackDiffSummary    `json:"scheme_summary"`
	FileSummary      TradePackDiffSummary    `json:"file_summary"`
	Schemes          []TradePackSchemeDiff   `json:"schemes"`
	Files            []TradePackArtifactDiff `json:"files"`
	Honesty          ReportHonesty           `json:"honesty"`
}

type loadedTradePackSide struct {
	label    string
	manifest TradePackManifest
	files    map[string]verifiedTradePackFile
}

type verifiedTradePackFile struct {
	path   string
	bytes  int
	sha256 string
}

// DiffTradePacks 只读对比两份资料包目录。
// 它严格解析两侧 manifest.json，核对清单路径与磁盘字节，失败时不返回半份报告。
// 不修改 --base 或 --head 目录内的任何文件。
func DiffTradePacks(baseDir, headDir string) (TradePackDiff, error) {
	base, err := loadTradePackSide("base", baseDir)
	if err != nil {
		return TradePackDiff{}, err
	}
	head, err := loadTradePackSide("head", headDir)
	if err != nil {
		return TradePackDiff{}, err
	}
	return buildTradePackDiff(base, head), nil
}

func buildTradePackDiff(base, head loadedTradePackSide) TradePackDiff {
	schemes := diffTradePackSchemes(base.manifest.Schemes, head.manifest.Schemes)
	files := diffTradePackFiles(base.files, head.files)
	return TradePackDiff{
		Command:          tradePackDiffHeadline,
		BasePackName:     base.manifest.Title,
		HeadPackName:     head.manifest.Title,
		PackNameStatus:   sameOrChanged(base.manifest.Title, head.manifest.Title),
		BaseSpecSHA256:   base.manifest.SpecSHA256,
		HeadSpecSHA256:   head.manifest.SpecSHA256,
		SpecSHA256Status: sameOrChanged(base.manifest.SpecSHA256, head.manifest.SpecSHA256),
		SchemeSummary:    summarizeSchemeDiffs(schemes),
		FileSummary:      summarizeFileDiffs(files),
		Schemes:          schemes,
		Files:            files,
		Honesty:          defaultReportHonesty("本报告只反映离线仿真资料包的字节与清单差异。" + reportHonestyLead + "这些差异不是测量，也不是独立验证参考。这不是科学验收。"),
	}
}

func sameOrChanged(base, head string) string {
	if base == head {
		return TradePackDiffUnchanged
	}
	return TradePackDiffChanged
}

func diffTradePackSchemes(base, head []TradePackScheme) []TradePackSchemeDiff {
	baseByID := indexTradePackBy(base, func(scheme TradePackScheme) string { return scheme.SchemeID })
	headByID := indexTradePackBy(head, func(scheme TradePackScheme) string { return scheme.SchemeID })
	ordered := sortedUnionKeys(baseByID, headByID)

	out := make([]TradePackSchemeDiff, 0, len(ordered))
	for _, id := range ordered {
		left, leftOK := baseByID[id]
		right, rightOK := headByID[id]
		item := TradePackSchemeDiff{ID: id}
		switch {
		case leftOK && rightOK:
			item.BaseFrozenIdentity = left.FrozenIdentity
			item.HeadFrozenIdentity = right.FrozenIdentity
			item.BaseSourceSHA256 = left.SourceSHA256
			item.HeadSourceSHA256 = right.SourceSHA256
			if left.FrozenIdentity == right.FrozenIdentity && left.SourceSHA256 == right.SourceSHA256 {
				item.Status = TradePackDiffUnchanged
			} else {
				item.Status = TradePackDiffChanged
			}
		case leftOK:
			item.Status = TradePackDiffRemoved
			item.BaseFrozenIdentity = left.FrozenIdentity
			item.BaseSourceSHA256 = left.SourceSHA256
		default:
			item.Status = TradePackDiffAdded
			item.HeadFrozenIdentity = right.FrozenIdentity
			item.HeadSourceSHA256 = right.SourceSHA256
		}
		out = append(out, item)
	}
	return out
}

func diffTradePackFiles(base, head map[string]verifiedTradePackFile) []TradePackArtifactDiff {
	ordered := sortedUnionKeys(base, head)

	out := make([]TradePackArtifactDiff, 0, len(ordered))
	for _, path := range ordered {
		left, leftOK := base[path]
		right, rightOK := head[path]
		item := TradePackArtifactDiff{Path: path}
		switch {
		case leftOK && rightOK:
			item.BaseSHA256 = left.sha256
			item.HeadSHA256 = right.sha256
			item.BaseBytes = left.bytes
			item.HeadBytes = right.bytes
			if left.sha256 == right.sha256 && left.bytes == right.bytes {
				item.Status = TradePackDiffUnchanged
			} else {
				item.Status = TradePackDiffChanged
			}
		case leftOK:
			item.Status = TradePackDiffRemoved
			item.BaseSHA256 = left.sha256
			item.BaseBytes = left.bytes
		default:
			item.Status = TradePackDiffAdded
			item.HeadSHA256 = right.sha256
			item.HeadBytes = right.bytes
		}
		out = append(out, item)
	}
	return out
}

func summarizeSchemeDiffs(items []TradePackSchemeDiff) TradePackDiffSummary {
	return summarizeTradePackDiffs(items, func(item TradePackSchemeDiff) string { return item.Status })
}

func summarizeFileDiffs(items []TradePackArtifactDiff) TradePackDiffSummary {
	return summarizeTradePackDiffs(items, func(item TradePackArtifactDiff) string { return item.Status })
}

func summarizeTradePackDiffs[T any](items []T, status func(T) string) TradePackDiffSummary {
	var summary TradePackDiffSummary
	for _, item := range items {
		addTradePackDiffStatus(&summary, status(item))
	}
	return summary
}

func addTradePackDiffStatus(summary *TradePackDiffSummary, status string) {
	switch status {
	case TradePackDiffUnchanged:
		summary.Unchanged++
	case TradePackDiffChanged:
		summary.Changed++
	case TradePackDiffAdded:
		summary.Added++
	case TradePackDiffRemoved:
		summary.Removed++
	}
}
