package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	tradePackVerifyHeadline = "indigit-sat verify-pack"

	TradePackVerifyKindExtra     = "extra"
	TradePackVerifyKindHonesty   = "honesty"
	TradePackVerifyKindPath      = "path"
	TradePackVerifyKindMissing   = "missing"
	TradePackVerifyKindBytes     = "bytes"
	TradePackVerifyKindHash      = "hash"
	TradePackVerifyKindDuplicate = "duplicate"
	TradePackVerifyKindJSON      = "json"
)

// TradePackVerifyCheck 是一项只读核验。ok 只表示这一项工程核对是否成立。
type TradePackVerifyCheck struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Path   string `json:"path"`
	Field  string `json:"field"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// TradePackVerifyReport 是一份离线权衡资料包的只读核验报告。
// 不含时间戳、主机名或绝对磁盘路径。
type TradePackVerifyReport struct {
	Command    string                 `json:"command"`
	OK         bool                   `json:"ok"`
	Passed     int                    `json:"passed"`
	Failed     int                    `json:"failed"`
	Total      int                    `json:"total"`
	PackName   string                 `json:"pack_name"`
	SpecSHA256 string                 `json:"spec_sha256"`
	Checks     []TradePackVerifyCheck `json:"checks"`
	Honesty    ReportHonesty          `json:"honesty"`
}

type tradePackJSONHonesty struct {
	OutputMarking    string         `json:"output_marking"`
	ScientificStatus string         `json:"scientific_status"`
	Honesty          *ReportHonesty `json:"honesty"`
}

// VerifyTradePack 只读核验资料包目录的清单、字节、哈希、多余文件与诚实边界。
// 目录或 manifest.json 无法读取、或清单无法严格解码时返回错误。
// 核验发现问题仍返回完整报告，不写入、修改或删除 dir 下的任何文件。
func VerifyTradePack(dir string) (*TradePackVerifyReport, error) {
	if err := requireExistingTradePackDir(dir, "dir"); err != nil {
		return nil, err
	}
	raw, err := readTradePackManifestBytes(dir, "manifest.json")
	if err != nil {
		return nil, err
	}
	manifest, err := parseTradePackManifestInput(raw, "manifest.json")
	if err != nil {
		return nil, err
	}

	checks := make([]TradePackVerifyCheck, 0, len(manifest.Artifacts)*4+8)
	checks = append(checks, verifyTradePackManifestHonesty(manifest)...)

	declared := map[string]bool{tradePackManifestName: true}
	seen := map[string]bool{}
	for i, artifact := range manifest.Artifacts {
		path := artifact.Name
		idPrefix := fmt.Sprintf("artifact[%d]", i)
		if err := validateTradePackRelPath(path); err != nil {
			checks = append(checks, tradePackVerifyCheck(
				idPrefix+".path",
				TradePackVerifyKindPath,
				path,
				"name",
				false,
				err.Error(),
			))
			continue
		}
		canon := canonicalTradePackRel(path)
		if seen[canon] {
			checks = append(checks, tradePackVerifyCheck(
				idPrefix+".duplicate",
				TradePackVerifyKindDuplicate,
				canon,
				"name",
				false,
				"清单内文件名重复: "+canon,
			))
			continue
		}
		seen[canon] = true
		declared[canon] = true
		if artifact.Bytes < 0 {
			checks = append(checks, tradePackVerifyCheck(
				idPrefix+".bytes",
				TradePackVerifyKindBytes,
				canon,
				"bytes",
				false,
				"字节数不能为负",
			))
		}
		if strings.TrimSpace(artifact.SHA256) == "" {
			checks = append(checks, tradePackVerifyCheck(
				idPrefix+".sha256",
				TradePackVerifyKindHash,
				canon,
				"sha256",
				false,
				"不能为空",
			))
		}
		checks = append(checks, verifyTradePackArtifact(dir, canon, artifact)...)
	}

	if _, listed := declared[tradePackReadmeName]; !listed {
		declared[tradePackReadmeName] = true
	}

	extraChecks, scanErr := scanTradePackExtraFiles(dir, declared)
	if scanErr != nil {
		return nil, scanErr
	}
	checks = append(checks, extraChecks...)

	sortTradePackVerifyChecks(checks)
	passed, failed := 0, 0
	for _, check := range checks {
		if check.OK {
			passed++
		} else {
			failed++
		}
	}
	return &TradePackVerifyReport{
		Command:    tradePackVerifyHeadline,
		OK:         failed == 0,
		Passed:     passed,
		Failed:     failed,
		Total:      len(checks),
		PackName:   manifest.Title,
		SpecSHA256: manifest.SpecSHA256,
		Checks:     checks,
		Honesty:    defaultReportHonesty("本报告只核验离线仿真资料包的完整性、防篡改哈希与诚实边界。" + reportHonestyLead + "这些核对不是测量，也不是独立验证参考。这不是科学验收。"),
	}, nil
}

// FormatTradePackVerifyText 写出确定性中文文本。末尾保留换行。
func FormatTradePackVerifyText(report *TradePackVerifyReport) string {
	if report == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 权衡资料包核验\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", report.Command)
	fmt.Fprintf(&b, "- 资料包: `%s`\n", report.PackName)
	fmt.Fprintf(&b, "- spec_sha256: `%s`\n", report.SpecSHA256)
	fmt.Fprintf(&b, "- 总体: %s\n", reportOverallWord(report.OK))
	fmt.Fprintf(&b, "- 通过: %d\n", report.Passed)
	fmt.Fprintf(&b, "- 失败: %d\n", report.Failed)
	fmt.Fprintf(&b, "- 合计: %d\n\n", report.Total)

	fmt.Fprintf(&b, "## 检查项\n\n")
	fmt.Fprintf(&b, "| 编号 | 类别 | 路径 | 字段 | 结果 | 详情 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|---|---|\n")
	for _, check := range report.Checks {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` | %s | %s |\n",
			check.ID,
			check.Kind,
			emptyAsMissing(check.Path),
			emptyAsMissing(check.Field),
			tradePackVerifyCheckWord(check.OK),
			check.Detail,
		)
	}
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, report.Honesty)
	fmt.Fprintf(&b, "\n本报告只记录相对路径与核验结论，不含时间戳、主机名或绝对磁盘路径。\n")
	return b.String()
}

// FormatTradePackVerifyJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatTradePackVerifyJSON(report *TradePackVerifyReport) ([]byte, error) {
	if report == nil {
		return nil, fmt.Errorf("核验报告为空")
	}
	return encodeReportJSONBytes(report)
}

// RequireTradePackVerifyOutOutside 拒绝把核验报告写进被核验资料包目录。
// outPath 为空，或 dir 尚不能解析时，不在这里报错，交给后续核验。
func RequireTradePackVerifyOutOutside(dir, outPath string) error {
	outPath = strings.TrimSpace(outPath)
	if outPath == "" {
		return nil
	}
	if err := requireExistingTradePackDir(dir, "dir"); err != nil {
		return nil
	}
	realDir, err := resolveTradePackExisting(dir)
	if err != nil {
		return nil
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return &core.InputError{Path: "dir", Reason: "无法解析资料包目录"}
	}
	absOut, err := filepath.Abs(outPath)
	if err != nil {
		return &core.InputError{Path: "out", Reason: "无法解析 --out"}
	}
	if tradePackPathInside(absDir, absOut) || tradePackPathInside(realDir, absOut) {
		return &core.InputError{Path: "out", Reason: "--out 不能指向被核验资料包目录内部"}
	}
	realOut, err := resolveTradePackVerifyOutPath(absOut)
	if err != nil {
		return &core.InputError{Path: "out", Reason: "无法解析 --out"}
	}
	if tradePackPathInside(realDir, realOut) || tradePackPathInside(absDir, realOut) {
		return &core.InputError{Path: "out", Reason: "--out 不能指向被核验资料包目录内部"}
	}
	return nil
}

func resolveTradePackVerifyOutPath(absOut string) (string, error) {
	resolved, err := filepath.EvalSymlinks(absOut)
	if err == nil {
		return resolved, nil
	}
	parent := filepath.Dir(absOut)
	realParent, parentErr := filepath.EvalSymlinks(parent)
	if parentErr != nil {
		return absOut, nil
	}
	return filepath.Join(realParent, filepath.Base(absOut)), nil
}

func tradePackPathInside(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return true
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}

func verifyTradePackManifestHonesty(manifest TradePackManifest) []TradePackVerifyCheck {
	return verifyHonestyFields(tradePackManifestName, "honesty", manifest.Honesty, true)
}

