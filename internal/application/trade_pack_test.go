package application

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestBuildTradePackDefaultSSOPack(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	beforeA, err := os.ReadFile(filepath.Join(root, "configs/schemes/scheme-a.json"))
	if err != nil {
		t.Fatal(err)
	}
	beforeB, err := os.ReadFile(filepath.Join(root, "configs/schemes/scheme-b.json"))
	if err != nil {
		t.Fatal(err)
	}

	pack, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	afterA, err := os.ReadFile(filepath.Join(root, "configs/schemes/scheme-a.json"))
	if err != nil {
		t.Fatal(err)
	}
	afterB, err := os.ReadFile(filepath.Join(root, "configs/schemes/scheme-b.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(beforeA) != string(afterA) || string(beforeB) != string(afterB) {
		t.Fatal("资料包改写了冻结方案文件")
	}

	wantNames := []string{
		"compare.md",
		"compare.json",
		"batch-compare.md",
		"batch-compare.json",
		"batch-compare.csv",
		"sweep-altitude.md",
		"sweep-altitude.json",
		"sweep-altitude.csv",
		"sweep-ltan.md",
		"sweep-ltan.json",
		"sweep-ltan.csv",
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
		if len(file.Bytes) == 0 {
			t.Fatalf("%s 是空文件", file.Name)
		}
		byName[file.Name] = file.Bytes
	}

	if pack.Honesty.OutputMarking != "simulated" || pack.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("诚实标记 = %#v", pack.Honesty)
	}
	if pack.Honesty.SatReq007 != SatReq007NotSatisfied || pack.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", pack.Honesty)
	}

	rawSpec, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}
	if pack.Manifest.SpecSHA256 != "sha256:"+core.HashBytes(rawSpec) {
		t.Fatalf("spec_sha256 = %s", pack.Manifest.SpecSHA256)
	}
	if pack.Manifest.Title == "" {
		t.Fatal("manifest 缺少 title")
	}
	if len(pack.Manifest.Schemes) != 4 {
		t.Fatalf("去重方案数 = %d", len(pack.Manifest.Schemes))
	}
	if pack.Manifest.Schemes[0].FrozenIdentity != "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("方案 A 冻结身份 = %s", pack.Manifest.Schemes[0].FrozenIdentity)
	}
	if pack.Manifest.Schemes[1].FrozenIdentity != "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f" {
		t.Fatalf("方案 B 冻结身份 = %s", pack.Manifest.Schemes[1].FrozenIdentity)
	}

	var decoded TradePackManifest
	if err := json.Unmarshal(byName["manifest.json"], &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Honesty.OutputMarking != "simulated" || decoded.Honesty.ScientificStatus != "unverified" {
		t.Fatalf("manifest 诚实标记 = %#v", decoded.Honesty)
	}
	if decoded.Honesty.SatReq007 != "not_satisfied" || decoded.Honesty.StageF != "not_met" {
		t.Fatalf("manifest 阶段边界 = %#v", decoded.Honesty)
	}
	if len(decoded.Artifacts) != len(wantNames)-1 {
		t.Fatalf("manifest 产物数 = %d", len(decoded.Artifacts))
	}
	for i, artifact := range decoded.Artifacts {
		if artifact.Name != wantNames[i] {
			t.Fatalf("manifest 第 %d 份产物 = %s", i, artifact.Name)
		}
		body := byName[artifact.Name]
		if artifact.Bytes != len(body) {
			t.Fatalf("%s 字节数 = %d，文件是 %d", artifact.Name, artifact.Bytes, len(body))
		}
		if artifact.SHA256 != "sha256:"+core.HashBytes(body) {
			t.Fatalf("%s SHA-256 与文件不一致", artifact.Name)
		}
	}

	readme := string(byName["README.md"])
	for _, want := range []string{
		pack.Title,
		"output_marking: simulated",
		"scientific_status: unverified",
		"SAT-REQ-007: not_satisfied",
		"Stage F: not_met",
		"sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92",
		"sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f",
		"`compare.md`",
		"`batch-compare.csv`",
		"`sweep-altitude.json`",
		"`sweep-ltan.csv`",
		"`README.md`",
	} {
		if !strings.Contains(readme, want) {
			t.Fatalf("README 缺少 %q\n%s", want, readme)
		}
	}
	if strings.Contains(readme, root) {
		t.Fatal("README 不应含机器绝对路径")
	}
	manifestText := string(byName["manifest.json"])
	if strings.Contains(manifestText, root) {
		t.Fatal("manifest 不应含机器绝对路径")
	}

	compareMD := string(byName["compare.md"])
	if !strings.Contains(compareMD, "# 方案对比报告") || !strings.Contains(compareMD, "13.728951") {
		t.Fatalf("compare.md 不是权威对照报告\n%s", compareMD)
	}
	if !strings.Contains(string(byName["batch-compare.md"]), "# 多方案权衡汇总") {
		t.Fatal("batch-compare.md 不是权衡汇总")
	}
	if !strings.Contains(string(byName["sweep-altitude.md"]), "# 参数扫频报告") {
		t.Fatal("sweep-altitude.md 不是扫频报告")
	}
	if !strings.Contains(string(byName["sweep-ltan.json"]), `"param": "ltan_hours"`) {
		t.Fatal("sweep-ltan.json 参数不是 ltan_hours")
	}
}

