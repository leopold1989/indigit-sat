package application

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// EclipseReferenceSHA256 是 configs/reference/orekit-eclipse-umbra.json 的 SHA-256。
// 它来自该文件写入后的字节，不是科学验收编号，也不是编造的散列。
const EclipseReferenceSHA256 = "5d80fcdb72c9518023d700be350b50e47d1b46728c1d341f3fc971653d13be64"

// OrekitRuntimeJarSHA256 是 2026-11-27 从 Maven Central 下载的 orekit-13.1.10.jar 的 SHA-256。
// jar 没有入库。这个散列只用来核对夹具里记下的运行时字节。
const OrekitRuntimeJarSHA256 = "fa1bce7ce87ee53764597b139cd7f4cef0e6be851fd0e81878b4432853832f53"

type eclipseReferenceFile struct {
	Schema                  string    `json:"schema"`
	Role                    string    `json:"role"`
	Authority               bool      `json:"authority"`
	ScientificStatus        string    `json:"scientific_status"`
	OutputMarking           string    `json:"output_marking"`
	NotValidationReference  bool      `json:"not_validation_reference"`
	NotMeasured             bool      `json:"not_measured"`
	ReplacesPublishedOutput bool      `json:"replaces_published_output"`
	Tool                    refTool   `json:"tool"`
	Setup                   refSetup  `json:"setup"`
	Cases                   []refCase `json:"cases"`
	SetupDifferences        []string  `json:"setup_differences"`
}

type refTool struct {
	Name              string            `json:"name"`
	Version           string            `json:"version"`
	License           string            `json:"license"`
	Detector          string            `json:"detector"`
	Mode              string            `json:"mode"`
	MarginRad         float64           `json:"margin_rad"`
	HipparchusVersion string            `json:"hipparchus_version"`
	HipparchusLicense string            `json:"hipparchus_license"`
	JarSHA256         map[string]string `json:"jar_sha256"`
}

type refSetup struct {
	EarthRadiusM        float64 `json:"earth_radius_m"`
	EarthFlattening     float64 `json:"earth_flattening"`
	MuM3S2              float64 `json:"mu_m3_s2"`
	J2                  float64 `json:"j2"`
	SunSyncPeriodS      float64 `json:"sun_sync_period_s"`
	SolarDeclinationRad float64 `json:"solar_declination_rad"`
	SunRadiusM          float64 `json:"sun_radius_m"`
	SunDistanceM        float64 `json:"sun_distance_m"`
	SunDirection        string  `json:"sun_direction"`
	Epoch               string  `json:"epoch"`
	Propagator          string  `json:"propagator"`
	Eccentricity        float64 `json:"eccentricity"`
	MaxCheckS           float64 `json:"max_check_s"`
	ThresholdS          float64 `json:"threshold_s"`
}

type refCase struct {
	ID                           string  `json:"id"`
	AltitudeM                    float64 `json:"altitude_m"`
	NodalLocalTimeH              float64 `json:"nodal_local_time_h"`
	ReferenceEclipseDurationS    float64 `json:"reference_eclipse_duration_s"`
	Events                       int     `json:"events"`
	CylindricalDetectorDurationS float64 `json:"cylindrical_detector_duration_s"`
	CylindricalDetectorEvents    int     `json:"cylindrical_detector_events"`
	CylindricalDetectorRole      string  `json:"cylindrical_detector_role"`
}

// FormatEclipseReference 把已发表的圆柱本影地影时长和一份记录下来的参考时长并排打印。
// 它不改方案，不改 Run 的光照、地影或能量账，也不把参考值写回这些量。
// 这份夹具是单独标记的参考记录，authority 为 false。它不实现光照端口。
// 发表路径使用 DefaultPorts 的三份第一方内核。
func FormatEclipseReference(s core.Scheme, sourceSHA256 string, fixture []byte) (string, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return "", err
	}
	return FormatEclipseReferenceWithPorts(s, sourceSHA256, fixture, ports)
}

// FormatEclipseReferenceWithPorts 用调用方给出的内核端口读取已发表地影时长。
// 参考夹具仍不实现光照端口。空端口字段按既有契约立刻拒绝。
func FormatEclipseReferenceWithPorts(s core.Scheme, sourceSHA256 string, fixture []byte, ports Ports) (string, error) {
	if err := requirePorts(ports); err != nil {
		return "", err
	}
	sum := sha256.Sum256(fixture)
	got := hex.EncodeToString(sum[:])
	if got != EclipseReferenceSHA256 {
		return "", &core.InputError{Path: "eclipse_reference", Reason: "参考夹具 SHA-256 与已记录的字节不符，不使用这份参考"}
	}
	var file eclipseReferenceFile
	if err := json.Unmarshal(fixture, &file); err != nil {
		return "", &core.InputError{Path: "eclipse_reference", Reason: "参考夹具不是可读的 JSON"}
	}
	if err := validateEclipseReference(file); err != nil {
		return "", err
	}
	if !orbitMatchesReference(s, file.Setup) {
		return "", &core.InputError{Path: "eclipse_reference", Reason: "方案的轨道假设与这份参考记录不一致，不另算参考时长"}
	}
	matched, err := matchReferenceCase(s, file.Cases)
	if err != nil {
		return "", err
	}
	result, err := RunWithPorts(s, sourceSHA256, ports)
	if err != nil {
		return "", err
	}
	if _, ok := markedByName(result.Values, "eclipse_duration_s"); !ok {
		return "", fmt.Errorf("已发表地影时长缺失")
	}
	return formatEclipseReference(result, matched, file.SetupDifferences, got), nil
}

