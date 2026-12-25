package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
)

func TestFormatCoverageFromSourcesPresetsMatchDiskFiles(t *testing.T) {
	accessA := loadAccessFileForTest(t, "../../configs/access/imaging-access-a.json")
	accessB := loadAccessFileForTest(t, "../../configs/access/imaging-access-b.json")
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	want, err := FormatCoverage([]CoverageInput{
		{Scheme: schemeA, SourceSHA256: hashA, Access: accessA},
		{Scheme: schemeB, SourceSHA256: hashB, Access: accessB},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := FormatCoverageFromSources([]CoverageSource{
		{Preset: "scheme-a", Access: accessA},
		{Preset: "scheme-b", Access: accessB},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatal("预设覆盖报告应与磁盘方案路径逐字节一致")
	}
	assertCoverageHonesty(t, got)

	fromFile, err := FormatCoverageFromSources([]CoverageSource{
		{Path: "../../configs/schemes/scheme-a.json", Access: accessA},
		{Path: "../../configs/schemes/scheme-b.json", Access: accessB},
	})
	if err != nil {
		t.Fatal(err)
	}
	if fromFile != want {
		t.Fatal("路径来源覆盖报告应与已加载方案逐字节一致")
	}

	fixture, err := os.ReadFile("../../workbench/public/fixtures/coverage.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(fixture) != got {
		t.Fatal("预设覆盖报告与已发表夹具不一致")
	}
}

func TestFormatCoverageFromSourcesMixedOrderMatchesDisk(t *testing.T) {
	accessA := loadAccessFileForTest(t, "../../configs/access/imaging-access-a.json")
	accessB := loadAccessFileForTest(t, "../../configs/access/imaging-access-b.json")
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	want, err := FormatCoverage([]CoverageInput{
		{Scheme: schemeB, SourceSHA256: hashB, Access: accessB},
		{Scheme: schemeA, SourceSHA256: hashA, Access: accessA},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := FormatCoverageFromSources([]CoverageSource{
		{Preset: "scheme-b", Access: accessB},
		{Path: "../../configs/schemes/scheme-a.json", Access: accessA},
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
		t.Fatalf("混用覆盖报告未保持输入顺序\n%s", got)
	}
}

func TestFormatCoverageFromSourcesPresetIndependentOfWorkingDirectory(t *testing.T) {
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	accessAPath, err := filepath.Abs("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	accessBPath, err := filepath.Abs("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}
	accessA := loadAccessFileForTest(t, accessAPath)
	accessB := loadAccessFileForTest(t, accessBPath)
	want, err := FormatCoverageFromSources([]CoverageSource{
		{Path: schemeAPath, Access: accessA},
		{Path: schemeBPath, Access: accessB},
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())
	if _, err := os.Stat("../../configs/schemes/scheme-a.json"); err == nil {
		t.Fatal("临时目录不应还能读到仓库方案相对路径")
	}
	got, err := FormatCoverageFromSources([]CoverageSource{
		{Preset: "scheme-a", Access: accessA},
		{Preset: "scheme-b", Access: accessB},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatal("跨目录预设覆盖报告应与绝对路径基线逐字节一致")
	}
	assertCoverageHonesty(t, got)
}

func TestFormatCoverageFromSourcesKeepsSixUAccessBinding(t *testing.T) {
	accessA := loadAccessFileForTest(t, "../../configs/access/imaging-access-a.json")
	accessB := loadAccessFileForTest(t, "../../configs/access/imaging-access-b.json")
	for _, id := range []string{"scheme-6u-dd", "scheme-6u-am"} {
		path := "../../configs/schemes/" + id + ".json"
		fileScheme, fileHash := load(t, path)
		for _, access := range []struct {
			name string
			file accessjson.File
			pair CoverageSource
		}{
			{"imaging-access-a", accessA, CoverageSource{Preset: "scheme-b", Access: accessB}},
			{"imaging-access-b", accessB, CoverageSource{Preset: "scheme-a", Access: accessA}},
		} {
			_, wantErr := FormatCoverage([]CoverageInput{
				{Scheme: fileScheme, SourceSHA256: fileHash, Access: access.file},
				coverageInputFromSource(t, access.pair),
			})
			if wantErr == nil {
				t.Fatalf("%s 磁盘方案配 %s 应拒绝", id, access.name)
			}
			_, gotErr := FormatCoverageFromSources([]CoverageSource{
				{Preset: id, Access: access.file},
				access.pair,
			})
			if gotErr == nil {
				t.Fatalf("%s 预设配 %s 应拒绝", id, access.name)
			}
			if wantErr.Error() != gotErr.Error() {
				t.Fatalf("%s 预设配 %s 拒绝应与磁盘 JSON 一致\nwant=%v\ngot=%v", id, access.name, wantErr, gotErr)
			}
			if !strings.Contains(gotErr.Error(), "scheme_id: 与方案 id 不一致") {
				t.Fatalf("%s 拒绝应保持 scheme_id 绑定: %v", id, gotErr)
			}

			diskGotErr := formatCoverageFromDiskSixU(t, path, access.file, access.pair)
			if diskGotErr == nil {
				t.Fatalf("%s 磁盘路径配 %s 应拒绝", id, access.name)
			}
			if diskGotErr.Error() != gotErr.Error() {
				t.Fatalf("%s 预设配 %s 拒绝应与对应磁盘 JSON 一致\nwant=%v\ngot=%v", id, access.name, diskGotErr, gotErr)
			}
		}
	}
}

func TestFormatCoverageFromSourcesRejectsDuplicateUnknownAndShort(t *testing.T) {
	accessA := loadAccessFileForTest(t, "../../configs/access/imaging-access-a.json")
	accessB := loadAccessFileForTest(t, "../../configs/access/imaging-access-b.json")

	if _, err := FormatCoverageFromSources([]CoverageSource{
		{Preset: "scheme-a", Access: accessA},
		{Preset: "scheme-a", Access: accessA},
	}); err == nil {
		t.Fatal("同一份覆盖报告里重复方案应拒绝")
	} else if !strings.Contains(err.Error(), "同一份覆盖报告里方案不能重复") {
		t.Fatalf("重复方案拒绝信息应保持原样: %v", err)
	}

	if _, err := FormatCoverageFromSources([]CoverageSource{
		{Preset: "scheme-a", Access: accessA},
	}); err == nil {
		t.Fatal("只有一份来源应拒绝")
	}

	if _, err := FormatCoverageFromSources([]CoverageSource{
		{Preset: "scheme-unknown", Access: accessA},
		{Preset: "scheme-b", Access: accessB},
	}); err == nil {
		t.Fatal("未知预设应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") || !strings.Contains(err.Error(), "scheme-6u-dd") {
		t.Fatalf("未知预设错误应列出可用预设: %v", err)
	}

	if _, err := FormatCoverageFromSources([]CoverageSource{
		{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a", Access: accessA},
		{Preset: "scheme-b", Access: accessB},
	}); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	}
}

func assertCoverageHonesty(t *testing.T, text string) {
	t.Helper()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"revisit_interval_s: missing",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("覆盖报告缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "SAT-REQ-007: satisfied") || strings.Contains(text, "Stage F: met") {
		t.Fatal("覆盖报告不得声称 SAT-REQ-007 或 Stage F 通过")
	}
}

func coverageInputFromSource(t *testing.T, src CoverageSource) CoverageInput {
	t.Helper()
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", src.Path, src.Preset)
	if err != nil {
		t.Fatal(err)
	}
	return CoverageInput{Scheme: scheme, SourceSHA256: hash, Access: src.Access}
}

func formatCoverageFromDiskSixU(t *testing.T, path string, access accessjson.File, pair CoverageSource) error {
	t.Helper()
	_, err := FormatCoverageFromSources([]CoverageSource{
		{Path: path, Access: access},
		pair,
	})
	return err
}
