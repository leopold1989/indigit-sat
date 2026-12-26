package application

import (
	"fmt"
	"strings"
)

// FormatSchemeValidationText 写出确定性中文文本。末尾保留换行。
func FormatSchemeValidationText(report *SchemeValidationReport) string {
	if report == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 方案校验\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", report.Command)
	fmt.Fprintf(&b, "- 总体: %s\n", reportOverallWord(report.OK))
	fmt.Fprintf(&b, "- source_sha256: `%s`\n", emptyAsMissing(report.SourceSHA256))
	if report.OK && report.Summary != nil {
		s := report.Summary
		fmt.Fprintf(&b, "- 方案 ID: `%s`\n", s.SchemeID)
		fmt.Fprintf(&b, "- 名称: %s\n", s.Name)
		fmt.Fprintf(&b, "- 轨道高度: %s m\n", formatSchemeNumber(s.AltitudeM))
		fmt.Fprintf(&b, "- 升交点地方时 LTAN: %s h\n", formatSchemeNumber(s.LTANHours))
		fmt.Fprintf(&b, "- node_kind: `%s`\n", s.NodeKind)
		fmt.Fprintf(&b, "- 日照负载: %s W\n", formatSchemeNumber(s.SunlitLoadW))
		fmt.Fprintf(&b, "- 地影负载: %s W\n", formatSchemeNumber(s.EclipseLoadW))
		fmt.Fprintf(&b, "- 母线负载: %s\n", formatBusLoadText(s.BusLoadW))
		fmt.Fprintf(&b, "- 帆板数量: %d\n", s.ArrayCount)
		fmt.Fprintf(&b, "- 帆板平面面积合计: %s m²\n", formatSchemeNumber(s.ArrayAreaM2))
		fmt.Fprintf(&b, "- 蓄电池容量: %s J\n", formatSchemeNumber(s.BatteryCapacityJ))
		fmt.Fprintf(&b, "- 蓄电池可用比例: %s\n", formatSchemeNumber(s.BatteryUsableFraction))
		fmt.Fprintf(&b, "- 蓄电池充放电效率: %s\n", formatSchemeNumber(s.BatteryChargeEfficiency))
		fmt.Fprintf(&b, "- frozen_identity: `%s`\n", emptyAsMissing(report.FrozenIdentity))
	} else {
		fmt.Fprintf(&b, "- frozen_identity: missing\n")
	}
	fmt.Fprintf(&b, "\n## 诊断\n\n")
	if len(report.Errors) == 0 {
		fmt.Fprintf(&b, "- 无\n")
	} else {
		for _, issue := range report.Errors {
			fmt.Fprintf(&b, "- `%s`: %s\n", emptyAsMissing(issue.Path), issue.Reason)
		}
	}
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, report.Honesty)
	fmt.Fprintf(&b, "\n校验通过只代表输入格式与工程约束成立，不是科学验收。\n")
	fmt.Fprintf(&b, "本报告不含时间戳、主机名或绝对磁盘路径。\n")
	return b.String()
}

// FormatSchemeValidationJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
// 该入口保留既有报告结构，供内部复算；命令行 --format json 使用 FormatSchemeValidationDiagnosticJSON。
func FormatSchemeValidationJSON(report *SchemeValidationReport) ([]byte, error) {
	if report == nil {
		return nil, fmt.Errorf("校验报告为空")
	}
	return encodeReportJSONBytes(report)
}
