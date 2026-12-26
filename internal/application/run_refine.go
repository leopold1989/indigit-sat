package application

import (
	"fmt"
	"strings"

	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/arraypoint"
	"github.com/leopold1989/indigit-sat/internal/models/attitude"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
	"github.com/leopold1989/indigit-sat/internal/models/power"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

func joulesStayOutOfWatts(book ledger.Ledger, eclipse battery.Balance) error {
	if err := book.Audit(); err != nil {
		return err
	}
	if err := eclipse.Audit(); err != nil {
		return err
	}
	for _, item := range book.Terms {
		if item.Unit == "J" || item.Role == battery.RoleEclipseJoule {
			return fmt.Errorf("账本含有焦耳项 %s", item.Name)
		}
	}
	marginJ, ok := eclipse.Value("eclipse_energy_margin_j")
	if !ok {
		return fmt.Errorf("缺少地影能量余量")
	}
	if !umath.Finite(marginJ) {
		return fmt.Errorf("地影能量余量不是有限数")
	}
	return nil
}

func domains() ([]DomainLine, error) {
	lines := []DomainLine{
		{Model: "environment", Text: environment.Applicability()},
		{Model: "geometry", Text: geometry.Applicability()},
		{Model: "attitude", Text: attitude.Applicability()},
		{Model: "array_pointing", Text: arraypoint.Applicability()},
		{Model: "power", Text: power.Applicability()},
		{Model: "battery", Text: battery.Applicability()},
		{Model: "thermal", Text: thermal.Applicability()},
	}
	for _, line := range lines {
		if line.Model == "" || strings.Contains(line.Text, "\t") || strings.Contains(line.Text, "\n") {
			return nil, fmt.Errorf("适用域无法打印")
		}
		for _, phrase := range []string{"circular SSO approximation", "no epoch", "assumed nadir_body_axes"} {
			if !strings.Contains(line.Text, phrase) {
				return nil, fmt.Errorf("%s 的适用域缺少 %s", line.Model, phrase)
			}
		}
	}
	return lines, nil
}

type refineSpec struct {
	name, unit               string
	base, fine               float64
	basePresent, finePresent bool
}

func refinementRows(baseN, fineN int, baseEclipse, fineEclipse, generated, fineGenerated, margin, fineMargin float64, nodes, fine thermal.Nodes) ([]RefinementRow, error) {
	specs := []refineSpec{
		{"sampled_eclipse_fraction", "1", baseEclipse, fineEclipse, true, true},
		{"array_generation_w", "W", generated, fineGenerated, true, true},
		{"power_margin_w", "W", margin, fineMargin, true, true},
		{ledger.NameBodyTemperatureLow, "K", nodes.Body.LowK, fine.Body.LowK, nodes.Body.LowPresent, fine.Body.LowPresent},
		{ledger.NameBodyTemperatureHigh, "K", nodes.Body.HighK, fine.Body.HighK, nodes.Body.HighPresent, fine.Body.HighPresent},
		{ledger.NameArrayTemperatureLow, "K", nodes.Array.LowK, fine.Array.LowK, nodes.Array.LowPresent, fine.Array.LowPresent},
		{ledger.NameArrayTemperatureHigh, "K", nodes.Array.HighK, fine.Array.HighK, nodes.Array.HighPresent, fine.Array.HighPresent},
	}
	if nodes.RadiatorNode || fine.RadiatorNode {
		if nodes.RadiatorNode != fine.RadiatorNode {
			return nil, fmt.Errorf("粗样本和细样本的散热节点开关不一致")
		}
		specs = append(specs,
			refineSpec{ledger.NameRadiatorTemperatureLow, "K", nodes.Radiator.LowK, fine.Radiator.LowK, nodes.Radiator.LowPresent, fine.Radiator.LowPresent},
			refineSpec{ledger.NameRadiatorTemperatureHigh, "K", nodes.Radiator.HighK, fine.Radiator.HighK, nodes.Radiator.HighPresent, fine.Radiator.HighPresent},
		)
	}
	rows := make([]RefinementRow, 0, len(specs))
	for _, spec := range specs {
		row, err := refine(spec.name, spec.unit, baseN, fineN, spec.base, spec.fine, spec.basePresent, spec.finePresent)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func refine(name, unit string, baseN, fineN int, base, fine float64, basePresent, finePresent bool) (RefinementRow, error) {
	row := RefinementRow{
		Name:        name,
		Unit:        unit,
		BaseSamples: baseN,
		FineSamples: fineN,
		BasePresent: basePresent,
		FinePresent: finePresent,
	}
	if basePresent {
		if !umath.Finite(base) {
			return RefinementRow{}, fmt.Errorf("%s 的粗样本不是有限数", name)
		}
		row.Base = base
	}
	if finePresent {
		if !umath.Finite(fine) {
			return RefinementRow{}, fmt.Errorf("%s 的细样本不是有限数", name)
		}
		row.Fine = fine
	}
	if basePresent && finePresent {
		delta := fine - base
		if delta < 0 {
			delta = -delta
		}
		if !umath.Finite(delta) {
			return RefinementRow{}, fmt.Errorf("%s 的细化差不是有限数", name)
		}
		row.AbsDelta = delta
		row.DeltaPresent = true
	}
	return row, nil
}

func arrayNodeSamples(samples []thermal.SampleTemperature) []power.ArrayNodeSample {
	out := make([]power.ArrayNodeSample, len(samples))
	for i, sample := range samples {
		out[i] = power.ArrayNodeSample{Kelvin: sample.K, Present: sample.Present}
	}
	return out
}
