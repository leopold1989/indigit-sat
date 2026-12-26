package application

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	doctorDistEntryJSBudgetBytes     = 200 * 1024
	doctorDistMainCSSBudgetBytes     = 45 * 1024
	doctorDistThreeVendorBudgetBytes = 700 * 1024
)

// doctorDistAbsoluteRootRefs 与 workbench/src/check-demo-bundle.ts 的绝对根路径针一致。
var doctorDistAbsoluteRootRefs = []string{
	`"/fixtures/"`,
	`'/fixtures/'`,
	`"/assets/"`,
	`'/assets/'`,
}

func checkDoctorDist(root, distDir string) []DoctorCheck {
	return []DoctorCheck{
		checkDoctorDistIndexHTML(distDir),
		checkDoctorDistAssets(distDir),
		checkDoctorDistBudget(distDir),
		checkDoctorDistFixtures(root, distDir),
	}
}

func checkDoctorDistIndexHTML(distDir string) DoctorCheck {
	path := filepath.Join(distDir, "index.html")
	body, err := os.ReadFile(path)
	if err != nil {
		return DoctorCheck{
			ID:     DoctorCheckDistIndexHTML,
			Name:   "演示包入口",
			OK:     false,
			Detail: "index.html 不存在或不可读",
		}
	}
	html := string(body)
	var problems []string
	for _, needle := range doctorDistAbsoluteRootRefs {
		if strings.Contains(html, needle) {
			problems = append(problems, "仍有绝对根路径引用 "+needle)
		}
	}
	if rooted := doctorDistLeadingSlashAsset(html); rooted != "" {
		problems = append(problems, "仍有以 / 开头的资源链接 "+rooted)
	}
	if strings.Contains(html, "three-vendor") {
		problems = append(problems, "静态引用 three-vendor")
	}
	if len(problems) > 0 {
		return DoctorCheck{
			ID:     DoctorCheckDistIndexHTML,
			Name:   "演示包入口",
			OK:     false,
			Detail: "index.html " + strings.Join(problems, "；"),
		}
	}
	return DoctorCheck{
		ID:     DoctorCheckDistIndexHTML,
		Name:   "演示包入口",
		OK:     true,
		Detail: "index.html 存在，不含 \"/fixtures/\"、\"/assets/\" 等绝对根路径，且不静态引用 three-vendor。",
	}
}

func checkDoctorDistAssets(distDir string) DoctorCheck {
	assetsDir := filepath.Join(distDir, "assets")
	info, err := os.Stat(assetsDir)
	if err != nil {
		return DoctorCheck{
			ID:     DoctorCheckDistAssets,
			Name:   "演示包资源目录",
			OK:     false,
			Detail: "assets/ 不存在或不可读",
		}
	}
	if !info.IsDir() {
		return DoctorCheck{
			ID:     DoctorCheckDistAssets,
			Name:   "演示包资源目录",
			OK:     false,
			Detail: "assets/ 不是目录",
		}
	}
	maps, err := listDoctorDistMaps(assetsDir)
	if err != nil {
		return DoctorCheck{
			ID:     DoctorCheckDistAssets,
			Name:   "演示包资源目录",
			OK:     false,
			Detail: "assets/ 无法列出：" + err.Error(),
		}
	}
	if len(maps) > 0 {
		return DoctorCheck{
			ID:     DoctorCheckDistAssets,
			Name:   "演示包资源目录",
			OK:     false,
			Detail: "assets/ 仍有 sourcemap：" + strings.Join(maps, "、"),
		}
	}
	return DoctorCheck{
		ID:     DoctorCheckDistAssets,
		Name:   "演示包资源目录",
		OK:     true,
		Detail: "assets/ 存在且不含 .map sourcemap。",
	}
}
