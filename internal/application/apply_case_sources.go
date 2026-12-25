package application

// ApplyCaseFromSource 从路径或内置预设加载方案，再套用命名工况并对照。
// Path 与 Preset 必须二选一。预设从仓库嵌入字节加载，不依赖当前工作目录。
// 发表路径使用 DefaultPorts 的三份第一方内核。失败时不返回半份对照。
func ApplyCaseFromSource(source SchemeSource, caseID string) (Comparison, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return Comparison{}, err
	}
	return ApplyCaseFromSourceWithPorts(source, caseID, ports)
}

// ApplyCaseFromSourceWithPorts 用调用方给出的内核端口从方案来源套用命名工况并对照。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份对照。
func ApplyCaseFromSourceWithPorts(source SchemeSource, caseID string, ports Ports) (Comparison, error) {
	if err := requirePorts(ports); err != nil {
		return Comparison{}, err
	}
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", source.Path, source.Preset)
	if err != nil {
		return Comparison{}, err
	}
	return CompareAnalysisCaseWithPorts(scheme, hash, caseID, ports)
}
