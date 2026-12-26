package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func cmdCompare(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("compare", stderr)
	a, aPreset, b, bPreset := comparePairFlags(fs)
	out := fs.String("out", "", "可选的对照文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "compare", stdout, stderr); stop {
		return code
	}
	aPath, aPresetID, code := resolveExclusivePathOrPreset(fs, "a", "a-preset", *a, *aPreset, stderr)
	if code != 0 {
		return code
	}
	bPath, bPresetID, code := resolveExclusivePathOrPreset(fs, "b", "b-preset", *b, *bPreset, stderr)
	if code != 0 {
		return code
	}
	var cmp application.Comparison
	if aPresetID == "" && bPresetID == "" {
		_, _, published, loadCode := runPublishedCompare(aPath, bPath, stderr)
		if loadCode != 0 {
			return loadCode
		}
		cmp = published
	} else {
		var err error
		cmp, err = application.CompareFromSources(
			application.SchemeSource{Path: aPath, Preset: aPresetID},
			application.SchemeSource{Path: bPath, Preset: bPresetID},
		)
		if err != nil {
			return failCompareReport(err, stderr)
		}
	}
	return publish(application.FormatCompare(cmp), *out, stdout, stderr)
}

func cmdCompareReport(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("compare-report", stderr)
	a, aPreset, b, bPreset := comparePairFlags(fs)
	format, out := formatOutFlags(fs, application.ReportFormatMD, "md、markdown 或 json", "可选的报告文件。失败时不写出")
	var sweeps stringList
	fs.Var(&sweeps, "sweep", "sat sweep --format json 写出的扫频报告，可重复")
	if code, stop := prepareCommand(fs, args, "compare-report", stdout, stderr); stop {
		return code
	}
	aSource, code := resolveCompareReportCLISide(fs, "a", "a-preset", *a, *aPreset, stderr)
	if code != 0 {
		return code
	}
	bSource, code := resolveCompareReportCLISide(fs, "b", "b-preset", *b, *bPreset, stderr)
	if code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, compareReportFormat, stderr)
	if !ok {
		return 2
	}
	var report application.CompareReport
	var err error
	if aSource.Preset == "" && bSource.Preset == "" {
		as, bs, cmp, loadCode := runPublishedCompare(aSource.Path, bSource.Path, stderr)
		if loadCode != 0 {
			return loadCode
		}
		report, err = application.BuildCompareReport(as, bs, cmp)
		if err != nil {
			return failEstimate(err, stderr)
		}
	} else {
		report, err = application.CompareReportSources(aSource, bSource)
		if err != nil {
			return failCompareReport(err, stderr)
		}
	}
	if len(sweeps) > 0 {
		loaded, code := loadSweepReports(sweeps, stderr)
		if code != 0 {
			return code
		}
		report, err = application.AttachCompareReportSweeps(report, loaded)
		if err != nil {
			return failRun(err, stderr)
		}
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatCompareReport(report, textFormat)
	}, failRun, *out, stdout, stderr)
}

func cmdSweep(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("sweep", stderr)
	schemePath, preset := schemePresetFlags(fs, "方案 JSON")
	param := fs.String("param", "", "altitude_m、ltan_hours、battery_capacity_j、array_cell_efficiency、sunlit_load_w 或 eclipse_load_w")
	fromRaw := fs.String("from", "", "扫频起点")
	toRaw := fs.String("to", "", "扫频终点")
	stepRaw := fs.String("step", "", "扫频步长，必须大于 0")
	format, out := formatOutFlags(fs, application.ReportFormatMarkdown, "markdown、json 或 csv", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "sweep", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *schemePath, *preset, stderr)
	if code != 0 {
		return code
	}
	if code := rejectMissingFlags(stderr, *param == "" || *fromRaw == "" || *toRaw == "" || *stepRaw == ""); code != 0 {
		return code
	}
	if rejectReportFormat(*format, true, stderr) {
		return 2
	}
	from, code := parseSweepFloatCode("from", *fromRaw, 1, stderr)
	if code != 0 {
		return code
	}
	to, code := parseSweepFloatCode("to", *toRaw, 1, stderr)
	if code != 0 {
		return code
	}
	step, code := parseSweepFloatCode("step", *stepRaw, 1, stderr)
	if code != 0 {
		return code
	}
	params := application.SweepParams{
		Param: *param,
		From:  from,
		To:    to,
		Step:  step,
	}
	var report application.SweepReport
	var err error
	if resolvedPreset != "" {
		report, err = application.RunSweepFromSource(application.SweepSchemeSource{Preset: resolvedPreset}, params)
	} else {
		scheme, hash, loadErr := loadScheme(resolvedPath, stderr)
		if loadErr != nil {
			return 1
		}
		params.Scheme = scheme
		params.SourceSHA256 = hash
		report, err = application.RunSweep(params)
	}
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatSweepReport(report, *format)
	}, failRun, *out, stdout, stderr)
}

