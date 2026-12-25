package application

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

const reportMissing = "missing"

// publishedRunQuantities 是一次 Run 已经发表、扫频和多方案权衡都会抄出的核心量。
// 格子是六位小数或 missing。温度包络只抄已发表的开尔文值。
type publishedRunQuantities struct {
	IlluminationSunlitFraction    string
	EclipseDurationS              string
	ArrayGenerationW              string
	BusLoadW                      string
	PowerMarginW                  string
	BodyTemperatureEnvelopeLowK   string
	BodyTemperatureEnvelopeHighK  string
	ArrayTemperatureEnvelopeLowK  string
	ArrayTemperatureEnvelopeHighK string
	EclipseVerdict                string
}

func defaultReportHonesty(note string) ReportHonesty {
	return ReportHonesty{
		OutputMarking:    core.OutputMarkingSimulated,
		ScientificStatus: core.ScientificStatusUnverified,
		SatReq007:        SatReq007NotSatisfied,
		StageF:           StageFNotMet,
		Note:             note,
	}
}

func encodeReportJSONBytes(v any) ([]byte, error) {
	var buf bytes.Buffer
	buf.Grow(8192)
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeReportJSON(v any) (string, error) {
	body, err := encodeReportJSONBytes(v)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func writeHonestyMarkdown(b *strings.Builder, honesty ReportHonesty) {
	fmt.Fprintf(b, "## 诚实与边界\n\n")
	fmt.Fprintf(b, "- output_marking: %s\n", honesty.OutputMarking)
	fmt.Fprintf(b, "- scientific_status: %s\n", honesty.ScientificStatus)
	fmt.Fprintf(b, "- SAT-REQ-007: %s\n", honesty.SatReq007)
	fmt.Fprintf(b, "- Stage F: %s\n", honesty.StageF)
	fmt.Fprintf(b, "- %s\n", honesty.Note)
}

func writeNotesMarkdown(b *strings.Builder, heading string, notes []string) {
	if len(notes) == 0 {
		return
	}
	fmt.Fprintf(b, "\n## %s\n\n", heading)
	for _, note := range notes {
		fmt.Fprintf(b, "- %s\n", note)
	}
}

func writeReportCSV(header []string, rows [][]string) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(header); err != nil {
		return "", err
	}
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return "", err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func validSourceSHA256(hash string) bool {
	if len(hash) != 64 {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil
}

func requireSourceSHA256(hash string) error {
	if len(hash) != 64 {
		return fmt.Errorf("缺少源文件 SHA-256")
	}
	return nil
}

func prefixedSHA256(hash string) string {
	return "sha256:" + hash
}

func writeCLIHonestyHeader(b *strings.Builder) {
	fmt.Fprintf(b, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(b, "output_marking: %s\n", core.OutputMarkingSimulated)
}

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
