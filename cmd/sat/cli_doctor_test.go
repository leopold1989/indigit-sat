package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorCLIMarkdownJSONAndOut(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../.."}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("markdown stderr = %s", stderr.String())
	}
	md := stdout.String()
	for _, want := range []string{
		"# 仓库自检",
		"`go_runtime`",
		"`preset_schemes`",
		"`authorized_factors`",
		"`workbench_fixtures`",
		"`fixture_bytes`",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q\n%s", want, md)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", "../..", "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	js := stdout.String()
	for _, want := range []string{
		`"ok": true`,
		`"passed": 5`,
		`"failed": 0`,
		`"total": 5`,
		`"go_version":`,
		`"platform":`,
		`"id": "go_runtime"`,
		`"sat_req_007": "not_satisfied"`,
		`"stage_f": "not_met"`,
		`"output_marking": "simulated"`,
		`"scientific_status": "unverified"`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("JSON 缺少 %q\n%s", want, js)
		}
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "doctor.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", "../..", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--out 与 stdout 不是同一份报告")
	}
}

func TestDoctorCLIRootFailurePrintsReportAndNonZero(t *testing.T) {
	root := t.TempDir()
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", root}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("空目录自检应返回非 0")
	}
	if stdout.Len() == 0 {
		t.Fatal("检查失败时仍应打印完整报告")
	}
	text := stdout.String()
	if !strings.Contains(text, "# 仓库自检") || !strings.Contains(text, "SAT-REQ-007: not_satisfied") {
		t.Fatalf("失败报告不完整\n%s", text)
	}
	if !strings.Contains(text, "失败") {
		t.Fatalf("失败报告应标明失败项\n%s", text)
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", root, "--format", "json"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("空目录 JSON 自检应返回非 0")
	}
	if !strings.Contains(stdout.String(), `"ok": false`) {
		t.Fatalf("失败 JSON 应写 ok=false\n%s", stdout.String())
	}
}

func TestDoctorCLIWithoutDistMatchesLegacyBytes(t *testing.T) {
	var mdOut, mdErr bytes.Buffer
	if code := Execute([]string{"doctor", "--root", "../.."}, &mdOut, &mdErr); code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, mdErr.String())
	}
	if strings.Contains(mdOut.String(), "`dist_") {
		t.Fatal("不传 --dist 时 Markdown 不应出现演示包检查项")
	}
	if strings.Contains(mdOut.String(), "`pack_") {
		t.Fatal("不传 --pack 时 Markdown 不应出现资料包检查项")
	}
	if !strings.Contains(mdOut.String(), "- 合计: 5") {
		t.Fatalf("不传 --dist 时应保持 5 项检查\n%s", mdOut.String())
	}

	var jsOut, jsErr bytes.Buffer
	if code := Execute([]string{"doctor", "--root", "../..", "--format", "json"}, &jsOut, &jsErr); code != 0 {
		t.Fatalf("json exit %d\n%s", code, jsErr.String())
	}
	if strings.Contains(jsOut.String(), `"id": "dist_`) {
		t.Fatal("不传 --dist 时 JSON 不应出现演示包检查项")
	}
	if strings.Contains(jsOut.String(), `"id": "pack_`) {
		t.Fatal("不传 --pack 时 JSON 不应出现资料包检查项")
	}
	if !strings.Contains(jsOut.String(), `"total": 5`) {
		t.Fatalf("不传 --dist 时 JSON 应保持 total=5\n%s", jsOut.String())
	}
}

func TestDoctorCLILegalDistPasses(t *testing.T) {
	dist := writeLegalCLIDist(t)
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../..", "--dist", dist}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法 dist exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"`dist_index_html`",
		"`dist_assets`",
		"`dist_budget`",
		"`dist_fixtures`",
		"- 合计: 9",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("合法 dist 报告缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", "../..", "--dist", dist, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法 dist json exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), `"ok": true`) || !strings.Contains(stdout.String(), `"total": 9`) {
		t.Fatalf("合法 dist JSON 未通过\n%s", stdout.String())
	}
}

