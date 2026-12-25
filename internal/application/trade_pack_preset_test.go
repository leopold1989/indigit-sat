package application

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/packs"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestBuildTradePackFromPresetDefaultSSOMatchesSpecBytes(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	want, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}

	cwd := t.TempDir()
	restore := chdirForTest(t, cwd)
	defer restore()

	outDir := filepath.Join(cwd, "preset-pack")
	got, err := BuildTradePackFromPreset("default-sso", outDir)
	if err != nil {
		t.Fatal(err)
	}
	assertTradePackBytesEqual(t, want, got)
	assertWrittenTradePackMatches(t, outDir, want)

	raw, err := packs.PresetBytes("default-sso")
	if err != nil {
		t.Fatal(err)
	}
	if got.Manifest.SpecSHA256 != "sha256:"+core.HashBytes(raw) {
		t.Fatalf("spec_sha256 = %s", got.Manifest.SpecSHA256)
	}
	if strings.Contains(got.Readme, specPath) || strings.Contains(string(tradePackFileBytes(t, got, "manifest.json")), specPath) {
		t.Fatal("资料包不应记录清单磁盘路径")
	}
	if len(got.Files) != 13 {
		t.Fatalf("产物数 = %d", len(got.Files))
	}
}

func TestBuildTradePackFromPreset6USSOVerifiesShowsAndDoctors(t *testing.T) {
	root := doctorRepoRoot(t)
	cwd := t.TempDir()
	restore := chdirForTest(t, cwd)
	defer restore()

	outDir := filepath.Join(cwd, "6u-pack")
	pack, err := BuildTradePackFromPreset("6u-sso", outDir)
	if err != nil {
		t.Fatal(err)
	}
	if pack.Title != "6U 太阳同步轨道权衡资料包" {
		t.Fatalf("title = %s", pack.Title)
	}
	if len(pack.Files) != 13 {
		t.Fatalf("产物数 = %d", len(pack.Files))
	}
	if pack.Honesty.OutputMarking != "simulated" || pack.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", pack.Honesty)
	}
	if pack.Honesty.SatReq007 != "not_satisfied" || pack.Honesty.StageF != "not_met" {
		t.Fatalf("阶段边界 = %#v", pack.Honesty)
	}

	verify, err := VerifyTradePack(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if !verify.OK || verify.Failed != 0 {
		t.Fatalf("verify-pack 未通过: %#v", verify)
	}

	summary, err := BuildTradePackSummary(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if summary.ArtifactCount != 13 {
		t.Fatalf("show-pack 产物数 = %d", summary.ArtifactCount)
	}
	if summary.Honesty.SatReq007 != "not_satisfied" || summary.Honesty.StageF != "not_met" {
		t.Fatalf("show-pack 阶段边界 = %#v", summary.Honesty)
	}

	doctor := RunDoctorWithOptions(root, DoctorOptions{PackDir: outDir})
	if !doctor.OK || doctor.Failed != 0 {
		t.Fatalf("doctor --pack 未通过: passed=%d failed=%d total=%d %#v", doctor.Passed, doctor.Failed, doctor.Total, doctor)
	}

	compare := string(tradePackFileBytes(t, pack, "compare.json"))
	if !strings.Contains(compare, `"scheme-6u-dd"`) || !strings.Contains(compare, `"scheme-6u-am"`) {
		t.Fatalf("6u 对照未使用 6U 方案: %s", compare)
	}
}

func TestResolveTradePackPresetRejectsUnknown(t *testing.T) {
	if _, err := ResolveTradePackPreset(""); err == nil {
		t.Fatal("空预设应拒绝")
	}
	if _, err := ResolveTradePackPreset("scheme-a"); err == nil {
		t.Fatal("未知资料包预设应拒绝")
	}
	id, err := ResolveTradePackPreset(" 6u-sso ")
	if err != nil {
		t.Fatal(err)
	}
	if id != "6u-sso" {
		t.Fatalf("规范名 = %s", id)
	}
}

func TestBuildTradePackFromPresetRejectsUnknownWithoutWriting(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "missing")
	pack, err := BuildTradePackFromPreset("no-such-pack", outDir)
	if err == nil {
		t.Fatal("未知预设应失败")
	}
	assertZeroTradePack(t, pack)
	if _, statErr := os.Stat(outDir); !os.IsNotExist(statErr) {
		t.Fatal("失败时不应留下输出目录")
	}
}

func chdirForTest(t *testing.T, dir string) func() {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Chdir(cwd); err != nil {
			t.Fatal(err)
		}
	}
}

func assertWrittenTradePackMatches(t *testing.T, dir string, pack TradePack) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(pack.Files) {
		t.Fatalf("写出产物数 = %d，内存是 %d", len(entries), len(pack.Files))
	}
	for _, file := range pack.Files {
		body, err := os.ReadFile(filepath.Join(dir, file.Name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(body, file.Bytes) {
			t.Fatalf("%s 写出字节与内存不一致", file.Name)
		}
	}
}
