package application

import (
	"fmt"
	"strings"
)

// FormatTradePackDiffMarkdown 写出确定性中文 Markdown。末尾保留换行。
func FormatTradePackDiffMarkdown(diff TradePackDiff) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 权衡资料包差异\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", tradePackDiffHeadline)
	fmt.Fprintf(&b, "- 基线资料包: `%s`\n", diff.BasePackName)
	fmt.Fprintf(&b, "- 对照资料包: `%s`\n", diff.HeadPackName)
	fmt.Fprintf(&b, "- 资料包名称: %s\n", diff.PackNameStatus)
	fmt.Fprintf(&b, "- 基线 spec_sha256: `%s`\n", diff.BaseSpecSHA256)
	fmt.Fprintf(&b, "- 对照 spec_sha256: `%s`\n", diff.HeadSpecSHA256)
	fmt.Fprintf(&b, "- 清单 spec_sha256: %s\n\n", diff.SpecSHA256Status)

	writeHonestyMarkdown(&b, diff.Honesty)

	fmt.Fprintf(&b, "\n## 方案身份汇总\n\n")
	writeTradePackDiffSummaryMarkdown(&b, diff.SchemeSummary)
	fmt.Fprintf(&b, "\n## 方案身份\n\n")
	writeMarkdownTableHead(&b, "方案编号", "状态", "基线冻结身份", "对照冻结身份", "基线源 SHA-256", "对照源 SHA-256")
	for _, scheme := range diff.Schemes {
		writeMarkdownTableRow(&b,
			tradePackMarkdownCode(scheme.ID),
			tradePackMarkdownCode(scheme.Status),
			tradePackMarkdownCode(emptyAsMissing(scheme.BaseFrozenIdentity)),
			tradePackMarkdownCode(emptyAsMissing(scheme.HeadFrozenIdentity)),
			tradePackMarkdownCode(emptyAsMissing(scheme.BaseSourceSHA256)),
			tradePackMarkdownCode(emptyAsMissing(scheme.HeadSourceSHA256)),
		)
	}

	fmt.Fprintf(&b, "\n## 产物汇总\n\n")
	writeTradePackDiffSummaryMarkdown(&b, diff.FileSummary)
	fmt.Fprintf(&b, "\n## 产物\n\n")
	writeMarkdownTableHead(&b, "路径", "状态", "基线 SHA-256", "对照 SHA-256", "基线字节", "对照字节")
	for _, file := range diff.Files {
		writeMarkdownTableRow(&b,
			tradePackMarkdownCode(file.Path),
			tradePackMarkdownCode(file.Status),
			tradePackMarkdownCode(emptyAsMissing(file.BaseSHA256)),
			tradePackMarkdownCode(emptyAsMissing(file.HeadSHA256)),
			bytesCell(file.Status, file.BaseBytes, true),
			bytesCell(file.Status, file.HeadBytes, false),
		)
	}
	fmt.Fprintf(&b, "\n本报告只记录逻辑身份、清单元信息与相对路径，不含时间戳、主机名或绝对磁盘路径。\n")
	return b.String()
}

// FormatTradePackDiffJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatTradePackDiffJSON(diff TradePackDiff) ([]byte, error) {
	return encodeReportJSONBytes(diff)
}

func writeTradePackDiffSummaryMarkdown(b *strings.Builder, summary TradePackDiffSummary) {
	fmt.Fprintf(b, "- unchanged: %d\n", summary.Unchanged)
	fmt.Fprintf(b, "- changed: %d\n", summary.Changed)
	fmt.Fprintf(b, "- added: %d\n", summary.Added)
	fmt.Fprintf(b, "- removed: %d\n", summary.Removed)
}

func bytesCell(status string, n int, baseSide bool) string {
	if baseSide && status == TradePackDiffAdded {
		return reportMissing
	}
	if !baseSide && status == TradePackDiffRemoved {
		return reportMissing
	}
	return fmt.Sprintf("%d", n)
}
