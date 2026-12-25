package application

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestBatchCompareSourcesFourPresetsMatchFiles(t *testing.T) {
	inputs := loadBatchInputs(t,
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-b.json",
		"../../configs/schemes/scheme-6u-dd.json",
		"../../configs/schemes/scheme-6u-am.json",
	)
	want, err := RunBatchCompare(inputs)
	if err != nil {
		t.Fatal(err)
	}

	got, err := BatchCompareSources([]BatchCompareSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-b"},
		{Preset: "scheme-6u-dd"},
		{Preset: "scheme-6u-am"},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertBatchCompareReportEqual(t, want, got)
	assertBatchCompareHonesty(t, got)
	if got.Rows[0].FrozenIdentity != "sha256:"+schemeAIdentity {
		t.Fatalf("方案 A 冻结身份 = %s", got.Rows[0].FrozenIdentity)
	}
	if got.Rows[1].FrozenIdentity != "sha256:"+schemeBIdentity {
		t.Fatalf("方案 B 冻结身份 = %s", got.Rows[1].FrozenIdentity)
	}
	if got.Rows[1].ArrayTemperatureEnvelopeLowK != "missing" {
		t.Fatalf("方案 B 帆板低值应保持 missing，得到 %s", got.Rows[1].ArrayTemperatureEnvelopeLowK)
	}

	fromFiles, err := BatchCompareSources([]BatchCompareSource{
		{Path: "../../configs/schemes/scheme-a.json"},
		{Path: "../../configs/schemes/scheme-b.json"},
		{Path: "../../configs/schemes/scheme-6u-dd.json"},
		{Path: "../../configs/schemes/scheme-6u-am.json"},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertBatchCompareReportEqual(t, want, fromFiles)
}

func TestBatchCompareSourcesPreservesMixedOrder(t *testing.T) {
	got, err := BatchCompareSources([]BatchCompareSource{
		{Preset: "scheme-b"},
		{Path: "../../configs/schemes/scheme-a.json"},
		{Preset: "scheme-6u-am"},
		{Path: "../../configs/schemes/scheme-6u-dd.json"},
	})
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{"scheme-b", "scheme-a", "scheme-6u-am", "scheme-6u-dd"}
	if got.SchemeCount != len(wantIDs) {
		t.Fatalf("方案数 = %d", got.SchemeCount)
	}
	for i, id := range wantIDs {
		if got.Rows[i].SchemeID != id {
			t.Fatalf("第 %d 行方案编号 = %s，期望 %s", i, got.Rows[i].SchemeID, id)
		}
		if got.Rows[i].Index != i {
			t.Fatalf("第 %d 行 index = %d", i, got.Rows[i].Index)
		}
	}

	fileOrder, err := RunBatchCompare(loadBatchInputs(t,
		"../../configs/schemes/scheme-b.json",
		"../../configs/schemes/scheme-a.json",
		"../../configs/schemes/scheme-6u-am.json",
		"../../configs/schemes/scheme-6u-dd.json",
	))
	if err != nil {
		t.Fatal(err)
	}
	assertBatchCompareReportEqual(t, fileOrder, got)
}

func TestBatchCompareSourcesPresetIndependentOfWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	report, err := BatchCompareSources([]BatchCompareSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-6u-dd"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.Rows[0].SchemeID != "scheme-a" || report.Rows[1].SchemeID != "scheme-6u-dd" {
		t.Fatalf("工作目录变化后 scheme_id = %s / %s", report.Rows[0].SchemeID, report.Rows[1].SchemeID)
	}
	if report.Rows[0].FrozenIdentity != "sha256:"+schemeAIdentity {
		t.Fatalf("工作目录变化后方案 A 冻结身份 = %s", report.Rows[0].FrozenIdentity)
	}
	assertBatchCompareHonesty(t, report)
}

func TestBatchCompareSourcesRejectsUnknownExclusiveAndCount(t *testing.T) {
	if report, err := BatchCompareSources([]BatchCompareSource{
		{Preset: "scheme-unknown"},
		{Preset: "scheme-a"},
	}); err == nil {
		t.Fatal("未知预设应拒绝")
	} else {
		assertZeroBatchCompareReport(t, report)
	}
	if report, err := BatchCompareSources([]BatchCompareSource{
		{Path: "../../configs/schemes/scheme-a.json", Preset: "scheme-a"},
		{Preset: "scheme-b"},
	}); err == nil {
		t.Fatal("同时给出路径与预设应拒绝")
	} else {
		assertZeroBatchCompareReport(t, report)
	}
	if report, err := BatchCompareSources([]BatchCompareSource{
		{},
		{Preset: "scheme-b"},
	}); err == nil {
		t.Fatal("缺省来源应拒绝")
	} else {
		assertZeroBatchCompareReport(t, report)
	}
	if report, err := BatchCompareSources([]BatchCompareSource{
		{Preset: "a"},
		{Preset: "scheme-b"},
	}); err == nil {
		t.Fatal("不带 scheme- 前缀的别名应拒绝")
	} else {
		assertZeroBatchCompareReport(t, report)
	}
	if report, err := BatchCompareSources([]BatchCompareSource{
		{Preset: "scheme-a"},
	}); err == nil || !strings.Contains(err.Error(), "至少需要两份方案") {
		t.Fatalf("不足两份应拒绝: %v", err)
	} else {
		assertZeroBatchCompareReport(t, report)
	}

	tooMany := make([]BatchCompareSource, 0, MaxBatchCompareSchemes+1)
	for i := 0; i < MaxBatchCompareSchemes+1; i++ {
		tooMany = append(tooMany, BatchCompareSource{Preset: "scheme-a"})
	}
	if report, err := BatchCompareSources(tooMany); err == nil || !strings.Contains(err.Error(), "超过上限") {
		t.Fatalf("超过上限应拒绝: %v", err)
	} else {
		assertZeroBatchCompareReport(t, report)
	}

	if report, err := BatchCompareSources([]BatchCompareSource{
		{Preset: "scheme-a"},
		{Path: "../../configs/schemes/missing-scheme.json"},
	}); err == nil {
		t.Fatal("第二份方案失败时应中止")
	} else {
		assertZeroBatchCompareReport(t, report)
	}
}

func TestBatchCompareSourcesWithPortsParityAndEmpty(t *testing.T) {
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	sources := []BatchCompareSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-b"},
	}
	want, err := BatchCompareSources(sources)
	if err != nil {
		t.Fatal(err)
	}
	got, err := BatchCompareSourcesWithPorts(sources, ports)
	if err != nil {
		t.Fatal(err)
	}
	assertBatchCompareReportEqual(t, want, got)

	if report, err := BatchCompareSourcesWithPorts(sources, Ports{}); err == nil {
		t.Fatal("空端口应拒绝")
	} else {
		assertZeroBatchCompareReport(t, report)
	}
}

func TestBatchCompareSourcesConcurrentStayByteIdentical(t *testing.T) {
	sources := []BatchCompareSource{
		{Preset: "scheme-a"},
		{Preset: "scheme-b"},
		{Preset: "scheme-6u-dd"},
		{Preset: "scheme-6u-am"},
	}
	want, err := BatchCompareSources(sources)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := FormatBatchCompareReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 8
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			report, err := BatchCompareSources(sources)
			if err != nil {
				errCh <- err
				return
			}
			js, err := FormatBatchCompareReportJSON(report)
			if err != nil {
				errCh <- err
				return
			}
			if js != wantJSON {
				errCh <- fmt.Errorf("并发 BatchCompareSources 输出与基线不一致")
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

func assertBatchCompareReportEqual(t *testing.T, want, got BatchCompareReport) {
	t.Helper()
	wantJSON, err := FormatBatchCompareReportJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := FormatBatchCompareReportJSON(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantJSON != gotJSON {
		t.Fatal("权衡 JSON 不一致")
	}
	wantMD := FormatBatchCompareReportMarkdown(want)
	gotMD := FormatBatchCompareReportMarkdown(got)
	if wantMD != gotMD {
		t.Fatal("权衡 Markdown 不一致")
	}
	wantCSV, err := FormatBatchCompareReportCSV(want)
	if err != nil {
		t.Fatal(err)
	}
	gotCSV, err := FormatBatchCompareReportCSV(got)
	if err != nil {
		t.Fatal(err)
	}
	if wantCSV != gotCSV {
		t.Fatal("权衡 CSV 不一致")
	}
}

func assertBatchCompareHonesty(t *testing.T, report BatchCompareReport) {
	t.Helper()
	if report.OutputMarking != "simulated" || report.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %s / %s", report.OutputMarking, report.ScientificStatus)
	}
	if report.Honesty.SatReq007 != SatReq007NotSatisfied || report.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段门 = %s / %s", report.Honesty.SatReq007, report.Honesty.StageF)
	}
	md := FormatBatchCompareReportMarkdown(report)
	for _, want := range []string{"simulated", "unverified", "SAT-REQ-007: not_satisfied", "Stage F: not_met", "不排名"} {
		if !strings.Contains(md, want) {
			t.Fatalf("权衡 markdown 缺少 %q\n%s", want, md)
		}
	}
}
