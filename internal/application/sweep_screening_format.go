package application

import (
	"fmt"
	"strconv"
	"strings"
)

func (s *SweepScreening) describe() string {
	parts := make([]string, 0, len(s.Constraints))
	for _, c := range s.Constraints {
		parts = append(parts, fmt.Sprintf("%s %s %g %s", c.Metric, c.Operator, c.Threshold, c.Unit))
	}
	return strings.Join(parts, " / ")
}

func (v *SweepVerdict) details() string {
	parts := make([]string, 0, len(v.Checks))
	for _, check := range v.Checks {
		parts = append(parts, check.Metric+"="+check.Status)
	}
	return strings.Join(parts, " / ")
}

func (s *SweepScreening) writeMarkdown(b *strings.Builder, count int, at func(int) (int, *SweepVerdict)) {
	if s == nil {
		return
	}
	fmt.Fprintf(b, "## 采样点筛选\n\n%s\n\n通过（pass）%d，未通过（fail）%d，数据不足（unknown）%d。仅比较已发表采样值。\n\n", s.describe(), s.Pass, s.Fail, s.Unknown)
	b.WriteString("| # | 结果 | 逐项判定 |\n|---|---|---|\n")
	for i := 0; i < count; i++ {
		index, verdict := at(i)
		if verdict != nil {
			fmt.Fprintf(b, "| %d | %s | %s |\n", index, verdict.Status, verdict.details())
		}
	}
	b.WriteString("\n")
}

func (s *SweepScreening) csvHeader(header []string) []string {
	if s == nil {
		return header
	}
	return append(header, "index", "temp_min_c", "temp_max_c", "constraints", "status", "checks", "pass_count", "fail_count", "unknown_count")
}

func (s *SweepScreening) fillCSV(row []string, index int, point sweepPublishedMetrics) {
	if s == nil || point.Screening == nil {
		return
	}
	values := []string{strconv.Itoa(index), point.TempMinC, point.TempMaxC, s.describe(), point.Screening.Status, point.Screening.details(), strconv.Itoa(s.Pass), strconv.Itoa(s.Fail), strconv.Itoa(s.Unknown)}
	copy(row[len(row)-len(values):], values)
}
