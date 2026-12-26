package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
	ID     string      `json:"id"`
	Scheme string      `json:"scheme"`
	Param  string      `json:"param"`
	From   *float64    `json:"from"`
	To     *float64    `json:"to"`
	Step   *float64    `json:"step"`
	Limits SweepLimits `json:"limits,omitzero"`
}

// TradePackSweepGrid 是资料包里的一组二维权衡网格。
// 轴范围与步数用指针，缺字段时拒绝，而不是当成 0。
type TradePackSweepGrid struct {
	ID     string      `json:"id"`
	Scheme string      `json:"scheme"`
	XParam string      `json:"x_param"`
	XMin   *float64    `json:"x_min"`
	XMax   *float64    `json:"x_max"`
	XSteps *int        `json:"x_steps"`
	YParam string      `json:"y_param"`
	YMin   *float64    `json:"y_min"`
	YMax   *float64    `json:"y_max"`
	YSteps *int        `json:"y_steps"`
	Limits SweepLimits `json:"limits,omitzero"`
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

// ParseTradePackSpec 严格解析清单 JSON。未知字段、多余内容和缺项都拒绝。
func ParseTradePackSpec(raw []byte) (TradePackSpec, error) {
	var spec TradePackSpec
	parseErr, extra := decodeTradePackJSON(raw, &spec, true)
	if parseErr != nil {
		return TradePackSpec{}, &core.InputError{Path: "spec", Reason: "JSON 无法解析: " + parseErr.Error()}
	}
	if extra {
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
