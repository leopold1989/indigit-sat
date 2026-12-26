package accessjson

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestLoadPublishedFixtures(t *testing.T) {
	cases := []struct {
		path     string
		id       string
		schemeID string
	}{
		{"../../../configs/access/imaging-access-a.json", "imaging-access-a", "scheme-a"},
		{"../../../configs/access/imaging-access-b.json", "imaging-access-b", "scheme-b"},
	}
	for _, tc := range cases {
		got, err := Load(tc.path)
		if err != nil {
			t.Fatalf("%s: %v", tc.path, err)
		}
		if got.ID != tc.id || got.SchemeID != tc.schemeID {
			t.Fatalf("%s 身份 = %s %s", tc.path, got.ID, got.SchemeID)
		}
		assertFixtureQuantities(t, got)
	}
}

func TestDecodeValidSingleTarget(t *testing.T) {
	got, err := Decode(validAccessJSON(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "imaging-access-test" || got.SchemeID != "scheme-test" {
		t.Fatalf("身份 = %s %s", got.ID, got.SchemeID)
	}
	assertFixtureQuantities(t, got)
	if got.TargetOrbitAngleNote == "" || got.FOVHalfAngleNote == "" {
		t.Fatal("说明字段应原样保留")
	}
}

func TestDecodeWrapsOrbitAngleIntoPsiRange(t *testing.T) {
	cases := []struct {
		name  string
		value float64
		want  float64
	}{
		{"already in range", 1.85, 1.85},
		{"zero", 0, 0},
		{"plus pi stays pi", math.Pi, math.Pi},
		{"minus pi maps to pi", -math.Pi, math.Pi},
		{"just above pi", math.Pi + 0.1, -math.Pi + 0.1},
		{"just below minus pi", -math.Pi - 0.1, math.Pi - 0.1},
		{"plus two pi", 1.85 + 2*math.Pi, 1.85},
		{"minus two pi", -1.85 - 2*math.Pi, -1.85},
		{"three pi", 3 * math.Pi, math.Pi},
		{"minus three pi", -3 * math.Pi, math.Pi},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := mutateQuantity(t, validAccessJSON(t, nil), "target_orbit_angle_rad", "value", tc.value)
			got, err := Decode(raw)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.TargetOrbitAngleRad-tc.want) > 1e-12 {
				t.Fatalf("wrapPsi(%v) = %v，想要 %v", tc.value, got.TargetOrbitAngleRad, tc.want)
			}
			if got.TargetOrbitAngleRad <= -math.Pi || got.TargetOrbitAngleRad > math.Pi {
				t.Fatalf("wrap 结果 %v 不在 (-π, π]", got.TargetOrbitAngleRad)
			}
		})
	}
}

func TestDecodeAcceptsFiniteOutOfTypicalRangeValues(t *testing.T) {
	raw := validAccessJSON(t, map[string]any{
		"target_cross_track_rad": qty(-0.2, "rad"),
		"gimbal_limit_along_rad": qty(0, "rad"),
		"gimbal_limit_cross_rad": qty(3.5, "rad"),
		"field_of_regard_rad":    qty(0, "rad"),
		"slew_duration_s":        qty(0, "s"),
		"settle_duration_s":      qty(-1, "s"),
		"fov_half_angle_rad":     qty(0, "rad"),
		"sun_elevation_poor_rad": qty(-0.5, "rad"),
		"target_orbit_angle_rad": qty(1e6, "rad"),
	})
	got, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.TargetCrossTrackRad != -0.2 || got.SettleDurationS != -1 || got.SlewDurationS != 0 {
		t.Fatalf("有限越界值应被读入: %+v", got.Access)
	}
	if got.TargetOrbitAngleRad <= -math.Pi || got.TargetOrbitAngleRad > math.Pi {
		t.Fatalf("大沿轨角应 wrap 到 (-π, π]，得到 %v", got.TargetOrbitAngleRad)
	}
}

func TestLoadMissingAndUnreadablePath(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing-access.json")); err == nil {
		t.Fatal("缺失文件应失败")
	}
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("目录路径应失败")
	}
	if _, err := Load(""); err == nil {
		t.Fatal("空路径应失败")
	}
}

func TestLoadFromTempFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.json")
	if err := os.WriteFile(path, validAccessJSON(t, nil), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "imaging-access-test" {
		t.Fatalf("id = %s", got.ID)
	}
}

func TestDecodeMalformedJSON(t *testing.T) {
	cases := [][]byte{
		[]byte(""),
		[]byte("{"),
		[]byte("[]"),
		[]byte(`{"schema":`),
		[]byte(`{"schema":"indigit-sat.imaging-access/v0",}`),
		[]byte(`{"target_orbit_angle_rad":{"value":"1.85","unit":"rad","source":"assumed","note":"n"}}`),
		[]byte(`{"slew_duration_s":{"value":1e1000,"unit":"s","source":"assumed","note":"n"}}`),
	}
	for _, raw := range cases {
		if _, err := Decode(raw); err == nil {
			t.Fatalf("畸形 JSON 应失败: %s", raw)
		} else if !strings.Contains(err.Error(), "JSON 无法解析") {
			t.Fatalf("错误 = %v，想要 JSON 无法解析", err)
		}
	}
}

func TestDecodeRejectsTrailingContentAndUnknownFields(t *testing.T) {
	base := validAccessJSON(t, nil)
	if _, err := Decode(append(append([]byte{}, base...), []byte("\n{}")...)); err == nil {
		t.Fatal("尾随对象应失败")
	} else if !strings.Contains(err.Error(), "JSON 含有多余内容") {
		t.Fatalf("错误 = %v", err)
	}
	if _, err := Decode(append(append([]byte{}, base...), []byte(" true")...)); err == nil {
		t.Fatal("尾随字面量应失败")
	}
	unknownDoc := decodeMap(t, base)
	unknownDoc["extra"] = 1
	unknown, err := json.Marshal(unknownDoc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(unknown); err == nil {
		t.Fatal("未知字段应失败")
	} else if !strings.Contains(err.Error(), "JSON 无法解析") {
		t.Fatalf("错误 = %v", err)
	}
	nestedDoc := decodeMap(t, base)
	q := nestedDoc["target_orbit_angle_rad"].(map[string]any)
	q["extra"] = true
	nestedDoc["target_orbit_angle_rad"] = q
	nested, err := json.Marshal(nestedDoc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(nested); err == nil {
		t.Fatal("quantity 未知字段应失败")
	}
}

func TestDecodeRejectsJSONNullAsEmptySchema(t *testing.T) {
	_, err := Decode([]byte("null"))
	assertRejectPath(t, err, "schema")
}

func TestDecodeRejectsMissingRequiredFields(t *testing.T) {
	base := decodeMap(t, validAccessJSON(t, nil))
	required := []string{
		"schema", "id", "scheme_id", "scientific_status", "note",
		"target_orbit_angle_rad", "target_cross_track_rad",
		"gimbal_limit_along_rad", "gimbal_limit_cross_rad",
		"field_of_regard_rad", "slew_duration_s", "settle_duration_s",
		"fov_half_angle_rad", "sun_elevation_poor_rad",
	}
	for _, key := range required {
		t.Run("missing "+key, func(t *testing.T) {
			cp := cloneMap(base)
			delete(cp, key)
			raw, err := json.Marshal(cp)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Decode(raw); err == nil {
				t.Fatalf("缺少 %s 应失败", key)
			}
		})
	}
}

func TestDecodeRejectsEmptyIdentityAndStatus(t *testing.T) {
	cases := []struct {
		name string
		mut  map[string]any
		path string
	}{
		{"empty schema", map[string]any{"schema": ""}, "schema"},
		{"wrong schema", map[string]any{"schema": "indigit-sat.imaging-access/v1"}, "schema"},
		{"empty id", map[string]any{"id": ""}, "id"},
		{"empty scheme_id", map[string]any{"scheme_id": ""}, "scheme_id"},
		{"verified status", map[string]any{"scientific_status": "verified"}, "scientific_status"},
		{"empty status", map[string]any{"scientific_status": ""}, "scientific_status"},
		{"measured status", map[string]any{"scientific_status": "measured"}, "scientific_status"},
		{"empty note", map[string]any{"note": ""}, "note"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Decode(validAccessJSON(t, tc.mut))
			assertRejectPath(t, err, tc.path)
		})
	}
}

func TestDecodeRejectsInvalidQuantityFields(t *testing.T) {
	fields := []struct {
		key  string
		unit string
	}{
		{"target_orbit_angle_rad", "rad"},
		{"target_cross_track_rad", "rad"},
		{"gimbal_limit_along_rad", "rad"},
		{"gimbal_limit_cross_rad", "rad"},
		{"field_of_regard_rad", "rad"},
		{"slew_duration_s", "s"},
		{"settle_duration_s", "s"},
		{"fov_half_angle_rad", "rad"},
		{"sun_elevation_poor_rad", "rad"},
	}
	for _, field := range fields {
		t.Run(field.key+" wrong unit", func(t *testing.T) {
			raw := mutateQuantity(t, validAccessJSON(t, nil), field.key, "unit", "deg")
			assertRejectPath(t, mustDecodeErr(t, raw), field.key)
		})
		t.Run(field.key+" empty unit", func(t *testing.T) {
			raw := mutateQuantity(t, validAccessJSON(t, nil), field.key, "unit", "")
			assertRejectPath(t, mustDecodeErr(t, raw), field.key)
		})
		t.Run(field.key+" measured source", func(t *testing.T) {
			raw := mutateQuantity(t, validAccessJSON(t, nil), field.key, "source", "measured")
			assertRejectPath(t, mustDecodeErr(t, raw), field.key)
		})
		t.Run(field.key+" simulated source", func(t *testing.T) {
			raw := mutateQuantity(t, validAccessJSON(t, nil), field.key, "source", "simulated")
			assertRejectPath(t, mustDecodeErr(t, raw), field.key)
		})
		t.Run(field.key+" empty note", func(t *testing.T) {
			raw := mutateQuantity(t, validAccessJSON(t, nil), field.key, "note", "")
			assertRejectPath(t, mustDecodeErr(t, raw), field.key)
		})
		if field.unit == "s" {
			t.Run(field.key+" rad unit rejected", func(t *testing.T) {
				raw := mutateQuantity(t, validAccessJSON(t, nil), field.key, "unit", "rad")
				assertRejectPath(t, mustDecodeErr(t, raw), field.key)
			})
		} else {
			t.Run(field.key+" s unit rejected", func(t *testing.T) {
				raw := mutateQuantity(t, validAccessJSON(t, nil), field.key, "unit", "s")
				assertRejectPath(t, mustDecodeErr(t, raw), field.key)
			})
		}
	}
}

func TestAssumedRejectsNonFiniteAndKeepsFinite(t *testing.T) {
	ok, err := assumed(quantity{Value: 1.25, Unit: "rad", Source: core.SourceAssumed, Note: "n"}, "target_orbit_angle_rad", "rad")
	if err != nil {
		t.Fatal(err)
	}
	if ok.Value != 1.25 {
		t.Fatalf("value = %v", ok.Value)
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err := assumed(quantity{Value: v, Unit: "rad", Source: core.SourceAssumed, Note: "n"}, "fov_half_angle_rad", "rad")
		assertRejectPath(t, err, "fov_half_angle_rad")
		if err == nil || !strings.Contains(err.Error(), "有限数") {
			t.Fatalf("非有限值 %v 错误 = %v", v, err)
		}
	}
}

func TestWrapPsiBoundaries(t *testing.T) {
	if wrapPsi(math.Pi) != math.Pi {
		t.Fatalf("wrapPsi(π) = %v", wrapPsi(math.Pi))
	}
	if wrapPsi(-math.Pi) != math.Pi {
		t.Fatalf("wrapPsi(-π) = %v", wrapPsi(-math.Pi))
	}
	got := wrapPsi(1.85 + 4*math.Pi)
	if math.Abs(got-1.85) > 1e-12 {
		t.Fatalf("wrapPsi(1.85+4π) = %v", got)
	}
}

func TestRejectFormatsInputError(t *testing.T) {
	err := reject("id", "不能为空")
	var input *core.InputError
	if !errors.As(err, &input) {
		t.Fatalf("类型 = %T", err)
	}
	if input.Path != "id" || input.Reason != "不能为空" {
		t.Fatalf("InputError = %+v", input)
	}
	if err.Error() != "id: 不能为空" {
		t.Fatalf("Error() = %s", err.Error())
	}
}

func TestDecodeAllowsTrailingWhitespace(t *testing.T) {
	raw := append(validAccessJSON(t, nil), []byte("\n\t ")...)
	if _, err := Decode(raw); err != nil {
		t.Fatal(err)
	}
}

func assertFixtureQuantities(t *testing.T, got File) {
	t.Helper()
	if math.Abs(got.TargetOrbitAngleRad-1.85) > 1e-12 {
		t.Fatalf("target_orbit_angle_rad = %v", got.TargetOrbitAngleRad)
	}
	if got.TargetCrossTrackRad != 0.055 {
		t.Fatalf("target_cross_track_rad = %v", got.TargetCrossTrackRad)
	}
	if got.GimbalLimitAlongRad != 0.1 || got.GimbalLimitCrossRad != 0.1 {
		t.Fatalf("gimbal limits = %v %v", got.GimbalLimitAlongRad, got.GimbalLimitCrossRad)
	}
	if got.FieldOfRegardRad != 0.85 || got.FOVHalfAngleRad != 0.04 || got.SunElevationPoorRad != 0.175 {
		t.Fatalf("angles = %v %v %v", got.FieldOfRegardRad, got.FOVHalfAngleRad, got.SunElevationPoorRad)
	}
	if got.SlewDurationS != 12 || got.SettleDurationS != 8 {
		t.Fatalf("durations = %v %v", got.SlewDurationS, got.SettleDurationS)
	}
}

func validAccessJSON(t *testing.T, override map[string]any) []byte {
	t.Helper()
	doc := map[string]any{
		"schema":                 schemaV0,
		"id":                     "imaging-access-test",
		"scheme_id":              "scheme-test",
		"scientific_status":      core.ScientificStatusUnverified,
		"note":                   "一次假定的成像访问，仅用于单元测试。",
		"target_orbit_angle_rad": qty(1.85, "rad"),
		"target_cross_track_rad": qty(0.055, "rad"),
		"gimbal_limit_along_rad": qty(0.1, "rad"),
		"gimbal_limit_cross_rad": qty(0.1, "rad"),
		"field_of_regard_rad":    qty(0.85, "rad"),
		"slew_duration_s":        qty(12, "s"),
		"settle_duration_s":      qty(8, "s"),
		"fov_half_angle_rad":     qty(0.04, "rad"),
		"sun_elevation_poor_rad": qty(0.175, "rad"),
	}
	for k, v := range override {
		doc[k] = v
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func qty(value float64, unit string) map[string]any {
	return map[string]any{
		"value":  value,
		"unit":   unit,
		"source": core.SourceAssumed,
		"note":   "假定值，仅用于单元测试。",
	}
}

func mutateQuantity(t *testing.T, raw []byte, field, key string, value any) []byte {
	t.Helper()
	doc := decodeMap(t, raw)
	q, ok := doc[field].(map[string]any)
	if !ok {
		t.Fatalf("%s 不是对象", field)
	}
	q[key] = value
	doc[field] = q
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func decodeMap(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func cloneMap(src map[string]any) map[string]any {
	out := make(map[string]any, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func mustDecodeErr(t *testing.T, raw []byte) error {
	t.Helper()
	_, err := Decode(raw)
	if err == nil {
		t.Fatal("应拒绝输入")
	}
	return err
}

func assertRejectPath(t *testing.T, err error, path string) {
	t.Helper()
	if err == nil {
		t.Fatalf("应拒绝 %s", path)
	}
	var input *core.InputError
	if !errors.As(err, &input) {
		t.Fatalf("错误类型 %T: %v", err, err)
	}
	if input.Path != path {
		t.Fatalf("路径 = %s，想要 %s (%v)", input.Path, path, err)
	}
}
