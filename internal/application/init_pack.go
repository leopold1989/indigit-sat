package application

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/packs"
	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/atomicfile"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	initTradePackDefaultFrom = packs.PresetDefaultSSO
	initTradePackHonestyNote = "生成的资料包规范仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些参数不是测量，也不是独立验证参考。写出文件不是科学验收。"
)

// InitTradePackRequest 描述一次离线资料包规范模板生成。
type InitTradePackRequest struct {
	From string
}

// InitTradePackResult 是校验通过后的生成结果。JSON 为将要写出的规范字节。
// 不含时间戳、主机名或绝对磁盘路径。
type InitTradePackResult struct {
	From         string
	Title        string
	JSON         []byte
	SourceSHA256 string
}

// SupportedInitTradePackFromValues 列出 --from 接受的资料包预设名。
func SupportedInitTradePackFromValues() []string {
	return packs.PresetIDs()
}

// ResolveInitTradePackFrom 把 --from 收成规范资料包预设名。空值视为 default-sso。
func ResolveInitTradePackFrom(from string) (string, error) {
	value := strings.TrimSpace(from)
	if value == "" {
		return initTradePackDefaultFrom, nil
	}
	return ResolveTradePackPreset(value)
}

// GenerateInitTradePack 从嵌入资料包预设生成可跨目录运行的规范 JSON。
// 仓内相对方案路径改写成 preset:<id>。不写文件。
func GenerateInitTradePack(req InitTradePackRequest) (*InitTradePackResult, error) {
	from, err := ResolveInitTradePackFrom(req.From)
	if err != nil {
		return nil, err
	}
	raw, err := packs.PresetBytes(from)
	if err != nil {
		return nil, err
	}
	spec, err := ParseTradePackSpec(raw)
	if err != nil {
		return nil, err
	}
	rewritten, err := rewriteTradePackSpecPresetRefs(spec)
	if err != nil {
		return nil, err
	}
	body, err := marshalInitTradePackJSON(rewritten)
	if err != nil {
		return nil, err
	}
	if _, err := ParseTradePackSpec(body); err != nil {
		return nil, err
	}
	return &InitTradePackResult{
		From:         from,
		Title:        rewritten.Title,
		JSON:         body,
		SourceSHA256: prefixedSHA256(core.HashBytes(body)),
	}, nil
}

