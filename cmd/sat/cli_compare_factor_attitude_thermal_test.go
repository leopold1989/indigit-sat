package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCompareAttitudeFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-attitude.json",
		"--factor", "attitude",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.attitude_mode.mode",
		"changed_inputs: assumptions.attitude_mode.mode",
		"derived_factor: attitude",
		"derived_base: scheme-a",
		"derived_other: scheme-attitude",
		"derived_source: canonical_bytes",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tattitude\t",
		"velocity_roll_to_zenith",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
}

func TestCompareArrayPointingFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-pointing.json",
		"--factor", "array_pointing",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.array_pointing.mode",
		"changed_inputs: assumptions.array_pointing.mode",
		"derived_factor: array_pointing",
		"derived_base: scheme-a",
		"derived_other: scheme-array-pointing",
		"derived_source: canonical_bytes",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tarray_pointing\t",
		"sun_facing",
		"body_fixed",
		"shared_sample_times: psi",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatalf("对照把 pending 印进了输出")
	}
}

func TestCompareBatteryUsableFractionFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-b.json",
		"--other", "../../configs/schemes/scheme-battery-usable-fraction.json",
		"--factor", "battery_usable_fraction",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.battery.usable_fraction.value",
		"changed_inputs: assumptions.battery.usable_fraction.value",
		"derived_factor: battery_usable_fraction",
		"derived_base: scheme-b",
		"derived_other: scheme-battery-usable-fraction",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t10.774676\t10.774676\t0.000000",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t-19.225324\t-19.225324\t0.000000",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t205.973620\t205.973620\t0.000000",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t275.017099\t275.017099\t0.000000",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t61877.410238\t61877.410238\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t27000.000000\t-16200.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t-18677.410238\t-34877.410238\t-16200.000000",
		"eclipse_verdict\tscheme_a\tdeficit\tsimulated",
		"eclipse_verdict\tscheme_b\tdeficit\tsimulated",
		"scientific_status: unverified",
		"output_marking: simulated",
		"不是充放电效率",
		"battery_usable_fraction changes only assumptions.battery.usable_fraction.value",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatal("对照把 pending 印进了输出")
	}
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "unchanged_quantities:") {
			continue
		}
		for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
			if strings.Contains(line, banned) {
				t.Fatalf("%s 被写进了不变的量: %s", banned, line)
			}
		}
	}
}

func TestCompareBatteryChargeDischargeEfficiencyFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-battery-charge-discharge-efficiency.json",
		"--factor", "battery_charge_discharge_efficiency",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.battery.charge_discharge_efficiency.value",
		"changed_inputs: assumptions.battery.charge_discharge_efficiency.value",
		"derived_factor: battery_charge_discharge_efficiency",
		"derived_base: scheme-a",
		"derived_other: scheme-battery-charge-discharge-efficiency",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t34560.000000\t-8640.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t34560.000000\t-8640.000000",
		"eclipse_verdict\tscheme_a\tcarries\tsimulated",
		"eclipse_verdict\tscheme_b\tcarries\tsimulated",
		"scientific_status: unverified",
		"output_marking: simulated",
		"合成一个因素",
		"至少 1 J",
		"battery_charge_discharge_efficiency changes only assumptions.battery.charge_discharge_efficiency.value",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "unchanged_quantities:") {
			continue
		}
		for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
			if strings.Contains(line, banned) {
				t.Fatalf("%s 被写进了不变的量: %s", banned, line)
			}
		}
	}
}

func TestCompareBatteryFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-b.json",
		"--other", "../../configs/schemes/scheme-battery.json",
		"--factor", "battery_capacity",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.battery.energy_capacity_j.value",
		"changed_inputs: assumptions.battery.energy_capacity_j.value",
		"derived_factor: battery_capacity",
		"derived_base: scheme-b",
		"derived_other: scheme-battery",
		"derived_source: canonical_bytes",
		"scientific_status: unverified",
		"output_marking: simulated",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\t",
		"eclipse_verdict\tscheme_a\tdeficit\tsimulated",
		"eclipse_verdict\tscheme_b\tcarries\tsimulated",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tbattery\t",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "ledger\teclipse_load_energy_j") || strings.Contains(text, "ledger\teclipse_generation_energy_j") || strings.Contains(text, "ledger\teclipse_energy_margin_j") || strings.Contains(text, "ledger\tbattery_usable_energy_j") || strings.Contains(text, "pending") {
		t.Fatal("对照把焦耳项或 pending 印进了账本")
	}
}

func TestCompareRadiatorFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-radiator.json",
		"--factor", "radiator_area",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: radiators[0].width_m",
		"changed_inputs: radiators[0].width_m",
		"derived_factor: radiator_area",
		"derived_base: scheme-a",
		"derived_other: scheme-radiator",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"差值为 0，不是变化",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tthermal\t",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
		"width_m times height_m",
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

func TestCompareRadiatorEmissivityFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-radiator-emissivity.json",
		"--factor", "radiator_emissivity",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: radiators[0].ir_emissivity",
		"changed_inputs: radiators[0].ir_emissivity",
		"derived_factor: radiator_emissivity",
		"derived_base: scheme-a",
		"derived_other: scheme-radiator-emissivity",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"同时用于该散热面的热辐射和地球红外吸收",
		"净结果",
		"若差值为 0，列在 unchanged_quantities，不是变化",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"domain\tthermal\t",
		"used both for that radiator's heat rejection and for its Earth-infrared absorption",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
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

func TestCompareRadiatorSolarAbsorptanceFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-radiator-solar-absorptance.json",
		"--factor", "radiator_solar_absorptance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: radiators[0].solar_absorptance",
		"changed_inputs: radiators[0].solar_absorptance",
		"derived_factor: radiator_solar_absorptance",
		"derived_base: scheme-a",
		"derived_other: scheme-radiator-solar-absorptance",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j body_temperature_envelope_low_k array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"只缩放该散热面的太阳直射吸收和反照吸收",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"domain\tthermal\t",
		"scales that face's direct solar absorption and its albedo absorption",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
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

func TestCompareAlbedoFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-albedo.json",
		"--factor", "albedo",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.albedo.value",
		"changed_inputs: assumptions.albedo.value",
		"derived_factor: albedo",
		"derived_base: scheme-a",
		"derived_other: scheme-albedo",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"已经缩放进该面所在节点的稳态包络",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"domain\tthermal\t",
		"SAT-REQ-005 albedo changes only assumptions.albedo.value",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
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

func TestCompareEarthIRFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-earth-ir.json",
		"--factor", "earth_ir",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.earth_ir_w_m2.value",
		"changed_inputs: assumptions.earth_ir_w_m2.value",
		"derived_factor: earth_ir",
		"derived_base: scheme-a",
		"derived_other: scheme-earth-ir",
		"derived_source: canonical_bytes",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"已经缩放进该面所在节点的稳态包络",
		"不进入帆板发电",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tbody_temperature_envelope_low_k\tK\tthermal\tnot_in_power_total\t",
		"ledger\tbody_temperature_envelope_high_k\tK\tthermal\tnot_in_power_total\t",
		"domain\tthermal\t",
		"SAT-REQ-005 earth_ir changes only assumptions.earth_ir_w_m2.value",
		"circular SSO approximation",
		"no epoch",
		"assumed nadir_body_axes",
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
