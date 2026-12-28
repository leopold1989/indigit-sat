package application

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func checkDoctorGoRuntime() DoctorCheck {
	version := runtime.Version()
	platform := runtime.GOOS + "/" + runtime.GOARCH
	ok := version != "" && runtime.GOOS != "" && runtime.GOARCH != ""
	detail := fmt.Sprintf("runtime.Version()=%s，GOOS=%s，GOARCH=%s", version, runtime.GOOS, runtime.GOARCH)
	if !ok {
		detail = "Go 运行时信息不完整：" + detail
	}
	return DoctorCheck{
		ID:     DoctorCheckGoRuntime,
		Name:   "Go 运行时",
		OK:     ok,
		Detail: detail + "。平台 " + platform + "。",
	}
}

func checkDoctorPresetSchemes(root string, all bool) DoctorCheck {
	files := doctorPresetSchemes
	var sources map[string]string
	if all {
		catalog, err := BuildPresetCatalog()
		if err != nil {
			return DoctorCheck{ID: DoctorCheckPresetSchemes, Name: "预设方案", Detail: "无法读取内置预设清单，" + err.Error()}
		}
		files = make([]string, 0, catalog.Count)
		sources = make(map[string]string, catalog.Count)
		for _, entry := range catalog.Presets {
			rel := "configs/schemes/" + entry.PresetID + ".json"
			files = append(files, rel)
			sources[rel] = entry.SourceSHA256
		}
	}
	var problems []string
	for _, rel := range files {
		path := filepath.Join(root, rel)
		scheme, hash, err := loadDoctorScheme(path)
		if err != nil {
			problems = append(problems, rel+"："+err.Error())
			continue
		}
		if all && prefixedSHA256(hash) != sources[rel] {
			problems = append(problems, rel+" 与内置预设的源文件 SHA-256 不一致")
		}
		switch rel {
		case "configs/schemes/scheme-a.json":
			if err := matchDoctorIdentity(scheme, doctorSchemeAIdentity); err != nil {
				problems = append(problems, "方案 A 冻结身份："+err.Error())
			}
		case "configs/schemes/scheme-b.json":
			if err := matchDoctorIdentity(scheme, doctorSchemeBIdentity); err != nil {
				problems = append(problems, "方案 B 冻结身份："+err.Error())
			}
		}
	}
	if len(problems) > 0 {
		return DoctorCheck{
			ID:     DoctorCheckPresetSchemes,
			Name:   "预设方案",
			OK:     false,
			Detail: strings.Join(problems, "；"),
		}
	}
	detail := fmt.Sprintf("%d 份预设方案可读并通过领域校验。方案 A 冻结身份 sha256:%s。方案 B 冻结身份 sha256:%s。", len(files), doctorSchemeAIdentity, doctorSchemeBIdentity)
	if all {
		detail += "全部源文件 SHA-256 与内置预设一致。"
	}
	return DoctorCheck{ID: DoctorCheckPresetSchemes, Name: "预设方案", OK: true, Detail: detail}
}

func checkDoctorAuthorizedFactors() DoctorCheck {
	n := len(AuthorizedFactorNames)
	if n != 30 {
		return DoctorCheck{
			ID:     DoctorCheckAuthorizedFactors,
			Name:   "授权因素",
			OK:     false,
			Detail: fmt.Sprintf("授权因素总数是 %d，锁定值是 30", n),
		}
	}
	seen := make(map[string]bool, n)
	for _, name := range AuthorizedFactorNames {
		if name == "" || seen[name] {
			return DoctorCheck{
				ID:     DoctorCheckAuthorizedFactors,
				Name:   "授权因素",
				OK:     false,
				Detail: "授权因素名单含空名或重复项",
			}
		}
		seen[name] = true
	}
	return DoctorCheck{
		ID:     DoctorCheckAuthorizedFactors,
		Name:   "授权因素",
		OK:     true,
		Detail: "授权因素总数等于 30。",
	}
}

func checkDoctorWorkbenchFixtures(root string) DoctorCheck {
	var problems []string
	for _, rel := range doctorWorkbenchFixtures {
		path := filepath.Join(root, rel)
		info, err := os.Stat(path)
		if err != nil {
			problems = append(problems, rel+" 不存在或不可读")
			continue
		}
		if info.IsDir() {
			problems = append(problems, rel+" 是目录，不是文件")
			continue
		}
		if info.Size() == 0 {
			problems = append(problems, rel+" 是空文件")
		}
	}
	if len(problems) > 0 {
		return DoctorCheck{
			ID:     DoctorCheckWorkbenchFixtures,
			Name:   "工作台夹具",
			OK:     false,
			Detail: strings.Join(problems, "；"),
		}
	}
	return DoctorCheck{
		ID:     DoctorCheckWorkbenchFixtures,
		Name:   "工作台夹具",
		OK:     true,
		Detail: "compare.txt、batch-compare.json、sweep-altitude.json、sweep-ltan.json 与 sweep-grid-altitude-ltan.json 存在且非空。",
	}
}