func verifyTradePackArtifact(dir, rel string, artifact TradePackArtifact) []TradePackVerifyCheck {
	checks := make([]TradePackVerifyCheck, 0, 6)
	body, err := readTradePackVerifyFile(dir, rel)
	if err != nil {
		kind := TradePackVerifyKindMissing
		detail := err.Error()
		if strings.Contains(detail, "路径") || strings.Contains(detail, "逃逸") || strings.Contains(detail, "符号链接") {
			kind = TradePackVerifyKindPath
		}
		checks = append(checks, tradePackVerifyCheck(
			"file."+rel,
			kind,
			rel,
			"",
			false,
			detail,
		))
		return checks
	}

	gotBytes := len(body)
	gotSHA := prefixedSHA256(core.HashBytes(body))
	bytesOK := artifact.Bytes >= 0 && gotBytes == artifact.Bytes
	hashOK := strings.TrimSpace(artifact.SHA256) != "" && gotSHA == artifact.SHA256
	if bytesOK {
		checks = append(checks, tradePackVerifyCheck(
			"bytes."+rel,
			TradePackVerifyKindBytes,
			rel,
			"bytes",
			true,
			fmt.Sprintf("字节数一致: %d", gotBytes),
		))
	} else {
		checks = append(checks, tradePackVerifyCheck(
			"bytes."+rel,
			TradePackVerifyKindBytes,
			rel,
			"bytes",
			false,
			fmt.Sprintf("文件 %s 字节数与清单不符: 磁盘 %d，清单 %d", rel, gotBytes, artifact.Bytes),
		))
	}
	if hashOK {
		checks = append(checks, tradePackVerifyCheck(
			"hash."+rel,
			TradePackVerifyKindHash,
			rel,
			"sha256",
			true,
			"SHA-256 与清单一致",
		))
	} else {
		checks = append(checks, tradePackVerifyCheck(
			"hash."+rel,
			TradePackVerifyKindHash,
			rel,
			"sha256",
			false,
			fmt.Sprintf("文件 %s SHA-256 与清单不符: 磁盘 %s，清单 %s", rel, gotSHA, emptyAsMissing(artifact.SHA256)),
		))
	}
	if strings.HasSuffix(strings.ToLower(rel), ".json") {
		checks = append(checks, verifyTradePackJSONHonesty(rel, body)...)
	}
	return checks
}

func verifyTradePackJSONHonesty(rel string, body []byte) []TradePackVerifyCheck {
	var payload tradePackJSONHonesty
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(&payload); err != nil {
		return []TradePackVerifyCheck{tradePackVerifyCheck(
			"json."+rel,
			TradePackVerifyKindJSON,
			rel,
			"",
			false,
			"JSON 无法解析: "+err.Error(),
		)}
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return []TradePackVerifyCheck{tradePackVerifyCheck(
			"json."+rel,
			TradePackVerifyKindJSON,
			rel,
			"",
			false,
			"JSON 含有多余内容",
		)}
	}

	checks := make([]TradePackVerifyCheck, 0, 8)
	outputMarking := payload.OutputMarking
	scientificStatus := payload.ScientificStatus
	if strings.TrimSpace(outputMarking) == "" && payload.Honesty != nil {
		outputMarking = payload.Honesty.OutputMarking
	}
	if strings.TrimSpace(scientificStatus) == "" && payload.Honesty != nil {
		scientificStatus = payload.Honesty.ScientificStatus
	}
	checks = append(checks, expectHonestyValue(rel, "output_marking", outputMarking, core.OutputMarkingSimulated))
	checks = append(checks, expectHonestyValue(rel, "scientific_status", scientificStatus, core.ScientificStatusUnverified))
	if payload.Honesty == nil {
		checks = append(checks, tradePackVerifyCheck(
			"honesty."+rel+".honesty",
			TradePackVerifyKindHonesty,
			rel,
			"honesty",
			false,
			"缺少 honesty",
		))
		return checks
	}
	checks = append(checks, verifyHonestyFields(rel, "honesty", *payload.Honesty, false)...)
	return checks
}

func verifyHonestyFields(path, prefix string, honesty ReportHonesty, requireNote bool) []TradePackVerifyCheck {
	checks := []TradePackVerifyCheck{
		expectHonestyValue(path, prefix+".output_marking", honesty.OutputMarking, core.OutputMarkingSimulated),
		expectHonestyValue(path, prefix+".scientific_status", honesty.ScientificStatus, core.ScientificStatusUnverified),
		expectHonestyValue(path, prefix+".sat_req_007", honesty.SatReq007, SatReq007NotSatisfied),
		expectHonestyValue(path, prefix+".stage_f", honesty.StageF, StageFNotMet),
	}
	if requireNote && strings.TrimSpace(honesty.Note) == "" {
		checks = append(checks, tradePackVerifyCheck(
			"honesty."+path+"."+prefix+".note",
			TradePackVerifyKindHonesty,
			path,
			prefix+".note",
			false,
			"缺少 "+prefix+".note",
		))
	}
	return checks
}

