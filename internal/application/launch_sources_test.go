package application

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLaunchConstraintFromSourceFourPresetsMatchDiskFiles(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		fileScheme, fileHash := load(t, path)
		want, wantErr := FormatLaunchConstraint(fileScheme, fileHash)
		got, gotErr := LaunchConstraintFromSource(SchemeSource{Preset: id})
		assertLaunchConstraintSourceParity(t, id+" 预设", want, wantErr, got, gotErr)

		fromFile, fromFileErr := LaunchConstraintFromSource(SchemeSource{Path: path})
		assertLaunchConstraintSourceParity(t, id+" 路径", want, wantErr, fromFile, fromFileErr)
	}

	for _, path := range []string{
		"../../configs/schemes/scheme-launch-match.json",
		"../../configs/schemes/scheme-launch-mismatch.json",
	} {
		fileScheme, fileHash := load(t, path)
		want, err := FormatLaunchConstraint(fileScheme, fileHash)
		if err != nil {
			t.Fatalf("%s 磁盘 FormatLaunchConstraint: %v", path, err)
		}
		got, err := LaunchConstraintFromSource(SchemeSource{Path: path})
		if err != nil {
			t.Fatalf("%s 路径 LaunchConstraintFromSource: %v", path, err)
		}
		if got != want {
			t.Fatalf("%s 路径文本应与 FormatLaunchConstraint 逐字节一致", path)
		}
		assertLaunchConstraintHonesty(t, got)
	}
}

func TestLaunchConstraintFromSourcePresetIndependentOfWorkingDirectory(t *testing.T) {
	matchPath, err := filepath.Abs("../../configs/schemes/scheme-launch-match.json")
	if err != nil {
		t.Fatal(err)
	}
	mismatchPath, err := filepath.Abs("../../configs/schemes/scheme-launch-mismatch.json")
	if err != nil {
		t.Fatal(err)
	}
	wantMatch, err := LaunchConstraintFromSource(SchemeSource{Path: matchPath})
	if err != nil {
		t.Fatal(err)
	}
	wantMismatch, err := LaunchConstraintFromSource(SchemeSource{Path: mismatchPath})
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())
	for _, id := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		_, err := LaunchConstraintFromSource(SchemeSource{Preset: id})
		if err == nil {
			t.Fatalf("%s 没有发射约束时应拒绝", id)
		}
		if !strings.Contains(err.Error(), "方案没有已发表的发射约束") {
			t.Fatalf("%s 跨目录错误应来自已加载预设: %v", id, err)
		}
	}

	gotMatch, err := LaunchConstraintFromSource(SchemeSource{Path: matchPath})
	if err != nil {
		t.Fatal(err)
	}
	if gotMatch != wantMatch {
		t.Fatal("跨目录绝对路径一致方案文本应与基线逐字节一致")
	}
	assertLaunchConstraintHonesty(t, gotMatch)

	gotMismatch, err := LaunchConstraintFromSource(SchemeSource{Path: mismatchPath})
	if err != nil {
		t.Fatal(err)
	}
	if gotMismatch != wantMismatch {
		t.Fatal("跨目录绝对路径不一致方案文本应与基线逐字节一致")
	}
	assertLaunchConstraintHonesty(t, gotMismatch)
}

