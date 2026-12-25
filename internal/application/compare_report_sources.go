package application

import (
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

// CompareReportSource 指定对照报告一侧的方案来源。Path 与 Preset 必须二选一。
// Path 是调用方给出的文件路径；Preset 是内置预设规范名。
type CompareReportSource struct {
	Path   string
	Preset string
}

// CompareReportSources 从两侧来源加载方案，走发表对照路径并构造可存档报告。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。数值只抄已经发表的对照，不另算。
// 失败时不返回半份报告。
func CompareReportSources(a, b CompareReportSource) (CompareReport, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return CompareReport{}, err
	}
	return CompareReportSourcesWithPorts(a, b, ports)
}

// CompareReportSourcesWithPorts 用调用方给出的内核端口从两侧来源构造对照报告。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份报告。
func CompareReportSourcesWithPorts(a, b CompareReportSource, ports Ports) (CompareReport, error) {
	if err := requirePorts(ports); err != nil {
		return CompareReport{}, err
	}
	aScheme, aHash, err := loadCompareReportSource("a", a)
	if err != nil {
		return CompareReport{}, err
	}
	bScheme, bHash, err := loadCompareReportSource("b", b)
	if err != nil {
		return CompareReport{}, err
	}
	return BuildCompareReportWithPorts(aScheme, aHash, bScheme, bHash, ports)
}

func loadCompareReportSource(label string, source CompareReportSource) (core.Scheme, string, error) {
	preset := strings.TrimSpace(source.Preset)
	path := strings.TrimSpace(source.Path)
	if preset != "" && path != "" {
		return core.Scheme{}, "", &core.InputError{Path: label, Reason: "必须二选一给出路径或预设"}
	}
	if preset == "" && path == "" {
		return core.Scheme{}, "", &core.InputError{Path: label, Reason: "必须二选一给出路径或预设"}
	}
	if preset != "" {
		return loadCompareReportPreset(preset)
	}
	return loadCompareReportFile(source.Path)
}

func loadCompareReportPreset(preset string) (core.Scheme, string, error) {
	id, err := ResolveShowSchemePreset(preset)
	if err != nil {
		return core.Scheme{}, "", err
	}
	raw, err := schemes.PresetBytes(id)
	if err != nil {
		return core.Scheme{}, "", err
	}
	scheme, err := schemejson.Decode(raw)
	if err != nil {
		return core.Scheme{}, "", err
	}
	if err := CheckRecordedBusLoad(scheme); err != nil {
		return core.Scheme{}, "", err
	}
	return scheme, core.HashBytes(raw), nil
}

func loadCompareReportFile(path string) (core.Scheme, string, error) {
	scheme, hash, err := schemejson.Load(path)
	if err != nil {
		return core.Scheme{}, "", err
	}
	if err := CheckRecordedBusLoad(scheme); err != nil {
		return core.Scheme{}, "", err
	}
	return scheme, hash, nil
}