func cmdSweepGrid(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("sweep-grid", stderr)
	schemePath, preset := schemePresetFlags(fs, "方案 JSON")
	xParam := fs.String("x-param", "", "X 轴参数")
	xMinRaw := fs.String("x-min", "", "X 轴最小值")
	xMaxRaw := fs.String("x-max", "", "X 轴最大值")
	xStepsRaw := fs.String("x-steps", "", "X 轴步数，2 到 11")
	yParam := fs.String("y-param", "", "Y 轴参数")
	yMinRaw := fs.String("y-min", "", "Y 轴最小值")
	yMaxRaw := fs.String("y-max", "", "Y 轴最大值")
	yStepsRaw := fs.String("y-steps", "", "Y 轴步数，2 到 11")
	format, out := formatOutFlags(fs, application.ReportFormatMarkdown, "markdown、json 或 csv", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "sweep-grid", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *schemePath, *preset, stderr)
	if code != 0 {
		return code
	}
	if code := rejectMissingFlags(stderr, *xParam == "" || *xMinRaw == "" || *xMaxRaw == "" || *xStepsRaw == "" || *yParam == "" || *yMinRaw == "" || *yMaxRaw == "" || *yStepsRaw == ""); code != 0 {
		return code
	}
	if rejectReportFormat(*format, true, stderr) {
		return 2
	}
	params, code := parseSweepGridAxes(*xParam, *xMinRaw, *xMaxRaw, *xStepsRaw, *yParam, *yMinRaw, *yMaxRaw, *yStepsRaw, stderr)
	if code != 0 {
		return code
	}
	var report application.SweepGridReport
	var err error
	if resolvedPreset != "" {
		report, err = application.RunSweepGridFromSource(application.SweepSchemeSource{Preset: resolvedPreset}, params)
	} else {
		scheme, hash, loadErr := loadScheme(resolvedPath, stderr)
		if loadErr != nil {
			return 1
		}
		params.Scheme = scheme
		params.SourceSHA256 = hash
		report, err = application.RunSweepGrid(params)
	}
	if err != nil {
		return failSweepGrid(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatSweepGridReport(report, *format)
	}, failSweepGrid, *out, stdout, stderr)
}

func cmdBatchCompare(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("batch-compare", stderr)
	var sources []application.BatchCompareSource
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。至少两份，最多 20 份", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am，可重复，可与 --scheme 混用")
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

func parseSweepFloat(name, raw string) (float64, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: 必须是有限数", name)
	}
	return value, nil
}

func parseSweepGridInt(name, raw string) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: 必须是整数", name)
	}
	return value, nil
}

func parseSweepFloatCode(name, raw string, failCode int, stderr io.Writer) (float64, int) {
	value, err := parseSweepFloat(name, raw)
	if err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 0, failCode
	}
	return value, 0
}

func parseSweepGridSteps(name, raw string, stderr io.Writer) (int, int) {
	value, err := parseSweepGridInt(name, raw)
	if err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 0, 2
	}
	return value, 0
}

