package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/models/battery"
)

func zipEclipse(a, b []battery.Term) ([]EclipseRow, error) {
	if len(a) == 0 || len(a) != len(b) {
		return nil, fmt.Errorf("两个方案的地影能量行数不同")
	}
	rows := make([]EclipseRow, len(a))
	for i := range a {
		if a[i].Name != b[i].Name || a[i].Unit != b[i].Unit || a[i].Role != b[i].Role || a[i].Sign != b[i].Sign || a[i].Owner != b[i].Owner {
			return nil, fmt.Errorf("地影能量行不一致: %s 与 %s", a[i].Name, b[i].Name)
		}
		if a[i].Unit != "J" || a[i].Role != battery.RoleEclipseJoule || a[i].Sign != battery.SignNotInPowerTotal || a[i].Name == "power_margin_w" {
			return nil, fmt.Errorf("地影能量行 %s 进入了瓦特合计", a[i].Name)
		}
		marking := a[i].Marking
		if a[i].Marking != b[i].Marking {
			marking = "a:" + a[i].Marking + ",b:" + b[i].Marking
		}
		row := EclipseRow{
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
