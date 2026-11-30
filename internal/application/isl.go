package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
)

const (
	minISLSchemes = 2
	maxISLSchemes = 3
)

// ISLInput 是一份已经写下的方案设计轨道。
// 星间视线只使用轨道高度、升交点地方时，以及这份估算已经在用的地球半径和太阳赤纬。
type ISLInput struct {
	Scheme       core.Scheme
	SourceSHA256 string
}

type placedCraft struct {
	input ISLInput
	noon  environment.NoonSample
	id    string
}

// FormatISL 对两份或三份设计轨道写出轨道正午样本上的几何视线。
// 历元和地名保持缺失。沿轨相位不在方案里，所以 ψ = 0 标成 assumed。
// 它不改方案轨道，不进入能量账，也不新增授权因素。
func FormatISL(inputs []ISLInput) (string, error) {
	if len(inputs) < minISLSchemes {
		return "", &core.InputError{Path: "scheme", Reason: "至少需要两份方案设计轨道"}
	}
	if len(inputs) > maxISLSchemes {
		return "", &core.InputError{Path: "scheme", Reason: "这一问最多三份方案设计轨道"}
	}
	placed := make([]placedCraft, 0, len(inputs))
	seen := map[string]struct{}{}
	for i, input := range inputs {
		if len(input.SourceSHA256) != 64 {
			return "", fmt.Errorf("缺少源文件 SHA-256")
		}
		if err := core.Validate(input.Scheme); err != nil {
			return "", err
		}
		if _, ok := seen[input.Scheme.ID]; ok {
			return "", &core.InputError{Path: "scheme_id", Reason: "同一份星间视线报告里方案不能重复"}
		}
		seen[input.Scheme.ID] = struct{}{}
		if i > 0 {
			if err := sameEarthAndSun(inputs[0].Scheme, input.Scheme); err != nil {
				return "", err
			}
		}
		identity, _, err := core.Identity(input.Scheme)
		if err != nil {
			return "", err
		}
		noon, err := environment.OrbitNoon(illuminationInputs(input.Scheme))
		if err != nil {
			return "", err
		}
		placed = append(placed, placedCraft{input: input, noon: noon, id: identity})
	}
	type pair struct {
		from, to placedCraft
		rangeM   float64
		blocked  bool
	}
	links := make([]pair, 0, len(placed))
	radius := inputs[0].Scheme.Assumptions.EarthRadiusM.Value
	for i := range placed {
		for j := i + 1; j < len(placed); j++ {
			blocked, err := environment.EarthBlocksSegment(placed[i].noon.PositionM, placed[j].noon.PositionM, radius)
			if err != nil {
				return "", &core.InputError{Path: "geometric_los", Reason: err.Error()}
			}
			rangeM := placed[j].noon.PositionM.Sub(placed[i].noon.PositionM).Len()
			if rangeM == 0 {
				return "", &core.InputError{Path: "range_m", Reason: "两份方案在轨道正午的位置重合，这一问不发表零距离"}
			}
			links = append(links, pair{from: placed[i], to: placed[j], rangeM: rangeM, blocked: blocked})
		}
	}
	first := inputs[0].Scheme
	var b strings.Builder
	fmt.Fprintf(&b, "indigit-sat isl\n")
	fmt.Fprintf(&b, "role: geometric_isl\n")
	fmt.Fprintf(&b, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(&b, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(&b, "place_name: missing\n")
	fmt.Fprintf(&b, "epoch: missing\n")
	fmt.Fprintf(&b, "sample: orbit_noon\n")
	fmt.Fprintf(&b, "psi_rad: %s\n", cell(true, 0))
	fmt.Fprintf(&b, "psi_unit: rad\n")
	fmt.Fprintf(&b, "psi_source: %s\n", core.SourceAssumed)
	fmt.Fprintf(&b, "spacecraft_count: %d\n", len(placed))
	fmt.Fprintf(&b, "link_count: %d\n", len(links))
	fmt.Fprintf(&b, "earth_radius_m: %s\n", cell(true, first.Assumptions.EarthRadiusM.Value))
	fmt.Fprintf(&b, "earth_radius_unit: %s\n", first.Assumptions.EarthRadiusM.Unit)
	fmt.Fprintf(&b, "earth_radius_source: %s\n", first.Assumptions.EarthRadiusM.Source)
	fmt.Fprintf(&b, "solar_declination_rad: %s\n", cell(true, first.Assumptions.SolarDeclinationRad.Value))
	fmt.Fprintf(&b, "solar_declination_unit: %s\n", first.Assumptions.SolarDeclinationRad.Unit)
	fmt.Fprintf(&b, "solar_declination_source: %s\n", first.Assumptions.SolarDeclinationRad.Source)
	fmt.Fprintf(&b, "frame: shared_spherical_earth\n")
	fmt.Fprintf(&b, "catalog: not_ingested\n")
	fmt.Fprintf(&b, "next_pass: not_predicted\n")
	fmt.Fprintf(&b, "energy_ledger: not_entered\n")
	fmt.Fprintf(&b, "authorized_factors: not_added\n")
	fmt.Fprintf(&b, "orbit_inputs: not_rewritten\n")
	fmt.Fprintf(&b, "note: 这一问把已经写下的设计轨道放在同一个球地球中心。地球半径和太阳赤纬必须相同。太阳赤经取 0，只为使用合同里已经写下的升交点地方时角度。这不是历元，也不是地固坐标。倾角用已经发表的太阳同步式。轨道正午是太阳在该轨道面上的投影，ψ 为 0，来源 assumed，因为方案没有沿轨相位。距离是这两个位置之差的长度，单位 m。地球遮挡沿用成像访问里的球地球射线。不读取 TLE 或公开星历目录，不预报下一次建链，不进入能量账，也不是授权因素。输出标记 simulated，科学状态 unverified。这不是星座运行台，也不是路由或调度。\n")
	for _, craft := range placed {
		writeISLCraft(&b, craft)
	}
	for _, link := range links {
		writeISLLink(&b, link.from, link.to, link.rangeM, link.blocked)
	}
	return b.String(), nil
}

func sameEarthAndSun(base, other core.Scheme) error {
	if base.Assumptions.EarthRadiusM.Value != other.Assumptions.EarthRadiusM.Value ||
		base.Assumptions.EarthRadiusM.Unit != other.Assumptions.EarthRadiusM.Unit ||
		base.Assumptions.EarthRadiusM.Source != other.Assumptions.EarthRadiusM.Source {
		return &core.InputError{Path: "earth_radius_m", Reason: "这几份方案的地球半径不相同，不能共用一个球地球"}
	}
	if base.Assumptions.SolarDeclinationRad.Value != other.Assumptions.SolarDeclinationRad.Value ||
		base.Assumptions.SolarDeclinationRad.Unit != other.Assumptions.SolarDeclinationRad.Unit ||
		base.Assumptions.SolarDeclinationRad.Source != other.Assumptions.SolarDeclinationRad.Source {
		return &core.InputError{Path: "solar_declination_rad", Reason: "这几份方案的太阳赤纬不相同，不能放进同一个太阳方向"}
	}
	return nil
}

func writeISLCraft(b *strings.Builder, craft placedCraft) {
	scheme := craft.input.Scheme
	fmt.Fprintf(b, "indigit-sat isl-spacecraft\n")
	fmt.Fprintf(b, "scheme_id: %s\n", scheme.ID)
	fmt.Fprintf(b, "frozen_identity: sha256:%s\n", craft.id)
	fmt.Fprintf(b, "source_sha256: sha256:%s\n", craft.input.SourceSHA256)
	fmt.Fprintf(b, "altitude_m: %s\n", cell(true, scheme.Orbit.AltitudeM.Value))
	fmt.Fprintf(b, "altitude_unit: %s\n", scheme.Orbit.AltitudeM.Unit)
	fmt.Fprintf(b, "altitude_source: %s\n", scheme.Orbit.AltitudeM.Source)
	fmt.Fprintf(b, "ltan_h: %s\n", cell(true, scheme.Orbit.NodalLocalTimeH.Value))
	fmt.Fprintf(b, "ltan_unit: %s\n", scheme.Orbit.NodalLocalTimeH.Unit)
	fmt.Fprintf(b, "node_kind: %s\n", scheme.Orbit.NodalLocalTimeH.NodeKind)
	fmt.Fprintf(b, "ltan_source: %s\n", scheme.Orbit.NodalLocalTimeH.Source)
	fmt.Fprintf(b, "semi_major_axis_m: %s\n", cell(true, craft.noon.SemiMajorAxisM))
	fmt.Fprintf(b, "semi_major_axis_unit: m\n")
	fmt.Fprintf(b, "semi_major_axis_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(b, "inclination_rad: %s\n", cell(true, craft.noon.InclinationRad))
	fmt.Fprintf(b, "inclination_unit: rad\n")
	fmt.Fprintf(b, "inclination_marking: %s\n", core.OutputMarkingSimulated)
}

func writeISLLink(b *strings.Builder, from, to placedCraft, rangeM float64, blocked bool) {
	fmt.Fprintf(b, "indigit-sat isl-link\n")
	fmt.Fprintf(b, "from_scheme_id: %s\n", from.input.Scheme.ID)
	fmt.Fprintf(b, "to_scheme_id: %s\n", to.input.Scheme.ID)
	fmt.Fprintf(b, "range_m: %s\n", cell(true, rangeM))
	fmt.Fprintf(b, "range_unit: m\n")
	fmt.Fprintf(b, "range_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(b, "earth_occulted: %t\n", blocked)
	fmt.Fprintf(b, "geometric_los: %s\n", losWord(blocked))
	fmt.Fprintf(b, "geometric_los_marking: %s\n", core.OutputMarkingSimulated)
}

func losWord(blocked bool) string {
	if blocked {
		return "occulted"
	}
	return "clear"
}
