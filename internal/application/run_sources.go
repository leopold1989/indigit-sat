package application

// SchemeSource 指定单方案运行来源。Path 与 Preset 必须二选一。
// Path 是调用方给出的文件路径；Preset 是内置预设规范名。
type SchemeSource struct {
	Path   string
	Preset string
}

// RunFromSource 从路径或内置预设加载方案，再走现有 Run。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。失败时不返回半份结果。
func RunFromSource(source SchemeSource) (Result, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return Result{}, err
	}
	return RunFromSourceWithPorts(source, ports)
}

// RunFromSourceWithPorts 用调用方给出的内核端口从方案来源做一次运行。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份结果。
func RunFromSourceWithPorts(source SchemeSource, ports Ports) (Result, error) {
	if err := requirePorts(ports); err != nil {
		return Result{}, err
	}
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", source.Path, source.Preset)
	if err != nil {
		return Result{}, err
	}
	return RunWithPorts(scheme, hash, ports)
}
