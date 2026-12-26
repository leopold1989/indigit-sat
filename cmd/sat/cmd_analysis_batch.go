package main

import (
	"fmt"
	"io"

	"github.com/leopold1989/indigit-sat/internal/application"
)

func cmdBatchCompare(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("batch-compare", stderr)
	var sources []application.BatchCompareSource
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。至少两份，最多 20 份", "内置预设 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am，可重复，可与 --scheme 混用")
	format, out := formatOutFlags(fs, application.ReportFormatMarkdown, "markdown、json 或 csv", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "batch-compare", stdout, stderr); stop {
		return code
	}
	if !flagPassed(fs, "preset") {
		return runBatchCompareFromSchemePaths(multiSourcePaths(sources), *format, *out, stdout, stderr)
	}
	if code := rejectBatchCompareCountAndFormat(len(sources), *format, stderr); code != 0 {
		return code
	}
	resolved, code := resolvePathPresetPresets(sources, stderr)
	if code != 0 {
		return code
	}
	report, err := application.BatchCompareSources(resolved)
	if err != nil {
		return failCompareReport(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatBatchCompareReport(report, *format)
	}, failRun, *out, stdout, stderr)
}

func runBatchCompareFromSchemePaths(schemes []string, format, out string, stdout, stderr io.Writer) int {
	if code := rejectBatchCompareCountAndFormat(len(schemes), format, stderr); code != 0 {
		return code
	}
	inputs := make([]application.BatchSchemeInput, 0, len(schemes))
	for _, path := range schemes {
		scheme, hash, err := loadScheme(path, stderr)
		if err != nil {
			return 1
		}
		inputs = append(inputs, application.BatchSchemeInput{
			Scheme:       scheme,
			SourceSHA256: hash,
			Label:        scheme.ID,
		})
	}
	report, err := application.RunBatchCompare(inputs)
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatBatchCompareReport(report, format)
	}, failRun, out, stdout, stderr)
}

func rejectBatchCompareCountAndFormat(count int, format string, stderr io.Writer) int {
	if code := rejectMissingFlags(stderr, count < 2); code != 0 {
		return code
	}
	if rejectReportFormat(format, true, stderr) {
		return 2
	}
	if count > application.MaxBatchCompareSchemes {
		fmt.Fprintf(stderr, "拒绝输入: scheme: 方案数 %d 超过上限 %d\n", count, application.MaxBatchCompareSchemes)
		return 2
	}
	return 0
}
