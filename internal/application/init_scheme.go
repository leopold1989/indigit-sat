package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/atomicfile"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	initSchemeDefaultFrom = schemes.PresetSchemeA
	initSchemeHonestyNote = "生成的方案仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这些参数不是测量，也不是独立验证参考。写出文件不是科学验收。"
)

// InitSchemeRequest 描述一次离线方案模板生成。ID 与 Name 为空时保留预设原文。
type InitSchemeRequest struct {
	From string
	ID   string
	Name string
}

// InitSchemeResult 是校验通过后的生成结果。JSON 为将要写出的规范字节。
// 不含时间戳、主机名或绝对磁盘路径。
type InitSchemeResult struct {
	From           string
	SchemeID       string
	Name           string
	JSON           []byte
	SourceSHA256   string
	FrozenIdentity string
}

// SupportedInitSchemeFromValues 列出 --from 接受的规范名与不带 scheme- 前缀的别名。
func SupportedInitSchemeFromValues() []string {
	return []string{
		schemes.PresetSchemeA, "a",
		schemes.PresetSchemeB, "b",
		schemes.PresetScheme6UDD, "6u-dd",
		schemes.PresetScheme6UAM, "6u-am",
	}
}

// ResolveInitSchemeFrom 把 --from 收成规范预设名。空值视为 scheme-a。
func ResolveInitSchemeFrom(from string) (string, error) {
	value := strings.TrimSpace(from)
	if value == "" {
		return initSchemeDefaultFrom, nil
	}
	switch value {
	case schemes.PresetSchemeA, "a":
		return schemes.PresetSchemeA, nil
	case schemes.PresetSchemeB, "b":
		return schemes.PresetSchemeB, nil
	case schemes.PresetScheme6UDD, "6u-dd":
		return schemes.PresetScheme6UDD, nil
	case schemes.PresetScheme6UAM, "6u-am":
		return schemes.PresetScheme6UAM, nil
	default:
		return "", &core.InputError{
			Path:   "from",
			Reason: "只能是 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am（也接受 a、b、6u-dd、6u-am）",
		}
	}
}

// GenerateInitScheme 从嵌入预设生成方案 JSON，并经 schemejson.Decode 与 core.Validate 校验。
// 不写文件。未改 --id/--name 时保留预设原文，只保证末尾换行。
func GenerateInitScheme(req InitSchemeRequest) (*InitSchemeResult, error) {
	from, err := ResolveInitSchemeFrom(req.From)
	if err != nil {
		return nil, err
	}
	raw, err := schemes.PresetBytes(from)
	if err != nil {
		return nil, err
	}
	body, err := rewriteInitSchemeJSON(raw, req.ID, req.Name)
	if err != nil {
		return nil, err
	}
	scheme, err := schemejson.Decode(body)
	if err != nil {
		return nil, err
	}
	if err := core.Validate(scheme); err != nil {
		return nil, err
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		return nil, fmt.Errorf("无法计算冻结身份")
	}
	return &InitSchemeResult{
		From:           from,
		SchemeID:       scheme.ID,
		Name:           scheme.Name,
		JSON:           body,
		SourceSHA256:   prefixedSHA256(core.HashBytes(body)),
		FrozenIdentity: prefixedSHA256(identity),
	}, nil
}

// WriteInitScheme 把已经生成的方案字节写到 path。
// 目标已存在且未传 force 时拒绝覆盖，不改原文件。父目录必须已经存在。
func WriteInitScheme(path string, force bool, result *InitSchemeResult) error {
	if strings.TrimSpace(path) == "" {
		return &core.InputError{Path: "out", Reason: "路径不能为空"}
	}
	if result == nil || len(result.JSON) == 0 {
		return fmt.Errorf("生成结果为空")
	}
	if _, err := os.Stat(path); err == nil {
		if !force {
			return fmt.Errorf("目标文件已存在，未传 --force，拒绝覆盖")
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("无法检查目标路径")
	}
	dir := filepath.Dir(path)
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("目录不存在: %s", dir)
	}
	if err := atomicfile.Write(path, result.JSON); err != nil {
		return err
	}
	return nil
}

// InitScheme 生成并写出方案文件。生成失败或写出失败时不留下半成品。
func InitScheme(path string, force bool, req InitSchemeRequest) (*InitSchemeResult, error) {
	result, err := GenerateInitScheme(req)
	if err != nil {
		return nil, err
	}
	if err := WriteInitScheme(path, force, result); err != nil {
		return nil, err
	}
	return result, nil
}

// FormatInitSchemeSummary 写出确定性中文摘要。不含绝对磁盘路径、时间戳或主机名。
func FormatInitSchemeSummary(result *InitSchemeResult) string {
	if result == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "方案文件已写出\n")
	fmt.Fprintf(&b, "模板来源: %s\n", result.From)
	fmt.Fprintf(&b, "方案 ID: %s\n", result.SchemeID)
	fmt.Fprintf(&b, "名称: %s\n", result.Name)
	fmt.Fprintf(&b, "source_sha256: %s\n", result.SourceSHA256)
	fmt.Fprintf(&b, "frozen_identity: %s\n", result.FrozenIdentity)
	fmt.Fprintf(&b, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(&b, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(&b, "SAT-REQ-007: %s\n", SatReq007NotSatisfied)
	fmt.Fprintf(&b, "Stage F: %s\n", StageFNotMet)
	fmt.Fprintf(&b, "%s\n", initSchemeHonestyNote)
	return b.String()
}
