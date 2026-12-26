// Package packs 嵌入仓库内置权衡资料包清单 JSON。
// 这些字节与同目录 configs/packs/*.json 同源，不是第二份手写清单。
package packs

import (
	"embed"
	"fmt"
)

// 只嵌入内置资料包预设，不把其余清单文件编进二进制。
//
//go:embed default-sso-trade-pack.json 6u-sso-trade-pack.json 3u-sso-trade-pack.json
var presetFS embed.FS

const (
	PresetDefaultSSO = "default-sso"
	Preset6USSO      = "6u-sso"
	Preset3USSO      = "3u-sso"
)

// PresetFileName 返回规范资料包预设名对应的 JSON 文件名。
func PresetFileName(id string) (string, error) {
	switch id {
	case PresetDefaultSSO, Preset6USSO, Preset3USSO:
		return id + "-trade-pack.json", nil
	default:
		return "", fmt.Errorf("未知资料包预设: %s", id)
	}
}

// PresetBytes 返回嵌入的资料包清单原文。调用方不得改写返回切片所对应的仓库文件。
func PresetBytes(id string) ([]byte, error) {
	name, err := PresetFileName(id)
	if err != nil {
		return nil, err
	}
	raw, err := presetFS.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("无法读取嵌入资料包预设 %s: %w", name, err)
	}
	out := make([]byte, len(raw))
	copy(out, raw)
	return out, nil
}

// PresetIDs 按固定顺序列出内置资料包预设的规范名。
func PresetIDs() []string {
	return []string{PresetDefaultSSO, Preset6USSO, Preset3USSO}
}
