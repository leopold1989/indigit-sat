package application

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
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
// 二者都为空时，报告与未指定 --dist / --pack 时逐字节一致。
type DoctorOptions struct {
	DistDir string `json:"dist_dir,omitempty"`
	PackDir string `json:"pack_dir,omitempty"`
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
		checkDoctorPresetSchemes(root),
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

func checkDoctorFixtureBytes(root string, ports Ports, portsErr error) DoctorCheck {
	var problems []string
	if portsErr != nil {
		problems = append(problems, "夹具逐字节一致性：内核端口不可用："+portsErr.Error())
	} else {
		if err := compareDoctorBatchCompareFixture(root, ports); err != nil {
			problems = append(problems, err.Error())
		}
		if err := compareDoctorSweepFixture(root, ports, "workbench/public/fixtures/sweep-altitude.json", SweepParamAltitudeM, doctorSweepAltitudeFrom, doctorSweepAltitudeTo, doctorSweepAltitudeStep, 9); err != nil {
			problems = append(problems, err.Error())
		}
		if err := compareDoctorSweepFixture(root, ports, "workbench/public/fixtures/sweep-ltan.json", SweepParamLTANHours, doctorSweepLTANFrom, doctorSweepLTANTo, doctorSweepLTANStep, 7); err != nil {
			problems = append(problems, err.Error())
		}
		if err := compareDoctorSweepGridFixture(root, ports); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if len(problems) > 0 {
		return DoctorCheck{
			ID:     DoctorCheckFixtureBytes,
			Name:   "夹具逐字节一致性",
			OK:     false,
			Detail: strings.Join(problems, "；"),
		}
	}
	return DoctorCheck{
		ID:     DoctorCheckFixtureBytes,
		Name:   "夹具逐字节一致性",
		OK:     true,
		Detail: "batch-compare.json、sweep-altitude.json（450000 到 650000，步长 25000，9 点）、sweep-ltan.json（6 到 12，步长 1，7 点）与 sweep-grid-altitude-ltan.json（altitude_m 500000 到 600000、5 步，ltan_hours 6 到 12、5 步，25 点）与当前 Go 计算结果逐字节一致。",
	}
}

func compareDoctorBatchCompareFixture(root string, ports Ports) error {
	inputs := make([]BatchSchemeInput, 0, len(doctorPresetSchemes))
	for _, rel := range doctorPresetSchemes {
		scheme, hash, err := loadDoctorScheme(filepath.Join(root, rel))
		if err != nil {
			return fmt.Errorf("batch-compare.json：无法读取 %s：%s", rel, err.Error())
		}
		inputs = append(inputs, BatchSchemeInput{
			Scheme:       scheme,
			SourceSHA256: hash,
			Label:        scheme.ID,
		})
	}
	report, err := RunBatchCompareWithPorts(inputs, ports)
	if err != nil {
		return fmt.Errorf("batch-compare.json：RunBatchCompare 未完成：%s", err.Error())
	}
	got, err := FormatBatchCompareReportJSON(report)
	if err != nil {
		return fmt.Errorf("batch-compare.json：JSON 无法写出：%s", err.Error())
	}
	return compareDoctorFixtureBytes(root, "workbench/public/fixtures/batch-compare.json", got)
}

func compareDoctorSweepFixture(root string, ports Ports, rel, param string, from, to, step float64, points int) error {
	scheme, hash, err := loadDoctorScheme(filepath.Join(root, "configs/schemes/scheme-a.json"))
	if err != nil {
		return fmt.Errorf("%s：无法读取方案 A：%s", filepath.Base(rel), err.Error())
	}
	report, err := RunSweepWithPorts(SweepParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		Param:        param,
		From:         from,
		To:           to,
		Step:         step,
	}, ports)
	if err != nil {
		return fmt.Errorf("%s：RunSweep 未完成：%s", filepath.Base(rel), err.Error())
	}
	if report.PointCount != points {
		return fmt.Errorf("%s：采样点数是 %d，期望 %d", filepath.Base(rel), report.PointCount, points)
	}
	got, err := FormatSweepReportJSON(report)
	if err != nil {
		return fmt.Errorf("%s：JSON 无法写出：%s", filepath.Base(rel), err.Error())
	}
	return compareDoctorFixtureBytes(root, rel, got)
}

func compareDoctorSweepGridFixture(root string, ports Ports) error {
	const rel = "workbench/public/fixtures/sweep-grid-altitude-ltan.json"
	scheme, hash, err := loadDoctorScheme(filepath.Join(root, "configs/schemes/scheme-a.json"))
	if err != nil {
		return fmt.Errorf("%s：无法读取方案 A：%s", filepath.Base(rel), err.Error())
	}
	report, err := RunSweepGridWithPorts(SweepGridParams{
		Scheme:       scheme,
		SourceSHA256: hash,
		XParam:       SweepParamAltitudeM,
		XMin:         doctorSweepGridXMin,
		XMax:         doctorSweepGridXMax,
		XSteps:       doctorSweepGridXSteps,
		YParam:       SweepParamLTANHours,
		YMin:         doctorSweepGridYMin,
		YMax:         doctorSweepGridYMax,
		YSteps:       doctorSweepGridYSteps,
	}, ports)
	if err != nil {
		return fmt.Errorf("%s：RunSweepGrid 未完成：%s", filepath.Base(rel), err.Error())
	}
	if report.PointCount != 25 {
		return fmt.Errorf("%s：网格点数是 %d，期望 25", filepath.Base(rel), report.PointCount)
	}
	got, err := FormatSweepGridReportJSON(report)
	if err != nil {
		return fmt.Errorf("%s：JSON 无法写出：%s", filepath.Base(rel), err.Error())
	}
	return compareDoctorFixtureBytes(root, rel, got)
}

func compareDoctorFixtureBytes(root, rel, got string) error {
	published, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		return fmt.Errorf("%s：无法读取已发表夹具", filepath.Base(rel))
	}
	if string(published) != got {
		return fmt.Errorf("%s 与当前 Go 计算结果不是逐字节一致", filepath.Base(rel))
	}
	return nil
}

