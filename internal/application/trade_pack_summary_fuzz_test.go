package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fuzzTradePackManifestLimit = 64 << 10

func FuzzBuildTradePackSummary(f *testing.F) {
	dir := writeFuzzTradePack(f)
	raw, err := os.ReadFile(filepath.Join(dir, tradePackManifestName))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(raw)
	f.Add([]byte(`{}`))
	f.Add([]byte(`[]`))
	f.Add([]byte(`null`))
	f.Add([]byte(``))
	f.Add([]byte(`{`))
	f.Add([]byte(`{"title":"fuzz","spec_sha256":"sha256:aa"}`))
	f.Add([]byte(`{"title":"fuzz","spec_sha256":"sha256:aa","schemes":[],"artifacts":[],"honesty":{"output_marking":"simulated","scientific_status":"unverified","sat_req_007":"not_satisfied","stage_f":"not_met","note":"n"}}`))
	f.Add([]byte(`{"title":"","spec_sha256":"sha256:aa"}`))
	f.Add([]byte(`{"title":"fuzz","spec_sha256":""}`))
	f.Add([]byte(`{"title":"fuzz","spec_sha256":"sha256:aa","unknown":1}`))
	f.Add([]byte(`{"title":"fuzz","spec_sha256":"sha256:aa"}{"extra":true}`))
	f.Add([]byte(`{"title":"fuzz","spec_sha256":"sha256:aa","artifacts":[{"name":"../escape.md","bytes":1,"sha256":"sha256:aa"}]}`))
	f.Add([]byte(`{"title":"fuzz","spec_sha256":"sha256:aa","artifacts":[{"name":"/abs.md","bytes":1,"sha256":"sha256:aa"}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > fuzzTradePackManifestLimit {
			return
		}
		packDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(packDir, tradePackManifestName), data, 0o644); err != nil {
			t.Fatal(err)
		}
		summary, err := BuildTradePackSummary(packDir)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("非法资料包清单应返回可读错误")
			}
			return
		}
		assertTradePackSummaryFuzzSuccess(t, summary)
		for _, format := range []string{ReportFormatText, ReportFormatMarkdown, ReportFormatJSON, ""} {
			text, formatErr := FormatTradePackSummaryReport(summary, format)
			if formatErr != nil {
				if strings.TrimSpace(formatErr.Error()) == "" {
					t.Fatal("摘要格式化失败时应返回可读错误")
				}
				t.Fatalf("成功摘要格式化失败: %v", formatErr)
			}
			if strings.TrimSpace(text) == "" {
				t.Fatalf("成功摘要 %q 格式化结果为空", format)
			}
		}
	})
}

func writeFuzzTradePack(f *testing.F) string {
	f.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		f.Fatal(err)
	}
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	dir := filepath.Join(f.TempDir(), "pack")
	if _, err := RunTradePack(specPath, "", dir); err != nil {
		f.Fatal(err)
	}
	return dir
}

func assertTradePackSummaryFuzzSuccess(t *testing.T, summary TradePackSummary) {
	t.Helper()
	if summary.Command != tradePackSummaryHeadline {
		t.Fatalf("命令 = %s", summary.Command)
	}
	if strings.TrimSpace(summary.PackName) == "" || strings.TrimSpace(summary.SpecSHA256) == "" {
		t.Fatalf("成功摘要缺少资料包身份: %#v", summary)
	}
	if summary.ArtifactCount != len(summary.Artifacts) {
		t.Fatalf("产物数量 = %d，索引 = %d", summary.ArtifactCount, len(summary.Artifacts))
	}
	if summary.Honesty.OutputMarking != "simulated" || summary.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", summary.Honesty)
	}
	if summary.Honesty.SatReq007 != SatReq007NotSatisfied || summary.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", summary.Honesty)
	}
}
