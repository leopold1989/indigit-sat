package application

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/imaging"
)

func publishedAccessDoc(t *testing.T) (imaging.Document, accessjson.File, core.Scheme, string) {
	t.Helper()
	scheme, hash := load(t, "../../configs/schemes/scheme-b.json")
	access, err := accessjson.Load("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}
	body, err := PublishImagingAccess(scheme, hash, access)
	if err != nil {
		t.Fatal(err)
	}
	var doc imaging.Document
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatal(err)
	}
	if err := publishedMatchesAccess(doc, access); err != nil {
		t.Fatalf("已发表访问应与输入一致: %v", err)
	}
	return doc, access, scheme, hash
}

func TestPublishedMatchesAccessRejectsSchemaIdentityAndLightingDrift(t *testing.T) {
	doc, access, _, _ := publishedAccessDoc(t)

	badSchema := doc
	badSchema.Schema = "other"
	if err := publishedMatchesAccess(badSchema, access); err == nil || !strings.Contains(err.Error(), "不是成像访问序列") {
		t.Fatalf("错误 schema 应拒绝: %v", err)
	}

	badID := doc
	badID.SchemeID = "scheme-a"
	if err := publishedMatchesAccess(badID, access); err == nil || !strings.Contains(err.Error(), "与输入不一致") {
		t.Fatalf("错误 scheme_id 应拒绝: %v", err)
	}
	badAccessID := doc
	badAccessID.AccessID = "other"
	if err := publishedMatchesAccess(badAccessID, access); err == nil {
		t.Fatal("错误 access_id 应拒绝")
	}

	badStatus := doc
	badStatus.ScientificStatus = "verified"
	if err := publishedMatchesAccess(badStatus, access); err == nil || !strings.Contains(err.Error(), "标记不符合") {
		t.Fatalf("科学状态漂移应拒绝: %v", err)
	}
	badMark := doc
	badMark.OutputMarking = "measured"
	if err := publishedMatchesAccess(badMark, access); err == nil {
		t.Fatal("输出标记漂移应拒绝")
	}

	missingAlong := doc
	missingAlong.Assumed = nil
	if err := publishedMatchesAccess(missingAlong, access); err == nil || !strings.Contains(err.Error(), "沿轨角") {
		t.Fatalf("缺少沿轨角应拒绝: %v", err)
	}

	wrongAlong := doc
	wrongAlong.Assumed = append([]imaging.AssumedQuantity(nil), doc.Assumed...)
	for i := range wrongAlong.Assumed {
		if wrongAlong.Assumed[i].Name == "target_orbit_angle_rad" {
			wrongAlong.Assumed[i].Value += 0.1
		}
	}
	if err := publishedMatchesAccess(wrongAlong, access); err == nil {
		t.Fatal("沿轨角不一致应拒绝")
	}

	wrongCross := doc
	wrongCross.Assumed = append([]imaging.AssumedQuantity(nil), doc.Assumed...)
	for i := range wrongCross.Assumed {
		if wrongCross.Assumed[i].Name == "target_cross_track_rad" {
			wrongCross.Assumed[i].Value += 0.1
		}
	}
	if err := publishedMatchesAccess(wrongCross, access); err == nil || !strings.Contains(err.Error(), "跨轨角") {
		t.Fatalf("跨轨角不一致应拒绝: %v", err)
	}

	badSun := doc
	badSun.Lighting.SunElevationMarking = "assumed"
	if err := publishedMatchesAccess(badSun, access); err == nil || !strings.Contains(err.Error(), "不是 simulated") {
		t.Fatalf("太阳高度标记应拒绝: %v", err)
	}

	if _, ok := assumedValue(doc, "missing_name"); ok {
		t.Fatal("未知假定名不应命中")
	}
	wrongSource := doc
	wrongSource.Assumed = append([]imaging.AssumedQuantity(nil), doc.Assumed...)
	for i := range wrongSource.Assumed {
		if wrongSource.Assumed[i].Name == "target_orbit_angle_rad" {
			wrongSource.Assumed[i].Source = core.SourceEstimated
		}
	}
	if _, ok := assumedValue(wrongSource, "target_orbit_angle_rad"); ok {
		t.Fatal("非 assumed 来源不应命中")
	}
}

func TestFormatCoverageRejectsBadHashInvalidSchemeAndAccessMismatch(t *testing.T) {
	schemeA, hashA := load(t, "../../configs/schemes/scheme-a.json")
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	accessA, err := accessjson.Load("../../configs/access/imaging-access-a.json")
	if err != nil {
		t.Fatal(err)
	}
	accessB, err := accessjson.Load("../../configs/access/imaging-access-b.json")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := FormatCoverage([]CoverageInput{
		{Scheme: schemeA, SourceSHA256: "short", Access: accessA},
		{Scheme: schemeB, SourceSHA256: hashB, Access: accessB},
	}); err == nil {
		t.Fatal("缺少源哈希应拒绝")
	}

	broken := schemeA
	broken.ID = ""
	if _, err := FormatCoverage([]CoverageInput{
		{Scheme: broken, SourceSHA256: hashA, Access: accessA},
		{Scheme: schemeB, SourceSHA256: hashB, Access: accessB},
	}); err == nil {
		t.Fatal("未通过校验的方案应拒绝")
	}

	mismatch := accessA
	mismatch.SchemeID = "scheme-b"
	if _, err := FormatCoverage([]CoverageInput{
		{Scheme: schemeA, SourceSHA256: hashA, Access: mismatch},
		{Scheme: schemeB, SourceSHA256: hashB, Access: accessB},
	}); err == nil {
		t.Fatal("访问与方案 id 不一致应拒绝")
	}

	text, err := FormatCoverage([]CoverageInput{
		{Scheme: schemeA, SourceSHA256: hashA, Access: accessA},
		{Scheme: schemeB, SourceSHA256: hashB, Access: accessB},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "output_marking: simulated") || !strings.Contains(text, "scientific_status: unverified") {
		t.Fatalf("覆盖报告缺少诚实标记\n%s", text)
	}
	if !strings.Contains(text, "revisit_interval_s: missing") || !strings.Contains(text, "energy_ledger: not_entered") {
		t.Fatalf("覆盖报告缺少缺失重访或能量账边界\n%s", text)
	}
}
