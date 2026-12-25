package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// requireExistingTradePackDir 检查资料包目录可读且确实是目录。
// pathLabel 保持调用方原有的错误路径（dir / base / head）。
func requireExistingTradePackDir(dir, pathLabel string) error {
	if strings.TrimSpace(dir) == "" {
		return &core.InputError{Path: pathLabel, Reason: "目录不能为空"}
	}
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return &core.InputError{Path: pathLabel, Reason: "目录不存在"}
		}
		return &core.InputError{Path: pathLabel, Reason: "无法读取目录"}
	}
	if !info.IsDir() {
		return &core.InputError{Path: pathLabel, Reason: "路径不是目录"}
	}
	return nil
}

// readTradePackManifestBytes 只读读取 dir 下的 manifest.json。
// errPath 保持调用方原有的错误路径。
func readTradePackManifestBytes(dir, errPath string) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(dir, tradePackManifestName))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &core.InputError{Path: errPath, Reason: "缺少 manifest.json"}
		}
		return nil, &core.InputError{Path: errPath, Reason: "无法读取 manifest.json"}
	}
	return raw, nil
}

func parseTradePackManifestInput(raw []byte, parsePath string) (TradePackManifest, error) {
	manifest, err := parseTradePackManifest(raw)
	if err != nil {
		return TradePackManifest{}, &core.InputError{Path: parsePath, Reason: err.Error()}
	}
	return manifest, nil
}

// validateTradePackRelPath 拒绝空路径、绝对路径与路径穿越。
// show-pack、verify-pack、diff-pack 与 pack-diff 共用同一套相对路径规则。
func validateTradePackRelPath(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("路径不能为空")
	}
	if filepath.IsAbs(name) || strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) {
		return fmt.Errorf("拒绝绝对路径: %s", name)
	}
	if strings.Contains(name, "..") {
		return fmt.Errorf("拒绝路径穿越: %s", name)
	}
	cleaned := filepath.ToSlash(filepath.Clean(name))
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("拒绝路径穿越: %s", name)
	}
	if strings.Contains(cleaned, "/../") || strings.HasSuffix(cleaned, "/..") {
		return fmt.Errorf("拒绝路径穿越: %s", name)
	}
	if cleaned != filepath.ToSlash(name) && cleaned != name {
		if filepath.IsAbs(cleaned) || strings.HasPrefix(cleaned, "../") {
			return fmt.Errorf("拒绝路径穿越: %s", name)
		}
	}
	return nil
}
