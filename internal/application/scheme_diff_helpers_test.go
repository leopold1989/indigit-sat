package application

import (
	"strings"
	"testing"
)

func TestSchemeDiffHelpersAndIdenticalMarkdown(t *testing.T) {
	if schemeDiffLeafValue("1", false) != reportMissing {
		t.Fatal("缺侧叶子应写成 missing")
	}
	if schemeDiffLeafValue("500000", true) != "500000" {
		t.Fatal("在侧叶子应保留原文")
	}
	if schemeDiffBoolWord(true) != "true" || schemeDiffBoolWord(false) != "false" {
		t.Fatal("identical 用词不对")
	}
	if markdownTableCell("") != reportMissing {
		t.Fatal("空表格单元应写成 missing")
	}
	if got := markdownTableCell("a|b\nc"); got != "a\\|b c" {
		t.Fatalf("表格转义 = %q", got)
	}

	report, err := DiffSchemes("../../configs/schemes/scheme-a.json", "../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	md := FormatSchemeDiffReportMarkdown(report)
	if !strings.Contains(md, "- 无\n") || !strings.Contains(md, "identical: true") {
		t.Fatalf("同方案 markdown 应写明无差异\n%s", md)
	}
	if !strings.Contains(md, "simulated") || !strings.Contains(md, "unverified") {
		t.Fatal("差异报告应保持 simulated 与 unverified")
	}
	if !strings.Contains(md, "SAT-REQ-007: not_satisfied") || !strings.Contains(md, "Stage F: not_met") {
		t.Fatal("差异报告应保持阶段边界")
	}

	entries := diffSchemeLeaves(
		map[string]string{"orbit.altitude_m.value": "500000", "id": "scheme-a"},
		map[string]string{"id": "scheme-a", "launch.mass_kg.value": "12"},
	)
	if len(entries) != 2 {
		t.Fatalf("单侧键差异 = %#v", entries)
	}
	foundMissingBase, foundMissingHead := false, false
	for _, entry := range entries {
		if entry.Path == "launch.mass_kg.value" && entry.Base == reportMissing && entry.Head == "12" {
			foundMissingBase = true
		}
		if entry.Path == "orbit.altitude_m.value" && entry.Head == reportMissing && entry.Base == "500000" {
			foundMissingHead = true
		}
	}
	if !foundMissingBase || !foundMissingHead {
		t.Fatalf("单侧缺失未写成 missing: %#v", entries)
	}

	if _, err := DiffSchemeSources(
		SchemeDiffSource{Path: "../../configs/schemes/scheme-a.json"},
		SchemeDiffSource{Path: "../../configs/missing-scheme.json"},
	); err == nil {
		t.Fatal("缺失对照文件应拒绝")
	}
}
