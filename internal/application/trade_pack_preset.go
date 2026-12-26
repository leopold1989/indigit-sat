package application

import (
	"path/filepath"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/packs"
	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/core"
)

// SupportedTradePackPresets 列出 --preset 接受的资料包规范名。
func SupportedTradePackPresets() []string {
	return packs.PresetIDs()
}

// ResolveTradePackPreset 把 --preset 收成规范资料包预设名。空值拒绝。
func ResolveTradePackPreset(preset string) (string, error) {
	value := strings.TrimSpace(preset)
	if value == "" {
		return "", &core.InputError{Path: "preset", Reason: "不能为空"}
	}
	for _, id := range packs.PresetIDs() {
		if value == id {
			return id, nil
		}
	}
	return "", &core.InputError{
		Path:   "preset",
		Reason: "只能是 default-sso、6u-sso 或 3u-sso",
	}
}

// BuildTradePackFromPreset 从嵌入资料包预设生成全部产物并写出输出目录。
// 不从当前工作目录查找磁盘清单或方案文件。失败时不留下半成品。
// 发表路径使用 DefaultPorts 的三份第一方内核。
func BuildTradePackFromPreset(preset, outDir string) (TradePack, error) {
	ports, err := DefaultPorts()
	if err != nil {
		return TradePack{}, err
	}
	return BuildTradePackFromPresetWithPorts(preset, outDir, ports)
}

// BuildTradePackFromPresetWithPorts 用调用方给出的内核端口从嵌入资料包预设生成并写出。
// 空端口字段按既有契约立刻拒绝。失败时不写输出目录，也不返回半份产物。
func BuildTradePackFromPresetWithPorts(preset, outDir string, ports Ports) (TradePack, error) {
	pack, err := buildTradePackFromPreset(preset, ports)
	if err != nil {
		return TradePack{}, err
	}
	if err := WriteTradePack(outDir, pack); err != nil {
		return TradePack{}, err
	}
	return pack, nil
}

func buildTradePackFromPreset(preset string, ports Ports) (TradePack, error) {
	if err := requirePorts(ports); err != nil {
		return TradePack{}, err
	}
	id, err := ResolveTradePackPreset(preset)
	if err != nil {
		return TradePack{}, err
	}
	raw, err := packs.PresetBytes(id)
	if err != nil {
		return TradePack{}, err
	}
	spec, err := ParseTradePackSpec(raw)
	if err != nil {
		return TradePack{}, err
	}
	return buildTradePackFromSpec(spec, raw, newPresetTradePackAccess(), ports)
}

func newPresetTradePackAccess() tradePackSchemeAccess {
	cache := make(map[string]loadedTradePackScheme)
	return tradePackSchemeAccess{
		load: func(ref string) (loadedTradePackScheme, error) {
			return loadTradePackSchemeFromPreset(cache, ref)
		},
		summarize: func(ref string) (SchemeSummaryReport, error) {
			id, err := schemePresetIDFromTradePackRef(ref)
			if err != nil {
				return SchemeSummaryReport{}, err
			}
			report, err := BuildSchemeSummaryFromPreset(id)
			if err != nil {
				return SchemeSummaryReport{}, err
			}
			report.Source = strings.TrimSpace(ref)
			return report, nil
		},
		diff: func(baseRef, headRef string) (SchemeDiffReport, error) {
			baseID, err := schemePresetIDFromTradePackRef(baseRef)
			if err != nil {
				return SchemeDiffReport{}, err
			}
			headID, err := schemePresetIDFromTradePackRef(headRef)
			if err != nil {
				return SchemeDiffReport{}, err
			}
			report, err := DiffSchemeSources(
				SchemeDiffSource{Preset: baseID},
				SchemeDiffSource{Preset: headID},
			)
			if err != nil {
				return SchemeDiffReport{}, err
			}
			report.Base.Path = strings.TrimSpace(baseRef)
			report.Head.Path = strings.TrimSpace(headRef)
			return report, nil
		},
	}
}

func loadTradePackSchemeFromPreset(cache map[string]loadedTradePackScheme, ref string) (loadedTradePackScheme, error) {
	id, err := schemePresetIDFromTradePackRef(ref)
	if err != nil {
		return loadedTradePackScheme{}, err
	}
	return loadTradePackSchemeFromPresetID(cache, id)
}

func loadTradePackSchemeFromPresetID(cache map[string]loadedTradePackScheme, id string) (loadedTradePackScheme, error) {
	cacheKey := tradePackPresetSchemeRef(id)
	if loaded, ok := cache[cacheKey]; ok {
		return loaded, nil
	}
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", "", id)
	if err != nil {
		return loadedTradePackScheme{}, err
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		return loadedTradePackScheme{}, err
	}
	loaded := loadedTradePackScheme{scheme: scheme, hash: hash, identity: identity}
	cache[cacheKey] = loaded
	return loaded, nil
}

func schemePresetIDFromTradePackRef(ref string) (string, error) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return "", &core.InputError{Path: "scheme", Reason: "不能为空"}
	}
	base := filepath.Base(trimmed)
	id := strings.TrimSuffix(base, ".json")
	if _, err := schemes.PresetFileName(id); err != nil {
		return "", &core.InputError{
			Path:   "scheme",
			Reason: "内置资料包预设只能引用嵌入方案 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am、scheme-3u-dd 或 scheme-3u-am",
		}
	}
	return id, nil
}
