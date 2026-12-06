package social

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestWHVSocialMultiplierActiveOnlyOnWorkingHoliday(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(141, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "usd"})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	pcPlain := modern.PersonComponent{ResidenceCountryID: deu.ID}
	if mult := whvSocialMult(ctx, pcPlain); mult != 1.0 {
		t.Fatalf("expected 1.0x without WHV, got %v", mult)
	}
	pcWHV := modern.PersonComponent{
		ResidenceCountryID: deu.ID,
		ActiveVisas: []modern.VisaRecord{{
			CountryISO3: "DEU", CountryID: deu.ID, Kind: modern.VisaWorkingHoliday,
			GrantedAtTick: 0, ExpiresAtTick: 12, WorkRight: modern.WorkRightSeasonal,
		}},
	}
	if mult := whvSocialMult(ctx, pcWHV); mult != 2.2 {
		t.Fatalf("expected 2.2x with active WHV, got %v", mult)
	}
}
