package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
	"github.com/leopold1989/indigit-sat/internal/adapters/atomicfile"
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

// namedOutputFormat 描述一个子命令允许的 --format 取值、规范化结果与错误提示。
type namedOutputFormat struct {
	aliases [][2]string
	allowed string
}

func normalizeFormatInput(format string) string {
	return strings.ToLower(strings.TrimSpace(format))
}

func requireNamedFormat(format string, spec namedOutputFormat, stderr io.Writer) (string, bool) {
	key := normalizeFormatInput(format)
	for _, alias := range spec.aliases {
		if key == alias[0] {
			return alias[1], true
		}
	}
	rejectFormat(stderr, spec.allowed)
	return "", false
}

var (
	compareReportFormat = namedOutputFormat{allowed: "md、markdown 或 json", aliases: [][2]string{{"", "markdown"}, {"md", "markdown"}, {"markdown", "markdown"}, {"json", "json"}}}
	doctorFormat        = namedOutputFormat{allowed: "md 或 json", aliases: [][2]string{{"", "md"}, {"md", "md"}, {"markdown", "md"}, {"json", "json"}}}
	schemeDiffFormat    = namedOutputFormat{allowed: "markdown 或 json", aliases: [][2]string{{"", "markdown"}, {"markdown", "markdown"}, {"json", "json"}}}
	textOrJSONFormat    = namedOutputFormat{allowed: "text 或 json", aliases: [][2]string{{"", "text"}, {"text", "text"}, {"json", "json"}}}
	listPresetsFormat   = namedOutputFormat{allowed: "text、markdown 或 json", aliases: [][2]string{{"", "text"}, {"text", "text"}, {"markdown", "markdown"}, {"json", "json"}}}
	listPacksFormat     = namedOutputFormat{allowed: "text、markdown、md 或 json", aliases: [][2]string{{"", "text"}, {"text", "text"}, {"markdown", "markdown"}, {"md", "markdown"}, {"json", "json"}}}
)

const builtinSchemePresetHelp = "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am"

func schemePresetFlags(fs *flag.FlagSet, schemeHelp string) (*string, *string) {
	return fs.String("scheme", "", schemeHelp), fs.String("preset", "", builtinSchemePresetHelp)
}

func formatOutFlags(fs *flag.FlagSet, defaultFormat, formatHelp, outHelp string) (*string, *string) {
	return fs.String("format", defaultFormat, formatHelp), fs.String("out", "", outHelp)
}

func comparePairFlags(fs *flag.FlagSet) (a, aPreset, b, bPreset *string) {
	a = fs.String("a", "", "方案 A 的 JSON")
	aPreset = fs.String("a-preset", "", "内置方案 A 预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	b = fs.String("b", "", "方案 B 的 JSON")
	bPreset = fs.String("b-preset", "", "内置方案 B 预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	return a, aPreset, b, bPreset
}

func rejectEmptyPassedFlag(fs *flag.FlagSet, name, value string, stderr io.Writer) int {
	if flagPassed(fs, name) && strings.TrimSpace(value) == "" {
		fmt.Fprintf(stderr, "拒绝输入: --%s 不能为空\n", name)
		return 2
	}
	return 0
}

func rejectReportFormat(format string, allowCSV bool, stderr io.Writer) bool {
	if format == application.ReportFormatMarkdown || format == application.ReportFormatJSON || (allowCSV && format == application.ReportFormatCSV) {
		return false
	}
	allowed := "markdown 或 json"
	if allowCSV {
		allowed = "markdown、json 或 csv"
	}
	rejectFormat(stderr, allowed)
	return true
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

func publishFormattedReport(
	format func() (string, error),
	fail func(error, io.Writer) int,
	outPath string,
	stdout, stderr io.Writer,
) int {
	text, err := format()
	if err != nil {
		return fail(err, stderr)
	}
	return publish(text, outPath, stdout, stderr)
}

func publish(text, outPath string, stdout, stderr io.Writer) int {
	if outPath != "" {
		if err := atomicfile.Write(outPath, []byte(text)); err != nil {
			fmt.Fprintf(stderr, "写出失败: %s\n", err)
			return 1
		}
	}
	fmt.Fprint(stdout, text)
	return 0
}

func publishMarkdownJSON(
	textFormat, outPath string,
	jsonText func() (string, error),
	markdownText func() string,
	stdout, stderr io.Writer,
) int {
	text := markdownText()
	if textFormat == "json" {
		var err error
		text, err = jsonText()
		if err != nil {
			return failEstimate(err, stderr)
		}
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
