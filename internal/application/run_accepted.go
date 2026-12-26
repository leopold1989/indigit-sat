package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/attitude"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/power"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

// runAccepted 假定方案已经通过 core.Validate。
// 扫频在写出「未通过方案校验」之后走这里，避免同一点再校验一次。
func runAccepted(s core.Scheme, sourceSHA256 string, ports Ports) (Result, error) {
	identity, _, err := core.Identity(s)
	if err != nil {
		return Result{}, err
	}
	built, err := geometry.Surfaces(s)
	if err != nil {
		return Result{}, err
	}
	est, err := ports.Illumination.Evaluate(illuminationInputs(s))
	if err != nil {
		return Result{}, err
	}
	heat := ports.Thermal
	ledgerPort := ports.Ledger
	baseGrid, err := environment.SampleGrid(environment.SamplesPerOrbit)
	if err != nil {
		return Result{}, err
	}
	fineN := environment.RefinementSamplesPerOrbit
	if fineN <= baseGrid.Count {
		return Result{}, fmt.Errorf("时间细化的样本数必须多于发表样本")
	}
	solar := s.Assumptions.SolarConstantWM2.Value
	load, err := resolveBusLoad(s, est.SunlitFraction)
	if err != nil {
		return Result{}, err
	}
	eclipseLoad := s.Assumptions.EclipseLoadW.Value
	sunlitLoad := s.Assumptions.SunlitLoadW.Value
	surfaces, err := attitude.Express(built, s.Assumptions.AttitudeMode.Mode)
	if err != nil {
		return Result{}, err
	}
	pointing := s.Assumptions.ArrayPointing.Mode
	coeff, err := power.SharedEfficiencyTemperatureCoeff(surfaces)
	if err != nil {
		return Result{}, err
	}
	arrayBody, conductance, arrayRadiator, err := core.EffectiveConductances(s.Assumptions)
	if err != nil {
		return Result{}, err
	}
	baseHeat := thermal.Request{
		Surfaces:           surfaces,
		Estimate:           est,
		Solar:              solar,
		Albedo:             s.Assumptions.Albedo.Value,
		EarthIR:            s.Assumptions.EarthIRWM2.Value,
		BusLoad:            load,
		Samples:            baseGrid.Count,
		Pointing:           pointing,
		ArrayBodyWPerK:     arrayBody,
		BodyRadiatorWPerK:  conductance,
		ArrayRadiatorWPerK: arrayRadiator,
	}
	fineHeat := baseHeat
	fineHeat.Samples = fineN
	var generated, fineGenerated float64
	if coeff == 0 {
		// 系数为 0 时不读取温度，与端口加入之前相同。
		generated, err = power.OrbitAverageWattsN(surfaces, est, solar, baseGrid.Count, pointing)
		if err != nil {
			return Result{}, err
		}
		fineGenerated, err = power.OrbitAverageWattsN(surfaces, est, solar, fineN, pointing)
		if err != nil {
			return Result{}, err
		}
	} else {
		// 一次电修正：温度来自常效率残差，不把修正后的效率写回热账，也不再解温度。
		// 帆板到本体导热为 0 时，所读温度仍是孤立帆板节点。
		// 导热为正时，所读温度是该样本上耦合后的帆板节点。
		// 帆板到散热面导热为正时，所读温度是该样本上网络求解后的帆板节点。
		baseTemps, err := heat.ArraySamples(baseHeat)
		if err != nil {
			return Result{}, err
		}
		generated, err = power.OrbitAverageCorrectedN(surfaces, est, solar, baseGrid.Count, pointing, arrayNodeSamples(baseTemps))
		if err != nil {
			return Result{}, err
		}
		fineTemps, err := heat.ArraySamples(fineHeat)
		if err != nil {
			return Result{}, err
		}
		fineGenerated, err = power.OrbitAverageCorrectedN(surfaces, est, solar, fineN, pointing, arrayNodeSamples(fineTemps))
		if err != nil {
			return Result{}, err
		}
	}
	return runAcceptedResult(s, identity, sourceSHA256, heat, ledgerPort, baseGrid, fineN, load, eclipseLoad, sunlitLoad, surfaces, pointing, solar, est, baseHeat, fineHeat, generated, fineGenerated, arrayBody, arrayRadiator)
}
