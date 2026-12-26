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

func TestRound47StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"cmd/sat/main.go",
		"cmd/sat/flags.go",
		"cmd/sat/flags_sources.go",
		"cmd/sat/cmd_scheme.go",
		"cmd/sat/cmd_trade_pack.go",
		"cmd/sat/cmd_analysis.go",
		"cmd/sat/cmd_run.go",
		"cmd/sat/cmd_export.go",
		"cmd/sat/cmd_common.go",
		"internal/application/compare.go",
		"internal/application/compare_classify.go",
		"internal/application/compare_inputs.go",
		"internal/application/compare_zip.go",
		"internal/application/compare_report.go",
		"internal/application/compare_report_sweep.go",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
	}
}

const maxRound48SplitSourceLines = 350

func TestRound48StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"internal/application/trade_pack.go",
		"internal/application/trade_pack_spec.go",
		"internal/application/trade_pack_build.go",
		"internal/application/trade_pack_assemble.go",
		"internal/models/imaging/build.go",
		"internal/models/imaging/types.go",
		"internal/models/imaging/sample.go",
		"internal/models/imaging/visuals.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound48SplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第四十八轮拆分文件 %d 行上限", rel, lines, maxRound48SplitSourceLines)
		}
	}
}

const maxRound49SplitSourceLines = 700

func TestRound49StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/render-audit-shared.ts",
		"workbench/src/render-cases-view.ts",
		"workbench/src/render-factors-view.ts",
		"workbench/src/main-exports.ts",
		"workbench/src/main-secondary-loaders.ts",
		"workbench/src/access-view-math.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound49SplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第四十九轮拆分文件 %d 行上限", rel, lines, maxRound49SplitSourceLines)
		}
	}
}

const maxRound50WorkbenchSplitSourceLines = 450

const maxRound50CoreValidateSplitSourceLines = 260

func TestRound50StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/ui/conductance-network-export-parse.ts",
		"workbench/src/ui/conductance-network-export.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound50WorkbenchSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十轮工作台拆分文件 %d 行上限", rel, lines, maxRound50WorkbenchSplitSourceLines)
		}
	}
	for _, rel := range []string{
		"internal/core/validate.go",
		"internal/core/validate_assumptions.go",
		"internal/core/validate_primitives.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound50CoreValidateSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十轮方案校验拆分文件 %d 行上限", rel, lines, maxRound50CoreValidateSplitSourceLines)
		}
	}
}

const maxRound51CompareSplitSourceLines = 400

const maxRound51ExportSplitSourceLines = 360

func TestRound51StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/render-compare.ts",
		"workbench/src/render-compare-lead.ts",
		"workbench/src/render-compare-input-diff.ts",
		"workbench/src/render-compare-scan.ts",
		"workbench/src/render-compare-batch.ts",
		"workbench/src/render-compare-batch-table.ts",
		"workbench/src/render-compare-batch-pair.ts",
		"workbench/src/render-compare-batch-logic.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound51CompareSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十一轮对照拆分文件 %d 行上限", rel, lines, maxRound51CompareSplitSourceLines)
		}
	}
	for _, rel := range []string{
		"workbench/src/ui/validation-export-parse.ts",
		"workbench/src/ui/validation-export.ts",
		"workbench/src/ui/isl-export-parse.ts",
		"workbench/src/ui/isl-export.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound51ExportSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十一轮导出拆分文件 %d 行上限", rel, lines, maxRound51ExportSplitSourceLines)
		}
	}
}

const maxRound52SplitSourceLines = 360

func TestRound52StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/render-secondary.ts",
		"workbench/src/render-secondary-launch.ts",
		"workbench/src/render-secondary-coverage.ts",
		"workbench/src/render-secondary-isl.ts",
		"workbench/src/render-secondary-validation.ts",
		"workbench/src/render-secondary-network.ts",
		"workbench/src/render-secondary-shared.ts",
		"workbench/src/render-detail-views.ts",
		"workbench/src/render-detail-geometry.ts",
		"workbench/src/render-detail-basis.ts",
		"workbench/src/render-detail-imaging.ts",
		"workbench/src/render-detail-schemes.ts",
		"workbench/src/render-detail-chrome.ts",
		"workbench/src/ui/sweep-trend-chart-model.ts",
		"workbench/src/ui/sweep-trend-chart.ts",
		"workbench/src/ui/access-export-parse.ts",
		"workbench/src/ui/access-export.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound52SplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十二轮拆分文件 %d 行上限", rel, lines, maxRound52SplitSourceLines)
		}
	}
}

const maxRound53GoSplitSourceLines = 350

const maxRound53WorkbenchSplitSourceLines = 360

