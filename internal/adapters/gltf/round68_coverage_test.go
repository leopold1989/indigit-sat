package gltf

import (
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestBytesRejectsJSONEncodeWhenValidatedSizeOverflowsFloat32(t *testing.T) {
	s := loadScheme(t, "../../../configs/schemes/scheme-a.json")
	if err := core.Validate(s); err != nil {
		t.Fatal(err)
	}

	hugeBody := cloneSchemeGeometry(s)
	hugeBody.Body.SizeM.X = 1e40
	hugeBody.Body.SizeM.Y = 1e40
	hugeBody.Body.SizeM.Z = 1e40
	if err := core.Validate(hugeBody); err != nil {
		t.Fatalf("1e40 m 仍是有限正尺寸，校验应通过: %v", err)
	}
	if _, _, err := core.Identity(hugeBody); err != nil {
		t.Fatalf("有限尺寸应能算出冻结身份: %v", err)
	}
	data, identity, err := Bytes(hugeBody)
	if err == nil || !strings.Contains(err.Error(), "unsupported value") {
		t.Fatalf("float32 溢出后的 accessor 应让 JSON 编码失败, data=%d identity=%s err=%v", len(data), identity, err)
	}
	if data != nil || identity != "" {
		t.Fatalf("编码失败时不应带回半份 glTF: %d %s", len(data), identity)
	}

	hugeWing := cloneSchemeGeometry(s)
	hugeWing.SolarArrays[0].WidthM = 1e200
	hugeWing.SolarArrays[0].HeightM = 1e200
	if err := core.Validate(hugeWing); err != nil {
		t.Fatalf("1e200 m 帆板宽高仍是有限正数，校验应通过: %v", err)
	}
	if _, _, err := Bytes(hugeWing); err == nil || !strings.Contains(err.Error(), "unsupported value") {
		t.Fatalf("帆板面积溢出后应拒绝写出 glTF, err=%v", err)
	}
}

func cloneSchemeGeometry(s core.Scheme) core.Scheme {
	c := s
	c.Body.Faces = append([]core.BodyFace(nil), s.Body.Faces...)
	c.SolarArrays = append([]core.SolarArray(nil), s.SolarArrays...)
	c.Radiators = append([]core.Radiator(nil), s.Radiators...)
	return c
}
