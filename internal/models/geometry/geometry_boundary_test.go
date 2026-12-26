package geometry

import (
	"math"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
)

func TestApplicabilityKeepsParametricGeometryScope(t *testing.T) {
	text := Applicability()
	for _, want := range []string{
		"circular SSO approximation",
		"assumed nadir_body_axes",
		"parametric body, solar arrays, and radiators",
		"width_m times height_m",
		"thickness does not enter that area",
		"the mesh is not the geometry authority",
		"attitude mode and array pointing do not rewrite these body-frame normals",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("适用域缺少 %q: %s", want, text)
		}
	}
	if strings.Contains(text, "verified") || strings.Contains(text, "SAT-REQ-007") {
		t.Fatal("适用域文字不应写成科学验收结论")
	}
}

func TestSurfacesAndBuildRejectMissingBodyFaces(t *testing.T) {
	scheme := boxScheme()
	scheme.Body.Faces = scheme.Body.Faces[:5]
	if _, err := Surfaces(scheme); err == nil || !strings.Contains(err.Error(), "body.faces 缺少 -Z") {
		t.Fatalf("缺 -Z 的表面应拒绝, 得到 %v", err)
	}
	if _, err := Build(scheme); err == nil || !strings.Contains(err.Error(), "body.faces 缺少 -Z") {
		t.Fatalf("缺 -Z 的网格应拒绝, 得到 %v", err)
	}

	scheme = boxScheme()
	scheme.Body.Faces[0].Name = "+Q"
	if _, err := Surfaces(scheme); err == nil || !strings.Contains(err.Error(), "缺少 +X") {
		t.Fatalf("改名后的 +X 应视为缺失, 得到 %v", err)
	}
}

func TestSurfacesAndBuildRejectDegeneratePanelNormals(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*core.Scheme)
		want   string
	}{
		{
			name: "zero array normal",
			mutate: func(s *core.Scheme) {
				s.SolarArrays[0].NormalBody = [3]float64{0, 0, 0}
			},
			want: "solar_arrays[0]",
		},
		{
			name: "nan array normal",
			mutate: func(s *core.Scheme) {
				s.SolarArrays[0].NormalBody = [3]float64{0, math.NaN(), 0}
			},
			want: "solar_arrays[0]",
		},
		{
			name: "inf radiator normal",
			mutate: func(s *core.Scheme) {
				s.Radiators[0].NormalBody = [3]float64{0, 0, math.Inf(1)}
			},
			want: "radiators[0]",
		},
		{
			name: "zero radiator normal",
			mutate: func(s *core.Scheme) {
				s.Radiators[0].NormalBody = [3]float64{0, 0, 0}
			},
			want: "radiators[0]",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scheme := boxScheme()
			tc.mutate(&scheme)
			surfaces, err := Surfaces(scheme)
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "无法由法向建立切向") {
				t.Fatalf("Surfaces = %v %v", surfaces, err)
			}
			if surfaces != nil {
				t.Fatalf("失败时不应带回半份表面: %+v", surfaces)
			}
			model, err := Build(scheme)
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "无法由法向建立切向") {
				t.Fatalf("Build = %+v %v", model, err)
			}
			if len(model.Meshes) != 0 || len(model.Surfaces) != 0 {
				t.Fatalf("失败时不应带回半份模型: %+v", model)
			}
		})
	}

	if _, _, err := panelAxes(umath.Vec3{}); err == nil || !strings.Contains(err.Error(), "无法由法向建立切向") {
		t.Fatalf("零法向应无法建立切向, 得到 %v", err)
	}
}

