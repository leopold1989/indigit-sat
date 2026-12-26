package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func cmdCases(args []string, stdout, stderr io.Writer) int {
	if wantsHelp(args) {
		usage(stdout)
		return 0
	}
	if len(args) != 0 {
		usage(stderr)
		return 2
	}
	fmt.Fprint(stdout, application.FormatCaseList())
	return 0
}

func cmdApplyCase(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("apply-case", stderr)
	id := fs.String("case", "", "hottest、coldest 或 unpowered")
	base := fs.String("base", "", "工况声明的初态方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am")
	out := fs.String("out", "", "可选的工况对照文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "apply-case", stdout, stderr); stop {
		return code
	}
	if code := rejectMissingFlags(stderr, *id == ""); code != 0 {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "base", "preset", *base, *preset, stderr)
	if code != 0 {
		return code
	}
	var cmp application.Comparison
	var err error
	if resolvedPreset != "" {
		cmp, err = application.ApplyCaseFromSource(application.SchemeSource{Preset: resolvedPreset}, *id)
	} else {
		scheme, hash, loadErr := loadScheme(resolvedPath, stderr)
		if loadErr != nil {
			return 1
		}
		cmp, err = application.CompareAnalysisCase(scheme, hash, *id)
	}
	if err != nil {
		var input *core.InputError
		if errors.As(err, &input) {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		} else {
			return failEstimate(err, stderr)
		}
		return 1
	}
	return publish(application.FormatCompare(cmp), *out, stdout, stderr)
}

func cmdRun(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("run", stderr)
	path, preset := schemePresetFlags(fs, "方案 JSON")
	out := fs.String("out", "", "可选的运行文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "run", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *path, *preset, stderr)
	if code != 0 {
		return code
	}
	var result application.Result
	var err error
	if resolvedPreset != "" {
		result, err = application.RunFromSource(application.SchemeSource{Preset: resolvedPreset})
	} else {
		s, hash, loadErr := loadScheme(resolvedPath, stderr)
		if loadErr != nil {
			return 1
		}
		result, err = application.Run(s, hash)
	}
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(application.FormatRun(result), *out, stdout, stderr)
}