func TestRound53StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"internal/application/cases.go",
		"internal/application/cases_apply.go",
		"internal/application/cases_publish.go",
		"internal/application/run.go",
		"internal/application/run_accepted.go",
		"internal/application/run_refine.go",
		"internal/application/run_sources.go",
		"internal/application/doctor.go",
		"internal/application/doctor_checks.go",
		"internal/application/doctor_format.go",
		"internal/application/doctor_dist.go",
		"internal/application/doctor_dist_helpers.go",
		"internal/application/doctor_pack.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound53GoSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十三轮 Go 拆分文件 %d 行上限", rel, lines, maxRound53GoSplitSourceLines)
		}
	}
	for _, rel := range []string{
		"workbench/src/main.ts",
		"workbench/src/main-view-state.ts",
		"workbench/src/main-three-viewports.ts",
		"workbench/src/gltf-view.ts",
		"workbench/src/gltf-view-scene.ts",
		"workbench/src/gltf-view-status.ts",
		"workbench/src/provenance.ts",
		"workbench/src/provenance-parse.ts",
		"workbench/src/access-view.ts",
		"workbench/src/access-view-scene.ts",
		"workbench/src/access-view-playback.ts",
		"workbench/src/access-view-math.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound53WorkbenchSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十三轮工作台拆分文件 %d 行上限", rel, lines, maxRound53WorkbenchSplitSourceLines)
		}
	}
}

const maxRound54SplitSourceLines = 320

const maxRound56FixtureModuleLines = 600

const maxRound56SplitSourceLines = 300

func TestRound56StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"workbench/src/check-fixtures.ts",
		"workbench/src/check-fixtures-shared.ts",
		"workbench/src/check-fixtures-batch-sweep.ts",
		"workbench/src/check-fixtures-compare-main.ts",
		"workbench/src/check-fixtures-earth-schematic.ts",
		"workbench/src/check-fixtures-export-files.ts",
		"workbench/src/check-fixtures-export-ui.ts",
		"workbench/src/check-fixtures-factors-orbit.ts",
		"workbench/src/check-fixtures-factors-power.ts",
		"workbench/src/check-fixtures-factors-thermal.ts",
		"workbench/src/check-fixtures-named-cases.ts",
		"workbench/src/check-fixtures-partition.ts",
		"workbench/src/check-fixtures-provenance.ts",
		"workbench/src/check-fixtures-reports.ts",
		"workbench/src/check-fixtures-trade-inspect.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound56FixtureModuleLines {
			t.Fatalf("%s 有 %d 行，超过第五十六轮夹具模块 %d 行上限", rel, lines, maxRound56FixtureModuleLines)
		}
	}
	for _, rel := range []string{
		"cmd/sat/flags_resolve.go",
		"internal/application/factor_derive.go",
		"internal/application/factor_moves.go",
		"internal/application/scheme_summary_fields.go",
		"internal/application/sweep_grid_format.go",
		"internal/application/trade_pack_diff_format.go",
		"internal/application/trade_pack_diff_load.go",
		"internal/models/power/power_shared.go",
		"workbench/src/parse-access-types.ts",
		"workbench/src/parse-access-nodes.ts",
		"workbench/src/parse-access.ts",
		"workbench/src/types-compare.ts",
		"workbench/src/types-fixture.ts",
		"workbench/src/types-reports.ts",
		"workbench/src/types.ts",
		"workbench/src/render-audit-cells.ts",
		"workbench/src/render-audit-tables.ts",
		"workbench/src/render-audit-partitions.ts",
		"workbench/src/render-audit-scroll.ts",
		"workbench/src/render-audit.ts",
		"workbench/src/render-factors-keyboard.ts",
		"workbench/src/render-factors-panel.ts",
		"workbench/src/render-factors-section.ts",
		"workbench/src/render-factors-view.ts",
		"workbench/src/ui/conductance-network-export-types.ts",
		"workbench/src/ui/conductance-network-export-record.ts",
		"workbench/src/ui/conductance-network-export-normalize.ts",
		"workbench/src/ui/conductance-network-export-parse.ts",
		"workbench/src/render-view-types.ts",
		"workbench/src/render-view.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound56SplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十六轮 Stage 2/3 拆分文件 %d 行上限", rel, lines, maxRound56SplitSourceLines)
		}
	}
}

const maxRound57SplitSourceLines = 260

