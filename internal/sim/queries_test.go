package sim_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestPaginatedViewModelQueriesBilingualAndCompactMoney(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(808, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     20_000_000,
		StartingEducation:   75,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Buy an equity, bond, item, and advance 1 tick to populate opportunities and chronicle.
	mktID := eng.State.Entities.ByKind(kernel.KindMarket)[0]
	deuID := eng.State.Entities.ByKind(kernel.KindCountry)[0]
	mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 2})
	mustApply(t, eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: deuID, Principal: 500_000})
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}

	for _, lang := range []string{"en", "ru"} {
		hud := eng.QueryHUD(lang, "main")
		if hud.AgeYears != 18 || hud.CityName == "" || hud.CountryISO3 != "DEU" {
			t.Fatalf("unexpected HUD (%s): %+v", lang, hud)
		}
		desk := eng.QueryDesk(lang, 10)
		if len(desk.Opportunities) == 0 || len(desk.Chronicle) == 0 {
			t.Fatalf("expected non-empty desk (%s): opps=%d chron=%d", lang, len(desk.Opportunities), len(desk.Chronicle))
		}
		mkts := eng.QueryMarkets(lang, 0, 12)
		if len(mkts.Equities) != 12 || len(mkts.Bonds) != 6 {
			t.Fatalf("unexpected paginated markets (%s): eq=%d bonds=%d", lang, len(mkts.Equities), len(mkts.Bonds))
		}
		ch := eng.QueryCharacter(lang)
		if len(ch.Careers) < 8 || len(ch.OwnedItems) != 1 {
			t.Fatalf("unexpected character query (%s): careers=%d items=%d", lang, len(ch.Careers), len(ch.OwnedItems))
		}
		world := eng.QueryWorld(lang)
		if len(world.Countries) != 6 || len(world.Cities) != 8 {
			t.Fatalf("unexpected world query (%s): c=%d ci=%d", lang, len(world.Countries), len(world.Cities))
		}
	}

	if got := sim.FormatCompactMoney(250_000_000, "$"); got != "$2.50M" {
		t.Fatalf("expected $2.50M, got %q", got)
	}
	if got := sim.FormatCompactMoney(-1_500_000, "€"); got != "-€15,000" {
		t.Fatalf("expected -€15,000, got %q", got)
	}
	if got := sim.FormatCompactMoney(300_000_000_000, "$"); got != "$3.00B" {
		t.Fatalf("expected $3.00B, got %q", got)
	}
	if got := sim.FormatHumanDuration(26, "en"); got != "2y 2m" {
		t.Fatalf("expected 2y 2m, got %q", got)
	}
	if got := sim.FormatHumanDuration(26, "ru"); got != "2 г. 2 мес." {
		t.Fatalf("expected 2 г. 2 мес., got %q", got)
	}

	// Verify QueryLifeSummary reports biography and eligible heirs on death in both EN and RU.
	eng.State.Entities.Get(eng.State.ActiveActorID).Alive = false
	sumEN := eng.QueryLifeSummary("en")
	sumRU := eng.QueryLifeSummary("ru")
	if sumEN.Alive || sumEN.FullName == "" || len(sumEN.Heirs) == 0 || !sumEN.Heirs[0].Eligible || len(sumEN.Milestones) == 0 {
		t.Fatalf("unexpected EN life summary: %+v", sumEN)
	}
	if sumRU.Alive || sumRU.FullName == "" || len(sumRU.Heirs) == 0 {
		t.Fatalf("unexpected RU life summary: %+v", sumRU)
	}
}
