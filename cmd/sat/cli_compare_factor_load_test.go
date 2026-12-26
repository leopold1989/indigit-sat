package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareArrayPackingFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-packing-factor.json",
		"--factor", "array_packing_factor",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.packing_factor",
		"changed_inputs: solar_arrays[0].packing_factor solar_arrays[1].packing_factor",
		"derived_factor: array_packing_factor",
		"derived_base: scheme-a",
		"derived_other: scheme-array-packing-factor",
		"derived_source: canonical_bytes",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t34.011407\t-9.717545",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t4.011407\t-9.717545",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t298.993564\t-6.195313",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t298.993564\t-6.195313",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不把发电余量当作热输入",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tpower\t",
		"shared solar-array packing_factor",
		"not a shadowing model",
		"generation leftover is not a heat input",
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

func TestCompareSolarDeclinationFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-solar-declination.json",
		"--factor", "solar_declination",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.solar_declination_rad.value",
		"changed_inputs: assumptions.solar_declination_rad.value",
		"derived_factor: solar_declination",
		"derived_base: scheme-a",
		"derived_other: scheme-solar-declination",
		"derived_source: canonical_bytes",
		"unchanged_quantities: eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.489233\t-1.239718",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.489233\t-1.239718",
		"value\tillumination_sunlit_fraction\t1\tsimulated\t1.000000\t1.000000\t0.000000",
		"value\teclipse_duration_s\ts\tsimulated\t0.000000\t0.000000\t0.000000",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t256.337661\t0.608411",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t260.176601\t265.271286\t5.094685",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不是精密星历，不是带日期的季节模型，也不引入历元",
		"bus_load_w = sunlit_load_w × illumination_sunlit_fraction + eclipse_load_w × (1 - illumination_sunlit_fraction)",
		"scientific_status: unverified",
		"output_marking: simulated",
		"no epoch",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "unchanged_quantities: illumination_sunlit_fraction") || strings.Contains(text, " eclipse_duration_s ") || strings.Contains(text, " orbit_altitude_m ") {
		t.Fatal("差值为 0 的日照分数、地影时长或高度被改写成不变")
	}
}

func TestCompareEclipseLoadFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-b.json",
		"--other", "../../configs/schemes/scheme-eclipse-load.json",
		"--factor", "eclipse_load",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.eclipse_load_w.value",
		"changed_inputs: assumptions.eclipse_load_w.value",
		"derived_base: scheme-b",
		"derived_other: scheme-eclipse-load",
		"derived_source: canonical_bytes",
		"derived_factor: eclipse_load",
		"scientific_status: unverified",
		"output_marking: simulated",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tbattery\t",
		"assumptions.eclipse_load_w",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "ledger\teclipse_load_energy_j") || strings.Contains(text, "ledger\teclipse_energy_margin_j") || strings.Contains(text, "pending") {
		t.Fatal("对照把焦耳项或 pending 印进了账本")
	}
	for _, want := range []string{
		"value\tpower_margin_w\tW\tsimulated\t-19.225324\t-29.891577\t-10.666254",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t40.666254\t10.666254",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t205.973620\t220.639272\t14.665652",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t275.017099\t281.625931\t6.608832",
		"unchanged_quantities: array_generation_w generated_power_w array_temperature_envelope_high_k eclipse_generation_energy_j battery_usable_energy_j",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
}

func TestCompareSunlitLoadFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-b.json",
		"--other", "../../configs/schemes/scheme-sunlit-load.json",
		"--factor", "sunlit_load",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.sunlit_load_w.value",
		"changed_inputs: assumptions.sunlit_load_w.value",
		"derived_factor: sunlit_load",
		"derived_base: scheme-b",
		"derived_other: scheme-sunlit-load",
		"value\tpower_margin_w\tW\tsimulated\t-19.225324\t-38.559070\t-19.333746",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t49.333746\t19.333746",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t61877.410238\t61877.410238\t0.000000",
		"unchanged_quantities: array_generation_w generated_power_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_high_k",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
}

func TestMismatchedBusLoadRecordIsRejected(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	bad := bytes.Replace(raw, []byte(`"sunlit_load_w"`), []byte(`"bus_load_w": {"value": 31, "unit": "W", "source": "simulated"}, "sunlit_load_w"`), 1)
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	out := filepath.Join(dir, "out.txt")
	if err := os.WriteFile(path, bad, 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"run", "--scheme", path, "--out", out}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("不一致的 bus_load_w 不应发表\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "合成不一致") {
		t.Fatalf("stderr = %s", stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("拒绝后仍写出了运行文本")
	}
}

func TestEclipseLoadFactorRejectsZeroEclipse(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-eclipse-load.json",
		"--factor", "eclipse_load",
	}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("地影时长为 0 时不应发表对照\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "地影时长必须大于 0") {
		t.Fatalf("stderr = %s", stderr.String())
	}
}

func TestFailedCompareDoesNotReplaceOutput(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	out := filepath.Join(dir, "compare.txt")
	if err := os.WriteFile(bad, bytes.Replace(raw, []byte(`"unit": "m"`), []byte(`"unit": "km"`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"compare", "--a", bad, "--b", "../../configs/schemes/scheme-b.json", "--out", out}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("错误单位的对照应失败")
	}
	if stdout.Len() != 0 {
		t.Fatalf("失败时不应有 stdout: %s", stdout.String())
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "kept" {
		t.Fatalf("失败对照改写了已有输出: %s", got)
	}
	if temps := leftoverTemps(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}

func TestUnknownFactorWritesNothing(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "factor.txt")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-b.json",
		"--factor", "both",
		"--out", out,
	}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("未授权参数应失败")
	}
	if stdout.Len() != 0 {
		t.Fatalf("失败时不应有 stdout: %s", stdout.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("失败的单因素对照不应写出文件")
	}
	if temps := leftoverTemps(t, dir); len(temps) != 0 {
		t.Fatalf("留下临时文件 %v", temps)
	}
}
