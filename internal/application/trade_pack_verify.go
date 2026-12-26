package application

import (
	"fmt"
	"path/filepath"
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
	_, manifest, err := loadTradePackManifest(dir, "dir", "manifest.json", "manifest.json")
	if err != nil {
		return nil, err
	}

	checks := make([]TradePackVerifyCheck, 0, len(manifest.Artifacts)*4+8)
	checks = append(checks, verifyTradePackManifestHonesty(manifest)...)

	declared := map[string]bool{tradePackManifestName: true}
	seen := map[string]bool{}
	for i, artifact := range manifest.Artifacts {
		idPrefix := fmt.Sprintf("artifact[%d]", i)
		decl := inspectTradePackArtifactDecl(artifact.Name, artifact.Bytes, artifact.SHA256, seen, true)
		if decl.pathErr != nil {
			checks = append(checks, tradePackVerifyCheck(idPrefix+".path", TradePackVerifyKindPath, artifact.Name, "name", false, decl.pathErr.Error()))
			continue
		}
		if decl.dup {
			checks = append(checks, tradePackVerifyCheck(idPrefix+".duplicate", TradePackVerifyKindDuplicate, decl.key, "name", false, "清单内文件名重复: "+decl.key))
			continue
		}
		declared[decl.key] = true
		if decl.negBytes {
			checks = append(checks, tradePackVerifyCheck(idPrefix+".bytes", TradePackVerifyKindBytes, decl.key, "bytes", false, "字节数不能为负"))
		}
		if decl.emptySHA {
			checks = append(checks, tradePackVerifyCheck(idPrefix+".sha256", TradePackVerifyKindHash, decl.key, "sha256", false, "不能为空"))
		}
		checks = append(checks, verifyTradePackArtifact(dir, decl.key, artifact)...)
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
	passed, failed := countTradePackVerifyResults(checks)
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
