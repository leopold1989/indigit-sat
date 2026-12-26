package application

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func formatMarkdownJSONReport(format string, markdown func() string, jsonText func() (string, error)) (string, error) {
	switch format {
	case ReportFormatMarkdown, "":
		return markdown(), nil
	case ReportFormatJSON:
		return jsonText()
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 markdown 或 json"}
	}
}

func formatTabularReport(format string, markdown func() string, jsonText func() (string, error), csvText func() (string, error)) (string, error) {
	switch format {
	case ReportFormatMarkdown, "":
		return markdown(), nil
	case ReportFormatJSON:
		return jsonText()
	case ReportFormatCSV:
		return csvText()
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 markdown、json 或 csv"}
	}
}

func writeHonestyCSV(row []string, start int, honesty ReportHonesty) {
	row[start] = honesty.OutputMarking
	row[start+1] = honesty.ScientificStatus
	row[start+2] = honesty.SatReq007
	row[start+3] = honesty.StageF
}

func writeSweepBaselineMarkdown(b *strings.Builder, headline, modelID, scientificStatus, outputMarking, nodeKind, baselineName, baselineID, frozenIdentity, sourceSHA256 string) {
	writeMarkdownQuotedField(b, "- 命令: ", headline)
	writeMarkdownQuotedField(b, "- 模型: ", modelID)
	writeMarkdownQuotedField(b, "- 科学状态: ", scientificStatus)
	writeMarkdownQuotedField(b, "- 输出标记: ", outputMarking)
	writeMarkdownQuotedField(b, "- 节点地方时: ", nodeKind)
	b.WriteString("- 基线方案: `")
	b.WriteString(baselineName)
	b.WriteString("`（`")
	b.WriteString(baselineID)
	b.WriteString("`）\n")
	writeMarkdownQuotedField(b, "- 基线冻结身份: ", frozenIdentity)
	writeMarkdownQuotedField(b, "- 基线源 SHA-256: ", sourceSHA256)
}

type sweepPublishedCells struct {
	FrozenIdentity string
	publishedRunQuantities
	TempMinC string
	TempMaxC string
}

func extractSweepPublishedCells(result Result) (sweepPublishedCells, error) {
	published, err := extractPublishedRunQuantities(result)
	if err != nil {
		return sweepPublishedCells{}, err
	}
	tempMin, tempMax := envelopeCelsius(result)
	return sweepPublishedCells{
		FrozenIdentity:         prefixedSHA256(result.FrozenIdentity),
		publishedRunQuantities: published,
		TempMinC:               tempMin,
		TempMaxC:               tempMax,
	}, nil
}

const reportMissing = "missing"

// reportHonestyLead 是报告诚实说明共用的前缀。后半句按命令各自补上，拼出的原文必须与原先逐字节一致。
const reportHonestyLead = "计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。"

func reportOverallWord(ok bool) string {
	if ok {
		return "通过"
	}
	return "未通过"
}

func emptyAsMissing(value string) string {
	if value == "" {
		return reportMissing
	}
	return value
}

// readSchemeJSONFile 只读读取一份方案 JSON 原文。空路径、缺失文件和读失败都返回带路径标签的 InputError。
func readSchemeJSONFile(path, label string) ([]byte, error) {
	if strings.TrimSpace(path) == "" {
		return nil, &core.InputError{Path: label, Reason: "路径不能为空"}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &core.InputError{Path: label, Reason: "文件不存在"}
		}
		return nil, &core.InputError{Path: label, Reason: "无法读取方案文件"}
	}
	return raw, nil
}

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
	return encodeReportJSONBytesCap(v, 8192)
}

func encodeReportJSONBytesCap(v any, capacity int) ([]byte, error) {
	var buf bytes.Buffer
	buf.Grow(capacity)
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

func encodeReportJSONCap(v any, capacity int) (string, error) {
	body, err := encodeReportJSONBytesCap(v, capacity)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func writeHonestyMarkdown(b *strings.Builder, honesty ReportHonesty) {
	b.WriteString("## 诚实与边界\n\n- output_marking: ")
	b.WriteString(honesty.OutputMarking)
	b.WriteString("\n- scientific_status: ")
	b.WriteString(honesty.ScientificStatus)
	b.WriteString("\n- SAT-REQ-007: ")
	b.WriteString(honesty.SatReq007)
	b.WriteString("\n- Stage F: ")
	b.WriteString(honesty.StageF)
	b.WriteString("\n- ")
	b.WriteString(honesty.Note)
	b.WriteString("\n")
}

func writeNotesMarkdown(b *strings.Builder, heading string, notes []string) {
	if len(notes) == 0 {
		return
	}
	b.WriteString("\n## ")
	b.WriteString(heading)
	b.WriteString("\n\n")
	for _, note := range notes {
		b.WriteString("- ")
		b.WriteString(note)
		b.WriteString("\n")
	}
}

func writeMarkdownQuotedField(b *strings.Builder, prefix, value string) {
	b.WriteString(prefix)
	b.WriteString("`")
	b.WriteString(value)
	b.WriteString("`\n")
}

func writeReportCSVRows(header []string, n int, fill func(i int, row []string)) (string, error) {
	var buf bytes.Buffer
	buf.Grow(48 * (len(header) + 1) * (n + 1))
	w := csv.NewWriter(&buf)
	if err := w.Write(header); err != nil {
		return "", err
	}
	row := make([]string, len(header))
	for i := 0; i < n; i++ {
		fill(i, row)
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
