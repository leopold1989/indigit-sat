package application

import (
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

// loadCheckedSchemeFromPathOrPreset 从路径或内置预设加载并校验一份方案。
// Path 与 Preset 必须二选一。预设从仓库嵌入字节加载，不依赖当前工作目录。
// 失败时不返回半份方案。
func loadCheckedSchemeFromPathOrPreset(label, path, preset string) (core.Scheme, string, error) {
	trimmedPreset := strings.TrimSpace(preset)
	trimmedPath := strings.TrimSpace(path)
	if trimmedPreset != "" && trimmedPath != "" {
		return core.Scheme{}, "", &core.InputError{Path: label, Reason: "必须二选一给出路径或预设"}
	}
	if trimmedPreset == "" && trimmedPath == "" {
		return core.Scheme{}, "", &core.InputError{Path: label, Reason: "必须二选一给出路径或预设"}
	}
	if trimmedPreset != "" {
		id, err := ResolveShowSchemePreset(trimmedPreset)
		if err != nil {
			return core.Scheme{}, "", err
		}
		raw, err := schemes.PresetBytes(id)
		if err != nil {
			return core.Scheme{}, "", err
		}
		scheme, err := schemejson.Decode(raw)
		if err != nil {
			return core.Scheme{}, "", err
		}
		if err := CheckRecordedBusLoad(scheme); err != nil {
			return core.Scheme{}, "", err
		}
		return scheme, core.HashBytes(raw), nil
	}
	scheme, hash, err := schemejson.Load(path)
	if err != nil {
		return core.Scheme{}, "", err
	}
	if err := CheckRecordedBusLoad(scheme); err != nil {
		return core.Scheme{}, "", err
	}
	return scheme, hash, nil
}
