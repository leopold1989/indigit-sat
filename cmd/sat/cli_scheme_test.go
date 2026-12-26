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
