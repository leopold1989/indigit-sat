package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestRound68WriteInitSchemeRejectsUnstatableParentAndPublishGates(t *testing.T) {
	result, err := GenerateInitScheme(InitSchemeRequest{From: "scheme-a"})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(blocker, "scheme.json")
	if err := WriteInitScheme(blocked, false, result); err == nil || !strings.Contains(err.Error(), "无法检查目标路径") {
		t.Fatalf("父路径是文件时应拒绝检查目标: %v", err)
	}
	if _, err := os.Stat(blocked); err == nil {
		t.Fatal("检查失败后不应留下方案文件")
	}

	pack, err := GenerateInitTradePack(InitTradePackRequest{From: "default-sso"})
	if err != nil {
		t.Fatal(err)
	}
	packBlocked := filepath.Join(blocker, "pack.json")
	if err := WriteInitTradePack(packBlocked, false, pack); err == nil || !strings.Contains(err.Error(), "无法检查目标路径") {
		t.Fatalf("资料包父路径是文件时应拒绝检查目标: %v", err)
	}

	unpoweredScheme, unpoweredHash := load(t, "../../configs/schemes/scheme-b.json")
	unpowered, err := CompareAnalysisCase(unpoweredScheme, unpoweredHash, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}
	derived, _, err := ApplyAnalysisCase(unpoweredScheme, CaseUnpowered)
	if err != nil {
		t.Fatal(err)
	}

	warm := cloneComparisonRows(unpowered)
	zeroComparisonDiff(&warm, ledger.BodyTemperatureNames())
	if err := requireUnpowered(unpoweredScheme, derived, warm); err == nil || !strings.Contains(err.Error(), "降低至少 1 K") {
		t.Fatalf("本体温度未下降 1 K 应拒绝整轨断电: %v", err)
	}

	missing := cloneComparisonRows(unpowered)
	dropComparisonName(&missing, ledger.NameArrayTemperatureLow)
	if err := requireUnpowered(unpoweredScheme, derived, missing); err == nil || !strings.Contains(err.Error(), "缺少") {
		t.Fatalf("缺少帆板温度应拒绝整轨断电: %v", err)
	}

	moved := cloneComparisonRows(unpowered)
	shiftComparisonDiff(&moved, ledger.NameArrayTemperatureLow, 2)
	markComparisonPresent(&moved, ledger.NameArrayTemperatureLow)
	if err := requireUnpowered(unpoweredScheme, derived, moved); err == nil || !strings.Contains(err.Error(), "不应改动") {
		t.Fatalf("帆板温度被改动应拒绝整轨断电: %v", err)
	}
}

func cloneComparisonRows(cmp Comparison) Comparison {
	out := cmp
	out.Rows = append([]Row(nil), cmp.Rows...)
	out.Auxiliary = append([]Row(nil), cmp.Auxiliary...)
	out.Ledger = append([]LedgerRow(nil), cmp.Ledger...)
	out.Eclipse = append([]EclipseRow(nil), cmp.Eclipse...)
	return out
}

func zeroComparisonDiff(cmp *Comparison, names []string) {
	want := map[string]bool{}
	for _, name := range names {
		want[name] = true
	}
	for i := range cmp.Rows {
		if want[cmp.Rows[i].Name] {
			cmp.Rows[i].Diff = 0
			cmp.Rows[i].DiffPresent = true
		}
	}
	for i := range cmp.Auxiliary {
		if want[cmp.Auxiliary[i].Name] {
			cmp.Auxiliary[i].Diff = 0
			cmp.Auxiliary[i].DiffPresent = true
		}
	}
	for i := range cmp.Ledger {
		if want[cmp.Ledger[i].Name] {
			cmp.Ledger[i].Diff = 0
			cmp.Ledger[i].DiffPresent = true
		}
	}
}

func shiftComparisonDiff(cmp *Comparison, name string, diff float64) {
	for i := range cmp.Rows {
		if cmp.Rows[i].Name == name {
			cmp.Rows[i].Diff = diff
			cmp.Rows[i].DiffPresent = true
		}
	}
	for i := range cmp.Auxiliary {
		if cmp.Auxiliary[i].Name == name {
			cmp.Auxiliary[i].Diff = diff
			cmp.Auxiliary[i].DiffPresent = true
		}
	}
	for i := range cmp.Ledger {
		if cmp.Ledger[i].Name == name {
			cmp.Ledger[i].Diff = diff
			cmp.Ledger[i].DiffPresent = true
		}
	}
}

func markComparisonPresent(cmp *Comparison, name string) {
	for i := range cmp.Rows {
		if cmp.Rows[i].Name == name {
			cmp.Rows[i].APresent = true
			cmp.Rows[i].BPresent = true
		}
	}
	for i := range cmp.Auxiliary {
		if cmp.Auxiliary[i].Name == name {
			cmp.Auxiliary[i].APresent = true
			cmp.Auxiliary[i].BPresent = true
		}
	}
	for i := range cmp.Ledger {
		if cmp.Ledger[i].Name == name {
			cmp.Ledger[i].APresent = true
			cmp.Ledger[i].BPresent = true
		}
	}
}

func dropComparisonName(cmp *Comparison, name string) {
	cmp.Rows = dropNamedRows(cmp.Rows, name)
	cmp.Auxiliary = dropNamedRows(cmp.Auxiliary, name)
	cmp.Ledger = dropNamedLedger(cmp.Ledger, name)
	cmp.Eclipse = dropNamedEclipse(cmp.Eclipse, name)
}

func dropNamedLedger(rows []LedgerRow, name string) []LedgerRow {
	out := make([]LedgerRow, 0, len(rows))
	for _, row := range rows {
		if row.Name != name {
			out = append(out, row)
		}
	}
	return out
}

func dropNamedRows(rows []Row, name string) []Row {
	out := make([]Row, 0, len(rows))
	for _, row := range rows {
		if row.Name != name {
			out = append(out, row)
		}
	}
	return out
}

func dropNamedEclipse(rows []EclipseRow, name string) []EclipseRow {
	out := make([]EclipseRow, 0, len(rows))
	for _, row := range rows {
		if row.Name != name {
			out = append(out, row)
		}
	}
	return out
}
