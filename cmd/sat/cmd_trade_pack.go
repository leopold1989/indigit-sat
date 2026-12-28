package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/application"
)

func cmdDoctor(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("doctor", stderr)
	root := fs.String("root", ".", "仓库根目录")
	allPresets := fs.Bool("all-presets", false, "核对全部内置预设的本地输入与源文件 SHA-256")
	dist := fs.String("dist", "", "可选的离线静态演示包目录")
	pack := fs.String("pack", "", "可选的离线权衡资料包目录")
	format, out := formatOutFlags(fs, "md", "md 或 json", "可选的报告文件")
	if code, stop := prepareCommand(fs, args, "doctor", stdout, stderr); stop {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, doctorFormat, stderr)
	if !ok {
		return 2
	}
	if strings.TrimSpace(*root) == "" {
		fmt.Fprintf(stderr, "拒绝输入: --root 不能为空\n")
		return 2
	}
	if code := rejectEmptyPassedFlag(fs, "dist", *dist, stderr); code != 0 {
		return code
	}
	if code := rejectEmptyPassedFlag(fs, "pack", *pack, stderr); code != 0 {
		return code
	}
	report := application.RunDoctorWithOptions(*root, application.DoctorOptions{
		AllPresets: *allPresets, DistDir: strings.TrimSpace(*dist), PackDir: strings.TrimSpace(*pack),
	})
	if code := publishMarkdownJSON(textFormat, *out, func() (string, error) {
		return application.FormatDoctorReportJSON(report)
	}, func() string {
		return application.FormatDoctorReportMarkdown(report)
	}, stdout, stderr); code != 0 {
		return code
	}
	if !report.OK {
		return 1
	}
	return 0
}

func cmdTradePack(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("trade-pack", stderr)
	spec := fs.String("spec", "", "声明式权衡资料包清单 JSON")
	preset := fs.String("preset", "", "内置资料包预设 default-sso、6u-sso 或 3u-sso")
	outDir := fs.String("out-dir", "", "资料包输出目录")
	root := fs.String("root", "", "可选的方案相对路径基准目录")
	if code, stop := prepareCommand(fs, args, "trade-pack", stdout, stderr); stop {
		return code
	}
	specSet := flagPassed(fs, "spec")
	presetSet := flagPassed(fs, "preset")
	if specSet == presetSet {
		fmt.Fprintf(stderr, "拒绝输入: --spec 与 --preset 必须二选一\n")
		usage(stderr)
		return 2
	}
	if strings.TrimSpace(*outDir) == "" {
		usage(stderr)
		return 2
	}
	var pack application.TradePack
	var err error
	if presetSet {
		if flagPassed(fs, "root") {
			fmt.Fprintf(stderr, "拒绝输入: --preset 不能与 --root 同时使用\n")
			return 2
		}
		id, resolveErr := application.ResolveTradePackPreset(*preset)
		if resolveErr != nil {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", resolveErr)
			return 2
		}
		pack, err = application.BuildTradePackFromPreset(id, *outDir)
	} else {
		if strings.TrimSpace(*spec) == "" {
			usage(stderr)
			return 2
		}
		pack, err = application.RunTradePack(*spec, *root, *outDir)
	}
	if err != nil {
		if application.IsTradePackPresetRefError(err) {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
			return 2
		}
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			fmt.Fprintf(stderr, "读取失败: %s\n", err)
			return 1
		}
		return failRun(err, stderr)
	}
	fmt.Fprintf(stdout, "权衡资料包已写出\n")
	fmt.Fprintf(stdout, "产物数: %d\n", len(pack.Files))
	fmt.Fprintf(stdout, "输出目录: %s\n", *outDir)
	return 0
}

func cmdDiffPack(args []string, stdout, stderr io.Writer) int {
	base, head, textFormat, out, code, stop := parseBaseHeadReportFlags(
		args, "diff-pack", "基线资料包目录", "对照资料包目录", "md", "md 或 json",
		doctorFormat, stdout, stderr,
	)
	if stop {
		return code
	}
	diff, err := application.DiffTradePacks(base, head)
	if err != nil {
		return failRun(err, stderr)
	}
	return publishMarkdownJSON(textFormat, out, func() (string, error) {
		body, formatErr := application.FormatTradePackDiffJSON(diff)
		return string(body), formatErr
	}, func() string {
		return application.FormatTradePackDiffMarkdown(diff)
	}, stdout, stderr)
}

func cmdVerifyPack(args []string, stdout, stderr io.Writer) int {
	dir, textFormat, out, code, stop := parseDirFormatCommand(
		args, "verify-pack", "text", "text 或 json", "可选的报告文件",
		textOrJSONFormat, stdout, stderr,
	)
	if stop {
		return code
	}
	if err := application.RequireTradePackVerifyOutOutside(dir, out); err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 2
	}
	report, err := application.VerifyTradePack(dir)
	if err != nil {
		return failRun(err, stderr)
	}
	if code := publishMarkdownJSON(textFormat, out, func() (string, error) {
		body, formatErr := application.FormatTradePackVerifyJSON(report)
		return string(body), formatErr
	}, func() string {
		return application.FormatTradePackVerifyText(report)
	}, stdout, stderr); code != 0 {
		return code
	}
	if !report.OK {
		return 1
	}
	return 0
}

func cmdShowPack(args []string, stdout, stderr io.Writer) int {
	dir, textFormat, out, code, stop := parseDirFormatCommand(
		args, "show-pack", application.ReportFormatText, "text、markdown 或 json", "可选的报告文件。失败时不写出",
		listPresetsFormat, stdout, stderr,
	)
	if stop {
		return code
	}
	summary, err := application.BuildTradePackSummary(dir)
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatTradePackSummaryReport(summary, textFormat)
	}, failRun, out, stdout, stderr)
}

func cmdListPacks(args []string, stdout, stderr io.Writer) int {
	textFormat, out, code, stop := parseFormatOutCommand(
		args, "list-packs", application.ReportFormatText, "text、markdown、md 或 json", "可选的报告文件。失败时不写出",
		listPacksFormat, stdout, stderr,
	)
	if stop {
		return code
	}
	if strings.TrimSpace(out) != "" {
		if info, err := os.Stat(out); err == nil && info.IsDir() {
			fmt.Fprintf(stderr, "拒绝输入: 目标路径是目录，拒绝写入\n")
			return 2
		}
	}
	report, err := application.ListPackPresets()
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatPackPresets(report, textFormat)
	}, failRun, out, stdout, stderr)
}

func cmdInitPack(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("init-pack", stderr)
	out := fs.String("out", "", "新资料包规范 JSON 输出路径")
	from := fs.String("from", "default-sso", "default-sso、6u-sso 或 3u-sso")
	force := fs.Bool("force", false, "目标已存在时允许覆盖")
	if code, stop := prepareCommand(fs, args, "init-pack", stdout, stderr); stop {
		return code
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*out) == ""); code != 0 {
		return code
	}
	if _, err := application.ResolveInitTradePackFrom(*from); err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 2
	}
	if info, err := os.Stat(*out); err == nil && info.IsDir() {
		fmt.Fprintf(stderr, "拒绝输入: 目标路径是目录，拒绝写入\n")
		return 2
	}
	result, err := application.InitTradePack(*out, *force, application.InitTradePackRequest{From: *from})
	if err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 1
	}
	fmt.Fprint(stdout, application.FormatInitTradePackSummary(result))
	return 0
}
