package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// FormatTradePackSummaryReport 按格式写出资料包摘要。未知格式拒绝。空格式视为 text。
func FormatTradePackSummaryReport(summary TradePackSummary, format string) (string, error) {
	switch format {
	case ReportFormatText, "":
		return FormatTradePackSummaryReportText(summary), nil
	case ReportFormatMarkdown:
		return FormatTradePackSummaryReportMarkdown(summary), nil
	case ReportFormatJSON:
		return FormatTradePackSummaryReportJSON(summary)
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 text、markdown 或 json"}
	}
}

// FormatTradePackSummaryReportText 写出确定性中文文本。末尾保留换行。
func FormatTradePackSummaryReportText(summary TradePackSummary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "权衡资料包摘要\n")
	fmt.Fprintf(&b, "命令: %s\n", summary.Command)
	fmt.Fprintf(&b, "资料包: %s\n", emptyAsMissing(summary.PackName))
	fmt.Fprintf(&b, "spec_sha256: %s\n", emptyAsMissing(summary.SpecSHA256))
	fmt.Fprintf(&b, "产物数量: %d\n", summary.ArtifactCount)
	fmt.Fprintf(&b, "总字节数: %d\n", summary.TotalBytes)
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "按类别计数\n")
	for _, item := range summary.KindCounts {
		fmt.Fprintf(&b, "- %s: %d 份, %d 字节\n", item.Kind, item.Count, item.Bytes)
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "方案冻结身份\n")
	if len(summary.Schemes) == 0 {
		fmt.Fprintf(&b, "- missing\n")
	}
	for i, scheme := range summary.Schemes {
		fmt.Fprintf(&b, "%d. scheme_id: %s\n", i+1, emptyAsMissing(scheme.SchemeID))
		fmt.Fprintf(&b, "   frozen_identity: %s\n", emptyAsMissing(scheme.FrozenIdentity))
		fmt.Fprintf(&b, "   source_sha256: %s\n", emptyAsMissing(scheme.SourceSHA256))
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "产物索引\n")
	for i, artifact := range summary.Artifacts {
		fmt.Fprintf(&b, "%d. path: %s\n", i+1, emptyAsMissing(artifact.Path))
		fmt.Fprintf(&b, "   kind: %s\n", emptyAsMissing(artifact.Kind))
		fmt.Fprintf(&b, "   bytes: %d\n", artifact.Bytes)
		fmt.Fprintf(&b, "   sha256_prefix: %s\n", tradePackSHA256Prefix(artifact.SHA256))
	}
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "output_marking: %s\n", summary.Honesty.OutputMarking)
	fmt.Fprintf(&b, "scientific_status: %s\n", summary.Honesty.ScientificStatus)
	fmt.Fprintf(&b, "SAT-REQ-007: %s\n", summary.Honesty.SatReq007)
	fmt.Fprintf(&b, "Stage F: %s\n", summary.Honesty.StageF)
	fmt.Fprintf(&b, "%s\n", summary.Honesty.Note)
	fmt.Fprintf(&b, "本报告只记录相对路径与清单元数据，不含时间戳、主机名或绝对磁盘路径。\n")
	fmt.Fprintf(&b, "本命令仅展示静态清单摘要。完整性与磁盘哈希校验请运行 sat verify-pack。这不是科学验收。\n")
	return b.String()
}

// FormatTradePackSummaryReportMarkdown 写出确定性中文 Markdown。末尾保留换行。
func FormatTradePackSummaryReportMarkdown(summary TradePackSummary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 权衡资料包摘要\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", summary.Command)
	writeMarkdownQuotedField(&b, "- 资料包: ", emptyAsMissing(summary.PackName))
	writeMarkdownQuotedField(&b, "- spec_sha256: ", emptyAsMissing(summary.SpecSHA256))
	fmt.Fprintf(&b, "- 产物数量: %d\n", summary.ArtifactCount)
	fmt.Fprintf(&b, "- 总字节数: %d\n", summary.TotalBytes)
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, summary.Honesty)
	fmt.Fprintf(&b, "\n## 按类别计数\n\n")
	writeMarkdownTableHead(&b, "类别", "数量", "字节数")
	for _, item := range summary.KindCounts {
		writeMarkdownTableRow(&b, tradePackMarkdownCode(markdownTableCell(item.Kind)), fmt.Sprintf("%d", item.Count), fmt.Sprintf("%d", item.Bytes))
	}
	fmt.Fprintf(&b, "\n## 方案冻结身份\n\n")
	writeMarkdownTableHead(&b, "方案编号", "冻结身份", "源 SHA-256")
	if len(summary.Schemes) == 0 {
		writeMarkdownTableRow(&b, reportMissing, reportMissing, reportMissing)
	}
	for _, scheme := range summary.Schemes {
		writeMarkdownTableRow(&b,
			tradePackMarkdownCode(markdownTableCell(emptyAsMissing(scheme.SchemeID))),
			tradePackMarkdownCode(markdownTableCell(emptyAsMissing(scheme.FrozenIdentity))),
			tradePackMarkdownCode(markdownTableCell(emptyAsMissing(scheme.SourceSHA256))),
		)
	}
	fmt.Fprintf(&b, "\n## 产物索引\n\n")
	writeMarkdownTableHead(&b, "相对路径", "类别", "字节数", "SHA-256 前缀")
	for _, artifact := range summary.Artifacts {
		writeMarkdownTableRow(&b,
			tradePackMarkdownCode(markdownTableCell(emptyAsMissing(artifact.Path))),
			tradePackMarkdownCode(markdownTableCell(emptyAsMissing(artifact.Kind))),
			fmt.Sprintf("%d", artifact.Bytes),
			tradePackMarkdownCode(markdownTableCell(tradePackSHA256Prefix(artifact.SHA256))),
		)
	}
	fmt.Fprintf(&b, "\n本报告只记录相对路径与清单元数据，不含时间戳、主机名或绝对磁盘路径。\n")
	fmt.Fprintf(&b, "本命令仅展示静态清单摘要。完整性与磁盘哈希校验请运行 sat verify-pack。这不是科学验收。\n")
	return b.String()
}

// FormatTradePackSummaryReportJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatTradePackSummaryReportJSON(summary TradePackSummary) (string, error) {
	return encodeReportJSON(summary)
}

func tradePackSHA256Prefix(full string) string {
	trimmed := strings.TrimSpace(full)
	if trimmed == "" {
		return reportMissing
	}
	hex := strings.TrimPrefix(trimmed, "sha256:")
	if len(hex) > tradePackSHA256PrefixLen {
		hex = hex[:tradePackSHA256PrefixLen]
	}
	if strings.HasPrefix(trimmed, "sha256:") {
		return "sha256:" + hex
	}
	return hex
}