// WriteInitTradePack 把已经生成的规范字节写到 path。
// 目标是目录时拒绝。目标已存在且未传 force 时拒绝覆盖，不改原文件。父目录必须已经存在。
func WriteInitTradePack(path string, force bool, result *InitTradePackResult) error {
	if strings.TrimSpace(path) == "" {
		return &core.InputError{Path: "out", Reason: "路径不能为空"}
	}
	if result == nil || len(result.JSON) == 0 {
		return fmt.Errorf("生成结果为空")
	}
	info, err := os.Stat(path)
	if err == nil {
		if info.IsDir() {
			return fmt.Errorf("目标路径是目录，拒绝写入")
		}
		if !force {
			return fmt.Errorf("目标文件已存在，未传 --force，拒绝覆盖")
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("无法检查目标路径")
	}
	dir := filepath.Dir(path)
	dirInfo, dirErr := os.Stat(dir)
	if dirErr != nil || !dirInfo.IsDir() {
		return fmt.Errorf("目录不存在: %s", dir)
	}
	if err := atomicfile.Write(path, result.JSON); err != nil {
		return err
	}
	return nil
}

// InitTradePack 生成并写出资料包规范文件。生成失败或写出失败时不留下半成品。
func InitTradePack(path string, force bool, req InitTradePackRequest) (*InitTradePackResult, error) {
	result, err := GenerateInitTradePack(req)
	if err != nil {
		return nil, err
	}
	if err := WriteInitTradePack(path, force, result); err != nil {
		return nil, err
	}
	return result, nil
}

// FormatInitTradePackSummary 写出确定性中文摘要。不含绝对磁盘路径、时间戳或主机名。
func FormatInitTradePackSummary(result *InitTradePackResult) string {
	if result == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "资料包规范已写出\n")
	fmt.Fprintf(&b, "模板来源: %s\n", result.From)
	fmt.Fprintf(&b, "标题: %s\n", result.Title)
	fmt.Fprintf(&b, "source_sha256: %s\n", result.SourceSHA256)
	fmt.Fprintf(&b, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(&b, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(&b, "SAT-REQ-007: %s\n", SatReq007NotSatisfied)
	fmt.Fprintf(&b, "Stage F: %s\n", StageFNotMet)
	fmt.Fprintf(&b, "%s\n", initTradePackHonestyNote)
	return b.String()
}

func rewriteTradePackSpecPresetRefs(spec TradePackSpec) (TradePackSpec, error) {
	out := spec
	if spec.Compare != nil {
		compare := *spec.Compare
		a, err := rewriteTradePackSchemeRefToPreset("compare.a", compare.A)
		if err != nil {
			return TradePackSpec{}, err
		}
		b, err := rewriteTradePackSchemeRefToPreset("compare.b", compare.B)
		if err != nil {
			return TradePackSpec{}, err
		}
		compare.A = a
		compare.B = b
		out.Compare = &compare
	}
	if spec.BatchCompare != nil {
		batch := make([]string, len(spec.BatchCompare))
		for i, ref := range spec.BatchCompare {
			rewritten, err := rewriteTradePackSchemeRefToPreset(fmt.Sprintf("batch_compare[%d]", i), ref)
			if err != nil {
				return TradePackSpec{}, err
			}
			batch[i] = rewritten
		}
		out.BatchCompare = batch
	}
	if spec.Sweeps != nil {
		sweeps := make([]TradePackSweep, len(spec.Sweeps))
		copy(sweeps, spec.Sweeps)
		for i := range sweeps {
			rewritten, err := rewriteTradePackSchemeRefToPreset(fmt.Sprintf("sweeps[%d].scheme", i), sweeps[i].Scheme)
			if err != nil {
				return TradePackSpec{}, err
			}
			sweeps[i].Scheme = rewritten
		}
		out.Sweeps = sweeps
	}
	if spec.SweepGrids != nil {
		grids := make([]TradePackSweepGrid, len(spec.SweepGrids))
		copy(grids, spec.SweepGrids)
		for i := range grids {
			rewritten, err := rewriteTradePackSchemeRefToPreset(fmt.Sprintf("sweep_grids[%d].scheme", i), grids[i].Scheme)
			if err != nil {
				return TradePackSpec{}, err
			}
			grids[i].Scheme = rewritten
		}
		out.SweepGrids = grids
	}
	if spec.SchemeSummaries != nil {
		items := make([]TradePackSchemeSummary, len(spec.SchemeSummaries))
		copy(items, spec.SchemeSummaries)
		for i := range items {
			rewritten, err := rewriteTradePackSchemeRefToPreset(fmt.Sprintf("scheme_summaries[%d].scheme", i), items[i].Scheme)
			if err != nil {
				return TradePackSpec{}, err
			}
			items[i].Scheme = rewritten
		}
		out.SchemeSummaries = items
	}
	if spec.SchemeDiffs != nil {
		items := make([]TradePackSchemeDiffItem, len(spec.SchemeDiffs))
		copy(items, spec.SchemeDiffs)
		for i := range items {
			base, err := rewriteTradePackSchemeRefToPreset(fmt.Sprintf("scheme_diffs[%d].base", i), items[i].Base)
			if err != nil {
				return TradePackSpec{}, err
			}
			head, err := rewriteTradePackSchemeRefToPreset(fmt.Sprintf("scheme_diffs[%d].head", i), items[i].Head)
			if err != nil {
				return TradePackSpec{}, err
			}
			items[i].Base = base
			items[i].Head = head
		}
		out.SchemeDiffs = items
	}
	return out, nil
}

func rewriteTradePackSchemeRefToPreset(path, ref string) (string, error) {
	if id, ok, err := parseTradePackPresetSchemeRef(path, ref); err != nil {
		return "", err
	} else if ok {
		return tradePackPresetSchemeRef(id), nil
	}
	base := filepath.Base(strings.TrimSpace(ref))
	id := strings.TrimSuffix(base, ".json")
	if _, err := schemes.PresetFileName(id); err != nil {
		return "", &core.InputError{
			Path:   path,
			Reason: "资料包模板只能引用嵌入方案 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am",
		}
	}
	return tradePackPresetSchemeRef(id), nil
}

func marshalInitTradePackJSON(spec TradePackSpec) ([]byte, error) {
	body, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(body, '\n'), nil
}
