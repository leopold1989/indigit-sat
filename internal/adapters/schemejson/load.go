// Package schemejson 读取方案 JSON。几何权威仍是解析后的方案，不是别的网格。
package schemejson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// Load 返回校验后的方案和源文件字节的 SHA-256。
// 源文件哈希保留空白；冻结身份由 core.Identity 另行计算。
func Load(path string) (core.Scheme, string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return core.Scheme{}, "", err
	}
	s, err := Decode(b)
	if err != nil {
		return core.Scheme{}, "", err
	}
	return s, core.HashBytes(b), nil
}

// Decode 拒绝未知字段和未通过校验的方案。
func Decode(b []byte) (core.Scheme, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var s core.Scheme
	if err := dec.Decode(&s); err != nil {
		return core.Scheme{}, fmt.Errorf("JSON 无法解析: %w", err)
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return core.Scheme{}, fmt.Errorf("JSON 含有多余内容")
	}
	if err := core.Validate(s); err != nil {
		return core.Scheme{}, err
	}
	return s, nil
}
