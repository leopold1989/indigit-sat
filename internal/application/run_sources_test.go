package application

import (
	"strings"
	"testing"
)

func TestRunFromSourceFourPresetsMatchDiskFiles(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		fileScheme, fileHash := load(t, path)
		want, err := Run(fileScheme, fileHash)
		if err != nil {
			t.Fatalf("%s 磁盘 Run: %v", id, err)
		}

		got, err := RunFromSource(SchemeSource{Preset: id})
		if err != nil {
			t.Fatalf("%s 预设 RunFromSource: %v", id, err)
		}
		assertRunResultEqual(t, id+" 预设", want, got)
		if got.SchemeID != id {
			t.Fatalf("%s 方案编号 = %s", id, got.SchemeID)
		}
		assertRunHonesty(t, got)

		fromFile, err := RunFromSource(SchemeSource{Path: path})
		if err != nil {
			t.Fatalf("%s 路径 RunFromSource: %v", id, err)
		}
		assertRunResultEqual(t, id+" 路径", want, fromFile)
	}
}

func TestRunFromSourcePresetIndependentOfWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	got, err := RunFromSource(SchemeSource{Preset: "scheme-a"})
	if err != nil {
		t.Fatal(err)
	}
	if got.SchemeID != "scheme-a" || got.FrozenIdentity != schemeAIdentity {
		t.Fatalf("工作目录变化后运行基线 = %s %s", got.SchemeID, got.FrozenIdentity)
	}
	assertRunHonesty(t, got)

	sixU, err := RunFromSource(SchemeSource{Preset: "scheme-6u-am"})
	if err != nil {
		t.Fatal(err)
	}
	if sixU.SchemeID != "scheme-6u-am" {
		t.Fatalf("工作目录变化后 6U 方案编号 = %s", sixU.SchemeID)
	}
	assertRunHonesty(t, sixU)
}

func TestRunFromSourceRejectsUnknownAndExclusive(t *testing.T) {
	if _, err := RunFromSource(SchemeSource{Preset: "scheme-unknown"}); err == nil {
		t.Fatal("未知预设应拒绝")
	}
	if _, err := RunFromSource(SchemeSource{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"}); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	}
	if _, err := RunFromSource(SchemeSource{}); err == nil {
		t.Fatal("缺省来源应拒绝")
	}
	if _, err := RunFromSource(SchemeSource{Preset: "a"}); err == nil {
		t.Fatal("不带 scheme- 前缀的别名应拒绝")
	}
}

func TestRunFromSourceWithPortsParityAndCustomPorts(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	want, err := RunFromSource(SchemeSource{Preset: "scheme-a"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := RunFromSourceWithPorts(SchemeSource{Preset: "scheme-a"}, ports)
	if err != nil {
		t.Fatal(err)
	}
	assertRunResultEqual(t, "默认端口", want, got)

	if _, err := RunFromSourceWithPorts(SchemeSource{Preset: "scheme-a"}, Ports{}); err == nil {
		t.Fatal("空端口应拒绝")
	}

	fileScheme, fileHash := load(t, "../../configs/schemes/scheme-a.json")
	log := &portCallLog{}
	stubPorts, _, _, _ := successfulStubPorts(log)
	wantStub, err := RunWithPorts(fileScheme, fileHash, stubPorts)
	if err != nil {
		t.Fatal(err)
	}
	gotStub, err := RunFromSourceWithPorts(SchemeSource{Preset: "scheme-a"}, stubPorts)
	if err != nil {
		t.Fatal(err)
	}
	assertRunResultEqual(t, "自定义端口", wantStub, gotStub)
	if gotStub.OutputMarking != "simulated" || gotStub.ScientificStatus != "unverified" {
		t.Fatalf("自定义端口诚实标记 = %s / %s", gotStub.OutputMarking, gotStub.ScientificStatus)
	}
}

func TestRunFromSourceConcurrentStayByteIdentical(t *testing.T) {
	want, err := RunFromSource(SchemeSource{Preset: "scheme-a"})
	if err != nil {
		t.Fatal(err)
	}
	wantText := FormatRun(want)
	errCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			result, err := RunFromSource(SchemeSource{Preset: "scheme-a"})
			if err != nil {
				errCh <- err.Error()
				return
			}
			if FormatRun(result) != wantText {
				errCh <- "并发预设运行与基线不一致"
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

func assertRunResultEqual(t *testing.T, label string, want, got Result) {
	t.Helper()
	if FormatRun(want) != FormatRun(got) {
		t.Fatalf("%s 运行文本不一致", label)
	}
	if want.FrozenIdentity != got.FrozenIdentity || want.SourceSHA256 != got.SourceSHA256 {
		t.Fatalf("%s 身份或源哈希不一致", label)
	}
}

func assertRunHonesty(t *testing.T, result Result) {
	t.Helper()
	if result.OutputMarking != "simulated" || result.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %s / %s", result.OutputMarking, result.ScientificStatus)
	}
	text := FormatRun(result)
	for _, want := range []string{"simulated", "unverified"} {
		if !strings.Contains(text, want) {
			t.Fatalf("运行文本缺少 %q", want)
		}
	}
}
