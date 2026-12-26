package application

import (
	"math"
	"strings"
	"testing"
)

func TestBatchSchemeRefPrefersIDThenLabelThenUntitled(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")
	if got := batchSchemeRef(BatchSchemeInput{Scheme: scheme, Label: "标签"}); got != "scheme-a" {
		t.Fatalf("有 scheme_id 时应优先 ID，得到 %s", got)
	}
	unnamed := scheme
	unnamed.ID = ""
	if got := batchSchemeRef(BatchSchemeInput{Scheme: unnamed, Label: "晨昏轨"}); got != "晨昏轨" {
		t.Fatalf("无 ID 时应使用标签，得到 %s", got)
	}
	if got := batchSchemeRef(BatchSchemeInput{Scheme: unnamed}); got != "未命名方案" {
		t.Fatalf("无 ID 无标签 = %s", got)
	}

	result, err := Run(scheme, hash)
	if err != nil {
		t.Fatal(err)
	}
	row, err := batchCompareRowFromResult(0, BatchSchemeInput{Scheme: scheme, SourceSHA256: hash, Label: "方案 A"}, result)
	if err != nil {
		t.Fatal(err)
	}
	if row.Label != "方案 A" || row.SchemeID != "scheme-a" {
		t.Fatalf("行标签 = %s %s", row.Label, row.SchemeID)
	}
	if row.AltitudeM == "" || row.BusLoadW == "" || row.PowerMarginW == "" {
		t.Fatalf("发表量缺失: %+v", row)
	}

	emptyLabel, err := batchCompareRowFromResult(1, BatchSchemeInput{Scheme: scheme, SourceSHA256: hash}, result)
	if err != nil {
		t.Fatal(err)
	}
	if emptyLabel.Label != "scheme-a" {
		t.Fatalf("空标签应回退到 scheme_id，得到 %s", emptyLabel.Label)
	}

	missingAlt := result
	missingAlt.Values = nil
	if _, err := batchCompareRowFromResult(0, BatchSchemeInput{Scheme: scheme, SourceSHA256: hash}, missingAlt); err == nil || !strings.Contains(err.Error(), "orbit_altitude_m") {
		t.Fatalf("缺少高度应拒绝: %v", err)
	}
	missingLTAN := result
	filtered := missingLTAN.Values[:0]
	for _, item := range result.Values {
		if item.Name != "nodal_local_time_h" {
			filtered = append(filtered, item)
		}
	}
	missingLTAN.Values = filtered
	if _, err := batchCompareRowFromResult(0, BatchSchemeInput{Scheme: scheme, SourceSHA256: hash}, missingLTAN); err == nil || !strings.Contains(err.Error(), "nodal_local_time_h") {
		t.Fatalf("缺少 LTAN 应拒绝: %v", err)
	}

	nanMargin := result
	nanMargin.Values = append([]Marked(nil), result.Values...)
	for i := range nanMargin.Values {
		if nanMargin.Values[i].Name == "power_margin_w" {
			nanMargin.Values[i].Value = math.NaN()
		}
	}
	if _, err := extractPublishedRunQuantities(nanMargin); err == nil || !strings.Contains(err.Error(), "不是有限数") {
		t.Fatalf("非有限功率裕度应拒绝: %v", err)
	}
	if publishedEclipseVerdict(Result{}) != reportMissing {
		t.Fatal("空地影结论应写成 missing")
	}
	if _, err := publishedLedger(result.Ledger, "missing_term"); err == nil {
		t.Fatal("缺少账本项应拒绝")
	}
}

func TestRunBatchCompareKeepsOrderHonestyAndRejectsShortHash(t *testing.T) {
	a, hashA := load(t, "../../configs/schemes/scheme-a.json")
	b, hashB := load(t, "../../configs/schemes/scheme-b.json")
	report, err := RunBatchCompare([]BatchSchemeInput{
		{Scheme: b, SourceSHA256: hashB, Label: "方案 B"},
		{Scheme: a, SourceSHA256: hashA},
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.SchemeCount != 2 || report.Rows[0].SchemeID != "scheme-b" || report.Rows[1].SchemeID != "scheme-a" {
		t.Fatalf("顺序 = %+v", report.Rows)
	}
	if report.OutputMarking != "simulated" || report.ScientificStatus != "unverified" {
		t.Fatalf("标记 = %s %s", report.OutputMarking, report.ScientificStatus)
	}
	if report.Honesty.SatReq007 != "not_satisfied" || report.Honesty.StageF != "not_met" {
		t.Fatalf("阶段边界 = %#v", report.Honesty)
	}
	if _, err := RunBatchCompare([]BatchSchemeInput{
		{Scheme: a, SourceSHA256: "short"},
		{Scheme: b, SourceSHA256: hashB},
	}); err == nil {
		t.Fatal("短哈希应拒绝")
	}
	if _, err := RunBatchCompareWithPorts([]BatchSchemeInput{
		{Scheme: a, SourceSHA256: hashA},
		{Scheme: b, SourceSHA256: hashB},
	}, Ports{}); err == nil {
		t.Fatal("空端口应拒绝")
	}
}