func parseSweepGridAxes(xParam, xMinRaw, xMaxRaw, xStepsRaw, yParam, yMinRaw, yMaxRaw, yStepsRaw string, stderr io.Writer) (application.SweepGridParams, int) {
	p := application.SweepGridParams{XParam: xParam, YParam: yParam}
	var code int
	if p.XMin, code = parseSweepFloatCode("x-min", xMinRaw, 2, stderr); code != 0 {
		return application.SweepGridParams{}, code
	}
	if p.XMax, code = parseSweepFloatCode("x-max", xMaxRaw, 2, stderr); code != 0 {
		return application.SweepGridParams{}, code
	}
	if p.XSteps, code = parseSweepGridSteps("x-steps", xStepsRaw, stderr); code != 0 {
		return application.SweepGridParams{}, code
	}
	if p.YMin, code = parseSweepFloatCode("y-min", yMinRaw, 2, stderr); code != 0 {
		return application.SweepGridParams{}, code
	}
	if p.YMax, code = parseSweepFloatCode("y-max", yMaxRaw, 2, stderr); code != 0 {
		return application.SweepGridParams{}, code
	}
	if p.YSteps, code = parseSweepGridSteps("y-steps", yStepsRaw, stderr); code != 0 {
		return application.SweepGridParams{}, code
	}
	return p, 0
}

func failSweepGrid(err error, stderr io.Writer) int {
	var input *core.InputError
	if errors.As(err, &input) {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 2
	}
	fmt.Fprintf(stderr, "估算未完成: %s\n", err)
	return 1
}

func cmdFactor(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("compare-factor", stderr)
	base := fs.String("base", "", "初态方案 JSON")
	basePreset := fs.String("base-preset", "", "内置初态预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	other := fs.String("other", "", "提供那一项新数值的方案 JSON")
	otherPreset := fs.String("other-preset", "", "内置对照侧预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	factor := fs.String("factor", "", "altitude、ltan、attitude、array_pointing、battery_capacity、battery_usable_fraction、battery_charge_discharge_efficiency、radiator_area、radiator_emissivity、radiator_solar_absorptance、array_area、array_cell_efficiency、array_efficiency_temperature_coeff、array_packing_factor、iam、eol、line_loss、design_margin、body_radiator_conductance、array_body_conductance、array_solar_absorptance、array_substrate_solar_absorptance、array_ir_emissivity、body_solar_absorptance、body_ir_emissivity、eclipse_load、sunlit_load、solar_declination、albedo 或 earth_ir")
	out := fs.String("out", "", "可选的对照文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "compare-factor", stdout, stderr); stop {
		return code
	}
	basePath, basePresetID, code := resolveExclusivePathOrPreset(fs, "base", "base-preset", *base, *basePreset, stderr)
	if code != 0 {
		return code
	}
	otherPath, otherPresetID, code := resolveExclusivePathOrPreset(fs, "other", "other-preset", *other, *otherPreset, stderr)
	if code != 0 {
		return code
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*factor) == ""); code != 0 {
		return code
	}
	var cmp application.Comparison
	if basePresetID == "" && otherPresetID == "" {
		baseScheme, baseHash, otherScheme, _, loadCode := loadSchemePair(basePath, otherPath, stderr)
		if loadCode != 0 {
			return loadCode
		}
		derived, err := application.DeriveSingleFactor(baseScheme, otherScheme, *factor)
		if err != nil {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
			return 1
		}
		derivedHash, err := application.CanonicalSource(derived)
		if err != nil {
			return failEstimate(err, stderr)
		}
		baseResult, err := application.Run(baseScheme, baseHash)
		if err != nil {
			return failRun(err, stderr)
		}
		derivedResult, err := application.Run(derived, derivedHash)
		if err != nil {
			return failRun(err, stderr)
		}
		cmp, err = application.CompareDerived(baseScheme, otherScheme, derived, baseResult, derivedResult, *factor)
		if err != nil {
			return failEstimate(err, stderr)
		}
	} else {
		var err error
		cmp, err = application.CompareFactorFromSources(
			application.SchemeSource{Path: basePath, Preset: basePresetID},
			application.SchemeSource{Path: otherPath, Preset: otherPresetID},
			*factor,
		)
		if err != nil {
			return failCompareReport(err, stderr)
		}
	}
	return publish(application.FormatCompare(cmp), *out, stdout, stderr)
}

func loadSweepReports(paths []string, stderr io.Writer) ([]application.SweepReport, int) {
	loaded := make([]application.SweepReport, 0, len(paths))
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			failLoad(err, stderr)
			return nil, 1
		}
		sweep, err := application.ParseSweepReportJSON(raw)
		if err != nil {
			return nil, failRun(err, stderr)
		}
		loaded = append(loaded, sweep)
	}
	return loaded, 0
}
