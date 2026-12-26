package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func cmdSweep(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("sweep", stderr)
	limits := sweepLimitFlags(fs)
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
	params.Limits = *limits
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
	limits := sweepLimitFlags(fs)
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
	params.Limits = *limits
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
