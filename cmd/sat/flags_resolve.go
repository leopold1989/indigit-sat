package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/application"
)

func resolveDiffSchemeCLISide(fs *flag.FlagSet, pathFlag, presetFlag, path, preset string, stderr io.Writer) (application.SchemeDiffSource, int) {
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, pathFlag, presetFlag, path, preset, stderr)
	if code != 0 {
		return application.SchemeDiffSource{}, code
	}
	return application.SchemeDiffSource{Path: resolvedPath, Preset: resolvedPreset}, 0
}

func resolveCompareReportCLISide(fs *flag.FlagSet, pathFlag, presetFlag, path, preset string, stderr io.Writer) (application.CompareReportSource, int) {
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, pathFlag, presetFlag, path, preset, stderr)
	if code != 0 {
		return application.CompareReportSource{}, code
	}
	return application.CompareReportSource{Path: resolvedPath, Preset: resolvedPreset}, 0
}

// chooseSchemeOrPreset 保留历史分流：未传 --preset 时，空 --scheme 走缺参用法；
// 传入 --preset 时先做路径/预设互斥检查。extraMissing 为真时同样打印用法并返回 2。
func chooseSchemeOrPreset(fs *flag.FlagSet, schemePath, preset string, extraMissing bool, stderr io.Writer) (path, presetID string, usePreset bool, code int) {
	if flagPassed(fs, "preset") {
		path, presetID, code = resolveExclusivePathOrPreset(fs, "scheme", "preset", schemePath, preset, stderr)
		if code != 0 {
			return "", "", true, code
		}
		if extraMissing {
			return "", "", true, rejectMissingFlags(stderr, true)
		}
		return path, presetID, true, 0
	}
	if schemePath == "" || extraMissing {
		return "", "", false, rejectMissingFlags(stderr, true)
	}
	return schemePath, "", false, 0
}

func rejectExclusivePathOrPresetPresence(fs *flag.FlagSet, pathFlag, presetFlag, path, preset string, stderr io.Writer) int {
	pathSet := flagPassed(fs, pathFlag)
	presetSet := flagPassed(fs, presetFlag)
	if pathSet == presetSet || (pathSet && strings.TrimSpace(path) == "") || (presetSet && strings.TrimSpace(preset) == "") {
		usage(stderr)
		return 2
	}
	return 0
}

func resolveExclusivePathOrPreset(fs *flag.FlagSet, pathFlag, presetFlag, path, preset string, stderr io.Writer) (string, string, int) {
	if code := rejectExclusivePathOrPresetPresence(fs, pathFlag, presetFlag, path, preset, stderr); code != 0 {
		return "", "", code
	}
	if flagPassed(fs, pathFlag) {
		return path, "", 0
	}
	id, err := application.ResolveShowSchemePreset(preset)
	if err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return "", "", 2
	}
	return "", id, 0
}

func parseBaseHeadReportFlags(
	args []string,
	command, baseHelp, headHelp, defaultFormat, formatHelp string,
	spec namedOutputFormat,
	stdout, stderr io.Writer,
) (base, head, textFormat, outPath string, code int, stop bool) {
	fs := commandFlagSet(command, stderr)
	baseFlag := fs.String("base", "", baseHelp)
	headFlag := fs.String("head", "", headHelp)
	format, out := formatOutFlags(fs, defaultFormat, formatHelp, "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, command, stdout, stderr); stop {
		return "", "", "", "", code, true
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*baseFlag) == "" || strings.TrimSpace(*headFlag) == ""); code != 0 {
		return "", "", "", "", code, true
	}
	textFormat, ok := requireNamedFormat(*format, spec, stderr)
	if !ok {
		return "", "", "", "", 2, true
	}
	return *baseFlag, *headFlag, textFormat, *out, 0, false
}

func parseFormatOutCommand(
	args []string,
	command, defaultFormat, formatHelp, outHelp string,
	spec namedOutputFormat,
	stdout, stderr io.Writer,
) (textFormat, outPath string, code int, stop bool) {
	fs := commandFlagSet(command, stderr)
	format, out := formatOutFlags(fs, defaultFormat, formatHelp, outHelp)
	if code, stop := prepareCommand(fs, args, command, stdout, stderr); stop {
		return "", "", code, true
	}
	textFormat, ok := requireNamedFormat(*format, spec, stderr)
	if !ok {
		return "", "", 2, true
	}
	return textFormat, *out, 0, false
}

func parseDirFormatCommand(
	args []string,
	command, defaultFormat, formatHelp, outHelp string,
	spec namedOutputFormat,
	stdout, stderr io.Writer,
) (dir, textFormat, outPath string, code int, stop bool) {
	fs := commandFlagSet(command, stderr)
	dirFlag := fs.String("dir", "", "资料包目录")
	format, out := formatOutFlags(fs, defaultFormat, formatHelp, outHelp)
	if code, stop := prepareCommand(fs, args, command, stdout, stderr); stop {
		return "", "", "", code, true
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*dirFlag) == ""); code != 0 {
		return "", "", "", code, true
	}
	textFormat, ok := requireNamedFormat(*format, spec, stderr)
	if !ok {
		return "", "", "", 2, true
	}
	return *dirFlag, textFormat, *out, 0, false
}