func TestDoctorCLIDistFailuresPrintReportAndNonZero(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, dist string)
		needle string
	}{
		{
			name: "missing-index",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				if err := os.Remove(filepath.Join(dist, "index.html")); err != nil {
					t.Fatal(err)
				}
			},
			needle: "index.html",
		},
		{
			name: "sourcemap",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.js.map"), []byte("{}"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			needle: ".map",
		},
		{
			name: "absolute-assets",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				html := "<!doctype html><html><head><script src=\"/assets/index-test.js\"></script></head></html>\n"
				if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(html), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			needle: "/assets/",
		},
		{
			name: "over-budget",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.js"), make([]byte, 200*1024+1), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			needle: "超过预算",
		},
		{
			name: "tampered-fixture",
			mutate: func(t *testing.T, dist string) {
				t.Helper()
				path := filepath.Join(dist, "fixtures", "compare.txt")
				body, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, append(body, '\n'), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			needle: "compare.txt",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dist := writeLegalCLIDist(t)
			tc.mutate(t, dist)
			var stdout, stderr bytes.Buffer
			code := Execute([]string{"doctor", "--root", "../..", "--dist", dist}, &stdout, &stderr)
			if code == 0 {
				t.Fatalf("%s 应返回非 0\n%s", tc.name, stdout.String())
			}
			if stdout.Len() == 0 {
				t.Fatal("检查失败时仍应打印完整报告")
			}
			text := stdout.String()
			if !strings.Contains(text, "# 仓库自检") || !strings.Contains(text, "SAT-REQ-007: not_satisfied") {
				t.Fatalf("失败报告不完整\n%s", text)
			}
			if !strings.Contains(text, "失败") || !strings.Contains(text, tc.needle) {
				t.Fatalf("失败报告应标明失败项 %q\n%s", tc.needle, text)
			}
		})
	}
}

func writeLegalCLIDist(t *testing.T) string {
	t.Helper()
	root := "../.."
	dist := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dist, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dist, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	html := "<!doctype html><html><head><script type=\"module\" src=\"./assets/index-test.js\"></script><link rel=\"stylesheet\" href=\"./assets/index-test.css\"></head><body></body></html>\n"
	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.js"), []byte("console.log('entry');\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "index-test.css"), []byte("body{margin:0}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "three-vendor-test.js"), []byte("export const vendor = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(dist, "fixtures"), os.DirFS(filepath.Join(root, "workbench/public/fixtures"))); err != nil {
		t.Fatal(err)
	}
	return dist
}

func TestDoctorCLIWithoutPackMatchesLegacyBytes(t *testing.T) {
	var mdOut, mdErr bytes.Buffer
	if code := Execute([]string{"doctor", "--root", "../.."}, &mdOut, &mdErr); code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, mdErr.String())
	}
	if strings.Contains(mdOut.String(), "`pack_") {
		t.Fatal("不传 --pack 时 Markdown 不应出现资料包检查项")
	}
	if !strings.Contains(mdOut.String(), "- 合计: 5") {
		t.Fatalf("不传 --pack 时应保持 5 项检查\n%s", mdOut.String())
	}

	var jsOut, jsErr bytes.Buffer
	if code := Execute([]string{"doctor", "--root", "../..", "--format", "json"}, &jsOut, &jsErr); code != 0 {
		t.Fatalf("json exit %d\n%s", code, jsErr.String())
	}
	if strings.Contains(jsOut.String(), `"id": "pack_`) {
		t.Fatal("不传 --pack 时 JSON 不应出现资料包检查项")
	}
	if !strings.Contains(jsOut.String(), `"total": 5`) {
		t.Fatalf("不传 --pack 时 JSON 应保持 total=5\n%s", jsOut.String())
	}
}

func TestDoctorCLILegalDefaultPackPasses(t *testing.T) {
	pack := writeLegalCLIPack(t, false)
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法默认资料包 exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"`pack_manifest`",
		"`pack_integrity`",
		"`pack_honesty`",
		"- 合计: 8",
		"13",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("合法默认资料包报告缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", "../..", "--pack", pack, "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法默认资料包 json exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), `"ok": true`) || !strings.Contains(stdout.String(), `"total": 8`) {
		t.Fatalf("合法默认资料包 JSON 未通过\n%s", stdout.String())
	}
}

