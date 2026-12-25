package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCompareReportJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"compare-report",
		"--a", "../../configs/schemes/scheme-a.json",
		"--b", "../../configs/schemes/scheme-b.json",
		"--format", "json",
	})
}

func TestSweepAltitudeCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"sweep",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--param", "altitude_m",
		"--from", "500000",
		"--to", "600000",
		"--step", "50000",
		"--format", "csv",
	})
}

func TestDoctorMarkdownDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
	})
}

func TestDoctorJSONDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"doctor",
		"--root", "../..",
		"--format", "json",
	})
}

func TestBatchCompareCSVDeterministicE2E(t *testing.T) {
	assertDeterministicCLI(t, []string{
		"batch-compare",
		"--scheme", "../../configs/schemes/scheme-a.json",
		"--scheme", "../../configs/schemes/scheme-b.json",
		"--scheme", "../../configs/schemes/scheme-6u-dd.json",
		"--scheme", "../../configs/schemes/scheme-6u-am.json",
		"--format", "csv",
	})
}

func assertDeterministicCLI(t *testing.T, args []string) {
	t.Helper()
	firstOut, firstErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &firstOut, &firstErr); code != 0 {
		t.Fatalf("第一次 exit %d\n%s", code, firstErr.String())
	}
	if firstErr.Len() != 0 {
		t.Fatalf("第一次 stderr = %s", firstErr.String())
	}

	secondOut, secondErr := bytes.Buffer{}, bytes.Buffer{}
	if code := Execute(args, &secondOut, &secondErr); code != 0 {
		t.Fatalf("第二次 exit %d\n%s", code, secondErr.String())
	}
	if secondErr.Len() != 0 {
		t.Fatalf("第二次 stderr = %s", secondErr.String())
	}

	if !bytes.Equal(firstOut.Bytes(), secondOut.Bytes()) {
		t.Fatal("两次 stdout 不是逐字节一致")
	}

	text := firstOut.String()
	for _, want := range []string{"simulated", "unverified", "not_satisfied", "not_met"} {
		if !strings.Contains(text, want) {
			t.Fatalf("输出缺少 %q\n%s", want, text)
		}
	}
}
