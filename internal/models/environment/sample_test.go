package environment

import (
	"math"
	"slices"
	"testing"
)

func TestSampleGridCoversOneNodalOrbit(t *testing.T) {
	first, err := SampleGrid(SamplesPerOrbit)
	if err != nil {
		t.Fatal(err)
	}
	second, err := SampleGrid(SamplesPerOrbit)
	if err != nil {
		t.Fatal(err)
	}
	if first.Count != 360 || first.Span != "one_nodal_orbit" || len(first.Times) != 360 {
		t.Fatalf("网格 = %+v", first.Count)
	}
	if first.SHA256 != second.SHA256 || !slices.Equal(first.Times, second.Times) {
		t.Fatal("同一网格的两次采样不一致")
	}
	if len(first.SHA256) != 64 {
		t.Fatalf("哈希长度 %d", len(first.SHA256))
	}
	if first.SHA256 != "9e19cbd96656b0ca238f63ff43fecb2b8b9accea7c778244706c775e49e2d2d9" {
		t.Fatalf("发表网格哈希变了: %s", first.SHA256)
	}
	if first.Formula != "psi=-pi+(i+0.5)*2*pi/360" {
		t.Fatalf("公式 %s", first.Formula)
	}
	if first.Times[0] <= -math.Pi || first.Times[len(first.Times)-1] > math.Pi {
		t.Fatalf("ψ 超出 (−π, π]：%g %g", first.Times[0], first.Times[len(first.Times)-1])
	}
	span := first.Times[len(first.Times)-1] - first.Times[0]
	want := 2 * math.Pi * float64(first.Count-1) / float64(first.Count)
	if math.Abs(span-want) > 1e-12 {
		t.Fatalf("一轨跨度 %g，想要 %g", span, want)
	}
	fine, err := SampleGrid(RefinementSamplesPerOrbit)
	if err != nil {
		t.Fatal(err)
	}
	if fine.Count != 720 || fine.SHA256 == first.SHA256 {
		t.Fatal("细化网格应使用另一组样本")
	}
}

func TestSampledEclipseAtNoShadowIsZero(t *testing.T) {
	got, err := SampledEclipseFraction(0, SamplesPerOrbit)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("没有地影半角时采样分数 = %g", got)
	}
}
