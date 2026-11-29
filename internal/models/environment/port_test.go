package environment

import (
	"testing"

	"github.com/leopold1989/indigit-sat/internal/kernel"
)

func TestCylindricalUmbraMatchesEvaluate(t *testing.T) {
	var port Illumination = CylindricalUmbra{}
	if port.ID() != kernel.IlluminationID || port.Role() != kernel.RoleAuthoritative {
		t.Fatalf("身份 %s %s", port.ID(), port.Role())
	}
	if err := kernel.RequireAuthoritative(port, kernel.IlluminationID); err != nil {
		t.Fatal(err)
	}
	in := Inputs{
		AltitudeM:           500000,
		NodalLocalTimeH:     12,
		EarthRadiusM:        6378137,
		Mu:                  3.986004418e14,
		J2:                  0.00108263,
		SunSyncPeriodS:      31556925.2,
		SolarDeclinationRad: 0,
	}
	direct, err := Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	got, err := port.Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	if got != direct {
		t.Fatalf("端口结果 %+v，函数结果 %+v", got, direct)
	}
}
