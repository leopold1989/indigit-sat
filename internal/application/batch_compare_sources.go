package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// BatchCompareSource 指定批量权衡里一份方案的来源。Path 与 Preset 必须二选一。
// Path 是调用方给出的文件路径；Preset 是内置预设规范名。
type BatchCompareSource struct {
	Path   string
	Preset string
}

// BatchCompareSources 按输入顺序从路径或内置预设加载方案，再做多方案权衡汇总。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。失败时不返回半份报告。
func BatchCompareSources(sources []BatchCompareSource) (BatchCompareReport, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return BatchCompareReport{}, err
	}
	return BatchCompareSourcesWithPorts(sources, ports)
}

// BatchCompareSourcesWithPorts 用调用方给出的内核端口从方案来源做多方案权衡汇总。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份报告。
func BatchCompareSourcesWithPorts(sources []BatchCompareSource, ports Ports) (BatchCompareReport, error) {
	if err := requirePorts(ports); err != nil {
		return BatchCompareReport{}, err
	}
	if err := validateBatchCompareSourceCount(len(sources)); err != nil {
		return BatchCompareReport{}, err
	}
	inputs := make([]BatchSchemeInput, 0, len(sources))
	for _, src := range sources {
		scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", src.Path, src.Preset)
		if err != nil {
			return BatchCompareReport{}, err
		}
		inputs = append(inputs, BatchSchemeInput{
			Scheme:       scheme,
			SourceSHA256: hash,
			Label:        scheme.ID,
		})
	}
	return RunBatchCompareWithPorts(inputs, ports)
}

func validateBatchCompareSourceCount(n int) error {
	if n < 2 {
		return &core.InputError{Path: "scheme", Reason: "至少需要两份方案"}
	}
	if n > MaxBatchCompareSchemes {
		return &core.InputError{Path: "scheme", Reason: fmt.Sprintf("方案数 %d 超过上限 %d", n, MaxBatchCompareSchemes)}
	}
	return nil
}
