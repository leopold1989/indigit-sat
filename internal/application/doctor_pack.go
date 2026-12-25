package application

import (
	"fmt"
	"strings"
)

func checkDoctorPack(packDir string) []DoctorCheck {
	verify, verifyErr := VerifyTradePack(packDir)
	summary, summaryErr := BuildTradePackSummary(packDir)
	return []DoctorCheck{
		checkDoctorPackManifest(verifyErr, summaryErr, summary),
		checkDoctorPackIntegrity(verify, verifyErr, summary, summaryErr),
		checkDoctorPackHonesty(verify, verifyErr),
	}
}

func checkDoctorPackManifest(verifyErr, summaryErr error, summary TradePackSummary) DoctorCheck {
	if verifyErr != nil {
		return DoctorCheck{
			ID:     DoctorCheckPackManifest,
			Name:   "资料包目录与清单",
			OK:     false,
			Detail: "资料包目录或 manifest.json 不可读：" + verifyErr.Error(),
		}
	}
	if summaryErr != nil {
		return DoctorCheck{
			ID:     DoctorCheckPackManifest,
			Name:   "资料包目录与清单",
			OK:     false,
			Detail: "资料包目录或 manifest.json 不可读：" + summaryErr.Error(),
		}
	}
	return DoctorCheck{
		ID:     DoctorCheckPackManifest,
		Name:   "资料包目录与清单",
		OK:     true,
		Detail: fmt.Sprintf("资料包目录与 manifest.json 可读。产物数量 %d（含 manifest.json）。", summary.ArtifactCount),
	}
}

func checkDoctorPackIntegrity(verify *TradePackVerifyReport, verifyErr error, summary TradePackSummary, summaryErr error) DoctorCheck {
	if verifyErr != nil {
		return DoctorCheck{
			ID:     DoctorCheckPackIntegrity,
			Name:   "资料包完整性",
			OK:     false,
			Detail: "无法核验产物数与 SHA-256 完整性：" + verifyErr.Error(),
		}
	}
	if summaryErr != nil {
		return DoctorCheck{
			ID:     DoctorCheckPackIntegrity,
			Name:   "资料包完整性",
			OK:     false,
			Detail: "无法核验产物数与 SHA-256 完整性：" + summaryErr.Error(),
		}
	}
	problems := doctorPackFailedDetails(verify, false)
	if len(problems) > 0 {
		return DoctorCheck{
			ID:     DoctorCheckPackIntegrity,
			Name:   "资料包完整性",
			OK:     false,
			Detail: strings.Join(problems, "；"),
		}
	}
	return DoctorCheck{
		ID:     DoctorCheckPackIntegrity,
		Name:   "资料包完整性",
		OK:     true,
		Detail: fmt.Sprintf("%d 份产物（含 manifest.json）的字节数与 SHA-256 与清单一致。", summary.ArtifactCount),
	}
}

func checkDoctorPackHonesty(verify *TradePackVerifyReport, verifyErr error) DoctorCheck {
	if verifyErr != nil {
		return DoctorCheck{
			ID:     DoctorCheckPackHonesty,
			Name:   "资料包诚实边界",
			OK:     false,
			Detail: "无法核验诚实边界：" + verifyErr.Error(),
		}
	}
	problems := doctorPackFailedDetails(verify, true)
	if len(problems) > 0 {
		return DoctorCheck{
			ID:     DoctorCheckPackHonesty,
			Name:   "资料包诚实边界",
			OK:     false,
			Detail: strings.Join(problems, "；"),
		}
	}
	return DoctorCheck{
		ID:     DoctorCheckPackHonesty,
		Name:   "资料包诚实边界",
		OK:     true,
		Detail: "manifest 与 JSON 产物保持 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。",
	}
}

func doctorPackFailedDetails(verify *TradePackVerifyReport, honesty bool) []string {
	if verify == nil {
		return []string{"核验报告为空"}
	}
	var problems []string
	for _, check := range verify.Checks {
		if check.OK {
			continue
		}
		isHonesty := check.Kind == TradePackVerifyKindHonesty
		if honesty != isHonesty {
			continue
		}
		if check.Detail != "" {
			problems = append(problems, check.Detail)
			continue
		}
		problems = append(problems, check.ID)
	}
	return problems
}
