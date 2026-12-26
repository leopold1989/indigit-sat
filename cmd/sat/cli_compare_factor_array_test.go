package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCompareArrayAreaFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-area.json",
		"--factor", "array_area",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.width_m",
		"changed_inputs: solar_arrays[0].width_m solar_arrays[1].width_m",
		"derived_factor: array_area",
		"derived_base: scheme-a",
		"derived_other: scheme-array-area",
		"derived_source: canonical_bytes",
		"scientific_status: unverified",
		"output_marking: simulated",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\t",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\t",
		"domain\tpower\t",
		"width_m times height_m",
		"authorized geometric size for generation",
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

func TestCompareArrayCellEfficiencyFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-cell-efficiency.json",
		"--factor", "array_cell_efficiency",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.cell_efficiency",
		"changed_inputs: solar_arrays[0].cell_efficiency solar_arrays[1].cell_efficiency",
		"derived_factor: array_cell_efficiency",
		"derived_base: scheme-a",
		"derived_other: scheme-array-cell-efficiency",
		"derived_source: canonical_bytes",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t58.305268\t14.576317",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t28.305268\t14.576317",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t294.438079\t-10.750798",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t294.438079\t-10.750798",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"不把发电余量当作热输入",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tpower\t",
		"shared solar-array cell_efficiency",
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

func TestCompareArrayEfficiencyTemperatureCoeffFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-efficiency-temperature-coeff.json",
		"--factor", "array_efficiency_temperature_coeff",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: solar_arrays.efficiency_temperature_coeff_per_k",
		"changed_inputs: solar_arrays[0].efficiency_temperature_coeff_per_k solar_arrays[1].efficiency_temperature_coeff_per_k",
		"derived_factor: array_efficiency_temperature_coeff",
		"derived_base: scheme-a",
		"derived_other: scheme-array-efficiency-temperature-coeff",
		"derived_source: canonical_bytes",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.594431\t-1.134521",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.594431\t-1.134521",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"eclipse_energy\teclipse_load_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.eclipse_load_w\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\teclipse_generation_energy_j\tJ\teclipse_joule\tnot_in_power_total\tsolar_arrays\tsimulated\t0.000000\t0.000000\t0.000000",
		"eclipse_energy\tbattery_usable_energy_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"eclipse_energy\teclipse_energy_margin_j\tJ\teclipse_joule\tnot_in_power_total\tassumptions.battery\tsimulated\t43200.000000\t43200.000000\t0.000000",
		"一次电修正",
		"不是 DET",
		"不把修正写成 0 K",
		"偏陡的假定灵敏度",
		"不是可靠的冷况增益",
		"first-order form intended near 300 K",
		"steep silicon-like what-if",
		"scientific_status: unverified",
		"output_marking: simulated",
		"domain\tpower\t",
		"efficiency_temperature_coeff_per_k",
		"not a DET voltage model",
		"shared_sample_times: psi",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "unchanged_quantities:") && strings.Contains(line, banned) {
				t.Fatalf("%s 被写成不变: %s", banned, line)
			}
		}
	}
	if strings.Contains(text, "pending") {
		t.Fatal("对照把 pending 印进了输出")
	}
}

func TestCompareLineLossFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-line-loss.json",
		"--factor", "line_loss",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.line_loss_fraction",
		"changed_inputs: assumptions.line_loss_fraction",
		"derived_factor: line_loss",
		"derived_base: scheme-a",
		"derived_other: scheme-line-loss",
		"derived_source: canonical_bytes",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t41.542504\t-2.186448",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t11.542504\t-2.186448",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t255.729250\t0.000000",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"不是入射角",
		"不是寿命末期",
		"不是设计裕度",
		"不抄讲义里的百分数",
		"line_loss_fraction",
		"not an incidence modifier",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
}

func TestCompareIAMFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-iam.json",
		"--factor", "iam",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.iam_b0",
		"changed_inputs: assumptions.iam_b0",
		"derived_factor: iam",
		"derived_base: scheme-a",
		"derived_other: scheme-iam",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.626605\t-1.102346",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.626605\t-1.102346",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t303.247076\t-1.941801",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t303.247076\t-1.941801",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t255.729250\t0.000000",
		"不是寿命末期",
		"不是设计裕度",
		"不抄讲义里的百分数",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "unchanged_quantities:") {
			for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "array_temperature_envelope"} {
				if strings.Contains(line, banned) {
					t.Fatalf("%s 被写成不变: %s", banned, line)
				}
			}
		}
	}
}

func TestCompareEOLFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-eol.json",
		"--factor", "eol",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.eol_degradation",
		"changed_inputs: assumptions.eol_degradation",
		"derived_factor: eol",
		"derived_base: scheme-a",
		"derived_other: scheme-eol",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.417083\t-1.311869",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.417083\t-1.311869",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t306.102402\t0.913525",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t306.102402\t0.913525",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t255.729250\t0.000000",
		"不是入射角",
		"不是设计裕度",
		"不是讲义里的剩余 93%",
		"eol_degradation",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "unchanged_quantities:") {
			for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "array_temperature_envelope"} {
				if strings.Contains(line, banned) {
					t.Fatalf("%s 被写成不变: %s", banned, line)
				}
			}
		}
	}
}

func TestCompareDesignMarginFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-design-margin.json",
		"--factor", "design_margin",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.design_margin_fraction",
		"changed_inputs: assumptions.design_margin_fraction",
		"derived_factor: design_margin",
		"derived_base: scheme-a",
		"derived_other: scheme-design-margin",
		"derived_source: canonical_bytes",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: body_temperature_envelope_low_k body_temperature_envelope_high_k array_temperature_envelope_low_k array_temperature_envelope_high_k eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t42.417083\t-1.311869",
		"ledger\tpower_margin_w\tW\tsystem_total\tsum_of_power_ports\tledger\tsimulated\t13.728951\t12.417083\t-1.311869",
		"auxiliary\tbus_load_w\tW\tsimulated\t30.000000\t30.000000\t0.000000",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t255.729250\t0.000000",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"规划降额",
		"不抄讲义里的百分数",
		"design_margin_fraction",
		"planning contingency",
		"not written into this residual",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w"} {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "unchanged_quantities:") && strings.Contains(line, banned) {
				t.Fatalf("%s 被写成不变: %s", banned, line)
			}
		}
	}
}

func TestCompareBodyRadiatorConductanceFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-body-radiator-conductance.json",
		"--factor", "body_radiator_conductance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.body_radiator_conductance_w_per_k",
		"changed_inputs: assumptions.body_radiator_conductance_w_per_k",
		"derived_factor: body_radiator_conductance",
		"derived_base: scheme-a",
		"derived_other: scheme-body-radiator-conductance",
		"derived_source: canonical_bytes",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j array_temperature_envelope_low_k array_temperature_envelope_high_k",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t270.487378\t14.758128",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t260.176601\t273.683286\t13.506685",
		"value\tradiator_temperature_envelope_low_k\tK\tsimulated\tmissing\t239.022987\tmissing",
		"value\tradiator_temperature_envelope_high_k\tK\tsimulated\tmissing\t245.363470\tmissing",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t305.188877\t0.000000",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"radiator_node",
		"assumed",
		"不是 Thermal Desktop",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "unchanged_quantities:") {
			for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "radiator_temperature_envelope", "body_temperature_envelope"} {
				if strings.Contains(line, banned) {
					t.Fatalf("%s 被写成不变: %s", banned, line)
				}
			}
		}
	}
}

func TestCompareArrayBodyConductanceFactor(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"compare-factor",
		"--base", "../../configs/schemes/scheme-a.json",
		"--other", "../../configs/schemes/scheme-array-body-conductance.json",
		"--factor", "array_body_conductance",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"difference_class: single_factor",
		"single_factor: assumptions.array_body_conductance_w_per_k",
		"changed_inputs: assumptions.array_body_conductance_w_per_k",
		"derived_factor: array_body_conductance",
		"derived_base: scheme-a",
		"derived_other: scheme-array-body-conductance",
		"derived_source: canonical_bytes",
		"scheme_a.frozen_identity: sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"unchanged_quantities: array_generation_w generated_power_w power_margin_w eclipse_load_energy_j eclipse_generation_energy_j battery_usable_energy_j eclipse_energy_margin_j",
		"value\tbody_temperature_envelope_low_k\tK\tsimulated\t255.729250\t257.204205\t1.474955",
		"value\tbody_temperature_envelope_high_k\tK\tsimulated\t260.176601\t261.454796\t1.278196",
		"value\tarray_temperature_envelope_low_k\tK\tsimulated\t305.188877\t303.762947\t-1.425930",
		"value\tarray_temperature_envelope_high_k\tK\tsimulated\t305.188877\t303.890047\t-1.298830",
		"ledger\tarray_generation_w\tW\tpower_port\tpositive_supply\tsolar_arrays\tsimulated\t43.728951\t43.728951\t0.000000",
		"Q = G (T_array - T_body)",
		"0.0063",
		"偏陡的假定 what-if",
		"不是 DET",
		"不是可靠的冷况预测",
		"不是 Thermal Desktop",
		"scientific_status: unverified",
		"output_marking: simulated",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "unchanged_quantities:") {
			for _, banned := range []string{"illumination_sunlit_fraction", "eclipse_duration_s", "orbit_altitude_m", "bus_load_w", "radiator_temperature_envelope", "body_temperature_envelope", "array_temperature_envelope"} {
				if strings.Contains(line, banned) {
					t.Fatalf("%s 被写成不变: %s", banned, line)
				}
			}
		}
		if strings.Contains(line, "radiator_temperature_envelope") {
			t.Fatalf("这一因素不应拆出散热节点: %s", line)
		}
	}
}
