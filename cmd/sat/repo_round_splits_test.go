package main

import (
	"os"
	"path/filepath"
	"testing"
)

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
