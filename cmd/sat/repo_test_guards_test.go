package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const maxGoTestSourceLines = 700

const maxWorkbenchStylesheetLines = 400

const maxWorkbenchCheckSourceLines = 600

func goFileNameIgnoredByGo(name string) bool {
	if !strings.HasSuffix(name, ".go") {
		return true
	}
	stem := strings.TrimSuffix(name, ".go")
	if stem == "" {
		return true
	}
	switch stem[0] {
	case '_', '.':
		return true
	default:
		return false
	}
}

func lintSuppressionCommentBody(commentText string) (body string, ok bool) {
	s := strings.TrimSpace(commentText)
	if strings.HasPrefix(s, "//") {
		return strings.TrimSpace(s[2:]), true
	}
	if strings.HasPrefix(s, "/*") {
		inner := s[2:]
		if end := strings.Index(inner, "*/"); end >= 0 {
			inner = inner[:end]
		}
		return strings.TrimSpace(inner), true
	}
	return "", false
}

func commentTextIsLintSuppression(commentText string) bool {
	body, ok := lintSuppressionCommentBody(commentText)
	if !ok {
		return false
	}
	lower := strings.ToLower(body)
	return strings.HasPrefix(lower, "nolint") || strings.HasPrefix(lower, "lint:ignore")
}

func lintSuppressionViolationsInAST(fset *token.FileSet, relPath string, f *ast.File) []string {
	var out []string
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if !commentTextIsLintSuppression(c.Text) {
				continue
			}
			pos := fset.Position(c.Pos())
			out = append(out, fmt.Sprintf("%s:%d: %s", relPath, pos.Line, strings.TrimSpace(c.Text)))
		}
	}
	return out
}

func collectLintSuppressionViolations(root, absPath string) ([]string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, absPath, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(root, absPath)
	if err != nil {
		rel = absPath
	}
	rel = filepath.ToSlash(rel)
	return lintSuppressionViolationsInAST(fset, rel, f), nil
}

func TestGoSourcesContainNoLintSuppressions(t *testing.T) {
	root := filepath.Join("..", "..")
	var violations []string
	for _, top := range []string{"cmd", "internal", "configs"} {
		top := top
		scanned := 0
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			base := filepath.Base(path)
			if goFileNameIgnoredByGo(base) {
				return nil
			}
			scanned++
			found, err := collectLintSuppressionViolations(root, path)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			violations = append(violations, found...)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if scanned == 0 {
			t.Fatalf("%s/ 下未扫描到任何有效 .go 文件", top)
		}
	}
	if len(violations) > 0 {
		sort.Strings(violations)
		t.Fatalf("发现静态检查豁免注释（nolint / lint:ignore）:\n%s", strings.Join(violations, "\n"))
	}
}

func TestLintSuppressionCommentDetection(t *testing.T) {
	tmp := t.TempDir()
	srcPath := filepath.Join(tmp, "sample.go")
	const src = `package sample

const msg = "//nolint"

//nolint
// nolint:errcheck
/* nolint */
//lint:ignore
// normal comment still allowed
`
	if err := os.WriteFile(srcPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	violations, err := collectLintSuppressionViolations(tmp, srcPath)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"sample.go:5: //nolint",
		"sample.go:6: // nolint:errcheck",
		"sample.go:7: /* nolint */",
		"sample.go:8: //lint:ignore",
	}
	sort.Strings(violations)
	sort.Strings(want)
	if len(violations) != len(want) {
		t.Fatalf("got %d violations %v, want %d %v", len(violations), violations, len(want), want)
	}
	for i := range want {
		if violations[i] != want[i] {
			t.Fatalf("violation[%d] = %q, want %q", i, violations[i], want[i])
		}
	}
}

func isWorkbenchScriptSource(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".mjs" || ext == ".cjs"
}

func workbenchCommentHasSuppression(comment string) bool {
	return strings.Contains(comment, "eslint-disable") ||
		strings.Contains(comment, "@ts-ignore") ||
		strings.Contains(comment, "@ts-expect-error") ||
		strings.Contains(comment, "@ts-nocheck")
}

