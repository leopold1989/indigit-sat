package application

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
)

func TestPublishImagingAccessFromSourcePresetsMatchDiskFiles(t *testing.T) {
	cases := []struct {
		preset string
		access string
	}{
		{"scheme-a", "../../configs/access/imaging-access-a.json"},
		{"scheme-b", "../../configs/access/imaging-access-b.json"},
		{"scheme-6u-dd", "../../configs/access/imaging-access-a.json"},
		{"scheme-6u-am", "../../configs/access/imaging-access-b.json"},
	}
	for _, tc := range cases {
		path := "../../configs/schemes/" + tc.preset + ".json"
		fileScheme, fileHash := load(t, path)
		access := loadAccessFileForTest(t, tc.access)
		want, wantErr := PublishImagingAccess(fileScheme, fileHash, access)
		got, gotErr := PublishImagingAccessFromSource(SchemeSource{Preset: tc.preset}, access)
		assertImagingAccessSourceParity(t, tc.preset+" 预设", want, wantErr, got, gotErr)

		fromFile, fromFileErr := PublishImagingAccessFromSource(SchemeSource{Path: path}, access)
		assertImagingAccessSourceParity(t, tc.preset+" 路径", want, wantErr, fromFile, fromFileErr)
	}

	for _, tc := range []struct {
		preset string
		access string
	}{
		{"scheme-a", "../../configs/access/imaging-access-a.json"},
		{"scheme-b", "../../configs/access/imaging-access-b.json"},
	} {
		got, err := PublishImagingAccessFromSource(SchemeSource{Preset: tc.preset}, loadAccessFileForTest(t, tc.access))
		if err != nil {
			t.Fatalf("%s 预设 PublishImagingAccessFromSource: %v", tc.preset, err)
		}
		assertImagingAccessHonesty(t, got)
	}

	for _, id := range []string{"scheme-6u-dd", "scheme-6u-am"} {
		for _, accessPath := range []string{
			"../../configs/access/imaging-access-a.json",
			"../../configs/access/imaging-access-b.json",
		} {
			_, err := PublishImagingAccessFromSource(SchemeSource{Preset: id}, loadAccessFileForTest(t, accessPath))
			if err == nil {
				t.Fatalf("%s 配 %s 应因 scheme_id 不一致拒绝", id, accessPath)
			}
			if !strings.Contains(err.Error(), "scheme_id: 与方案 id 不一致") {
				t.Fatalf("%s 拒绝信息应保持 scheme_id 绑定: %v", id, err)
			}
		}
	}
}

func TestPublishImagingAccessFromSourcePresetIndependentOfWorkingDirectory(t *testing.T) {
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
	wantA, err := PublishImagingAccessFromSource(SchemeSource{Path: schemeAPath}, accessA)
	if err != nil {
		t.Fatal(err)
	}
	wantB, err := PublishImagingAccessFromSource(SchemeSource{Path: schemeBPath}, accessB)
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())
	gotA, err := PublishImagingAccessFromSource(SchemeSource{Preset: "scheme-a"}, accessA)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotA, wantA) {
		t.Fatal("跨目录方案 A 预设序列应与绝对路径基线逐字节一致")
	}
	assertImagingAccessHonesty(t, gotA)

	gotB, err := PublishImagingAccessFromSource(SchemeSource{Preset: "scheme-b"}, accessB)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotB, wantB) {
		t.Fatal("跨目录方案 B 预设序列应与绝对路径基线逐字节一致")
	}
	assertImagingAccessHonesty(t, gotB)

	for _, id := range []string{"scheme-6u-dd", "scheme-6u-am"} {
		_, err := PublishImagingAccessFromSource(SchemeSource{Preset: id}, accessA)
		if err == nil {
			t.Fatalf("%s 配方案 A 访问夹具应拒绝", id)
		}
		if !strings.Contains(err.Error(), "scheme_id: 与方案 id 不一致") {
			t.Fatalf("%s 跨目录错误应来自已加载预设: %v", id, err)
		}
	}

	gotFileA, err := PublishImagingAccessFromSource(SchemeSource{Path: schemeAPath}, accessA)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotFileA, wantA) {
		t.Fatal("跨目录绝对路径方案 A 序列应与基线逐字节一致")
	}
}

