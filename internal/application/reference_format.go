package application

import (
	"fmt"
	"strconv"
	"strings"
)

func formatEclipseReference(result Result, item refCase, differences []string, fixtureSHA string) string {
	published, ok := markedByName(result.Values, "eclipse_duration_s")
	if !ok {
		published = 0
	}
	diff := item.ReferenceEclipseDurationS - published
	var b strings.Builder
	fmt.Fprintf(&b, "indigit-sat reference-eclipse\n")
	fmt.Fprintf(&b, "role: reference_only\n")
	fmt.Fprintf(&b, "authority: published_cylindrical_umbra\n")
	fmt.Fprintf(&b, "replaces_published_output: false\n")
	fmt.Fprintf(&b, "scientific_status: %s\n", result.ScientificStatus)
	fmt.Fprintf(&b, "output_marking: %s\n", result.OutputMarking)
	fmt.Fprintf(&b, "tool: orekit\n")
	fmt.Fprintf(&b, "tool_version: 13.1.10\n")
	fmt.Fprintf(&b, "detector: org.orekit.propagation.events.EclipseDetector\n")
	fmt.Fprintf(&b, "detector_mode: withUmbra\n")
	fmt.Fprintf(&b, "reference_shadow: conical_umbra\n")
	fmt.Fprintf(&b, "published_model: cylindrical_umbra\n")
	fmt.Fprintf(&b, "scheme_id: %s\n", result.SchemeID)
	fmt.Fprintf(&b, "frozen_identity: sha256:%s\n", result.FrozenIdentity)
	fmt.Fprintf(&b, "source_sha256: sha256:%s\n", result.SourceSHA256)
	fmt.Fprintf(&b, "reference_fixture_sha256: sha256:%s\n", fixtureSHA)
	fmt.Fprintf(&b, "case_id: %s\n", item.ID)
	fmt.Fprintf(&b, "published_eclipse_duration_s: %s\n", formatSeconds(published))
	fmt.Fprintf(&b, "reference_eclipse_duration_s: %s\n", formatSeconds(item.ReferenceEclipseDurationS))
	fmt.Fprintf(&b, "difference_reference_minus_published_s: %s\n", formatSeconds(diff))
	fmt.Fprintf(&b, "reference_events: %d\n", item.Events)
	fmt.Fprintf(&b, "setup_check_cylindrical_detector_s: %s\n", formatSeconds(item.CylindricalDetectorDurationS))
	fmt.Fprintf(&b, "setup_check_role: not_published\n")
	fmt.Fprintf(&b, "unchanged_quantities: none\n")
	fmt.Fprintf(&b, "illumination_sunlit_fraction: not_rewritten\n")
	fmt.Fprintf(&b, "orbit_altitude_m: not_rewritten\n")
	fmt.Fprintf(&b, "bus_load_w: not_rewritten\n")
	fmt.Fprintf(&b, "energy_ledger: not_rewritten\n")
	fmt.Fprintf(&b, "temperature: not_in_this_report\n")
	for _, line := range differences {
		fmt.Fprintf(&b, "setup_difference: %s\n", line)
	}
	fmt.Fprintf(&b, "note: 差值为 0 也不把 illumination_sunlit_fraction、eclipse_duration_s、orbit_altitude_m 或 bus_load_w 写入 unchanged_quantities。本报告没有温度端。两侧都缺失的温度不写成不变，也不写成 0 K。参考时长不覆盖已发表的圆柱本影、地影焦耳或能量账。这不是阶段 F，也不是飞行预测。\n")
	return b.String()
}

func formatSeconds(value float64) string {
	return strconv.FormatFloat(value, 'f', 6, 64)
}

func markedByName(values []Marked, name string) (float64, bool) {
	for _, row := range values {
		if row.Name == name && row.Present {
			return row.Value, true
		}
	}
	return 0, false
}
