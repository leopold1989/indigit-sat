package application

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestBuildTradePackDefaultOmitsSweepGridsByteCompatible(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	pack, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Files) != 13 {
		t.Fatalf("默认资料包产物数 = %d，期望 13", len(pack.Files))
	}
	if strings.Contains(pack.Honesty.Note, "二维网格") {
		t.Fatal("未配置 sweep_grids 时诚实说明不应改写")
	}
	if !strings.Contains(pack.Honesty.Note, "对照、权衡表和扫频") {
		t.Fatalf("默认诚实说明被改写: %s", pack.Honesty.Note)
	}
	for _, file := range pack.Files {
		if strings.HasPrefix(file.Name, "sweep-grid-") {
			t.Fatalf("默认资料包不应写出 %s", file.Name)
		}
	}
}

func TestBuildTradePackSweepGridsWritesIndexedArtifacts(t *testing.T) {
	root := doctorRepoRoot(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "pack.json")
	raw := `{
  "title": "二维网格资料包",
  "sweep_grids": [
    {
      "id": "altitude-ltan",
      "scheme": "configs/schemes/scheme-a.json",
      "x_param": "altitude_m",
      "x_min": 500000,
      "x_max": 600000,
      "x_steps": 3,
      "y_param": "ltan_hours",
      "y_min": 6,
      "y_max": 10.5,
      "y_steps": 3
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	pack, err := BuildTradePack(specPath, root)
	if err != nil {
		t.Fatal(err)
	}
	wantNames := []string{
		"sweep-grid-altitude-ltan.md",
		"sweep-grid-altitude-ltan.json",
		"sweep-grid-altitude-ltan.csv",
		"README.md",
		"manifest.json",
	}
	if len(pack.Files) != len(wantNames) {
		t.Fatalf("产物数 = %d，期望 %d", len(pack.Files), len(wantNames))
	}
	byName := map[string][]byte{}
	for i, file := range pack.Files {
		if file.Name != wantNames[i] {
			t.Fatalf("第 %d 份产物 = %s，期望 %s", i, file.Name, wantNames[i])
		}
		byName[file.Name] = file.Bytes
	}
	if !strings.Contains(string(byName["sweep-grid-altitude-ltan.md"]), "# 二维参数权衡网格报告") {
		t.Fatal("sweep-grid markdown 不是二维网格报告")
	}
	if !strings.Contains(string(byName["sweep-grid-altitude-ltan.json"]), `"x_param": "altitude_m"`) {
		t.Fatal("sweep-grid json 缺少 x_param")
	}
	if !strings.Contains(string(byName["sweep-grid-altitude-ltan.csv"]), "x_param,x_value,y_param,y_value") {
		t.Fatal("sweep-grid csv 缺少表头")
	}
	if pack.Honesty.OutputMarking != "simulated" || pack.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", pack.Honesty)
	}
	if pack.Honesty.SatReq007 != SatReq007NotSatisfied || pack.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", pack.Honesty)
	}
	if !strings.Contains(pack.Honesty.Note, "二维网格") {
		t.Fatal("含 sweep_grids 时应在诚实说明里点名二维网格")
	}
	readme := string(byName["README.md"])
	for _, want := range []string{
		"`sweep-grid-altitude-ltan.md`",
		"`sweep-grid-altitude-ltan.json`",
		"`sweep-grid-altitude-ltan.csv`",
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
	} {
		if !strings.Contains(readme, want) {
			t.Fatalf("README 缺少 %q\n%s", want, readme)
		}
	}
	var decoded TradePackManifest
	if err := json.Unmarshal(byName["manifest.json"], &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Artifacts) != 4 {
		t.Fatalf("manifest 产物数 = %d", len(decoded.Artifacts))
	}
	for i, artifact := range decoded.Artifacts {
		if artifact.Name != wantNames[i] {
			t.Fatalf("manifest 第 %d 份产物 = %s", i, artifact.Name)
		}
		body := byName[artifact.Name]
		if artifact.SHA256 != "sha256:"+core.HashBytes(body) {
			t.Fatalf("%s SHA-256 与文件不一致", artifact.Name)
		}
	}
}

func TestParseTradePackSpecRejectsInvalidSweepGrids(t *testing.T) {
	valid := `"scheme":"a.json","x_param":"altitude_m","x_min":500000,"x_max":600000,"x_steps":3,"y_param":"ltan_hours","y_min":6,"y_max":10.5,"y_steps":3`
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "empty sweep_grids",
			raw:  `{"title":"空网格","sweep_grids":[]}`,
			want: "不能是空数组",
		},
		{
			name: "path traversal id",
			raw:  `{"title":"穿越","sweep_grids":[{"id":"../x",` + valid + `}]}`,
			want: "id",
		},
		{
			name: "duplicate id",
			raw:  `{"title":"重复","sweep_grids":[{"id":"grid",` + valid + `},{"id":"grid",` + valid + `}]}`,
			want: "重复",
		},
		{
			name: "same axis",
			raw:  `{"title":"同名轴","sweep_grids":[{"id":"grid","scheme":"a.json","x_param":"altitude_m","x_min":500000,"x_max":600000,"x_steps":3,"y_param":"altitude_m","y_min":500000,"y_max":600000,"y_steps":3}]}`,
			want: "同名",
		},
		{
			name: "missing x_min",
			raw:  `{"title":"缺下限","sweep_grids":[{"id":"grid","scheme":"a.json","x_param":"altitude_m","x_max":600000,"x_steps":3,"y_param":"ltan_hours","y_min":6,"y_max":10.5,"y_steps":3}]}`,
			want: "x_min",
		},
		{
			name: "steps out of range",
			raw:  `{"title":"步数越界","sweep_grids":[{"id":"grid","scheme":"a.json","x_param":"altitude_m","x_min":500000,"x_max":600000,"x_steps":12,"y_param":"ltan_hours","y_min":6,"y_max":10.5,"y_steps":3}]}`,
			want: "x-steps",
		},
		{
			name: "too many points",
			raw:  `{"title":"点数过多","sweep_grids":[{"id":"grid","scheme":"a.json","x_param":"altitude_m","x_min":500000,"x_max":600000,"x_steps":9,"y_param":"ltan_hours","y_min":6,"y_max":10.5,"y_steps":8}]}`,
			want: "超过上限",
		},
		{
			name: "filename collision with sweep",
			raw:  `{"title":"重名产物","sweeps":[{"id":"grid-altitude","scheme":"a.json","param":"altitude_m","from":500000,"to":600000,"step":50000}],"sweep_grids":[{"id":"altitude",` + valid + `}]}`,
			want: "不得重复",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseTradePackSpec([]byte(tc.raw))
			if err == nil {
				t.Fatal("应拒绝")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误 = %s，期望含 %q", err.Error(), tc.want)
			}
		})
	}
}

func TestRunTradePackSweepGridFailureLeavesNoHalfOutput(t *testing.T) {
	root := doctorRepoRoot(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "pack.json")
	raw := `{
  "title": "越界网格",
  "sweep_grids": [
    {
      "id": "altitude-ltan",
      "scheme": "configs/schemes/scheme-a.json",
      "x_param": "altitude_m",
      "x_min": -1,
      "x_max": 600000,
      "x_steps": 2,
      "y_param": "ltan_hours",
      "y_min": 6,
      "y_max": 10.5,
      "y_steps": 2
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	_, err := RunTradePack(specPath, root, out)
	if err == nil {
		t.Fatal("越界网格应失败")
	}
	if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
		t.Fatal("失败时不应留下输出目录")
	}
}
