package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReferenceEclipseFromSourceFourPresetsMatchDiskFiles(t *testing.T) {
	fixture := readReference(t)
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		fileScheme, fileHash := load(t, path)
		want, wantErr := FormatEclipseReference(fileScheme, fileHash, fixture)
		got, gotErr := ReferenceEclipseFromSource(SchemeSource{Preset: id}, fixture)
		assertReferenceEclipseSourceParity(t, id+" 预设", want, wantErr, got, gotErr)

		fromFile, fromFileErr := ReferenceEclipseFromSource(SchemeSource{Path: path}, fixture)
		assertReferenceEclipseSourceParity(t, id+" 路径", want, wantErr, fromFile, fromFileErr)
	}

	for _, id := range []string{"scheme-a", "scheme-b"} {
		got, err := ReferenceEclipseFromSource(SchemeSource{Preset: id}, fixture)
		if err != nil {
			t.Fatalf("%s 预设 ReferenceEclipseFromSource: %v", id, err)
		}
		assertReferenceEclipseHonesty(t, got)
	}
}

func TestReferenceEclipseFromSourcePresetIndependentOfWorkingDirectory(t *testing.T) {
	fixturePath, err := filepath.Abs("../../configs/reference/orekit-eclipse-umbra.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeAPath, err := filepath.Abs("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	schemeBPath, err := filepath.Abs("../../configs/schemes/scheme-b.json")
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	wantA, err := ReferenceEclipseFromSource(SchemeSource{Path: schemeAPath}, fixture)
	if err != nil {
		t.Fatal(err)
	}
	wantB, err := ReferenceEclipseFromSource(SchemeSource{Path: schemeBPath}, fixture)
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())
	gotA, err := ReferenceEclipseFromSource(SchemeSource{Preset: "scheme-a"}, fixture)
	if err != nil {
		t.Fatal(err)
	}
	if gotA != wantA {
		t.Fatal("跨目录方案 A 预设文本应与绝对路径基线逐字节一致")
	}
	assertReferenceEclipseHonesty(t, gotA)

	gotB, err := ReferenceEclipseFromSource(SchemeSource{Preset: "scheme-b"}, fixture)
	if err != nil {
		t.Fatal(err)
	}
	if gotB != wantB {
		t.Fatal("跨目录方案 B 预设文本应与绝对路径基线逐字节一致")
	}
	assertReferenceEclipseHonesty(t, gotB)

	for _, id := range []string{"scheme-6u-dd", "scheme-6u-am"} {
		_, err := ReferenceEclipseFromSource(SchemeSource{Preset: id}, fixture)
		if err == nil {
			t.Fatalf("%s 轨道不在参考记录里时应拒绝", id)
		}
		if !strings.Contains(err.Error(), "这份参考夹具没有这一条轨道的记录") {
			t.Fatalf("%s 跨目录错误应来自已加载预设: %v", id, err)
		}
	}

	gotFileA, err := ReferenceEclipseFromSource(SchemeSource{Path: schemeAPath}, fixture)
	if err != nil {
		t.Fatal(err)
	}
	if gotFileA != wantA {
		t.Fatal("跨目录绝对路径方案 A 文本应与基线逐字节一致")
	}
}

