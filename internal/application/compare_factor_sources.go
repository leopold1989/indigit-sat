package application

// CompareFactorFromSources 从两侧方案来源加载方案，再走单因素对照路径。
// 每一侧 Path 与 Preset 必须二选一。预设从仓库嵌入字节加载，不依赖当前工作目录。
// 失败时不返回半份对照。
func CompareFactorFromSources(base, other SchemeSource, factor string) (Comparison, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return Comparison{}, err
	}
	return CompareFactorFromSourcesWithPorts(base, other, factor, ports)
}

// CompareFactorFromSourcesWithPorts 用调用方给出的内核端口从两侧方案来源做单因素对照。
// 空端口字段按既有契约立刻拒绝。失败时不返回半份对照。
func CompareFactorFromSourcesWithPorts(base, other SchemeSource, factor string, ports Ports) (Comparison, error) {
	if err := requirePorts(ports); err != nil {
		return Comparison{}, err
	}
	baseScheme, baseHash, err := loadCheckedSchemeFromPathOrPreset("base", base.Path, base.Preset)
	if err != nil {
		return Comparison{}, err
	}
	otherScheme, _, err := loadCheckedSchemeFromPathOrPreset("other", other.Path, other.Preset)
	if err != nil {
		return Comparison{}, err
	}
	return CompareFactorWithPorts(baseScheme, otherScheme, baseHash, factor, ports)
}
