package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const maxGoTestSourceLines = 700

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
