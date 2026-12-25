package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Canonical 是冻结身份使用的单行 JSON。
// 它由结构体字段顺序决定，不保留源文件的空白。
func Canonical(s Scheme) ([]byte, error) {
	var buf bytes.Buffer
	buf.Grow(4096)
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// Identity 是方案语义内容的 SHA-256。它不是科学验收编号。
func Identity(s Scheme) (string, []byte, error) {
	b, err := Canonical(s)
	if err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), b, nil
}

// HashBytes 给源文件字节单独编号。源文件哈希和冻结身份不是同一个数。
func HashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
