package application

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
	aScheme, aHash, err := loadCheckedSchemeFromPathOrPreset("a", a.Path, a.Preset)
	if err != nil {
		return CompareReport{}, err
	}
	bScheme, bHash, err := loadCheckedSchemeFromPathOrPreset("b", b.Path, b.Preset)
	if err != nil {
		return CompareReport{}, err
	}
	return BuildCompareReportWithPorts(aScheme, aHash, bScheme, bHash, ports)
}
