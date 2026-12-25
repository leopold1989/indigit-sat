package application

import (
	"strings"
	"testing"
)

func TestApplyCaseFromSourceFourPresetsMatchDiskFiles(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	cases := []string{CaseHottest, CaseColdest, CaseUnpowered}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		fileScheme, fileHash := load(t, path)
		for _, caseID := range cases {
			want, wantErr := CompareAnalysisCase(fileScheme, fileHash, caseID)
			got, gotErr := ApplyCaseFromSource(SchemeSource{Preset: id}, caseID)
			assertApplyCaseSourceParity(t, id+" 预设 "+caseID, want, wantErr, got, gotErr)

			fromFile, fromFileErr := ApplyCaseFromSource(SchemeSource{Path: path}, caseID)
			assertApplyCaseSourceParity(t, id+" 路径 "+caseID, want, wantErr, fromFile, fromFileErr)
		}
	}
}

func TestApplyCaseFromSourceNamedCasesStayHonest(t *testing.T) {
	hot, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-a"}, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	assertNamedCase(t, hot, CaseHottest, "最热", "scheme-a", []string{
		"assumptions.albedo.value",
		"assumptions.earth_ir_w_m2.value",
		"assumptions.sunlit_load_w.value",
		"radiators[0].ir_emissivity",
		"radiators[0].solar_absorptance",
		"radiators[0].width_m",
		"solar_arrays[0].cell_efficiency",
		"solar_arrays[0].solar_absorptance",
		"solar_arrays[0].substrate_solar_absorptance",
		"solar_arrays[0].width_m",
		"solar_arrays[1].cell_efficiency",
		"solar_arrays[1].solar_absorptance",
		"solar_arrays[1].substrate_solar_absorptance",
		"solar_arrays[1].width_m",
	})
	assertApplyCaseHonesty(t, hot)

	cold, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-a"}, CaseColdest)
	if err != nil {
		t.Fatal(err)
	}
	assertApplyCaseHonesty(t, cold)

	off, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-b"}, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	assertApplyCaseHonesty(t, off)
}

func TestApplyCaseFromSourcePresetIndependentOfWorkingDirectory(t *testing.T) {
	t.Chdir("/tmp")
	got, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-a"}, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	if got.A.SchemeID != "scheme-a" || got.A.FrozenIdentity != schemeAIdentity {
		t.Fatalf("工作目录变化后工况基线 = %s %s", got.A.SchemeID, got.A.FrozenIdentity)
	}
	assertApplyCaseHonesty(t, got)

	off, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-b"}, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	if off.A.SchemeID != "scheme-b" {
		t.Fatalf("工作目录变化后方案 B 编号 = %s", off.A.SchemeID)
	}
	assertApplyCaseHonesty(t, off)
}

func TestApplyCaseFromSourceRejectsUnknownAndExclusive(t *testing.T) {
	if _, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-unknown"}, CaseHottest); err == nil {
		t.Fatal("未知预设应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") {
		t.Fatalf("未知预设错误应可读: %v", err)
	}
	if _, err := ApplyCaseFromSource(SchemeSource{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"}, CaseHottest); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("互斥错误应可读: %v", err)
	}
	if _, err := ApplyCaseFromSource(SchemeSource{}, CaseHottest); err == nil {
		t.Fatal("缺省来源应拒绝")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("缺省来源错误应可读: %v", err)
	}
	if _, err := ApplyCaseFromSource(SchemeSource{Preset: "a"}, CaseHottest); err == nil {
		t.Fatal("不带 scheme- 前缀的别名应拒绝")
	}
	if _, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-b"}, CaseHottest); err == nil {
		t.Fatal("最热工况接受了方案 B 预设")
	}
}

func TestApplyCaseFromSourceWithPortsParityAndCustomPorts(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	want, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-a"}, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ApplyCaseFromSourceWithPorts(SchemeSource{Preset: "scheme-a"}, CaseHottest, ports)
	if err != nil {
		t.Fatal(err)
	}
	if FormatCompare(want) != FormatCompare(got) {
		t.Fatal("默认端口 ApplyCaseFromSourceWithPorts 与 ApplyCaseFromSource 不一致")
	}

	if _, err := ApplyCaseFromSourceWithPorts(SchemeSource{Preset: "scheme-a"}, CaseHottest, Ports{}); err == nil {
		t.Fatal("空端口应拒绝")
	}

	fileScheme, fileHash := load(t, "../../configs/schemes/scheme-a.json")
	wantFile, err := CompareAnalysisCaseWithPorts(fileScheme, fileHash, CaseHottest, ports)
	if err != nil {
		t.Fatal(err)
	}
	gotFile, err := ApplyCaseFromSourceWithPorts(SchemeSource{Path: "../../configs/schemes/scheme-a.json"}, CaseHottest, ports)
	if err != nil {
		t.Fatal(err)
	}
	if FormatCompare(wantFile) != FormatCompare(gotFile) {
		t.Fatal("路径 ApplyCaseFromSourceWithPorts 与 CompareAnalysisCaseWithPorts 不一致")
	}
	assertApplyCaseHonesty(t, gotFile)
}

func TestApplyCaseFromSourceConcurrentStayByteIdentical(t *testing.T) {
	want, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-a"}, CaseHottest)
	if err != nil {
		t.Fatal(err)
	}
	wantText := FormatCompare(want)
	errCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			result, err := ApplyCaseFromSource(SchemeSource{Preset: "scheme-a"}, CaseHottest)
			if err != nil {
				errCh <- err.Error()
				return
			}
			if FormatCompare(result) != wantText {
				errCh <- "并发预设工况与基线不一致"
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

func assertApplyCaseSourceParity(t *testing.T, label string, want Comparison, wantErr error, got Comparison, gotErr error) {
	t.Helper()
	if (wantErr == nil) != (gotErr == nil) {
		t.Fatalf("%s 成败不一致: wantErr=%v gotErr=%v", label, wantErr, gotErr)
	}
	if wantErr != nil {
		return
	}
	if FormatCompare(want) != FormatCompare(got) {
		t.Fatalf("%s 工况文本不一致", label)
	}
	if want.A.FrozenIdentity != got.A.FrozenIdentity || want.A.SourceSHA256 != got.A.SourceSHA256 {
		t.Fatalf("%s 身份或源哈希不一致", label)
	}
}

func assertApplyCaseHonesty(t *testing.T, cmp Comparison) {
	t.Helper()
	if cmp.Class != ClassNamedCase {
		t.Fatalf("difference_class = %s", cmp.Class)
	}
	if cmp.A.OutputMarking != "simulated" || cmp.A.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %s / %s", cmp.A.OutputMarking, cmp.A.ScientificStatus)
	}
	text := FormatCompare(cmp)
	for _, want := range []string{"simulated", "unverified", "difference_class: named_case"} {
		if !strings.Contains(text, want) {
			t.Fatalf("工况文本缺少 %q", want)
		}
	}
}
