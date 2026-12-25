package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatISLFromSourcesPresetsMatchDiskFiles(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	want, err := FormatISL([]ISLInput{
		{Scheme: schemeA, SourceSHA256: hashA},
		{Scheme: schemeB, SourceSHA256: hashB},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := FormatISLFromSources([]SchemeSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-b"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatal("预设星间视线应与磁盘方案路径逐字节一致")
	}
	assertISLHonesty(t, got)

	fromFile, err := FormatISLFromSources([]SchemeSource{
		{Path: "../../configs/schemes/scheme-a.json"},
		{Path: "../../configs/schemes/scheme-b.json"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if fromFile != want {
		t.Fatal("路径来源星间视线应与已加载方案逐字节一致")
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/isl.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != got {
		t.Fatal("预设星间视线与已发表夹具不一致")
	}
}

func TestFormatISLFromSourcesMixedOrderMatchesDisk(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	want, err := FormatISL([]ISLInput{
		{Scheme: schemeB, SourceSHA256: hashB},
		{Scheme: schemeA, SourceSHA256: hashA},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := FormatISLFromSources([]SchemeSource{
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
		t.Fatalf("混用星间视线未保持输入顺序\n%s", got)
	}
}

func TestFormatISLFromSourcesPresetIndependentOfWorkingDirectory(t *testing.T) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := FormatISLFromSources([]SchemeSource{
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
	got, err := FormatISLFromSources([]SchemeSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-b"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatal("跨目录预设星间视线应与绝对路径基线逐字节一致")
	}
	assertISLHonesty(t, got)
}

func TestFormatISLFromSourcesSixUPresetsMatchDiskJSON(t *testing.T) {
	pairs := [][2]string{
		{"scheme-a", "scheme-6u-dd"},
		{"scheme-6u-dd", "scheme-6u-am"},
		{"scheme-a", "scheme-6u-am"},
		{"scheme-b", "scheme-6u-dd"},
	}
	for _, pair := range pairs {
		left, right := pair[0], pair[1]
		want, err := FormatISLFromSources([]SchemeSource{
			{Path: "../../configs/schemes/" + left + ".json"},
			{Path: "../../configs/schemes/" + right + ".json"},
		})
		if err != nil {
			t.Fatalf("%s 配 %s 磁盘 JSON 应成功: %v", left, right, err)
		}
		got, err := FormatISLFromSources([]SchemeSource{
			{Preset: left},
			{Preset: right},
		})
		if err != nil {
			t.Fatalf("%s 配 %s 预设应成功: %v", left, right, err)
		}
		if got != want {
			t.Fatalf("%s 配 %s 预设应与对应磁盘 JSON 逐字节一致", left, right)
		}
		assertISLHonesty(t, got)
		if !strings.Contains(got, "scheme_id: "+left) || !strings.Contains(got, "scheme_id: "+right) {
			t.Fatalf("%s 配 %s 报告缺少方案编号\n%s", left, right, got)
		}
	}
}

func TestFormatISLFromSourcesRejectsDuplicateUnknownAndCount(t *testing.T) {
	if _, err := FormatISLFromSources([]SchemeSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-a"},
	}); err == nil {
		t.Fatal("同一份星间视线报告里重复方案应拒绝")
	} else if !strings.Contains(err.Error(), "同一份星间视线报告里方案不能重复") {
		t.Fatalf("重复方案拒绝信息应保持原样: %v", err)
	}

	if _, err := FormatISLFromSources([]SchemeSource{
		{Preset: "scheme-a"},
	}); err == nil {
		t.Fatal("只有一份来源应拒绝")
	}

	if _, err := FormatISLFromSources([]SchemeSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-b"},
		{Preset: "scheme-6u-dd"},
		{Preset: "scheme-6u-am"},
	}); err == nil {
		t.Fatal("四份来源应拒绝")
	}

	if _, err := FormatISLFromSources([]SchemeSource{
		{Preset: "scheme-unknown"},
		{Preset: "scheme-b"},
	}); err == nil {
		t.Fatal("未知预设应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") || !strings.Contains(err.Error(), "scheme-6u-dd") {
		t.Fatalf("未知预设错误应列出可用预设: %v", err)
	}

	if _, err := FormatISLFromSources([]SchemeSource{
		{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"},
		{Preset: "scheme-b"},
	}); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	}
}

func assertISLHonesty(t *testing.T, text string) {
	t.Helper()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"epoch: missing",
		"psi_source: assumed",
		"catalog: not_ingested",
		"next_pass: not_predicted",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("星间视线缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "SAT-REQ-007: satisfied") || strings.Contains(text, "Stage F: met") {
		t.Fatal("星间视线不得声称 SAT-REQ-007 或 Stage F 通过")
	}
}
