package application

import (
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/gltf"
	"github.com/leopold1989/indigit-sat/internal/core"
)

// ExportGLTFResult 是一次参数化 glTF 导出的摘要。
// 几何权威仍是方案参数。输出标记 simulated，科学状态 unverified。
type ExportGLTFResult struct {
	SchemeID          string
	FrozenIdentity    string
	SourceSHA256      string
	Bytes             int
	OutputPath        string
	ScientificStatus  string
	OutputMarking     string
	GeometryAuthority string
	ModelID           string
}

// ExportGLTFFromSource 从路径或内置预设加载并校验方案，再写出参数化 glTF。
// Path 与 Preset 必须二选一。预设从仓库嵌入字节加载，不依赖当前工作目录。
// 先在内存里完成 glTF，再原子替换目标文件。失败时不写出半成品。
func ExportGLTFFromSource(source SchemeSource, outPath string) (ExportGLTFResult, error) {
	if strings.TrimSpace(outPath) == "" {
		return ExportGLTFResult{}, &core.InputError{Path: "out", Reason: "不能为空"}
	}
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", source.Path, source.Preset)
	if err != nil {
		return ExportGLTFResult{}, err
	}
	identity, n, err := gltf.WriteFile(scheme, outPath)
	if err != nil {
		return ExportGLTFResult{}, err
	}
	return ExportGLTFResult{
		SchemeID:          scheme.ID,
		FrozenIdentity:    identity,
		SourceSHA256:      hash,
		Bytes:             n,
		OutputPath:        outPath,
		ScientificStatus:  core.ScientificStatusUnverified,
		OutputMarking:     core.OutputMarkingSimulated,
		GeometryAuthority: "parametric_scheme",
		ModelID:           core.GltfModelID,
	}, nil
}
