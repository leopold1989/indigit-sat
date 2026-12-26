package application

import (
	"sort"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func loadSchemeDiffSource(label string, source SchemeDiffSource) (loadedSchemeDiffSide, error) {
	preset := strings.TrimSpace(source.Preset)
	if preset != "" && strings.TrimSpace(source.Path) != "" {
		return loadedSchemeDiffSide{}, &core.InputError{Path: label, Reason: "必须二选一给出路径或预设"}
	}
	if preset != "" {
		return loadSchemeDiffSideFromPreset(label, preset)
	}
	return loadSchemeDiffSide(label, source.Path)
}

func loadSchemeDiffSideFromPreset(label, preset string) (loadedSchemeDiffSide, error) {
	id, err := ResolveShowSchemePreset(preset)
	if err != nil {
		return loadedSchemeDiffSide{}, err
	}
	raw, err := schemes.PresetBytes(id)
	if err != nil {
		return loadedSchemeDiffSide{}, err
	}
	return loadSchemeDiffSideBytes(label, SchemeDiffPresetPath(id), raw)
}

func loadSchemeDiffSide(label, path string) (loadedSchemeDiffSide, error) {
	raw, err := readSchemeJSONFile(path, label)
	if err != nil {
		return loadedSchemeDiffSide{}, err
	}
	return loadSchemeDiffSideBytes(label, path, raw)
}

func loadSchemeDiffSideBytes(label, path string, raw []byte) (loadedSchemeDiffSide, error) {
	scheme, err := schemejson.Decode(raw)
	if err != nil {
		return loadedSchemeDiffSide{}, err
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		return loadedSchemeDiffSide{}, &core.InputError{Path: label, Reason: "无法计算冻结身份"}
	}
	return loadedSchemeDiffSide{
		side: SchemeDiffSide{
			Path:           path,
			SchemeID:       scheme.ID,
			SourceSHA256:   prefixedSHA256(core.HashBytes(raw)),
			FrozenIdentity: prefixedSHA256(identity),
		},
		scheme: scheme,
	}, nil
}

func buildSchemeDiffReport(base, head loadedSchemeDiffSide) (SchemeDiffReport, error) {
	left, err := leaves(base.scheme)
	if err != nil {
		return SchemeDiffReport{}, err
	}
	right, err := leaves(head.scheme)
	if err != nil {
		return SchemeDiffReport{}, err
	}
	entries := diffSchemeLeaves(left, right)
	return SchemeDiffReport{
		Command:     schemeDiffHeadline,
		Base:        base.side,
		Head:        head.side,
		Identical:   len(entries) == 0,
		ChangeCount: len(entries),
		Entries:     entries,
		Honesty:     defaultReportHonesty(schemeDiffHonestyNote),
	}, nil
}

func diffSchemeLeaves(left, right map[string]string) []SchemeDiffEntry {
	keys := make([]string, 0, len(left)+len(right))
	seen := make(map[string]struct{}, len(left)+len(right))
	for key := range left {
		keys = append(keys, key)
		seen[key] = struct{}{}
	}
	for key := range right {
		if _, ok := seen[key]; ok {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	entries := make([]SchemeDiffEntry, 0)
	for _, key := range keys {
		baseValue, baseOK := left[key]
		headValue, headOK := right[key]
		if baseOK && headOK && baseValue == headValue {
			continue
		}
		entries = append(entries, SchemeDiffEntry{
			Path: key,
			Base: schemeDiffLeafValue(baseValue, baseOK),
			Head: schemeDiffLeafValue(headValue, headOK),
		})
	}
	return entries
}

func schemeDiffLeafValue(value string, present bool) string {
	if !present {
		return reportMissing
	}
	return value
}
