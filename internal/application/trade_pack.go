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
	MaxTradePackSweeps         = 10
	MaxTradePackSweepGrids     = 10
	tradePackHeadline          = "indigit-sat trade-pack"
	tradePackReadmeName        = "README.md"
	tradePackManifestName      = "manifest.json"
	tradePackCompareMD         = "compare.md"
	tradePackCompareJSON       = "compare.json"
	tradePackBatchMD           = "batch-compare.md"
	tradePackBatchJSON         = "batch-compare.json"
	tradePackBatchCSV          = "batch-compare.csv"
	tradePackSweepFilePref     = "sweep-"
	tradePackSweepGridFilePref = "sweep-grid-"
)

var tradePackSweepIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

// TradePackSpec 是声明式权衡资料包清单。
// 未知字段拒绝。相对方案路径按 --root 或清单所在目录解析。
type TradePackSpec struct {
	Title        string               `json:"title"`
	Compare      *TradePackCompare    `json:"compare,omitempty"`
	BatchCompare []string             `json:"batch_compare,omitempty"`
	Sweeps       []TradePackSweep     `json:"sweeps,omitempty"`
	SweepGrids   []TradePackSweepGrid `json:"sweep_grids,omitempty"`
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
	return buildTradePackFromSpec(spec, raw, base, ports)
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
	if !hasCompare && !hasBatch && !hasSweeps && !hasSweepGrids {
		return &core.InputError{Path: "spec", Reason: "至少需要 compare、batch_compare、sweeps 或 sweep_grids 之一"}
	}
	if hasCompare {
		if strings.TrimSpace(spec.Compare.A) == "" {
			return &core.InputError{Path: "compare.a", Reason: "不能为空"}
		}
		if strings.TrimSpace(spec.Compare.B) == "" {
			return &core.InputError{Path: "compare.b", Reason: "不能为空"}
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
			if strings.TrimSpace(path) == "" {
				return &core.InputError{Path: fmt.Sprintf("batch_compare[%d]", i), Reason: "不能为空"}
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
	if err := validateTradePackArtifactNames(spec); err != nil {
		return err
	}
	return nil
}

func validateTradePackSweep(index int, sweep TradePackSweep, seen map[string]bool) error {
	prefix := fmt.Sprintf("sweeps[%d]", index)
	if sweep.ID == "" {
		return &core.InputError{Path: prefix + ".id", Reason: "不能为空"}
	}
	if !tradePackSweepIDPattern.MatchString(sweep.ID) {
		return &core.InputError{Path: prefix + ".id", Reason: "必须匹配 ^[a-z0-9][a-z0-9_-]{0,47}$"}
	}
	if seen[sweep.ID] {
		return &core.InputError{Path: prefix + ".id", Reason: "同一清单内不得重复"}
	}
	seen[sweep.ID] = true
	if strings.TrimSpace(sweep.Scheme) == "" {
		return &core.InputError{Path: prefix + ".scheme", Reason: "不能为空"}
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
	if grid.ID == "" {
		return &core.InputError{Path: prefix + ".id", Reason: "不能为空"}
	}
	if !tradePackSweepIDPattern.MatchString(grid.ID) {
		return &core.InputError{Path: prefix + ".id", Reason: "必须匹配 ^[a-z0-9][a-z0-9_-]{0,47}$"}
	}
	if seen[grid.ID] {
		return &core.InputError{Path: prefix + ".id", Reason: "同一清单内不得重复"}
	}
	seen[grid.ID] = true
	if strings.TrimSpace(grid.Scheme) == "" {
		return &core.InputError{Path: prefix + ".scheme", Reason: "不能为空"}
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

func validateTradePackArtifactNames(spec TradePackSpec) error {
	seen := make(map[string]bool, 8+3*len(spec.Sweeps)+3*len(spec.SweepGrids))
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

func buildTradePackFromSpec(spec TradePackSpec, raw []byte, base string, ports Ports) (TradePack, error) {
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
	schemeCap += len(spec.Sweeps) + len(spec.SweepGrids)
	fileCap += 3*len(spec.Sweeps) + 3*len(spec.SweepGrids)
	cache := make(map[string]loadedTradePackScheme, schemeCap)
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
		left, err := loadTradePackScheme(cache, resolveTradePackPath(base, spec.Compare.A))
		if err != nil {
			return TradePack{}, fmt.Errorf("compare.a: %w", err)
		}
		right, err := loadTradePackScheme(cache, resolveTradePackPath(base, spec.Compare.B))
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
		md, err := FormatCompareReport(report, ReportFormatMarkdown)
		if err != nil {
			return TradePack{}, err
		}
		js, err := FormatCompareReport(report, ReportFormatJSON)
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles,
			TradePackFile{Name: tradePackCompareMD, Bytes: []byte(md)},
			TradePackFile{Name: tradePackCompareJSON, Bytes: []byte(js)},
		)
		addScheme(left)
		addScheme(right)
	}

	if spec.BatchCompare != nil {
		inputs := make([]BatchSchemeInput, 0, len(spec.BatchCompare))
		loadedBatch := make([]loadedTradePackScheme, 0, len(spec.BatchCompare))
		for i, rel := range spec.BatchCompare {
			loaded, err := loadTradePackScheme(cache, resolveTradePackPath(base, rel))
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
		md, err := FormatBatchCompareReport(report, ReportFormatMarkdown)
		if err != nil {
			return TradePack{}, err
		}
		js, err := FormatBatchCompareReport(report, ReportFormatJSON)
		if err != nil {
			return TradePack{}, err
		}
		csvText, err := FormatBatchCompareReport(report, ReportFormatCSV)
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles,
			TradePackFile{Name: tradePackBatchMD, Bytes: []byte(md)},
			TradePackFile{Name: tradePackBatchJSON, Bytes: []byte(js)},
			TradePackFile{Name: tradePackBatchCSV, Bytes: []byte(csvText)},
		)
		for _, loaded := range loadedBatch {
			addScheme(loaded)
		}
	}

	for i, sweep := range spec.Sweeps {
		loaded, err := loadTradePackScheme(cache, resolveTradePackPath(base, sweep.Scheme))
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
		md, err := FormatSweepReport(report, ReportFormatMarkdown)
		if err != nil {
			return TradePack{}, err
		}
		js, err := FormatSweepReport(report, ReportFormatJSON)
		if err != nil {
			return TradePack{}, err
		}
		csvText, err := FormatSweepReport(report, ReportFormatCSV)
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles,
			TradePackFile{Name: tradePackSweepFilePref + sweep.ID + ".md", Bytes: []byte(md)},
			TradePackFile{Name: tradePackSweepFilePref + sweep.ID + ".json", Bytes: []byte(js)},
			TradePackFile{Name: tradePackSweepFilePref + sweep.ID + ".csv", Bytes: []byte(csvText)},
		)
		addScheme(loaded)
	}

	for i, grid := range spec.SweepGrids {
		loaded, err := loadTradePackScheme(cache, resolveTradePackPath(base, grid.Scheme))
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
		md, err := FormatSweepGridReport(report, ReportFormatMarkdown)
		if err != nil {
			return TradePack{}, err
		}
		js, err := FormatSweepGridReport(report, ReportFormatJSON)
		if err != nil {
			return TradePack{}, err
		}
		csvText, err := FormatSweepGridReport(report, ReportFormatCSV)
		if err != nil {
			return TradePack{}, err
		}
		subFiles = append(subFiles,
			TradePackFile{Name: tradePackSweepGridFilePref + grid.ID + ".md", Bytes: []byte(md)},
			TradePackFile{Name: tradePackSweepGridFilePref + grid.ID + ".json", Bytes: []byte(js)},
			TradePackFile{Name: tradePackSweepGridFilePref + grid.ID + ".csv", Bytes: []byte(csvText)},
		)
		addScheme(loaded)
	}

	honestyNote := reportHonestyLead + "这些数字不是测量，也不是独立验证参考。资料包只复用已经发表的对照、权衡表和扫频，不另写求解器。这不是科学验收。"
	if spec.SweepGrids != nil {
		honestyNote = reportHonestyLead + "这些数字不是测量，也不是独立验证参考。资料包只复用已经发表的对照、权衡表、扫频和二维网格，不另写求解器。这不是科学验收。"
	}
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
