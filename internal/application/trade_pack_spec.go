package application

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

var tradePackSweepIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

func validateTradePackSpec(spec TradePackSpec) error {
	if strings.TrimSpace(spec.Title) == "" {
		return &core.InputError{Path: "title", Reason: "必填，去空白后不能为空"}
	}
	if spec.Compare == nil && spec.BatchCompare == nil && spec.Sweeps == nil && spec.SweepGrids == nil && spec.SchemeSummaries == nil && spec.SchemeDiffs == nil {
		return &core.InputError{Path: "spec", Reason: "至少需要 compare、batch_compare、sweeps、sweep_grids、scheme_summaries 或 scheme_diffs 之一"}
	}
	if spec.Compare != nil {
		if err := firstTradePackError(
			validateTradePackSchemePath("compare.a", spec.Compare.A),
			validateTradePackSchemePath("compare.b", spec.Compare.B),
		); err != nil {
			return err
		}
	}
	if spec.BatchCompare != nil {
		if err := validateTradePackCountedList("batch_compare", "至少需要两份方案", "方案数", len(spec.BatchCompare), 2, MaxBatchCompareSchemes); err != nil {
			return err
		}
		for i, path := range spec.BatchCompare {
			if err := validateTradePackSchemePath(fmt.Sprintf("batch_compare[%d]", i), path); err != nil {
				return err
			}
		}
	}
	if spec.Sweeps != nil {
		if err := validateTradePackIDList("sweeps", "扫频组数", spec.Sweeps, MaxTradePackSweeps, func(i int, item TradePackSweep, seen map[string]bool) error {
			return validateTradePackSweep(i, item, seen)
		}); err != nil {
			return err
		}
	}
	if spec.SweepGrids != nil {
		if err := validateTradePackIDList("sweep_grids", "网格组数", spec.SweepGrids, MaxTradePackSweepGrids, func(i int, item TradePackSweepGrid, seen map[string]bool) error {
			return validateTradePackSweepGrid(i, item, seen)
		}); err != nil {
			return err
		}
	}
	if spec.SchemeSummaries != nil {
		if err := validateTradePackIDList("scheme_summaries", "方案摘要组数", spec.SchemeSummaries, MaxTradePackSchemeSummaries, func(i int, item TradePackSchemeSummary, seen map[string]bool) error {
			return validateTradePackSchemeSummary(i, item, seen)
		}); err != nil {
			return err
		}
	}
	if spec.SchemeDiffs != nil {
		if err := validateTradePackIDList("scheme_diffs", "方案差异组数", spec.SchemeDiffs, MaxTradePackSchemeDiffs, func(i int, item TradePackSchemeDiffItem, seen map[string]bool) error {
			return validateTradePackSchemeDiffItem(i, item, seen)
		}); err != nil {
			return err
		}
	}
	return validateTradePackArtifactNames(spec)
}

func validateTradePackIDList[T any](path, countWord string, items []T, max int, validate func(int, T, map[string]bool) error) error {
	if err := validateTradePackCountedList(path, "不能是空数组", countWord, len(items), 1, max); err != nil {
		return err
	}
	seen := make(map[string]bool, len(items))
	for i, item := range items {
		if err := validate(i, item, seen); err != nil {
			return err
		}
	}
	return nil
}

func validateTradePackCountedList(path, tooFewReason, countWord string, n, min, max int) error {
	if n < min {
		return &core.InputError{Path: path, Reason: tooFewReason}
	}
	if n > max {
		return &core.InputError{Path: path, Reason: fmt.Sprintf("%s %d 超过上限 %d", countWord, n, max)}
	}
	return nil
}

