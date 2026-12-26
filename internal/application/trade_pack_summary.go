package application

import (
	"fmt"
	"sort"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	tradePackSummaryHeadline = "indigit-sat show-pack"
	tradePackSHA256PrefixLen = 12

	TradePackKindCompare       = "compare"
	TradePackKindBatchCompare  = "batch_compare"
	TradePackKindSweep         = "sweep"
	TradePackKindSweepGrid     = "sweep_grid"
	TradePackKindSchemeSummary = "scheme_summary"
	TradePackKindSchemeDiff    = "scheme_diff"
	TradePackKindReadme        = "readme"
	TradePackKindManifest      = "manifest"
	TradePackKindOther         = "other"

	tradePackSummaryHonestyNote = "本命令仅展示静态清单摘要，完整性与磁盘哈希校验请运行 sat verify-pack。计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些摘要不是测量，也不是独立验证参考。这不是科学验收。"
)

// TradePackSummaryKindCount 是按产物类别汇总的只读计数。
type TradePackSummaryKindCount struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
	Bytes int    `json:"bytes"`
}

// TradePackSummaryArtifact 是资料包产物索引的一行。
// JSON 保留完整 SHA-256；文本与 Markdown 只展示前缀。
type TradePackSummaryArtifact struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// TradePackSummary 是一份离线权衡资料包的只读静态清单摘要。
// 不含时间戳、主机名或绝对磁盘路径。不核验磁盘哈希。
type TradePackSummary struct {
	Command       string                      `json:"command"`
	PackName      string                      `json:"pack_name"`
	SpecSHA256    string                      `json:"spec_sha256"`
	ArtifactCount int                         `json:"artifact_count"`
	TotalBytes    int                         `json:"total_bytes"`
	KindCounts    []TradePackSummaryKindCount `json:"kind_counts"`
	Schemes       []TradePackScheme           `json:"schemes"`
	Artifacts     []TradePackSummaryArtifact  `json:"artifacts"`
	Honesty       ReportHonesty               `json:"honesty"`
}

// BuildTradePackSummary 只读解析资料包目录中的 manifest.json，构造静态摘要。
// 严格拒绝缺失目录、畸形 JSON、绝对路径、路径穿越与空字段。
// 不核验磁盘产物哈希，不写入、修改或删除 dir 下的任何文件。
func BuildTradePackSummary(dir string) (TradePackSummary, error) {
	raw, manifest, err := loadTradePackManifest(dir, "dir", "manifest.json", "manifest.json")
	if err != nil {
		return TradePackSummary{}, err
	}
	if err := validateTradePackSchemes("manifest", manifest.Schemes); err != nil {
		return TradePackSummary{}, err
	}

	artifacts := make([]TradePackSummaryArtifact, 0, len(manifest.Artifacts)+1)
	seen := map[string]bool{}
	totalBytes := 0
	kindBytes := map[string]int{}
	kindCount := map[string]int{}

	add := func(path, sha string, bytes int) error {
		if err := validateTradePackRelPath(path); err != nil {
			return &core.InputError{Path: "manifest.json", Reason: err.Error()}
		}
		canon := canonicalTradePackRel(path)
		if canon == "" {
			return &core.InputError{Path: "manifest.json", Reason: "路径不能为空"}
		}
		if seen[canon] {
			return &core.InputError{Path: "manifest.json", Reason: "清单内文件名重复: " + canon}
		}
		seen[canon] = true
		if bytes < 0 {
			return &core.InputError{Path: "manifest.json", Reason: "字节数不能为负: " + canon}
		}
		if strings.TrimSpace(sha) == "" {
			return &core.InputError{Path: "manifest.json", Reason: "SHA-256 不能为空: " + canon}
		}
		kind := tradePackArtifactKind(canon)
		artifacts = append(artifacts, TradePackSummaryArtifact{
			Path:   canon,
			Kind:   kind,
			Bytes:  bytes,
			SHA256: sha,
		})
		totalBytes += bytes
		kindBytes[kind] += bytes
		kindCount[kind]++
		return nil
	}

	for i, artifact := range manifest.Artifacts {
		if strings.TrimSpace(artifact.Name) == "" {
			return TradePackSummary{}, &core.InputError{Path: fmt.Sprintf("manifest.artifacts[%d].name", i), Reason: "不能为空"}
		}
		if err := add(artifact.Name, artifact.SHA256, artifact.Bytes); err != nil {
			return TradePackSummary{}, err
		}
	}
	manifestBytes, manifestSHA := tradePackContentDigest(raw)
	if err := add(tradePackManifestName, manifestSHA, manifestBytes); err != nil {
		return TradePackSummary{}, err
	}

	sort.SliceStable(artifacts, func(i, j int) bool {
		return artifacts[i].Path < artifacts[j].Path
	})

	kinds := sortedStringKeys(kindCount)
	kindCounts := make([]TradePackSummaryKindCount, 0, len(kinds))
	for _, kind := range kinds {
		kindCounts = append(kindCounts, TradePackSummaryKindCount{
			Kind:  kind,
			Count: kindCount[kind],
			Bytes: kindBytes[kind],
		})
	}

	schemes := append([]TradePackScheme(nil), manifest.Schemes...)
	if schemes == nil {
		schemes = []TradePackScheme{}
	}

	return TradePackSummary{
		Command:       tradePackSummaryHeadline,
		PackName:      manifest.Title,
		SpecSHA256:    manifest.SpecSHA256,
		ArtifactCount: len(artifacts),
		TotalBytes:    totalBytes,
		KindCounts:    kindCounts,
		Schemes:       schemes,
		Artifacts:     artifacts,
		Honesty:       defaultReportHonesty(tradePackSummaryHonestyNote),
	}, nil
}

func tradePackArtifactKind(name string) string {
	switch {
	case name == tradePackReadmeName:
		return TradePackKindReadme
	case name == tradePackManifestName:
		return TradePackKindManifest
	case name == tradePackCompareMD || name == tradePackCompareJSON:
		return TradePackKindCompare
	case name == tradePackBatchMD || name == tradePackBatchJSON || name == tradePackBatchCSV:
		return TradePackKindBatchCompare
	case strings.HasPrefix(name, tradePackSweepGridFilePref):
		return TradePackKindSweepGrid
	case strings.HasPrefix(name, tradePackSweepFilePref):
		return TradePackKindSweep
	case strings.HasPrefix(name, tradePackSchemeSummaryPref):
		return TradePackKindSchemeSummary
	case strings.HasPrefix(name, tradePackSchemeDiffPref):
		return TradePackKindSchemeDiff
	default:
		return TradePackKindOther
	}
}
