package application

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func changedInputs(a, b core.Scheme) ([]string, error) {
	left, err := leaves(a)
	if err != nil {
		return nil, err
	}
	right, err := leaves(b)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var changed []string
	for key, value := range left {
		if ignoreInput(key) {
			continue
		}
		if right[key] != value {
			changed = append(changed, key)
			seen[key] = true
		}
	}
	for key := range right {
		if ignoreInput(key) || seen[key] {
			continue
		}
		if _, ok := left[key]; !ok {
			changed = append(changed, key)
		}
	}
	sort.Strings(changed)
	return changed, nil
}

func ignoreInput(path string) bool {
	return path == "id" || path == "name" || path == "note" || strings.HasSuffix(path, ".note")
}

func leaves(s core.Scheme) (map[string]string, error) {
	raw, err := core.Canonical(s)
	if err != nil {
		return nil, err
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	out := make(map[string]string, 128)
	flatten("", value, out)
	return out, nil
}

func flatten(prefix string, value any, out map[string]string) {
	path := make([]byte, 0, 128)
	path = append(path, prefix...)
	flattenPath(path, value, out)
}

func flattenPath(path []byte, value any, out map[string]string) []byte {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			n := len(path)
			if n > 0 {
				path = append(path, '.')
			}
			path = append(path, key...)
			path = flattenPath(path, child, out)
			path = path[:n]
		}
	case []any:
		for i, child := range typed {
			n := len(path)
			path = append(path, '[')
			path = strconv.AppendInt(path, int64(i), 10)
			path = append(path, ']')
			path = flattenPath(path, child, out)
			path = path[:n]
		}
	case float64:
		out[string(path)] = strconv.FormatFloat(typed, 'g', -1, 64)
	case string:
		out[string(path)] = typed
	case bool:
		out[string(path)] = strconv.FormatBool(typed)
	case nil:
		out[string(path)] = "null"
	default:
		out[string(path)] = fmt.Sprint(typed)
	}
	return path
}
