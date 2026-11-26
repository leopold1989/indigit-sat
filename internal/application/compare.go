package application

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

const (
	ClassNone         = "none"
	ClassSingleFactor = "single_factor"
	ClassScheme       = "scheme"
)

// Row 是方案 B 减去方案 A。两个值缺一则差值缺失。
type Row struct {
	Name        string
	Unit        string
	Marking     string
	A           float64
	B           float64
	Diff        float64
	APresent    bool
	BPresent    bool
	DiffPresent bool
}

// Comparison 是两个已运行方案的差值。Class 不是科学结论。
type Comparison struct {
	Class        string
	SingleFactor string
	Changed      []string
	Rows         []Row
	Auxiliary    []Row
	Notes        []string
	A            Result
	B            Result
}

// Compare 列出物理输入差，并按 SAT-REQ-005 区分单因素和方案差值。
// 方案编号、名称和说明文字不参与这个区分。
func Compare(aScheme core.Scheme, a Result, bScheme core.Scheme, b Result) (Comparison, error) {
	changed, err := changedInputs(aScheme, bScheme)
	if err != nil {
		return Comparison{}, err
	}
	class, factor := classify(changed)
	rows, err := zipRows(a.Values, b.Values)
	if err != nil {
		return Comparison{}, err
	}
	aux, err := zipRows(a.Auxiliary, b.Auxiliary)
	if err != nil {
		return Comparison{}, err
	}
	return Comparison{
		Class:        class,
		SingleFactor: factor,
		Changed:      changed,
		Rows:         rows,
		Auxiliary:    aux,
		Notes:        compareNotes(class, changed, a.Notes, b.Notes),
		A:            a,
		B:            b,
	}, nil
}

func classify(changed []string) (string, string) {
	if len(changed) == 0 {
		return ClassNone, ""
	}
	if len(changed) == 1 && tradeInput(changed[0]) {
		return ClassSingleFactor, changed[0]
	}
	return ClassScheme, ""
}

func tradeInput(path string) bool {
	return path == "orbit.altitude_m.value" || path == "orbit.nodal_local_time_h.value"
}

func compareNotes(class string, changed, aNotes, bNotes []string) []string {
	alt, node := false, false
	for _, path := range changed {
		switch path {
		case "orbit.altitude_m.value":
			alt = true
		case "orbit.nodal_local_time_h.value":
			node = true
		}
	}
	var notes []string
	switch {
	case class == ClassNone:
		notes = append(notes, "没有可比较的物理输入差。")
	case class == ClassSingleFactor:
		notes = append(notes, "仅有一项授权对照量发生变化，其余物理输入相同。这仍是未验证估算。")
	case alt && node && len(changed) == 2:
		notes = append(notes, "高度与升交点地方时 LTAN 同时变化。差值是方案差值，不是单因素结论。")
	case alt && node:
		notes = append(notes, "高度与升交点地方时 LTAN 同时变化，并且还有其他输入变化。差值是方案差值，不是单因素结论。")
	default:
		notes = append(notes, "输入变化不只有一项轨道高度或升交点地方时 LTAN。差值作为方案差值。")
	}
	for _, note := range aNotes {
		notes = append(notes, "scheme_a: "+note)
	}
	for _, note := range bNotes {
		notes = append(notes, "scheme_b: "+note)
	}
	return notes
}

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
	out := map[string]string{}
	flatten("", value, out)
	return out, nil
}

func flatten(prefix string, value any, out map[string]string) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			next := key
			if prefix != "" {
				next = prefix + "." + key
			}
			flatten(next, child, out)
		}
	case []any:
		for i, child := range typed {
			flatten(prefix+"["+strconv.Itoa(i)+"]", child, out)
		}
	case float64:
		out[prefix] = strconv.FormatFloat(typed, 'g', -1, 64)
	case string:
		out[prefix] = typed
	case bool:
		out[prefix] = strconv.FormatBool(typed)
	case nil:
		out[prefix] = "null"
	default:
		out[prefix] = fmt.Sprint(typed)
	}
}

func zipRows(a, b []Marked) ([]Row, error) {
	if len(a) != len(b) {
		return nil, fmt.Errorf("两个方案的输出行数不同")
	}
	rows := make([]Row, len(a))
	for i := range a {
		if a[i].Name != b[i].Name || a[i].Unit != b[i].Unit {
			return nil, fmt.Errorf("输出行不一致: %s 与 %s", a[i].Name, b[i].Name)
		}
		marking := a[i].Marking
		if a[i].Marking != b[i].Marking {
			marking = "a:" + a[i].Marking + ",b:" + b[i].Marking
		}
		row := Row{
			Name:     a[i].Name,
			Unit:     a[i].Unit,
			Marking:  marking,
			A:        a[i].Value,
			B:        b[i].Value,
			APresent: a[i].Present,
			BPresent: b[i].Present,
		}
		if a[i].Present && b[i].Present {
			row.Diff = b[i].Value - a[i].Value
			row.DiffPresent = true
		}
		rows[i] = row
	}
	return rows, nil
}
