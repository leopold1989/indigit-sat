package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/application"
)

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }

func (s *stringList) Set(value string) error {
	if value == "" {
		return fmt.Errorf("不能为空")
	}
	*s = append(*s, value)
	return nil
}

func cmdCoverage(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("coverage", stderr)
	var sources []application.SchemeSource
	var accesses stringList
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。第 n 个来源配第 n 个 --access", "内置预设 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am，可重复，可与 --scheme 混用")
	fs.Var(&accesses, "access", "成像访问 JSON，可重复。第 n 个配第 n 个方案来源")
	out := fs.String("out", "", "可选的覆盖文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "coverage", stdout, stderr); stop {
		return code
	}
	if !flagPassed(fs, "preset") {
		return runCoverageFromSchemePaths(multiSourcePaths(sources), accesses, *out, stdout, stderr)
	}
	if code := rejectMissingFlags(stderr, len(sources) < 2 || len(sources) != len(accesses)); code != 0 {
		return code
	}
	resolvedSources, code := resolvePathPresetPresets(sources, stderr)
	if code != 0 {
		return code
	}
	resolved := make([]application.CoverageSource, 0, len(resolvedSources))
	for i, src := range resolvedSources {
		access, err := loadAccessFile(accesses[i], stderr)
		if err != nil {
			return 1
		}
		resolved = append(resolved, application.CoverageSource{
			Path:   src.Path,
			Preset: src.Preset,
			Access: access,
		})
	}
	text, err := application.FormatCoverageFromSources(resolved)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, *out, stdout, stderr)
}

func runCoverageFromSchemePaths(schemes []string, accesses []string, out string, stdout, stderr io.Writer) int {
	if code := rejectMissingFlags(stderr, len(schemes) < 2 || len(schemes) != len(accesses)); code != 0 {
		return code
	}
	inputs := make([]application.CoverageInput, 0, len(schemes))
	for i := range schemes {
		scheme, hash, err := loadScheme(schemes[i], stderr)
		if err != nil {
			return 1
		}
		access, err := loadAccessFile(accesses[i], stderr)
		if err != nil {
			return 1
		}
		inputs = append(inputs, application.CoverageInput{
			Scheme:       scheme,
			SourceSHA256: hash,
			Access:       access,
		})
	}
	text, err := application.FormatCoverage(inputs)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, out, stdout, stderr)
}

func cmdISL(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("isl", stderr)
	var sources []application.SchemeSource
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。两份或三份设计轨道", "内置预设 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am，可重复，可与 --scheme 混用")
	out := fs.String("out", "", "可选的星间视线文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "isl", stdout, stderr); stop {
		return code
	}
	if !flagPassed(fs, "preset") {
		return runISLFromSchemePaths(multiSourcePaths(sources), *out, stdout, stderr)
	}
	return publishResolvedSchemeSources(sources, len(sources) < 2 || len(sources) > 3, application.FormatISLFromSources, *out, stdout, stderr)
}

func runISLFromSchemePaths(schemes []string, out string, stdout, stderr io.Writer) int {
	if code := rejectMissingFlags(stderr, len(schemes) < 2 || len(schemes) > 3); code != 0 {
		return code
	}
	inputs := make([]application.ISLInput, 0, len(schemes))
	for _, path := range schemes {
		scheme, hash, err := loadScheme(path, stderr)
		if err != nil {
			return 1
		}
		inputs = append(inputs, application.ISLInput{Scheme: scheme, SourceSHA256: hash})
	}
	text, err := application.FormatISL(inputs)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, out, stdout, stderr)
}

func cmdValidationRecord(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("validation-record", stderr)
	var sources []application.SchemeSource
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。至少一份已经写下的方案", "内置预设 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am，可重复，可与 --scheme 混用")
	out := fs.String("out", "", "可选的验证清单文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "validation-record", stdout, stderr); stop {
		return code
	}
	if !flagPassed(fs, "preset") {
		return runValidationRecordFromSchemePaths(multiSourcePaths(sources), *out, stdout, stderr)
	}
	return publishResolvedSchemeSources(sources, len(sources) == 0, application.FormatValidationRecordFromSources, *out, stdout, stderr)
}

func runValidationRecordFromSchemePaths(schemes []string, out string, stdout, stderr io.Writer) int {
	if code := rejectMissingFlags(stderr, len(schemes) == 0); code != 0 {
		return code
	}
	inputs := make([]application.ValidationInput, 0, len(schemes))
	for _, path := range schemes {
		scheme, hash, err := loadScheme(path, stderr)
		if err != nil {
			return 1
		}
		inputs = append(inputs, application.ValidationInput{Scheme: scheme, SourceSHA256: hash})
	}
	text, err := application.FormatValidationRecord(inputs)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, out, stdout, stderr)
}
