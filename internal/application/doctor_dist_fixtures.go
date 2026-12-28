package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// doctorDistKeyFixtures 是演示包要与仓库 public/fixtures 逐字节对照的关键已发表夹具。
// 名单与 check-demo-bundle.ts 的 keyFixtures、因素夹具、工况夹具和 extraFixtures 对齐。
var doctorDistKeyFixtures = []string{
	"catalog/gp-catnr-39084.csv",
	"catalog/gp-catnr-25544.csv",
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
	"screening/grid-3u.json",
	"screening/pair/checks-3u.json",
	"screening/pair/checks-6u.json",
	"screening/pair/sweep-3u-ltan.json",
	"screening/pair/sweep-6u-ltan.json",
	"screening/pair/sweep-grid-3u.json",
	"screening/pair/sweep-grid-6u.json",
	"screening/scheme-3u-dd.json",
	"screening/scheme-6u-dd.json",
	"screening/scheme-a.json",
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
		if len(want) == 0 {
			problems = append(problems, "仓库夹具 workbench/public/fixtures/"+name+" 是空文件")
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
