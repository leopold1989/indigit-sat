// Command sat 运行两个冻结方案的差值，或导出 glTF。
//
// 打印出来的光照、地影、功率裕度和温度包络是 simulated，科学状态是 unverified。
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/leopold1989/indigit-sat/internal/adapters/gltf"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func main() {
	os.Exit(Execute(os.Args[1:], os.Stdout, os.Stderr))
}

// Execute 是命令入口。失败时不往 stdout 写结果。
func Execute(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "compare":
		return cmdCompare(args[1:], stdout, stderr)
	case "run":
		return cmdRun(args[1:], stdout, stderr)
	case "export-gltf":
		return cmdExport(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "未知命令: %s\n", args[0])
		usage(stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprintf(w, `用法:
  sat compare --a 方案A.json --b 方案B.json
  sat run --scheme 方案.json
  sat export-gltf --scheme 方案.json --out 方案.gltf

差值是未验证估算。计算量标记为 simulated。节点地方时的种类为 pending。
glTF 只是参数方案的显示副本。
`)
}

func cmdCompare(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	fs.SetOutput(stderr)
	a := fs.String("a", "", "方案 A 的 JSON")
	b := fs.String("b", "", "方案 B 的 JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *a == "" || *b == "" {
		usage(stderr)
		return 2
	}
	as, aHash, err := loadScheme(*a, stderr)
	if err != nil {
		return 1
	}
	bs, bHash, err := loadScheme(*b, stderr)
	if err != nil {
		return 1
	}
	ar, err := application.Run(as, aHash)
	if err != nil {
		return failRun(err, stderr)
	}
	br, err := application.Run(bs, bHash)
	if err != nil {
		return failRun(err, stderr)
	}
	cmp, err := application.Compare(as, ar, bs, br)
	if err != nil {
		fmt.Fprintf(stderr, "估算未完成: %s\n", err)
		return 1
	}
	fmt.Fprint(stdout, application.FormatCompare(cmp))
	return 0
}

func cmdRun(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("scheme", "", "方案 JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *path == "" {
		usage(stderr)
		return 2
	}
	s, hash, err := loadScheme(*path, stderr)
	if err != nil {
		return 1
	}
	result, err := application.Run(s, hash)
	if err != nil {
		return failRun(err, stderr)
	}
	fmt.Fprint(stdout, application.FormatRun(result))
	return 0
}

func cmdExport(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export-gltf", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("scheme", "", "方案 JSON")
	out := fs.String("out", "", "glTF 输出路径")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *path == "" || *out == "" {
		usage(stderr)
		return 2
	}
	s, hash, err := loadScheme(*path, stderr)
	if err != nil {
		return 1
	}
	identity, n, err := gltf.WriteFile(s, *out)
	if err != nil {
		var input *core.InputError
		if errors.As(err, &input) {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		} else {
			fmt.Fprintf(stderr, "写出失败: %s\n", err)
		}
		return 1
	}
	fmt.Fprintf(stdout, "indigit-sat export-gltf\n")
	fmt.Fprintf(stdout, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(stdout, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(stdout, "geometry_authority: parametric_scheme\n")
	fmt.Fprintf(stdout, "model_id: %s\n", core.GltfModelID)
	fmt.Fprintf(stdout, "scheme_id: %s\n", s.ID)
	fmt.Fprintf(stdout, "frozen_identity: sha256:%s\n", identity)
	fmt.Fprintf(stdout, "source_sha256: sha256:%s\n", hash)
	fmt.Fprintf(stdout, "gltf: %s\n", *out)
	fmt.Fprintf(stdout, "bytes: %d\n", n)
	return 0
}

func loadScheme(path string, stderr io.Writer) (core.Scheme, string, error) {
	s, hash, err := schemejson.Load(path)
	if err != nil {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			fmt.Fprintf(stderr, "读取失败: %s\n", err)
		} else {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		}
		return core.Scheme{}, "", err
	}
	return s, hash, nil
}

func failRun(err error, stderr io.Writer) int {
	var input *core.InputError
	if errors.As(err, &input) {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
	} else {
		fmt.Fprintf(stderr, "估算未完成: %s\n", err)
	}
	return 1
}
