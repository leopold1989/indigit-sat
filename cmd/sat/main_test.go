package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCLIExitCodeAndStreamContract(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	schemeB := "../../configs/schemes/scheme-b.json"
	packSpec := "../../configs/packs/default-sso-trade-pack.json"

	type contractCase struct {
		name     string
		args     []string
		wantCode int
		help     bool
		outPath  string
		outDir   string
	}

	dir := t.TempDir()
	outFile := func(name string) string {
		return filepath.Join(dir, name)
	}

	cases := []contractCase{
		{name: "unknown-subcommand", args: []string{"not-a-command"}, wantCode: 2},
		{name: "top-level-help", args: []string{"help"}, wantCode: 0, help: true},
		{name: "top-level-dash-help", args: []string{"--help"}, wantCode: 0, help: true},
		{name: "empty-args", args: []string{}, wantCode: 2},

		{name: "run-help", args: []string{"run", "--help"}, wantCode: 0, help: true},
		{name: "run-unknown-flag", args: []string{"run", "--unknown"}, wantCode: 2},
		{name: "run-missing", args: []string{"run"}, wantCode: 2},
		{name: "run-both", args: []string{"run", "--scheme", schemeA, "--preset", "scheme-a", "--out", outFile("run-both.txt")}, wantCode: 2, outPath: outFile("run-both.txt")},
		{name: "run-unknown-preset", args: []string{"run", "--preset", "scheme-unknown", "--out", outFile("run-unknown-preset.txt")}, wantCode: 2, outPath: outFile("run-unknown-preset.txt")},
		{name: "run-extra", args: []string{"run", "--scheme", schemeA, "extra", "--out", outFile("run-extra.txt")}, wantCode: 2, outPath: outFile("run-extra.txt")},

		{name: "compare-help", args: []string{"compare", "-h"}, wantCode: 0, help: true},
		{name: "compare-unknown-flag", args: []string{"compare", "--bogus"}, wantCode: 2},
		{name: "compare-missing", args: []string{"compare"}, wantCode: 2},
		{name: "compare-extra", args: []string{"compare", "--a", schemeA, "--b", schemeB, "extra", "--out", outFile("compare-extra.txt")}, wantCode: 2, outPath: outFile("compare-extra.txt")},

		{name: "compare-report-help", args: []string{"compare-report", "--help"}, wantCode: 0, help: true},
		{name: "compare-report-unknown-flag", args: []string{"compare-report", "--nope"}, wantCode: 2},
		{name: "compare-report-missing", args: []string{"compare-report"}, wantCode: 2},
		{name: "compare-report-extra", args: []string{"compare-report", "--a", schemeA, "--b", schemeB, "extra", "--out", outFile("compare-report-extra.md")}, wantCode: 2, outPath: outFile("compare-report-extra.md")},
		{name: "compare-report-bad-format", args: []string{"compare-report", "--a", schemeA, "--b", schemeB, "--format", "xml", "--out", outFile("compare-report-format.md")}, wantCode: 2, outPath: outFile("compare-report-format.md")},

		{name: "batch-compare-help", args: []string{"batch-compare", "--help"}, wantCode: 0, help: true},
		{name: "batch-compare-unknown-flag", args: []string{"batch-compare", "--nope"}, wantCode: 2},
		{name: "batch-compare-missing", args: []string{"batch-compare"}, wantCode: 2},
		{name: "batch-compare-extra", args: []string{"batch-compare", "--scheme", schemeA, "--scheme", schemeB, "extra", "--out", outFile("batch-extra.md")}, wantCode: 2, outPath: outFile("batch-extra.md")},
		{name: "batch-compare-bad-format", args: []string{"batch-compare", "--scheme", schemeA, "--scheme", schemeB, "--format", "xml", "--out", outFile("batch-format.md")}, wantCode: 2, outPath: outFile("batch-format.md")},

		{name: "sweep-help", args: []string{"sweep", "--help"}, wantCode: 0, help: true},
		{name: "sweep-unknown-flag", args: []string{"sweep", "--nope"}, wantCode: 2},
		{name: "sweep-missing", args: []string{"sweep"}, wantCode: 2},
		{name: "sweep-extra", args: []string{"sweep", "--scheme", schemeA, "--param", "ltan_hours", "--from", "6", "--to", "7.5", "--step", "1.5", "extra", "--out", outFile("sweep-extra.md")}, wantCode: 2, outPath: outFile("sweep-extra.md")},
		{name: "sweep-bad-format", args: []string{"sweep", "--scheme", schemeA, "--param", "ltan_hours", "--from", "6", "--to", "7.5", "--step", "1.5", "--format", "xml", "--out", outFile("sweep-format.md")}, wantCode: 2, outPath: outFile("sweep-format.md")},

		{name: "trade-pack-help", args: []string{"trade-pack", "--help"}, wantCode: 0, help: true},
		{name: "trade-pack-unknown-flag", args: []string{"trade-pack", "--nope"}, wantCode: 2},
		{name: "trade-pack-missing", args: []string{"trade-pack"}, wantCode: 2},
		{name: "trade-pack-extra", args: []string{"trade-pack", "--spec", packSpec, "--out-dir", filepath.Join(dir, "trade-extra"), "extra"}, wantCode: 2, outDir: filepath.Join(dir, "trade-extra")},

		{name: "diff-pack-help", args: []string{"diff-pack", "--help"}, wantCode: 0, help: true},
		{name: "diff-pack-unknown-flag", args: []string{"diff-pack", "--nope"}, wantCode: 2},
		{name: "diff-pack-missing", args: []string{"diff-pack"}, wantCode: 2},
		{name: "diff-pack-extra", args: []string{"diff-pack", "--base", dir, "--head", dir, "extra", "--out", outFile("diff-extra.md")}, wantCode: 2, outPath: outFile("diff-extra.md")},
		{name: "diff-pack-bad-format", args: []string{"diff-pack", "--base", dir, "--head", dir, "--format", "xml", "--out", outFile("diff-format.md")}, wantCode: 2, outPath: outFile("diff-format.md")},

		{name: "verify-pack-help", args: []string{"verify-pack", "--help"}, wantCode: 0, help: true},
		{name: "verify-pack-unknown-flag", args: []string{"verify-pack", "--nope"}, wantCode: 2},
		{name: "verify-pack-missing", args: []string{"verify-pack"}, wantCode: 2},
		{name: "verify-pack-extra", args: []string{"verify-pack", "--dir", dir, "extra", "--out", outFile("verify-extra.txt")}, wantCode: 2, outPath: outFile("verify-extra.txt")},
		{name: "verify-pack-bad-format", args: []string{"verify-pack", "--dir", dir, "--format", "xml", "--out", outFile("verify-format.txt")}, wantCode: 2, outPath: outFile("verify-format.txt")},
		{name: "verify-pack-out-inside", args: []string{"verify-pack", "--dir", dir, "--out", filepath.Join(dir, "verify-inside.txt")}, wantCode: 2, outPath: filepath.Join(dir, "verify-inside.txt")},

		{name: "show-pack-help", args: []string{"show-pack", "--help"}, wantCode: 0, help: true},
		{name: "show-pack-unknown-flag", args: []string{"show-pack", "--nope"}, wantCode: 2},
		{name: "show-pack-missing", args: []string{"show-pack"}, wantCode: 2},
		{name: "show-pack-extra", args: []string{"show-pack", "--dir", dir, "extra", "--out", outFile("show-pack-extra.txt")}, wantCode: 2, outPath: outFile("show-pack-extra.txt")},
		{name: "show-pack-bad-format", args: []string{"show-pack", "--dir", dir, "--format", "xml", "--out", outFile("show-pack-format.txt")}, wantCode: 2, outPath: outFile("show-pack-format.txt")},

		{name: "validate-help", args: []string{"validate", "--help"}, wantCode: 0, help: true},
		{name: "validate-unknown-flag", args: []string{"validate", "--nope"}, wantCode: 2},
		{name: "validate-missing", args: []string{"validate"}, wantCode: 2},
		{name: "validate-extra", args: []string{"validate", "--scheme", schemeA, "extra"}, wantCode: 2},
		{name: "validate-bad-format", args: []string{"validate", "--scheme", schemeA, "--format", "xml"}, wantCode: 2},
		{name: "validate-missing-file", args: []string{"validate", "--scheme", filepath.Join(dir, "missing-scheme.json")}, wantCode: 2},
		{name: "validate-both-scheme-preset", args: []string{"validate", "--scheme", schemeA, "--preset", "scheme-a", "--out", outFile("validate-both.txt")}, wantCode: 2, outPath: outFile("validate-both.txt")},
		{name: "validate-unknown-preset", args: []string{"validate", "--preset", "scheme-unknown", "--out", outFile("validate-unknown.txt")}, wantCode: 2, outPath: outFile("validate-unknown.txt")},
		{name: "validate-preset-bad-format", args: []string{"validate", "--preset", "scheme-a", "--format", "xml", "--out", outFile("validate-preset-format.txt")}, wantCode: 2, outPath: outFile("validate-preset-format.txt")},
		{name: "validate-preset-extra", args: []string{"validate", "--preset", "scheme-a", "extra", "--out", outFile("validate-preset-extra.txt")}, wantCode: 2, outPath: outFile("validate-preset-extra.txt")},

		{name: "init-scheme-help", args: []string{"init-scheme", "--help"}, wantCode: 0, help: true},
		{name: "init-scheme-unknown-flag", args: []string{"init-scheme", "--nope"}, wantCode: 2},
		{name: "init-scheme-missing", args: []string{"init-scheme"}, wantCode: 2},
		{name: "init-scheme-extra", args: []string{"init-scheme", "--out", outFile("init-extra.json"), "extra"}, wantCode: 2, outPath: outFile("init-extra.json")},
		{name: "init-scheme-unknown-from", args: []string{"init-scheme", "--out", outFile("init-unknown.json"), "--from", "scheme-unknown"}, wantCode: 2, outPath: outFile("init-unknown.json")},

		{name: "init-pack-help", args: []string{"init-pack", "--help"}, wantCode: 0, help: true},
		{name: "init-pack-unknown-flag", args: []string{"init-pack", "--nope"}, wantCode: 2},
		{name: "init-pack-missing", args: []string{"init-pack"}, wantCode: 2},
		{name: "init-pack-extra", args: []string{"init-pack", "--out", outFile("init-pack-extra.json"), "extra"}, wantCode: 2, outPath: outFile("init-pack-extra.json")},
		{name: "init-pack-unknown-from", args: []string{"init-pack", "--out", outFile("init-pack-unknown.json"), "--from", "scheme-a"}, wantCode: 2, outPath: outFile("init-pack-unknown.json")},

		{name: "list-presets-help", args: []string{"list-presets", "--help"}, wantCode: 0, help: true},
		{name: "list-presets-unknown-flag", args: []string{"list-presets", "--nope"}, wantCode: 2},
		{name: "list-presets-extra", args: []string{"list-presets", "extra", "--out", outFile("list-presets-extra.txt")}, wantCode: 2, outPath: outFile("list-presets-extra.txt")},
		{name: "list-presets-bad-format", args: []string{"list-presets", "--format", "xml", "--out", outFile("list-presets-format.txt")}, wantCode: 2, outPath: outFile("list-presets-format.txt")},

		{name: "list-packs-help", args: []string{"list-packs", "--help"}, wantCode: 0, help: true},
		{name: "list-packs-unknown-flag", args: []string{"list-packs", "--nope"}, wantCode: 2},
		{name: "list-packs-extra", args: []string{"list-packs", "extra", "--out", outFile("list-packs-extra.txt")}, wantCode: 2, outPath: outFile("list-packs-extra.txt")},
		{name: "list-packs-bad-format", args: []string{"list-packs", "--format", "xml", "--out", outFile("list-packs-format.txt")}, wantCode: 2, outPath: outFile("list-packs-format.txt")},
		{name: "list-packs-out-dir", args: []string{"list-packs", "--out", dir}, wantCode: 2},

		{name: "doctor-help", args: []string{"doctor", "--help"}, wantCode: 0, help: true},
		{name: "doctor-unknown-flag", args: []string{"doctor", "--nope"}, wantCode: 2},
		{name: "doctor-extra", args: []string{"doctor", "extra", "--out", outFile("doctor-extra.md")}, wantCode: 2, outPath: outFile("doctor-extra.md")},
		{name: "doctor-bad-format", args: []string{"doctor", "--format", "xml", "--out", outFile("doctor-format.md")}, wantCode: 2, outPath: outFile("doctor-format.md")},

		{name: "cases-help", args: []string{"cases", "--help"}, wantCode: 0, help: true},
		{name: "cases-unknown-flag", args: []string{"cases", "--unknown"}, wantCode: 2},
		{name: "cases-extra", args: []string{"cases", "extra"}, wantCode: 2},

		{name: "apply-case-help", args: []string{"apply-case", "--help"}, wantCode: 0, help: true},
		{name: "apply-case-unknown-flag", args: []string{"apply-case", "--unknown"}, wantCode: 2},
		{name: "apply-case-missing", args: []string{"apply-case"}, wantCode: 2},
		{name: "apply-case-both", args: []string{"apply-case", "--case", "hottest", "--base", schemeA, "--preset", "scheme-a", "--out", outFile("apply-case-both.txt")}, wantCode: 2, outPath: outFile("apply-case-both.txt")},
		{name: "apply-case-unknown-preset", args: []string{"apply-case", "--case", "hottest", "--preset", "scheme-unknown", "--out", outFile("apply-case-unknown-preset.txt")}, wantCode: 2, outPath: outFile("apply-case-unknown-preset.txt")},
		{name: "apply-case-extra", args: []string{"apply-case", "--case", "hottest", "--base", schemeA, "extra", "--out", outFile("apply-case-extra.txt")}, wantCode: 2, outPath: outFile("apply-case-extra.txt")},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Execute(item.args, &stdout, &stderr)
			if code != item.wantCode {
				t.Fatalf("exit %d, want %d\nstdout=%q\nstderr=%q", code, item.wantCode, stdout.String(), stderr.String())
			}
			if item.help {
				if !strings.HasPrefix(stdout.String(), "用法:") {
					t.Fatalf("帮助应以 用法: 开头\nstdout=%q\nstderr=%q", stdout.String(), stderr.String())
				}
				if stderr.Len() != 0 {
					t.Fatalf("帮助不应写 stderr: %q", stderr.String())
				}
				return
			}
			if stdout.Len() != 0 {
				t.Fatalf("失败路径污染了 stdout: %q", stdout.String())
			}
			if stderr.Len() == 0 {
				t.Fatal("失败路径应把错误写到 stderr")
			}
			if item.outPath != "" {
				if _, err := os.Stat(item.outPath); !os.IsNotExist(err) {
					t.Fatalf("失败时不应写出 %s", item.outPath)
				}
			}
			if item.outDir != "" {
				if _, err := os.Stat(item.outDir); !os.IsNotExist(err) {
					t.Fatalf("失败时不应留下输出目录 %s", item.outDir)
				}
			}
		})
	}
}