func TestTradePackDeterministicAcrossDirectories(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	first := filepath.Join(t.TempDir(), "pack-a")
	second := filepath.Join(t.TempDir(), "pack-b")
	if _, err := RunTradePack(specPath, "", first); err != nil {
		t.Fatal(err)
	}
	if _, err := RunTradePack(specPath, "", second); err != nil {
		t.Fatal(err)
	}
	assertTradePackDirsEqual(t, first, second)
}

func TestTradePackRootResolvesSchemePaths(t *testing.T) {
	root := doctorRepoRoot(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "pack.json")
	spec := `{
  "title": "根目录解析",
  "compare": {
    "a": "configs/schemes/scheme-a.json",
    "b": "configs/schemes/scheme-b.json"
  }
}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	pack, err := BuildTradePack(specPath, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Files) != 4 {
		t.Fatalf("只有 compare 时应有 4 份产物，得到 %d", len(pack.Files))
	}
	if pack.Files[0].Name != "compare.md" || pack.Files[3].Name != "manifest.json" {
		t.Fatalf("产物顺序 = %s ... %s", pack.Files[0].Name, pack.Files[len(pack.Files)-1].Name)
	}
}

func TestParseTradePackSpecRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "empty title",
			raw:  `{"title":"   ","compare":{"a":"a.json","b":"b.json"}}`,
			want: "title",
		},
		{
			name: "empty jobs",
			raw:  `{"title":"空作业"}`,
			want: "至少需要",
		},
		{
			name: "unknown field",
			raw:  `{"title":"未知","compare":{"a":"a.json","b":"b.json"},"extra":1}`,
			want: "JSON 无法解析",
		},
		{
			name: "path traversal id",
			raw:  `{"title":"穿越","sweeps":[{"id":"../x","scheme":"a.json","param":"altitude_m","from":1,"to":2,"step":1}]}`,
			want: "id",
		},
		{
			name: "uppercase id",
			raw:  `{"title":"大写","sweeps":[{"id":"Altitude","scheme":"a.json","param":"altitude_m","from":1,"to":2,"step":1}]}`,
			want: "id",
		},
		{
			name: "empty id",
			raw:  `{"title":"空编号","sweeps":[{"id":"","scheme":"a.json","param":"altitude_m","from":1,"to":2,"step":1}]}`,
			want: "id",
		},
		{
			name: "duplicate id",
			raw:  `{"title":"重复","sweeps":[{"id":"altitude","scheme":"a.json","param":"altitude_m","from":1,"to":2,"step":1},{"id":"altitude","scheme":"a.json","param":"ltan_hours","from":6,"to":7,"step":1}]}`,
			want: "重复",
		},
		{
			name: "invalid param",
			raw:  `{"title":"坏参数","sweeps":[{"id":"altitude","scheme":"a.json","param":"not_a_param","from":1,"to":2,"step":1}]}`,
			want: "param",
		},
		{
			name: "missing sweep from",
			raw:  `{"title":"缺起点","sweeps":[{"id":"altitude","scheme":"a.json","param":"altitude_m","to":2,"step":1}]}`,
			want: "from",
		},
		{
			name: "batch too short",
			raw:  `{"title":"一份","batch_compare":["a.json"]}`,
			want: "至少需要两份方案",
		},
		{
			name: "compare missing b",
			raw:  `{"title":"缺一侧","compare":{"a":"a.json"}}`,
			want: "compare.b",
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

func TestWriteTradePackFailureLeavesNoHalfOutput(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	out := filepath.Join(t.TempDir(), "missing-pack")
	_, err := RunTradePack(filepath.Join(root, "configs/packs/does-not-exist.json"), "", out)
	if err == nil {
		t.Fatal("缺失清单应失败")
	}
	if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
		t.Fatal("失败时不应创建输出目录")
	}

	pack, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteTradePack(out, pack); err == nil {
		t.Fatal("非空输出目录应拒绝")
	}
	kept, err := os.ReadFile(filepath.Join(out, "keep.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(kept) != "keep" {
		t.Fatal("拒绝时不应改写已有输出目录")
	}
}

func TestBuildTradePackRejectsMissingSchemeWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "pack.json")
	raw := `{"title":"缺方案","compare":{"a":"missing-a.json","b":"missing-b.json"}}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	_, err := RunTradePack(specPath, "", out)
	if err == nil {
		t.Fatal("缺方案应失败")
	}
	if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
		t.Fatal("缺方案时不应留下输出目录")
	}
}

func assertTradePackDirsEqual(t *testing.T, first, second string) {
	t.Helper()
	firstEntries, err := os.ReadDir(first)
	if err != nil {
		t.Fatal(err)
	}
	secondEntries, err := os.ReadDir(second)
	if err != nil {
		t.Fatal(err)
	}
	if len(firstEntries) != len(secondEntries) {
		t.Fatalf("两次产物数不同: %d vs %d", len(firstEntries), len(secondEntries))
	}
	for _, entry := range firstEntries {
		left, err := os.ReadFile(filepath.Join(first, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		right, err := os.ReadFile(filepath.Join(second, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if string(left) != string(right) {
			t.Fatalf("%s 两次输出不是逐字节一致", entry.Name())
		}
	}
}
