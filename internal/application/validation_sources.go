package application

// FormatValidationRecordFromSources 按输入顺序从路径或内置预设加载方案，再写出验证台账。
// 预设从仓库嵌入字节加载，不依赖当前工作目录。失败时不返回半份台账。
// 台账仍只抄已经发表的对照量、辅助量、能量账和地影焦耳。
func FormatValidationRecordFromSources(sources []SchemeSource) (string, error) {
	inputs := make([]ValidationInput, 0, len(sources))
	for _, src := range sources {
		scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", src.Path, src.Preset)
		if err != nil {
			return "", err
		}
		inputs = append(inputs, ValidationInput{
			Scheme:       scheme,
			SourceSHA256: hash,
		})
	}
	return FormatValidationRecord(inputs)
}
