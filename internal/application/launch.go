package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// FormatLaunchConstraint 打印方案已经携带的发射约束，以及入轨假定相对方案轨道的一致性结论。
// 它不调用能量账，不改写轨道高度或 LTAN，也不新增授权因素。
func FormatLaunchConstraint(s core.Scheme, sourceSHA256 string) (string, error) {
	if err := requireSourceSHA256(sourceSHA256); err != nil {
		return "", err
	}
	if err := core.Validate(s); err != nil {
		return "", err
	}
	if s.Launch == nil {
		return "", &core.InputError{Path: "launch", Reason: "方案没有已发表的发射约束"}
	}
	identity, _, err := core.Identity(s)
	if err != nil {
		return "", err
	}
	altitudeAgreement, ltanAgreement, verdict, disagreement := injectionConsistency(s)
	launch := s.Launch
	var b strings.Builder
	fmt.Fprintf(&b, "indigit-sat launch-constraint\n")
	fmt.Fprintf(&b, "role: design_constraint\n")
	fmt.Fprintf(&b, "scientific_status: %s\n", s.ScientificStatus)
	fmt.Fprintf(&b, "output_marking: %s\n", s.OutputMarking)
	fmt.Fprintf(&b, "scheme_id: %s\n", s.ID)
	fmt.Fprintf(&b, "frozen_identity: sha256:%s\n", identity)
	fmt.Fprintf(&b, "source_sha256: sha256:%s\n", sourceSHA256)
	fmt.Fprintf(&b, "mass_kg: %s\n", cell(true, launch.MassKg.Value))
	fmt.Fprintf(&b, "mass_unit: %s\n", launch.MassKg.Unit)
	fmt.Fprintf(&b, "mass_source: %s\n", launch.MassKg.Source)
	fmt.Fprintf(&b, "envelope_x_m: %s\n", cell(true, launch.EnvelopeM.X))
	fmt.Fprintf(&b, "envelope_y_m: %s\n", cell(true, launch.EnvelopeM.Y))
	fmt.Fprintf(&b, "envelope_z_m: %s\n", cell(true, launch.EnvelopeM.Z))
	fmt.Fprintf(&b, "envelope_unit: %s\n", launch.EnvelopeM.Unit)
	fmt.Fprintf(&b, "envelope_source: %s\n", launch.EnvelopeM.Source)
	fmt.Fprintf(&b, "injection_altitude_m: %s\n", cell(true, launch.Injection.AltitudeM.Value))
	fmt.Fprintf(&b, "injection_altitude_unit: %s\n", launch.Injection.AltitudeM.Unit)
	fmt.Fprintf(&b, "injection_altitude_source: %s\n", launch.Injection.AltitudeM.Source)
	fmt.Fprintf(&b, "injection_ltan_h: %s\n", cell(true, launch.Injection.NodalLocalTimeH.Value))
	fmt.Fprintf(&b, "injection_ltan_unit: %s\n", launch.Injection.NodalLocalTimeH.Unit)
	fmt.Fprintf(&b, "injection_node_kind: %s\n", launch.Injection.NodalLocalTimeH.NodeKind)
	fmt.Fprintf(&b, "injection_ltan_source: %s\n", launch.Injection.NodalLocalTimeH.Source)
	fmt.Fprintf(&b, "scheme_altitude_m: %s\n", cell(true, s.Orbit.AltitudeM.Value))
	fmt.Fprintf(&b, "scheme_altitude_unit: %s\n", s.Orbit.AltitudeM.Unit)
	fmt.Fprintf(&b, "scheme_ltan_h: %s\n", cell(true, s.Orbit.NodalLocalTimeH.Value))
	fmt.Fprintf(&b, "scheme_ltan_unit: %s\n", s.Orbit.NodalLocalTimeH.Unit)
	fmt.Fprintf(&b, "scheme_node_kind: %s\n", s.Orbit.NodalLocalTimeH.NodeKind)
	fmt.Fprintf(&b, "altitude_agreement: %s\n", altitudeAgreement)
	fmt.Fprintf(&b, "ltan_agreement: %s\n", ltanAgreement)
	fmt.Fprintf(&b, "injection_consistency: %s\n", verdict)
	fmt.Fprintf(&b, "disagreement: %s\n", disagreement)
	fmt.Fprintf(&b, "orbit_inputs: not_rewritten\n")
	fmt.Fprintf(&b, "energy_ledger: not_entered\n")
	fmt.Fprintf(&b, "authorized_factors: not_added\n")
	fmt.Fprintf(&b, "mass_properties: missing\n")
	fmt.Fprintf(&b, "note: 质量、包络和入轨假定是方案里已经写下的发射约束。一致性只比较入轨高度、入轨 LTAN 与方案轨道的高度、LTAN，数值相同才是 consistent。方案轨道不被改写，这些字段不进入能量账，也不是授权因素。质量、质心和惯量仍缺失。输出标记 simulated，科学状态 unverified。这不是火箭飞行，也不是运载选型。\n")
	return b.String(), nil
}

// injectionConsistency 只比较已经写下的两个高度和两个 LTAN。没有容差，也不改写方案轨道。
func injectionConsistency(s core.Scheme) (altitudeAgreement, ltanAgreement, verdict, disagreement string) {
	altitudeAgreement = core.LaunchAgreementMatch
	if s.Launch.Injection.AltitudeM.Value != s.Orbit.AltitudeM.Value {
		altitudeAgreement = core.LaunchAgreementDiffer
	}
	ltanAgreement = core.LaunchAgreementMatch
	if s.Launch.Injection.NodalLocalTimeH.Value != s.Orbit.NodalLocalTimeH.Value {
		ltanAgreement = core.LaunchAgreementDiffer
	}
	if altitudeAgreement == core.LaunchAgreementMatch && ltanAgreement == core.LaunchAgreementMatch {
		return altitudeAgreement, ltanAgreement, core.LaunchVerdictConsistent, "none"
	}
	var parts []string
	if altitudeAgreement == core.LaunchAgreementDiffer {
		parts = append(parts, "altitude_m")
	}
	if ltanAgreement == core.LaunchAgreementDiffer {
		parts = append(parts, "ltan")
	}
	return altitudeAgreement, ltanAgreement, core.LaunchVerdictInconsistent, strings.Join(parts, ",")
}
