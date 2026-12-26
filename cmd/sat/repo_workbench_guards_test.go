package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"unicode"
)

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

func workbenchIdentStart(c byte) bool {
	return c == '_' || c == '$' || unicode.IsLetter(rune(c))
}

func workbenchIdentPart(c byte) bool {
	return workbenchIdentStart(c) || (c >= '0' && c <= '9')
}

func workbenchRegexKeyword(word string) bool {
	switch word {
	case "return", "throw", "case", "else", "do", "in", "of", "typeof", "void",
		"delete", "new", "yield", "await", "instanceof", "default", "satisfies":
		return true
	default:
		return false
	}
}

func workbenchControlParen(word string) bool {
	switch word {
	case "if", "while", "for", "with":
		return true
	default:
		return false
	}
}

func workbenchSlashStartsRegex(prevValue bool, prevWord string) bool {
	if !prevValue {
		return true
	}
	return workbenchRegexKeyword(prevWord)
}

func workbenchConsumeRegex(src string, i int) int {
	n := len(src)
	i++ // opening '/'
	inClass := false
	for i < n {
		c := src[i]
		if c == '\n' {
			return i
		}
		if c == '\\' && i+1 < n {
			i += 2
			continue
		}
		if c == '[' {
			inClass = true
			i++
			continue
		}
		if c == ']' && inClass {
			inClass = false
			i++
			continue
		}
		if c == '/' && !inClass {
			i++
			for i < n && workbenchIdentPart(src[i]) {
				i++
			}
			return i
		}
		i++
	}
	return i
}

func workbenchSuppressionViolations(relPath, src string) []string {
	out, _ := workbenchScanSuppressions(relPath, src)
	return out
}

func workbenchScanEndsInCode(src string) bool {
	_, inCode := workbenchScanSuppressions("scan.ts", src)
	return inCode
}

