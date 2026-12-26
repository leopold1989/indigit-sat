package application

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestDiagnoseSchemeFileEmptyAndUnreadable(t *testing.T) {
	empty := DiagnoseSchemeFile("   ")
	if empty.Valid || !empty.ReadFailed || empty.Error != "scheme: 路径不能为空" {
		t.Fatalf("空路径诊断 = %#v", empty)
	}

	dir := t.TempDir()
	unreadable := DiagnoseSchemeFile(dir)
	if unreadable.Valid || !unreadable.ReadFailed || unreadable.Error != "scheme: 无法读取方案文件" {
		t.Fatalf("目录路径诊断 = %#v", unreadable)
	}
	if unreadable.SourceSHA256 != "" || unreadable.SchemeID != "" {
		t.Fatalf("无法读取时不应带身份: %#v", unreadable)
	}
}

func TestFormatSchemeValidationTextAndJSONBoundaries(t *testing.T) {
	if FormatSchemeValidationText(nil) != "" {
		t.Fatal("空报告文本应为空")
	}
	if _, err := FormatSchemeValidationJSON(nil); err == nil || err.Error() != "校验报告为空" {
		t.Fatalf("空报告 JSON 错误 = %v", err)
	}

	failed := &SchemeValidationReport{
		Command: schemeValidationHeadline,
		OK:      false,
		Errors: []SchemeValidationIssue{
			{Path: "", Reason: "缺字段"},
			{Path: "orbit.altitude_m", Reason: ""},
		},
		Honesty: defaultReportHonesty(schemeValidationHonestyNote),
	}
	text := FormatSchemeValidationText(failed)
	for _, want := range []string{
		"- frozen_identity: missing",
		"- `missing`: 缺字段",
		"- `orbit.altitude_m`: ",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("失败报告文本缺少 %q\n%s", want, text)
		}
	}

	if schemeValidationErrorText(nil) != "校验未通过" {
		t.Fatalf("空报告错误文本 = %q", schemeValidationErrorText(nil))
	}
	if schemeValidationErrorText(&SchemeValidationReport{}) != "校验未通过" {
		t.Fatalf("无诊断错误文本 = %q", schemeValidationErrorText(&SchemeValidationReport{}))
	}
	got := schemeValidationErrorText(failed)
	if !strings.Contains(got, "missing: 缺字段") || !strings.Contains(got, "orbit.altitude_m") {
		t.Fatalf("诊断错误文本 = %q", got)
	}
}

func TestEnvelopeCelsiusMissingRadiatorAndNonFinite(t *testing.T) {
	missingLow, missingHigh := envelopeCelsius(Result{})
	if missingLow != reportMissing || missingHigh != reportMissing {
		t.Fatalf("缺温度包络 = %s %s", missingLow, missingHigh)
	}

	bodyArray := Result{Values: []Marked{
		{Name: ledger.NameBodyTemperatureLow, Value: 280, Present: true},
		{Name: ledger.NameArrayTemperatureLow, Value: 270, Present: true},
		{Name: ledger.NameBodyTemperatureHigh, Value: 300, Present: true},
		{Name: ledger.NameArrayTemperatureHigh, Value: 310, Present: true},
	}}
	low, high := envelopeCelsius(bodyArray)
	if low == reportMissing || high == reportMissing {
		t.Fatalf("本体与帆板包络不应缺失: %s %s", low, high)
	}

	withRadiator := bodyArray
	withRadiator.Values = append(append([]Marked{}, bodyArray.Values...),
		Marked{Name: ledger.NameRadiatorTemperatureLow, Value: 260, Present: true},
		Marked{Name: ledger.NameRadiatorTemperatureHigh, Value: 320, Present: true},
	)
	radLow, radHigh := envelopeCelsius(withRadiator)
	if radLow == reportMissing || radHigh == reportMissing {
		t.Fatalf("散热面包络不应缺失: %s %s", radLow, radHigh)
	}

	nonFinite := Result{Values: []Marked{
		{Name: ledger.NameBodyTemperatureLow, Value: math.Inf(1), Present: true},
		{Name: ledger.NameArrayTemperatureLow, Value: 270, Present: true},
		{Name: ledger.NameBodyTemperatureHigh, Value: 300, Present: true},
		{Name: ledger.NameArrayTemperatureHigh, Value: 310, Present: true},
	}}
	infLow, _ := envelopeCelsius(nonFinite)
	if infLow != reportMissing {
		t.Fatalf("非有限低值应写成 missing，得到 %s", infLow)
	}

	absent := Result{Values: []Marked{
		{Name: ledger.NameBodyTemperatureLow, Value: 280, Present: false},
		{Name: ledger.NameArrayTemperatureLow, Value: 270, Present: true},
		{Name: ledger.NameBodyTemperatureHigh, Value: 300, Present: true},
		{Name: ledger.NameArrayTemperatureHigh, Value: 310, Present: true},
	}}
	absentLow, _ := envelopeCelsius(absent)
	if absentLow != reportMissing {
		t.Fatalf("Present=false 应写成 missing，得到 %s", absentLow)
	}
}

