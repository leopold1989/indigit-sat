package application

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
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

// doctorDistKeyFixtures 是演示包要与仓库 public/fixtures 逐字节对照的关键已发表夹具。
// 名单与 check-demo-bundle.ts 的 keyFixtures、因素夹具、工况夹具和 extraFixtures 对齐。
var doctorDistKeyFixtures = []string{
	"compare.txt",
	"compare.json",
	"scheme-a.json",
	"scheme-b.json",
	"export-a.txt",
	"export-b.txt",
	"imaging-access.json",
	"batch-compare.json",
	"sweep-altitude.json",
	"sweep-ltan.json",
	"sweep-grid-altitude-ltan.json",
	"compare-altitude.txt",
	"compare-ltan.txt",
	"compare-attitude.txt",
	"compare-array-pointing.txt",
	"compare-battery.txt",
	"compare-battery-usable-fraction.txt",
	"compare-battery-charge-discharge-efficiency.txt",
	"compare-radiator.txt",
	"compare-array-area.txt",
	"compare-array-cell-efficiency.txt",
	"compare-array-efficiency-temperature-coeff.txt",
	"compare-array-packing-factor.txt",
	"compare-iam.txt",
	"compare-eol.txt",
	"compare-line-loss.txt",
	"compare-design-margin.txt",
	"compare-array-solar-absorptance.txt",
	"compare-array-substrate-solar-absorptance.txt",
	"compare-eclipse-load.txt",
	"compare-radiator-emissivity.txt",
	"compare-radiator-solar-absorptance.txt",
	"compare-albedo.txt",
	"compare-earth-ir.txt",
	"compare-sunlit-load.txt",
	"compare-solar-declination.txt",
	"compare-array-ir-emissivity.txt",
	"compare-body-solar-absorptance.txt",
	"compare-body-ir-emissivity.txt",
	"compare-body-radiator-conductance.txt",
	"compare-array-body-conductance.txt",
	"case-hottest.txt",
	"case-coldest.txt",
	"case-unpowered.txt",
	"reference-eclipse.txt",
	"launch-constraint.txt",
	"coverage.txt",
	"compare-conductance-network.txt",
	"isl.txt",
	"validation-record.txt",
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

func checkDoctorDistBudget(distDir string) DoctorCheck {
	assetsDir := filepath.Join(distDir, "assets")
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		return DoctorCheck{
			ID:     DoctorCheckDistBudget,
			Name:   "演示包体积预算",
			OK:     false,
			Detail: "无法读取 assets/：" + err.Error(),
		}
	}
	var jsNames, cssNames []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		switch {
		case strings.HasSuffix(name, ".js"):
			jsNames = append(jsNames, name)
		case strings.HasSuffix(name, ".css"):
			cssNames = append(cssNames, name)
		}
	}
	sort.Strings(jsNames)
	sort.Strings(cssNames)

	entryName := firstDoctorDistName(jsNames, "index-", ".js", "three-vendor")
	cssName := firstDoctorDistName(cssNames, "index-", ".css", "")
	vendorName := firstDoctorDistName(jsNames, "three-vendor-", ".js", "")

	var problems []string
	entryBytes, entryErr := doctorDistAssetSize(assetsDir, entryName)
	cssBytes, cssErr := doctorDistAssetSize(assetsDir, cssName)
	vendorBytes, vendorErr := doctorDistAssetSize(assetsDir, vendorName)
	if entryName == "" {
		problems = append(problems, "没有主入口 index-*.js")
	} else if entryErr != nil {
		problems = append(problems, "无法读取主入口 "+entryName)
	} else if entryBytes > doctorDistEntryJSBudgetBytes {
		problems = append(problems, fmt.Sprintf("主入口 %s 是 %d 字节，超过预算 %d 字节", entryName, entryBytes, doctorDistEntryJSBudgetBytes))
	}
	if cssName == "" {
		problems = append(problems, "没有主 CSS index-*.css")
	} else if cssErr != nil {
		problems = append(problems, "无法读取主 CSS "+cssName)
	} else if cssBytes > doctorDistMainCSSBudgetBytes {
		problems = append(problems, fmt.Sprintf("主 CSS %s 是 %d 字节，超过预算 %d 字节", cssName, cssBytes, doctorDistMainCSSBudgetBytes))
	}
	if vendorName == "" {
		problems = append(problems, "没有懒加载 three-vendor-*.js")
	} else if vendorErr != nil {
		problems = append(problems, "无法读取懒加载 "+vendorName)
	} else if vendorBytes > doctorDistThreeVendorBudgetBytes {
		problems = append(problems, fmt.Sprintf("懒加载 %s 是 %d 字节，超过预算 %d 字节", vendorName, vendorBytes, doctorDistThreeVendorBudgetBytes))
	}

	detail := fmt.Sprintf(
		"主入口 %s %d / %d 字节；主 CSS %s %d / %d 字节；懒加载 %s %d / %d 字节。",
		doctorDistBudgetFile(entryName), entryBytes, doctorDistEntryJSBudgetBytes,
		doctorDistBudgetFile(cssName), cssBytes, doctorDistMainCSSBudgetBytes,
		doctorDistBudgetFile(vendorName), vendorBytes, doctorDistThreeVendorBudgetBytes,
	)
	if len(problems) > 0 {
		return DoctorCheck{
			ID:     DoctorCheckDistBudget,
			Name:   "演示包体积预算",
			OK:     false,
			Detail: strings.Join(problems, "；") + "。" + detail,
		}
	}
	return DoctorCheck{
		ID:     DoctorCheckDistBudget,
		Name:   "演示包体积预算",
		OK:     true,
		Detail: detail,
	}
}

