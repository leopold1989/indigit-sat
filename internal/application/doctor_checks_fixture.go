package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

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
