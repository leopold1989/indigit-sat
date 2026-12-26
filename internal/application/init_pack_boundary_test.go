package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/configs/packs"
)

func TestSupportedInitTradePackFromValuesMatchesEmbeddedPresets(t *testing.T) {
	got := SupportedInitTradePackFromValues()
	want := packs.PresetIDs()
	if len(got) != len(want) || len(got) != 3 {
		t.Fatalf("资料包预设 = %v, want %v", got, want)
	}
	for i, id := range want {
		if got[i] != id {
			t.Fatalf("第 %d 项 = %s, want %s", i, got[i], id)
		}
		resolved, err := ResolveInitTradePackFrom(id)
		if err != nil {
			t.Fatal(err)
		}
		if resolved != id {
			t.Fatalf("%s 规范名 = %s", id, resolved)
		}
	}
}

func TestInitTradePackGenerateFailureDoesNotWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pack.json")
	if _, err := InitTradePack(path, false, InitTradePackRequest{From: "scheme-a"}); err == nil {
		t.Fatal("非法 --from 应失败")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("生成失败时不应留下文件")
	}
	if FormatInitTradePackSummary(nil) != "" {
		t.Fatal("空结果摘要应为空")
	}

	result, err := GenerateInitTradePack(InitTradePackRequest{From: "default-sso"})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteInitTradePack("", false, result); err == nil {
		t.Fatal("空路径应拒绝")
	}
	if err := WriteInitTradePack(filepath.Join(t.TempDir(), "empty.json"), false, nil); err == nil {
		t.Fatal("空结果应拒绝")
	}
	if err := WriteInitTradePack(filepath.Join(t.TempDir(), "empty.json"), false, &InitTradePackResult{}); err == nil {
		t.Fatal("空 JSON 应拒绝")
	}
}

func TestRewriteTradePackSpecPresetRefsRewritesOptionalSchemeDocs(t *testing.T) {
	from, to, step := 450000.0, 500000.0, 25000.0
	xmin, xmax, ymin, ymax := 500000.0, 600000.0, 6.0, 10.5
	xsteps, ysteps := 3, 3
	spec := TradePackSpec{
		Title: "可选字段改写",
		Compare: &TradePackCompare{
			A: "../schemes/scheme-a.json",
			B: "preset:scheme-b",
		},
		BatchCompare: []string{"scheme-a.json", "../schemes/scheme-6u-dd.json"},
		Sweeps: []TradePackSweep{{
			ID: "alt", Scheme: "configs/schemes/scheme-a.json", Param: "altitude_m",
			From: &from, To: &to, Step: &step,
		}},
		SweepGrids: []TradePackSweepGrid{{
			ID: "grid", Scheme: "../schemes/scheme-b.json",
			XParam: "altitude_m", XMin: &xmin, XMax: &xmax, XSteps: &xsteps,
			YParam: "ltan_hours", YMin: &ymin, YMax: &ymax, YSteps: &ysteps,
		}},
		SchemeSummaries: []TradePackSchemeSummary{{
			ID: "card-a", Scheme: "scheme-a.json",
		}},
		SchemeDiffs: []TradePackSchemeDiffItem{{
			ID: "a-vs-b", Base: "../schemes/scheme-a.json", Head: "preset:scheme-b",
		}},
	}
	got, err := rewriteTradePackSpecPresetRefs(spec)
	if err != nil {
		t.Fatal(err)
	}
	if got.Compare.A != "preset:scheme-a" || got.Compare.B != "preset:scheme-b" {
		t.Fatalf("compare = %+v", got.Compare)
	}
	if got.BatchCompare[0] != "preset:scheme-a" || got.BatchCompare[1] != "preset:scheme-6u-dd" {
		t.Fatalf("batch = %v", got.BatchCompare)
	}
	if got.Sweeps[0].Scheme != "preset:scheme-a" {
		t.Fatalf("sweep scheme = %s", got.Sweeps[0].Scheme)
	}
	if got.SweepGrids[0].Scheme != "preset:scheme-b" {
		t.Fatalf("grid scheme = %s", got.SweepGrids[0].Scheme)
	}
	if got.SchemeSummaries[0].Scheme != "preset:scheme-a" {
		t.Fatalf("summary scheme = %s", got.SchemeSummaries[0].Scheme)
	}
	if got.SchemeDiffs[0].Base != "preset:scheme-a" || got.SchemeDiffs[0].Head != "preset:scheme-b" {
		t.Fatalf("diff = %+v", got.SchemeDiffs[0])
	}
	if spec.Compare.A != "../schemes/scheme-a.json" {
		t.Fatal("改写不应改动输入规范")
	}
}

