package application

import (
	"fmt"
	"strings"
)

// FormatSchemeDiffReport 按格式写出差异报告。未知格式拒绝。空格式视为 markdown。
func FormatSchemeDiffReport(report SchemeDiffReport, format string) (string, error) {
	return formatMarkdownJSONReport(format, func() string {
		return FormatSchemeDiffReportMarkdown(report)
	}, func() (string, error) {
		return FormatSchemeDiffReportJSON(report)
	})
}

// FormatSchemeDiffReportMarkdown 写出确定性中文工程差异表。不作主观排名或优劣评判。末尾保留换行。
func FormatSchemeDiffReportMarkdown(report SchemeDiffReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 方案参数差异\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", report.Command)
	writeMarkdownQuotedField(&b, "- 基线路径: ", emptyAsMissing(report.Base.Path))
	writeMarkdownQuotedField(&b, "- 对照路径: ", emptyAsMissing(report.Head.Path))
	writeMarkdownQuotedField(&b, "- 基线 scheme_id: ", emptyAsMissing(report.Base.SchemeID))
	writeMarkdownQuotedField(&b, "- 对照 scheme_id: ", emptyAsMissing(report.Head.SchemeID))
	writeMarkdownQuotedField(&b, "- 基线 source_sha256: ", emptyAsMissing(report.Base.SourceSHA256))
	writeMarkdownQuotedField(&b, "- 对照 source_sha256: ", emptyAsMissing(report.Head.SourceSHA256))
	writeMarkdownQuotedField(&b, "- 基线 frozen_identity: ", emptyAsMissing(report.Base.FrozenIdentity))
	writeMarkdownQuotedField(&b, "- 对照 frozen_identity: ", emptyAsMissing(report.Head.FrozenIdentity))
	fmt.Fprintf(&b, "- identical: %s\n", schemeDiffBoolWord(report.Identical))
	fmt.Fprintf(&b, "- 变更条目数: %d\n\n", report.ChangeCount)

	writeHonestyMarkdown(&b, report.Honesty)

	fmt.Fprintf(&b, "\n## 参数差异\n\n")
	if len(report.Entries) == 0 {
		fmt.Fprintf(&b, "- 无\n")
	} else {
		fmt.Fprintf(&b, "| 路径 | 基线 | 对照 |\n")
		fmt.Fprintf(&b, "|---|---|---|\n")
		for _, entry := range report.Entries {
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n",
				markdownTableCell(entry.Path),
				markdownTableCell(entry.Base),
				markdownTableCell(entry.Head),
			)
		}
	}
	fmt.Fprintf(&b, "\n本报告只列出静态方案输入 JSON 的字段差异，不含时间戳或主机名。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatSchemeDiffReportJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatSchemeDiffReportJSON(report SchemeDiffReport) (string, error) {
	return encodeReportJSON(report)
}

func schemeDiffBoolWord(ok bool) string {
	if ok {
		return "true"
	}
	return "false"
}

func markdownTableCell(value string) string {
	if value == "" {
		return reportMissing
	}
	replaced := strings.ReplaceAll(value, "\n", " ")
	replaced = strings.ReplaceAll(replaced, "|", "\\|")
	return replaced
}
