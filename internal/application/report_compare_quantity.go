package application

import "strconv"

func quantityFromRow(row Row) ReportQuantity {
	return publishedQuantity(row.Name, row.Unit, row.Marking, row.APresent, row.A, row.BPresent, row.B, row.DiffPresent, row.Diff)
}

func quantityFromLedger(row LedgerRow) ReportQuantity {
	return publishedQuantity(row.Name, row.Unit, row.Marking, row.APresent, row.A, row.BPresent, row.B, row.DiffPresent, row.Diff)
}

func quantityFromEclipse(row EclipseRow) ReportQuantity {
	return publishedQuantity(row.Name, row.Unit, row.Marking, row.APresent, row.A, row.BPresent, row.B, row.DiffPresent, row.Diff)
}

func publishedQuantity(name, unit, marking string, aPresent bool, a float64, bPresent bool, b float64, diffPresent bool, diff float64) ReportQuantity {
	return ReportQuantity{
		Name:       name,
		Unit:       unit,
		Marking:    marking,
		SchemeA:    cell(aPresent, a),
		SchemeB:    cell(bPresent, b),
		Difference: cell(diffPresent, diff),
		Direction:  directionFromPublishedDiff(diffPresent, diff),
	}
}

// directionFromPublishedDiff 只读取已经发表的差值符号。
// 差值缺失时方向也是 missing。差值为 0 时写成 unchanged。
func directionFromPublishedDiff(diffPresent bool, diff float64) string {
	if !diffPresent {
		return DirectionMissing
	}
	switch {
	case diff > 0:
		return DirectionIncrease
	case diff < 0:
		return DirectionDecrease
	default:
		return DirectionUnchanged
	}
}

func leafCell(leaves map[string]string, path string) string {
	value, ok := leaves[path]
	if !ok || value == "" {
		return reportMissing
	}
	if n, err := strconv.ParseFloat(value, 64); err == nil {
		return cell(true, n)
	}
	return value
}
