package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareCLIMarksSimulated(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"indigit-sat compare",
		"scientific_status: unverified",
		"output_marking: simulated",
		"node_kind: ltan",
		"beta_mapping: ltan",
		"difference_class: scheme",
		"shared_sample_times: psi",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tenvironment\t",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"nodal_local_time_h\th\tltan\t",
		"scheme-a",
		"scheme-b",
		"simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatalf("对照输出不应再含 pending\n%s", text)
	}
}

func TestCompareCLIPresetPairsAndFileMix(t *testing.T) {
	var fileOut, fileErr bytes.Buffer
	if code := Execute([]string{
		"compare",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &fileOut, &fileErr); code != 0 {
		t.Fatalf("文件对照 exit %d\n%s", code, fileErr.String())
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/compare.txt")
	if err != nil {
		t.Fatal(err)
	}
	if fileOut.String() != string(published) {
		t.Fatal("既有 --a/--b 输出应与已发表夹具逐字节一致")
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对预设 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if stdout.String() != fileOut.String() {
		t.Fatal("预设 scheme-a 对 scheme-b 应与既有 --a/--b 文件对照逐字节一致")
	}
	text := stdout.String()
	for _, want := range []string{
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"simulated",
		"unverified",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设对照缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare",
		"--a-preset", "scheme-a",
		"--b", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对文件 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != fileOut.String() {
		t.Fatal("预设对文件应与同一对方案的文件对照逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b-preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("文件对预设 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != fileOut.String() {
		t.Fatal("文件对预设应与同一对方案的文件对照逐字节一致")
	}

	var sixUFile, sixUFileErr bytes.Buffer
	if code := Execute([]string{
		"compare",
		"--a", "../../configs/schemes/scheme-6u-dd.json",
		"--b", "../../configs/schemes/scheme-6u-am.json",
	}, &sixUFile, &sixUFileErr); code != 0 {
		t.Fatalf("6U 文件对照 exit %d\n%s", code, sixUFileErr.String())
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare",
		"--a-preset", "scheme-6u-dd",
		"--b-preset", "scheme-6u-am",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("6U 预设对照 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != sixUFile.String() {
		t.Fatal("6U 预设对照应与对应文件路径输出逐字节一致")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "preset-compare.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() || stdout.String() != fileOut.String() {
		t.Fatal("预设 --out 文件应与 stdout 及文件对照一致")
	}
}

func TestCompareCLIPresetIndependentOfWorkingDirectory(t *testing.T) {
	var baseline, baselineErr bytes.Buffer
	if code := Execute([]string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
	}, &baseline, &baselineErr); code != 0 {
		t.Fatalf("基线预设对照 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare",
		"--a-preset", "scheme-a",
		"--b-preset", "scheme-b",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录预设对照 exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baseline.String() {
		t.Fatal("跨工作目录预设对照应与原工作目录逐字节一致")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"compare",
		"--a-preset", "scheme-6u-dd",
		"--b-preset", "scheme-6u-am",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨工作目录 6U 预设对照 exit %d\n%s", code, stderr.String())
	}
}

func TestCompareCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"compare", "--a", "../../configs/schemes/scheme-a.json", "--a-preset", "scheme-a", "--b", "../../configs/schemes/scheme-b.json", "--out", out},
		{"compare", "--a", "../../configs/schemes/scheme-a.json", "--b", "../../configs/schemes/scheme-b.json", "--b-preset", "scheme-b", "--out", out},
		{"compare", "--a-preset", "scheme-a", "--out", out},
		{"compare", "--b-preset", "scheme-b", "--out", out},
		{"compare", "--a-preset", "scheme-unknown", "--b-preset", "scheme-a", "--out", out},
		{"compare", "--a-preset", "a", "--b-preset", "scheme-b", "--out", out},
		{"compare", "--a-preset", "", "--b-preset", "scheme-b", "--out", out},
		{"compare", "--a-preset", "scheme-a", "--b-preset", "scheme-b", "extra", "--out", out},
	}
	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		code := Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%v 应退出 2，code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%v 失败时不应写出 --out", args)
		}
	}

	var helpOut, helpErr bytes.Buffer
	code := Execute([]string{"compare", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("--help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--a-preset") || !strings.Contains(helpOut.String(), "--b-preset") {
		t.Fatalf("--help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestCompareArraySolarAbsorptance(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-solar-absorptance.json",
		"--factor", "array_solar_absorptance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.solar_absorptance",
		"changed_inputs: solar_arrays[0].solar_absorptance solar_arrays[1].solar_absorptance",
		"derived_factor: array_solar_absorptance",
		"derived_base: scheme-a",
		"derived_other: scheme-array-solar-absorptance",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t13.728951\t0.000000",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t276.589009\t-28.599867",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t276.589009\t-28.599867",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tthermal\t",
		"array_solar_absorptance changes only the shared solar-array solar_absorptance",
		"does not enter electrical generation",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatal("对照把 pending 印进了输出")
	}
}

func TestCompareArraySubstrateSolarAbsorptance(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-substrate-solar-absorptance.json",
		"--factor", "array_substrate_solar_absorptance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.substrate_solar_absorptance",
		"changed_inputs: solar_arrays[0].substrate_solar_absorptance solar_arrays[1].substrate_solar_absorptance",
		"derived_factor: array_substrate_solar_absorptance",
		"derived_base: scheme-a",
		"derived_other: scheme-array-substrate-solar-absorptance",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t13.728951\t0.000000",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t311.167843\t5.978967",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t311.167843\t5.978967",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tthermal\t",
		"array_substrate_solar_absorptance changes only that shared substrate_solar_absorptance",
		"does not enter electrical generation",
		"not a scientifically accepted input",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "unchanged_quantities:") {
			continue
		}
		for _, forbidden := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
			if strings.Contains(line, forbidden) {
				t.Fatalf("差值为 0 的量被改写成不变: %s", line)
			}
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatal("对照把 pending 印进了输出")
	}
}
