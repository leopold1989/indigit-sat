package application

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestParseTradePackPresetSchemeRefAcceptsCanonicalIDs(t *testing.T) {
	for _, id := range []string{"scheme-a", "scheme-b", "scheme-6u-dd", "scheme-6u-am"} {
		got, ok, err := parseTradePackPresetSchemeRef("compare.a", "preset:"+id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if !ok || got != id {
			t.Fatalf("%s 解析 = %s ok=%v", id, got, ok)
		}
	}
	id, ok, err := parseTradePackPresetSchemeRef("compare.a", "../schemes/scheme-a.json")
	if err != nil || ok || id != "" {
		t.Fatalf("磁盘路径不应被当成 preset: id=%s ok=%v err=%v", id, ok, err)
	}
}

func TestParseTradePackPresetSchemeRefRejectsIllegalValues(t *testing.T) {
	cases := []string{
		"preset:",
		"preset:scheme-unknown",
		"preset:Scheme-A",
		"PRESET:scheme-a",
		" preset:scheme-a",
		"preset:scheme-a ",
		"preset: scheme-a",
		"preset:../scheme-a",
		"preset:scheme-a/../scheme-b",
		`preset:scheme-a\..\scheme-b`,
		"preset:scheme-a.json",
	}
	for _, value := range cases {
		_, ok, err := parseTradePackPresetSchemeRef("compare.a", value)
		if err == nil {
			t.Fatalf("%q 应拒绝", value)
		}
		if !ok {
			t.Fatalf("%q 应识别为 preset: 引用", value)
		}
		if !IsTradePackPresetRefError(err) {
			t.Fatalf("%q 错误类型 = %T", value, err)
		}
		if !strings.Contains(err.Error(), "preset:") && !strings.Contains(err.Error(), "compare.a") {
			t.Fatalf("%q 错误不可读: %v", value, err)
		}
	}
}

func TestBuildTradePackPresetRefsMatchDiskSchemes(t *testing.T) {
	root := doctorRepoRoot(t)
	disk, err := BuildTradePack(filepath.Join(root, "configs/packs/default-sso-trade-pack.json"), "")
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	specPath := filepath.Join(dir, "preset-refs.json")
	raw := `{
  "title": "默认太阳同步轨道权衡资料包",
  "compare": {
    "a": "preset:scheme-a",
    "b": "preset:scheme-b"
  },
  "batch_compare": [
    "preset:scheme-a",
    "preset:scheme-b",
    "preset:scheme-6u-dd",
    "preset:scheme-6u-am"
  ],
  "sweeps": [
    {
      "id": "altitude",
      "scheme": "preset:scheme-a",
      "param": "altitude_m",
      "from": 450000,
      "to": 650000,
      "step": 25000
    },
    {
      "id": "ltan",
      "scheme": "preset:scheme-a",
      "param": "ltan_hours",
      "from": 6,
      "to": 12,
      "step": 1
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if string(tradePackFileBytes(t, disk, "compare.json")) != string(tradePackFileBytes(t, got, "compare.json")) {
		t.Fatal("preset: 对照产物与磁盘方案不一致")
	}
	if string(tradePackFileBytes(t, disk, "batch-compare.json")) != string(tradePackFileBytes(t, got, "batch-compare.json")) {
		t.Fatal("preset: 权衡表产物与磁盘方案不一致")
	}
	if string(tradePackFileBytes(t, disk, "sweep-altitude.json")) != string(tradePackFileBytes(t, got, "sweep-altitude.json")) {
		t.Fatal("preset: 扫频产物与磁盘方案不一致")
	}
	if got.Honesty.SatReq007 != SatReq007NotSatisfied || got.Honesty.StageF != StageFNotMet {
		t.Fatalf("阶段边界 = %#v", got.Honesty)
	}
}

func TestBuildTradePackMixesPresetRefsAndDiskPaths(t *testing.T) {
	root := doctorRepoRoot(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "mixed.json")
	raw := `{
  "title": "混用预设与磁盘方案",
  "compare": {
    "a": "preset:scheme-a",
    "b": "` + filepath.ToSlash(filepath.Join(root, "configs/schemes/scheme-b.json")) + `"
  },
  "batch_compare": [
    "preset:scheme-a",
    "` + filepath.ToSlash(filepath.Join(root, "configs/schemes/scheme-b.json")) + `"
  ],
  "sweeps": [
    {
      "id": "altitude",
      "scheme": "preset:scheme-a",
      "param": "altitude_m",
      "from": 450000,
      "to": 500000,
      "step": 25000
    }
  ],
  "sweep_grids": [
    {
      "id": "alt-ltan",
      "scheme": "` + filepath.ToSlash(filepath.Join(root, "configs/schemes/scheme-a.json")) + `",
      "x_param": "altitude_m",
      "x_min": 500000,
      "x_max": 550000,
      "x_steps": 2,
      "y_param": "ltan_hours",
      "y_min": 6,
      "y_max": 7.5,
      "y_steps": 2
    }
  ],
  "scheme_summaries": [
    {
      "id": "scheme-a",
      "scheme": "preset:scheme-a"
    }
  ],
  "scheme_diffs": [
    {
      "id": "a-vs-b",
      "base": "preset:scheme-a",
      "head": "` + filepath.ToSlash(filepath.Join(root, "configs/schemes/scheme-b.json")) + `"
    }
  ]
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	pack, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Files) != 17 {
		t.Fatalf("产物数 = %d", len(pack.Files))
	}
	summary := string(tradePackFileBytes(t, pack, "scheme-summary-scheme-a.json"))
	if !strings.Contains(summary, `"source": "preset:scheme-a"`) {
		t.Fatalf("方案卡未保留 preset: 标签\n%s", summary)
	}
	diff := string(tradePackFileBytes(t, pack, "scheme-diff-a-vs-b.json"))
	if !strings.Contains(diff, `"path": "preset:scheme-a"`) {
		t.Fatalf("方案差异未保留 preset: 标签\n%s", diff)
	}
}

func TestBuildTradePackRejectsIllegalPresetRefWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "bad.json")
	raw := `{
  "title": "非法预设引用",
  "compare": {
    "a": "preset:scheme-unknown",
    "b": "preset:scheme-b"
  }
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "out")
	pack, err := RunTradePack(specPath, "", outDir)
	if err == nil {
		t.Fatal("非法 preset: 应失败")
	}
	if !IsTradePackPresetRefError(err) {
		t.Fatalf("错误类型 = %T %v", err, err)
	}
	assertZeroTradePack(t, pack)
	if _, statErr := os.Stat(outDir); !os.IsNotExist(statErr) {
		t.Fatal("失败时不应留下输出目录")
	}
}

func TestBuildTradePackFilePathSpecStaysByteCompatible(t *testing.T) {
	root := doctorRepoRoot(t)
	specPath := filepath.Join(root, "configs/packs/default-sso-trade-pack.json")
	first, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildTradePack(specPath, "")
	if err != nil {
		t.Fatal(err)
	}
	assertTradePackBytesEqual(t, first, second)
	if len(first.Files) != 13 {
		t.Fatalf("默认资料包产物数 = %d", len(first.Files))
	}
}

func TestBuildTradePackPresetRefsRace(t *testing.T) {
	root := doctorRepoRoot(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "race.json")
	raw := `{
  "title": "并发 preset 引用",
  "compare": {
    "a": "preset:scheme-a",
    "b": "` + filepath.ToSlash(filepath.Join(root, "configs/schemes/scheme-b.json")) + `"
  }
}`
	if err := os.WriteFile(specPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}

	const workers = 4
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	packs := make([]TradePack, workers)
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wg.Done()
			pack, err := BuildTradePack(specPath, "")
			if err != nil {
				errs <- err
				return
			}
			packs[index] = pack
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	for i := 1; i < workers; i++ {
		assertTradePackBytesEqual(t, packs[0], packs[i])
	}
}
