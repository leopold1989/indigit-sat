package application

import (
	"encoding/json"
	"strings"
	"testing"
)

func loadEclipseReferenceFile(t *testing.T) eclipseReferenceFile {
	t.Helper()
	var file eclipseReferenceFile
	if err := json.Unmarshal(readReference(t), &file); err != nil {
		t.Fatal(err)
	}
	if err := validateEclipseReference(file); err != nil {
		t.Fatalf("已记录夹具应通过校验: %v", err)
	}
	return file
}

func TestValidateEclipseReferenceRejectsHonestyAndToolDrift(t *testing.T) {
	base := loadEclipseReferenceFile(t)
	cases := []struct {
		name string
		edit func(*eclipseReferenceFile)
		want string
	}{
		{"schema", func(f *eclipseReferenceFile) { f.Schema = "other" }, "非权威记录"},
		{"role", func(f *eclipseReferenceFile) { f.Role = "published" }, "非权威记录"},
		{"authority", func(f *eclipseReferenceFile) { f.Authority = true }, "非权威记录"},
		{"replaces", func(f *eclipseReferenceFile) { f.ReplacesPublishedOutput = true }, "非权威记录"},
		{"status", func(f *eclipseReferenceFile) { f.ScientificStatus = "verified" }, "simulated 与 unverified"},
		{"marking", func(f *eclipseReferenceFile) { f.OutputMarking = "measured" }, "simulated 与 unverified"},
		{"validation flag", func(f *eclipseReferenceFile) { f.NotValidationReference = false }, "不是验证参考"},
		{"measured flag", func(f *eclipseReferenceFile) { f.NotMeasured = false }, "不是验证参考"},
		{"tool name", func(f *eclipseReferenceFile) { f.Tool.Name = "gmat" }, "Orekit 13.1.10"},
		{"tool version", func(f *eclipseReferenceFile) { f.Tool.Version = "12.0" }, "Orekit 13.1.10"},
		{"license", func(f *eclipseReferenceFile) { f.Tool.License = "MIT" }, "Orekit 13.1.10"},
		{"hipparchus license", func(f *eclipseReferenceFile) { f.Tool.HipparchusLicense = "MIT" }, "Orekit 13.1.10"},
		{"detector", func(f *eclipseReferenceFile) { f.Tool.Detector = "other" }, "EclipseDetector"},
		{"mode", func(f *eclipseReferenceFile) { f.Tool.Mode = "withPenumbra" }, "EclipseDetector"},
		{"margin", func(f *eclipseReferenceFile) { f.Tool.MarginRad = 0.1 }, "EclipseDetector"},
		{"jar hash", func(f *eclipseReferenceFile) { f.Tool.JarSHA256["orekit-13.1.10.jar"] = "00" }, "散列"},
		{"flattening", func(f *eclipseReferenceFile) { f.Setup.EarthFlattening = 0.003 }, "球地球"},
		{"eccentricity", func(f *eclipseReferenceFile) { f.Setup.Eccentricity = 0.01 }, "球地球"},
		{"sun direction", func(f *eclipseReferenceFile) { f.Setup.SunDirection = "ephemeris" }, "球地球"},
		{"epoch", func(f *eclipseReferenceFile) { f.Setup.Epoch = "J2000" }, "球地球"},
		{"propagator", func(f *eclipseReferenceFile) { f.Setup.Propagator = "NumericalPropagator" }, "球地球"},
		{"max check", func(f *eclipseReferenceFile) { f.Setup.MaxCheckS = 60 }, "事件阈值"},
		{"threshold", func(f *eclipseReferenceFile) { f.Setup.ThresholdS = 1e-3 }, "事件阈值"},
		{"sun radius", func(f *eclipseReferenceFile) { f.Setup.SunRadiusM = 1 }, "事件阈值"},
		{"sun distance", func(f *eclipseReferenceFile) { f.Setup.SunDistanceM = 1 }, "事件阈值"},
		{"few differences", func(f *eclipseReferenceFile) { f.SetupDifferences = f.SetupDifferences[:5] }, "设置差异"},
		{"blank difference", func(f *eclipseReferenceFile) { f.SetupDifferences[0] = "  " }, "设置差异不能为空"},
		{"one case", func(f *eclipseReferenceFile) { f.Cases = f.Cases[:1] }, "方案 A 与方案 B"},
		{"detector role", func(f *eclipseReferenceFile) { f.Cases[0].CylindricalDetectorRole = "published" }, "设置核对"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			file := cloneEclipseReferenceFile(base)
			item.edit(&file)
			err := validateEclipseReference(file)
			if err == nil {
				t.Fatal("应拒绝")
			}
			if !strings.Contains(err.Error(), item.want) {
				t.Fatalf("error = %v, want %q", err, item.want)
			}
		})
	}
}

