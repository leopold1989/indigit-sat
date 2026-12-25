package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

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

// FormatTradePackDiffMarkdown 写出确定性中文 Markdown。末尾保留换行。
func FormatTradePackDiffMarkdown(diff TradePackDiff) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 权衡资料包差异\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", tradePackDiffHeadline)
	fmt.Fprintf(&b, "- 基线资料包: `%s`\n", diff.BasePackName)
	fmt.Fprintf(&b, "- 对照资料包: `%s`\n", diff.HeadPackName)
	fmt.Fprintf(&b, "- 资料包名称: %s\n", diff.PackNameStatus)
	fmt.Fprintf(&b, "- 基线 spec_sha256: `%s`\n", diff.BaseSpecSHA256)
	fmt.Fprintf(&b, "- 对照 spec_sha256: `%s`\n", diff.HeadSpecSHA256)
	fmt.Fprintf(&b, "- 清单 spec_sha256: %s\n\n", diff.SpecSHA256Status)

	writeHonestyMarkdown(&b, diff.Honesty)

	fmt.Fprintf(&b, "\n## 方案身份汇总\n\n")
	writeTradePackDiffSummaryMarkdown(&b, diff.SchemeSummary)
	fmt.Fprintf(&b, "\n## 方案身份\n\n")
	fmt.Fprintf(&b, "| 方案编号 | 状态 | 基线冻结身份 | 对照冻结身份 | 基线源 SHA-256 | 对照源 SHA-256 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|\n")
	for _, scheme := range diff.Schemes {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` | `%s` | `%s` |\n",
			scheme.ID,
			scheme.Status,
			emptyAsMissing(scheme.BaseFrozenIdentity),
			emptyAsMissing(scheme.HeadFrozenIdentity),
			emptyAsMissing(scheme.BaseSourceSHA256),
			emptyAsMissing(scheme.HeadSourceSHA256),
		)
	}

	fmt.Fprintf(&b, "\n## 产物汇总\n\n")
	writeTradePackDiffSummaryMarkdown(&b, diff.FileSummary)
	fmt.Fprintf(&b, "\n## 产物\n\n")
	fmt.Fprintf(&b, "| 路径 | 状态 | 基线 SHA-256 | 对照 SHA-256 | 基线字节 | 对照字节 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|\n")
	for _, file := range diff.Files {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` | %s | %s |\n",
			file.Path,
			file.Status,
			emptyAsMissing(file.BaseSHA256),
			emptyAsMissing(file.HeadSHA256),
			bytesCell(file.Status, file.BaseBytes, true),
			bytesCell(file.Status, file.HeadBytes, false),
		)
	}
	fmt.Fprintf(&b, "\n本报告只记录逻辑身份、清单元信息与相对路径，不含时间戳、主机名或绝对磁盘路径。\n")
	return b.String()
}

// FormatTradePackDiffJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatTradePackDiffJSON(diff TradePackDiff) ([]byte, error) {
	text, err := encodeReportJSON(diff)
	if err != nil {
		return nil, err
	}
	return []byte(text), nil
}

func writeTradePackDiffSummaryMarkdown(b *strings.Builder, summary TradePackDiffSummary) {
	fmt.Fprintf(b, "- unchanged: %d\n", summary.Unchanged)
	fmt.Fprintf(b, "- changed: %d\n", summary.Changed)
	fmt.Fprintf(b, "- added: %d\n", summary.Added)
	fmt.Fprintf(b, "- removed: %d\n", summary.Removed)
}

func emptyAsMissing(value string) string {
	if value == "" {
		return reportMissing
	}
	return value
}

func bytesCell(status string, n int, baseSide bool) string {
	if baseSide && status == TradePackDiffAdded {
		return reportMissing
	}
	if !baseSide && status == TradePackDiffRemoved {
		return reportMissing
	}
	return fmt.Sprintf("%d", n)
}