func TestDeclinationListingAndQuantityUnitMismatch(t *testing.T) {
	if err := declinationListing("array_generation_w", 0, nil); err == nil {
		t.Fatal("差值为 0 且未列入不变的量应拒绝")
	}
	if err := declinationListing("array_generation_w", 2, []string{"array_generation_w"}); err == nil {
		t.Fatal("有差值却写成不变应拒绝")
	}
	if err := declinationListing("array_generation_w", 0, []string{"array_generation_w"}); err != nil {
		t.Fatal(err)
	}
	if err := declinationListing("array_generation_w", 2, nil); err != nil {
		t.Fatal(err)
	}

	left := core.Quantity{Unit: "m", Source: core.SourceAssumed, Value: 500000}
	right := core.Quantity{Unit: "km", Source: core.SourceAssumed, Value: 500}
	if err := quantityValueChanged(left, right, "m", "高度单位不一致，不能只改数值", "来源不一致", "没有变化"); err == nil {
		t.Fatal("单位不一致应拒绝")
	}
}

func TestSweepGridAxisValuesRejectsShortAndNonFiniteSpan(t *testing.T) {
	if _, err := sweepGridAxisValues(1, 2, 1, "x"); err == nil {
		t.Fatal("步数不足应拒绝")
	}
	if _, err := sweepGridAxisValues(0, math.Inf(1), 3, "y"); err == nil {
		t.Fatal("非有限跨度应拒绝")
	}
	values, err := sweepGridAxisValues(1, 3, 3, "x")
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 3 || values[0] != 1 || values[2] != 3 {
		t.Fatalf("网格轴 = %#v", values)
	}
}

func TestFormatSchemeSummaryEmptyGroup(t *testing.T) {
	text := FormatSchemeSummaryReportMarkdown(SchemeSummaryReport{
		Command: schemeSummaryHeadline,
		Groups:  []SchemeSummaryGroup{{Title: "空组"}},
		Honesty: defaultReportHonesty("未运行仿真求解。这不是科学验收。"),
	})
	if !strings.Contains(text, "## 空组") || !strings.Contains(text, "- 无") {
		t.Fatalf("空组摘要 = %s", text)
	}
}

func TestPresetCatalogMassMissingAndUnknownFormat(t *testing.T) {
	scheme, _ := load(t, "../../configs/schemes/scheme-a.json")
	if scheme.Launch != nil {
		t.Fatal("方案 A 不应发表 launch")
	}
	if presetCatalogMassKg(scheme) != reportMissing {
		t.Fatalf("未发表质量 = %s", presetCatalogMassKg(scheme))
	}
	if _, err := FormatPresetCatalogReport(PresetCatalogReport{}, "yaml"); err == nil {
		t.Fatal("未知格式应拒绝")
	}
}

func TestBuildSchemeSummaryRejectsInvalidJSON(t *testing.T) {
	if _, err := buildSchemeSummary("file", "bad.json", []byte("{")); err == nil {
		t.Fatal("畸形 JSON 应拒绝")
	}
}

func TestLoadDoctorSchemeMissingFile(t *testing.T) {
	if _, _, err := loadDoctorScheme(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("缺失方案应拒绝")
	}
}

func TestCompareDoctorFixtureBytesMissing(t *testing.T) {
	err := compareDoctorFixtureBytes(t.TempDir(), "workbench/public/fixtures/batch-compare.json", "x")
	if err == nil || !strings.Contains(err.Error(), "无法读取已发表夹具") {
		t.Fatalf("缺失夹具错误 = %v", err)
	}
}

func TestRunDoctorEmptyRootUsesDot(t *testing.T) {
	report := RunDoctor("")
	if report.Root != "." {
		t.Fatalf("空根目录应写成 .，得到 %q", report.Root)
	}
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实边界 = %#v", report.Honesty)
	}
}

func TestDiagnoseSchemeFileKeepsHonesty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scheme.json")
	if err := os.WriteFile(path, []byte(`{"id":"x"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	diag := DiagnoseSchemeFile(path)
	if diag.Valid || diag.ReadFailed {
		t.Fatalf("不完整方案诊断 = %#v", diag)
	}
	if diag.OutputMarking != "simulated" || diag.ScientificStatus != "unverified" || diag.SatReq007 != SatReq007NotSatisfied || diag.StageF != StageFNotMet {
		t.Fatalf("诚实边界 = %#v", diag)
	}
}
