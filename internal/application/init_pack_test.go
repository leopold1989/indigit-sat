package application

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/packs"
)

func TestGenerateInitTradePackRewritesPresetRefs(t *testing.T) {
	for _, from := range []string{"", "default-sso", "6u-sso"} {
		result, err := GenerateInitTradePack(InitTradePackRequest{From: from})
		if err != nil {
			t.Fatalf("%s: %v", from, err)
		}
		wantFrom := from
		if wantFrom == "" {
			wantFrom = packs.PresetDefaultSSO
		}
		if result.From != wantFrom {
			t.Fatalf("%s 规范名 = %s", from, result.From)
		}
		if !bytes.Contains(result.JSON, []byte(`"preset:scheme-`)) {
			t.Fatalf("%s 未写出 preset: 引用\n%s", from, result.JSON)
		}
		if bytes.Contains(result.JSON, []byte("../schemes/")) {
			t.Fatalf("%s 仍含仓内相对路径\n%s", from, result.JSON)
		}
		if !bytes.HasSuffix(result.JSON, []byte("\n")) {
			t.Fatalf("%s 缺少末尾换行", from)
		}
		if _, err := ParseTradePackSpec(result.JSON); err != nil {
			t.Fatalf("%s 生成结果无法解析: %v", from, err)
		}
	}
}

func TestGenerateInitTradePackUnknownFrom(t *testing.T) {
	_, err := GenerateInitTradePack(InitTradePackRequest{From: "scheme-a"})
	if err == nil {
		t.Fatal("未知 --from 应失败")
	}
	if !strings.Contains(err.Error(), "default-sso") || !strings.Contains(err.Error(), "6u-sso") {
		t.Fatalf("error = %v", err)
	}
}

func TestGenerateInitTradePackDeterministic(t *testing.T) {
	first, err := GenerateInitTradePack(InitTradePackRequest{From: "6u-sso"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateInitTradePack(InitTradePackRequest{From: "6u-sso"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.JSON, second.JSON) {
		t.Fatal("重复生成不是逐字节一致")
	}
	if first.SourceSHA256 != second.SourceSHA256 {
		t.Fatal("重复生成的哈希不一致")
	}
}

func TestWriteInitTradePackRefusesOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pack.json")
	original := []byte("keep-me\n")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := GenerateInitTradePack(InitTradePackRequest{From: "default-sso"})
	if err != nil {
		t.Fatal(err)
	}
	err = WriteInitTradePack(path, false, result)
	if err == nil {
		t.Fatal("已存在文件应拒绝覆盖")
	}
	if !strings.Contains(err.Error(), "拒绝覆盖") {
		t.Fatalf("error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatal("拒绝覆盖后原文件被改动")
	}
	if err := WriteInitTradePack(path, true, result); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, result.JSON) {
		t.Fatal("--force 后内容未更新")
	}
}

func TestWriteInitTradePackRejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	result, err := GenerateInitTradePack(InitTradePackRequest{From: "default-sso"})
	if err != nil {
		t.Fatal(err)
	}
	err = WriteInitTradePack(dir, true, result)
	if err == nil {
		t.Fatal("目录目标应拒绝")
	}
	if !strings.Contains(err.Error(), "目录") {
		t.Fatalf("error = %v", err)
	}
}

func TestWriteInitTradePackMissingParentDir(t *testing.T) {
	result, err := GenerateInitTradePack(InitTradePackRequest{From: "default-sso"})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "missing", "pack.json")
	err = WriteInitTradePack(path, false, result)
	if err == nil {
		t.Fatal("父目录不存在应失败")
	}
	if !strings.Contains(err.Error(), "目录不存在") {
		t.Fatalf("error = %v", err)
	}
}

func TestFormatInitTradePackSummaryHonestyAndNoAbsPath(t *testing.T) {
	result, err := GenerateInitTradePack(InitTradePackRequest{From: "default-sso"})
	if err != nil {
		t.Fatal(err)
	}
	text := FormatInitTradePackSummary(result)
	for _, want := range []string{
		"资料包规范已写出",
		"模板来源: default-sso",
		result.Title,
		result.SourceSHA256,
		"simulated",
		"unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("摘要缺少 %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "/tmp/") || strings.Contains(text, "/agent/") {
		t.Fatal("摘要含有绝对磁盘路径")
	}
}

func TestInitTradePackCrossDirRoundTrip(t *testing.T) {
	root := doctorRepoRoot(t)
	work := t.TempDir()
	restore := chdirForTest(t, work)
	defer restore()

	for _, from := range []string{"default-sso", "6u-sso"} {
		specPath := filepath.Join(work, from+".json")
		result, err := InitTradePack(specPath, false, InitTradePackRequest{From: from})
		if err != nil {
			t.Fatalf("%s init: %v", from, err)
		}
		outDir := filepath.Join(work, from+"-pack")
		pack, err := RunTradePack(specPath, "", outDir)
		if err != nil {
			t.Fatalf("%s trade-pack: %v", from, err)
		}
		if pack.Title != result.Title {
			t.Fatalf("%s title = %s", from, pack.Title)
		}
		verify, err := VerifyTradePack(outDir)
		if err != nil {
			t.Fatal(err)
		}
		if !verify.OK || verify.Failed != 0 || verify.Passed != 52 || verify.Total != 52 {
			t.Fatalf("%s verify-pack 未通过: passed=%d failed=%d total=%d", from, verify.Passed, verify.Failed, verify.Total)
		}
		doctor := RunDoctorWithOptions(root, DoctorOptions{PackDir: outDir})
		if !doctor.OK || doctor.Failed != 0 {
			t.Fatalf("%s doctor --pack 未通过: passed=%d failed=%d total=%d", from, doctor.Passed, doctor.Failed, doctor.Total)
		}
	}
}

func TestInitTradePackRace(t *testing.T) {
	const workers = 4
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	results := make([]*InitTradePackResult, workers)
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wg.Done()
			result, err := GenerateInitTradePack(InitTradePackRequest{From: "default-sso"})
			if err != nil {
				errs <- err
				return
			}
			results[index] = result
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	for i := 1; i < workers; i++ {
		if !bytes.Equal(results[0].JSON, results[i].JSON) {
			t.Fatal("并发 InitTradePack 不是逐字节一致")
		}
	}
}