func TestRegisteredCLICommandsInUsageAndReadme(t *testing.T) {
	skip := map[string]bool{"help": true, "-h": true, "--help": true}
	mainSrc, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(mainSrc)
	executeStart := strings.Index(src, "func Execute(")
	if executeStart < 0 {
		t.Fatal("main.go 缺少 Execute")
	}
	rest := src[executeStart:]
	executeEnd := strings.Index(rest, "\nfunc ")
	if executeEnd < 0 {
		t.Fatal("main.go 无法在 Execute 后定位下一函数")
	}
	executeBody := rest[:executeEnd]
	re := regexp.MustCompile(`case "([^"]+)":\s*\n\s*return cmd`)
	var commands []string
	for _, m := range re.FindAllStringSubmatch(executeBody, -1) {
		cmd := m[1]
		if skip[cmd] {
			continue
		}
		commands = append(commands, cmd)
	}
	if len(commands) != 29 {
		t.Fatalf("Execute switch 子命令数应为 29，解析到 %d: %v", len(commands), commands)
	}

	var usageBuf bytes.Buffer
	usage(&usageBuf)
	usageText := usageBuf.String()

	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readmeText := string(readme)

	for _, cmd := range commands {
		needle := "sat " + cmd
		if !strings.Contains(usageText, needle) {
			t.Errorf("usage() 缺少 %q", needle)
		}
		if !strings.Contains(readmeText, needle) {
			t.Errorf("README.md 缺少 %q", needle)
		}
	}

	flagNeedles := []string{
		"sat catalog (--norad 编号 | --csv 单星文件) [--format json|csv] [--out 文件]",
		"sat validate (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [--format text|json] [--out 报告]",
		"sat show-scheme (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [--format markdown|json] [--out 报告]",
		"sat list-presets [--format text|markdown|json] [--out 报告]",
		"sat list-packs [--format text|markdown|md|json] [--out 报告]",
		"sat verify-pack --dir 资料包目录 [--format text|json] [--out 报告]",
		"sat show-pack --dir 资料包目录 [--format text|markdown|json] [--out 报告]",
		"sat diff-scheme (--base 方案A.json | --base-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) (--head 方案B.json | --head-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [--format markdown|json] [--out 报告]",
		"sat doctor [--root 目录] [--all-presets] [--dist 目录] [--pack 目录] [--format md|json] [--out 报告]",
		"sat trade-pack (--spec 清单.json | --preset default-sso|6u-sso|3u-sso) --out-dir 输出目录 [--root 基准目录]",
		"sat init-pack --out 规范.json [--from default-sso|6u-sso|3u-sso] [--force]",
		"sat compare (--a 方案A.json | --a-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) (--b 方案B.json | --b-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [--out 对照.txt]",
		"sat compare-factor (--base 方案.json | --base-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) (--other 方案.json | --other-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) --factor altitude|ltan|attitude|array_pointing|battery_capacity|battery_usable_fraction|battery_charge_discharge_efficiency|radiator_area|radiator_emissivity|radiator_solar_absorptance|array_area|array_cell_efficiency|array_efficiency_temperature_coeff|array_packing_factor|iam|eol|line_loss|design_margin|body_radiator_conductance|array_body_conductance|array_solar_absorptance|array_substrate_solar_absorptance|array_ir_emissivity|body_solar_absorptance|body_ir_emissivity|eclipse_load|sunlit_load|solar_declination|albedo|earth_ir [--out 对照.txt]",
		"sat compare-report (--a 方案A.json | --a-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) (--b 方案B.json | --b-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [--format md|markdown|json] [--sweep 扫频.json ...] [--out 报告]",
		"sat sweep (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) --param altitude_m|ltan_hours|battery_capacity_j|array_cell_efficiency|sunlit_load_w|eclipse_load_w --from 起点 --to 终点 --step 步长 [--format markdown|json|csv] [--out 报告]",
		"sat sweep-grid (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) --x-param 参数 --x-min 值 --x-max 值 --x-steps 整数 --y-param 参数 --y-min 值 --y-max 值 --y-steps 整数 [--format markdown|json|csv] [--out 报告]",
		"sat batch-compare (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) ...] [--format markdown|json|csv] [--out 报告]",
		"sat run (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [--out 运行.txt]",
		"sat apply-case --case hottest|coldest|unpowered (--base 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [--out 工况.txt]",
		"sat export-gltf (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) --out 方案.gltf",
		"sat launch-constraint (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [--out 约束.txt]",
		"sat reference-eclipse (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) --reference 地影参考.json [--out 参考.txt]",
		"sat access (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) --access 访问.json [--out 访问.json]",
		"sat coverage (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) --access 访问.json [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) --access 访问.json ...] [--out 覆盖.txt]",
		"sat isl (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am)] [--out 视线.txt]",
		"sat validation-record (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am|scheme-3u-dd|scheme-3u-am) ...] [--out 清单.txt]",
	}
	for _, needle := range flagNeedles {
		if !strings.Contains(usageText, needle) {
			t.Errorf("usage() 缺少新标志说明 %q", needle)
		}
	}

	docs := []struct {
		path    string
		needles []string
	}{
		{"README.md", []string{
			"validate --scheme configs/schemes/scheme-a.json --format json --out",
			"doctor --dist workbench/dist",
			"doctor --pack",
			"compare --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json",
			"compare --a-preset scheme-a --b-preset scheme-b",
			"compare-factor --base-preset scheme-a --other-preset scheme-b --factor altitude",
			"compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json --sweep",
			"compare-report --a-preset scheme-a --b-preset scheme-6u-dd",
			"sat sweep-grid",
			"sweep --preset scheme-a",
			"sweep-grid --preset scheme-a",
			"batch-compare --preset scheme-a",
			"run --preset scheme-a",
			"apply-case --case hottest --preset scheme-a",
			"export-gltf --preset scheme-a",
			"launch-constraint --preset scheme-a",
			"reference-eclipse --preset scheme-a",
			"access --preset scheme-b",
			"coverage --preset scheme-a",
			"isl --preset scheme-a",
			"validation-record --preset scheme-a",
			"sweep_grids",
			"scheme_summaries",
			"scheme_diffs",
			"sat diff-scheme",
			"sat show-scheme",
			"sat list-presets",
			"sat list-packs",
			"sat show-pack",
			"sat verify-pack --dir /tmp/sso-trade-pack --out",
			"trade-pack --preset default-sso",
			"trade-pack --preset 6u-sso",
			"sat init-pack",
			"preset:scheme-a",
			"29 个子命令",
			"二维权衡矩阵",
			"色阶",
			"中立极值",
			"详情条",
			"#factors",
			"重置视角",
			"按 `R`",
			"80,000",
			"45,000",
			"46,080",
			"render-compare-batch.ts",
			"render-compare-lead.ts",
			"render-compare-scan.ts",
			"sweep_common.go",
			"trade_pack_common.go",
			"trade_pack_common_test.go",
			"compare_classify.go",
			"compare_inputs.go",
			"compare_zip.go",
			"compare_report_sweep.go",
			"compare_split_test.go",
			"cmd_scheme.go",
			"cmd_trade_pack.go",
			"cmd_analysis.go",
			"flags_sources.go",
			"factor_paths.go",
			"factor_checks.go",
			"factor_optics.go",
			"factor_geometry.go",
			"factor_orbit.go",
			"factor_power.go",
			"factor_paths_checks_test.go",
			"render-branch-audit.ts",
			"render-branch-detail.ts",
			"render-branch-secondary.ts",
			"render-branch-compare.ts",
			"render-branch-shared.ts",
			"render-branch-types.ts",
			"render-view.ts",
			"render-tree.ts",
			"render-header.ts",
			"render-types.ts",
			"render-nodes.ts",
			"render-detail-views",
			"render-access",
			"render-branch",
			"check-demo-bundle",
		}},
		{filepath.Join("docs", "BUILD.md"), []string{
			"80,000",
			"45,000",
			"render-detail-views",
			"render-access",
			"render-branch",
			"provenance-summary-*",
			"parse-compare-*",
			"load-compare-fixture-*",
			"doctor --dist workbench/dist",
			"doctor --pack",
			"validate --scheme configs/schemes/scheme-a.json",
			"--format json",
			"compare-report --a configs/schemes/scheme-a.json --b configs/schemes/scheme-b.json",
			"--a-preset",
			"--b-preset",
			"--sweep",
			"sat sweep-grid",
			"sweep --preset scheme-a",
			"sweep-grid --preset scheme-a",
			"batch-compare --preset scheme-a",
			"run --preset scheme-a",
			"sweep_grids",
			"scheme_summaries",
			"scheme_diffs",
			"sat diff-scheme",
			"sat show-scheme",
			"sat list-presets",
			"sat list-packs",
			"sat show-pack",
			"sat verify-pack --dir /tmp/sso-trade-pack",
			"trade-pack --preset default-sso",
			"trade-pack --preset 6u-sso",
			"verify-pack --out",
			"sat init-pack",
			"preset:scheme-a",
			"29 个子命令",
			"二维权衡矩阵",
			"色阶",
			"中立极值",
			"详情条",
		}},
		{filepath.Join("docs", "WORKBENCH.md"), []string{
			"#factors",
			"#factors?q=",
			"#cases",
			"render-audit-views",
			"access-export-*",
			"trade-inspect-*",
			"provenance-summary-*",
			"partition-*",
			"parse-compare-*",
			"load-compare-fixture-*",
			"viewport-load-*",
			"shortcut-help-*",
			"render-detail-views",
			"render-access",
			"render-branch",
			"80,000",
			"45,000",
			"46,080",
			"render-compare-batch.ts",
			"render-compare-lead.ts",
			"render-compare-scan.ts",
			"render-compare-shared.ts",
			"render-view.ts",
			"render-tree.ts",
			"render-header.ts",
			"check-demo-bundle",
			"筛选摘要",
			"重置视角",
			"按 `R`",
		}},
		{filepath.Join("workbench", "README.md"), []string{
			"render-audit-views",
			"provenance-summary-*",
			"partition-*",
			"parse-compare-*",
			"load-compare-fixture-*",
			"viewport-load-*",
			"shortcut-help-*",
			"access-export-*",
			"trade-inspect-*",
			"render-detail-views",
			"render-access",
			"render-branch",
			"80,000",
			"45,000",
			"46,080",
			"render-compare-batch.ts",
			"render-compare-lead.ts",
			"render-compare-batch-table.ts",
			"render-compare-sweep-grid.ts",
			"render-types.ts",
			"render-nodes.ts",
			"check-demo-bundle",
			"第一切片命令",
		}},
		{filepath.Join("docs", "CAPABILITIES.md"), []string{
			"草案",
			"compare-report",
			"compare --a-preset",
			"compare-factor --base-preset",
			"--sweep",
			"sat validate --scheme",
			"--format json",
			"--out",
			"sat doctor",
			"--dist",
			"--pack",
			"sat sweep-grid",
			"sweep_grids",
			"scheme_summaries",
			"scheme_diffs",
			"sat diff-scheme",
			"sat show-scheme",
			"sat list-presets",
			"sat list-packs",
			"sat show-pack",
			"sat apply-case",
			"apply-case --preset",
			"sat validation-record --preset scheme-a",
			"sat init-pack",
			"preset:scheme-a",
			"29 个子命令",
			"二维权衡矩阵",
			"色阶",
			"中立极值",
			"详情条",
			"#factors",
			"重置视角",
			"按 `R`",
			"SAT-REQ-007",
			"simulated",
			"unverified",
			"80,000",
			"45,000",
			"46,080",
			"render-compare-shared.ts",
			"render-view.ts",
			"render-tree.ts",
			"sweep_common.go",
			"sweep_common_test.go",
			"trade_pack_common.go",
			"trade_pack_common_test.go",
			"compare_classify.go",
			"compare_inputs.go",
			"compare_zip.go",
			"compare_report_sweep.go",
			"compare_split_test.go",
			"cmd_scheme.go",
			"cmd_trade_pack.go",
			"cmd_analysis.go",
			"flags_sources.go",
			"factor_paths.go",
			"factor_checks.go",
			"factor_paths_checks_test.go",
			"render-branch-audit.ts",
			"render-branch-types.ts",
		}},
	}
	for _, doc := range docs {
		raw, err := os.ReadFile(filepath.Join("..", "..", doc.path))
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		for _, needle := range doc.needles {
			if !strings.Contains(text, needle) {
				t.Errorf("%s 缺少 %q", doc.path, needle)
			}
		}
	}
}

func leftoverTemps(t *testing.T, dir string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, ".indigit-sat-*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	return matches
}
