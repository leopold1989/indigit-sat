package application

import (
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

// SweepSchemeSource 指定扫频方案来源。Path 与 Preset 必须二选一。
// Path 是调用方给出的文件路径；Preset 是内置预设规范名。
type SweepSchemeSource struct {
	Path   string
	Preset string
}

// RunSweepFromSource 从路径或内置预设加载方案，再沿单个参数做一维扫频。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。失败时不返回半份报告。
func RunSweepFromSource(source SweepSchemeSource, params SweepParams) (SweepReport, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return SweepReport{}, err
	}
	return RunSweepFromSourceWithPorts(source, params, ports)
}

// RunSweepFromSourceWithPorts 用调用方给出的内核端口从方案来源做一维扫频。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份报告。
func RunSweepFromSourceWithPorts(source SweepSchemeSource, params SweepParams, ports Ports) (SweepReport, error) {
	if err := requirePorts(ports); err != nil {
		return SweepReport{}, err
	}
	scheme, hash, err := loadSweepSchemeSource(source)
	if err != nil {
		return SweepReport{}, err
	}
	params.Scheme = scheme
	params.SourceSHA256 = hash
	return RunSweepWithPorts(params, ports)
}

// RunSweepGridFromSource 从路径或内置预设加载方案，再做二维参数网格。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。失败时不返回半份报告。
func RunSweepGridFromSource(source SweepSchemeSource, params SweepGridParams) (SweepGridReport, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return SweepGridReport{}, err
	}
	return RunSweepGridFromSourceWithPorts(source, params, ports)
}

// RunSweepGridFromSourceWithPorts 用调用方给出的内核端口从方案来源做二维参数网格。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份报告。
func RunSweepGridFromSourceWithPorts(source SweepSchemeSource, params SweepGridParams, ports Ports) (SweepGridReport, error) {
	if err := requirePorts(ports); err != nil {
		return SweepGridReport{}, err
	}
	scheme, hash, err := loadSweepSchemeSource(source)
	if err != nil {
		return SweepGridReport{}, err
	}
	params.Scheme = scheme
	params.SourceSHA256 = hash
	return RunSweepGridWithPorts(params, ports)
}

func loadSweepSchemeSource(source SweepSchemeSource) (core.Scheme, string, error) {
	preset := strings.TrimSpace(source.Preset)
	path := strings.TrimSpace(source.Path)
	if preset != "" && path != "" {
		return core.Scheme{}, "", &core.InputError{Path: "scheme", Reason: "必须二选一给出路径或预设"}
	}
	if preset == "" && path == "" {
		return core.Scheme{}, "", &core.InputError{Path: "scheme", Reason: "必须二选一给出路径或预设"}
	}
	if preset != "" {
		return loadSweepSchemePreset(preset)
	}
	return loadSweepSchemeFile(source.Path)
}

func loadSweepSchemePreset(preset string) (core.Scheme, string, error) {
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

func loadSweepSchemeFile(path string) (core.Scheme, string, error) {
	scheme, hash, err := schemejson.Load(path)
	if err != nil {
		return core.Scheme{}, "", err
	}
	if err := CheckRecordedBusLoad(scheme); err != nil {
		return core.Scheme{}, "", err
	}
	return scheme, hash, nil
}
