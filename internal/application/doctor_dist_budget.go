package application

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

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