func TestCheckDurationEventsAndFormatEclipseReferenceRejectsBadFixture(t *testing.T) {
	if err := checkDurationEvents(-1, 0); err == nil {
		t.Fatal("负时长应拒绝")
	}
	if err := checkDurationEvents(0, -1); err == nil {
		t.Fatal("负事件数应拒绝")
	}
	if err := checkDurationEvents(1, 0); err == nil || !strings.Contains(err.Error(), "没有事件时") {
		t.Fatalf("无事件正时长应拒绝: %v", err)
	}
	if err := checkDurationEvents(0, 2); err == nil || !strings.Contains(err.Error(), "有事件时") {
		t.Fatalf("有事件零时长应拒绝: %v", err)
	}
	if err := checkDurationEvents(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := checkDurationEvents(10, 2); err != nil {
		t.Fatal(err)
	}

	file := loadEclipseReferenceFile(t)
	file.Cases[1].Events = 0
	file.Cases[1].ReferenceEclipseDurationS = 12
	if err := validateEclipseReference(file); err == nil {
		t.Fatal("方案 B 事件与时长不一致应拒绝")
	}
	file = loadEclipseReferenceFile(t)
	file.Cases[0].CylindricalDetectorEvents = 1
	file.Cases[0].CylindricalDetectorDurationS = 0
	if err := validateEclipseReference(file); err == nil {
		t.Fatal("圆柱检测器事件与时长不一致应拒绝")
	}

	s, hash := load(t, "../../configs/schemes/scheme-a.json")
	if _, err := FormatEclipseReferenceWithPorts(s, hash, readReference(t), Ports{}); err == nil {
		t.Fatal("空端口应拒绝")
	}
	if _, err := FormatEclipseReference(s, hash, []byte("{")); err == nil {
		t.Fatal("坏夹具字节应先因散列不符被拒绝")
	}
	if _, err := FormatEclipseReferenceWithPorts(s, hash, []byte("not-json"), Ports{}); err == nil {
		t.Fatal("空端口应先拒绝")
	}

	ports, err := DefaultPorts()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FormatEclipseReferenceWithPorts(s, "short", readReference(t), ports); err == nil {
		t.Fatal("缺少源哈希应拒绝运行")
	}

	if _, ok := markedByName(nil, "eclipse_duration_s"); ok {
		t.Fatal("空发表量不应命中")
	}
	result, err := Run(s, hash)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := markedByName(result.Values, "eclipse_duration_s")
	if !ok || got != 0 {
		t.Fatalf("方案 A 地影时长 = %g present=%v", got, ok)
	}
}

func cloneEclipseReferenceFile(file eclipseReferenceFile) eclipseReferenceFile {
	out := file
	if file.Tool.JarSHA256 != nil {
		out.Tool.JarSHA256 = make(map[string]string, len(file.Tool.JarSHA256))
		for key, value := range file.Tool.JarSHA256 {
			out.Tool.JarSHA256[key] = value
		}
	}
	out.Cases = append([]refCase(nil), file.Cases...)
	out.SetupDifferences = append([]string(nil), file.SetupDifferences...)
	return out
}
