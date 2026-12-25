package application

import (
	"strings"
	"testing"
)

func TestCompareFactorFromSourcesFourCombinationsMatchPublished(t *testing.T) {
	baseScheme, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	otherScheme, _ := load(t, "../../configs/schemes/scheme-b.json")
	want, err := CompareFactor(baseScheme, otherScheme, baseHash, FactorAltitude)
	if err != nil {
		t.Fatal(err)
	}
	wantText := FormatCompare(want)

	filePair, err := CompareFactorFromSources(
		SchemeSource{Path: "../../configs/schemes/scheme-a.json"},
		SchemeSource{Path: "../../configs/schemes/scheme-b.json"},
		FactorAltitude,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFactorFormatEqual(t, "文件对文件", wantText, filePair)
	assertCompareFactorHonesty(t, filePair)

	presetPair, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFactorFormatEqual(t, "预设对预设", wantText, presetPair)
	assertCompareFactorHonesty(t, presetPair)
	if presetPair.A.FrozenIdentity != schemeAIdentity {
		t.Fatalf("预设初态冻结身份 = %s", presetPair.A.FrozenIdentity)
	}

	fileToPreset, err := CompareFactorFromSources(
		SchemeSource{Path: "../../configs/schemes/scheme-a.json"},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFactorFormatEqual(t, "文件对预设", wantText, fileToPreset)

	presetToFile, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Path: "../../configs/schemes/scheme-b.json"},
		FactorAltitude,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFactorFormatEqual(t, "预设对文件", wantText, presetToFile)

	ltanWant, err := CompareFactor(baseScheme, otherScheme, baseHash, FactorLTAN)
	if err != nil {
		t.Fatal(err)
	}
	ltanPreset, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		FactorLTAN,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFactorFormatEqual(t, "LTAN 预设对预设", FormatCompare(ltanWant), ltanPreset)

	sixUBase, sixUBaseHash := load(t, "../../configs/schemes/scheme-6u-dd.json")
	sixUOther, _ := load(t, "../../configs/schemes/scheme-6u-am.json")
	wantSixU, err := CompareFactor(sixUBase, sixUOther, sixUBaseHash, FactorLTAN)
	if err != nil {
		t.Fatal(err)
	}
	sixU, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-6u-dd"},
		SchemeSource{Preset: "scheme-6u-am"},
		FactorLTAN,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFactorFormatEqual(t, "6U 预设对预设", FormatCompare(wantSixU), sixU)
	if sixU.A.SchemeID != "scheme-6u-dd" {
		t.Fatalf("6U 初态方案编号 = %s", sixU.A.SchemeID)
	}
	assertCompareFactorHonesty(t, sixU)
}

func TestCompareFactorFromSourcesPresetIndependentOfWorkingDirectory(t *testing.T) {
	t.Chdir("/tmp")
	cmp, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
	)
	if err != nil {
		t.Fatal(err)
	}
	if cmp.A.SchemeID != "scheme-a" {
		t.Fatalf("工作目录变化后初态 scheme_id = %s", cmp.A.SchemeID)
	}
	if cmp.A.FrozenIdentity != schemeAIdentity {
		t.Fatalf("工作目录变化后方案 A 冻结身份 = %s", cmp.A.FrozenIdentity)
	}
	assertCompareFactorHonesty(t, cmp)

	sixU, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-6u-dd"},
		SchemeSource{Preset: "scheme-6u-am"},
		FactorLTAN,
	)
	if err != nil {
		t.Fatal(err)
	}
	if sixU.A.SchemeID != "scheme-6u-dd" {
		t.Fatalf("工作目录变化后 6U 初态 scheme_id = %s", sixU.A.SchemeID)
	}
	assertCompareFactorHonesty(t, sixU)
}

