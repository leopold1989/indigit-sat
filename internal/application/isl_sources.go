package application

// FormatISLFromSources 按输入顺序从路径或内置预设加载方案，再写出星间几何视线。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。失败时不返回半份报告。
// 视线仍只使用已经写下的轨道高度、升交点地方时、地球半径和太阳赤纬。
func FormatISLFromSources(sources []SchemeSource) (string, error) {
	inputs := make([]ISLInput, 0, len(sources))
	for _, src := range sources {
		scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", src.Path, src.Preset)
		if err != nil {
			return "", err
		}
		inputs = append(inputs, ISLInput{
			Scheme:       scheme,
			SourceSHA256: hash,
		})
	}
	return FormatISL(inputs)
}
