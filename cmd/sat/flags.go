package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

// flagHelpPrinted 表示已经把帮助写到 stdout，调用方应返回 0。
const flagHelpPrinted = -1

func commandFlagSet(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	// 子命令帮助统一走中文「用法:」，不把 flag 包的英文 Usage 写到 stderr。
	fs.Usage = func() {}
	return fs
}

func parseCommandFlags(fs *flag.FlagSet, args []string, stdout io.Writer) int {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(stdout)
			return flagHelpPrinted
		}
		return 2
	}
	return 0
}

func stopAfterFlagParse(code int) (int, bool) {
	if code == flagHelpPrinted {
		return 0, true
	}
	if code != 0 {
		return code, true
	}
	return 0, false
}

func wantsHelp(args []string) bool {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" || arg == "help" {
			return true
		}
	}
	return false
}

func rejectUnexpectedArgs(fs *flag.FlagSet, command string, stderr io.Writer) int {
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "拒绝输入: %s 不接受多余参数\n", command)
		return 2
	}
	return 0
}

func rejectMissingFlags(stderr io.Writer, missing bool) int {
	if missing {
		usage(stderr)
		return 2
	}
	return 0
}

func flagPassed(fs *flag.FlagSet, name string) bool {
	passed := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			passed = true
		}
	})
	return passed
}

func prepareCommand(fs *flag.FlagSet, args []string, command string, stdout, stderr io.Writer) (int, bool) {
	if code, stop := stopAfterFlagParse(parseCommandFlags(fs, args, stdout)); stop {
		return code, true
	}
	if code := rejectUnexpectedArgs(fs, command, stderr); code != 0 {
		return code, true
	}
	return 0, false
}

func failEstimate(err error, stderr io.Writer) int {
	fmt.Fprintf(stderr, "估算未完成: %s\n", err)
	return 1
}

func rejectFormat(stderr io.Writer, allowed string) int {
	fmt.Fprintf(stderr, "拒绝输入: --format 只能是 %s\n", allowed)
	return 2
}

func requireNamedFormat(format string, parse func(string) (string, bool), allowed string, stderr io.Writer) (string, bool) {
	textFormat, ok := parse(format)
	if !ok {
		rejectFormat(stderr, allowed)
		return "", false
	}
	return textFormat, true
}

func formatMarkdownOrJSON(kind string, jsonText func() (string, error), markdownText func() string, stderr io.Writer) (string, int) {
	if kind == "json" {
		text, err := jsonText()
		if err != nil {
			return "", failEstimate(err, stderr)
		}
		return text, 0
	}
	return markdownText(), 0
}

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

func resolveExclusivePathOrPreset(fs *flag.FlagSet, pathFlag, presetFlag, path, preset string, stderr io.Writer) (string, string, int) {
	pathSet := flagPassed(fs, pathFlag)
	presetSet := flagPassed(fs, presetFlag)
	if pathSet == presetSet {
		usage(stderr)
		return "", "", 2
	}
	if pathSet {
		if strings.TrimSpace(path) == "" {
			usage(stderr)
			return "", "", 2
		}
		return path, "", 0
	}
	if strings.TrimSpace(preset) == "" {
		usage(stderr)
		return "", "", 2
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
	command, baseHelp, headHelp, defaultFormat, formatHelp, allowed string,
	parseFormat func(string) (string, bool),
	stdout, stderr io.Writer,
) (base, head, textFormat, outPath string, code int, stop bool) {
	fs := commandFlagSet(command, stderr)
	baseFlag := fs.String("base", "", baseHelp)
	headFlag := fs.String("head", "", headHelp)
	format := fs.String("format", defaultFormat, formatHelp)
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, command, stdout, stderr); stop {
		return "", "", "", "", code, true
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*baseFlag) == "" || strings.TrimSpace(*headFlag) == ""); code != 0 {
		return "", "", "", "", code, true
	}
	textFormat, ok := requireNamedFormat(*format, parseFormat, allowed, stderr)
	if !ok {
		return "", "", "", "", 2, true
	}
	return *baseFlag, *headFlag, textFormat, *out, 0, false
}

func publishMarkdownJSON(
	textFormat, outPath string,
	jsonText func() (string, error),
	markdownText func() string,
	stdout, stderr io.Writer,
) int {
	text, code := formatMarkdownOrJSON(textFormat, jsonText, markdownText, stderr)
	if code != 0 {
		return code
	}
	return publish(text, outPath, stdout, stderr)
}

func failLoad(err error, stderr io.Writer) {
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		fmt.Fprintf(stderr, "读取失败: %s\n", err)
		return
	}
	fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
}

func loadAccessFile(path string, stderr io.Writer) (accessjson.File, error) {
	access, err := accessjson.Load(path)
	if err != nil {
		failLoad(err, stderr)
		return accessjson.File{}, err
	}
	return access, nil
}

func loadSchemePair(aPath, bPath string, stderr io.Writer) (core.Scheme, string, core.Scheme, string, int) {
	as, aHash, err := loadScheme(aPath, stderr)
	if err != nil {
		return core.Scheme{}, "", core.Scheme{}, "", 1
	}
	bs, bHash, err := loadScheme(bPath, stderr)
	if err != nil {
		return core.Scheme{}, "", core.Scheme{}, "", 1
	}
	return as, aHash, bs, bHash, 0
}

// pathPresetSource 约束 Path/Preset 二选一的 CLI 多来源列表元素类型。
type pathPresetSource interface {
	application.SchemeSource | application.BatchCompareSource
}

func multiSourcePath[S pathPresetSource](src S) string {
	switch s := any(src).(type) {
	case application.SchemeSource:
		return s.Path
	case application.BatchCompareSource:
		return s.Path
	default:
		panic("pathPresetSource")
	}
}

func multiSourcePreset[S pathPresetSource](src S) string {
	switch s := any(src).(type) {
	case application.SchemeSource:
		return s.Preset
	case application.BatchCompareSource:
		return s.Preset
	default:
		panic("pathPresetSource")
	}
}

func multiSourcePaths[S pathPresetSource](sources []S) []string {
	out := make([]string, 0, len(sources))
	for _, src := range sources {
		out = append(out, multiSourcePath(src))
	}
	return out
}

func multiSourceFlagString[S pathPresetSource](sources []S) string {
	parts := make([]string, 0, len(sources))
	for _, src := range sources {
		if preset := multiSourcePreset(src); preset != "" {
			parts = append(parts, preset)
			continue
		}
		parts = append(parts, multiSourcePath(src))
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

func resolvePathPresetPresets[S pathPresetSource](sources []S, stderr io.Writer) ([]S, int) {
	resolved := make([]S, 0, len(sources))
	for _, src := range sources {
		if preset := multiSourcePreset(src); preset != "" {
			id, err := application.ResolveShowSchemePreset(preset)
			if err != nil {
				fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
				return nil, 2
			}
			switch s := any(src).(type) {
			case application.SchemeSource:
				s.Preset = id
				resolved = append(resolved, any(s).(S))
			case application.BatchCompareSource:
				s.Preset = id
				resolved = append(resolved, any(s).(S))
			default:
				panic("pathPresetSource")
			}
			continue
		}
		resolved = append(resolved, src)
	}
	return resolved, 0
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