func expectHonestyValue(path, field, got, want string) TradePackVerifyCheck {
	id := "honesty." + path + "." + field
	if strings.TrimSpace(got) == "" {
		return tradePackVerifyCheck(id, TradePackVerifyKindHonesty, path, field, false, "缺少 "+field)
	}
	if got != want {
		return tradePackVerifyCheck(id, TradePackVerifyKindHonesty, path, field, false, fmt.Sprintf("%s 被篡改: 得到 %s，期望 %s", field, got, want))
	}
	return tradePackVerifyCheck(id, TradePackVerifyKindHonesty, path, field, true, field+" 保持 "+want)
}

func scanTradePackExtraFiles(dir string, declared map[string]bool) ([]TradePackVerifyCheck, error) {
	found := make([]string, 0)
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == dir {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		canon := canonicalTradePackRel(rel)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if escapeErr := ensureTradePackResolvedInside(dir, path); escapeErr != nil {
				found = append(found, canon+"\x00symlink")
				return nil
			}
		}
		if entry.IsDir() {
			return nil
		}
		found = append(found, canon)
		return nil
	})
	if err != nil {
		return nil, &core.InputError{Path: "dir", Reason: "无法扫描资料包目录"}
	}
	sort.Strings(found)

	checks := make([]TradePackVerifyCheck, 0)
	seen := map[string]bool{}
	for _, item := range found {
		if strings.HasSuffix(item, "\x00symlink") {
			rel := strings.TrimSuffix(item, "\x00symlink")
			if seen[rel] {
				continue
			}
			seen[rel] = true
			checks = append(checks, tradePackVerifyCheck(
				"path."+rel,
				TradePackVerifyKindPath,
				rel,
				"",
				false,
				"拒绝逃逸出资料包目录的符号链接: "+rel,
			))
			continue
		}
		if declared[item] {
			continue
		}
		if seen[item] {
			continue
		}
		seen[item] = true
		checks = append(checks, tradePackVerifyCheck(
			"extra."+item,
			TradePackVerifyKindExtra,
			item,
			"",
			false,
			"未在 manifest.json 登记的多余文件: "+item,
		))
	}
	return checks, nil
}

func readTradePackVerifyFile(dir, rel string) ([]byte, error) {
	if err := validateTradePackRelPath(rel); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := ensureTradePackPathInside(dir, path); err != nil {
		return nil, fmt.Errorf("拒绝路径穿越: %s", rel)
	}
	if err := ensureTradePackResolvedInside(dir, path); err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("缺少文件: %s", rel)
		}
		return nil, fmt.Errorf("无法读取文件: %s", rel)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("路径是目录而不是文件: %s", rel)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("缺少文件: %s", rel)
		}
		return nil, fmt.Errorf("无法读取文件: %s", rel)
	}
	return body, nil
}

func canonicalTradePackRel(rel string) string {
	cleaned := filepath.ToSlash(filepath.Clean(rel))
	if cleaned == "." {
		return ""
	}
	return cleaned
}

func ensureTradePackResolvedInside(dir, path string) error {
	realDir, err := resolveTradePackExisting(dir)
	if err != nil {
		return fmt.Errorf("无法解析资料包目录")
	}
	realPath, err := resolveTradePackExisting(path)
	if err != nil {
		if os.IsNotExist(err) {
			parent := filepath.Dir(path)
			realParent, parentErr := resolveTradePackExisting(parent)
			if parentErr != nil {
				return fmt.Errorf("拒绝路径穿越: %s", filepath.Base(path))
			}
			realPath = filepath.Join(realParent, filepath.Base(path))
		} else {
			return fmt.Errorf("无法解析路径")
		}
	}
	rel, err := filepath.Rel(realDir, realPath)
	if err != nil {
		return fmt.Errorf("路径越出资料包目录")
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("拒绝逃逸出资料包目录的符号链接或路径")
	}
	return nil
}

func resolveTradePackExisting(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	return resolved, nil
}

func tradePackVerifyCheck(id, kind, path, field string, ok bool, detail string) TradePackVerifyCheck {
	return TradePackVerifyCheck{
		ID:     id,
		Kind:   kind,
		Path:   path,
		Field:  field,
		OK:     ok,
		Detail: detail,
	}
}

func sortTradePackVerifyChecks(checks []TradePackVerifyCheck) {
	sort.SliceStable(checks, func(i, j int) bool {
		if checks[i].Path != checks[j].Path {
			return checks[i].Path < checks[j].Path
		}
		if checks[i].Kind != checks[j].Kind {
			return checks[i].Kind < checks[j].Kind
		}
		if checks[i].Field != checks[j].Field {
			return checks[i].Field < checks[j].Field
		}
		return checks[i].ID < checks[j].ID
	})
}

func tradePackVerifyCheckWord(ok bool) string {
	if ok {
		return "通过"
	}
	return "未通过"
}