func validateTradePackSweep(index int, sweep TradePackSweep, seen map[string]bool) error {
	prefix := fmt.Sprintf("sweeps[%d]", index)
	if err := firstTradePackError(
		validateTradePackSafeID(prefix+".id", sweep.ID, seen),
		validateTradePackSchemePath(prefix+".scheme", sweep.Scheme),
		validateTradePackSweepParam(prefix+".param", sweep.Param),
		requireTradePackValue(prefix+".from", sweep.From),
		requireTradePackValue(prefix+".to", sweep.To),
		requireTradePackValue(prefix+".step", sweep.Step),
	); err != nil {
		return err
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
	if err := firstTradePackError(
		validateTradePackSafeID(prefix+".id", grid.ID, seen),
		validateTradePackSchemePath(prefix+".scheme", grid.Scheme),
		validateTradePackSweepParam(prefix+".x_param", grid.XParam),
		validateTradePackSweepParam(prefix+".y_param", grid.YParam),
	); err != nil {
		return err
	}
	if grid.XParam == grid.YParam {
		return &core.InputError{Path: prefix + ".y_param", Reason: "两轴参数不能同名"}
	}
	if err := firstTradePackError(
		requireTradePackValue(prefix+".x_min", grid.XMin),
		requireTradePackValue(prefix+".x_max", grid.XMax),
		requireTradePackValue(prefix+".x_steps", grid.XSteps),
		requireTradePackValue(prefix+".y_min", grid.YMin),
		requireTradePackValue(prefix+".y_max", grid.YMax),
		requireTradePackValue(prefix+".y_steps", grid.YSteps),
	); err != nil {
		return err
	}
	if err := firstTradePackError(
		validateSweepGridAxis("x", *grid.XMin, *grid.XMax, *grid.XSteps),
		validateSweepGridAxis("y", *grid.YMin, *grid.YMax, *grid.YSteps),
	); err != nil {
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
	return firstTradePackError(
		validateTradePackSafeID(prefix+".id", item.ID, seen),
		validateTradePackSchemePath(prefix+".scheme", item.Scheme),
	)
}

func validateTradePackSchemeDiffItem(index int, item TradePackSchemeDiffItem, seen map[string]bool) error {
	prefix := fmt.Sprintf("scheme_diffs[%d]", index)
	return firstTradePackError(
		validateTradePackSafeID(prefix+".id", item.ID, seen),
		validateTradePackSchemePath(prefix+".base", item.Base),
		validateTradePackSchemePath(prefix+".head", item.Head),
	)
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

func validateTradePackSweepParam(path, param string) error {
	if strings.TrimSpace(param) == "" {
		return &core.InputError{Path: path, Reason: "不能为空"}
	}
	if !supportedSweepParam(param) {
		return &core.InputError{Path: path, Reason: "只能是 " + strings.Join(SweepParamNames, "、")}
	}
	return nil
}

func requireTradePackValue[T any](path string, value *T) error {
	if value == nil {
		return &core.InputError{Path: path, Reason: "必填"}
	}
	return nil
}

func validateTradePackArtifactNames(spec TradePackSpec) error {
	seen := make(map[string]bool, 8+3*len(spec.Sweeps)+3*len(spec.SweepGrids)+2*len(spec.SchemeSummaries)+2*len(spec.SchemeDiffs))
	add := func(names ...string) error {
		for _, name := range names {
			if err := validateTradePackFileName(name); err != nil {
				return err
			}
			if seen[name] {
				return &core.InputError{Path: "spec", Reason: "产物文件名不得重复: " + name}
			}
			seen[name] = true
		}
		return nil
	}
	if spec.Compare != nil {
		if err := add(tradePackCompareMD, tradePackCompareJSON); err != nil {
			return err
		}
	}
	if spec.BatchCompare != nil {
		if err := add(tradePackBatchMD, tradePackBatchJSON, tradePackBatchCSV); err != nil {
			return err
		}
	}
	for _, sweep := range spec.Sweeps {
		if err := add(tradePackPrefixedNames(tradePackSweepFilePref, sweep.ID, ".md", ".json", ".csv")...); err != nil {
			return err
		}
	}
	for _, grid := range spec.SweepGrids {
		if err := add(tradePackPrefixedNames(tradePackSweepGridFilePref, grid.ID, ".md", ".json", ".csv")...); err != nil {
			return err
		}
	}
	for _, item := range spec.SchemeSummaries {
		if err := add(tradePackPrefixedNames(tradePackSchemeSummaryPref, item.ID, ".md", ".json")...); err != nil {
			return err
		}
	}
	for _, item := range spec.SchemeDiffs {
		if err := add(tradePackPrefixedNames(tradePackSchemeDiffPref, item.ID, ".md", ".json")...); err != nil {
			return err
		}
	}
	return add(tradePackReadmeName, tradePackManifestName)
}

func tradePackPrefixedNames(prefix, id string, exts ...string) []string {
	names := make([]string, 0, len(exts))
	for _, ext := range exts {
		names = append(names, prefix+id+ext)
	}
	return names
}

func validateTradePackFileName(name string) error {
	if name == "" || name != filepath.Base(name) || strings.Contains(name, "..") {
		return fmt.Errorf("产物文件名不合法: %s", name)
	}
	return nil
}
