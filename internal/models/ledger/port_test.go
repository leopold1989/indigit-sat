package ledger

import (
	"testing"

	"github.com/leopold1989/indigit-sat/internal/kernel"
)

func TestComposerMatchesCompose(t *testing.T) {
	var port PowerLedger = Composer{}
	if port.ID() != kernel.PowerLedgerID || port.Role() != kernel.RoleAuthoritative {
		t.Fatalf("身份 %s %s", port.ID(), port.Role())
	}
	if err := kernel.RequireAuthoritative(port, kernel.PowerLedgerID); err != nil {
		t.Fatal(err)
	}
	in := Inputs{
		SunlitFraction:              0.75,
		EclipseDurationS:            1500,
		ArrayGenerationW:            10,
		BusLoadW:                    4,
		BodyTemperatureLowK:         250,
		BodyTemperatureHighK:        300,
		BodyTemperatureLowPresent:   true,
		BodyTemperatureHighPresent:  true,
		ArrayTemperatureLowK:        280,
		ArrayTemperatureHighK:       290,
		ArrayTemperatureLowPresent:  true,
		ArrayTemperatureHighPresent: true,
	}
	got, err := port.Compose(in)
	if err != nil {
		t.Fatal(err)
	}
	want, err := Compose(in)
	if err != nil {
		t.Fatal(err)
	}
	if got.PowerTotalW != want.PowerTotalW || got.PowerTotalPresent != want.PowerTotalPresent || len(got.Terms) != len(want.Terms) {
		t.Fatalf("端口 %+v，函数 %+v", got, want)
	}
	for i := range got.Terms {
		if got.Terms[i] != want.Terms[i] {
			t.Fatalf("项 %d 端口 %+v，函数 %+v", i, got.Terms[i], want.Terms[i])
		}
	}
}
