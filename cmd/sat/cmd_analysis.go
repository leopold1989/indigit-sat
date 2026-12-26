package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/application"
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

func cmdFactor(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("compare-factor", stderr)
	base := fs.String("base", "", "初态方案 JSON")
	basePreset := fs.String("base-preset", "", "内置初态预设 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am")
	other := fs.String("other", "", "提供那一项新数值的方案 JSON")
	otherPreset := fs.String("other-preset", "", "内置对照侧预设 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am")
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
