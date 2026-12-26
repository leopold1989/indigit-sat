package application

import (
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func validateEclipseReference(file eclipseReferenceFile) error {
	if file.Schema != "indigit-sat.eclipse-reference/v0" || file.Role != "reference_only" || file.Authority || file.ReplacesPublishedOutput {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考夹具必须是单独标记的非权威记录"}
	}
	if file.ScientificStatus != core.ScientificStatusUnverified || file.OutputMarking != core.OutputMarkingSimulated || !file.NotValidationReference || !file.NotMeasured {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考夹具必须标记 simulated 与 unverified，并且不是验证参考"}
	}
	if file.Tool.Name != "orekit" || file.Tool.Version != "13.1.10" || file.Tool.License != "Apache-2.0" || file.Tool.HipparchusLicense != "Apache-2.0" {
		return &core.InputError{Path: "eclipse_reference", Reason: "这份切片只接受已记录的 Orekit 13.1.10 参考"}
	}
	if file.Tool.Detector != "org.orekit.propagation.events.EclipseDetector" || file.Tool.Mode != "withUmbra" || file.Tool.MarginRad != 0 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考检测器必须是角裕度为 0 的 EclipseDetector 本影"}
	}
	if file.Tool.JarSHA256["orekit-13.1.10.jar"] != OrekitRuntimeJarSHA256 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考夹具里的 Orekit jar 散列与已记录的下载字节不符"}
	}
	if file.Setup.EarthFlattening != 0 || file.Setup.Eccentricity != 0 || file.Setup.SunDirection != "fixed_inertial_plus_x" || file.Setup.Epoch != "none" || file.Setup.Propagator != "KeplerianPropagator" {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考设置与已记录的球地球、固定太阳方向和开普勒传播不一致"}
	}
	if file.Setup.MaxCheckS != 600 || file.Setup.ThresholdS != 1e-6 || file.Setup.SunRadiusM != 6.957e8 || file.Setup.SunDistanceM != 149597870700 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考设置里的事件阈值或太阳常数与已记录的运行不一致"}
	}
	if len(file.SetupDifferences) < 6 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考夹具缺少已记录的设置差异"}
	}
	for _, line := range file.SetupDifferences {
		if strings.TrimSpace(line) == "" {
			return &core.InputError{Path: "eclipse_reference", Reason: "设置差异不能为空"}
		}
	}
	if len(file.Cases) != 2 {
		return &core.InputError{Path: "eclipse_reference", Reason: "这份切片只记录方案 A 与方案 B 两条轨道"}
	}
	for _, item := range file.Cases {
		if item.CylindricalDetectorRole != "setup_check_not_published" {
			return &core.InputError{Path: "eclipse_reference", Reason: "圆柱检测器只是设置核对，不能标成发表对照"}
		}
		if err := checkDurationEvents(item.ReferenceEclipseDurationS, item.Events); err != nil {
			return err
		}
		if err := checkDurationEvents(item.CylindricalDetectorDurationS, item.CylindricalDetectorEvents); err != nil {
			return err
		}
	}
	return nil
}

func checkDurationEvents(duration float64, events int) error {
	if duration < 0 || events < 0 {
		return &core.InputError{Path: "eclipse_reference", Reason: "参考地影时长或事件数不是非负的"}
	}
	if events == 0 && duration != 0 {
		return &core.InputError{Path: "eclipse_reference", Reason: "没有事件时参考时长必须是 0"}
	}
	if events > 0 && duration <= 0 {
		return &core.InputError{Path: "eclipse_reference", Reason: "有事件时参考时长必须为正"}
	}
	return nil
}

func orbitMatchesReference(s core.Scheme, setup refSetup) bool {
	a := s.Assumptions
	return a.EarthRadiusM.Value == setup.EarthRadiusM &&
		a.MuM3S2.Value == setup.MuM3S2 &&
		a.J2.Value == setup.J2 &&
		a.SunSyncPeriodS.Value == setup.SunSyncPeriodS &&
		a.SolarDeclinationRad.Value == setup.SolarDeclinationRad
}

func matchReferenceCase(s core.Scheme, cases []refCase) (refCase, error) {
	var found []refCase
	for _, item := range cases {
		if item.AltitudeM == s.Orbit.AltitudeM.Value && item.NodalLocalTimeH == s.Orbit.NodalLocalTimeH.Value {
			found = append(found, item)
		}
	}
	if len(found) != 1 {
		return refCase{}, &core.InputError{Path: "eclipse_reference", Reason: "这份参考夹具没有这一条轨道的记录，不另算参考时长"}
	}
	return found[0], nil
}
