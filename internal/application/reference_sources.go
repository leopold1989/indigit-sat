package application

// ReferenceEclipseFromSource 从路径或内置预设加载方案，再并排打印已发表圆柱本影与记录下来的参考地影时长。
// Path 与 Preset 必须二选一。预设从仓库嵌入字节加载，不依赖当前工作目录。
// 发表路径使用 DefaultPorts 的三份第一方内核。参考夹具仍不实现光照端口，也不写回权威圆柱本影或能量账。
// 失败时不返回半份文本。
func ReferenceEclipseFromSource(source SchemeSource, fixture []byte) (string, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return "", err
	}
	return ReferenceEclipseFromSourceWithPorts(source, fixture, ports)
}

// ReferenceEclipseFromSourceWithPorts 用调用方给出的内核端口从方案来源做地影参考对照。
// 空端口字段按既有契约立刻拒绝。参考夹具仍不实现光照端口。
// 失败时不返回半份文本。
func ReferenceEclipseFromSourceWithPorts(source SchemeSource, fixture []byte, ports Ports) (string, error) {
	if err := requirePorts(ports); err != nil {
		return "", err
	}
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", source.Path, source.Preset)
	if err != nil {
		return "", err
	}
	return FormatEclipseReferenceWithPorts(scheme, hash, fixture, ports)
}
