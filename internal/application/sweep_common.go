package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

// sweepPublishedMetrics 是 1D 扫频点与 2D 网格点共用的已发表格子。
// JSON 字段顺序与原先 SweepPoint / SweepGridPoint 中同名段一致。
type sweepPublishedMetrics struct {
	Screening                     *SweepVerdict `json:"screening,omitempty"`
	FrozenIdentity                string        `json:"frozen_identity"`
	IlluminationSunlitFraction    string        `json:"illumination_sunlit_fraction"`
	EclipseDurationS              string        `json:"eclipse_duration_s"`
	ArrayGenerationW              string        `json:"array_generation_w"`
	BusLoadW                      string        `json:"bus_load_w"`
	PowerMarginW                  string        `json:"power_margin_w"`
	TempMinC                      string        `json:"temp_min_c"`
	TempMaxC                      string        `json:"temp_max_c"`
	BodyTemperatureEnvelopeLowK   string        `json:"body_temperature_envelope_low_k"`
	BodyTemperatureEnvelopeHighK  string        `json:"body_temperature_envelope_high_k"`
	ArrayTemperatureEnvelopeLowK  string        `json:"array_temperature_envelope_low_k"`
	ArrayTemperatureEnvelopeHighK string        `json:"array_temperature_envelope_high_k"`
	EclipseEnergyVerdict          string        `json:"eclipse_energy_verdict"`
}

var sweepPublishedCSVColumns = []string{
	"frozen_identity",
	"illumination_sunlit_fraction",
	"eclipse_duration_s",
	"array_generation_w",
	"bus_load_w",
	"power_margin_w",
	"eclipse_verdict",
	"body_temperature_envelope_low_k",
	"body_temperature_envelope_high_k",
	"array_temperature_envelope_low_k",
	"array_temperature_envelope_high_k",
	"output_marking",
	"scientific_status",
	"sat_req_007",
	"stage_f",
}

func requireFiniteInput(path string, value float64) error {
	if !umath.Finite(value) {
		return &core.InputError{Path: path, Reason: "必须是有限数"}
	}
	return nil
}

func unsupportedSweepParam(path string) error {
	return &core.InputError{Path: path, Reason: "只能是 " + strings.Join(SweepParamNames, "、")}
}

func beginSweepBaseline(scheme core.Scheme, sourceSHA256 string, ports Ports, validate func() error) (Result, error) {
	if err := requireSourceSHA256(sourceSHA256); err != nil {
		return Result{}, err
	}
	if err := requirePorts(ports); err != nil {
		return Result{}, err
	}
	if err := validate(); err != nil {
		return Result{}, err
	}
	if err := core.Validate(scheme); err != nil {
		return Result{}, err
	}
	return RunWithPorts(scheme, sourceSHA256, ports)
}

func runDerivedSweepPoint(base core.Scheme, ports Ports, apply func(*core.Scheme) error, validatePrefix, runPrefix string) (Result, error) {
	derived := cloneScheme(base)
	if err := apply(&derived); err != nil {
		return Result{}, err
	}
	if err := core.Validate(derived); err != nil {
		return Result{}, fmt.Errorf("%s: %w", validatePrefix, err)
	}
	hash, err := CanonicalSource(derived)
	if err != nil {
		return Result{}, err
	}
	result, err := runAccepted(derived, hash, ports)
	if err != nil {
		return Result{}, fmt.Errorf("%s: %w", runPrefix, err)
	}
	return result, nil
}

func extractSweepPublishedMetrics(result Result) (sweepPublishedMetrics, error) {
	published, err := extractSweepPublishedCells(result)
	if err != nil {
		return sweepPublishedMetrics{}, err
	}
	return sweepPublishedMetrics{
		FrozenIdentity: published.FrozenIdentity, IlluminationSunlitFraction: published.IlluminationSunlitFraction,
		EclipseDurationS: published.EclipseDurationS, ArrayGenerationW: published.ArrayGenerationW, BusLoadW: published.BusLoadW,
		PowerMarginW: published.PowerMarginW, TempMinC: published.TempMinC, TempMaxC: published.TempMaxC,
		BodyTemperatureEnvelopeLowK: published.BodyTemperatureEnvelopeLowK, BodyTemperatureEnvelopeHighK: published.BodyTemperatureEnvelopeHighK,
		ArrayTemperatureEnvelopeLowK: published.ArrayTemperatureEnvelopeLowK, ArrayTemperatureEnvelopeHighK: published.ArrayTemperatureEnvelopeHighK,
		EclipseEnergyVerdict: published.EclipseVerdict,
	}, nil
}

func fillSweepPublishedCSV(row []string, start int, m sweepPublishedMetrics, honesty ReportHonesty) {
	copy(row[start:], []string{m.FrozenIdentity, m.IlluminationSunlitFraction, m.EclipseDurationS, m.ArrayGenerationW, m.BusLoadW, m.PowerMarginW, m.EclipseEnergyVerdict, m.BodyTemperatureEnvelopeLowK, m.BodyTemperatureEnvelopeHighK, m.ArrayTemperatureEnvelopeLowK, m.ArrayTemperatureEnvelopeHighK})
	writeHonestyCSV(row, start+11, honesty)
}

func writeSweepMarkdownMetricCells(b *strings.Builder, m sweepPublishedMetrics) {
	for _, cell := range []string{m.IlluminationSunlitFraction, m.EclipseDurationS, m.ArrayGenerationW, m.PowerMarginW, m.TempMinC, m.TempMaxC, m.EclipseEnergyVerdict} {
		b.WriteString(" | ")
		b.WriteString(cell)
	}
	b.WriteString(" |\n")
}

func appendCSVHeader(prefix []string) []string {
	out := make([]string, 0, len(prefix)+len(sweepPublishedCSVColumns))
	out = append(out, prefix...)
	return append(out, sweepPublishedCSVColumns...)
}
