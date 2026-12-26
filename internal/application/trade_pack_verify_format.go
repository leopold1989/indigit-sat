package application

import (
	"fmt"
	"strings"
)

// FormatTradePackVerifyText 写出确定性中文文本。末尾保留换行。
func FormatTradePackVerifyText(report *TradePackVerifyReport) string {
	if report == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 权衡资料包核验\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", report.Command)
	fmt.Fprintf(&b, "- 资料包: `%s`\n", report.PackName)
	fmt.Fprintf(&b, "- spec_sha256: `%s`\n", report.SpecSHA256)
	fmt.Fprintf(&b, "- 总体: %s\n", reportOverallWord(report.OK))
	fmt.Fprintf(&b, "- 通过: %d\n", report.Passed)
	fmt.Fprintf(&b, "- 失败: %d\n", report.Failed)
	fmt.Fprintf(&b, "- 合计: %d\n\n", report.Total)

	fmt.Fprintf(&b, "## 检查项\n\n")
	writeMarkdownTableHead(&b, "编号", "类别", "路径", "字段", "结果", "详情")
	for _, check := range report.Checks {
		writeMarkdownTableRow(&b,
			tradePackMarkdownCode(check.ID),
			tradePackMarkdownCode(check.Kind),
			tradePackMarkdownCode(emptyAsMissing(check.Path)),
			tradePackMarkdownCode(emptyAsMissing(check.Field)),
			tradePackVerifyCheckWord(check.OK),
			check.Detail,
		)
	}
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, report.Honesty)
	fmt.Fprintf(&b, "\n本报告只记录相对路径与核验结论，不含时间戳、主机名或绝对磁盘路径。\n")
	return b.String()
}

// FormatTradePackVerifyJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatTradePackVerifyJSON(report *TradePackVerifyReport) ([]byte, error) {
	if report == nil {
		return nil, fmt.Errorf("核验报告为空")
	}
	return encodeReportJSONBytes(report)
}

func tradePackVerifyCheckWord(ok bool) string {
	if ok {
		return "通过"
	}
	return "未通过"
}
