package application

// LaunchConstraintFromSource 从路径或内置预设加载方案，再打印已发表的发射约束与入轨一致性结论。
// Path 与 Preset 必须二选一。预设从仓库嵌入字节加载，不依赖当前工作目录。
// 发表路径核对 DefaultPorts 的三份第一方内核合同，但不调用能量账。失败时不返回半份文本。
func LaunchConstraintFromSource(source SchemeSource) (string, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return "", err
	}
	return LaunchConstraintFromSourceWithPorts(source, ports)
}

// LaunchConstraintFromSourceWithPorts 用调用方给出的内核端口从方案来源做发射约束核查。
// 空端口字段按既有契约立刻拒绝。本路径不调用光照、热包络或功率账本端口。
// 失败时不返回半份文本。
func LaunchConstraintFromSourceWithPorts(source SchemeSource, ports Ports) (string, error) {
	if err := requirePorts(ports); err != nil {
		return "", err
	}
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", source.Path, source.Preset)
	if err != nil {
		return "", err
	}
	return FormatLaunchConstraint(scheme, hash)
}
