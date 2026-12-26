package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/gltf"
	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func cmdAccess(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("access", stderr)
	schemePath, preset := schemePresetFlags(fs, "方案 JSON")
	accessPath := fs.String("access", "", "成像访问的假定输入 JSON")
	out := fs.String("out", "", "可选的序列 JSON。失败时不写出")
	if code, stop := prepareCommand(fs, args, "access", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, usePreset, code := chooseSchemeOrPreset(fs, *schemePath, *preset, *accessPath == "", stderr)
	if code != 0 {
		return code
	}
	var scheme core.Scheme
	var hash string
	if !usePreset {
		var err error
		scheme, hash, err = loadScheme(resolvedPath, stderr)
		if err != nil {
			return 1
		}
	}
	access, err := loadAccessFile(*accessPath, stderr)
	if err != nil {
		return 1
	}
	var body []byte
	if usePreset {
		body, err = application.PublishImagingAccessFromSource(application.SchemeSource{Path: resolvedPath, Preset: resolvedPreset}, access)
	} else {
		body, err = application.PublishImagingAccess(scheme, hash, access)
	}
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(string(body), *out, stdout, stderr)
}

func cmdReferenceEclipse(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("reference-eclipse", stderr)
	schemePath, preset := schemePresetFlags(fs, "方案 JSON")
	referencePath := fs.String("reference", "", "已记录的地影参考 JSON")
	out := fs.String("out", "", "可选的参考对照文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "reference-eclipse", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, usePreset, code := chooseSchemeOrPreset(fs, *schemePath, *preset, *referencePath == "", stderr)
	if code != 0 {
		return code
	}
	var scheme core.Scheme
	var hash string
	if !usePreset {
		var err error
		scheme, hash, err = loadScheme(resolvedPath, stderr)
		if err != nil {
			return 1
		}
	}
	fixture, err := os.ReadFile(*referencePath)
	if err != nil {
		fmt.Fprintf(stderr, "读取失败: %s\n", err)
		return 1
	}
	var text string
	if usePreset {
		text, err = application.ReferenceEclipseFromSource(application.SchemeSource{Path: resolvedPath, Preset: resolvedPreset}, fixture)
	} else {
		text, err = application.FormatEclipseReference(scheme, hash, fixture)
	}
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, *out, stdout, stderr)
}

func cmdLaunchConstraint(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("launch-constraint", stderr)
	path, preset := schemePresetFlags(fs, "携带发射约束的方案 JSON")
	out := fs.String("out", "", "可选的约束文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "launch-constraint", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, usePreset, code := chooseSchemeOrPreset(fs, *path, *preset, false, stderr)
	if code != 0 {
		return code
	}
	var text string
	var err error
	if usePreset {
		text, err = application.LaunchConstraintFromSource(application.SchemeSource{Path: resolvedPath, Preset: resolvedPreset})
	} else {
		s, hash, loadErr := loadScheme(resolvedPath, stderr)
		if loadErr != nil {
			return 1
		}
		text, err = application.FormatLaunchConstraint(s, hash)
	}
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, *out, stdout, stderr)
}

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
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。第 n 个来源配第 n 个 --access", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am，可重复，可与 --scheme 混用")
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
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。两份或三份设计轨道", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am，可重复，可与 --scheme 混用")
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
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。至少一份已经写下的方案", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am，可重复，可与 --scheme 混用")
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

func cmdExport(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("export-gltf", stderr)
	path, preset := schemePresetFlags(fs, "方案 JSON")
	out := fs.String("out", "", "glTF 输出路径")
	if code, stop := prepareCommand(fs, args, "export-gltf", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *path, *preset, stderr)
	if code != 0 {
		return code
	}
	if code := rejectMissingFlags(stderr, *out == ""); code != 0 {
		return code
	}
	if resolvedPreset != "" {
		result, err := application.ExportGLTFFromSource(application.SchemeSource{Preset: resolvedPreset}, *out)
		if err != nil {
			return failExport(err, stderr)
		}
		printExportSummary(stdout, result.SchemeID, result.FrozenIdentity, result.SourceSHA256, *out, result.Bytes)
		return 0
	}
	s, hash, err := loadScheme(resolvedPath, stderr)
	if err != nil {
		return 1
	}
	identity, n, err := gltf.WriteFile(s, *out)
	if err != nil {
		return failExport(err, stderr)
	}
	printExportSummary(stdout, s.ID, identity, hash, *out, n)
	return 0
}

func printExportSummary(stdout io.Writer, schemeID, identity, hash, outPath string, n int) {
	fmt.Fprintf(stdout, "indigit-sat export-gltf\n")
	fmt.Fprintf(stdout, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(stdout, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(stdout, "geometry_authority: parametric_scheme\n")
	fmt.Fprintf(stdout, "model_id: %s\n", core.GltfModelID)
	fmt.Fprintf(stdout, "scheme_id: %s\n", schemeID)
	fmt.Fprintf(stdout, "frozen_identity: sha256:%s\n", identity)
	fmt.Fprintf(stdout, "source_sha256: sha256:%s\n", hash)
	fmt.Fprintf(stdout, "gltf: %s\n", outPath)
	fmt.Fprintf(stdout, "bytes: %d\n", n)
}

func failExport(err error, stderr io.Writer) int {
	var input *core.InputError
	if errors.As(err, &input) {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
	} else {
		fmt.Fprintf(stderr, "写出失败: %s\n", err)
	}
	return 1
}
