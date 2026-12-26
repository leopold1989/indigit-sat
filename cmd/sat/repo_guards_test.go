package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSweepCommonAndRenderCompareSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"internal/application/sweep_common.go",
		"internal/application/sweep_common_test.go",
		"internal/application/trade_pack_common.go",
		"internal/application/trade_pack_common_test.go",
		"internal/application/factor_paths.go",
		"internal/application/factor_checks.go",
		"internal/application/factor_optics.go",
		"internal/application/factor_geometry.go",
		"internal/application/factor_orbit.go",
		"internal/application/factor_power.go",
		"internal/application/factor_paths_checks_test.go",
		"internal/application/compare_classify.go",
		"internal/application/compare_inputs.go",
		"internal/application/compare_zip.go",
		"internal/application/compare_report_sweep.go",
		"internal/application/compare_split_test.go",
		"cmd/sat/cmd_scheme.go",
		"cmd/sat/cmd_trade_pack.go",
		"cmd/sat/cmd_analysis.go",
		"cmd/sat/cmd_run.go",
		"cmd/sat/cmd_export.go",
		"cmd/sat/cmd_common.go",
		"cmd/sat/flags_sources.go",
		"workbench/src/render.ts",
		"workbench/src/render-view.ts",
		"workbench/src/render-tree.ts",
		"workbench/src/render-header.ts",
		"workbench/src/render-types.ts",
		"workbench/src/render-nodes.ts",
		"workbench/src/render-compare.ts",
		"workbench/src/render-compare-lead.ts",
		"workbench/src/render-compare-input-diff.ts",
		"workbench/src/render-compare-scan.ts",
		"workbench/src/render-compare-batch.ts",
		"workbench/src/render-compare-batch-table.ts",
		"workbench/src/render-compare-batch-pair.ts",
		"workbench/src/render-compare-batch-logic.ts",
		"workbench/src/render-compare-sweep.ts",
		"workbench/src/render-compare-sweep-grid.ts",
		"workbench/src/render-compare-shared.ts",
		"workbench/src/render-branch.ts",
		"workbench/src/render-branch-audit.ts",
		"workbench/src/render-branch-detail.ts",
		"workbench/src/render-branch-secondary.ts",
		"workbench/src/render-branch-compare.ts",
		"workbench/src/render-branch-shared.ts",
		"workbench/src/render-branch-types.ts",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
	}
}

const maxNonTestSourceLines = 270

func TestApplicationAndWorkbenchNonTestSourcesUnderLineLimit(t *testing.T) {
	root := filepath.Join("..", "..")
	dirs := []struct {
		dir    string
		suffix string
		skip   func(string) bool
	}{
		{
			dir:    "cmd",
			suffix: ".go",
			skip:   func(name string) bool { return strings.HasSuffix(name, "_test.go") },
		},
		{
			dir:    "internal",
			suffix: ".go",
			skip:   func(name string) bool { return strings.HasSuffix(name, "_test.go") },
		},
		{
			dir:    "workbench/src",
			suffix: ".ts",
			skip: func(name string) bool {
				return strings.HasSuffix(name, "_test.ts") || strings.HasPrefix(name, "check-")
			},
		},
	}
	for _, spec := range dirs {
		spec := spec
		t.Run(spec.dir, func(t *testing.T) {
			err := filepath.WalkDir(filepath.Join(root, spec.dir), func(path string, d os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					return nil
				}
				base := filepath.Base(path)
				if !strings.HasSuffix(base, spec.suffix) || spec.skip(base) {
					return nil
				}
				lines, err := countSourceLines(path)
				if err != nil {
					return err
				}
				if lines > maxNonTestSourceLines {
					t.Fatalf("%s 有 %d 行，超过 %d 行上限", path, lines, maxNonTestSourceLines)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func countSourceLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n++
	}
	if err := sc.Err(); err != nil {
		return 0, err
	}
	return n, nil
}
