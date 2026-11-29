package application

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/imaging"
)

// CoverageInput 是一份已经写下的成像访问，配上它声明的方案。
// 覆盖结论只抄 sat access 已经发表的序列，不另建几何。
type CoverageInput struct {
	Scheme       core.Scheme
	SourceSHA256 string
	Access       accessjson.File
}

// FormatCoverage 对同一个假定区域的多份已发表访问写出覆盖结论。
// 重访间隔不在访问夹具里，所以写成 missing，不从轨道周期或星历目录推导。
// 它不改方案轨道，不进入能量账，也不新增授权因素。
func FormatCoverage(inputs []CoverageInput) (string, error) {
	if len(inputs) < 2 {
		return "", &core.InputError{Path: "access", Reason: "至少需要两份针对同一假定区域的已发表访问"}
	}
	type published struct {
		input CoverageInput
		doc   imaging.Document
	}
	rows := make([]published, 0, len(inputs))
	seen := map[string]struct{}{}
	var along float64
	var cross float64
	for i, input := range inputs {
		if len(input.SourceSHA256) != 64 {
			return "", fmt.Errorf("缺少源文件 SHA-256")
		}
		if err := core.Validate(input.Scheme); err != nil {
			return "", err
		}
		if _, ok := seen[input.Scheme.ID]; ok {
			return "", &core.InputError{Path: "scheme_id", Reason: "同一份覆盖报告里方案不能重复"}
		}
		seen[input.Scheme.ID] = struct{}{}
		if i == 0 {
			along = input.Access.TargetOrbitAngleRad
			cross = input.Access.TargetCrossTrackRad
		} else if input.Access.TargetOrbitAngleRad != along || input.Access.TargetCrossTrackRad != cross {
			return "", &core.InputError{Path: "target_orbit_angle_rad", Reason: "这些访问不是同一个假定区域"}
		}
		body, err := PublishImagingAccess(input.Scheme, input.SourceSHA256, input.Access)
		if err != nil {
			return "", err
		}
		var doc imaging.Document
		if err := json.Unmarshal(body, &doc); err != nil {
			return "", err
		}
		if err := publishedMatchesAccess(doc, input.Access); err != nil {
			return "", err
		}
		rows = append(rows, published{input: input, doc: doc})
	}
	covered := 0
	for _, row := range rows {
		if row.doc.Lighting.GeometryReachable {
			covered++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "indigit-sat coverage\n")
	fmt.Fprintf(&b, "role: regional_coverage\n")
	fmt.Fprintf(&b, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(&b, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(&b, "target_region: assumed\n")
	fmt.Fprintf(&b, "place_name: missing\n")
	fmt.Fprintf(&b, "epoch: missing\n")
	fmt.Fprintf(&b, "target_orbit_angle_rad: %s\n", cell(true, along))
	fmt.Fprintf(&b, "target_orbit_angle_unit: rad\n")
	fmt.Fprintf(&b, "target_orbit_angle_source: %s\n", core.SourceAssumed)
	fmt.Fprintf(&b, "target_cross_track_rad: %s\n", cell(true, cross))
	fmt.Fprintf(&b, "target_cross_track_unit: rad\n")
	fmt.Fprintf(&b, "target_cross_track_source: %s\n", core.SourceAssumed)
	fmt.Fprintf(&b, "same_target: true\n")
	fmt.Fprintf(&b, "published_access_count: %d\n", len(rows))
	fmt.Fprintf(&b, "coverage_count: %d\n", covered)
	fmt.Fprintf(&b, "revisit_interval_s: missing\n")
	fmt.Fprintf(&b, "revisit_interval_unit: s\n")
	fmt.Fprintf(&b, "revisit_interval_source: missing\n")
	fmt.Fprintf(&b, "energy_ledger: not_entered\n")
	fmt.Fprintf(&b, "authorized_factors: not_added\n")
	fmt.Fprintf(&b, "orbit_inputs: not_rewritten\n")
	fmt.Fprintf(&b, "note: 同一假定区域是这些访问里已经写下的沿轨角和跨轨角，在各自的轨道几何帧里。不是地名，也没有历元。几何覆盖只抄已发表访问的 geometry_reachable。重访间隔在这些夹具里没有发表，保持缺失，不从轨道周期、TLE 或公开星历目录推导。高度和升交点地方时 LTAN 仍是方案输入。这些字段不进入能量账，也不是授权因素。输出标记 simulated，科学状态 unverified。这不是星座运行台，也不是星历预报，也不是星间链路。\n")
	for _, row := range rows {
		writeCoverageScheme(&b, row.input, row.doc)
	}
	return b.String(), nil
}

func publishedMatchesAccess(doc imaging.Document, access accessjson.File) error {
	if doc.Schema != "indigit-sat.imaging-access-sequence/v0" {
		return &core.InputError{Path: "schema", Reason: "已发表访问不是成像访问序列"}
	}
	if doc.SchemeID != access.SchemeID || doc.AccessID != access.ID {
		return &core.InputError{Path: "access_id", Reason: "已发表访问与输入不一致"}
	}
	if doc.ScientificStatus != core.ScientificStatusUnverified || doc.OutputMarking != core.OutputMarkingSimulated {
		return &core.InputError{Path: "scientific_status", Reason: "已发表访问的标记不符合这一切片"}
	}
	along, ok := assumedValue(doc, "target_orbit_angle_rad")
	if !ok || along != access.TargetOrbitAngleRad {
		return &core.InputError{Path: "target_orbit_angle_rad", Reason: "已发表沿轨角与访问输入不一致"}
	}
	cross, ok := assumedValue(doc, "target_cross_track_rad")
	if !ok || cross != access.TargetCrossTrackRad {
		return &core.InputError{Path: "target_cross_track_rad", Reason: "已发表跨轨角与访问输入不一致"}
	}
	if doc.Lighting.SunElevationMarking != core.OutputMarkingSimulated {
		return &core.InputError{Path: "sun_elevation_rad", Reason: "目标太阳高度不是 simulated"}
	}
	return nil
}

func assumedValue(doc imaging.Document, name string) (float64, bool) {
	for _, item := range doc.Assumed {
		if item.Name == name && item.Source == core.SourceAssumed && item.Unit == "rad" {
			return item.Value, true
		}
	}
	return 0, false
}

func writeCoverageScheme(b *strings.Builder, input CoverageInput, doc imaging.Document) {
	scheme := input.Scheme
	fmt.Fprintf(b, "indigit-sat coverage-scheme\n")
	fmt.Fprintf(b, "scheme_id: %s\n", doc.SchemeID)
	fmt.Fprintf(b, "access_id: %s\n", doc.AccessID)
	fmt.Fprintf(b, "frozen_identity: %s\n", doc.FrozenIdentity)
	fmt.Fprintf(b, "source_sha256: %s\n", doc.SourceSHA256)
	fmt.Fprintf(b, "altitude_m: %s\n", cell(true, scheme.Orbit.AltitudeM.Value))
	fmt.Fprintf(b, "altitude_unit: %s\n", scheme.Orbit.AltitudeM.Unit)
	fmt.Fprintf(b, "altitude_source: %s\n", scheme.Orbit.AltitudeM.Source)
	fmt.Fprintf(b, "ltan_h: %s\n", cell(true, scheme.Orbit.NodalLocalTimeH.Value))
	fmt.Fprintf(b, "ltan_unit: %s\n", scheme.Orbit.NodalLocalTimeH.Unit)
	fmt.Fprintf(b, "node_kind: %s\n", scheme.Orbit.NodalLocalTimeH.NodeKind)
	fmt.Fprintf(b, "geometry_reachable: %t\n", doc.Lighting.GeometryReachable)
	fmt.Fprintf(b, "lighting_verdict: %s\n", doc.Lighting.Verdict)
	fmt.Fprintf(b, "lighting_label: %s\n", doc.Lighting.Label)
	fmt.Fprintf(b, "lighting_poor: %t\n", doc.Lighting.LightingPoor)
	fmt.Fprintf(b, "sun_elevation_rad: %s\n", cell(true, doc.Lighting.SunElevationRad))
	fmt.Fprintf(b, "sun_elevation_unit: rad\n")
	fmt.Fprintf(b, "sun_elevation_marking: %s\n", doc.Lighting.SunElevationMarking)
	fmt.Fprintf(b, "coverage: %s\n", coverageWord(doc.Lighting.GeometryReachable))
	fmt.Fprintf(b, "access_source: %s\n", core.SourceAssumed)
}

func coverageWord(reachable bool) string {
	if reachable {
		return "covered"
	}
	return "not_covered"
}
