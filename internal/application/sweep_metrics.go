package application

import (
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// envelopeCelsius 把已发表的开尔文包络换成摄氏度。
// 任一低值缺失时 temp_min_c 保持 missing；任一高值缺失时 temp_max_c 保持 missing。
func envelopeCelsius(result Result) (string, string) {
	lows := []string{ledger.NameBodyTemperatureLow, ledger.NameArrayTemperatureLow}
	highs := []string{ledger.NameBodyTemperatureHigh, ledger.NameArrayTemperatureHigh}
	if hasMarked(result.Values, ledger.NameRadiatorTemperatureLow) || hasMarked(result.Values, ledger.NameRadiatorTemperatureHigh) {
		lows = append(lows, ledger.NameRadiatorTemperatureLow)
		highs = append(highs, ledger.NameRadiatorTemperatureHigh)
	}
	return boundCelsius(result.Values, lows, true), boundCelsius(result.Values, highs, false)
}

func hasMarked(rows []Marked, name string) bool {
	_, _, found := sweepMarkedValue(rows, name)
	return found
}

func boundCelsius(rows []Marked, names []string, takeMin bool) string {
	var chosen float64
	seen := false
	for _, name := range names {
		value, present, found := sweepMarkedValue(rows, name)
		if !found || !present {
			return reportMissing
		}
		celsius := value - celsiusOffsetK
		if !umath.Finite(celsius) {
			return reportMissing
		}
		if !seen || (takeMin && celsius < chosen) || (!takeMin && celsius > chosen) {
			chosen = celsius
			seen = true
		}
	}
	if !seen {
		return reportMissing
	}
	return cell(true, chosen)
}

func sweepMarkedValue(rows []Marked, name string) (float64, bool, bool) {
	for _, row := range rows {
		if row.Name == name {
			return row.Value, row.Present, true
		}
	}
	return 0, false, false
}
