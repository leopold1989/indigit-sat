package application

import (
	"runtime"
	"strings"
)

const (
	doctorHeadline = "indigit-sat doctor"

	DoctorCheckGoRuntime         = "go_runtime"
	DoctorCheckPresetSchemes     = "preset_schemes"
	DoctorCheckAuthorizedFactors = "authorized_factors"
	DoctorCheckWorkbenchFixtures = "workbench_fixtures"
	DoctorCheckFixtureBytes      = "fixture_bytes"
	DoctorCheckDistIndexHTML     = "dist_index_html"
	DoctorCheckDistAssets        = "dist_assets"
	DoctorCheckDistBudget        = "dist_budget"
	DoctorCheckDistFixtures      = "dist_fixtures"
	DoctorCheckPackManifest      = "pack_manifest"
	DoctorCheckPackIntegrity     = "pack_integrity"
	DoctorCheckPackHonesty       = "pack_honesty"

	doctorSchemeAIdentity = "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"
	doctorSchemeBIdentity = "fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"

	doctorSweepAltitudeFrom = 450000
	doctorSweepAltitudeTo   = 650000
	doctorSweepAltitudeStep = 25000
	doctorSweepLTANFrom     = 6
	doctorSweepLTANTo       = 12
	doctorSweepLTANStep     = 1

	doctorSweepGridXMin   = 500000
	doctorSweepGridXMax   = 600000
	doctorSweepGridXSteps = 5
	doctorSweepGridYMin   = 6
	doctorSweepGridYMax   = 12
	doctorSweepGridYSteps = 5
)

// doctorPresetSchemes 是自检要读取的四份预设方案，顺序固定。
var doctorPresetSchemes = []string{
	"configs/schemes/scheme-a.json",
	"configs/schemes/scheme-b.json",
	"configs/schemes/scheme-6u-dd.json",
	"configs/schemes/scheme-6u-am.json",
}

// doctorWorkbenchFixtures 是自检要求存在且非空的工作台夹具，顺序固定。
var doctorWorkbenchFixtures = []string{
	"workbench/public/fixtures/compare.txt",
	"workbench/public/fixtures/batch-compare.json",
	"workbench/public/fixtures/sweep-altitude.json",
	"workbench/public/fixtures/sweep-ltan.json",
	"workbench/public/fixtures/sweep-grid-altitude-ltan.json",
}

// DoctorCheck 是一项只读自检。ok 只表示这一项工程核对是否成立。
type DoctorCheck struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// DoctorReport 是 sat doctor 的只读自检报告。
// 全部检查基于真实 Go 计算与本地文件，不改仓库文件。
type DoctorReport struct {
	OK        bool          `json:"ok"`
	Passed    int           `json:"passed"`
	Failed    int           `json:"failed"`
	Total     int           `json:"total"`
	Root      string        `json:"root"`
	GoVersion string        `json:"go_version"`
	Platform  string        `json:"platform"`
	Checks    []DoctorCheck `json:"checks"`
	Honesty   ReportHonesty `json:"honesty"`
}

// DoctorOptions 是 sat doctor 的可选核验参数。
// DistDir 为空时不追加演示包检查。PackDir 为空时不追加资料包检查。
// AllPresets 为 false 时沿用四方案检查，零值保持原输出。
type DoctorOptions struct {
	AllPresets bool   `json:"all_presets,omitempty"`
	DistDir    string `json:"dist_dir,omitempty"`
	PackDir    string `json:"pack_dir,omitempty"`
}

// RunDoctor 对 root 做只读自检。检查顺序固定。
// 它读取方案、因素登记和已发表夹具，并调用真实的 RunBatchCompare、RunSweep 与 RunSweepGrid。
// 不改源文件。通过只说明这次工程核对成立，不是科学验收。
// 发表路径使用 DefaultPorts 的三份第一方内核。
func RunDoctor(root string) DoctorReport {
	return RunDoctorWithOptions(root, DoctorOptions{})
}

// RunDoctorWithOptions 对 root 做只读自检。DistDir 非空时追加演示包只读核验。
// PackDir 非空时追加离线资料包只读核验。
func RunDoctorWithOptions(root string, opts DoctorOptions) DoctorReport {
	ports, err := DefaultPorts()
	if err != nil {
		return runDoctorReport(root, Ports{}, err, opts)
	}
	return RunDoctorWithPortsAndOptions(root, ports, opts)
}

// RunDoctorWithPorts 用调用方给出的内核端口做只读自检。
// 夹具逐字节核验走 RunBatchCompareWithPorts、RunSweepWithPorts 与 RunSweepGridWithPorts。
// 端口缺字段或端口报错时，对应检查项标记失败并在 Detail 中报告错误，不 panic。
func RunDoctorWithPorts(root string, ports Ports) DoctorReport {
	return RunDoctorWithPortsAndOptions(root, ports, DoctorOptions{})
}

// RunDoctorWithPortsAndOptions 用调用方给出的内核端口做只读自检。
// DistDir 非空时追加演示包只读核验，不改演示包目录。
// PackDir 非空时追加离线资料包只读核验，不改资料包目录。
func RunDoctorWithPortsAndOptions(root string, ports Ports, opts DoctorOptions) DoctorReport {
	return runDoctorReport(root, ports, requirePorts(ports), opts)
}

func runDoctorReport(root string, ports Ports, portsErr error, opts DoctorOptions) DoctorReport {
	if root == "" {
		root = "."
	}
	report := DoctorReport{
		Root:      root,
		GoVersion: runtime.Version(),
		Platform:  runtime.GOOS + "/" + runtime.GOARCH,
		Honesty:   defaultReportHonesty(reportHonestyLead + "这些数字不是测量，也不是独立验证参考。自检通过只说明这次工程核对成立，不是科学验收。"),
	}
	report.Checks = []DoctorCheck{
		checkDoctorGoRuntime(),
		checkDoctorPresetSchemes(root, opts.AllPresets),
		checkDoctorAuthorizedFactors(),
		checkDoctorWorkbenchFixtures(root),
		checkDoctorFixtureBytes(root, ports, portsErr),
	}
	if distDir := strings.TrimSpace(opts.DistDir); distDir != "" {
		report.Checks = append(report.Checks, checkDoctorDist(root, distDir)...)
	}
	if packDir := strings.TrimSpace(opts.PackDir); packDir != "" {
		report.Checks = append(report.Checks, checkDoctorPack(packDir)...)
	}
	report.Total = len(report.Checks)
	for _, check := range report.Checks {
		if check.OK {
			report.Passed++
		} else {
			report.Failed++
		}
	}
	report.OK = report.Failed == 0 && report.Total > 0
	return report
}