func TestCompareFactorFromSourcesRejectsUnknownExclusiveAndFactor(t *testing.T) {
	if cmp, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-unknown"},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
	); err == nil || cmp.A.SchemeID != "" || cmp.Class != "" {
		t.Fatal("未知预设应拒绝且不返回半份对照")
	} else if !strings.Contains(err.Error(), "scheme-a") {
		t.Fatalf("未知预设错误应可读: %v", err)
	}
	if cmp, err := CompareFactorFromSources(
		SchemeSource{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
	); err == nil || cmp.A.SchemeID != "" || cmp.Class != "" {
		t.Fatal("同时给出路径与预设应拒绝且不返回半份对照")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("互斥错误应可读: %v", err)
	}
	if cmp, err := CompareFactorFromSources(
		SchemeSource{},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
	); err == nil || cmp.A.SchemeID != "" || cmp.Class != "" {
		t.Fatal("一侧缺省应拒绝且不返回半份对照")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("缺省来源错误应可读: %v", err)
	}
	if cmp, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Path: "../../configs/schemes/scheme-b.json", Preset: "scheme-b"},
		FactorAltitude,
	); err == nil || cmp.A.SchemeID != "" || cmp.Class != "" {
		t.Fatal("other 侧同时给出路径与预设应拒绝且不返回半份对照")
	}
	if cmp, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{},
		FactorAltitude,
	); err == nil || cmp.A.SchemeID != "" || cmp.Class != "" {
		t.Fatal("other 侧缺省应拒绝且不返回半份对照")
	}
	if cmp, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "a"},
		FactorAltitude,
	); err == nil || cmp.A.SchemeID != "" || cmp.Class != "" {
		t.Fatal("不带 scheme- 前缀的别名应拒绝且不返回半份对照")
	}
	if cmp, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		"both",
	); err == nil || cmp.A.SchemeID != "" || cmp.Class != "" {
		t.Fatal("非授权因素应拒绝且不返回半份对照")
	} else if !strings.Contains(err.Error(), "授权参数只能是") {
		t.Fatalf("非授权因素错误应可读: %v", err)
	}
	if cmp, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		FactorAttitude,
	); err == nil || cmp.A.SchemeID != "" || cmp.Class != "" {
		t.Fatal("不满足单一因素约束应拒绝且不返回半份对照")
	} else if !strings.Contains(err.Error(), "姿态模式没有变化") {
		t.Fatalf("单一因素约束错误应可读: %v", err)
	}
}

func TestCompareFactorFromSourcesWithPortsParity(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	want, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
	)
	if err != nil {
		t.Fatal(err)
	}
	got, err := CompareFactorFromSourcesWithPorts(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
		ports,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFactorFormatEqual(t, "默认端口", FormatCompare(want), got)

	if cmp, err := CompareFactorFromSourcesWithPorts(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
		Ports{},
	); err == nil || cmp.A.SchemeID != "" || cmp.Class != "" {
		t.Fatal("空端口应拒绝且不返回半份对照")
	} else if !strings.Contains(err.Error(), "发表路径缺少内核") {
		t.Fatalf("空端口错误应可读: %v", err)
	}

	baseScheme, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	otherScheme, _ := load(t, "../../configs/schemes/scheme-b.json")
	wantPorts, err := CompareFactorWithPorts(baseScheme, otherScheme, baseHash, FactorAltitude, ports)
	if err != nil {
		t.Fatal(err)
	}
	gotFile, err := CompareFactorFromSourcesWithPorts(
		SchemeSource{Path: "../../configs/schemes/scheme-a.json"},
		SchemeSource{Path: "../../configs/schemes/scheme-b.json"},
		FactorAltitude,
		ports,
	)
	if err != nil {
		t.Fatal(err)
	}
	assertCompareFactorFormatEqual(t, "路径默认端口", FormatCompare(wantPorts), gotFile)
}

func TestCompareFactorFromSourcesConcurrentStayByteIdentical(t *testing.T) {
	want, err := CompareFactorFromSources(
		SchemeSource{Preset: "scheme-a"},
		SchemeSource{Preset: "scheme-b"},
		FactorAltitude,
	)
	if err != nil {
		t.Fatal(err)
	}
	wantText := FormatCompare(want)
	errCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			cmp, err := CompareFactorFromSources(
				SchemeSource{Preset: "scheme-a"},
				SchemeSource{Preset: "scheme-b"},
				FactorAltitude,
			)
			if err != nil {
				errCh <- err.Error()
				return
			}
			if FormatCompare(cmp) != wantText {
				errCh <- "并发预设单因素对照与基线不一致"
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

func assertCompareFactorFormatEqual(t *testing.T, label, wantText string, got Comparison) {
	t.Helper()
	if FormatCompare(got) != wantText {
		t.Fatalf("%s FormatCompare 文本不一致", label)
	}
}

func assertCompareFactorHonesty(t *testing.T, cmp Comparison) {
	t.Helper()
	if cmp.A.OutputMarking != "simulated" || cmp.A.ScientificStatus != "unverified" {
		t.Fatalf("初态诚实标记 = %s / %s", cmp.A.OutputMarking, cmp.A.ScientificStatus)
	}
	if cmp.B.OutputMarking != "simulated" || cmp.B.ScientificStatus != "unverified" {
		t.Fatalf("派生侧诚实标记 = %s / %s", cmp.B.OutputMarking, cmp.B.ScientificStatus)
	}
	text := FormatCompare(cmp)
	for _, want := range []string{"simulated", "unverified"} {
		if !strings.Contains(text, want) {
			t.Fatalf("对照文本缺少 %q", want)
		}
	}
}
