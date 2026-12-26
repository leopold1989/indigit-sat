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
