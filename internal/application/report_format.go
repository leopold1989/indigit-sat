package application

import (
	"fmt"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// FormatCompareReport 按格式写出报告。md 与 markdown 都写出同一份中文 Markdown。未知格式拒绝。
func FormatCompareReport(report CompareReport, format string) (string, error) {
	normalized, err := normalizeCompareReportFormat(format)
	if err != nil {
		return "", err
	}
	return formatMarkdownJSONReport(normalized, func() string {
		return FormatCompareReportMarkdown(report)
	}, func() (string, error) {
		return FormatCompareReportJSON(report)
	})
}

func normalizeCompareReportFormat(format string) (string, error) {
	switch format {
	case "", ReportFormatMD, ReportFormatMarkdown:
		return ReportFormatMarkdown, nil
	case ReportFormatJSON:
		return ReportFormatJSON, nil
	default:
		return "", &core.InputError{Path: "format", Reason: "只能是 md、markdown 或 json"}
	}
}

// FormatCompareReportMarkdown 写出中文 Markdown 报告。
func FormatCompareReportMarkdown(report CompareReport) string {
	var b strings.Builder
	b.Grow(4096 + len(report.Honesty.Note))
	fmt.Fprintf(&b, "# 方案对比报告\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", report.Headline)
	fmt.Fprintf(&b, "- 模型: `%s`\n", report.ModelID)
	fmt.Fprintf(&b, "- 科学状态: `%s`\n", report.ScientificStatus)
	fmt.Fprintf(&b, "- 输出标记: `%s`\n", report.OutputMarking)
	fmt.Fprintf(&b, "- 节点地方时: `%s`\n", report.NodeKind)
	fmt.Fprintf(&b, "- 差值类别: `%s`\n", report.DifferenceClass)
	fmt.Fprintf(&b, "- 单因素: `%s`\n\n", report.SingleFactor)

	fmt.Fprintf(&b, "## 方案身份\n\n")
	fmt.Fprintf(&b, "| 侧 | 方案编号 | 冻结身份 | 源 SHA-256 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|\n")
	fmt.Fprintf(&b, "| 方案 A | `%s` | `%s` | `%s` |\n", report.SchemeA.ID, report.SchemeA.FrozenIdentity, report.SchemeA.SourceSHA256)
	fmt.Fprintf(&b, "| 方案 B | `%s` | `%s` | `%s` |\n\n", report.SchemeB.ID, report.SchemeB.FrozenIdentity, report.SchemeB.SourceSHA256)

	fmt.Fprintf(&b, "## 关键输入参数差异\n\n")
	if len(report.ChangedInputs) == 0 {
		fmt.Fprintf(&b, "没有可比较的物理输入差。\n\n")
	} else {
		fmt.Fprintf(&b, "| 路径 | 方案 A | 方案 B |\n")
		fmt.Fprintf(&b, "|---|---|---|\n")
		for _, item := range report.ChangedInputs {
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n", item.Path, item.SchemeA, item.SchemeB)
		}
		fmt.Fprintf(&b, "\n")
	}

	fmt.Fprintf(&b, "## 核心对照\n\n")
	writeMarkdownQuantityTable(&b, report.Core)

	fmt.Fprintf(&b, "## 其余已发表对照量\n\n")
	writeMarkdownQuantityTable(&b, report.Remaining)

	fmt.Fprintf(&b, "## 辅助量\n\n")
	writeMarkdownQuantityTable(&b, report.Auxiliary)

	fmt.Fprintf(&b, "## 能量/功率账本\n\n")
	writeMarkdownQuantityTable(&b, report.Ledger)

	fmt.Fprintf(&b, "## 地影焦耳\n\n")
	writeMarkdownQuantityTable(&b, report.Eclipse)
	fmt.Fprintf(&b, "- 方案 A 地影结论: `%s`\n", report.VerdictA)
	fmt.Fprintf(&b, "- 方案 B 地影结论: `%s`\n\n", report.VerdictB)

	if len(report.Unchanged) > 0 {
		fmt.Fprintf(&b, "## 不变的量\n\n")
		fmt.Fprintf(&b, "%s\n\n", strings.Join(report.Unchanged, "、"))
	}

	fmt.Fprintf(&b, "## 诚实与边界\n\n")
	fmt.Fprintf(&b, "- `%s`\n", report.Honesty.OutputMarking)
	fmt.Fprintf(&b, "- `%s`\n", report.Honesty.ScientificStatus)
	fmt.Fprintf(&b, "- SAT-REQ-007: %s\n", report.Honesty.SatReq007)
	fmt.Fprintf(&b, "- Stage F: %s\n", report.Honesty.StageF)
	fmt.Fprintf(&b, "- %s\n", report.Honesty.Note)
	if len(report.Notes) > 0 {
		fmt.Fprintf(&b, "\n## 对照说明\n\n")
		for _, note := range report.Notes {
			fmt.Fprintf(&b, "- %s\n", note)
		}
	}
	if len(report.Sweeps) > 0 {
		writeCompareSweepAppendix(&b, report.Sweeps)
	}
	return b.String()
}

func writeMarkdownQuantityTable(b *strings.Builder, rows []ReportQuantity) {
	fmt.Fprintf(b, "| 量 | 单位 | 标记 | 方案 A | 方案 B | 差值 | 方向 |\n")
	fmt.Fprintf(b, "|---|---|---|---|---|---|---|\n")
	for _, row := range rows {
		fmt.Fprintf(b, "| `%s` | %s | %s | %s | %s | %s | %s |\n",
			row.Name, row.Unit, row.Marking, row.SchemeA, row.SchemeB, row.Difference, directionLabel(row.Direction))
	}
	fmt.Fprintf(b, "\n")
}

func directionLabel(direction string) string {
	switch direction {
	case DirectionIncrease:
		return "方案 B 高于方案 A"
	case DirectionDecrease:
		return "方案 B 低于方案 A"
	case DirectionUnchanged:
		return "不变"
	default:
		return "缺失"
	}
}

// FormatCompareReportJSON 写出确定性 JSON。字段顺序由结构体决定。
func FormatCompareReportJSON(report CompareReport) (string, error) {
	return encodeReportJSONCap(report, 16*1024)
}
