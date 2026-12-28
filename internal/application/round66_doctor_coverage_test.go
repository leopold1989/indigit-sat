package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorDistHelpers(t *testing.T) {
	if firstDoctorDistName([]string{"three-vendor-abc.js", "index-abc.js"}, "index-", ".js", "three-vendor") != "index-abc.js" {
		t.Fatal("应跳过 three-vendor 前缀")
	}
	if firstDoctorDistName([]string{"other.js"}, "index-", ".js", "") != "" {
		t.Fatal("没有匹配名应返回空")
	}
	if firstDoctorDistName([]string{"index-abc.css"}, "index-", ".js", "") != "" {
		t.Fatal("后缀不符应跳过")
	}

	if size, err := doctorDistAssetSize(t.TempDir(), ""); err != nil || size != 0 {
		t.Fatalf("空资源名 = %d %v", size, err)
	}
	if _, err := doctorDistAssetSize(t.TempDir(), "missing.js"); err == nil {
		t.Fatal("缺失资源应报错")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index-a.js"), []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	size, err := doctorDistAssetSize(dir, "index-a.js")
	if err != nil || size != 3 {
		t.Fatalf("资源大小 = %d %v", size, err)
	}
	if doctorDistBudgetFile("") != "missing" || doctorDistBudgetFile("index-a.js") != "index-a.js" {
		t.Fatal("预算文件名映射错误")
	}

	if doctorDistLeadingSlashAsset(`<script src="/assets/index.js"></script>`) != "/assets/index.js" {
		t.Fatal("应识别以 / 开头的 src")
	}
	if doctorDistLeadingSlashAsset(`<link href='/assets/index.css'>`) != "/assets/index.css" {
		t.Fatal("应识别以 / 开头的 href")
	}
	if doctorDistLeadingSlashAsset(`<script src="//cdn.example/x.js"></script>`) != "" {
		t.Fatal("协议相对地址不应算根路径资源")
	}
	if doctorDistLeadingSlashAsset(`<script src="/unclosed`) != "/unclosed" {
		t.Fatal("未闭合引号应返回剩余文本")
	}
	if doctorDistLeadingSlashAsset(`<script src="./assets/index.js"></script>`) != "" {
		t.Fatal("相对路径不应命中")
	}
}

func TestListDoctorDistMapsAndAssetChecks(t *testing.T) {
	if _, err := listDoctorDistMaps(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("缺失 assets 目录应报错")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "nested", "a.js.map"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	maps, err := listDoctorDistMaps(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(maps) != 1 || maps[0] != "nested/a.js.map" {
		t.Fatalf("sourcemap 列表 = %#v", maps)
	}

	missing := checkDoctorDistAssets(t.TempDir())
	if missing.OK || !strings.Contains(missing.Detail, "assets/ 不存在或不可读") {
		t.Fatalf("缺失 assets 检查 = %#v", missing)
	}

	notDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(notDir, "assets"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkDoctorDistAssets(notDir)
	if got.OK || !strings.Contains(got.Detail, "assets/ 不是目录") {
		t.Fatalf("assets 不是目录 = %#v", got)
	}

	withMap := t.TempDir()
	if err := os.Mkdir(filepath.Join(withMap, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(withMap, "assets", "index.js.map"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	mapped := checkDoctorDistAssets(withMap)
	if mapped.OK || !strings.Contains(mapped.Detail, "仍有 sourcemap") {
		t.Fatalf("含 sourcemap 检查 = %#v", mapped)
	}
}

func TestCheckDoctorDistBudgetMissingAssets(t *testing.T) {
	got := checkDoctorDistBudget(t.TempDir())
	if got.OK || !strings.Contains(got.Detail, "无法读取 assets/") {
		t.Fatalf("缺失预算目录 = %#v", got)
	}

	dir := t.TempDir()
	assets := filepath.Join(dir, "assets")
	if err := os.Mkdir(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(assets, "skip-dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	empty := checkDoctorDistBudget(dir)
	if empty.OK || !strings.Contains(empty.Detail, "没有主入口") {
		t.Fatalf("空预算目录 = %#v", empty)
	}
}

func TestCheckDoctorWorkbenchFixturesDirAndEmpty(t *testing.T) {
	root := t.TempDir()
	for _, rel := range doctorWorkbenchFixtures {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, doctorWorkbenchFixtures[0]), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, doctorWorkbenchFixtures[1]), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkDoctorWorkbenchFixtures(root)
	if got.OK {
		t.Fatalf("目录与空文件应失败: %#v", got)
	}
	if !strings.Contains(got.Detail, "是目录，不是文件") || !strings.Contains(got.Detail, "是空文件") {
		t.Fatalf("夹具检查详情 = %s", got.Detail)
	}
}

func TestCheckDoctorPresetSchemesMissingRoot(t *testing.T) {
	got := checkDoctorPresetSchemes(t.TempDir(), false)
	if got.OK || !strings.Contains(got.Detail, "configs/schemes/scheme-a.json") {
		t.Fatalf("缺失预设检查 = %#v", got)
	}
}

func TestCheckDoctorDistFixturesMissingFiles(t *testing.T) {
	got := checkDoctorDistFixtures(t.TempDir(), t.TempDir())
	if got.OK || !strings.Contains(got.Detail, "不存在或不可读") {
		t.Fatalf("缺失演示包夹具 = %#v", got)
	}

	root := t.TempDir()
	srcDir := filepath.Join(root, "workbench/public/fixtures")
	for _, name := range doctorDistKeyFixtures {
		target := filepath.Join(srcDir, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	missingDist := checkDoctorDistFixtures(root, t.TempDir())
	if missingDist.OK || !strings.Contains(missingDist.Detail, "dist/fixtures/") {
		t.Fatalf("缺失 dist 夹具 = %#v", missingDist)
	}
}

func TestCheckDoctorDistIndexHTMLProblems(t *testing.T) {
	missing := checkDoctorDistIndexHTML(t.TempDir())
	if missing.OK {
		t.Fatal("缺失 index.html 应失败")
	}
	dir := t.TempDir()
	html := `<script src="/assets/index.js"></script><script src="three-vendor.js"></script>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkDoctorDistIndexHTML(dir)
	if got.OK || !strings.Contains(got.Detail, "以 / 开头") || !strings.Contains(got.Detail, "three-vendor") {
		t.Fatalf("入口问题 = %#v", got)
	}
}
