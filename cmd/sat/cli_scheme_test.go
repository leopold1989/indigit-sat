package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateCLIPresetSchemesAndDiagnostics(t *testing.T) {
	presets := []struct {
		path     string
		id       string
		identity string
	}{
		{"../../configs/schemes/scheme-a.json", "scheme-a", "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"},
		{"../../configs/schemes/scheme-b.json", "scheme-b", "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"},
		{"../../configs/schemes/scheme-6u-dd.json", "scheme-6u-dd", ""},
		{"../../configs/schemes/scheme-6u-am.json", "scheme-6u-am", ""},
	}
	for _, item := range presets {
		var stdout, stderr bytes.Buffer
		code := Execute([]string{"validate", "--scheme", item.path}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s exit %d\nstdout=%s\nstderr=%s", item.id, code, stdout.String(), stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("%s stderr = %s", item.id, stderr.String())
		}
		text := stdout.String()
		for _, want := range []string{item.id, "通过", "simulated", "unverified", "not_satisfied", "not_met", "不是科学验收"} {
			if !strings.Contains(text, want) {
				t.Fatalf("%s stdout 缺少 %q\n%s", item.id, want, text)
			}
		}
		if item.identity != "" && !strings.Contains(text, item.identity) {
			t.Fatalf("%s 缺少冻结身份 %s\n%s", item.id, item.identity, text)
		}
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"validate", "--scheme", "../../configs/schemes/scheme-a.json", "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	assertValidateJSONReport(t, stdout.String(), true, "../../configs/schemes/scheme-a.json", "scheme-a", "")
	if !strings.Contains(stdout.String(), "sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47") {
		t.Fatalf("json stdout = %s", stdout.String())
	}

	invalid := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", invalid, "--format", "json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("非法 JSON 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if stdout.Len() == 0 {
		t.Fatal("非法 JSON 仍应输出完整诊断")
	}
	if stderr.Len() != 0 {
		t.Fatalf("非法 JSON 不应写 stderr: %s", stderr.String())
	}
	assertValidateJSONReport(t, stdout.String(), false, invalid, "", "json:")

	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	outOfRange := filepath.Join(t.TempDir(), "ltan.json")
	if err := os.WriteFile(outOfRange, bytes.Replace(raw, []byte(`"value": 6`), []byte(`"value": 24`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", outOfRange}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("超范围字段应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "orbit.nodal_local_time_h.value") || !strings.Contains(stdout.String(), "未通过") {
		t.Fatalf("超范围诊断 = %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", filepath.Join(t.TempDir(), "missing.json")}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺失文件应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "读取失败") {
		t.Fatalf("缺失文件应写 stderr: %s", stderr.String())
	}
}

func TestValidateCLIDefaultTextByteStableAndFormatOut(t *testing.T) {
	schemeA := "../../configs/schemes/scheme-a.json"
	wantSuccess := validateSchemeASuccessText()

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"validate", "--scheme", schemeA}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("default text exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != wantSuccess {
		t.Fatalf("默认 text 与主干基线不一致\n%s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", schemeA, "--format", "text"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("explicit text exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != wantSuccess {
		t.Fatal("--format text 与默认 text 不一致")
	}

	raw, err := os.ReadFile(schemeA)
	if err != nil {
		t.Fatal(err)
	}
	invalid := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", invalid}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("畸形 JSON text 应退出 1，code=%d", code)
	}
	if stdout.String() != validateMalformedJSONText() {
		t.Fatalf("畸形 JSON 默认 text 与主干基线不一致\n%s", stdout.String())
	}

	outOfRange := filepath.Join(t.TempDir(), "ltan.json")
	if err := os.WriteFile(outOfRange, bytes.Replace(raw, []byte(`"value": 6`), []byte(`"value": 24`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", outOfRange, "--format", "text"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("越界 text 应退出 1，code=%d", code)
	}
	if stdout.String() != validateOutOfRangeLTANText() {
		t.Fatalf("越界默认 text 与主干基线不一致\n%s", stdout.String())
	}

	missing := filepath.Join(t.TempDir(), "missing.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", missing}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺失文件默认 text 应退出 2 且 stdout 为空，code=%d stdout=%q", code, stdout.String())
	}
	if stderr.String() != "读取失败: scheme: 文件不存在\n" {
		t.Fatalf("缺失文件 stderr 与主干基线不一致: %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", schemeA, "--format", "xml"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 --format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝输入: --format 只能是 text 或 json") {
		t.Fatalf("非法 --format stderr = %s", stderr.String())
	}

	out := filepath.Join(t.TempDir(), "validate.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", schemeA, "--format", "json", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--out 文件与 stdout JSON 不一致")
	}
	assertValidateJSONReport(t, stdout.String(), true, schemeA, "scheme-a", "")

	textOut := filepath.Join(t.TempDir(), "validate.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--scheme", schemeA, "--out", textOut}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("text --out exit %d\n%s", code, stderr.String())
	}
	written, err = os.ReadFile(textOut)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != wantSuccess || stdout.String() != wantSuccess {
		t.Fatal("text --out 应写出与默认 text 相同的报告，且 stdout 仍打印同一份报告")
	}
}

func TestValidateCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		if code := Execute([]string{"validate", "--scheme", path}, &fileOut, &fileErr); code != 0 {
			t.Fatalf("%s --scheme exit %d\n%s", id, code, fileErr.String())
		}
		var presetOut, presetErr bytes.Buffer
		if code := Execute([]string{"validate", "--preset", id}, &presetOut, &presetErr); code != 0 {
			t.Fatalf("%s --preset exit %d\n%s", id, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset 文本应与 --scheme 磁盘文件逐字节一致", id)
		}

		var fileJSON, fileJSONErr bytes.Buffer
		if code := Execute([]string{"validate", "--scheme", path, "--format", "json"}, &fileJSON, &fileJSONErr); code != 0 {
			t.Fatalf("%s --scheme json exit %d\n%s", id, code, fileJSONErr.String())
		}
		var presetJSON, presetJSONErr bytes.Buffer
		if code := Execute([]string{"validate", "--preset", id, "--format", "json"}, &presetJSON, &presetJSONErr); code != 0 {
			t.Fatalf("%s --preset json exit %d\n%s", id, code, presetJSONErr.String())
		}
		assertValidateJSONReport(t, presetJSON.String(), true, "preset:"+id, id, "")
		fileReport := strings.Replace(fileJSON.String(), `"scheme_path": "`+path+`"`, `"scheme_path": "preset:`+id+`"`, 1)
		if fileReport != presetJSON.String() {
			t.Fatalf("%s JSON 除 scheme_path 外应与磁盘文件一致\nfile=%s\npreset=%s", id, fileJSON.String(), presetJSON.String())
		}
	}

	wantSuccess := validateSchemeASuccessText()
	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"validate", "--preset", "scheme-a"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --preset exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != wantSuccess {
		t.Fatal("跨目录 --preset 文本应与方案 A 基线逐字节一致")
	}

	out := filepath.Join(t.TempDir(), "validate-preset.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"validate", "--preset", "scheme-a", "--format", "json", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 json --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--preset --out 文件与 stdout JSON 不一致")
	}
	assertValidateJSONReport(t, stdout.String(), true, "preset:scheme-a", "scheme-a", "")
}

func TestValidateCLIJSONFailureWritesReportThenNonZero(t *testing.T) {
	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}

	invalid := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	assertValidateJSONFailure(t, invalid, 1, "", "json:")

	missingField := filepath.Join(t.TempDir(), "missing-field.json")
	if err := os.WriteFile(missingField, []byte(`{"schema":"indigit-sat.scheme/v0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	assertValidateJSONFailure(t, missingField, 1, "", "")

	outOfRange := filepath.Join(t.TempDir(), "ltan.json")
	if err := os.WriteFile(outOfRange, bytes.Replace(raw, []byte(`"value": 6`), []byte(`"value": 24`), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	assertValidateJSONFailure(t, outOfRange, 1, "scheme-a", "orbit.nodal_local_time_h.value")

	missing := filepath.Join(t.TempDir(), "missing.json")
	assertValidateJSONFailure(t, missing, 2, "", "文件不存在")
}

func assertValidateJSONFailure(t *testing.T, path string, wantCode int, wantID, wantErrorPart string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "validate-fail.json")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"validate", "--scheme", path, "--format", "json", "--out", out}, &stdout, &stderr)
	if code != wantCode {
		t.Fatalf("%s json 失败应退出 %d，code=%d stdout=%q stderr=%q", path, wantCode, code, stdout.String(), stderr.String())
	}
	if stdout.Len() == 0 {
		t.Fatal("json 失败仍应先写出完整报告")
	}
	if stderr.Len() != 0 {
		t.Fatalf("json 失败不应写 stderr: %s", stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("json 失败时 --out 文件与 stdout 不一致")
	}
	assertValidateJSONReport(t, stdout.String(), false, path, wantID, wantErrorPart)
}

func assertValidateJSONReport(t *testing.T, raw string, wantValid bool, wantPath, wantID, wantErrorPart string) {
	t.Helper()
	if !strings.HasSuffix(raw, "\n") {
		t.Fatal("JSON 报告应带尾换行")
	}
	var report struct {
		Valid            bool   `json:"valid"`
		SchemePath       string `json:"scheme_path"`
		SchemeID         string `json:"scheme_id"`
		SourceSHA256     string `json:"source_sha256"`
		Error            string `json:"error"`
		OutputMarking    string `json:"output_marking"`
		ScientificStatus string `json:"scientific_status"`
		SatReq007        string `json:"sat_req_007"`
		StageF           string `json:"stage_f"`
	}
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		t.Fatalf("JSON 无法解析: %v\n%s", err, raw)
	}
	if report.Valid != wantValid {
		t.Fatalf("valid = %v, want %v\n%s", report.Valid, wantValid, raw)
	}
	if report.SchemePath != wantPath {
		t.Fatalf("scheme_path = %q, want %q", report.SchemePath, wantPath)
	}
	if report.SchemeID != wantID {
		t.Fatalf("scheme_id = %q, want %q\n%s", report.SchemeID, wantID, raw)
	}
	if report.OutputMarking != "simulated" || report.ScientificStatus != "unverified" || report.SatReq007 != "not_satisfied" || report.StageF != "not_met" {
		t.Fatalf("诚实边界字段不完整: %#v", report)
	}
	if wantValid {
		if report.Error != "" {
			t.Fatalf("成功时不应有 error: %q", report.Error)
		}
		if !strings.HasPrefix(report.SourceSHA256, "sha256:") {
			t.Fatalf("成功时应有 source_sha256: %q", report.SourceSHA256)
		}
		return
	}
	if report.Error == "" {
		t.Fatal("失败时应有可读 error")
	}
	if wantErrorPart != "" && !strings.Contains(report.Error, wantErrorPart) {
		t.Fatalf("error = %q, want substring %q", report.Error, wantErrorPart)
	}
}

func validateSchemeASuccessText() string {
	return `# 方案校验

- 命令: ` + "`indigit-sat validate`" + `
- 总体: 通过
- source_sha256: ` + "`sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47`" + `
- 方案 ID: ` + "`scheme-a`" + `
- 名称: 方案 A
- 轨道高度: 500000 m
- 升交点地方时 LTAN: 6 h
- node_kind: ` + "`ltan`" + `
- 日照负载: 30 W
- 地影负载: 30 W
- 母线负载: 30 W
- 帆板数量: 2
- 帆板平面面积合计: 0.24 m²
- 蓄电池容量: 54000 J
- 蓄电池可用比例: 0.8
- 蓄电池充放电效率: 1
- frozen_identity: ` + "`sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92`" + `

## 诊断

- 无

## 诚实与边界

- output_marking: simulated
- scientific_status: unverified
- SAT-REQ-007: not_satisfied
- Stage F: not_met
- 校验通过只代表输入格式与工程约束成立，不是科学验收。计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些核对不是测量，也不是独立验证参考。本命令不执行完整仿真。

校验通过只代表输入格式与工程约束成立，不是科学验收。
本报告不含时间戳、主机名或绝对磁盘路径。
`
}

func validateMalformedJSONText() string {
	return `# 方案校验

- 命令: ` + "`indigit-sat validate`" + `
- 总体: 未通过
- source_sha256: ` + "`sha256:021fb596db81e6d02bf3d2586ee3981fe519f275c0ac9ca76bbcf2ebb4097d96`" + `
- frozen_identity: missing

## 诊断

- ` + "`json`" + `: unexpected EOF

## 诚实与边界

- output_marking: simulated
- scientific_status: unverified
- SAT-REQ-007: not_satisfied
- Stage F: not_met
- 校验通过只代表输入格式与工程约束成立，不是科学验收。计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些核对不是测量，也不是独立验证参考。本命令不执行完整仿真。

校验通过只代表输入格式与工程约束成立，不是科学验收。
本报告不含时间戳、主机名或绝对磁盘路径。
`
}

func validateOutOfRangeLTANText() string {
	return `# 方案校验

- 命令: ` + "`indigit-sat validate`" + `
- 总体: 未通过
- source_sha256: ` + "`sha256:6abb237841181742175d98c38500c2a7f4c16887fdfc656ad05e4e1eab6d48eb`" + `
- frozen_identity: missing

## 诊断

- ` + "`orbit.nodal_local_time_h.value`" + `: 必须在 [0, 24) 小时

## 诚实与边界

- output_marking: simulated
- scientific_status: unverified
- SAT-REQ-007: not_satisfied
- Stage F: not_met
- 校验通过只代表输入格式与工程约束成立，不是科学验收。计算量标记为 simulated。科学状态为 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些核对不是测量，也不是独立验证参考。本命令不执行完整仿真。

校验通过只代表输入格式与工程约束成立，不是科学验收。
本报告不含时间戳、主机名或绝对磁盘路径。
`
}

func TestInitSchemeCLIClosedLoopAndGuards(t *testing.T) {
	dir := t.TempDir()
	presets := []struct {
		from     string
		id       string
		identity string
	}{
		{"scheme-a", "clone-a", ""},
		{"scheme-b", "clone-b", ""},
		{"scheme-6u-dd", "clone-6u-dd", ""},
		{"scheme-6u-am", "clone-6u-am", ""},
		{"a", "alias-a", ""},
	}
	for _, item := range presets {
		out := filepath.Join(dir, item.id+".json")
		var stdout, stderr bytes.Buffer
		code := Execute([]string{
			"init-scheme",
			"--out", out,
			"--from", item.from,
			"--id", item.id,
			"--name", item.id + " 方案",
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s init exit %d\nstdout=%s\nstderr=%s", item.from, code, stdout.String(), stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("%s stderr = %s", item.from, stderr.String())
		}
		text := stdout.String()
		for _, want := range []string{
			"方案文件已写出",
			item.id,
			"source_sha256: sha256:",
			"frozen_identity: sha256:",
			"simulated",
			"unverified",
			"SAT-REQ-007: not_satisfied",
			"Stage F: not_met",
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("%s stdout 缺少 %q\n%s", item.from, want, text)
			}
		}
		if strings.Contains(text, dir) || strings.Contains(text, out) {
			t.Fatalf("%s 摘要含有磁盘路径\n%s", item.from, text)
		}

		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{"validate", "--scheme", out}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s validate exit %d\nstdout=%s\nstderr=%s", item.id, code, stdout.String(), stderr.String())
		}

		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{"run", "--scheme", out}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s run exit %d\nstdout=%s\nstderr=%s", item.id, code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "simulated") {
			t.Fatalf("%s run 缺少 simulated\n%s", item.id, stdout.String())
		}
	}

	baselineA := filepath.Join(dir, "baseline-a.json")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"init-scheme", "--out", baselineA, "--from", "scheme-a"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("baseline a exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") {
		t.Fatalf("方案 A 冻结身份不一致\n%s", stdout.String())
	}

	baselineB := filepath.Join(dir, "baseline-b.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-scheme", "--out", baselineB, "--from", "scheme-b"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("baseline b exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f") {
		t.Fatalf("方案 B 冻结身份不一致\n%s", stdout.String())
	}

	repeatA := filepath.Join(dir, "repeat-a.json")
	stdout.Reset()
	stderr.Reset()
	if code := Execute([]string{"init-scheme", "--out", repeatA, "--from", "scheme-a"}, &stdout, &stderr); code != 0 {
		t.Fatalf("repeat a exit %d\n%s", code, stderr.String())
	}
	firstBytes, err := os.ReadFile(baselineA)
	if err != nil {
		t.Fatal(err)
	}
	secondBytes, err := os.ReadFile(repeatA)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstBytes, secondBytes) {
		t.Fatal("重复生成不是逐字节一致")
	}

	keep := []byte("original-bytes\n")
	existing := filepath.Join(dir, "existing.json")
	if err := os.WriteFile(existing, keep, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-scheme", "--out", existing, "--from", "scheme-a"}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("已存在文件应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "拒绝覆盖") {
		t.Fatalf("拒绝覆盖 stderr = %s", stderr.String())
	}
	got, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, keep) {
		t.Fatal("拒绝覆盖后原文件字节被改动")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-scheme", "--out", existing, "--from", "scheme-b", "--force"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--force exit %d\n%s", code, stderr.String())
	}
	forced, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(forced, keep) {
		t.Fatal("--force 未覆盖原文件")
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"init-scheme", "--out", filepath.Join(dir, "bad-id.json"), "--id", " bad"}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("非法 --id 应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "id") {
		t.Fatalf("非法 --id stderr = %s", stderr.String())
	}

	cloneA := filepath.Join(dir, "clone-a.json")
	cloneB := filepath.Join(dir, "clone-b.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"compare-report", "--a", cloneA, "--b", cloneB}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("compare-report exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "SAT-REQ-007: not_satisfied") {
		t.Fatalf("compare-report 缺少诚实边界\n%s", stdout.String())
	}
}

func TestDiffSchemeCLIIdenticalAndPresetPairs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("同方案 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{"identical: true", "变更条目数: 0", "scheme-a", "simulated", "unverified", "not_satisfied", "not_met", "未运行仿真求解"} {
		if !strings.Contains(text, want) {
			t.Fatalf("同方案 stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("A vs B exit %d\n%s", code, stderr.String())
	}
	text = stdout.String()
	for _, want := range []string{"scheme-a", "scheme-b", "orbit.altitude_m.value", "identical: false", "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92", "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"} {
		if !strings.Contains(text, want) {
			t.Fatalf("A vs B stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-6u-dd.json",
		"--head", "../../configs/schemes/scheme-6u-am.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("6U exit %d\n%s", code, stderr.String())
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report["identical"] != false {
		t.Fatalf("6U JSON identical = %#v", report["identical"])
	}
	if !strings.Contains(stdout.String(), "orbit.nodal_local_time_h.value") {
		t.Fatalf("6U JSON 未点名 LTAN: %s", stdout.String())
	}
}

func TestDiffSchemeCLIRejectsBadFlagsAndInvalidSchemes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"diff-scheme"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"diff-scheme", "--base", "../../configs/schemes/scheme-a.json"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺 --head 应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--format", "csv",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "markdown 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"extra",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", missing,
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("缺失文件应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	invalid := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", invalid,
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("非法 JSON 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	raw, err := os.ReadFile("../../configs/schemes/scheme-a.json")
	if err != nil {
		t.Fatal(err)
	}
	unknown := filepath.Join(dir, "unknown.json")
	mutated := bytes.Replace(raw, []byte(`"id": "scheme-a"`), []byte(`"id": "scheme-a", "unknown_field": 1`), 1)
	if bytes.Equal(raw, mutated) {
		t.Fatal("未能写入未知字段")
	}
	if err := os.WriteFile(unknown, mutated, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", unknown,
		"--head", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("未知字段应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestDiffSchemeCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "diff.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("--out 文件与 stdout 不一致")
	}

	failOut := filepath.Join(dir, "fail.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base", filepath.Join(dir, "missing.json"),
		"--head", "../../configs/schemes/scheme-a.json",
		"--out", failOut,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("失败时应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
	if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
		t.Fatalf("失败时残留临时文件: %v", leftover)
	}
}

func TestDiffSchemeCLIPresetPairsAndFileMix(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-6u-dd",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对预设 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"preset:scheme-a",
		"preset:scheme-6u-dd",
		"scheme-a",
		"scheme-6u-dd",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
		"未运行仿真求解",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("预设对预设 stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head", "../../configs/schemes/scheme-a.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设对本地文件 exit %d\n%s", code, stderr.String())
	}
	var mixed map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &mixed); err != nil {
		t.Fatal(err)
	}
	base, _ := mixed["base"].(map[string]any)
	head, _ := mixed["head"].(map[string]any)
	if base["path"] != "preset:scheme-a" {
		t.Fatalf("基线来源 = %#v", base["path"])
	}
	if head["path"] != "../../configs/schemes/scheme-a.json" {
		t.Fatalf("对照路径 = %#v", head["path"])
	}
	if mixed["identical"] != true {
		t.Fatalf("同一方案预设与文件应 identical，得到 %#v", mixed["identical"])
	}
}

func TestDiffSchemeCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.md")
	cases := [][]string{
		{"diff-scheme", "--base", "../../configs/schemes/scheme-a.json", "--base-preset", "scheme-a", "--head", "../../configs/schemes/scheme-b.json", "--out", out},
		{"diff-scheme", "--base", "../../configs/schemes/scheme-a.json", "--head", "../../configs/schemes/scheme-b.json", "--head-preset", "scheme-b", "--out", out},
		{"diff-scheme", "--base-preset", "scheme-a", "--out", out},
		{"diff-scheme", "--head-preset", "scheme-b", "--out", out},
		{"diff-scheme", "--base-preset", "scheme-unknown", "--head-preset", "scheme-a", "--out", out},
		{"diff-scheme", "--base-preset", "a", "--head-preset", "scheme-b", "--out", out},
		{"diff-scheme", "--base-preset", "", "--head-preset", "scheme-b", "--out", out},
	}
	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		code := Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%v 应退出 2，code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%v 失败时不应写出 --out", args)
		}
	}
}

func TestDiffSchemeCLIPathModeByteCompatible(t *testing.T) {
	var mdOut, mdErr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
	}, &mdOut, &mdErr)
	if code != 0 {
		t.Fatalf("路径模式 markdown exit %d\n%s", code, mdErr.String())
	}
	if !strings.Contains(mdOut.String(), "- 基线路径: `../../configs/schemes/scheme-a.json`") {
		t.Fatalf("路径模式应保留原路径标签:\n%s", mdOut.String())
	}
	if strings.Contains(mdOut.String(), "preset:") {
		t.Fatal("路径模式不应写入 preset: 标签")
	}

	var jsOut, jsErr bytes.Buffer
	code = Execute([]string{
		"diff-scheme",
		"--base", "../../configs/schemes/scheme-a.json",
		"--head", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &jsOut, &jsErr)
	if code != 0 {
		t.Fatalf("路径模式 json exit %d\n%s", code, jsErr.String())
	}
	if !strings.Contains(jsOut.String(), `"path": "../../configs/schemes/scheme-a.json"`) {
		t.Fatalf("路径模式 JSON 应保留原路径:\n%s", jsOut.String())
	}

	var helpOut, helpErr bytes.Buffer
	code = Execute([]string{"diff-scheme", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("--help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--base-preset") || !strings.Contains(helpOut.String(), "--head-preset") {
		t.Fatalf("--help 未同步预设标志:\n%s", helpOut.String())
	}
}

func TestDiffSchemeCLIPresetOutWrites(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "preset-diff.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"diff-scheme",
		"--base-preset", "scheme-a",
		"--head-preset", "scheme-b",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("预设 --out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("预设 --out 文件与 stdout 不一致")
	}
}

func TestShowSchemeCLIFileAndPresetModes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("方案 A 文件模式 exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"方案摘要与冻结身份卡",
		"scheme-a",
		"方案 A",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"仅展示静态方案输入参数",
		"未运行仿真求解",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("方案 A stdout 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("方案 B JSON exit %d\n%s", code, stderr.String())
	}
	var fileReport map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &fileReport); err != nil {
		t.Fatal(err)
	}
	if fileReport["scheme_id"] != "scheme-b" {
		t.Fatalf("方案 B scheme_id = %#v", fileReport["scheme_id"])
	}
	if fileReport["frozen_identity"] != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("方案 B 冻结身份 = %#v", fileReport["frozen_identity"])
	}

	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, preset := range presets {
		stdout.Reset()
		stderr.Reset()
		code = Execute([]string{"show-scheme", "--preset", preset, "--format", "json"}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("preset %s exit %d\n%s", preset, code, stderr.String())
		}
		var presetReport map[string]any
		if err := json.Unmarshal(stdout.Bytes(), &presetReport); err != nil {
			t.Fatal(err)
		}
		if presetReport["scheme_id"] != preset || presetReport["source"] != preset || presetReport["source_kind"] != "preset" {
			t.Fatalf("preset %s JSON = %#v", preset, presetReport)
		}

		fileOut, fileErr := bytes.Buffer{}, bytes.Buffer{}
		code = Execute([]string{
			"show-scheme",
			"--scheme", "../../configs/schemes/" + preset + ".json",
			"--format", "json",
		}, &fileOut, &fileErr)
		if code != 0 {
			t.Fatalf("磁盘 %s exit %d\n%s", preset, code, fileErr.String())
		}
		var diskReport map[string]any
		if err := json.Unmarshal(fileOut.Bytes(), &diskReport); err != nil {
			t.Fatal(err)
		}
		if presetReport["source_sha256"] != diskReport["source_sha256"] {
			t.Fatalf("preset %s 源哈希 %v 与磁盘 %v 不一致", preset, presetReport["source_sha256"], diskReport["source_sha256"])
		}
		if presetReport["frozen_identity"] != diskReport["frozen_identity"] {
			t.Fatalf("preset %s 冻结身份 %v 与磁盘 %v 不一致", preset, presetReport["frozen_identity"], diskReport["frozen_identity"])
		}
	}
}

func TestShowSchemeCLIRejectsBadFlagsAndInvalidSchemes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"show-scheme"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("缺参数时应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--preset", "scheme-a",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("同时传入 --scheme 与 --preset 应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-scheme", "--preset", "scheme-unknown"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("未知 preset 应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--format", "csv",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "markdown 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"extra",
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-scheme", "--scheme", missing}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("缺失文件应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}

	invalid := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(invalid, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"show-scheme", "--scheme", invalid}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("非法 JSON 应退出 1，code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestShowSchemeCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "show.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"show-scheme",
		"--preset", "scheme-a",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("--out 文件与 stdout 不一致")
	}

	failOut := filepath.Join(dir, "fail.md")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"show-scheme",
		"--scheme", filepath.Join(dir, "missing.json"),
		"--out", failOut,
	}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 {
		t.Fatalf("失败时应退出 1，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
	if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
		t.Fatalf("失败时残留临时文件: %v", leftover)
	}
}

func TestListPresetsCLIFormatsAndIdentities(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"list-presets"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("默认 text exit %d\n%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %s", stderr.String())
	}
	text := stdout.String()
	for _, want := range []string{
		"内置预设方案索引",
		"scheme-a",
		"scheme-b",
		"scheme-6u-dd",
		"scheme-6u-am",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"总质量: missing",
		"仅展示内置静态预设方案元数据与冻结身份",
		"未运行仿真求解",
		"simulated",
		"unverified",
		"not_satisfied",
		"not_met",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("默认 text 缺少 %q\n%s", want, text)
		}
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-presets", "--format", "markdown"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("markdown exit %d\n%s", code, stderr.String())
	}
	md := stdout.String()
	if !strings.Contains(md, "# 内置预设方案索引") || !strings.Contains(md, "| preset_id |") {
		t.Fatalf("markdown 索引表不完整\n%s", md)
	}
	if !strings.Contains(md, "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") {
		t.Fatalf("markdown 缺少方案 A 冻结身份\n%s", md)
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-presets", "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("json exit %d\n%s", code, stderr.String())
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	presets, ok := report["presets"].([]any)
	if !ok || len(presets) != 4 {
		t.Fatalf("json presets = %#v", report["presets"])
	}
	first, _ := presets[0].(map[string]any)
	second, _ := presets[1].(map[string]any)
	if first["preset_id"] != "scheme-a" || first["frozen_identity"] != "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("json 第一条 = %#v", first)
	}
	if second["preset_id"] != "scheme-b" || second["frozen_identity"] != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("json 第二条 = %#v", second)
	}
}

func TestListPresetsCLIRejectsBadFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"list-presets", "--format", "csv"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("非法 format 应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if !strings.Contains(stderr.String(), "text、markdown 或 json") {
		t.Fatalf("非法 format 应给出中文错误: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"list-presets", "extra"}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("多余参数应退出 2，code=%d stdout=%q", code, stdout.String())
	}
}

func TestListPresetsCLIOutAndFailureDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "presets.md")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"list-presets",
		"--format", "markdown",
		"--out", out,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--out exit %d\n%s", code, stderr.String())
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != stdout.String() {
		t.Fatal("--out 文件与 stdout 不一致")
	}

	failOut := filepath.Join(dir, "fail.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{
		"list-presets",
		"--format", "xml",
		"--out", failOut,
	}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 {
		t.Fatalf("失败时应退出 2，code=%d stdout=%q", code, stdout.String())
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatal("失败时不应写出 --out")
	}
	if leftover := leftoverTemps(t, dir); len(leftover) != 0 {
		t.Fatalf("失败时残留临时文件: %v", leftover)
	}
}

func TestRunCLIPresetMatchesSchemeFileAndWorksFromTempDir(t *testing.T) {
	presets := []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"}
	for _, id := range presets {
		path := "../../configs/schemes/" + id + ".json"
		var fileOut, fileErr bytes.Buffer
		if code := Execute([]string{"run", "--scheme", path}, &fileOut, &fileErr); code != 0 {
			t.Fatalf("%s --scheme exit %d\n%s", id, code, fileErr.String())
		}
		var presetOut, presetErr bytes.Buffer
		if code := Execute([]string{"run", "--preset", id}, &presetOut, &presetErr); code != 0 {
			t.Fatalf("%s --preset exit %d\n%s", id, code, presetErr.String())
		}
		if fileOut.String() != presetOut.String() {
			t.Fatalf("%s --preset 文本应与 --scheme 磁盘文件逐字节一致", id)
		}
		for _, want := range []string{"simulated", "unverified"} {
			if !strings.Contains(presetOut.String(), want) {
				t.Fatalf("%s --preset 缺少 %q", id, want)
			}
		}
	}

	var baselineOut, baselineErr bytes.Buffer
	if code := Execute([]string{"run", "--scheme", "../../configs/schemes/scheme-a.json"}, &baselineOut, &baselineErr); code != 0 {
		t.Fatalf("方案 A 基线 exit %d\n%s", code, baselineErr.String())
	}

	t.Chdir("/tmp")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"run", "--preset", "scheme-a"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --preset exit %d\n%s", code, stderr.String())
	}
	if stdout.String() != baselineOut.String() {
		t.Fatal("跨目录 --preset 文本应与方案 A 基线逐字节一致")
	}

	out := filepath.Join(t.TempDir(), "run-preset.txt")
	stdout.Reset()
	stderr.Reset()
	code = Execute([]string{"run", "--preset", "scheme-a", "--out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("跨目录 --out exit %d\n%s", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != stdout.String() {
		t.Fatal("--preset --out 文件与 stdout 不一致")
	}
}

func TestRunCLIRejectsPresetFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "should-not-exist.txt")
	cases := [][]string{
		{"run", "--scheme", "../../configs/schemes/scheme-a.json", "--preset", "scheme-a", "--out", out},
		{"run", "--out", out},
		{"run", "--preset", "scheme-unknown", "--out", out},
		{"run", "--preset", "a", "--out", out},
		{"run", "--preset", "", "--out", out},
		{"run", "--preset", "scheme-a", "extra", "--out", out},
		{"run", "--scheme", "../../configs/schemes/scheme-a.json", "--unknown", "--out", out},
	}
	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		code := Execute(args, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 {
			t.Fatalf("%v 应退出 2，code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("%v 失败时不应写出 --out", args)
		}
	}

	var helpOut, helpErr bytes.Buffer
	code := Execute([]string{"run", "--help"}, &helpOut, &helpErr)
	if code != 0 {
		t.Fatalf("run --help exit %d\n%s", code, helpErr.String())
	}
	if !strings.Contains(helpOut.String(), "--preset") {
		t.Fatalf("run --help 未同步预设标志:\n%s", helpOut.String())
	}
}