func loadTradePackSide(label, dir string) (loadedTradePackSide, error) {
	if strings.TrimSpace(dir) == "" {
		return loadedTradePackSide{}, &core.InputError{Path: label, Reason: "目录不能为空"}
	}
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return loadedTradePackSide{}, &core.InputError{Path: label, Reason: "目录不存在"}
		}
		return loadedTradePackSide{}, &core.InputError{Path: label, Reason: "无法读取目录"}
	}
	if !info.IsDir() {
		return loadedTradePackSide{}, &core.InputError{Path: label, Reason: "路径不是目录"}
	}

	manifestPath := filepath.Join(dir, tradePackManifestName)
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			return loadedTradePackSide{}, &core.InputError{Path: label, Reason: "缺少 manifest.json"}
		}
		return loadedTradePackSide{}, &core.InputError{Path: label, Reason: "无法读取 manifest.json"}
	}
	manifest, err := parseTradePackManifest(raw)
	if err != nil {
		return loadedTradePackSide{}, &core.InputError{Path: label + ".manifest.json", Reason: err.Error()}
	}

	files := make(map[string]verifiedTradePackFile, len(manifest.Artifacts)+1)
	manifestFile, err := verifyTradePackDiskFile(label, dir, tradePackManifestName, len(raw), "sha256:"+core.HashBytes(raw), false)
	if err != nil {
		return loadedTradePackSide{}, err
	}
	files[tradePackManifestName] = manifestFile

	seen := map[string]bool{tradePackManifestName: true}
	for i, artifact := range manifest.Artifacts {
		if err := validateTradePackDiffPath(artifact.Name); err != nil {
			return loadedTradePackSide{}, &core.InputError{
				Path:   fmt.Sprintf("%s.artifacts[%d].name", label, i),
				Reason: err.Error(),
			}
		}
		if seen[artifact.Name] {
			return loadedTradePackSide{}, &core.InputError{
				Path:   fmt.Sprintf("%s.artifacts[%d].name", label, i),
				Reason: "清单内文件名重复: " + artifact.Name,
			}
		}
		seen[artifact.Name] = true
		if artifact.Bytes < 0 {
			return loadedTradePackSide{}, &core.InputError{
				Path:   fmt.Sprintf("%s.artifacts[%d].bytes", label, i),
				Reason: "字节数不能为负",
			}
		}
		if strings.TrimSpace(artifact.SHA256) == "" {
			return loadedTradePackSide{}, &core.InputError{
				Path:   fmt.Sprintf("%s.artifacts[%d].sha256", label, i),
				Reason: "不能为空",
			}
		}
		verified, err := verifyTradePackDiskFile(label, dir, artifact.Name, artifact.Bytes, artifact.SHA256, true)
		if err != nil {
			return loadedTradePackSide{}, err
		}
		files[artifact.Name] = verified
	}

	if err := validateTradePackSchemes(label, manifest.Schemes); err != nil {
		return loadedTradePackSide{}, err
	}
	return loadedTradePackSide{label: label, manifest: manifest, files: files}, nil
}

func parseTradePackManifest(raw []byte) (TradePackManifest, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var manifest TradePackManifest
	if err := dec.Decode(&manifest); err != nil {
		return TradePackManifest{}, fmt.Errorf("JSON 无法解析: %s", err.Error())
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return TradePackManifest{}, fmt.Errorf("JSON 含有多余内容")
	}
	if strings.TrimSpace(manifest.Title) == "" {
		return TradePackManifest{}, fmt.Errorf("title 不能为空")
	}
	if strings.TrimSpace(manifest.SpecSHA256) == "" {
		return TradePackManifest{}, fmt.Errorf("spec_sha256 不能为空")
	}
	return manifest, nil
}

func validateTradePackSchemes(label string, schemes []TradePackScheme) error {
	seen := map[string]bool{}
	for i, scheme := range schemes {
		id := strings.TrimSpace(scheme.SchemeID)
		if id == "" {
			return &core.InputError{Path: fmt.Sprintf("%s.schemes[%d].scheme_id", label, i), Reason: "不能为空"}
		}
		if seen[id] {
			return &core.InputError{Path: fmt.Sprintf("%s.schemes[%d].scheme_id", label, i), Reason: "方案编号重复: " + id}
		}
		seen[id] = true
		if strings.TrimSpace(scheme.FrozenIdentity) == "" {
			return &core.InputError{Path: fmt.Sprintf("%s.schemes[%d].frozen_identity", label, i), Reason: "不能为空"}
		}
		if strings.TrimSpace(scheme.SourceSHA256) == "" {
			return &core.InputError{Path: fmt.Sprintf("%s.schemes[%d].source_sha256", label, i), Reason: "不能为空"}
		}
	}
	return nil
}

