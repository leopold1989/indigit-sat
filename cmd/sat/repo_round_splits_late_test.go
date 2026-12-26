package main

import (
	"os"
	"path/filepath"
	"testing"
)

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

const maxRound70GoSplitSourceLines = 189

const maxRound70WorkbenchSplitSourceLines = 166

func TestRound70StageSplitSourcesPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, rel := range []string{
		"internal/application/scheme_diff.go",
		"internal/application/scheme_diff_format.go",
		"internal/application/scheme_diff_load.go",
		"internal/application/run_accepted.go",
		"internal/application/run_accepted_result.go",
		"internal/application/reference.go",
		"internal/application/reference_format.go",
		"internal/application/reference_validate.go",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound70GoSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第七十轮 Go 拆分文件 %d 行上限", rel, lines, maxRound70GoSplitSourceLines)
		}
	}
	for _, rel := range []string{
		"workbench/src/render-compare.ts",
		"workbench/src/render-compare-key-delta.ts",
		"workbench/src/ui/sweep-trend-chart-model.ts",
		"workbench/src/ui/sweep-trend-chart-model-build.ts",
		"workbench/src/ui/sweep-trend-chart-model-types.ts",
		"workbench/src/gltf-view.ts",
		"workbench/src/gltf-view-mount-load.ts",
		"workbench/src/gltf-view-mount-lifecycle.ts",
	} {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		lines, err := countSourceLines(path)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if lines > maxRound70WorkbenchSplitSourceLines {
			t.Fatalf("%s 有 %d 行，超过第七十轮工作台拆分文件 %d 行上限", rel, lines, maxRound70WorkbenchSplitSourceLines)
		}
	}
}
