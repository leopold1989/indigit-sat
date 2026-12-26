package application

import (
	"errors"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const tradePackSchemePresetPrefix = "preset:"

// TradePackPresetRefError 表示资料包规范里的 preset: 方案引用不合法。
// 命令行把这类错误当作参数错误，退出码 2。
type TradePackPresetRefError struct {
	err *core.InputError
}

func (e *TradePackPresetRefError) Error() string {
	if e == nil || e.err == nil {
		return "preset: 方案引用不合法"
	}
	return e.err.Error()
}

func (e *TradePackPresetRefError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

// IsTradePackPresetRefError 判断错误是否来自非法 preset: 方案引用。
func IsTradePackPresetRefError(err error) bool {
	var target *TradePackPresetRefError
	return errors.As(err, &target)
}

func newTradePackPresetRefError(path, reason string) error {
	return &TradePackPresetRefError{err: &core.InputError{Path: path, Reason: reason}}
}

func looksLikeTradePackPresetRef(value string) bool {
	trimmed := strings.TrimSpace(value)
	return strings.HasPrefix(strings.ToLower(trimmed), tradePackSchemePresetPrefix)
}

// parseTradePackPresetSchemeRef 解析资料包规范里的方案引用。
// 不以 preset: 开头（忽略大小写与首尾空白后）时返回 ok=false，调用方按磁盘路径处理。
// 看起来像 preset: 但不是规范写法时立刻拒绝。
func parseTradePackPresetSchemeRef(path, value string) (string, bool, error) {
	if !looksLikeTradePackPresetRef(value) {
		return "", false, nil
	}
	if value != strings.TrimSpace(value) || !strings.HasPrefix(value, tradePackSchemePresetPrefix) {
		return "", true, newTradePackPresetRefError(
			path,
			"preset: 引用必须写成 preset:scheme-a、preset:scheme-b、preset:scheme-6u-dd、preset:scheme-6u-am、preset:scheme-3u-dd 或 preset:scheme-3u-am，不能含空白或大小写变体",
		)
	}
	id := strings.TrimPrefix(value, tradePackSchemePresetPrefix)
	if id == "" {
		return "", true, newTradePackPresetRefError(path, "preset: 后的预设名不能为空")
	}
	if strings.Contains(id, "..") || strings.ContainsAny(id, `/\`) {
		return "", true, newTradePackPresetRefError(path, "preset: 引用不能包含路径穿越")
	}
	if _, err := schemes.PresetFileName(id); err != nil {
		return "", true, newTradePackPresetRefError(
			path,
			"只能是 preset:scheme-a、preset:scheme-b、preset:scheme-6u-dd、preset:scheme-6u-am、preset:scheme-3u-dd 或 preset:scheme-3u-am",
		)
	}
	return id, true, nil
}

func tradePackPresetSchemeRef(id string) string {
	return tradePackSchemePresetPrefix + id
}