func validateEclipseReference(file eclipseReferenceFile) error {
	if file.Schema != "indigit-sat.eclipse-reference/v0" || file.Role != "reference_only" || file.Authority || file.ReplacesPublishedOutput {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考夹具必须是单独标记的非权威记录"}
	}
	if file.ScientificStatus != core.ScientificStatusUnverified || file.OutputMarking != core.OutputMarkingSimulated || !file.NotValidationReference || !file.NotMeasured {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考夹具必须标记 simulated 与 unverified，并且不是验证参考"}
	}
	if file.Tool.Name != "orekit" || file.Tool.Version != "13.1.10" || file.Tool.License != "Apache-2.0" || file.Tool.HipparchusLicense != "Apache-2.0" {
		return &core.InputError{Path: "eclipse_reference", Reason: "这份切片只接受已记录的 Orekit 13.1.10 参考"}
	}
	if file.Tool.Detector != "org.orekit.propagation.events.EclipseDetector" || file.Tool.Mode != "withUmbra" || file.Tool.MarginRad != 0 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考检测器必须是角裕度为 0 的 EclipseDetector 本影"}
	}
	if file.Tool.JarSHA256["orekit-13.1.10.jar"] != OrekitRuntimeJarSHA256 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考夹具里的 Orekit jar 散列与已记录的下载字节不符"}
	}
	if file.Setup.EarthFlattening != 0 || file.Setup.Eccentricity != 0 || file.Setup.SunDirection != "fixed_inertial_plus_x" || file.Setup.Epoch != "none" || file.Setup.Propagator != "KeplerianPropagator" {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考设置与已记录的球地球、固定太阳方向和开普勒传播不一致"}
	}
	if file.Setup.MaxCheckS != 600 || file.Setup.ThresholdS != 1e-6 || file.Setup.SunRadiusM != 6.957e8 || file.Setup.SunDistanceM != 149597870700 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考设置里的事件阈值或太阳常数与已记录的运行不一致"}
	}
	if len(file.SetupDifferences) < 6 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考夹具缺少已记录的设置差异"}
	}
	for _, line := range file.SetupDifferences {
		if strings.TrimSpace(line) == "" {
			return &core.InputError{Path: "eclipse_reference", Reason: "设置差异不能为空"}
		}
	}
	if len(file.Cases) != 2 {
		return &core.InputError{Path: "eclipse_reference", Reason: "这份切片只记录方案 A 与方案 B 两条轨道"}
	}
	for _, item := range file.Cases {
		if item.CylindricalDetectorRole != "setup_check_not_published" {
			return &core.InputError{Path: "eclipse_reference", Reason: "圆柱检测器只是设置核对，不能标成发表对照"}
		}
		if err := checkDurationEvents(item.ReferenceEclipseDurationS, item.Events); err != nil {
			return err
		}
		if err := checkDurationEvents(item.CylindricalDetectorDurationS, item.CylindricalDetectorEvents); err != nil {
			return err
		}
	}
	return nil
}

func checkDurationEvents(duration float64, events int) error {
	if duration < 0 || events < 0 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考地影时长或事件数不是非负的"}
	}
	if events == 0 && duration != 0 {
		return &core.InputError{Path: "eclipse_reference", Reason: "没有事件时参考时长必须是 0"}
	}
	if events > 0 && duration <= 0 {
		return &core.InputError{Path: "eclipse_reference", Reason: "有事件时参考时长必须为正"}
	}
	return nil
}

func orbitMatchesReference(s core.Scheme, setup refSetup) bool {
	a := s.Assumptions
	return a.EarthRadiusM.Value == setup.EarthRadiusM &&
		a.MuM3S2.Value == setup.MuM3S2 &&
		a.J2.Value == setup.J2 &&
		a.SunSyncPeriodS.Value == setup.SunSyncPeriodS &&
		a.SolarDeclinationRad.Value == setup.SolarDeclinationRad
}

func matchReferenceCase(s core.Scheme, cases []refCase) (refCase, error) {
	var found []refCase
	for _, item := range cases {
		if item.AltitudeM == s.Orbit.AltitudeM.Value && item.NodalLocalTimeH == s.Orbit.NodalLocalTimeH.Value {
			found = append(found, item)
		}
	}
	if len(found) != 1 {
		return refCase{}, &core.InputError{Path: "eclipse_reference", Reason: "这份参考夹具没有这一条轨道的记录，不另算参考时长"}
	}
	return found[0], nil
}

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
