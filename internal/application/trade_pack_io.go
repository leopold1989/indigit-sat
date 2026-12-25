package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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

func parseTradePackManifest(raw []byte) (TradePackManifest, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var manifest TradePackManifest
	if err := dec.Decode(&manifest); err != nil {
		return TradePackManifest{}, fmt.Errorf("JSON 无法解析: %s", err.Error())
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return TradePackManifest{}, fmt.Errorf("JSON 含有多余内容")
	}
	if strings.TrimSpace(manifest.Title) == "" {
		return TradePackManifest{}, fmt.Errorf("title 不能为空")
	}
	if strings.TrimSpace(manifest.SpecSHA256) == "" {
		return TradePackManifest{}, fmt.Errorf("spec_sha256 不能为空")
	}
	return manifest, nil
}

func parseTradePackManifestInput(raw []byte, parsePath string) (TradePackManifest, error) {
	manifest, err := parseTradePackManifest(raw)
	if err != nil {
		return TradePackManifest{}, &core.InputError{Path: parsePath, Reason: err.Error()}
	}
	return manifest, nil
}

func loadTradePackManifest(dir, dirLabel, manifestErrPath, parsePath string) ([]byte, TradePackManifest, error) {
	if err := requireExistingTradePackDir(dir, dirLabel); err != nil {
		return nil, TradePackManifest{}, err
	}
	raw, err := readTradePackManifestBytes(dir, manifestErrPath)
	if err != nil {
		return nil, TradePackManifest{}, err
	}
	manifest, err := parseTradePackManifestInput(raw, parsePath)
	if err != nil {
		return nil, TradePackManifest{}, err
	}
	return raw, manifest, nil
}

// validateTradePackRelPath 拒绝空路径、绝对路径与路径穿越。
// show-pack、verify-pack 与 diff-pack 共用同一套相对路径规则。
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

func canonicalTradePackRel(rel string) string {
	cleaned := filepath.ToSlash(filepath.Clean(rel))
	if cleaned == "." {
		return ""
	}
	return cleaned
}

func tradePackPathInside(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return true
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}

func ensureTradePackPathInside(dir, path string) error {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absDir, absPath)
	if err != nil {
		return err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("路径越出资料包目录")
	}
	return nil
}

func resolveTradePackExisting(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	return resolved, nil
}

func ensureTradePackResolvedInside(dir, path string) error {
	realDir, err := resolveTradePackExisting(dir)
	if err != nil {
		return fmt.Errorf("无法解析资料包目录")
	}
	realPath, err := resolveTradePackExisting(path)
	if err != nil {
		if os.IsNotExist(err) {
			parent := filepath.Dir(path)
			realParent, parentErr := resolveTradePackExisting(parent)
			if parentErr != nil {
				return fmt.Errorf("拒绝路径穿越: %s", filepath.Base(path))
			}
			realPath = filepath.Join(realParent, filepath.Base(path))
		} else {
			return fmt.Errorf("无法解析路径")
		}
	}
	rel, err := filepath.Rel(realDir, realPath)
	if err != nil {
		return fmt.Errorf("路径越出资料包目录")
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("拒绝逃逸出资料包目录的符号链接或路径")
	}
	return nil
}

func joinTradePackRelPath(dir, rel string) (string, error) {
	if err := validateTradePackRelPath(rel); err != nil {
		return "", err
	}
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := ensureTradePackPathInside(dir, path); err != nil {
		return "", fmt.Errorf("拒绝路径穿越: %s", rel)
	}
	return path, nil
}
