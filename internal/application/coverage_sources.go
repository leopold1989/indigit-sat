package application

import (
	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
)

// CoverageSource 指定覆盖报告里一份方案的来源，以及它配对的已写下访问。
// Path 与 Preset 必须二选一。Path 是调用方给出的文件路径；Preset 是内置预设规范名。
type CoverageSource struct {
	Path   string
	Preset string
	Access accessjson.File
}

// FormatCoverageFromSources 按输入顺序从路径或内置预设加载方案，再写出覆盖结论。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。失败时不返回半份报告。
// 覆盖结论仍只抄已发表访问序列，不另建几何。
func FormatCoverageFromSources(sources []CoverageSource) (string, error) {
	inputs := make([]CoverageInput, 0, len(sources))
	for _, src := range sources {
		scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", src.Path, src.Preset)
		if err != nil {
			return "", err
		}
		inputs = append(inputs, CoverageInput{
			Scheme:       scheme,
			SourceSHA256: hash,
			Access:       src.Access,
		})
	}
	return FormatCoverage(inputs)
}
