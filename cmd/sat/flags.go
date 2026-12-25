package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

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
		fmt.Fprintf(stderr, "估算未完成: %s\n", err)
		return core.Scheme{}, core.Scheme{}, application.Comparison{}, 1
	}
	return as, bs, cmp, 0
}