func TestLaunchConstraintFromSourceRejectsUnknownAndExclusive(t *testing.T) {
	if _, err := LaunchConstraintFromSource(SchemeSource{Preset: "scheme-unknown"}); err == nil {
		t.Fatal("未知预设应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") || !strings.Contains(err.Error(), "scheme-b") || !strings.Contains(err.Error(), "scheme-6u-dd") || !strings.Contains(err.Error(), "scheme-6u-am") {
		t.Fatalf("未知预设错误应列出可用预设: %v", err)
	}
	if _, err := LaunchConstraintFromSource(SchemeSource{Path: "../../configs/schemes/scheme-launch-match.json", Preset: "scheme-a"}); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("互斥错误应可读: %v", err)
	}
	if _, err := LaunchConstraintFromSource(SchemeSource{}); err == nil {
		t.Fatal("缺省来源应拒绝")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("缺省来源错误应可读: %v", err)
	}
	if _, err := LaunchConstraintFromSource(SchemeSource{Preset: "a"}); err == nil {
		t.Fatal("不带 scheme- 前缀的别名应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") {
		t.Fatalf("非法预设错误应列出可用预设: %v", err)
	}
}

func TestLaunchConstraintFromSourceWithPortsParityAndCustomPorts(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	want, err := LaunchConstraintFromSource(SchemeSource{Path: "../../configs/schemes/scheme-launch-match.json"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := LaunchConstraintFromSourceWithPorts(SchemeSource{Path: "../../configs/schemes/scheme-launch-match.json"}, ports)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatal("默认端口 LaunchConstraintFromSourceWithPorts 与 LaunchConstraintFromSource 不一致")
	}
	assertLaunchConstraintHonesty(t, got)

	if _, err := LaunchConstraintFromSourceWithPorts(SchemeSource{Path: "../../configs/schemes/scheme-launch-match.json"}, Ports{}); err == nil {
		t.Fatal("空端口应拒绝")
	}

	fileScheme, fileHash := load(t, "../../configs/schemes/scheme-launch-match.json")
	wantFile, err := FormatLaunchConstraint(fileScheme, fileHash)
	if err != nil {
		t.Fatal(err)
	}
	gotFile, err := LaunchConstraintFromSourceWithPorts(SchemeSource{Path: "../../configs/schemes/scheme-launch-match.json"}, ports)
	if err != nil {
		t.Fatal(err)
	}
	if gotFile != wantFile {
		t.Fatal("路径 LaunchConstraintFromSourceWithPorts 与 FormatLaunchConstraint 不一致")
	}

	log := &portCallLog{}
	stubPorts, _, _, _ := successfulStubPorts(log)
	gotStub, err := LaunchConstraintFromSourceWithPorts(SchemeSource{Path: "../../configs/schemes/scheme-launch-mismatch.json"}, stubPorts)
	if err != nil {
		t.Fatal(err)
	}
	if calls := log.snapshot(); len(calls) != 0 {
		t.Fatalf("发射约束路径不应调用内核端口: %v", calls)
	}
	if !strings.Contains(gotStub, "injection_consistency: inconsistent") {
		t.Fatalf("自定义端口未保持不一致结论\n%s", gotStub)
	}
	assertLaunchConstraintHonesty(t, gotStub)
}

func TestLaunchConstraintFromSourceWithPortsRejectsEmptyPortsOnPresets(t *testing.T) {
	for _, id := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		if _, err := LaunchConstraintFromSourceWithPorts(SchemeSource{Preset: id}, Ports{}); err == nil {
			t.Fatalf("%s 空端口应拒绝", id)
		}
	}
}

func TestLaunchConstraintFromSourceConcurrentStayByteIdentical(t *testing.T) {
	want, err := LaunchConstraintFromSource(SchemeSource{Path: "../../configs/schemes/scheme-launch-match.json"})
	if err != nil {
		t.Fatal(err)
	}
	errCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			text, err := LaunchConstraintFromSource(SchemeSource{Path: "../../configs/schemes/scheme-launch-match.json"})
			if err != nil {
				errCh <- err.Error()
				return
			}
			if text != want {
				errCh <- "并发发射约束文本与基线不一致"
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

	presetErrCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			_, err := LaunchConstraintFromSource(SchemeSource{Preset: "scheme-a"})
			if err == nil {
				presetErrCh <- "没有发射约束的预设应拒绝"
				return
			}
			if !strings.Contains(err.Error(), "方案没有已发表的发射约束") {
				presetErrCh <- err.Error()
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

func assertLaunchConstraintSourceParity(t *testing.T, label, want string, wantErr error, got string, gotErr error) {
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
		t.Fatalf("%s 发射约束文本不一致", label)
	}
}

func assertLaunchConstraintHonesty(t *testing.T, text string) {
	t.Helper()
	for _, want := range []string{
		"scientific_status: unverified",
		"output_marking: simulated",
		"orbit_inputs: not_rewritten",
		"energy_ledger: not_entered",
		"authorized_factors: not_added",
		"这不是火箭飞行，也不是运载选型。",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("发射约束文本缺少 %q\n%s", want, text)
		}
	}
}
