package application

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestRound68CompareRejectsBrokenBSideAuditsAndMismatchedRows(t *testing.T) {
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

	brokenBLedger := b
	brokenBLedger.Ledger.Terms = nil
	if _, err := Compare(aScheme, a, bScheme, brokenBLedger); err == nil {
		t.Fatal("对照侧空账本应拒绝")
	}

	brokenBEclipse := b
	brokenBEclipse.Eclipse.Terms = nil
	if _, err := Compare(aScheme, a, bScheme, brokenBEclipse); err == nil {
		t.Fatal("对照侧空地影账应拒绝")
	}

	nanScheme := aScheme
	nanScheme.Orbit.AltitudeM.Value = math.NaN()
	if _, err := Compare(nanScheme, a, bScheme, b); err == nil {
		t.Fatal("非有限高度不应列出输入差")
	}

	renamed := b
	renamed.Values = append([]Marked(nil), b.Values...)
	renamed.Values[0].Name = "not_a_published_row"
	if _, err := Compare(aScheme, a, bScheme, renamed); err == nil || !strings.Contains(err.Error(), "输出行不一致") {
		t.Fatalf("改名后的对照行应拒绝: %v", err)
	}

	unitDrift := b
	unitDrift.Values = append([]Marked(nil), b.Values...)
	unitDrift.Values[0].Unit = "km"
	if _, err := Compare(aScheme, a, bScheme, unitDrift); err == nil || !strings.Contains(err.Error(), "输出行不一致") {
		t.Fatalf("单位漂移的对照行应拒绝: %v", err)
	}

	auxDrift := b
	auxDrift.Auxiliary = append([]Marked(nil), b.Auxiliary...)
	auxDrift.Auxiliary[0].Name = "not_an_auxiliary_row"
	if _, err := Compare(aScheme, a, bScheme, auxDrift); err == nil || !strings.Contains(err.Error(), "输出行不一致") {
		t.Fatalf("改名后的辅助行应拒绝: %v", err)
	}

	shortAux := b
	shortAux.Auxiliary = append([]Marked(nil), b.Auxiliary[:len(b.Auxiliary)-1]...)
	if _, err := Compare(aScheme, a, bScheme, shortAux); err == nil {
		t.Fatal("辅助行数不同应拒绝")
	}
}

func TestRound68RunAndAccessRejectBadHashSchemeAndPorts(t *testing.T) {
	scheme, hash := load(t, "../../configs/schemes/scheme-a.json")

	if _, err := Run(scheme, "short"); err == nil || !strings.Contains(err.Error(), "缺少源文件 SHA-256") {
		t.Fatalf("短哈希应拒绝 Run: %v", err)
	}
	bad := scheme
	bad.Orbit.AltitudeM.Value = 0
	if _, err := Run(bad, hash); err == nil {
		t.Fatal("高度 0 应拒绝 Run")
	}
	if _, err := RunWithPorts(scheme, hash, Ports{}); err == nil {
		t.Fatal("空端口应拒绝 RunWithPorts")
	}
	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	ports.Thermal = nil
	if _, err := RunWithPorts(scheme, hash, ports); err == nil || !strings.Contains(err.Error(), "缺少内核") {
		t.Fatalf("缺少热核应拒绝: %v", err)
	}
	ports, err = DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	ports.Ledger = nil
	if _, err := RunWithPorts(scheme, hash, ports); err == nil || !strings.Contains(err.Error(), "缺少内核") {
		t.Fatalf("缺少账本核应拒绝: %v", err)
	}

	access, err := accessjson.Load("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PublishImagingAccess(scheme, "bad", access); err == nil || !strings.Contains(err.Error(), "缺少源文件 SHA-256") {
		t.Fatalf("短哈希应拒绝成像发表: %v", err)
	}
	if _, err := PublishImagingAccess(bad, hash, access); err == nil {
		t.Fatal("未校验方案应拒绝成像发表")
	}
	mismatch := access
	mismatch.SchemeID = "scheme-b"
	if _, err := PublishImagingAccess(scheme, hash, mismatch); err == nil || !strings.Contains(err.Error(), "scheme_id") {
		t.Fatalf("访问 scheme_id 不一致应拒绝: %v", err)
	}
}

func TestRound68CasesSweepsAndSourcesRejectBrokenInputs(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")

	if _, err := CompareAnalysisCase(schemeA, "short", "hottest"); err == nil || !strings.Contains(err.Error(), "缺少源文件 SHA-256") {
		t.Fatalf("短哈希应拒绝命名工况: %v", err)
	}
	if _, err := CompareAnalysisCase(schemeA, hashA, "no-such-case"); err == nil {
		t.Fatal("未知工况应拒绝")
	}
	if _, err := CompareAnalysisCase(schemeB, hashB, "hottest"); err == nil || !strings.Contains(err.Error(), "初态必须是") {
		t.Fatalf("最热工况套到方案 B 应拒绝: %v", err)
	}
	if _, err := CompareAnalysisCaseWithPorts(schemeA, hashA, "hottest", Ports{}); err == nil {
		t.Fatal("空端口应拒绝命名工况")
	}
	if _, _, err := ApplyAnalysisCase(schemeA, "coldest"); err != nil {
		t.Fatal(err)
	}

	if _, err := RunSweep(SweepParams{Scheme: schemeA, SourceSHA256: hashA, Param: "ltan_hours", From: 6, To: 12, Step: 0}); err == nil {
		t.Fatal("步长 0 应拒绝扫频")
	}
	if _, err := RunSweepWithPorts(SweepParams{Scheme: schemeA, SourceSHA256: hashA, Param: "ltan_hours", From: 6, To: 12, Step: 1}, Ports{}); err == nil {
		t.Fatal("空端口应拒绝扫频")
	}
	if _, err := RunSweepGrid(SweepGridParams{Scheme: schemeA, SourceSHA256: hashA, XParam: "altitude_m", XMin: 500000, XMax: 600000, XSteps: 1, YParam: "ltan_hours", YMin: 6, YMax: 10.5, YSteps: 3}); err == nil {
		t.Fatal("X 步数 1 应拒绝网格")
	}

	if _, err := CompareFromSources(SchemeSource{}, SchemeSource{Preset: "scheme-b"}); err == nil {
		t.Fatal("空来源应拒绝对照")
	}
	if _, err := CompareFromSources(SchemeSource{Path: "missing-a.json"}, SchemeSource{Path: "missing-b.json"}); err == nil {
		t.Fatal("缺失方案文件应拒绝对照")
	}
	if _, _, err := loadCheckedSchemeFromPathOrPreset("scheme", "", ""); err == nil {
		t.Fatal("路径与预设都空应拒绝")
	}
	if _, err := DiagnoseSchemePreset("no-such-preset"); err == nil {
		t.Fatal("未知预设诊断应拒绝")
	}
	if _, err := ValidateSchemeFile("missing-scheme.json"); err == nil {
		t.Fatal("缺失方案文件应拒绝校验")
	}

	if err := requireSourceSHA256(hashA); err != nil {
		t.Fatal(err)
	}
	if _, err := CanonicalSource(schemeA); err != nil {
		t.Fatal(err)
	}
	broken := schemeA
	broken.Assumptions.IamB0 = math.Inf(1)
	if _, err := CanonicalSource(broken); err == nil {
		t.Fatal("非有限入射角系数不应算出规范哈希")
	}
	if err := core.Validate(schemeA); err != nil {
		t.Fatal(err)
	}
}
