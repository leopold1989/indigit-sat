package application

import (
	"fmt"
	"strings"
)

// FormatDoctorReportMarkdown 写出简洁的中文自检报告。
func FormatDoctorReportMarkdown(report DoctorReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 仓库自检\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", doctorHeadline)
	fmt.Fprintf(&b, "- 根目录: `%s`\n", report.Root)
	fmt.Fprintf(&b, "- Go 版本: `%s`\n", report.GoVersion)
	fmt.Fprintf(&b, "- 平台: `%s`\n", report.Platform)
	fmt.Fprintf(&b, "- 总体: %s\n", reportOverallWord(report.OK))
	fmt.Fprintf(&b, "- 通过: %d\n", report.Passed)
	fmt.Fprintf(&b, "- 失败: %d\n", report.Failed)
	fmt.Fprintf(&b, "- 合计: %d\n\n", report.Total)

	fmt.Fprintf(&b, "## 检查项\n\n")
	fmt.Fprintf(&b, "| 编号 | 名称 | 结果 | 详情 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|\n")
	for _, check := range report.Checks {
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", check.ID, check.Name, doctorCheckWord(check.OK), check.Detail)
	}
	fmt.Fprintf(&b, "\n")

	writeHonestyMarkdown(&b, report.Honesty)
	return b.String()
}

// FormatDoctorReportJSON 写出确定性 JSON。字段顺序由结构体决定。
func FormatDoctorReportJSON(report DoctorReport) (string, error) {
	return encodeReportJSON(report)
}

func doctorCheckWord(ok bool) string {
	if ok {
		return "通过"
	}
	return "失败"
}