func workbenchScanSuppressions(relPath, src string) ([]string, bool) {
	var out []string
	i, line, n := 0, 1, len(src)
	quote := byte(0)
	var braces []int
	var parens []bool
	comment := ""
	commentLine := 0
	block := false
	prevValue := false
	prevWord := ""
	prevPrevWord := ""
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
				prevValue, prevWord, prevPrevWord = false, "", ""
				i += 2
				continue
			}
			if c == quote {
				quote = 0
				prevValue, prevWord, prevPrevWord = true, "", ""
			}
			i++
			continue
		}
		if c == '\n' {
			line++
			i++
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' {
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
		if c == '/' && (i+1 >= n || src[i+1] != '=') && workbenchSlashStartsRegex(prevValue, prevWord) {
			i = workbenchConsumeRegex(src, i)
			prevValue, prevWord, prevPrevWord = true, "", ""
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			quote = c
			i++
			continue
		}
		if workbenchIdentStart(c) {
			start := i
			i++
			for i < n && workbenchIdentPart(src[i]) {
				i++
			}
			prevPrevWord = prevWord
			prevWord = src[start:i]
			prevValue = !workbenchRegexKeyword(prevWord)
			continue
		}
		if c >= '0' && c <= '9' {
			i++
			for i < n && (workbenchIdentPart(src[i]) || src[i] == '.') {
				i++
			}
			prevValue, prevWord, prevPrevWord = true, "", ""
			continue
		}
		if c == '(' {
			control := workbenchControlParen(prevWord) || (prevWord == "await" && prevPrevWord == "for")
			parens = append(parens, control)
			prevValue, prevWord, prevPrevWord = false, "", ""
			i++
			continue
		}
		if c == ')' {
			control := false
			if len(parens) > 0 {
				control = parens[len(parens)-1]
				parens = parens[:len(parens)-1]
			}
			if control {
				prevValue, prevWord, prevPrevWord = false, "", ""
			} else {
				prevValue, prevWord, prevPrevWord = true, "", ""
			}
			i++
			continue
		}
		if c == ']' {
			prevValue, prevWord, prevPrevWord = true, "", ""
			i++
			continue
		}
		if (c == '+' || c == '-') && i+1 < n && src[i+1] == c {
			i += 2
			continue
		}
		if len(braces) > 0 && c == '{' {
			braces[len(braces)-1]++
			prevValue, prevWord, prevPrevWord = false, "", ""
			i++
			continue
		}
		if len(braces) > 0 && c == '}' {
			braces[len(braces)-1]--
			if braces[len(braces)-1] == 0 {
				braces = braces[:len(braces)-1]
				quote = '`'
			}
			prevValue, prevWord, prevPrevWord = false, "", ""
			i++
			continue
		}
		prevValue, prevWord, prevPrevWord = false, "", ""
		i++
	}
	if commentLine > 0 {
		emit()
	}
	inCode := quote == 0 && commentLine == 0 && !block
	return out, inCode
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
		"if (/[\",\\r\\n]/.test(a)) {}\n" +
		"const slash = /^\\//;\n" +
		"const klass = [/[\"']/];\n" +
		"const quot = /[\"']/;\n" +
		"const div = a / b; // keep division, not regex\n" +
		"// eslint-disable-next-line\n" +
		"/* eslint-disable */\n" +
		"// @ts-ignore\n" +
		"// @ts-expect-error\n" +
		"// @ts-nocheck\n" +
		"/[\",\\r\\n]/\n" +
		"// @ts-ignore\n" +
		"/^\\//\n" +
		"/* eslint-disable */\n" +
		"/[\"'/]/\n" +
		"// @ts-ignore\n" +
		"a / b // @ts-ignore\n" +
		"if (ok) /[\"']/g.test(s); // @ts-ignore\n" +
		"while (ok) /[\"']/.test(s);\n" +
		"// @ts-ignore\n" +
		"for (const x of xs) /[\"']/.test(x); // @ts-ignore\n" +
		"with (obj) /[\"']/.test(s); // @ts-ignore\n" +
		"x satisfies /[\"']/;\n" +
		"// @ts-ignore\n" +
		"(a + b) / c // @ts-ignore\n" +
		"fn(x) / 2 // @ts-ignore\n" +
		"if ((a + b) > 0) /[\"']/.test(s); // @ts-ignore\n" +
		"for await (const x of xs) /[\"']/.test(x); // @ts-ignore\n" +
		"await (a + b) / c // @ts-ignore\n" +
		"for await (const x of (xs)) /[\"']/.test(x); // @ts-ignore\n"
	if err := os.WriteFile(srcPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	violations := workbenchSuppressionViolations("sample.ts", string(got))
	want := []string{
		"sample.ts:11: // eslint-disable-next-line",
		"sample.ts:12: /* eslint-disable */",
		"sample.ts:13: // @ts-ignore",
		"sample.ts:14: // @ts-expect-error",
		"sample.ts:15: // @ts-nocheck",
		"sample.ts:17: // @ts-ignore",
		"sample.ts:19: /* eslint-disable */",
		"sample.ts:21: // @ts-ignore",
		"sample.ts:22: // @ts-ignore",
		"sample.ts:23: // @ts-ignore",
		"sample.ts:25: // @ts-ignore",
		"sample.ts:26: // @ts-ignore",
		"sample.ts:27: // @ts-ignore",
		"sample.ts:29: // @ts-ignore",
		"sample.ts:30: // @ts-ignore",
		"sample.ts:31: // @ts-ignore",
		"sample.ts:32: // @ts-ignore",
		"sample.ts:33: // @ts-ignore",
		"sample.ts:34: // @ts-ignore",
		"sample.ts:35: // @ts-ignore",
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

func TestWorkbenchSuppressionNoBlindSpots(t *testing.T) {
	root := filepath.Join("..", "..", "workbench", "src")
	files := []string{
		"csv.ts",
		"check-fixtures-export-ui.ts",
		"check-fixtures-trade-inspect.ts",
		"earth-texture.ts",
		"check-demo-bundle.ts",
		"load-fixture.ts",
	}
	for _, name := range files {
		src, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(src)
		if got := workbenchSuppressionViolations(name, text+"\n// @ts-ignore\n"); len(got) == 0 {
			t.Fatalf("%s: trailing // @ts-ignore was not detected", name)
		}
		lines := strings.Split(text, "\n")
		for i := range lines {
			prefix := strings.Join(lines[:i+1], "\n")
			if !workbenchScanEndsInCode(prefix) {
				continue
			}
			mutated := prefix + "\n// @ts-ignore\n"
			if i+1 < len(lines) {
				mutated += strings.Join(lines[i+1:], "\n")
			}
			found := false
			for _, v := range workbenchSuppressionViolations(name, mutated) {
				if strings.Contains(v, "@ts-ignore") {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s: // @ts-ignore after line %d was not detected", name, i+1)
			}
		}
	}
}
