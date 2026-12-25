package application

import (
	"strings"
	"testing"
)

func TestCompareFromSourcesPresetPairsAndFileMix(t *testing.T) {
	aScheme, aHash := load(t, "../../configs/schemes/scheme-a.json")
	bScheme, bHash := load(t, "../../configs/schemes/scheme-b.json")
	aRun, err := Run(aScheme, aHash)
	if err != nil {
		t.Fatal(err)
	}
	bRun, err := Run(bScheme, bHash)
	if err != nil {
		t.Fatal(err)
	}
	want, err := Compare(aScheme, aRun, bScheme, bRun)
	if err != nil {
		t.Fatal(err)
	}
	wantText := FormatCompare(want)

	presetCmp, err := CompareFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFormatEqual(t, "预设对预设", wantText, presetCmp)
	assertCompareHonesty(t, presetCmp)
	if presetCmp.A.FrozenIdentity != schemeAIdentity || presetCmp.B.FrozenIdentity != schemeBIdentity {
		t.Fatalf("预设冻结身份 = %s / %s", presetCmp.A.FrozenIdentity, presetCmp.B.FrozenIdentity)
	}

	mixed, err := CompareFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Path: "../../configs/schemes/scheme-b.json"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFormatEqual(t, "预设对文件", wantText, mixed)

	fileToPreset, err := CompareFromSources(
		SchemeSource{Path: "../../configs/schemes/scheme-a.json"},
		SchemeSource{Preset: "scheme-b"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFormatEqual(t, "文件对预设", wantText, fileToPreset)

	filePair, err := CompareFromSources(
		SchemeSource{Path: "../../configs/schemes/scheme-a.json"},
		SchemeSource{Path: "../../configs/schemes/scheme-b.json"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFormatEqual(t, "文件对文件", wantText, filePair)

	sixUA, sixUAHash := load(t, "../../configs/schemes/scheme-6u-dd.json")
	sixUB, sixUBHash := load(t, "../../configs/schemes/scheme-6u-am.json")
	sixUARun, err := Run(sixUA, sixUAHash)
	if err != nil {
		t.Fatal(err)
	}
	sixUBRun, err := Run(sixUB, sixUBHash)
	if err != nil {
		t.Fatal(err)
	}
	wantSixU, err := Compare(sixUA, sixUARun, sixUB, sixUBRun)
	if err != nil {
		t.Fatal(err)
	}
	sixU, err := CompareFromSources(
		SchemeSource{Preset: "scheme-6u-dd"},
		SchemeSource{Preset: "scheme-6u-am"},
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFormatEqual(t, "6U 预设对预设", FormatCompare(wantSixU), sixU)
	if sixU.A.SchemeID != "scheme-6u-dd" || sixU.B.SchemeID != "scheme-6u-am" {
		t.Fatalf("6U 方案编号 = %s / %s", sixU.A.SchemeID, sixU.B.SchemeID)
	}
	assertCompareHonesty(t, sixU)
}

func TestCompareFromSourcesPresetIndependentOfWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	cmp, err := CompareFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-6u-dd"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.A.SchemeID != "scheme-a" || cmp.B.SchemeID != "scheme-6u-dd" {
		t.Fatalf("工作目录变化后 scheme_id = %s / %s", cmp.A.SchemeID, cmp.B.SchemeID)
	}
	if cmp.A.FrozenIdentity != schemeAIdentity {
		t.Fatalf("工作目录变化后方案 A 冻结身份 = %s", cmp.A.FrozenIdentity)
	}
	assertCompareHonesty(t, cmp)
}

func TestCompareFromSourcesRejectsUnknownAndExclusive(t *testing.T) {
	if cmp, err := CompareFromSources(
		SchemeSource{Preset: "scheme-unknown"},
		SchemeSource{Preset: "scheme-a"},
	); err == nil || cmp.A.SchemeID != "" || cmp.B.SchemeID != "" {
		t.Fatal("未知预设应拒绝且不返回半份对照")
	}
	if cmp, err := CompareFromSources(
		SchemeSource{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
	); err == nil || cmp.A.SchemeID != "" || cmp.B.SchemeID != "" {
		t.Fatal("同时给出路径与预设应拒绝且不返回半份对照")
	}
	if cmp, err := CompareFromSources(
		SchemeSource{},
		SchemeSource{Preset: "scheme-b"},
	); err == nil || cmp.A.SchemeID != "" || cmp.B.SchemeID != "" {
		t.Fatal("一侧缺省应拒绝且不返回半份对照")
	}
	if cmp, err := CompareFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Path: "../../configs/schemes/scheme-b.json", Preset: "scheme-b"},
	); err == nil || cmp.A.SchemeID != "" || cmp.B.SchemeID != "" {
		t.Fatal("B 侧同时给出路径与预设应拒绝且不返回半份对照")
	}
	if cmp, err := CompareFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{},
	); err == nil || cmp.A.SchemeID != "" || cmp.B.SchemeID != "" {
		t.Fatal("B 侧缺省应拒绝且不返回半份对照")
	}
}

func TestCompareFromSourcesWithPortsParity(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	want, err := CompareFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
	)
	if err != nil {
		t.Fatal(err)
	}
	got, err := CompareFromSourcesWithPorts(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		ports,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFormatEqual(t, "默认端口", FormatCompare(want), got)

	if cmp, err := CompareFromSourcesWithPorts(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		Ports{},
	); err == nil || cmp.A.SchemeID != "" || cmp.B.SchemeID != "" {
		t.Fatal("空端口应拒绝且不返回半份对照")
	}

	aScheme, aHash := load(t, "../../configs/schemes/scheme-a.json")
	bScheme, bHash := load(t, "../../configs/schemes/scheme-b.json")
	wantPorts, err := CompareWithPorts(aScheme, aHash, bScheme, bHash, ports)
	if err != nil {
		t.Fatal(err)
	}
	gotFile, err := CompareFromSourcesWithPorts(
		SchemeSource{Path: "../../configs/schemes/scheme-a.json"},
		SchemeSource{Path: "../../configs/schemes/scheme-b.json"},
		ports,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFormatEqual(t, "路径默认端口", FormatCompare(wantPorts), gotFile)
}

func TestCompareFromSourcesConcurrentStayByteIdentical(t *testing.T) {
	want, err := CompareFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
	)
	if err != nil {
		t.Fatal(err)
	}
	wantText := FormatCompare(want)
	errCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			cmp, err := CompareFromSources(
				SchemeSource{Preset: "scheme-a"},
				SchemeSource{Preset: "scheme-b"},
			)
			if err != nil {
				errCh <- err.Error()
				return
			}
			if FormatCompare(cmp) != wantText {
				errCh <- "并发预设对照与基线不一致"
				return
			}
			errCh <- ""
		}()
	}
	for i := 0; i < 8; i++ {
		if msg := <-errCh; msg != "" {
			t.Fatal(msg)
		}
	}
}

func assertCompareFormatEqual(t *testing.T, label, wantText string, got Comparison) {
	t.Helper()
	if FormatCompare(got) != wantText {
		t.Fatalf("%s FormatCompare 文本不一致", label)
	}
}

func assertCompareHonesty(t *testing.T, cmp Comparison) {
	t.Helper()
	if cmp.A.OutputMarking != "simulated" || cmp.A.ScientificStatus != "unverified" {
		t.Fatalf("方案 A 诚实标记 = %s / %s", cmp.A.OutputMarking, cmp.A.ScientificStatus)
	}
	if cmp.B.OutputMarking != "simulated" || cmp.B.ScientificStatus != "unverified" {
		t.Fatalf("方案 B 诚实标记 = %s / %s", cmp.B.OutputMarking, cmp.B.ScientificStatus)
	}
	text := FormatCompare(cmp)
	for _, want := range []string{"simulated", "unverified"} {
		if !strings.Contains(text, want) {
			t.Fatalf("对照文本缺少 %q", want)
		}
	}
}
