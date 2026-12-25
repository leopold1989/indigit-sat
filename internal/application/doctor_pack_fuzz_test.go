package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fuzzDoctorPackPayloadLimit = 64 << 10

func FuzzRunDoctorWithPack(f *testing.F) {
	root := fuzzDoctorRepoRoot(f)
	ports, err := DefaultPorts()
	if err != nil {
		f.Fatal(err)
	}
	legal := writeFuzzTradePack(f)
	legalManifest, err := os.ReadFile(filepath.Join(legal, tradePackManifestName))
	if err != nil {
		f.Fatal(err)
	}

	f.Add(uint8(0), []byte{})
	f.Add(uint8(1), []byte(`{`))
	f.Add(uint8(1), []byte(`{}`))
	f.Add(uint8(1), []byte(`[]`))
	f.Add(uint8(1), []byte(``))
	f.Add(uint8(1), legalManifest)
	f.Add(uint8(2), []byte(`../escape.md`))
	f.Add(uint8(2), []byte(`/abs.md`))
	f.Add(uint8(2), []byte(`foo/../../etc/passwd`))
	f.Add(uint8(3), []byte(`compare.md`))
	f.Add(uint8(4), []byte{0})
	f.Add(uint8(4), []byte{8})
	f.Add(uint8(5), []byte(`verified`))
	f.Add(uint8(6), []byte{})
	f.Add(uint8(7), []byte(`extra.txt`))
	f.Add(uint8(1), []byte(`{"title":"fuzz","spec_sha256":"sha256:aa","artifacts":[{"name":"../escape.md","bytes":1,"sha256":"sha256:aa"}]}`))

	f.Fuzz(func(t *testing.T, kind uint8, payload []byte) {
		if len(payload) > fuzzDoctorPackPayloadLimit {
			return
		}
		packDir := t.TempDir()
		missing := kind%8 == 6
		if missing {
			packDir = filepath.Join(packDir, "missing-pack")
		} else {
			if err := copyDoctorPackDir(legal, packDir); err != nil {
				t.Fatal(err)
			}
			applyFuzzDoctorPackMutation(t, packDir, kind%8, payload)
		}

		var before map[string]string
		if !missing {
			before = snapshotTradePackDir(t, packDir)
		}

		report := RunDoctorWithPortsAndOptions(root, ports, DoctorOptions{PackDir: packDir})
		assertDoctorPackFuzzReport(t, report)

		if !missing {
			assertTradePackDirUnchanged(t, packDir, before)
		}

		md := FormatDoctorReportMarkdown(report)
		if strings.TrimSpace(md) == "" {
			t.Fatal("doctor Markdown 为空")
		}
		js, err := FormatDoctorReportJSON(report)
		if err != nil {
			t.Fatalf("doctor JSON 格式化失败: %v", err)
		}
		if strings.TrimSpace(js) == "" {
			t.Fatal("doctor JSON 为空")
		}
	})
}

func fuzzDoctorRepoRoot(f *testing.F) string {
	f.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		f.Fatal(err)
	}
	return root
}

func copyDoctorPackDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, body, 0o644)
	})
}

func applyFuzzDoctorPackMutation(t *testing.T, packDir string, kind uint8, payload []byte) {
	t.Helper()
	switch kind {
	case 1:
		if err := os.WriteFile(filepath.Join(packDir, tradePackManifestName), payload, 0o644); err != nil {
			t.Fatal(err)
		}
	case 2:
		name := strings.TrimSpace(string(payload))
		if name == "" {
			name = "../escape.md"
		}
		mutateFuzzPackManifestPath(t, packDir, name)
	case 3:
		name := fuzzPackArtifactName(payload, "compare.md")
		_ = os.Remove(filepath.Join(packDir, name))
	case 4:
		path := filepath.Join(packDir, "compare.md")
		raw, err := os.ReadFile(path)
		if err != nil {
			return
		}
		n := 0
		if len(raw) > 0 {
			if len(payload) == 0 {
				n = 0
			} else {
				n = int(payload[0]) % (len(raw) + 1)
			}
		}
		if err := os.WriteFile(path, raw[:n], 0o644); err != nil {
			t.Fatal(err)
		}
	case 5:
		rewriteFuzzPackHonesty(t, packDir, payload)
	case 7:
		name := fuzzPackArtifactName(payload, "extra-unlisted.txt")
		if name == tradePackManifestName {
			name = "extra-unlisted.txt"
		}
		_ = os.WriteFile(filepath.Join(packDir, name), payload, 0o644)
	}
}

func mutateFuzzPackManifestPath(t *testing.T, packDir, name string) {
	t.Helper()
	path := filepath.Join(packDir, tradePackManifestName)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := parseTradePackManifestInput(raw, tradePackManifestName)
	if err != nil {
		if writeErr := os.WriteFile(path, []byte(`{"artifacts":[{"name":"`+name+`"}]}`), 0o644); writeErr != nil {
			t.Fatal(writeErr)
		}
		return
	}
	if len(manifest.Artifacts) == 0 {
		manifest.Artifacts = []TradePackArtifact{{Name: name, Bytes: 1, SHA256: "sha256:00"}}
	} else {
		manifest.Artifacts[0].Name = name
	}
	encoded, err := encodeReportJSON(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(encoded), 0o644); err != nil {
		t.Fatal(err)
	}
}

func rewriteFuzzPackHonesty(t *testing.T, packDir string, payload []byte) {
	t.Helper()
	status := strings.TrimSpace(string(payload))
	if status == "" {
		status = "verified"
	}
	path := filepath.Join(packDir, "compare.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	text := string(raw)
	text = strings.ReplaceAll(text, `"scientific_status": "unverified"`, `"scientific_status": "`+status+`"`)
	text = strings.ReplaceAll(text, `"scientific_status":"unverified"`, `"scientific_status":"`+status+`"`)
	text = strings.ReplaceAll(text, `"sat_req_007": "not_satisfied"`, `"sat_req_007": "satisfied"`)
	text = strings.ReplaceAll(text, `"sat_req_007":"not_satisfied"`, `"sat_req_007":"satisfied"`)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fuzzPackArtifactName(payload []byte, fallback string) string {
	name := strings.TrimSpace(string(payload))
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, `\`) || strings.Contains(name, "..") {
		return fallback
	}
	return name
}

func assertDoctorPackFuzzReport(t *testing.T, report DoctorReport) {
	t.Helper()
	if report.Total != 8 || len(report.Checks) != 8 {
		t.Fatalf("带 PackDir 时应有 8 项检查: %#v", report)
	}
	if report.Passed+report.Failed != report.Total {
		t.Fatalf("通过/失败计数不一致: %#v", report)
	}
	if report.OK != (report.Failed == 0 && report.Total > 0) {
		t.Fatalf("OK 与 Failed 不一致: %#v", report)
	}
	want := []string{DoctorCheckPackManifest, DoctorCheckPackIntegrity, DoctorCheckPackHonesty}
	found := map[string]DoctorCheck{}
	for _, check := range report.Checks {
		found[check.ID] = check
		if !check.OK && strings.TrimSpace(check.Detail) == "" {
			t.Fatalf("%s 失败时 Detail 为空", check.ID)
		}
	}
	for _, id := range want {
		check, ok := found[id]
		if !ok {
			t.Fatalf("缺少资料包检查项 %s", id)
		}
		if strings.TrimSpace(check.Name) == "" {
			t.Fatalf("%s 缺少名称", id)
		}
	}
	if report.Honesty.OutputMarking != "simulated" || report.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("doctor 诚实标记 = %#v", report.Honesty)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("doctor 阶段边界 = %#v", report.Honesty)
	}
}
