package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

// pathPresetSource 约束 Path/Preset 二选一的 CLI 多来源列表元素类型。
type pathPresetSource interface {
	application.SchemeSource | application.BatchCompareSource
}

func multiSourceFields[S pathPresetSource](src S) (path, preset string) {
	switch s := any(src).(type) {
	case application.SchemeSource:
		return s.Path, s.Preset
	case application.BatchCompareSource:
		return s.Path, s.Preset
	default:
		panic("pathPresetSource")
	}
}

func multiSourcePaths[S pathPresetSource](sources []S) []string {
	out := make([]string, 0, len(sources))
	for _, src := range sources {
		path, _ := multiSourceFields(src)
		out = append(out, path)
	}
	return out
}

func multiSourceFlagString[S pathPresetSource](sources []S) string {
	parts := make([]string, 0, len(sources))
	for _, src := range sources {
		path, preset := multiSourceFields(src)
		if preset != "" {
			parts = append(parts, preset)
			continue
		}
		parts = append(parts, path)
	}
	return strings.Join(parts, ",")
}

type multiSourceSchemeFlag[S pathPresetSource] struct {
	sources *[]S
}

func (f *multiSourceSchemeFlag[S]) String() string {
	if f == nil || f.sources == nil {
		return ""
	}
	return multiSourceFlagString(*f.sources)
}

func (f *multiSourceSchemeFlag[S]) Set(value string) error {
	if value == "" {
		return fmt.Errorf("不能为空")
	}
	var next S
	switch any(next).(type) {
	case application.SchemeSource:
		*f.sources = append(*f.sources, any(application.SchemeSource{Path: value}).(S))
	case application.BatchCompareSource:
		*f.sources = append(*f.sources, any(application.BatchCompareSource{Path: value}).(S))
	default:
		panic("pathPresetSource")
	}
	return nil
}

type multiSourcePresetFlag[S pathPresetSource] struct {
	sources *[]S
}

func (f *multiSourcePresetFlag[S]) String() string {
	if f == nil || f.sources == nil {
		return ""
	}
	return multiSourceFlagString(*f.sources)
}

func (f *multiSourcePresetFlag[S]) Set(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("不能为空")
	}
	var next S
	switch any(next).(type) {
	case application.SchemeSource:
		*f.sources = append(*f.sources, any(application.SchemeSource{Preset: value}).(S))
	case application.BatchCompareSource:
		*f.sources = append(*f.sources, any(application.BatchCompareSource{Preset: value}).(S))
	default:
		panic("pathPresetSource")
	}
	return nil
}

func varMultiSourceSchemePreset[S pathPresetSource](fs *flag.FlagSet, sources *[]S, schemeHelp, presetHelp string) {
	fs.Var(&multiSourceSchemeFlag[S]{sources: sources}, "scheme", schemeHelp)
	fs.Var(&multiSourcePresetFlag[S]{sources: sources}, "preset", presetHelp)
}

func withMultiSourcePreset[S pathPresetSource](src S, id string) S {
	switch s := any(src).(type) {
	case application.SchemeSource:
		s.Preset = id
		return any(s).(S)
	case application.BatchCompareSource:
		s.Preset = id
		return any(s).(S)
	default:
		panic("pathPresetSource")
	}
}

func resolvePathPresetPresets[S pathPresetSource](sources []S, stderr io.Writer) ([]S, int) {
	resolved := make([]S, 0, len(sources))
	for _, src := range sources {
		if _, preset := multiSourceFields(src); preset != "" {
			id, err := application.ResolveShowSchemePreset(preset)
			if err != nil {
				fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
				return nil, 2
			}
			resolved = append(resolved, withMultiSourcePreset(src, id))
			continue
		}
		resolved = append(resolved, src)
	}
	return resolved, 0
}

func publishResolvedSchemeSources(
	sources []application.SchemeSource,
	missing bool,
	format func([]application.SchemeSource) (string, error),
	out string,
	stdout, stderr io.Writer,
) int {
	if code := rejectMissingFlags(stderr, missing); code != 0 {
		return code
	}
	resolved, code := resolvePathPresetPresets(sources, stderr)
	if code != 0 {
		return code
	}
	text, err := format(resolved)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, out, stdout, stderr)
}

func runPublishedCompare(aPath, bPath string, stderr io.Writer) (core.Scheme, core.Scheme, application.Comparison, int) {
	as, aHash, bs, bHash, code := loadSchemePair(aPath, bPath, stderr)
	if code != 0 {
		return core.Scheme{}, core.Scheme{}, application.Comparison{}, code
	}
	ar, err := application.Run(as, aHash)
	if err != nil {
		return core.Scheme{}, core.Scheme{}, application.Comparison{}, failRun(err, stderr)
	}
	br, err := application.Run(bs, bHash)
	if err != nil {
		return core.Scheme{}, core.Scheme{}, application.Comparison{}, failRun(err, stderr)
	}
	cmp, err := application.Compare(as, ar, bs, br)
	if err != nil {
		return core.Scheme{}, core.Scheme{}, application.Comparison{}, failEstimate(err, stderr)
	}
	return as, bs, cmp, 0
}
