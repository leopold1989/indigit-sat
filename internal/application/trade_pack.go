package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	MaxTradePackSweeps          = 10
	MaxTradePackSweepGrids      = 10
	MaxTradePackSchemeSummaries = 10
	MaxTradePackSchemeDiffs     = 10
	tradePackHeadline           = "indigit-sat trade-pack"
	tradePackReadmeName         = "README.md"
	tradePackManifestName       = "manifest.json"
	tradePackCompareMD          = "compare.md"
	tradePackCompareJSON        = "compare.json"
	tradePackBatchMD            = "batch-compare.md"
	tradePackBatchJSON          = "batch-compare.json"
	tradePackBatchCSV           = "batch-compare.csv"
	tradePackSweepFilePref      = "sweep-"
	tradePackSweepGridFilePref  = "sweep-grid-"
	tradePackSchemeSummaryPref  = "scheme-summary-"
	tradePackSchemeDiffPref     = "scheme-diff-"
)

var tradePackSweepIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

// TradePackSpec 是声明式权衡资料包清单。
// 未知字段拒绝。相对方案路径按 --root 或清单所在目录解析。
// 以 preset: 开头的方案引用从嵌入预设加载，可与磁盘路径混用。
type TradePackSpec struct {
	Title           string                    `json:"title"`
	Compare         *TradePackCompare         `json:"compare,omitempty"`
	BatchCompare    []string                  `json:"batch_compare,omitempty"`
	Sweeps          []TradePackSweep          `json:"sweeps,omitempty"`
	SweepGrids      []TradePackSweepGrid      `json:"sweep_grids,omitempty"`
	SchemeSummaries []TradePackSchemeSummary  `json:"scheme_summaries,omitempty"`
	SchemeDiffs     []TradePackSchemeDiffItem `json:"scheme_diffs,omitempty"`
}

// TradePackCompare 是资料包里的两方案对照。
type TradePackCompare struct {
	A string `json:"a"`
	B string `json:"b"`
}

// TradePackSweep 是资料包里的一组一维扫频。
// from、to、step 用指针，缺字段时拒绝，而不是当成 0。
type TradePackSweep struct {
	ID     string   `json:"id"`
	Scheme string   `json:"scheme"`
	Param  string   `json:"param"`
	From   *float64 `json:"from"`
	To     *float64 `json:"to"`
	Step   *float64 `json:"step"`
}

// TradePackSweepGrid 是资料包里的一组二维权衡网格。
// 轴范围与步数用指针，缺字段时拒绝，而不是当成 0。
type TradePackSweepGrid struct {
	ID     string   `json:"id"`
	Scheme string   `json:"scheme"`
	XParam string   `json:"x_param"`
	XMin   *float64 `json:"x_min"`
	XMax   *float64 `json:"x_max"`
	XSteps *int     `json:"x_steps"`
	YParam string   `json:"y_param"`
	YMin   *float64 `json:"y_min"`
	YMax   *float64 `json:"y_max"`
	YSteps *int     `json:"y_steps"`
}

// TradePackSchemeSummary 是资料包里的一份静态方案卡。
// scheme 可以是相对清单或 --root 的路径、绝对路径，或 preset:<id>。
type TradePackSchemeSummary struct {
	ID     string `json:"id"`
	Scheme string `json:"scheme"`
}

// TradePackSchemeDiffItem 是资料包里的一份静态方案参数差异。
// base 与 head 可以是相对清单或 --root 的路径、绝对路径，或 preset:<id>。
type TradePackSchemeDiffItem struct {
	ID   string `json:"id"`
	Base string `json:"base"`
	Head string `json:"head"`
}

// TradePackScheme 是资料包里一份参与方案的冻结身份。
type TradePackScheme struct {
	SchemeID       string `json:"scheme_id"`
	FrozenIdentity string `json:"frozen_identity"`
	SourceSHA256   string `json:"source_sha256"`
}