func TestDoctorCLILegalExtendedPackPasses(t *testing.T) {
	pack := writeLegalCLIPack(t, true)
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("合法扩展资料包 exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"`pack_manifest`",
		"`pack_integrity`",
		"`pack_honesty`",
		"- 合计: 8",
		"20",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("合法扩展资料包报告缺少 %q\n%s", want, text)
		}
	}
}

func TestDoctorCLIDistAndPackPasses(t *testing.T) {
	dist := writeLegalCLIDist(t)
	pack := writeLegalCLIPack(t, false)
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--root", "../..", "--dist", dist, "--pack", pack}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("dist+pack exit %d\n%s\n%s", code, stderr.String(), stdout.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"`dist_index_html`",
		"`pack_manifest`",
		"`pack_integrity`",
		"`pack_honesty`",
		"- 合计: 12",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("dist+pack 报告缺少 %q\n%s", want, text)
		}
	}
}

func TestDoctorCLIPackFailuresPrintReportAndNonZero(t *testing.T) {
	t.Run("missing-dir", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing-pack")
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"doctor", "--root", "../..", "--pack", missing}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("缺失目录应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
		if stdout.Len() == 0 {
			t.Fatal("检查失败时仍应打印完整报告")
		}
		text := stdout.String()
		if !strings.Contains(text, "# 仓库自检") || !strings.Contains(text, "SAT-REQ-007: not_satisfied") {
			t.Fatalf("失败报告不完整\n%s", text)
		}
		if !strings.Contains(text, "失败") || !strings.Contains(text, "`pack_manifest`") {
			t.Fatalf("失败报告应标明 pack_manifest\n%s", text)
		}
	})

	t.Run("malformed-manifest", func(t *testing.T) {
		pack := writeLegalCLIPack(t, false)
		if err := os.WriteFile(filepath.Join(pack, "manifest.json"), []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("畸形清单应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "`pack_manifest`") || !strings.Contains(stdout.String(), "失败") {
			t.Fatalf("畸形清单报告应标明失败\n%s", stdout.String())
		}
	})

	t.Run("tampered-bytes", func(t *testing.T) {
		pack := writeLegalCLIPack(t, false)
		if err := os.WriteFile(filepath.Join(pack, "compare.md"), []byte("tampered compare markdown\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("篡改产物应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "compare.md") || !strings.Contains(stdout.String(), "`pack_integrity`") {
			t.Fatalf("篡改报告应点名 compare.md\n%s", stdout.String())
		}
	})

	t.Run("honesty-tamper", func(t *testing.T) {
		pack := writeLegalCLIPack(t, false)
		path := filepath.Join(pack, "compare.json")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tampered := strings.Replace(string(raw), `"scientific_status": "unverified"`, `"scientific_status": "verified"`, 1)
		if tampered == string(raw) {
			t.Fatal("未能改写 compare.json 的科学状态")
		}
		if err := os.WriteFile(path, []byte(tampered), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"doctor", "--root", "../..", "--pack", pack}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("诚实边界被改写后应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "`pack_honesty`") && !strings.Contains(stdout.String(), "`pack_integrity`") {
			t.Fatalf("诚实边界失败报告应标明资料包检查项\n%s", stdout.String())
		}
	})
}

func writeLegalCLIPack(t *testing.T, extended bool) string {
	t.Helper()
	outDir := filepath.Join(t.TempDir(), "pack")
	if !extended {
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"trade-pack",
			"--spec", "../../configs/packs/default-sso-trade-pack.json",
			"--out-dir", outDir,
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("trade-pack exit %d\n%s", code, stderr.String())
		}
		return outDir
	}

	specPath := filepath.Join(t.TempDir(), "extended-pack.json")
	spec := `{
  "title": "扩展权衡资料包",
  "compare": {
    "a": "configs/schemes/scheme-a.json",
    "b": "configs/schemes/scheme-b.json"
  },
  "batch_compare": [
    "configs/schemes/scheme-a.json",
    "configs/schemes/scheme-b.json",
    "configs/schemes/scheme-6u-dd.json",
    "configs/schemes/scheme-6u-am.json"
  ],
  "sweeps": [
    {
      "id": "altitude",
      "scheme": "configs/schemes/scheme-a.json",
      "param": "altitude_m",
      "from": 450000,
      "to": 650000,
      "step": 25000
    },
    {
      "id": "ltan",
      "scheme": "configs/schemes/scheme-a.json",
      "param": "ltan_hours",
      "from": 6,
      "to": 12,
      "step": 1
    }
  ],
  "sweep_grids": [
    {
      "id": "altitude-ltan",
      "scheme": "configs/schemes/scheme-a.json",
      "x_param": "altitude_m",
      "x_min": 500000,
      "x_max": 600000,
      "x_steps": 3,
      "y_param": "ltan_hours",
      "y_min": 6,
      "y_max": 10.5,
      "y_steps": 3
    }
  ],
  "scheme_summaries": [
    {
      "id": "scheme-a",
      "scheme": "configs/schemes/scheme-a.json"
    }
  ],
  "scheme_diffs": [
    {
      "id": "a-vs-b",
      "base": "configs/schemes/scheme-a.json",
      "head": "configs/schemes/scheme-b.json"
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"trade-pack",
		"--spec", specPath,
		"--root", "../..",
		"--out-dir", outDir,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("extended trade-pack exit %d\n%s", code, stderr.String())
	}
	return outDir
}

func TestDoctorCLIRejectsBadFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"doctor", "--format", "csv"}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "md 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--root", ""}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("空 --root 应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") {
		t.Fatalf("空 --root 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--dist", ""}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("空 --dist 应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "--dist") {
		t.Fatalf("空 --dist 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"doctor", "--pack", ""}, &stdout, &stderr)
	if code == 0 || stdout.Len() != 0 {
		t.Fatalf("空 --pack 应拒绝，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入") || !strings.Contains(stderr.String(), "--pack") {
		t.Fatalf("空 --pack 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"help"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("help exit %d", code)
	}
	if !strings.HasPrefix(stdout.String(), "用法:") {
		t.Fatalf("帮助文本应以 用法: 开头\n%s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "sat doctor") {
		t.Fatal("帮助文本缺少 sat doctor")
	}
	if !strings.Contains(stdout.String(), "--pack") {
		t.Fatal("帮助文本缺少 --pack")
	}
	if !strings.Contains(stdout.String(), "sat trade-pack") {
		t.Fatal("帮助文本缺少 sat trade-pack")
	}
	if !strings.Contains(stdout.String(), "sat diff-pack") {
		t.Fatal("帮助文本缺少 sat diff-pack")
	}
	if !strings.Contains(stdout.String(), "sat verify-pack") {
		t.Fatal("帮助文本缺少 sat verify-pack")
	}
	if !strings.Contains(stdout.String(), "sat verify-pack --dir 资料包目录 [--format text|json] [--out 报告]") {
		t.Fatal("帮助文本缺少 sat verify-pack --out")
	}
	if !strings.Contains(stdout.String(), "sat show-pack") {
		t.Fatal("帮助文本缺少 sat show-pack")
	}
	if !strings.Contains(stdout.String(), "sat validate") {
		t.Fatal("帮助文本缺少 sat validate")
	}
	if !strings.Contains(stdout.String(), "sat init-scheme") {
		t.Fatal("帮助文本缺少 sat init-scheme")
	}
	if !strings.Contains(stdout.String(), "sat init-pack") {
		t.Fatal("帮助文本缺少 sat init-pack")
	}
	if !strings.Contains(stdout.String(), "sat list-presets") {
		t.Fatal("帮助文本缺少 sat list-presets")
	}
	if !strings.Contains(stdout.String(), "sat list-packs") {
		t.Fatal("帮助文本缺少 sat list-packs")
	}
}

func TestDoctorCLIAllPresets(t *testing.T) {
	var out, diag bytes.Buffer
	args := []string{"doctor", "--root", "../..", "--all-presets", "--dist", writeLegalCLIDist(t), "--pack", writeLegalCLIPack(t, true)}
	if code := Execute(args, &out, &diag); code != 0 || !strings.Contains(out.String(), "6 份预设方案") || !strings.Contains(out.String(), "合计: 12") {
		t.Fatalf("doctor 全部预设与两种包 exit %d: %s %s", code, out.String(), diag.String())
	}
}