func loadDoctorScheme(path string) (core.Scheme, string, error) {
	scheme, hash, err := schemejson.Load(path)
	if err != nil {
		return core.Scheme{}, "", err
	}
	if err := CheckRecordedBusLoad(scheme); err != nil {
		return core.Scheme{}, "", err
	}
	return scheme, hash, nil
}

func matchDoctorIdentity(scheme core.Scheme, want string) error {
	got, _, err := core.Identity(scheme)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("得到 sha256:%s，锁定值是 sha256:%s", got, want)
	}
	return nil
}

// FormatDoctorReportMarkdown 写出简洁的中文自检报告。
func FormatDoctorReportMarkdown(report DoctorReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 仓库自检\n\n")
	fmt.Fprintf(&b, "- 命令: `%s`\n", doctorHeadline)
	fmt.Fprintf(&b, "- 根目录: `%s`\n", report.Root)
	fmt.Fprintf(&b, "- Go 版本: `%s`\n", report.GoVersion)
	fmt.Fprintf(&b, "- 平台: `%s`\n", report.Platform)
	fmt.Fprintf(&b, "- 总体: %s\n", reportOverallWord(report.OK))
	fmt.Fprintf(&b, "- 通过: %d\n", report.Passed)
	fmt.Fprintf(&b, "- 失败: %d\n", report.Failed)
	fmt.Fprintf(&b, "- 合计: %d\n\n", report.Total)

	fmt.Fprintf(&b, "## 检查项\n\n")
	fmt.Fprintf(&b, "| 编号 | 名称 | 结果 | 详情 |\n")
	fmt.Fprintf(&b, "|---|---|---|---|\n")
	for _, check := range report.Checks {
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", check.ID, check.Name, doctorCheckWord(check.OK), check.Detail)
	}
	fmt.Fprintf(&b, "\n")

	writeHonestyMarkdown(&b, report.Honesty)
	return b.String()
}

// FormatDoctorReportJSON 写出确定性 JSON。字段顺序由结构体决定。
func FormatDoctorReportJSON(report DoctorReport) (string, error) {
	return encodeReportJSON(report)
}

func doctorCheckWord(ok bool) string {
	if ok {
		return "通过"
	}
	return "失败"
}
