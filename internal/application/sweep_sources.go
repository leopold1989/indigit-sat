package application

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
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", source.Path, source.Preset)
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
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", source.Path, source.Preset)
	if err != nil {
		return SweepGridReport{}, err
	}
	params.Scheme = scheme
	params.SourceSHA256 = hash
	return RunSweepGridWithPorts(params, ports)
}
