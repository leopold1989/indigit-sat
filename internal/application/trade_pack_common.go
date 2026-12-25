package application

import (
	"bytes"
	"encoding/json"
	"io"
	"sort"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

// decodeTradePackJSON 解码一份 JSON 对象。disallowUnknown 为 true 时拒绝未知字段。
func decodeTradePackJSON(raw []byte, dest any, disallowUnknown bool) (parseErr error, extra bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if disallowUnknown {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(dest); err != nil {
		return err, false
	}
	var leftover struct{}
	if err := dec.Decode(&leftover); err != io.EOF {
		return nil, true
	}
	return nil, false
}

func tradePackContentDigest(body []byte) (int, string) {
	return len(body), prefixedSHA256(core.HashBytes(body))
}

func tradePackMarkdownCode(value string) string {
	return "`" + value + "`"
}

func writeMarkdownTableHead(b *strings.Builder, headers ...string) {
	b.WriteString("| ")
	b.WriteString(strings.Join(headers, " | "))
	b.WriteString(" |\n|")
	for range headers {
		b.WriteString("---|")
	}
	b.WriteByte('\n')
}

func writeMarkdownTableRow(b *strings.Builder, cells ...string) {
	b.WriteString("| ")
	b.WriteString(strings.Join(cells, " | "))
	b.WriteString(" |\n")
}

func sortedStringKeys[V any](items map[string]V) []string {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedUnionKeys[V any](left, right map[string]V) []string {
	seen := make(map[string]V, len(left)+len(right))
	for key, value := range left {
		seen[key] = value
	}
	for key, value := range right {
		seen[key] = value
	}
	return sortedStringKeys(seen)
}

func indexTradePackBy[T any](items []T, key func(T) string) map[string]T {
	out := make(map[string]T, len(items))
	for _, item := range items {
		out[key(item)] = item
	}
	return out
}

// tradePackArtifactDecl 记录清单产物条目的路径、重复与声明字段检查。verify 用规范路径，diff 用原文文件名。
type tradePackArtifactDecl struct {
	key      string
	pathErr  error
	dup      bool
	negBytes bool
	emptySHA bool
}

func inspectTradePackArtifactDecl(name string, nbytes int, sha string, seen map[string]bool, canon bool) tradePackArtifactDecl {
	if err := validateTradePackRelPath(name); err != nil {
		return tradePackArtifactDecl{key: name, pathErr: err}
	}
	key := name
	if canon {
		key = canonicalTradePackRel(name)
	}
	if seen[key] {
		return tradePackArtifactDecl{key: key, dup: true}
	}
	seen[key] = true
	return tradePackArtifactDecl{
		key:      key,
		negBytes: nbytes < 0,
		emptySHA: strings.TrimSpace(sha) == "",
	}
}

func tradePackJSONHonestyField(top string, honesty *ReportHonesty, pick func(ReportHonesty) string) string {
	if strings.TrimSpace(top) == "" && honesty != nil {
		return pick(*honesty)
	}
	return top
}

func firstTradePackError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func countTradePackVerifyResults(checks []TradePackVerifyCheck) (passed, failed int) {
	for _, check := range checks {
		if check.OK {
			passed++
			continue
		}
		failed++
	}
	return passed, failed
}