func checkDoctorDistFixtures(root, distDir string) DoctorCheck {
	var problems []string
	matched := 0
	for _, name := range doctorDistKeyFixtures {
		src := filepath.Join(root, "workbench/public/fixtures", name)
		dst := filepath.Join(distDir, "fixtures", name)
		want, err := os.ReadFile(src)
		if err != nil {
			problems = append(problems, "仓库夹具 workbench/public/fixtures/"+name+" 不存在或不可读")
			continue
		}
		got, err := os.ReadFile(dst)
		if err != nil {
			problems = append(problems, "dist/fixtures/"+name+" 不存在或不可读")
			continue
		}
		if string(got) != string(want) {
			problems = append(problems, "dist/fixtures/"+name+" 与仓库 workbench/public/fixtures/"+name+" 不是逐字节一致")
			continue
		}
		matched++
	}
	if len(problems) > 0 {
		return DoctorCheck{
			ID:     DoctorCheckDistFixtures,
			Name:   "演示包夹具逐字节一致性",
			OK:     false,
			Detail: strings.Join(problems, "；"),
		}
	}
	return DoctorCheck{
		ID:     DoctorCheckDistFixtures,
		Name:   "演示包夹具逐字节一致性",
		OK:     true,
		Detail: fmt.Sprintf("%d 份关键已发表夹具与仓库 workbench/public/fixtures/ 逐字节一致。", matched),
	}
}

func listDoctorDistMaps(assetsDir string) ([]string, error) {
	var maps []string
	err := filepath.Walk(assetsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if strings.HasSuffix(info.Name(), ".map") {
			rel, relErr := filepath.Rel(assetsDir, path)
			if relErr != nil {
				rel = info.Name()
			}
			maps = append(maps, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(maps)
	return maps, nil
}

func firstDoctorDistName(names []string, prefix, suffix, excludePrefix string) string {
	for _, name := range names {
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
			continue
		}
		if excludePrefix != "" && strings.HasPrefix(name, excludePrefix) {
			continue
		}
		return name
	}
	return ""
}

func doctorDistAssetSize(assetsDir, name string) (int64, error) {
	if name == "" {
		return 0, nil
	}
	info, err := os.Stat(filepath.Join(assetsDir, name))
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func doctorDistBudgetFile(name string) string {
	if name == "" {
		return "missing"
	}
	return name
}

func doctorDistLeadingSlashAsset(html string) string {
	for _, attr := range []string{"src", "href"} {
		for _, quote := range []byte{'"', '\''} {
			needle := attr + "=" + string(quote) + "/"
			idx := strings.Index(html, needle)
			if idx < 0 {
				continue
			}
			rest := html[idx+len(attr)+2:]
			end := strings.IndexByte(rest, quote)
			if end < 0 {
				return rest
			}
			value := rest[:end]
			if strings.HasPrefix(value, "//") {
				continue
			}
			return value
		}
	}
	return ""
}
