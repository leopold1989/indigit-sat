package application

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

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
