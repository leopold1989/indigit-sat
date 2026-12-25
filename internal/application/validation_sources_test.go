package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatValidationRecordFromSourcesPresetsMatchDiskFiles(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	want, err := FormatValidationRecord([]ValidationInput{
		{Scheme: schemeA, SourceSHA256: hashA},
		{Scheme: schemeB, SourceSHA256: hashB},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := FormatValidationRecordFromSources([]SchemeSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-b"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatal("预设验证台账应与磁盘方案路径逐字节一致")
	}
	assertValidationRecordHonesty(t, got)

	fromFile, err := FormatValidationRecordFromSources([]SchemeSource{
		{Path: "../../configs/schemes/scheme-a.json"},
		{Path: "../../configs/schemes/scheme-b.json"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if fromFile != want {
		t.Fatal("路径来源验证台账应与已加载方案逐字节一致")
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/validation-record.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != got {
		t.Fatal("预设验证台账与已发表夹具不一致")
	}
}

func TestFormatValidationRecordFromSourcesMixedOrderMatchesDisk(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	want, err := FormatValidationRecord([]ValidationInput{
		{Scheme: schemeB, SourceSHA256: hashB},
		{Scheme: schemeA, SourceSHA256: hashA},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := FormatValidationRecordFromSources([]SchemeSource{
		{Preset: "scheme-b"},
		{Path: "../../configs/schemes/scheme-a.json"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatal("混用来源应按输入顺序与对应磁盘方案逐字节一致")
	}
	firstB := strings.Index(got, "scheme_id: scheme-b")
	firstA := strings.Index(got, "scheme_id: scheme-a")
	if firstB < 0 || firstA < 0 || firstB > firstA {
		t.Fatalf("混用验证台账未保持输入顺序\n%s", got)
	}
}

func TestFormatValidationRecordFromSourcesPresetIndependentOfWorkingDirectory(t *testing.T) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := FormatValidationRecordFromSources([]SchemeSource{
		{Path: schemeAPath},
		{Path: schemeBPath},
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())
	if _, err := os.Stat("../../configs/schemes/scheme-a.json"); err == nil {
		t.Fatal("临时目录不应还能读到仓库方案相对路径")
	}
	got, err := FormatValidationRecordFromSources([]SchemeSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-b"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatal("跨目录预设验证台账应与绝对路径基线逐字节一致")
	}
	assertValidationRecordHonesty(t, got)
}

func TestFormatValidationRecordFromSourcesSixUPresetsMatchDiskJSON(t *testing.T) {
	cases := [][]string{
		{"scheme-6u-dd"},
		{"scheme-6u-am"},
		{"scheme-a", "scheme-6u-dd"},
		{"scheme-6u-dd", "scheme-6u-am"},
		{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"},
	}
	for _, ids := range cases {
		pathSources := make([]SchemeSource, 0, len(ids))
		presetSources := make([]SchemeSource, 0, len(ids))
		for _, id := range ids {
			pathSources = append(pathSources, SchemeSource{Path: "../../configs/schemes/" + id + ".json"})
			presetSources = append(presetSources, SchemeSource{Preset: id})
		}
		want, err := FormatValidationRecordFromSources(pathSources)
		if err != nil {
			t.Fatalf("%v 磁盘 JSON 应成功: %v", ids, err)
		}
		got, err := FormatValidationRecordFromSources(presetSources)
		if err != nil {
			t.Fatalf("%v 预设应成功: %v", ids, err)
		}
		if got != want {
			t.Fatalf("%v 预设应与对应磁盘 JSON 逐字节一致", ids)
		}
		assertValidationRecordHonesty(t, got)
		for _, id := range ids {
			if !strings.Contains(got, "scheme_id: "+id) {
				t.Fatalf("%v 台账缺少方案编号 %s\n%s", ids, id, got)
			}
		}
	}
}

func TestFormatValidationRecordFromSourcesRejectsDuplicateUnknownAndEmpty(t *testing.T) {
	if _, err := FormatValidationRecordFromSources([]SchemeSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-a"},
	}); err == nil {
		t.Fatal("同一份验证清单里重复方案应拒绝")
	} else if !strings.Contains(err.Error(), "同一份验证清单里方案不能重复") {
		t.Fatalf("重复方案拒绝信息应保持原样: %v", err)
	}

	if _, err := FormatValidationRecordFromSources(nil); err == nil {
		t.Fatal("空清单应拒绝")
	}

	if _, err := FormatValidationRecordFromSources([]SchemeSource{
		{Preset: "scheme-unknown"},
	}); err == nil {
		t.Fatal("未知预设应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") || !strings.Contains(err.Error(), "scheme-6u-dd") {
		t.Fatalf("未知预设错误应列出可用预设: %v", err)
	}

	if _, err := FormatValidationRecordFromSources([]SchemeSource{
		{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"},
	}); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	}
}

func assertValidationRecordHonesty(t *testing.T, text string) {
	t.Helper()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"sat_req_007: not_satisfied",
		"stage_f_exit: not_met",
		"reference_measurement: missing",
		"error: missing",
		"uncertainty: missing",
		"literature_role: input",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("验证台账缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "sat_req_007: satisfied") || strings.Contains(text, "stage_f_exit: met") {
		t.Fatal("验证台账不得声称 SAT-REQ-007 或 Stage F 通过")
	}
}
