package application

import (
	"bytes"
	"encoding/json"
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

func rewriteInitSchemeJSON(raw []byte, id, name string) ([]byte, error) {
	if id == "" && name == "" {
		return ensureTrailingNewline(raw), nil
	}
	obj, err := parseOrderedJSONObject(raw)
	if err != nil {
		return nil, err
	}
	if id != "" {
		encoded, err := marshalJSONString(id)
		if err != nil {
			return nil, err
		}
		if err := obj.set("id", encoded); err != nil {
			return nil, err
		}
	}
	if name != "" {
		encoded, err := marshalJSONString(name)
		if err != nil {
			return nil, err
		}
		if err := obj.set("name", encoded); err != nil {
			return nil, err
		}
	}
	return obj.marshalIndent()
}

func ensureTrailingNewline(raw []byte) []byte {
	if len(raw) == 0 {
		return []byte{'\n'}
	}
	if raw[len(raw)-1] == '\n' {
		out := make([]byte, len(raw))
		copy(out, raw)
		return out
	}
	out := make([]byte, len(raw)+1)
	copy(out, raw)
	out[len(raw)] = '\n'
	return out
}

func marshalJSONString(value string) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

type orderedJSONObject struct {
	keys []string
	vals []json.RawMessage
}

func parseOrderedJSONObject(raw []byte) (*orderedJSONObject, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("JSON 无法解析: %w", err)
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, fmt.Errorf("方案 JSON 必须是对象")
	}
	obj := &orderedJSONObject{}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("JSON 无法解析: %w", err)
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("方案 JSON 的键必须是字符串")
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, fmt.Errorf("JSON 无法解析: %w", err)
		}
		obj.keys = append(obj.keys, key)
		obj.vals = append(obj.vals, val)
	}
	end, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("JSON 无法解析: %w", err)
	}
	if delim, ok := end.(json.Delim); !ok || delim != '}' {
		return nil, fmt.Errorf("方案 JSON 必须是对象")
	}
	if dec.More() {
		return nil, fmt.Errorf("JSON 含有多余内容")
	}
	return obj, nil
}

func (o *orderedJSONObject) set(key string, value json.RawMessage) error {
	for i, existing := range o.keys {
		if existing == key {
			o.vals[i] = value
			return nil
		}
	}
	return fmt.Errorf("方案 JSON 缺少 %s", key)
}

func (o *orderedJSONObject) marshalIndent() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("{\n")
	for i, key := range o.keys {
		keyJSON, err := marshalJSONString(key)
		if err != nil {
			return nil, err
		}
		buf.WriteString("  ")
		buf.Write(keyJSON)
		buf.WriteString(": ")
		var indented bytes.Buffer
		if err := json.Indent(&indented, compactJSON(o.vals[i]), "  ", "  "); err != nil {
			return nil, err
		}
		buf.Write(indented.Bytes())
		if i < len(o.keys)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("}\n")
	return buf.Bytes(), nil
}

func compactJSON(raw json.RawMessage) []byte {
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return raw
	}
	return buf.Bytes()
}
