package main

import (
	"testing"
)

func TestSweepAltitudeCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--format", "csv",
	})
}

func TestSweepPresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--preset", "scheme-6u-dd",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
	})
}

func TestSweepPresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--preset", "scheme-a",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--format", "json",
	})
}

func TestSweepPresetCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--preset", "scheme-a",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--format", "csv",
	})
}

func TestSweepGridMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridE2EArgs("markdown"))
}

func TestSweepGridJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridE2EArgs("json"))
}

func TestSweepGridCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridE2EArgs("csv"))
}

func TestSweepGridPresetMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridPresetE2EArgs("markdown"))
}

func TestSweepGridPresetJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridPresetE2EArgs("json"))
}

func TestSweepGridPresetCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, sweepGridPresetE2EArgs("csv"))
}

func sweepGridE2EArgs(format string) []string {
	return []string{
		"sweep-grid",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "3",
		"--y-param", "ltan_hours",
		"--y-min", "6",
		"--y-max", "10.5",
		"--y-steps", "3",
		"--format", format,
	}
}

func sweepGridPresetE2EArgs(format string) []string {
	return []string{
		"sweep-grid",
		"--preset", "scheme-a",
		"--x-param", "altitude_m",
		"--x-min", "500000",
		"--x-max", "600000",
		"--x-steps", "2",
		"--y-param", "ltan_hours",
		"--y-min", "10",
		"--y-max", "11",
		"--y-steps", "2",
		"--format", format,
	}
}
