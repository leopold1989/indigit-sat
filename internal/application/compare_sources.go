package application

// CompareFromSources 从两侧方案来源加载方案，再走发表对照路径。
// 每一侧 Path 与 Preset 必须二选一。预设从仓库嵌入字节加载，不依赖当前工作目录。
// 失败时不返回半份对照。
func CompareFromSources(a, b SchemeSource) (Comparison, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return Comparison{}, err
	}
	return CompareFromSourcesWithPorts(a, b, ports)
}

// CompareFromSourcesWithPorts 用调用方给出的内核端口从两侧方案来源做对照。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份对照。
func CompareFromSourcesWithPorts(a, b SchemeSource, ports Ports) (Comparison, error) {
	if err := requirePorts(ports); err != nil {
		return Comparison{}, err
	}
	aScheme, aHash, err := loadCheckedSchemeFromPathOrPreset("a", a.Path, a.Preset)
	if err != nil {
		return Comparison{}, err
	}
	bScheme, bHash, err := loadCheckedSchemeFromPathOrPreset("b", b.Path, b.Preset)
	if err != nil {
		return Comparison{}, err
	}
	return CompareWithPorts(aScheme, aHash, bScheme, bHash, ports)
}
