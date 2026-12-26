package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func validateBatchCompareInputs(inputs []BatchSchemeInput) error {
	if len(inputs) < 2 {
		return &core.InputError{Path: "scheme", Reason: "至少需要两份方案"}
	}
	if len(inputs) > MaxBatchCompareSchemes {
		return &core.InputError{Path: "scheme", Reason: fmt.Sprintf("方案数 %d 超过上限 %d", len(inputs), MaxBatchCompareSchemes)}
	}
	for i, input := range inputs {
		if !validSourceSHA256(input.SourceSHA256) {
			return &core.InputError{Path: fmt.Sprintf("scheme[%d].source_sha256", i), Reason: "必须是 64 位十六进制"}
		}
	}
	return nil
}

func batchSchemeRef(input BatchSchemeInput) string {
	if input.Scheme.ID != "" {
		return input.Scheme.ID
	}
	if input.Label != "" {
		return input.Label
	}
	return "未命名方案"
}

func batchCompareRowFromResult(index int, input BatchSchemeInput, result Result) (BatchCompareRow, error) {
	altitude, err := publishedMarked(result.Values, "orbit_altitude_m")
	if err != nil {
		return BatchCompareRow{}, err
	}
	ltan, err := publishedMarked(result.Values, "nodal_local_time_h")
	if err != nil {
		return BatchCompareRow{}, err
	}
	published, err := extractPublishedRunQuantities(result)
	if err != nil {
		return BatchCompareRow{}, err
	}
	label := input.Label
	if label == "" {
		label = input.Scheme.ID
	}
	return BatchCompareRow{
		Index:                         index,
		Label:                         label,
		SchemeID:                      result.SchemeID,
		SchemeName:                    input.Scheme.Name,
		SourceSHA256:                  prefixedSHA256(input.SourceSHA256),
		FrozenIdentity:                prefixedSHA256(result.FrozenIdentity),
		AltitudeM:                     altitude,
		LTANHours:                     ltan,
		IlluminationSunlitFraction:    published.IlluminationSunlitFraction,
		EclipseDurationS:              published.EclipseDurationS,
		ArrayGenerationW:              published.ArrayGenerationW,
		BusLoadW:                      published.BusLoadW,
		PowerMarginW:                  published.PowerMarginW,
		EclipseVerdict:                published.EclipseVerdict,
		BodyTemperatureEnvelopeLowK:   published.BodyTemperatureEnvelopeLowK,
		BodyTemperatureEnvelopeHighK:  published.BodyTemperatureEnvelopeHighK,
		ArrayTemperatureEnvelopeLowK:  published.ArrayTemperatureEnvelopeLowK,
		ArrayTemperatureEnvelopeHighK: published.ArrayTemperatureEnvelopeHighK,
	}, nil
}
