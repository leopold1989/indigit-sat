package application

import (
	"fmt"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func publishedMarked(rows []Marked, name string) (string, error) {
	for _, row := range rows {
		if row.Name != name {
			continue
		}
		if row.Present && !umath.Finite(row.Value) {
			return "", fmt.Errorf("%s 不是有限数", name)
		}
		return cell(row.Present, row.Value), nil
	}
	return "", fmt.Errorf("运行结果缺少 %s", name)
}

func publishedLedger(book ledger.Ledger, name string) (string, error) {
	for _, row := range book.Terms {
		if row.Name != name {
			continue
		}
		if row.Present && !umath.Finite(row.Value) {
			return "", fmt.Errorf("%s 不是有限数", name)
		}
		return cell(row.Present, row.Value), nil
	}
	return "", fmt.Errorf("账本缺少 %s", name)
}

func publishedEclipseVerdict(result Result) string {
	if result.Eclipse.Verdict == "" {
		return reportMissing
	}
	return result.Eclipse.Verdict
}

func extractPublishedRunQuantities(result Result) (publishedRunQuantities, error) {
	sunlit, err := publishedMarked(result.Values, "illumination_sunlit_fraction")
	if err != nil {
		return publishedRunQuantities{}, err
	}
	eclipse, err := publishedMarked(result.Values, "eclipse_duration_s")
	if err != nil {
		return publishedRunQuantities{}, err
	}
	generation, err := publishedLedger(result.Ledger, "array_generation_w")
	if err != nil {
		return publishedRunQuantities{}, err
	}
	busLoad, err := publishedMarked(result.Auxiliary, "bus_load_w")
	if err != nil {
		return publishedRunQuantities{}, err
	}
	margin, err := publishedMarked(result.Values, "power_margin_w")
	if err != nil {
		return publishedRunQuantities{}, err
	}
	bodyLow, err := publishedMarked(result.Values, ledger.NameBodyTemperatureLow)
	if err != nil {
		return publishedRunQuantities{}, err
	}
	bodyHigh, err := publishedMarked(result.Values, ledger.NameBodyTemperatureHigh)
	if err != nil {
		return publishedRunQuantities{}, err
	}
	arrayLow, err := publishedMarked(result.Values, ledger.NameArrayTemperatureLow)
	if err != nil {
		return publishedRunQuantities{}, err
	}
	arrayHigh, err := publishedMarked(result.Values, ledger.NameArrayTemperatureHigh)
	if err != nil {
		return publishedRunQuantities{}, err
	}
	return publishedRunQuantities{
		IlluminationSunlitFraction:    sunlit,
		EclipseDurationS:              eclipse,
		ArrayGenerationW:              generation,
		BusLoadW:                      busLoad,
		PowerMarginW:                  margin,
		BodyTemperatureEnvelopeLowK:   bodyLow,
		BodyTemperatureEnvelopeHighK:  bodyHigh,
		ArrayTemperatureEnvelopeLowK:  arrayLow,
		ArrayTemperatureEnvelopeHighK: arrayHigh,
		EclipseVerdict:                publishedEclipseVerdict(result),
	}, nil
}
