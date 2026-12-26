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

func checkDoctorPresetSchemes(root string) DoctorCheck {
	var problems []string
	for _, rel := range doctorPresetSchemes {
		path := filepath.Join(root, rel)
		scheme, _, err := loadDoctorScheme(path)
		if err != nil {
			problems = append(problems, rel+"："+err.Error())
			continue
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
	return DoctorCheck{
		ID:     DoctorCheckPresetSchemes,
		Name:   "预设方案",
		OK:     true,
		Detail: fmt.Sprintf("4 份预设方案可读并通过领域校验。方案 A 冻结身份 sha256:%s。方案 B 冻结身份 sha256:%s。", doctorSchemeAIdentity, doctorSchemeBIdentity),
	}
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