func validateTradePackDiffPath(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("路径不能为空")
	}
	if filepath.IsAbs(name) || strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) {
		return fmt.Errorf("拒绝绝对路径: %s", name)
	}
	if strings.Contains(name, "..") {
		return fmt.Errorf("拒绝路径穿越: %s", name)
	}
	cleaned := filepath.ToSlash(filepath.Clean(name))
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("拒绝路径穿越: %s", name)
	}
	if cleaned != filepath.ToSlash(name) && cleaned != name {
		// 允许清单使用与写出时相同的安全文件名；规范化后若改变，仍须保持相对且不穿越。
		if filepath.IsAbs(cleaned) || strings.HasPrefix(cleaned, "../") {
			return fmt.Errorf("拒绝路径穿越: %s", name)
		}
	}
	if strings.Contains(cleaned, "/../") || strings.HasSuffix(cleaned, "/..") {
		return fmt.Errorf("拒绝路径穿越: %s", name)
	}
	return nil
}

func verifyTradePackDiskFile(label, dir, rel string, wantBytes int, wantSHA string, checkDeclared bool) (verifiedTradePackFile, error) {
	if err := validateTradePackDiffPath(rel); err != nil {
		return verifiedTradePackFile{}, &core.InputError{Path: label, Reason: err.Error()}
	}
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := ensureTradePackPathInside(dir, path); err != nil {
		return verifiedTradePackFile{}, &core.InputError{Path: label, Reason: "拒绝路径穿越: " + rel}
	}
	body, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return verifiedTradePackFile{}, &core.InputError{Path: label, Reason: "缺少文件: " + rel}
		}
		return verifiedTradePackFile{}, &core.InputError{Path: label, Reason: "无法读取文件: " + rel}
	}
	gotSHA := "sha256:" + core.HashBytes(body)
	if checkDeclared {
		if len(body) != wantBytes {
			return verifiedTradePackFile{}, &core.InputError{
				Path:   label,
				Reason: fmt.Sprintf("文件 %s 字节数与清单不符: 磁盘 %d，清单 %d", rel, len(body), wantBytes),
			}
		}
		if gotSHA != wantSHA {
			return verifiedTradePackFile{}, &core.InputError{
				Path:   label,
				Reason: fmt.Sprintf("文件 %s SHA-256 与清单不符", rel),
			}
		}
	}
	return verifiedTradePackFile{path: rel, bytes: len(body), sha256: gotSHA}, nil
}

func ensureTradePackPathInside(dir, path string) error {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absDir, absPath)
	if err != nil {
		return err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("路径越出资料包目录")
	}
	return nil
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
		Honesty:          defaultReportHonesty("本报告只反映离线仿真资料包的字节与清单差异。计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些差异不是测量，也不是独立验证参考。这不是科学验收。"),
	}
}

func sameOrChanged(base, head string) string {
	if base == head {
		return TradePackDiffUnchanged
	}
	return TradePackDiffChanged
}

func diffTradePackSchemes(base, head []TradePackScheme) []TradePackSchemeDiff {
	baseByID := map[string]TradePackScheme{}
	headByID := map[string]TradePackScheme{}
	ids := map[string]bool{}
	for _, scheme := range base {
		baseByID[scheme.SchemeID] = scheme
		ids[scheme.SchemeID] = true
	}
	for _, scheme := range head {
		headByID[scheme.SchemeID] = scheme
		ids[scheme.SchemeID] = true
	}
	ordered := make([]string, 0, len(ids))
	for id := range ids {
		ordered = append(ordered, id)
	}
	sort.Strings(ordered)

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
	paths := map[string]bool{}
	for path := range base {
		paths[path] = true
	}
	for path := range head {
		paths[path] = true
	}
	ordered := make([]string, 0, len(paths))
	for path := range paths {
		ordered = append(ordered, path)
	}
	sort.Strings(ordered)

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
	var summary TradePackDiffSummary
	for _, item := range items {
		addTradePackDiffStatus(&summary, item.Status)
	}
	return summary
}

func summarizeFileDiffs(items []TradePackArtifactDiff) TradePackDiffSummary {
	var summary TradePackDiffSummary
	for _, item := range items {
		addTradePackDiffStatus(&summary, item.Status)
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
