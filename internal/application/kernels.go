package application

import (
	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/kernel"
	"github.com/leopold1989/indigit-sat/internal/models/environment"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
	"github.com/leopold1989/indigit-sat/internal/models/thermal"
)

// authoritativeKernels 返回发表路径上的三份第一方内核。
// 具体类型写在这里。发表入口 Run 与 RunSweep 不接收外部实现，也不扫描目录。
// compare、compare-factor、apply-case 和 validation-record 都经 Run 走到这里。
// 契约测试经 *WithPorts 注入实现，不改变这条发表门。
func authoritativeKernels() (environment.Illumination, thermal.NodeEnvelope, ledger.PowerLedger, error) {
	light := environment.CylindricalUmbra{}
	heat := thermal.SteadyNodesEnvelope{}
	book := ledger.Composer{}
	if err := kernel.RequireAuthoritative(light, kernel.IlluminationID); err != nil {
		return nil, nil, nil, err
	}
	if err := kernel.RequireAuthoritative(heat, kernel.ThermalEnvelopeID); err != nil {
		return nil, nil, nil, err
	}
	if err := kernel.RequireAuthoritative(book, kernel.PowerLedgerID); err != nil {
		return nil, nil, nil, err
	}
	return light, heat, book, nil
}

func illuminationInputs(s core.Scheme) environment.Inputs {
	return environment.Inputs{
		AltitudeM:           s.Orbit.AltitudeM.Value,
		NodalLocalTimeH:     s.Orbit.NodalLocalTimeH.Value,
		EarthRadiusM:        s.Assumptions.EarthRadiusM.Value,
		Mu:                  s.Assumptions.MuM3S2.Value,
		J2:                  s.Assumptions.J2.Value,
		SunSyncPeriodS:      s.Assumptions.SunSyncPeriodS.Value,
		SolarDeclinationRad: s.Assumptions.SolarDeclinationRad.Value,
	}
}
