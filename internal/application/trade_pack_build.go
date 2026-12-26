package application

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

type loadedTradePackScheme struct {
	scheme   core.Scheme
	hash     string
	identity string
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
	schemeCap := len(spec.BatchCompare) + len(spec.Sweeps) + len(spec.SweepGrids) + len(spec.SchemeSummaries) + 2*len(spec.SchemeDiffs)
	fileCap := 3*len(spec.Sweeps) + 3*len(spec.SweepGrids) + 2*len(spec.SchemeSummaries) + 2*len(spec.SchemeDiffs)
	if spec.Compare != nil {
		schemeCap += 2
		fileCap += 2
	}
	if spec.BatchCompare != nil {
		fileCap += 3
	}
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
		left, err := loadTradePackAccessScheme(access, spec.Compare.A, "compare.a")
		if err != nil {
			return TradePack{}, err
		}
		right, err := loadTradePackAccessScheme(access, spec.Compare.B, "compare.b")
		if err != nil {
			return TradePack{}, err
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
		if err := appendTradePackMarkdownJSON(&subFiles, tradePackCompareMD, tradePackCompareJSON, func(format string) (string, error) {
			return FormatCompareReport(report, format)
		}); err != nil {
			return TradePack{}, err
		}
		addScheme(left)
		addScheme(right)
	}

	if spec.BatchCompare != nil {
		inputs := make([]BatchSchemeInput, 0, len(spec.BatchCompare))
		loadedBatch := make([]loadedTradePackScheme, 0, len(spec.BatchCompare))
		for i, rel := range spec.BatchCompare {
			loaded, err := loadTradePackAccessScheme(access, rel, fmt.Sprintf("batch_compare[%d]", i))
			if err != nil {
				return TradePack{}, err
			}
			inputs = append(inputs, BatchSchemeInput{Scheme: loaded.scheme, SourceSHA256: loaded.hash, Label: loaded.scheme.ID})
			loadedBatch = append(loadedBatch, loaded)
		}
		report, err := RunBatchCompareWithPorts(inputs, ports)
		if err != nil {
			return TradePack{}, fmt.Errorf("batch_compare 估算未完成: %w", err)
		}
		if err := appendTradePackMarkdownJSONCSV(&subFiles, tradePackBatchMD, tradePackBatchJSON, tradePackBatchCSV, func(format string) (string, error) {
			return FormatBatchCompareReport(report, format)
		}); err != nil {
			return TradePack{}, err
		}
		for _, loaded := range loadedBatch {
			addScheme(loaded)
		}
	}

	for i, sweep := range spec.Sweeps {
		loaded, err := loadTradePackAccessScheme(access, sweep.Scheme, fmt.Sprintf("sweeps[%d].scheme", i))
		if err != nil {
			return TradePack{}, err
		}
		report, err := RunSweepWithPorts(SweepParams{
			Scheme: loaded.scheme, SourceSHA256: loaded.hash, Param: sweep.Param,
			From: *sweep.From, To: *sweep.To, Step: *sweep.Step,
		}, ports)
		if err != nil {
			return TradePack{}, fmt.Errorf("sweeps[%d] 估算未完成: %w", i, err)
		}
		if err := appendTradePackPrefixedCSV(&subFiles, tradePackSweepFilePref, sweep.ID, func(format string) (string, error) {
			return FormatSweepReport(report, format)
		}); err != nil {
			return TradePack{}, err
		}
		addScheme(loaded)
	}

	for i, grid := range spec.SweepGrids {
		loaded, err := loadTradePackAccessScheme(access, grid.Scheme, fmt.Sprintf("sweep_grids[%d].scheme", i))
		if err != nil {
			return TradePack{}, err
		}
		report, err := RunSweepGridWithPorts(SweepGridParams{
			Scheme: loaded.scheme, SourceSHA256: loaded.hash,
			XParam: grid.XParam, XMin: *grid.XMin, XMax: *grid.XMax, XSteps: *grid.XSteps,
			YParam: grid.YParam, YMin: *grid.YMin, YMax: *grid.YMax, YSteps: *grid.YSteps,
		}, ports)
		if err != nil {
			return TradePack{}, fmt.Errorf("sweep_grids[%d] 估算未完成: %w", i, err)
		}
		if err := appendTradePackPrefixedCSV(&subFiles, tradePackSweepGridFilePref, grid.ID, func(format string) (string, error) {
			return FormatSweepGridReport(report, format)
		}); err != nil {
			return TradePack{}, err
		}
		addScheme(loaded)
	}

	for i, item := range spec.SchemeSummaries {
		loaded, err := loadTradePackAccessScheme(access, item.Scheme, fmt.Sprintf("scheme_summaries[%d].scheme", i))
		if err != nil {
			return TradePack{}, err
		}
		report, err := access.summarize(item.Scheme)
		if err != nil {
			return TradePack{}, fmt.Errorf("scheme_summaries[%d] 摘要未完成: %w", i, err)
		}
		if err := appendTradePackPrefixedJSON(&subFiles, tradePackSchemeSummaryPref, item.ID, func(format string) (string, error) {
			return FormatSchemeSummaryReport(report, format)
		}); err != nil {
			return TradePack{}, err
		}
		addScheme(loaded)
	}

	for i, item := range spec.SchemeDiffs {
		loadedBase, err := loadTradePackAccessScheme(access, item.Base, fmt.Sprintf("scheme_diffs[%d].base", i))
		if err != nil {
			return TradePack{}, err
		}
		loadedHead, err := loadTradePackAccessScheme(access, item.Head, fmt.Sprintf("scheme_diffs[%d].head", i))
		if err != nil {
			return TradePack{}, err
		}
		report, err := access.diff(item.Base, item.Head)
		if err != nil {
			return TradePack{}, fmt.Errorf("scheme_diffs[%d] 差异未完成: %w", i, err)
		}
		if err := appendTradePackPrefixedJSON(&subFiles, tradePackSchemeDiffPref, item.ID, func(format string) (string, error) {
			return FormatSchemeDiffReport(report, format)
		}); err != nil {
			return TradePack{}, err
		}
		addScheme(loadedBase)
		addScheme(loadedHead)
	}

	return assembleTradePack(spec, raw, schemes, subFiles)
}

func loadTradePackAccessScheme(access tradePackSchemeAccess, ref, prefix string) (loadedTradePackScheme, error) {
	loaded, err := access.load(ref)
	if err != nil {
		return loadedTradePackScheme{}, fmt.Errorf("%s: %w", prefix, err)
	}
	return loaded, nil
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
