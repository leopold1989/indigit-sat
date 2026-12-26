package application

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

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