func workbenchSuppressionViolations(relPath, src string) []string {
	var out []string
	i, line, n := 0, 1, len(src)
	quote := byte(0)
	var braces []int
	comment := ""
	commentLine := 0
	block := false
	emit := func() {
		if workbenchCommentHasSuppression(comment) {
			out = append(out, fmt.Sprintf("%s:%d: %s", relPath, commentLine, strings.TrimSpace(comment)))
		}
		comment, commentLine, block = "", 0, false
	}
	for i < n {
		c := src[i]
		if commentLine > 0 && !block {
			if c == '\n' {
				emit()
				line++
				i++
				continue
			}
			comment += string(c)
			i++
			continue
		}
		if block {
			if c == '\n' {
				line++
			}
			comment += string(c)
			if c == '*' && i+1 < n && src[i+1] == '/' {
				comment += "/"
				i += 2
				emit()
				continue
			}
			i++
			continue
		}
		if quote != 0 {
			if c == '\n' {
				line++
			}
			if c == '\\' && i+1 < n {
				if src[i+1] == '\n' {
					line++
				}
				i += 2
				continue
			}
			if quote == '`' && c == '$' && i+1 < n && src[i+1] == '{' {
				braces = append(braces, 1)
				quote = 0
				i += 2
				continue
			}
			if c == quote {
				quote = 0
			}
			i++
			continue
		}
		if c == '\n' {
			line++
			i++
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '/' {
			comment, commentLine = "//", line
			i += 2
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '*' {
			comment, commentLine, block = "/*", line, true
			i += 2
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			quote = c
			i++
			continue
		}
		if len(braces) > 0 {
			if c == '{' {
				braces[len(braces)-1]++
			} else if c == '}' {
				braces[len(braces)-1]--
				if braces[len(braces)-1] == 0 {
					braces = braces[:len(braces)-1]
					quote = '`'
				}
			}
		}
		i++
	}
	if commentLine > 0 {
		emit()
	}
	return out
}

func TestWorkbenchSourcesContainNoLintOrTsSuppressions(t *testing.T) {
	root := filepath.Join("..", "..")
	srcRoot := filepath.Join(root, "workbench", "src")
	var violations []string
	scanned := 0
	err := filepath.WalkDir(srcRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !isWorkbenchScriptSource(d.Name()) {
			return nil
		}
		scanned++
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		violations = append(violations, workbenchSuppressionViolations(filepath.ToSlash(rel), string(src))...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if scanned == 0 {
		t.Fatal("workbench/src 下未扫描到任何 TypeScript/JavaScript 源文件")
	}
	if len(violations) > 0 {
		sort.Strings(violations)
		t.Fatalf("发现工作台静态检查或 TypeScript 豁免注释:\n%s", strings.Join(violations, "\n"))
	}
}

func TestWorkbenchSuppressionDetection(t *testing.T) {
	tmp := t.TempDir()
	srcPath := filepath.Join(tmp, "sample.ts")
	const src = "const a = \"eslint-disable\";\n" +
		"const b = '@ts-ignore';\n" +
		"const c = `@ts-expect-error ${'@ts-nocheck'}`;\n" +
		"// ordinary comment still allowed\n" +
		"/* block comment without directives */\n" +
		"// eslint-disable-next-line\n" +
		"/* eslint-disable */\n" +
		"// @ts-ignore\n" +
		"// @ts-expect-error\n" +
		"// @ts-nocheck\n"
	if err := os.WriteFile(srcPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	violations := workbenchSuppressionViolations("sample.ts", string(got))
	want := []string{
		"sample.ts:6: // eslint-disable-next-line",
		"sample.ts:7: /* eslint-disable */",
		"sample.ts:8: // @ts-ignore",
		"sample.ts:9: // @ts-expect-error",
		"sample.ts:10: // @ts-nocheck",
	}
	sort.Strings(violations)
	sort.Strings(want)
	if len(violations) != len(want) {
		t.Fatalf("got %d violations %v, want %d %v", len(violations), violations, len(want), want)
	}
	for i := range want {
		if violations[i] != want[i] {
			t.Fatalf("violation[%d] = %q, want %q", i, violations[i], want[i])
		}
	}
}

func TestEveryGoPackageHasTestFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	packagesWithProd := make(map[string]bool)
	for _, top := range []string{"cmd", "internal", "configs"} {
		perRoot := make(map[string]bool)
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			base := filepath.Base(path)
			if goFileNameIgnoredByGo(base) {
				return nil
			}
			if strings.HasSuffix(base, "_test.go") {
				return nil
			}
			pkgDir := filepath.Dir(path)
			perRoot[pkgDir] = true
			packagesWithProd[pkgDir] = true
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(perRoot) == 0 {
			t.Fatalf("%s/ 下未扫描到任何含非测试 .go 文件的包目录", top)
		}
	}
	var missing []string
	for pkgDir := range packagesWithProd {
		entries, err := os.ReadDir(pkgDir)
		if err != nil {
			t.Fatalf("%s: %v", pkgDir, err)
		}
		hasTest := false
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if goFileNameIgnoredByGo(name) {
				continue
			}
			if strings.HasSuffix(name, "_test.go") {
				hasTest = true
				break
			}
		}
		if !hasTest {
			rel, err := filepath.Rel(root, pkgDir)
			if err != nil {
				rel = pkgDir
			}
			missing = append(missing, rel)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		t.Fatalf("下列包目录含非测试 .go 文件但缺少 *_test.go:\n%s", strings.Join(missing, "\n"))
	}
}

func TestGoTestSourcesUnderLineLimit(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, dir := range []string{"cmd", "internal", "configs"} {
		dir := dir
		t.Run(dir, func(t *testing.T) {
			err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					return nil
				}
				if !strings.HasSuffix(filepath.Base(path), "_test.go") {
					return nil
				}
				lines, err := countSourceLines(path)
				if err != nil {
					return err
				}
				if lines > maxGoTestSourceLines {
					t.Fatalf("%s 有 %d 行，超过 Go 测试文件 %d 行上限", path, lines, maxGoTestSourceLines)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRound58StageSplitTestsPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"cmd/sat/cli_audit_test.go",
		"cmd/sat/cli_audit_coverage_test.go",
		"cmd/sat/cli_audit_isl_test.go",
		"cmd/sat/cli_audit_validation_test.go",
		"cmd/sat/cli_compare_factor_test.go",
		"cmd/sat/cli_compare_factor_array_test.go",
		"cmd/sat/cli_compare_factor_attitude_thermal_test.go",
		"cmd/sat/cli_compare_factor_load_test.go",
		"cmd/sat/cli_sweep_test.go",
		"cmd/sat/cli_sweep_grid_test.go",
		"cmd/sat/cli_batch_compare_test.go",
		"cmd/sat/cli_sweep_preset_test.go",
		"cmd/sat/e2e_determinism_test.go",
		"cmd/sat/e2e_determinism_sweep_test.go",
		"cmd/sat/e2e_determinism_ops_test.go",
		"cmd/sat/e2e_determinism_scheme_test.go",
		"cmd/sat/e2e_determinism_pack_test.go",
		"cmd/sat/cli_scheme_test.go",
		"cmd/sat/cli_scheme_init_test.go",
		"cmd/sat/cli_scheme_diff_test.go",
		"cmd/sat/cli_scheme_show_test.go",
		"cmd/sat/cli_compare_test.go",
		"cmd/sat/cli_compare_report_test.go",
		"cmd/sat/cli_compare_report_preset_test.go",
		"cmd/sat/cli_pack_test.go",
		"cmd/sat/cli_verify_pack_test.go",
		"cmd/sat/cli_show_pack_test.go",
		"internal/application/ports_contract_test.go",
		"internal/application/ports_contract_errors_test.go",
		"internal/application/ports_contract_pack_test.go",
		"internal/application/factor_radiator_optics_test.go",
		"internal/application/factor_radiator_absorptance_test.go",
		"internal/application/factor_albedo_earth_ir_test.go",
		"internal/application/factor_power_stack_test.go",
		"internal/application/factor_power_stack_loss_test.go",
		"internal/application/benchmark_test.go",
		"internal/application/benchmark_pack_scheme_test.go",
		"internal/application/factor_array_power_test.go",
		"internal/application/factor_array_packing_test.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxGoTestSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十八轮拆分测试文件 %d 行上限", rel, lines, maxGoTestSourceLines)
		}
	}
}

func TestGoSourcesAreGofmtClean(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, dir := range []string{"cmd", "internal", "configs"} {
		dir := dir
		t.Run(dir, func(t *testing.T) {
			matched := 0
			err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					return nil
				}
				if !strings.HasSuffix(path, ".go") {
					return nil
				}
				matched++
				src, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				formatted, err := format.Source(src)
				if err != nil {
					t.Fatalf("%s: format.Source: %v", path, err)
					return nil
				}
				if !bytes.Equal(src, formatted) {
					t.Fatalf("%s 未通过 gofmt 检查", path)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if matched == 0 {
				t.Fatalf("%s 下未扫描到任何 .go 文件", dir)
			}
		})
	}
}

func TestWorkbenchStylesheetsUnderLineLimit(t *testing.T) {
	root := filepath.Join("..", "..", "workbench", "src")
	matched := 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".css") {
			return nil
		}
		matched++
		lines, err := countSourceLines(path)
		if err != nil {
			return err
		}
		if lines > maxWorkbenchStylesheetLines {
			t.Fatalf("%s 有 %d 行，超过工作台样式表 %d 行上限", path, lines, maxWorkbenchStylesheetLines)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if matched == 0 {
		t.Fatal("workbench/src 下未扫描到任何 .css 文件")
	}
}

func TestRound59Stage1StylesSplitPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/styles.css",
		"workbench/src/styles/tokens.css",
		"workbench/src/styles/layout.css",
		"workbench/src/styles/tables-cards.css",
		"workbench/src/styles/charts-grid.css",
		"workbench/src/styles/viewport-audit.css",
		"workbench/src/styles/compare.css",
		"workbench/src/styles/states-responsive.css",
		"workbench/src/styles/print-motion.css",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxWorkbenchStylesheetLines {
			t.Fatalf("%s 有 %d 行，超过第五十九轮样式拆分文件 %d 行上限", rel, lines, maxWorkbenchStylesheetLines)
		}
	}
}

func TestWorkbenchCheckSourcesUnderLineLimit(t *testing.T) {
	root := filepath.Join("..", "..", "workbench", "src")
	matched := 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		base := filepath.Base(path)
		if !strings.HasPrefix(base, "check-") || !strings.HasSuffix(path, ".ts") {
			return nil
		}
		matched++
		lines, err := countSourceLines(path)
		if err != nil {
			return err
		}
		if lines > maxWorkbenchCheckSourceLines {
			t.Fatalf("%s 有 %d 行，超过工作台 check 源文件 %d 行上限", path, lines, maxWorkbenchCheckSourceLines)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if matched < 1 {
		t.Fatal("workbench/src 下未匹配到任何 check-*.ts 文件")
	}
}