func TestRewriteTradePackSpecPresetRefsRejectsUnknownAndIllegalRefs(t *testing.T) {
	from, to, step := 1.0, 2.0, 1.0
	xmin, xmax, ymin, ymax := 1.0, 2.0, 6.0, 7.0
	xsteps, ysteps := 2, 2
	cases := []struct {
		name string
		spec TradePackSpec
		want string
	}{
		{
			name: "compare unknown",
			spec: TradePackSpec{Compare: &TradePackCompare{A: "other.json", B: "scheme-b.json"}},
			want: "compare.a",
		},
		{
			name: "compare b illegal preset",
			spec: TradePackSpec{Compare: &TradePackCompare{A: "scheme-a.json", B: "preset:unknown"}},
			want: "compare.b",
		},
		{
			name: "batch unknown",
			spec: TradePackSpec{BatchCompare: []string{"scheme-a.json", "nope.json"}},
			want: "batch_compare[1]",
		},
		{
			name: "sweep unknown",
			spec: TradePackSpec{Sweeps: []TradePackSweep{{ID: "s", Scheme: "custom.json", Param: "altitude_m", From: &from, To: &to, Step: &step}}},
			want: "sweeps[0].scheme",
		},
		{
			name: "grid unknown",
			spec: TradePackSpec{SweepGrids: []TradePackSweepGrid{{
				ID: "g", Scheme: "custom.json",
				XParam: "altitude_m", XMin: &xmin, XMax: &xmax, XSteps: &xsteps,
				YParam: "ltan_hours", YMin: &ymin, YMax: &ymax, YSteps: &ysteps,
			}}},
			want: "sweep_grids[0].scheme",
		},
		{
			name: "summary unknown",
			spec: TradePackSpec{SchemeSummaries: []TradePackSchemeSummary{{ID: "c", Scheme: "custom.json"}}},
			want: "scheme_summaries[0].scheme",
		},
		{
			name: "diff base unknown",
			spec: TradePackSpec{SchemeDiffs: []TradePackSchemeDiffItem{{ID: "d", Base: "custom.json", Head: "scheme-b.json"}}},
			want: "scheme_diffs[0].base",
		},
		{
			name: "diff head unknown",
			spec: TradePackSpec{SchemeDiffs: []TradePackSchemeDiffItem{{ID: "d", Base: "scheme-a.json", Head: "custom.json"}}},
			want: "scheme_diffs[0].head",
		},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			_, err := rewriteTradePackSpecPresetRefs(item.spec)
			if err == nil {
				t.Fatal("应拒绝")
			}
			if !strings.Contains(err.Error(), item.want) && !strings.Contains(err.Error(), "嵌入方案") && !IsTradePackPresetRefError(err) {
				t.Fatalf("error = %v", err)
			}
		})
	}

	got, err := rewriteTradePackSchemeRefToPreset("compare.a", "preset:scheme-6u-am")
	if err != nil {
		t.Fatal(err)
	}
	if got != "preset:scheme-6u-am" {
		t.Fatalf("已是 preset 引用 = %s", got)
	}
	if _, err := rewriteTradePackSchemeRefToPreset("compare.a", "preset:Scheme-A"); err == nil {
		t.Fatal("大小写变体应拒绝")
	}
}

func TestGenerateInitTradePack6USSORewritesCompareRefs(t *testing.T) {
	result, err := GenerateInitTradePack(InitTradePackRequest{From: "6u-sso"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Title == "" || !strings.HasPrefix(result.SourceSHA256, "sha256:") {
		t.Fatalf("生成结果不完整: %+v", result)
	}
	spec, err := ParseTradePackSpec(result.JSON)
	if err != nil {
		t.Fatal(err)
	}
	if spec.Compare == nil || spec.Compare.A != "preset:scheme-6u-dd" || spec.Compare.B != "preset:scheme-6u-am" {
		t.Fatalf("6u 对照引用 = %+v", spec.Compare)
	}
	body, err := marshalInitTradePackJSON(spec)
	if err != nil {
		t.Fatal(err)
	}
	if body[len(body)-1] != '\n' {
		t.Fatal("规范 JSON 缺少末尾换行")
	}
}