func TestRound57StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"internal/application/sweep.go",
		"internal/application/sweep_metrics.go",
		"internal/application/sweep_format.go",
		"internal/application/report_common.go",
		"internal/application/report_published.go",
		"internal/application/validate_scheme.go",
		"internal/application/validate_scheme_format.go",
		"internal/application/validate_scheme_diagnose.go",
		"cmd/sat/cmd_export.go",
		"cmd/sat/cmd_export_sources.go",
		"internal/models/geometry/geometry.go",
		"internal/models/geometry/geometry_mesh.go",
		"internal/application/init_scheme.go",
		"internal/application/init_scheme_json.go",
		"internal/application/compare_inputs.go",
		"internal/application/compare_unchanged.go",
		"workbench/src/parse-compare.ts",
		"workbench/src/parse-compare-rows.ts",
		"workbench/src/ui/validation-export.ts",
		"workbench/src/ui/validation-export-markdown.ts",
		"workbench/src/ui/validation-export-csv.ts",
		"workbench/src/ui/isl-export.ts",
		"workbench/src/ui/isl-export-markdown.ts",
		"workbench/src/gltf-view.ts",
		"workbench/src/gltf-view-highlight.ts",
		"workbench/src/gltf-view-keys.ts",
		"workbench/src/ui/sweep-trend-chart-model.ts",
		"workbench/src/ui/sweep-trend-chart-axes.ts",
		"workbench/src/ui/conductance-network-export.ts",
		"workbench/src/ui/conductance-network-export-markdown.ts",
		"workbench/src/ui/scheme-input-diff.ts",
		"workbench/src/ui/scheme-input-diff-fields.ts",
		"workbench/src/trade-inspect.ts",
		"workbench/src/trade-inspect-facts.ts",
		"workbench/src/provenance.ts",
		"workbench/src/provenance-geometry.ts",
		"workbench/src/sweep-grid-export.ts",
		"workbench/src/sweep-grid-matrix.ts",
		"workbench/src/sweep-grid-metrics.ts",
		"workbench/src/render-compare-sweep-grid.ts",
		"workbench/src/render-compare-sweep-grid-table.ts",
		"workbench/src/ui/access-export-parse.ts",
		"workbench/src/ui/access-export-parse-fields.ts",
		"workbench/src/main.ts",
		"workbench/src/main-audit-loaders.ts",
		"workbench/src/access-view.ts",
		"workbench/src/access-view-keys.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound57SplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十七轮 Stage 1/2 拆分文件 %d 行上限", rel, lines, maxRound57SplitSourceLines)
		}
	}
}

func TestRound54StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"cmd/sat/cmd_analysis.go",
		"cmd/sat/cmd_analysis_sweep.go",
		"cmd/sat/cmd_analysis_batch.go",
		"internal/adapters/gltf/gltf.go",
		"internal/adapters/gltf/gltf_mesh.go",
		"internal/adapters/gltf/gltf_encode.go",
		"internal/application/report.go",
		"internal/application/report_format.go",
		"internal/application/trade_pack_verify.go",
		"internal/application/trade_pack_verify_checks.go",
		"internal/application/trade_pack_verify_format.go",
		"workbench/src/ui/geometry-export-parse.ts",
		"workbench/src/ui/geometry-export.ts",
		"workbench/src/ui/coverage-export-parse.ts",
		"workbench/src/ui/coverage-export.ts",
		"workbench/src/ui/cases-export-parse.ts",
		"workbench/src/ui/cases-export.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound54SplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第五十四轮拆分文件 %d 行上限", rel, lines, maxRound54SplitSourceLines)
		}
	}
}

const maxRound69GoSplitSourceLines = 208

const maxRound69WorkbenchSplitSourceLines = 201

func TestRound69StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"internal/application/sweep_grid.go",
		"internal/application/sweep_grid_axis.go",
		"internal/application/sweep_grid_validate.go",
		"internal/application/trade_pack_spec.go",
		"internal/application/trade_pack_spec_artifacts.go",
		"internal/models/ledger/ledger.go",
		"internal/models/ledger/ledger_audit.go",
		"internal/models/ledger/ledger_compose.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound69GoSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第六十九轮 Go 拆分文件 %d 行上限", rel, lines, maxRound69GoSplitSourceLines)
		}
	}
	for _, rel := range []string{
		"workbench/src/render-compare-sweep.ts",
		"workbench/src/render-compare-sweep-table.ts",
		"workbench/src/ui/geometry-export.ts",
		"workbench/src/ui/geometry-export-markdown.ts",
		"workbench/src/ui/access-export-parse.ts",
		"workbench/src/ui/access-export-parse-value.ts",
		"workbench/src/ui/access-export-parse-csv.ts",
		"workbench/src/ui/access-export-parse-constants.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound69WorkbenchSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第六十九轮工作台拆分文件 %d 行上限", rel, lines, maxRound69WorkbenchSplitSourceLines)
		}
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
