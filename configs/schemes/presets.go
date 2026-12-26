// Package schemes 嵌入仓库预设方案 JSON。
// 这些字节与同目录 configs/schemes/*.json 同源，不是第二份手写参数。
package schemes

import (
	"embed"
	"fmt"
)

// 只嵌入 init-scheme 使用的预设，不把其余方案文件编进二进制。
//
//go:embed scheme-a.json scheme-b.json scheme-6u-dd.json scheme-6u-am.json scheme-3u-dd.json scheme-3u-am.json
var presetFS embed.FS

const (
	PresetSchemeA    = "scheme-a"
	PresetSchemeB    = "scheme-b"
	PresetScheme6UDD = "scheme-6u-dd"
	PresetScheme6UAM = "scheme-6u-am"
	PresetScheme3UDD = "scheme-3u-dd"
	PresetScheme3UAM = "scheme-3u-am"
)

// PresetFileName 返回规范预设名对应的 JSON 文件名。
func PresetFileName(id string) (string, error) {
	switch id {
	case PresetSchemeA, PresetSchemeB, PresetScheme6UDD, PresetScheme6UAM, PresetScheme3UDD, PresetScheme3UAM:
		return id + ".json", nil
	default:
		return "", fmt.Errorf("未知预设: %s", id)
	}
}

// PresetBytes 返回嵌入的预设 JSON 原文。调用方不得改写返回切片所对应的仓库文件。
func PresetBytes(id string) ([]byte, error) {
	name, err := PresetFileName(id)
	if err != nil {
		return nil, err
	}
	raw, err := presetFS.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("无法读取嵌入预设 %s: %w", name, err)
	}
	out := make([]byte, len(raw))
	copy(out, raw)
	return out, nil
}

// PresetIDs 按固定顺序列出预设的规范名。
func PresetIDs() []string {
	return []string{PresetSchemeA, PresetSchemeB, PresetScheme6UDD, PresetScheme6UAM, PresetScheme3UDD, PresetScheme3UAM}
}