// TradePackArtifact 是一份已经算完的产物及其字节数和 SHA-256。
type TradePackArtifact struct {
	Name   string `json:"name"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// TradePackManifest 是资料包的机器可读清单。
// 不含时间戳或机器绝对路径。
type TradePackManifest struct {
	Title      string              `json:"title"`
	SpecSHA256 string              `json:"spec_sha256"`
	Schemes    []TradePackScheme   `json:"schemes"`
	Artifacts  []TradePackArtifact `json:"artifacts"`
	Honesty    ReportHonesty       `json:"honesty"`
}

// TradePackFile 是一份待写出的资料包文件。Name 只含安全文件名。
type TradePackFile struct {
	Name  string
	Bytes []byte
}

// TradePack 是已经在内存里算完的资料包。写出前全部产物都已校验。
type TradePack struct {
	Title    string
	Manifest TradePackManifest
	Files    []TradePackFile
	Readme   string
	Honesty  ReportHonesty
}

type loadedTradePackScheme struct {
	scheme   core.Scheme
	hash     string
	identity string
}

// ParseTradePackSpec 严格解析清单 JSON。未知字段、多余内容和缺项都拒绝。
func ParseTradePackSpec(raw []byte) (TradePackSpec, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var spec TradePackSpec
	if err := dec.Decode(&spec); err != nil {
		return TradePackSpec{}, &core.InputError{Path: "spec", Reason: "JSON 无法解析: " + err.Error()}
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return TradePackSpec{}, &core.InputError{Path: "spec", Reason: "JSON 含有多余内容"}
	}
	if err := validateTradePackSpec(spec); err != nil {
		return TradePackSpec{}, err
	}
	spec.Title = strings.TrimSpace(spec.Title)
	return spec, nil
}

// BuildTradePack 读取清单并在内存中生成全部产物。失败时不写输出目录。
// root 非空时，方案相对路径相对 root 解析；否则相对清单文件所在目录解析。
// 发表路径使用 DefaultPorts 的三份第一方内核。
func BuildTradePack(specPath, root string) (TradePack, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return TradePack{}, err
	}
	return BuildTradePackWithPorts(specPath, root, ports)
}

// BuildTradePackWithPorts 用调用方给出的内核端口生成资料包。
// 空端口字段按既有契约立刻拒绝。内部对照、权衡汇总、扫频和二维网格都走传入的 ports。
// 失败时不写输出目录，也不返回半份产物。
func BuildTradePackWithPorts(specPath, root string, ports Ports) (TradePack, error) {
	if err := requirePorts(ports); err != nil {
		return TradePack{}, err
	}
	if strings.TrimSpace(specPath) == "" {
		return TradePack{}, &core.InputError{Path: "spec", Reason: "不能为空"}
	}
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return TradePack{}, err
	}
	spec, err := ParseTradePackSpec(raw)
	if err != nil {
		return TradePack{}, err
	}
	base, err := tradePackBaseDir(specPath, root)
	if err != nil {
		return TradePack{}, err
	}
	return buildTradePackFromSpec(spec, raw, newDiskTradePackAccess(base), ports)
}

// WriteTradePack 在全部产物已经算完后创建输出目录并写出文件。
// 任一写出失败时删除本次新建的输出目录，不留下半成品。
func WriteTradePack(outDir string, pack TradePack) error {
	if strings.TrimSpace(outDir) == "" {
		return &core.InputError{Path: "out-dir", Reason: "不能为空"}
	}
	if len(pack.Files) == 0 {
		return fmt.Errorf("资料包没有可写出的产物")
	}
	info, err := os.Stat(outDir)
	created := false
	switch {
	case err == nil && !info.IsDir():
		return fmt.Errorf("输出路径已存在且不是目录: %s", outDir)
	case err == nil && info.IsDir():
		entries, readErr := os.ReadDir(outDir)
		if readErr != nil {
			return readErr
		}
		if len(entries) > 0 {
			return fmt.Errorf("输出目录已存在且非空: %s", outDir)
		}
	case os.IsNotExist(err):
		if mkErr := os.MkdirAll(outDir, 0o755); mkErr != nil {
			return mkErr
		}
		created = true
	default:
		return err
	}

	written := make([]string, 0, len(pack.Files))
	cleanup := func() {
		for _, path := range written {
			_ = os.Remove(path)
		}
		if created {
			_ = os.Remove(outDir)
		}
	}
	for _, file := range pack.Files {
		if err := validateTradePackFileName(file.Name); err != nil {
			cleanup()
			return err
		}
		path := filepath.Join(outDir, file.Name)
		if err := os.WriteFile(path, file.Bytes, 0o644); err != nil {
			cleanup()
			return err
		}
		written = append(written, path)
	}
	return nil
}

// RunTradePack 先完整计算资料包，成功后再写出输出目录。
// 发表路径使用 DefaultPorts 的三份第一方内核。
func RunTradePack(specPath, root, outDir string) (TradePack, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return TradePack{}, err
	}
	return RunTradePackWithPorts(specPath, root, outDir, ports)
}

// RunTradePackWithPorts 用调用方给出的内核端口计算并写出资料包。
// 空端口字段按既有契约立刻拒绝。失败时不留下半成品。
func RunTradePackWithPorts(specPath, root, outDir string, ports Ports) (TradePack, error) {
	pack, err := BuildTradePackWithPorts(specPath, root, ports)
	if err != nil {
		return TradePack{}, err
	}
	if err := WriteTradePack(outDir, pack); err != nil {
		return TradePack{}, err
	}
	return pack, nil
}

func validateTradePackSpec(spec TradePackSpec) error {
	if strings.TrimSpace(spec.Title) == "" {
		return &core.InputError{Path: "title", Reason: "必填，去空白后不能为空"}
	}
	hasCompare := spec.Compare != nil
	hasBatch := spec.BatchCompare != nil
	hasSweeps := spec.Sweeps != nil
	hasSweepGrids := spec.SweepGrids != nil
	hasSchemeSummaries := spec.SchemeSummaries != nil
	hasSchemeDiffs := spec.SchemeDiffs != nil
	if !hasCompare && !hasBatch && !hasSweeps && !hasSweepGrids && !hasSchemeSummaries && !hasSchemeDiffs {
		return &core.InputError{Path: "spec", Reason: "至少需要 compare、batch_compare、sweeps、sweep_grids、scheme_summaries 或 scheme_diffs 之一"}
	}
	if hasCompare {
		if err := validateTradePackSchemePath("compare.a", spec.Compare.A); err != nil {
			return err
		}
		if err := validateTradePackSchemePath("compare.b", spec.Compare.B); err != nil {
			return err
		}
	}
	if hasBatch {
		if len(spec.BatchCompare) < 2 {
			return &core.InputError{Path: "batch_compare", Reason: "至少需要两份方案"}
		}
		if len(spec.BatchCompare) > MaxBatchCompareSchemes {
			return &core.InputError{Path: "batch_compare", Reason: fmt.Sprintf("方案数 %d 超过上限 %d", len(spec.BatchCompare), MaxBatchCompareSchemes)}
		}
		for i, path := range spec.BatchCompare {
			if err := validateTradePackSchemePath(fmt.Sprintf("batch_compare[%d]", i), path); err != nil {
				return err
			}
		}
	}
	if hasSweeps {
		if len(spec.Sweeps) == 0 {
			return &core.InputError{Path: "sweeps", Reason: "不能是空数组"}
		}
		if len(spec.Sweeps) > MaxTradePackSweeps {
			return &core.InputError{Path: "sweeps", Reason: fmt.Sprintf("扫频组数 %d 超过上限 %d", len(spec.Sweeps), MaxTradePackSweeps)}
		}
		seen := make(map[string]bool, len(spec.Sweeps))
		for i, sweep := range spec.Sweeps {
			if err := validateTradePackSweep(i, sweep, seen); err != nil {
				return err
			}
		}
	}
	if hasSweepGrids {
		if len(spec.SweepGrids) == 0 {
			return &core.InputError{Path: "sweep_grids", Reason: "不能是空数组"}
		}
		if len(spec.SweepGrids) > MaxTradePackSweepGrids {
			return &core.InputError{Path: "sweep_grids", Reason: fmt.Sprintf("网格组数 %d 超过上限 %d", len(spec.SweepGrids), MaxTradePackSweepGrids)}
		}
		seen := make(map[string]bool, len(spec.SweepGrids))
		for i, grid := range spec.SweepGrids {
			if err := validateTradePackSweepGrid(i, grid, seen); err != nil {
				return err
			}
		}
	}
	if hasSchemeSummaries {
		if len(spec.SchemeSummaries) == 0 {
			return &core.InputError{Path: "scheme_summaries", Reason: "不能是空数组"}
		}
		if len(spec.SchemeSummaries) > MaxTradePackSchemeSummaries {
			return &core.InputError{Path: "scheme_summaries", Reason: fmt.Sprintf("方案摘要组数 %d 超过上限 %d", len(spec.SchemeSummaries), MaxTradePackSchemeSummaries)}
		}
		seen := make(map[string]bool, len(spec.SchemeSummaries))
		for i, item := range spec.SchemeSummaries {
			if err := validateTradePackSchemeSummary(i, item, seen); err != nil {
				return err
			}
		}
	}
	if hasSchemeDiffs {
		if len(spec.SchemeDiffs) == 0 {
			return &core.InputError{Path: "scheme_diffs", Reason: "不能是空数组"}
		}
		if len(spec.SchemeDiffs) > MaxTradePackSchemeDiffs {
			return &core.InputError{Path: "scheme_diffs", Reason: fmt.Sprintf("方案差异组数 %d 超过上限 %d", len(spec.SchemeDiffs), MaxTradePackSchemeDiffs)}
		}
		seen := make(map[string]bool, len(spec.SchemeDiffs))
		for i, item := range spec.SchemeDiffs {
			if err := validateTradePackSchemeDiffItem(i, item, seen); err != nil {
				return err
			}
		}
	}
	if err := validateTradePackArtifactNames(spec); err != nil {
		return err
	}
	return nil
}

func validateTradePackSweep(index int, sweep TradePackSweep, seen map[string]bool) error {
	prefix := fmt.Sprintf("sweeps[%d]", index)
	if err := validateTradePackSafeID(prefix+".id", sweep.ID, seen); err != nil {
		return err
	}
	if err := validateTradePackSchemePath(prefix+".scheme", sweep.Scheme); err != nil {
		return err
	}
	if strings.TrimSpace(sweep.Param) == "" {
		return &core.InputError{Path: prefix + ".param", Reason: "不能为空"}
	}
	if !supportedSweepParam(sweep.Param) {
		return &core.InputError{Path: prefix + ".param", Reason: "只能是 " + strings.Join(SweepParamNames, "、")}
	}
	if sweep.From == nil {
		return &core.InputError{Path: prefix + ".from", Reason: "必填"}
	}
	if sweep.To == nil {
		return &core.InputError{Path: prefix + ".to", Reason: "必填"}
	}
	if sweep.Step == nil {
		return &core.InputError{Path: prefix + ".step", Reason: "必填"}
	}
	return validateSweepParams(SweepParams{
		Param: sweep.Param,
		From:  *sweep.From,
		To:    *sweep.To,
		Step:  *sweep.Step,
	})
}

func validateTradePackSweepGrid(index int, grid TradePackSweepGrid, seen map[string]bool) error {
	prefix := fmt.Sprintf("sweep_grids[%d]", index)
	if err := validateTradePackSafeID(prefix+".id", grid.ID, seen); err != nil {
		return err
	}
	if err := validateTradePackSchemePath(prefix+".scheme", grid.Scheme); err != nil {
		return err
	}
	if strings.TrimSpace(grid.XParam) == "" {
		return &core.InputError{Path: prefix + ".x_param", Reason: "不能为空"}
	}
	if !supportedSweepParam(grid.XParam) {
		return &core.InputError{Path: prefix + ".x_param", Reason: "只能是 " + strings.Join(SweepParamNames, "、")}
	}
	if strings.TrimSpace(grid.YParam) == "" {
		return &core.InputError{Path: prefix + ".y_param", Reason: "不能为空"}
	}
	if !supportedSweepParam(grid.YParam) {
		return &core.InputError{Path: prefix + ".y_param", Reason: "只能是 " + strings.Join(SweepParamNames, "、")}
	}
	if grid.XParam == grid.YParam {
		return &core.InputError{Path: prefix + ".y_param", Reason: "两轴参数不能同名"}
	}
	if grid.XMin == nil {
		return &core.InputError{Path: prefix + ".x_min", Reason: "必填"}
	}
	if grid.XMax == nil {
		return &core.InputError{Path: prefix + ".x_max", Reason: "必填"}
	}
	if grid.XSteps == nil {
		return &core.InputError{Path: prefix + ".x_steps", Reason: "必填"}
	}
	if grid.YMin == nil {
		return &core.InputError{Path: prefix + ".y_min", Reason: "必填"}
	}
	if grid.YMax == nil {
		return &core.InputError{Path: prefix + ".y_max", Reason: "必填"}
	}
	if grid.YSteps == nil {
		return &core.InputError{Path: prefix + ".y_steps", Reason: "必填"}
	}
	if err := validateSweepGridAxis("x", *grid.XMin, *grid.XMax, *grid.XSteps); err != nil {
		return err
	}
	if err := validateSweepGridAxis("y", *grid.YMin, *grid.YMax, *grid.YSteps); err != nil {
		return err
	}
	total := *grid.XSteps * *grid.YSteps
	if total > MaxSweepGridPoints {
		return &core.InputError{Path: prefix + ".x_steps", Reason: fmt.Sprintf("网格点数 %d 超过上限 %d", total, MaxSweepGridPoints)}
	}
	return nil
}

func validateTradePackSchemeSummary(index int, item TradePackSchemeSummary, seen map[string]bool) error {
	prefix := fmt.Sprintf("scheme_summaries[%d]", index)
	if err := validateTradePackSafeID(prefix+".id", item.ID, seen); err != nil {
		return err
	}
	return validateTradePackSchemePath(prefix+".scheme", item.Scheme)
}

func validateTradePackSchemeDiffItem(index int, item TradePackSchemeDiffItem, seen map[string]bool) error {
	prefix := fmt.Sprintf("scheme_diffs[%d]", index)
	if err := validateTradePackSafeID(prefix+".id", item.ID, seen); err != nil {
		return err
	}
	if err := validateTradePackSchemePath(prefix+".base", item.Base); err != nil {
		return err
	}
	return validateTradePackSchemePath(prefix+".head", item.Head)
}

func validateTradePackSafeID(path, id string, seen map[string]bool) error {
	if id == "" {
		return &core.InputError{Path: path, Reason: "不能为空"}
	}
	if !tradePackSweepIDPattern.MatchString(id) {
		return &core.InputError{Path: path, Reason: "必须匹配 ^[a-z0-9][a-z0-9_-]{0,47}$"}
	}
	if seen[id] {
		return &core.InputError{Path: path, Reason: "同一清单内不得重复"}
	}
	seen[id] = true
	return nil
}

func validateTradePackSchemePath(path, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return &core.InputError{Path: path, Reason: "不能为空"}
	}
	if strings.ContainsRune(trimmed, 0) {
		return &core.InputError{Path: path, Reason: "路径不合法"}
	}
	if _, _, err := parseTradePackPresetSchemeRef(path, value); err != nil {
		return err
	}
	return nil
}

func validateTradePackArtifactNames(spec TradePackSpec) error {
	seen := make(map[string]bool, 8+3*len(spec.Sweeps)+3*len(spec.SweepGrids)+2*len(spec.SchemeSummaries)+2*len(spec.SchemeDiffs))
	add := func(name string) error {
		if err := validateTradePackFileName(name); err != nil {
			return err
		}
		if seen[name] {
			return &core.InputError{Path: "spec", Reason: "产物文件名不得重复: " + name}
		}
		seen[name] = true
		return nil
	}
	if spec.Compare != nil {
		if err := add(tradePackCompareMD); err != nil {
			return err
		}
		if err := add(tradePackCompareJSON); err != nil {
			return err
		}
	}
	if spec.BatchCompare != nil {
		if err := add(tradePackBatchMD); err != nil {
			return err
		}
		if err := add(tradePackBatchJSON); err != nil {
			return err
		}
		if err := add(tradePackBatchCSV); err != nil {
			return err
		}
	}
	for _, sweep := range spec.Sweeps {
		for _, ext := range []string{".md", ".json", ".csv"} {
			if err := add(tradePackSweepFilePref + sweep.ID + ext); err != nil {
				return err
			}
		}
	}
	for _, grid := range spec.SweepGrids {
		for _, ext := range []string{".md", ".json", ".csv"} {
			if err := add(tradePackSweepGridFilePref + grid.ID + ext); err != nil {
				return err
			}
		}
	}
	for _, item := range spec.SchemeSummaries {
		for _, ext := range []string{".md", ".json"} {
			if err := add(tradePackSchemeSummaryPref + item.ID + ext); err != nil {
				return err
			}
		}
	}
	for _, item := range spec.SchemeDiffs {
		for _, ext := range []string{".md", ".json"} {
			if err := add(tradePackSchemeDiffPref + item.ID + ext); err != nil {
				return err
			}
		}
	}
	if err := add(tradePackReadmeName); err != nil {
		return err
	}
	return add(tradePackManifestName)
}

func tradePackBaseDir(specPath, root string) (string, error) {
	if strings.TrimSpace(root) != "" {
		return root, nil
	}
	abs, err := filepath.Abs(specPath)
	if err != nil {
		return "", err
	}
	return filepath.Dir(abs), nil
}

func resolveTradePackPath(base, rel string) string {
	if filepath.IsAbs(rel) {
		return filepath.Clean(rel)
	}
	return filepath.Clean(filepath.Join(base, rel))
}

type tradePackSchemeAccess struct {
	load      func(ref string) (loadedTradePackScheme, error)
	summarize func(ref string) (SchemeSummaryReport, error)
	diff      func(baseRef, headRef string) (SchemeDiffReport, error)
}

func newDiskTradePackAccess(base string) tradePackSchemeAccess {
	cache := make(map[string]loadedTradePackScheme)
	return tradePackSchemeAccess{
		load: func(ref string) (loadedTradePackScheme, error) {
			id, isPreset, err := parseTradePackPresetSchemeRef("scheme", ref)
			if err != nil {
				return loadedTradePackScheme{}, err
			}
			if isPreset {
				return loadTradePackSchemeFromPresetID(cache, id)
			}
			return loadTradePackScheme(cache, resolveTradePackPath(base, ref))
		},
		summarize: func(ref string) (SchemeSummaryReport, error) {
			id, isPreset, err := parseTradePackPresetSchemeRef("scheme", ref)
			if err != nil {
				return SchemeSummaryReport{}, err
			}
			var report SchemeSummaryReport
			if isPreset {
				report, err = BuildSchemeSummaryFromPreset(id)
			} else {
				report, err = BuildSchemeSummaryFromFile(resolveTradePackPath(base, ref))
			}
			if err != nil {
				return SchemeSummaryReport{}, err
			}
			report.Source = strings.TrimSpace(ref)
			return report, nil
		},
		diff: func(baseRef, headRef string) (SchemeDiffReport, error) {
			baseSource, err := tradePackDiffSource(base, baseRef)
			if err != nil {
				return SchemeDiffReport{}, err
			}
			headSource, err := tradePackDiffSource(base, headRef)
			if err != nil {
				return SchemeDiffReport{}, err
			}
			report, err := DiffSchemeSources(baseSource, headSource)
			if err != nil {
				return SchemeDiffReport{}, err
			}
			report.Base.Path = strings.TrimSpace(baseRef)
			report.Head.Path = strings.TrimSpace(headRef)
			return report, nil
		},
	}
}

func tradePackDiffSource(base, ref string) (SchemeDiffSource, error) {
	id, isPreset, err := parseTradePackPresetSchemeRef("scheme", ref)
	if err != nil {
		return SchemeDiffSource{}, err
	}
	if isPreset {
		return SchemeDiffSource{Preset: id}, nil
	}
	return SchemeDiffSource{Path: resolveTradePackPath(base, ref)}, nil
}

func buildTradePackFromSpec(spec TradePackSpec, raw []byte, access tradePackSchemeAccess, ports Ports) (TradePack, error) {
	schemeCap := 0
	fileCap := 0
	if spec.Compare != nil {
		schemeCap += 2
		fileCap += 2
	}
	if spec.BatchCompare != nil {
		schemeCap += len(spec.BatchCompare)
		fileCap += 3
	}
	schemeCap += len(spec.Sweeps) + len(spec.SweepGrids) + len(spec.SchemeSummaries) + 2*len(spec.SchemeDiffs)
	fileCap += 3*len(spec.Sweeps) + 3*len(spec.SweepGrids) + 2*len(spec.SchemeSummaries) + 2*len(spec.SchemeDiffs)
	schemes := make([]TradePackScheme, 0, schemeCap)
	seenIdentity := make(map[string]bool, schemeCap)
	subFiles := make([]TradePackFile, 0, fileCap)

	addScheme := func(loaded loadedTradePackScheme) {
		if seenIdentity[loaded.identity] {
			return
		}
		seenIdentity[loaded.identity] = true
		schemes = append(schemes, TradePackScheme{
			SchemeID:       loaded.scheme.ID,
			FrozenIdentity: prefixedSHA256(loaded.identity),
			SourceSHA256:   prefixedSHA256(loaded.hash),
		})
	}

	if spec.Compare != nil {
		left, err := access.load(spec.Compare.A)
		if err != nil {
			return TradePack{}, fmt.Errorf("compare.a: %w", err)
		}
		right, err := access.load(spec.Compare.B)
		if err != nil {
			return TradePack{}, fmt.Errorf("compare.b: %w", err)
		}
		leftRun, err := RunWithPorts(left.scheme, left.hash, ports)
		if err != nil {
			return TradePack{}, fmt.Errorf("compare.a 估算未完成: %w", err)
		}
		rightRun, err := RunWithPorts(right.scheme, right.hash, ports)
		if err != nil {
			return TradePack{}, fmt.Errorf("compare.b 估算未完成: %w", err)
		}
		cmp, err := Compare(left.scheme, leftRun, right.scheme, rightRun)
		if err != nil {
			return TradePack{}, fmt.Errorf("compare 估算未完成: %w", err)
		}
		report, err := BuildCompareReport(left.scheme, right.scheme, cmp)
		if err != nil {
			return TradePack{}, fmt.Errorf("compare 估算未完成: %w", err)
		}
		formatted, err := tradePackMarkdownJSON(tradePackCompareMD, tradePackCompareJSON, func(format string) (string, error) {
			return FormatCompareReport(report, format)
		})
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles, formatted...)
		addScheme(left)
		addScheme(right)
	}

	if spec.BatchCompare != nil {
		inputs := make([]BatchSchemeInput, 0, len(spec.BatchCompare))
		loadedBatch := make([]loadedTradePackScheme, 0, len(spec.BatchCompare))
		for i, rel := range spec.BatchCompare {
			loaded, err := access.load(rel)
			if err != nil {
				return TradePack{}, fmt.Errorf("batch_compare[%d]: %w", i, err)
			}
			inputs = append(inputs, BatchSchemeInput{
				Scheme:       loaded.scheme,
				SourceSHA256: loaded.hash,
				Label:        loaded.scheme.ID,
			})
			loadedBatch = append(loadedBatch, loaded)
		}
		report, err := RunBatchCompareWithPorts(inputs, ports)
		if err != nil {
			return TradePack{}, fmt.Errorf("batch_compare 估算未完成: %w", err)
		}
		formatted, err := tradePackMarkdownJSONCSV(tradePackBatchMD, tradePackBatchJSON, tradePackBatchCSV, func(format string) (string, error) {
			return FormatBatchCompareReport(report, format)
		})
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles, formatted...)
		for _, loaded := range loadedBatch {
			addScheme(loaded)
		}
	}

	for i, sweep := range spec.Sweeps {
		loaded, err := access.load(sweep.Scheme)
		if err != nil {
			return TradePack{}, fmt.Errorf("sweeps[%d].scheme: %w", i, err)
		}
		report, err := RunSweepWithPorts(SweepParams{
			Scheme:       loaded.scheme,
			SourceSHA256: loaded.hash,
			Param:        sweep.Param,
			From:         *sweep.From,
			To:           *sweep.To,
			Step:         *sweep.Step,
		}, ports)
		if err != nil {
			return TradePack{}, fmt.Errorf("sweeps[%d] 估算未完成: %w", i, err)
		}
		formatted, err := tradePackMarkdownJSONCSV(
			tradePackSweepFilePref+sweep.ID+".md",
			tradePackSweepFilePref+sweep.ID+".json",
			tradePackSweepFilePref+sweep.ID+".csv",
			func(format string) (string, error) {
				return FormatSweepReport(report, format)
			},
		)
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles, formatted...)
		addScheme(loaded)
	}

	for i, grid := range spec.SweepGrids {
		loaded, err := access.load(grid.Scheme)
		if err != nil {
			return TradePack{}, fmt.Errorf("sweep_grids[%d].scheme: %w", i, err)
		}
		report, err := RunSweepGridWithPorts(SweepGridParams{
			Scheme:       loaded.scheme,
			SourceSHA256: loaded.hash,
			XParam:       grid.XParam,
			XMin:         *grid.XMin,
			XMax:         *grid.XMax,
			XSteps:       *grid.XSteps,
			YParam:       grid.YParam,
			YMin:         *grid.YMin,
			YMax:         *grid.YMax,
			YSteps:       *grid.YSteps,
		}, ports)
		if err != nil {
			return TradePack{}, fmt.Errorf("sweep_grids[%d] 估算未完成: %w", i, err)
		}
		formatted, err := tradePackMarkdownJSONCSV(
			tradePackSweepGridFilePref+grid.ID+".md",
			tradePackSweepGridFilePref+grid.ID+".json",
			tradePackSweepGridFilePref+grid.ID+".csv",
			func(format string) (string, error) {
				return FormatSweepGridReport(report, format)
			},
		)
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles, formatted...)
		addScheme(loaded)
	}

	for i, item := range spec.SchemeSummaries {
		loaded, err := access.load(item.Scheme)
		if err != nil {
			return TradePack{}, fmt.Errorf("scheme_summaries[%d].scheme: %w", i, err)
		}
		report, err := access.summarize(item.Scheme)
		if err != nil {
			return TradePack{}, fmt.Errorf("scheme_summaries[%d] 摘要未完成: %w", i, err)
		}
		formatted, err := tradePackMarkdownJSON(
			tradePackSchemeSummaryPref+item.ID+".md",
			tradePackSchemeSummaryPref+item.ID+".json",
			func(format string) (string, error) {
				return FormatSchemeSummaryReport(report, format)
			},
		)
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles, formatted...)
		addScheme(loaded)
	}

	for i, item := range spec.SchemeDiffs {
		loadedBase, err := access.load(item.Base)
		if err != nil {
			return TradePack{}, fmt.Errorf("scheme_diffs[%d].base: %w", i, err)
		}
		loadedHead, err := access.load(item.Head)
		if err != nil {
			return TradePack{}, fmt.Errorf("scheme_diffs[%d].head: %w", i, err)
		}
		report, err := access.diff(item.Base, item.Head)
		if err != nil {
			return TradePack{}, fmt.Errorf("scheme_diffs[%d] 差异未完成: %w", i, err)
		}
		formatted, err := tradePackMarkdownJSON(
			tradePackSchemeDiffPref+item.ID+".md",
			tradePackSchemeDiffPref+item.ID+".json",
			func(format string) (string, error) {
				return FormatSchemeDiffReport(report, format)
			},
		)
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles, formatted...)
		addScheme(loadedBase)
		addScheme(loadedHead)
	}

	honestyNote := reportHonestyLead + "这些数字不是测量，也不是独立验证参考。资料包只复用已经发表的" + tradePackHonestyReuse(spec) + "，不另写求解器。这不是科学验收。"
	honesty := defaultReportHonesty(honestyNote)
	subArtifacts := artifactsFromFiles(subFiles)
	readme := formatTradePackReadme(spec.Title, schemes, subArtifacts, honesty)
	readmeFile := TradePackFile{Name: tradePackReadmeName, Bytes: []byte(readme)}
	manifestArtifacts := make([]TradePackArtifact, 0, len(subArtifacts)+1)
	manifestArtifacts = append(manifestArtifacts, subArtifacts...)
	manifestArtifacts = append(manifestArtifacts, artifactFromFile(readmeFile))
	manifest := TradePackManifest{
		Title:      spec.Title,
		SpecSHA256: prefixedSHA256(core.HashBytes(raw)),
		Schemes:    schemes,
		Artifacts:  manifestArtifacts,
		Honesty:    honesty,
	}
	manifestJSON, err := encodeReportJSON(manifest)
	if err != nil {
		return TradePack{}, err
	}
	files := make([]TradePackFile, 0, len(subFiles)+2)
	files = append(files, subFiles...)
	files = append(files, readmeFile, TradePackFile{
		Name:  tradePackManifestName,
		Bytes: []byte(manifestJSON),
	})
	return TradePack{
		Title:    spec.Title,
		Manifest: manifest,
		Files:    files,
		Readme:   readme,
		Honesty:  honesty,
	}, nil
}

func tradePackHonestyReuse(spec TradePackSpec) string {
	if spec.SchemeSummaries == nil && spec.SchemeDiffs == nil {
		if spec.SweepGrids != nil {
			return "对照、权衡表、扫频和二维网格"
		}
		return "对照、权衡表和扫频"
	}
	parts := make([]string, 0, 6)
	if spec.Compare != nil {
		parts = append(parts, "对照")
	}
	if spec.BatchCompare != nil {
		parts = append(parts, "权衡表")
	}
	if spec.Sweeps != nil {
		parts = append(parts, "扫频")
	}
	if spec.SweepGrids != nil {
		parts = append(parts, "二维网格")
	}
	if spec.SchemeSummaries != nil {
		parts = append(parts, "方案摘要")
	}
	if spec.SchemeDiffs != nil {
		parts = append(parts, "方案参数差异")
	}
	return joinTradePackHonestyParts(parts)
}

func joinTradePackHonestyParts(parts []string) string {
	switch len(parts) {
	case 0:
		return "对照、权衡表和扫频"
	case 1:
		return parts[0]
	case 2:
		return parts[0] + "和" + parts[1]
	default:
		return strings.Join(parts[:len(parts)-1], "、") + "和" + parts[len(parts)-1]
	}
}

func tradePackMarkdownJSON(mdName, jsonName string, format func(string) (string, error)) ([]TradePackFile, error) {
	md, err := format(ReportFormatMarkdown)
	if err != nil {
		return nil, err
	}
	js, err := format(ReportFormatJSON)
	if err != nil {
		return nil, err
	}
	return []TradePackFile{
		{Name: mdName, Bytes: []byte(md)},
		{Name: jsonName, Bytes: []byte(js)},
	}, nil
}

func tradePackMarkdownJSONCSV(mdName, jsonName, csvName string, format func(string) (string, error)) ([]TradePackFile, error) {
	files, err := tradePackMarkdownJSON(mdName, jsonName, format)
	if err != nil {
		return nil, err
	}
	csvText, err := format(ReportFormatCSV)
	if err != nil {
		return nil, err
	}
	return append(files, TradePackFile{Name: csvName, Bytes: []byte(csvText)}), nil
}

func loadTradePackScheme(cache map[string]loadedTradePackScheme, path string) (loadedTradePackScheme, error) {
	if loaded, ok := cache[path]; ok {
		return loaded, nil
	}
	scheme, hash, err := schemejson.Load(path)
	if err != nil {
		return loadedTradePackScheme{}, err
	}
	if err := CheckRecordedBusLoad(scheme); err != nil {
		return loadedTradePackScheme{}, err
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		return loadedTradePackScheme{}, err
	}
	loaded := loadedTradePackScheme{scheme: scheme, hash: hash, identity: identity}
	cache[path] = loaded
	return loaded, nil
}

func artifactsFromFiles(files []TradePackFile) []TradePackArtifact {
	out := make([]TradePackArtifact, 0, len(files))
	for _, file := range files {
		out = append(out, artifactFromFile(file))
	}
	return out
}

func artifactFromFile(file TradePackFile) TradePackArtifact {
	return TradePackArtifact{
		Name:   file.Name,
		Bytes:  len(file.Bytes),
		SHA256: prefixedSHA256(core.HashBytes(file.Bytes)),
	}
}

func formatTradePackReadme(title string, schemes []TradePackScheme, artifacts []TradePackArtifact, honesty ReportHonesty) string {
	var b strings.Builder
	b.Grow(512 + 96*len(schemes) + 128*len(artifacts) + len(honesty.Note) + len(title))
	fmt.Fprintf(&b, "# %s\n\n", title)
	fmt.Fprintf(&b, "- 命令: `%s`\n", tradePackHeadline)
	fmt.Fprintf(&b, "- 机器可读清单: `%s`\n\n", tradePackManifestName)
	writeHonestyMarkdown(&b, honesty)
	fmt.Fprintf(&b, "\n## 参与方案冻结身份\n\n")
	fmt.Fprintf(&b, "| 方案编号 | 冻结身份 | 源 SHA-256 |\n")
	fmt.Fprintf(&b, "|---|---|---|\n")
	for _, scheme := range schemes {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` |\n", scheme.SchemeID, scheme.FrozenIdentity, scheme.SourceSHA256)
	}
	fmt.Fprintf(&b, "\n## 产物清单\n\n")
	fmt.Fprintf(&b, "| 文件名 | 字节数 | SHA-256 |\n")
	fmt.Fprintf(&b, "|---|---|---|\n")
	for _, artifact := range artifacts {
		fmt.Fprintf(&b, "| `%s` | %d | `%s` |\n", artifact.Name, artifact.Bytes, artifact.SHA256)
	}
	fmt.Fprintf(&b, "\n`%s` 记录同一份产物清单，并带上 `%s` 自身的字节数与 SHA-256。清单不含时间戳或机器绝对路径。\n", tradePackManifestName, tradePackReadmeName)
	return b.String()
}

func validateTradePackFileName(name string) error {
	if name == "" || name != filepath.Base(name) || strings.Contains(name, "..") {
		return fmt.Errorf("产物文件名不合法: %s", name)
	}
	return nil
}