func TestZenithAndNadirPanelNormalsBuildOrthonormalTangents(t *testing.T) {
	scheme := boxScheme()
	scheme.SolarArrays[0].NormalBody = [3]float64{0, 0, -1}
	scheme.SolarArrays[0].CenterBodyM = [3]float64{0, 0, -2.5}
	scheme.Radiators[0].NormalBody = [3]float64{0, 0, 1}
	scheme.Radiators[0].CenterBodyM = [3]float64{0, 0, 2.5}

	model, err := Build(scheme)
	if err != nil {
		t.Fatal(err)
	}
	surfaces, err := Surfaces(scheme)
	if err != nil {
		t.Fatal(err)
	}
	if len(surfaces) != 8 || len(model.Meshes) != 3 {
		t.Fatalf("表面/网格数 = %d %d", len(surfaces), len(model.Meshes))
	}
	if surfaces[6].Normal != (umath.Vec3{Z: -1}) || surfaces[7].Normal != (umath.Vec3{Z: 1}) {
		t.Fatalf("天顶/天底法向 = %+v %+v", surfaces[6].Normal, surfaces[7].Normal)
	}
	if math.Abs(surfaces[6].Area-10) > 1e-12 || math.Abs(model.Meshes[1].Area-10) > 1e-12 {
		t.Fatalf("帆板平面面积应仍是宽乘高, 得到 %g %g", surfaces[6].Area, model.Meshes[1].Area)
	}

	u, v, err := panelAxes(umath.Vec3{Z: -1})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(u.Len()-1) > 1e-12 || math.Abs(v.Len()-1) > 1e-12 || math.Abs(u.Dot(v)) > 1e-12 {
		t.Fatalf("切向应单位正交: u=%+v v=%+v", u, v)
	}
	if math.Abs(u.Dot(umath.Vec3{Z: -1})) > 1e-12 || math.Abs(v.Dot(umath.Vec3{Z: -1})) > 1e-12 {
		t.Fatalf("切向应垂直于天底法向: u=%+v v=%+v", u, v)
	}
}

func TestBodyOnlySchemeKeepsSixFacesAndCopiesArrayAssumptions(t *testing.T) {
	scheme := boxScheme()
	scheme.SolarArrays = nil
	scheme.Radiators = nil
	surfaces, err := Surfaces(scheme)
	if err != nil {
		t.Fatal(err)
	}
	if len(surfaces) != 6 {
		t.Fatalf("无帆板无散热面时应只有 6 个本体面, 得到 %d", len(surfaces))
	}
	model, err := Build(scheme)
	if err != nil {
		t.Fatal(err)
	}
	if len(model.Meshes) != 1 || model.Meshes[0].Name != "body" {
		t.Fatalf("本体网格 = %+v", model.Meshes)
	}

	scheme = boxScheme()
	scheme.Assumptions.IamB0 = 3
	scheme.Assumptions.LineLossFraction = 0.05
	scheme.Assumptions.EOLDegradation = 0.03
	scheme.Assumptions.DesignMarginFraction = 0.03
	scheme.SolarArrays[0].EfficiencyTemperatureCoeffPerK = -0.005
	surfaces, err = Surfaces(scheme)
	if err != nil {
		t.Fatal(err)
	}
	wing := surfaces[6]
	if !wing.GeneratesPower || wing.IamB0 != 3 || wing.LineLossFraction != 0.05 || wing.EOLDegradation != 0.03 || wing.DesignMarginFraction != 0.03 {
		t.Fatalf("帆板表面未抄写方案损耗假设: %+v", wing)
	}
	if wing.EfficiencyTemperatureCoeffPerK != -0.005 || wing.PackingFactor != 0.9 || wing.CellEfficiency != 0.3 {
		t.Fatalf("帆板表面未抄写翼参数: %+v", wing)
	}
	if surfaces[7].GeneratesPower {
		t.Fatal("散热面不应发电")
	}

	plusX, area := bodyFace("+X", scheme.Body.SizeM)
	if plusX != (umath.Vec3{X: 1}) || area != 12 {
		t.Fatalf("+X 面 = %+v %g", plusX, area)
	}
	minusZ, area := bodyFace("-Z", scheme.Body.SizeM)
	if minusZ != (umath.Vec3{Z: -1}) || area != 6 {
		t.Fatalf("-Z 面 = %+v %g", minusZ, area)
	}
}
