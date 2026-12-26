package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/application"
)

func cmdDiffScheme(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("diff-scheme", stderr)
	base := fs.String("base", "", "基线方案 JSON")
	basePreset := fs.String("base-preset", "", "内置基线预设 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am")
	head := fs.String("head", "", "对照方案 JSON")
	headPreset := fs.String("head-preset", "", "内置对照预设 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am")
	format, out := formatOutFlags(fs, application.ReportFormatMarkdown, "markdown 或 json", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "diff-scheme", stdout, stderr); stop {
		return code
	}
	baseSource, code := resolveDiffSchemeCLISide(fs, "base", "base-preset", *base, *basePreset, stderr)
	if code != 0 {
		return code
	}
	headSource, code := resolveDiffSchemeCLISide(fs, "head", "head-preset", *head, *headPreset, stderr)
	if code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, schemeDiffFormat, stderr)
	if !ok {
		return 2
	}
	report, err := application.DiffSchemeSources(baseSource, headSource)
	if err != nil {
		return failRun(err, stderr)
	}
	return publishMarkdownJSON(textFormat, *out, func() (string, error) {
		return application.FormatSchemeDiffReport(report, application.ReportFormatJSON)
	}, func() string {
		return application.FormatSchemeDiffReportMarkdown(report)
	}, stdout, stderr)
}

func cmdShowScheme(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("show-scheme", stderr)
	schemePath, preset := schemePresetFlags(fs, "方案 JSON")
	format, out := formatOutFlags(fs, application.ReportFormatMarkdown, "markdown 或 json", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "show-scheme", stdout, stderr); stop {
		return code
	}
	if code := rejectExclusivePathOrPresetPresence(fs, "scheme", "preset", *schemePath, *preset, stderr); code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, schemeDiffFormat, stderr)
	if !ok {
		return 2
	}
	var report application.SchemeSummaryReport
	var err error
	if flagPassed(fs, "preset") {
		if _, resolveErr := application.ResolveShowSchemePreset(*preset); resolveErr != nil {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", resolveErr)
			return 2
		}
		report, err = application.BuildSchemeSummaryFromPreset(*preset)
	} else {
		report, err = application.BuildSchemeSummaryFromFile(*schemePath)
	}
	if err != nil {
		return failRun(err, stderr)
	}
	return publishMarkdownJSON(textFormat, *out, func() (string, error) {
		return application.FormatSchemeSummaryReport(report, application.ReportFormatJSON)
	}, func() string {
		return application.FormatSchemeSummaryReportMarkdown(report)
	}, stdout, stderr)
}

func cmdListPresets(args []string, stdout, stderr io.Writer) int {
	textFormat, out, code, stop := parseFormatOutCommand(
		args, "list-presets", application.ReportFormatText, "text、markdown 或 json", "可选的报告文件。失败时不写出",
		listPresetsFormat, stdout, stderr,
	)
	if stop {
		return code
	}
	report, err := application.BuildPresetCatalog()
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatPresetCatalogReport(report, textFormat)
	}, failRun, out, stdout, stderr)
}

func cmdInitScheme(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("init-scheme", stderr)
	out := fs.String("out", "", "新方案 JSON 输出路径")
	from := fs.String("from", "scheme-a", "scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am")
	id := fs.String("id", "", "可选的新方案 ID")
	name := fs.String("name", "", "可选的新方案名称")
	force := fs.Bool("force", false, "目标已存在时允许覆盖")
	if code, stop := prepareCommand(fs, args, "init-scheme", stdout, stderr); stop {
		return code
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*out) == ""); code != 0 {
		return code
	}
	if _, err := application.ResolveInitSchemeFrom(*from); err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 2
	}
	result, err := application.InitScheme(*out, *force, application.InitSchemeRequest{
		From: *from,
		ID:   *id,
		Name: *name,
	})
	if err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 1
	}
	fmt.Fprint(stdout, application.FormatInitSchemeSummary(result))
	return 0
}

func cmdValidate(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("validate", stderr)
	schemePath, preset := schemePresetFlags(fs, "方案 JSON")
	format, out := formatOutFlags(fs, "text", "text 或 json", "可选的报告文件")
	if code, stop := prepareCommand(fs, args, "validate", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *schemePath, *preset, stderr)
	if code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, textOrJSONFormat, stderr)
	if !ok {
		return 2
	}
	if textFormat == "json" {
		var diag application.SchemeValidationDiagnostic
		if resolvedPreset != "" {
			presetDiag, err := application.DiagnoseSchemePreset(resolvedPreset)
			if err != nil {
				fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
				return 2
			}
			diag = presetDiag
		} else {
			diag = application.DiagnoseSchemeFile(resolvedPath)
		}
		body, formatErr := application.FormatSchemeValidationDiagnosticJSON(diag)
		if formatErr != nil {
			return failEstimate(formatErr, stderr)
		}
		if code := publish(string(body), *out, stdout, stderr); code != 0 {
			return code
		}
		if diag.Valid {
			return 0
		}
		if diag.ReadFailed {
			return 2
		}
		return 1
	}
	var report *application.SchemeValidationReport
	var err error
	if resolvedPreset != "" {
		report, err = application.ValidateSchemePreset(resolvedPreset)
		if err != nil {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
			return 2
		}
	} else {
		report, err = application.ValidateSchemeFile(resolvedPath)
		if err != nil {
			fmt.Fprintf(stderr, "读取失败: %s\n", err)
			return 2
		}
	}
	if code := publish(application.FormatSchemeValidationText(report), *out, stdout, stderr); code != 0 {
		return code
	}
	if !report.OK {
		return 1
	}
	return 0
}