func TestReferenceEclipseFromSourceRejectsUnknownAndExclusive(t *testing.T) {
	fixture := readReference(t)
	if _, err := ReferenceEclipseFromSource(SchemeSource{Preset: "scheme-unknown"}, fixture); err == nil {
		t.Fatal("未知预设应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") || !strings.Contains(err.Error(), "scheme-b") || !strings.Contains(err.Error(), "scheme-6u-dd") || !strings.Contains(err.Error(), "scheme-6u-am") {
		t.Fatalf("未知预设错误应列出可用预设: %v", err)
	}
	if _, err := ReferenceEclipseFromSource(SchemeSource{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"}, fixture); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("互斥错误应可读: %v", err)
	}
	if _, err := ReferenceEclipseFromSource(SchemeSource{}, fixture); err == nil {
		t.Fatal("缺省来源应拒绝")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("缺省来源错误应可读: %v", err)
	}
	if _, err := ReferenceEclipseFromSource(SchemeSource{Preset: "a"}, fixture); err == nil {
		t.Fatal("不带 scheme- 前缀的别名应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") {
		t.Fatalf("非法预设错误应列出可用预设: %v", err)
	}
}

func TestReferenceEclipseFromSourceWithPortsParityAndCustomPorts(t *testing.T) {
	fixture := readReference(t)
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	want, err := ReferenceEclipseFromSource(SchemeSource{Preset: "scheme-a"}, fixture)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReferenceEclipseFromSourceWithPorts(SchemeSource{Preset: "scheme-a"}, fixture, ports)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatal("默认端口 ReferenceEclipseFromSourceWithPorts 与 ReferenceEclipseFromSource 不一致")
	}
	assertReferenceEclipseHonesty(t, got)

	if _, err := ReferenceEclipseFromSourceWithPorts(SchemeSource{Preset: "scheme-a"}, fixture, Ports{}); err == nil {
		t.Fatal("空端口应拒绝")
	}

	fileScheme, fileHash := load(t, "../../configs/schemes/scheme-a.json")
	wantFile, err := FormatEclipseReference(fileScheme, fileHash, fixture)
	if err != nil {
		t.Fatal(err)
	}
	gotFile, err := ReferenceEclipseFromSourceWithPorts(SchemeSource{Path: "../../configs/schemes/scheme-a.json"}, fixture, ports)
	if err != nil {
		t.Fatal(err)
	}
	if gotFile != wantFile {
		t.Fatal("路径 ReferenceEclipseFromSourceWithPorts 与 FormatEclipseReference 不一致")
	}

	log := &portCallLog{}
	stubPorts, _, _, _ := successfulStubPorts(log)
	gotStub, err := ReferenceEclipseFromSourceWithPorts(SchemeSource{Preset: "scheme-a"}, fixture, stubPorts)
	if err != nil {
		t.Fatal(err)
	}
	if calls := log.snapshot(); len(calls) == 0 {
		t.Fatal("地影参考路径应调用内核端口读取已发表地影时长")
	}
	if !strings.Contains(gotStub, "published_eclipse_duration_s: 2000.000000") {
		t.Fatalf("自定义端口未采用桩端口地影时长\n%s", gotStub)
	}
	assertReferenceEclipseHonesty(t, gotStub)
}

func TestReferenceEclipseFromSourceWithPortsRejectsEmptyPortsOnPresets(t *testing.T) {
	fixture := readReference(t)
	for _, id := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if _, err := ReferenceEclipseFromSourceWithPorts(SchemeSource{Preset: id}, fixture, Ports{}); err == nil {
			t.Fatalf("%s 空端口应拒绝", id)
		}
	}
}

func TestReferenceEclipseFromSourceConcurrentStayByteIdentical(t *testing.T) {
	fixture := readReference(t)
	want, err := ReferenceEclipseFromSource(SchemeSource{Preset: "scheme-a"}, fixture)
	if err != nil {
		t.Fatal(err)
	}
	errCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			text, err := ReferenceEclipseFromSource(SchemeSource{Preset: "scheme-a"}, fixture)
			if err != nil {
				errCh <- err.Error()
				return
			}
			if text != want {
				errCh <- "并发地影参考文本与基线不一致"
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

	wantB, err := ReferenceEclipseFromSource(SchemeSource{Preset: "scheme-b"}, fixture)
	if err != nil {
		t.Fatal(err)
	}
	presetErrCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			text, err := ReferenceEclipseFromSource(SchemeSource{Preset: "scheme-b"}, fixture)
			if err != nil {
				presetErrCh <- err.Error()
				return
			}
			if text != wantB {
				presetErrCh <- "并发方案 B 地影参考文本与基线不一致"
				return
			}
			presetErrCh <- ""
		}()
	}
	for i := 0; i < 8; i++ {
		if msg := <-presetErrCh; msg != "" {
			t.Fatal(msg)
		}
	}
}

func assertReferenceEclipseSourceParity(t *testing.T, label, want string, wantErr error, got string, gotErr error) {
	t.Helper()
	if (wantErr == nil) != (gotErr == nil) {
		t.Fatalf("%s 成败不一致: wantErr=%v gotErr=%v", label, wantErr, gotErr)
	}
	if wantErr != nil {
		if wantErr.Error() != gotErr.Error() {
			t.Fatalf("%s 错误不一致: want=%v got=%v", label, wantErr, gotErr)
		}
		if got != "" {
			t.Fatalf("%s 失败后仍返回文本", label)
		}
		return
	}
	if want != got {
		t.Fatalf("%s 地影参考文本不一致", label)
	}
}

func assertReferenceEclipseHonesty(t *testing.T, text string) {
	t.Helper()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"role: reference_only",
		"authority: published_cylindrical_umbra",
		"replaces_published_output: false",
		"illumination_sunlit_fraction: not_rewritten",
		"energy_ledger: not_rewritten",
		"这不是阶段 F，也不是飞行预测。",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("地影参考文本缺少 %q\n%s", want, text)
		}
	}
}
