package career

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2210ArtsSportsOlympicsPensionAndFandomTick(t *testing.T) {
	t.Parallel()

	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(22101, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.Clock.Tick = 12
	bus := kernel.NewEventBus()

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:kor", Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:household:KOR", Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, DefID: "modern:treasury:KOR", Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, kernel.ReserveCurrency, 500_000_000, "test:init_pool")
	_ = ws.Ledger.Mint(0, tr.ID, kernel.ReserveCurrency, 500_000_000, "test:init_treasury")
	_ = kernel.SetComponent(country, comps, modern.CompCountry, modern.CountryComponent{
		ISO3:            "KOR",
		Currency:        kernel.ReserveCurrency,
		CPIIndex:        1.0,
		HouseholdPoolID: hh.ID,
		TreasuryID:      tr.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:seoul", Alive: true})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		DefID:     "modern:person:player",
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statEducation: 75, statHealth: 85, statReputation: 25, statStress: 20},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, kernel.ReserveCurrency, 1_000_000, "test:actor_cash")

	_ = kernel.SetComponent(actor, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears:           22,
		ResidenceCountryID: country.ID,
		ResidenceCityID:    city.ID,
		IdolCareer: &modern.IdolCareerState{
			Active:         true,
			Stage:          modern.IdolStageTrainee,
			AgencyTier:     modern.IdolAgencyBig,
			VocalSkill:     40,
			DanceSkill:     40,
			TraineeDebtUSD: 250_000,
		},
		Symphony: &modern.SymphonyCareerState{
			Active:            true,
			ChairRank:         modern.SymphonyChairPrincipal,
			OrchestraTier:     modern.SymphonyTierNational,
			MonthlyStipendUSD: 800_000,
		},
		SportsProfile: &modern.SportsCareerState{
			Active:                   true,
			ProTeamLeagueID:          modern.ProLeagueKBO,
			ContractYearsLeft:        2,
			ContractAnnualUSD:        12_000_000,
			OlympicGold:              1,
			OlympicPensionPoints:     90,
			OlympicPensionMonthlyUSD: 85_000,
		},
		FavoriteClub: &modern.FavoriteClubState{
			ClubID:             "fc_seoul",
			Sport:              modern.ClubSportFootball,
			SeasonTicketActive: true,
		},
	})

	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: comps}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career Tick (trainee + active): %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, comps, modern.CompPerson)
	if pc.IdolCareer.TraineeMonths != 1 || pc.IdolCareer.VocalSkill <= 40 || pc.Symphony.ConcertsPlayed != 1 ||
		pc.SportsProfile.ContractYearsLeft != 1 || pc.FavoriteClub.LoyaltyMonths != 1 {
		t.Fatalf("unexpected v2210 tick progression: idol=%+v sym=%+v sp=%+v fc=%+v",
			pc.IdolCareer, pc.Symphony, pc.SportsProfile, pc.FavoriteClub)
	}

	// Switch idol to group active & retire athlete — verify lifetime Olympic medallist pension STILL pays!
	pc.IdolCareer.Stage = modern.IdolStageGroupActive
	pc.IdolCareer.ContractMonthsLeft = 1
	pc.IdolCareer.FanclubSize = 40_000
	pc.IdolCareer.ScrutinyHeat = 20
	pc.SportsProfile.Active = false
	pc.SportsProfile.Retired = true
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, pc)

	balBefore := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	ws.Clock.Tick = 13
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career Tick (retired Olympic pension + idol group): %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation post-retire: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency) <= balBefore {
		t.Fatal("expected retired Olympic medallist pension + symphony + idol streaming inflow")
	}
}
