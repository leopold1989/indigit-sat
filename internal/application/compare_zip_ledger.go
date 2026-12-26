package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func zipLedger(a, b []ledger.Term) ([]LedgerRow, error) {
	if len(a) == 0 && len(b) == 0 {
		return nil, fmt.Errorf("两个方案的账本行数不同")
	}
	if !sameLedgerNames(a, b) {
		return zipLedgerAligned(a, b)
	}
	rows := make([]LedgerRow, len(a))
	for i := range a {
		if a[i].Name != b[i].Name || a[i].Unit != b[i].Unit || a[i].Role != b[i].Role || a[i].Sign != b[i].Sign || a[i].Owner != b[i].Owner {
			return nil, fmt.Errorf("账本行不一致: %s 与 %s", a[i].Name, b[i].Name)
		}
		marking := a[i].Marking
		if a[i].Marking != b[i].Marking {
			marking = "a:" + a[i].Marking + ",b:" + b[i].Marking
		}
		row := LedgerRow{
			Name:     a[i].Name,
			Unit:     a[i].Unit,
			Role:     a[i].Role,
			Sign:     a[i].Sign,
			Owner:    a[i].Owner,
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

func sameLedgerNames(a, b []ledger.Term) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name {
			return false
		}
	}
	return true
}

func zipLedgerAligned(a, b []ledger.Term) ([]LedgerRow, error) {
	index := map[string]ledger.Term{}
	for _, item := range b {
		index[item.Name] = item
	}
	used := map[string]bool{}
	rows := make([]LedgerRow, 0, len(a)+2)
	appendPair := func(left, right ledger.Term) error {
		if left.Unit != right.Unit || left.Role != right.Role || left.Sign != right.Sign || left.Owner != right.Owner {
			return fmt.Errorf("账本行不一致: %s 与 %s", left.Name, right.Name)
		}
		rows = append(rows, ledgerRow(left, right))
		return nil
	}
	for _, item := range a {
		used[item.Name] = true
		other, ok := index[item.Name]
		if !ok {
			if !radiatorTemperatureName(item.Name) {
				return nil, fmt.Errorf("账本行不一致: %s 只在一侧", item.Name)
			}
			blank := item
			blank.Present = false
			blank.Value = 0
			if err := appendPair(item, blank); err != nil {
				return nil, err
			}
			continue
		}
		if err := appendPair(item, other); err != nil {
			return nil, err
		}
	}
	for _, item := range b {
		if used[item.Name] {
			continue
		}
		if !radiatorTemperatureName(item.Name) {
			return nil, fmt.Errorf("账本行不一致: %s 只在一侧", item.Name)
		}
		blank := item
		blank.Present = false
		blank.Value = 0
		if err := appendPair(blank, item); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func ledgerRow(a, b ledger.Term) LedgerRow {
	marking := a.Marking
	if a.Marking != b.Marking {
		marking = "a:" + a.Marking + ",b:" + b.Marking
	}
	row := LedgerRow{
		Name:     a.Name,
		Unit:     a.Unit,
		Role:     a.Role,
		Sign:     a.Sign,
		Owner:    a.Owner,
		Marking:  marking,
		A:        a.Value,
		B:        b.Value,
		APresent: a.Present,
		BPresent: b.Present,
	}
	if a.Present && b.Present {
		row.Diff = b.Value - a.Value
		row.DiffPresent = true
	}
	return row
}
