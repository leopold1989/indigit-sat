package application

import (
	"github.com/leopold1989/indigit-sat/internal/core"
)

const schemeDiffHeadline = "indigit-sat diff-scheme"

const schemeDiffHonestyNote = "本命令只对比静态方案输入 JSON 的参数字段，未运行仿真求解。这些核对不是测量，也不是独立验证参考。这不是科学验收。"

// SchemeDiffSide 是一侧方案的只读身份。Path 是调用方给出的路径标签，不是绝对磁盘路径的强制规范化。
type SchemeDiffSide struct {
	Path           string `json:"path"`
	SchemeID       string `json:"scheme_id"`
	SourceSHA256   string `json:"source_sha256"`
	FrozenIdentity string `json:"frozen_identity"`
}

// SchemeDiffEntry 是一条参数字段差异。Base 与 Head 是该路径上的确定性文本。
type SchemeDiffEntry struct {
	Path string `json:"path"`
	Base string `json:"base"`
	Head string `json:"head"`
}

// SchemeDiffReport 是两份合法方案 JSON 的只读参数差异。
// 不含时间戳、主机名。不执行仿真，也不改写源文件。
type SchemeDiffReport struct {
	Command     string            `json:"command"`
	Base        SchemeDiffSide    `json:"base"`
	Head        SchemeDiffSide    `json:"head"`
	Identical   bool              `json:"identical"`
	ChangeCount int               `json:"change_count"`
	Entries     []SchemeDiffEntry `json:"entries"`
	Honesty     ReportHonesty     `json:"honesty"`
}

type loadedSchemeDiffSide struct {
	side   SchemeDiffSide
	scheme core.Scheme
}

const schemeDiffPresetPathPrefix = "preset:"

// SchemeDiffSource 指定一侧方案来源。Path 与 Preset 必须二选一。
// Path 是调用方给出的文件路径标签；Preset 是内置预设规范名。
type SchemeDiffSource struct {
	Path   string
	Preset string
}

// SchemeDiffPresetPath 返回预设来源在差异报告里的路径标签，例如 preset:scheme-a。
func SchemeDiffPresetPath(id string) string {
	return schemeDiffPresetPathPrefix + id
}

// DiffSchemes 只读对比两份方案 JSON 的全部参数字段。
// 复用 schemejson.Decode、core.Validate、core.Identity 与源文件 SHA-256。
// 不跑物理求解，不改写任何文件。失败时不返回半份报告。
func DiffSchemes(basePath, headPath string) (SchemeDiffReport, error) {
	return DiffSchemeSources(
		SchemeDiffSource{Path: basePath},
		SchemeDiffSource{Path: headPath},
	)
}

// DiffSchemeSources 只读对比两侧方案来源。每一侧 Path 与 Preset 必须二选一。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。失败时不返回半份报告。
func DiffSchemeSources(base, head SchemeDiffSource) (SchemeDiffReport, error) {
	left, err := loadSchemeDiffSource("base", base)
	if err != nil {
		return SchemeDiffReport{}, err
	}
	right, err := loadSchemeDiffSource("head", head)
	if err != nil {
		return SchemeDiffReport{}, err
	}
	return buildSchemeDiffReport(left, right)
}
