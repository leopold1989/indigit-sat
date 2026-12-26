package application

import (
	"math"
	"strings"
	"testing"
)

func TestCompareRejectsBrokenSampleGridLedgerAndEmptyPorts(t *testing.T) {
	aScheme, aHash := load(t, "../../configs/schemes/scheme-a.json")
	bScheme, bHash := load(t, "../../configs/schemes/scheme-b.json")
	a, err := Run(aScheme, aHash)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Run(bScheme, bHash)
	if err != nil {
		t.Fatal(err)
	}

	emptyTimes := a
	emptyTimes.SampleTimes = nil
	if err := sameSampleGrid(emptyTimes, b); err == nil || !strings.Contains(err.Error(), "共享采样时刻") {
		t.Fatalf("空采样时刻应拒绝: %v", err)
	}
	hashDrift := b
	hashDrift.SampleTimesSHA256 = "deadbeef"
	if err := sameSampleGrid(a, hashDrift); err == nil || !strings.Contains(err.Error(), "共享采样时刻") {
		t.Fatalf("采样哈希不一致应拒绝: %v", err)
	}
	refineDrift := b
	refineDrift.RefinementSamples = a.RefinementSamples + 1
	if err := sameSampleGrid(a, refineDrift); err == nil || !strings.Contains(err.Error(), "时间细化样本不一致") {
		t.Fatalf("细化样本不一致应拒绝: %v", err)
	}
	missingRefine := b
	missingRefine.Refinement = nil
	if err := sameSampleGrid(a, missingRefine); err == nil || !strings.Contains(err.Error(), "缺少时间细化证据") {
		t.Fatalf("缺少细化证据应拒绝: %v", err)
	}

	brokenLedger := a
	brokenLedger.Ledger.Terms = nil
	if _, err := Compare(aScheme, brokenLedger, bScheme, b); err == nil {
		t.Fatal("空账本应拒绝对照")
	}
	brokenVerdict := a
	brokenVerdict.Eclipse.Verdict = "unknown"
	if _, err := Compare(aScheme, brokenVerdict, bScheme, b); err == nil {
		t.Fatal("未知地影结论应拒绝对照")
	}
	domainDrift := b
	domainDrift.Domains = append([]DomainLine(nil), b.Domains...)
	if len(domainDrift.Domains) > 0 {
		domainDrift.Domains[0].Text = "drift"
	}
	if _, err := Compare(aScheme, a, bScheme, domainDrift); err == nil || !strings.Contains(err.Error(), "适用域不一致") {
		t.Fatalf("适用域漂移应拒绝: %v", err)
	}

	if _, err := CompareWithPorts(aScheme, aHash, bScheme, bHash, Ports{}); err == nil {
		t.Fatal("空端口应拒绝对照")
	}
	badB := bScheme
	badB.Orbit.AltitudeM.Value = 0
	if _, err := CompareWithPorts(aScheme, aHash, badB, bHash, mustDefaultPorts(t)); err == nil {
		t.Fatal("对照侧高度为 0 应拒绝")
	}

	if sameDomains(nil, a.Domains) {
		t.Fatal("空适用域不应视为相同")
	}
	if _, err := CanonicalSource(aScheme); err != nil {
		t.Fatal(err)
	}
	brokenIdentity := aScheme
	brokenIdentity.Orbit.AltitudeM.Value = math.NaN()
	if _, err := CanonicalSource(brokenIdentity); err == nil {
		t.Fatal("非有限高度不应算出规范哈希")
	}
}

func mustDefaultPorts(t *testing.T) Ports {
	t.Helper()
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	return ports
}