func TestPublishImagingAccessFromSourceRejectsUnknownAndExclusive(t *testing.T) {
	access := loadAccessFileForTest(t, "../../configs/access/imaging-access-a.json")
	if _, err := PublishImagingAccessFromSource(SchemeSource{Preset: "scheme-unknown"}, access); err == nil {
		t.Fatal("未知预设应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") || !strings.Contains(err.Error(), "scheme-b") || !strings.Contains(err.Error(), "scheme-6u-dd") || !strings.Contains(err.Error(), "scheme-6u-am") {
		t.Fatalf("未知预设错误应列出可用预设: %v", err)
	}
	if _, err := PublishImagingAccessFromSource(SchemeSource{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"}, access); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("互斥错误应可读: %v", err)
	}
	if _, err := PublishImagingAccessFromSource(SchemeSource{}, access); err == nil {
		t.Fatal("缺省来源应拒绝")
	} else if !strings.Contains(err.Error(), "必须二选一") {
		t.Fatalf("缺省来源错误应可读: %v", err)
	}
	if _, err := PublishImagingAccessFromSource(SchemeSource{Preset: "a"}, access); err == nil {
		t.Fatal("不带 scheme- 前缀的别名应拒绝")
	} else if !strings.Contains(err.Error(), "scheme-a") {
		t.Fatalf("非法预设错误应列出可用预设: %v", err)
	}
}

func TestPublishImagingAccessFromSourceConcurrentStayByteIdentical(t *testing.T) {
	access := loadAccessFileForTest(t, "../../configs/access/imaging-access-a.json")
	want, err := PublishImagingAccessFromSource(SchemeSource{Preset: "scheme-a"}, access)
	if err != nil {
		t.Fatal(err)
	}
	errCh := make(chan string, 8)
	for i := 0; i < 8; i++ {
		go func() {
			body, err := PublishImagingAccessFromSource(SchemeSource{Preset: "scheme-a"}, access)
			if err != nil {
				errCh <- err.Error()
				return
			}
			if !bytes.Equal(body, want) {
				errCh <- "并发成像访问序列与基线不一致"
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

func loadAccessFileForTest(t *testing.T, path string) accessjson.File {
	t.Helper()
	access, err := accessjson.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return access
}

func assertImagingAccessSourceParity(t *testing.T, label string, want []byte, wantErr error, got []byte, gotErr error) {
	t.Helper()
	if (wantErr == nil) != (gotErr == nil) {
		t.Fatalf("%s 成败不一致: wantErr=%v gotErr=%v", label, wantErr, gotErr)
	}
	if wantErr != nil {
		if wantErr.Error() != gotErr.Error() {
			t.Fatalf("%s 错误不一致: want=%v got=%v", label, wantErr, gotErr)
		}
		if len(got) != 0 {
			t.Fatalf("%s 失败后仍返回序列", label)
		}
		return
	}
	if !bytes.Equal(want, got) {
		t.Fatalf("%s 成像访问序列不一致", label)
	}
}

func assertImagingAccessHonesty(t *testing.T, body []byte) {
	t.Helper()
	text := string(body)
	for _, want := range []string{
		`"command": "sat access"`,
		`"scientific_status": "unverified"`,
		`"output_marking": "simulated"`,
		`"footprint_resolution": "missing"`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("成像访问序列缺少 %q", want)
		}
	}
}

func TestPublishImagingAccessFromSourceDoesNotReadRelativeDiskFromTempDir(t *testing.T) {
	accessPath, err := filepath.Abs("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	access := loadAccessFileForTest(t, accessPath)
	t.Chdir(t.TempDir())
	if _, err := os.Stat("../../configs/schemes/scheme-a.json"); err == nil {
		t.Fatal("临时目录不应还能读到仓库方案相对路径")
	}
	got, err := PublishImagingAccessFromSource(SchemeSource{Preset: "scheme-a"}, access)
	if err != nil {
		t.Fatal(err)
	}
	assertImagingAccessHonesty(t, got)
}
