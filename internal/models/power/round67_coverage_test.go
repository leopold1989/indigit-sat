package power

import (
	"math"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	umath "github.com/leopold1989/indigit-sat/internal/math"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
)

func TestRound67OrbitAverageRejectsContributionErrors(t *testing.T) {
	badEta := zenithWing()
	badEta.CellEfficiency = 1.2
	badEta.EOLDegradation = 0.1
	if _, err := OrbitAverageWattsN([]geometry.Surface{badEta}, environment.Estimate{}, 1000, 4, core.ArrayPointingBodyFixed); err == nil {
		t.Fatal("寿命末期之后效率超出 [0, 1] 应拒绝轨道平均")
	}

	if _, err := OrbitAverageWattsN([]geometry.Surface{zenithWing()}, environment.Estimate{BetaRad: math.NaN()}, 1000, 4, core.ArrayPointingSunFacing); err == nil {
		t.Fatal("非有限太阳方向应拒绝轨道平均")
	}
}

func TestRound67EclipseEnergyRejectsSharedFactorMismatch(t *testing.T) {
	unequalIAM := []geometry.Surface{zenithWing(), zenithWing()}
	unequalIAM[1].IamB0 = 1
	if _, err := EclipseGenerationEnergyJ(unequalIAM, environment.Estimate{EclipseHalfAngleRad: 1}, 1000, 8, core.ArrayPointingBodyFixed, 100); err == nil {
		t.Fatal("两翼入射角修正系数不同应拒绝地影发电能量")
	}

	unequalLoss := []geometry.Surface{zenithWing(), zenithWing()}
	unequalLoss[1].LineLossFraction = 0.1
	if _, err := EclipseGenerationEnergyJ(unequalLoss, environment.Estimate{EclipseHalfAngleRad: 1}, 1000, 8, core.ArrayPointingBodyFixed, 100); err == nil {
		t.Fatal("两翼线损分数不同应拒绝地影发电能量")
	}

	unequalMargin := []geometry.Surface{zenithWing(), zenithWing()}
	unequalMargin[1].DesignMarginFraction = 0.1
	if _, err := EclipseGenerationEnergyJ(unequalMargin, environment.Estimate{EclipseHalfAngleRad: 1}, 1000, 8, core.ArrayPointingBodyFixed, 100); err == nil {
		t.Fatal("两翼设计裕度分数不同应拒绝地影发电能量")
	}
}

func TestRound67InstantWattsRejectsContributionAndDeliveryErrors(t *testing.T) {
	noon := environment.SunDirection(0, 0)
	badEta := zenithWing()
	badEta.CellEfficiency = 1.2
	badEta.EOLDegradation = 0.1
	if _, err := InstantWatts([]geometry.Surface{badEta}, noon, 1000, core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("寿命末期之后效率超出 [0, 1] 应拒绝样本发电")
	}

	unequalLoss := []geometry.Surface{zenithWing(), zenithWing()}
	unequalLoss[1].LineLossFraction = 0.1
	if _, err := InstantWatts(unequalLoss, noon, 1000, core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("两翼线损分数不同应拒绝样本发电")
	}

	unequalMargin := []geometry.Surface{zenithWing(), zenithWing()}
	unequalMargin[1].DesignMarginFraction = 0.1
	if _, err := InstantWatts(unequalMargin, noon, 1000, core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("两翼设计裕度分数不同应拒绝样本发电")
	}
}

func TestRound67ContributionHelpersRejectBrokenIncidence(t *testing.T) {
	wing := zenithWing()
	if _, err := contributionW(wing, umath.Vec3{Z: -2}, 1000, core.ArrayPointingSunFacing, false); err == nil {
		t.Fatal("非单位太阳方向应拒绝发电贡献")
	}

	badIAM := wing
	badIAM.IamB0 = 6
	if _, err := contributionW(badIAM, environment.SunDirection(0, 0), 1000, core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("超范围入射角修正系数应拒绝发电贡献")
	}

	badEta := wing
	badEta.CellEfficiency = 1.2
	badEta.EOLDegradation = 0.1
	if _, err := contributionW(badEta, environment.SunDirection(0, 0), 1000, core.ArrayPointingBodyFixed, false); err == nil {
		t.Fatal("寿命末期之后效率超出 [0, 1] 应拒绝发电贡献")
	}

	if _, err := IncidenceScale(math.SmallestNonzeroFloat64, 5); err == nil {
		t.Fatal("过小入射余弦应拒绝非有限入射角修正")
	}
	if _, err := directBeam(math.MaxFloat64, 1); err == nil {
		t.Fatal("非有限直射因子应拒绝")
	}
	if _, err := deliveredElectrical(math.Inf(1), 0.05, 0); err == nil {
		t.Fatal("非有限线损后发电应拒绝")
	}
}

func TestRound67CorrectedAverageRejectsBrokenInputs(t *testing.T) {
	temps := []ArrayNodeSample{{Kelvin: AssumedEfficiencyReferenceK, Present: true}}
	unequalEOL := []geometry.Surface{coeffWing(), coeffWing()}
	unequalEOL[1].EOLDegradation = 0.1
	if _, err := OrbitAverageCorrectedN(unequalEOL, environment.Estimate{}, 1000, 1, core.ArrayPointingSunFacing, temps); err == nil {
		t.Fatal("两翼寿命末期退化分数不同应拒绝温度修正平均")
	}

	unequalLoss := []geometry.Surface{coeffWing(), coeffWing()}
	unequalLoss[1].LineLossFraction = 0.2
	if _, err := OrbitAverageCorrectedN(unequalLoss, environment.Estimate{}, 1000, 1, core.ArrayPointingSunFacing, temps); err == nil {
		t.Fatal("两翼线损分数不同应拒绝温度修正平均")
	}

	if _, err := OrbitAverageCorrectedN([]geometry.Surface{coeffWing()}, environment.Estimate{}, math.Inf(1), 1, core.ArrayPointingSunFacing, temps); err == nil {
		t.Fatal("非有限太阳常数应拒绝温度修正平均")
	}

	if _, err := contributionCorrected(coeffWing(), umath.Vec3{Z: -2}, 1000, core.ArrayPointingSunFacing, false, temps[0], -0.005); err == nil {
		t.Fatal("非单位太阳方向应拒绝温度修正贡献")
	}

	badIAM := coeffWing()
	badIAM.IamB0 = -1
	if _, err := contributionCorrected(badIAM, environment.SunDirection(0, 0), 1000, core.ArrayPointingBodyFixed, false, temps[0], -0.005); err == nil {
		t.Fatal("超范围入射角修正系数应拒绝温度修正贡献")
	}

	if _, err := contributionCorrected(coeffWing(), environment.SunDirection(0, 0), 1000, core.ArrayPointingSunFacing, false, temps[0], -0.004); err == nil {
		t.Fatal("温度系数与共同值不一致应拒绝温度修正贡献")
	}
}
