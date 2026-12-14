package legal_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/legal"
)

func TestCivilLawsuitsDocketResolutionTriggersAndSFCIsolation(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21310, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	co := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(co, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, GDPPerCapitaUSD: 78_000, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: co.ID, MedianFormalWage: 500_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 85, "core:stat:stress": 30, "core:stat:reputation": 70,
	}})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, hh.ID, actor.ID, "usd", 1_000_000, "cash", true)

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: co.ID, ResidenceCityID: city.ID, LegalStatus: modern.LegalStatusClean,
		ActiveCivilCases: []modern.CivilLawsuit{
			{
				CaseID: "case_win_p", Kind: modern.CivilKindWrongfulTerm, Role: modern.CivilRolePlaintiff,
				ClaimUSD: 2_000_000, SettlementUSD: 900_000, FiledTick: 1, ResolveTick: 4, WinOdds: 1.0,
			},
			{
				CaseID: "case_loss_d", Kind: modern.CivilKindLandlordTenant, Role: modern.CivilRoleDefendant,
				ClaimUSD: 5_000_000, SettlementUSD: 2_250_000, FiledTick: 1, ResolveTick: 4, WinOdds: 0.0,
			},
		},
	})
	// Attach rental in disrepair & large firm to exercise passive triggers too.
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", UseMode: modern.PropUseRental, Condition: 40,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, Currency: "usd", PlayerOwned: true, Headcount: 14,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	sys := legal.New()
	bus := kernel.NewEventBus()

	ws.Clock.Tick = 4
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("tick 4 failed: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation broken after civil verdicts: %v", err)
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(pc.ActiveCivilCases) != 0 {
		t.Fatalf("expected all matured civil cases resolved, got %d remaining", len(pc.ActiveCivilCases))
	}
	if len(pc.CivilHistory) != 2 {
		t.Fatalf("expected 2 civil history records, got %d", len(pc.CivilHistory))
	}
	if pc.LegalStatus != modern.LegalStatusClean {
		t.Fatalf("expected civil verdicts NEVER to mutate criminal LegalStatus, got %q", pc.LegalStatus)
	}
	hasJudgmentPlan := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind == "civil_judgment" && c.Payer == actor.ID {
			hasJudgmentPlan = true
		}
	}
	if !hasJudgmentPlan {
		t.Fatal("expected civil judgment installment contract when adverse award exceeds liquid cash")
	}

	// Verify passive civil interrupt triggers deterministically over quarterly ticks.
	sawCivilInterrupt := false
	for q := 2; q <= 60; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("tick %d failed: %v", ws.Clock.Tick, err)
		}
		for _, pi := range ws.PendingInterrupts {
			if pi.StoryletID == modern.StoryletCivilLawsuit {
				sawCivilInterrupt = true
				break
			}
		}
		if sawCivilInterrupt {
			break
		}
	}
	if !sawCivilInterrupt {
		t.Fatal("expected quarterly civil lawsuit interrupt trigger for eligible disrepair rental / large firm / public figure")
	}

	// Cover plaintiff loss, defendant win, pending future ResolveTick, private-practice MD + EUR FX scaling.
	ws2 := kernel.NewWorldState(21311, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "E", BaseFX: 0.85},
	}, 1, 2, 3)
	hh2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws2.Ledger.Mint(0, hh2.ID, "eur", 100_000_000, "init")
	co2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(co2, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, GDPPerCapitaUSD: 52_000, HouseholdPoolID: hh2.ID,
	})
	ci2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(ci2, reg, modern.CompCity, modern.CityComponent{CountryID: co2.ID, MedianFormalWage: 400_000})
	doc := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 88, "core:stat:stress": 25, "core:stat:reputation": 75,
	}})
	ws2.ActiveActorID = doc.ID
	_ = ws2.Ledger.Transfer(0, hh2.ID, doc.ID, "eur", 2_000_000, "cash", true)
	prac := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(prac, reg, modern.CompFirm, modern.FirmComponent{
		CityID: ci2.ID, Currency: "eur", PlayerOwned: true,
		Archetype: modern.BizArchetypePrivatePractice, LicenseTag: "licensed_md",
	})
	ws2.Graph.Add(kernel.Relation{From: doc.ID, To: prac.ID, Kind: kernel.RelOwns})
	_ = kernel.SetComponent(doc, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: prac.ID, SectorID: "healthcare", TrackID: "medicine", Rung: 5, MonthlySalary: 600_000, Currency: "eur",
	})
	_ = kernel.SetComponent(doc, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: co2.ID, ResidenceCityID: ci2.ID, LegalStatus: modern.LegalStatusClean,
		ActiveCivilCases: []modern.CivilLawsuit{
			{CaseID: "p_loss", Kind: modern.CivilKindIPPatent, Role: modern.CivilRolePlaintiff, ClaimUSD: 1_000_000, FiledTick: 1, ResolveTick: 3, WinOdds: 0.0},
			{CaseID: "d_win", Kind: modern.CivilKindMalpractice, Role: modern.CivilRoleDefendant, ClaimUSD: 1_500_000, FiledTick: 1, ResolveTick: 3, WinOdds: 1.0},
			{CaseID: "future", Kind: modern.CivilKindDefamationNDA, Role: modern.CivilRoleDefendant, ClaimUSD: 900_000, FiledTick: 2, ResolveTick: 50, WinOdds: 0.5},
		},
	})
	ws2.Clock.Tick = 3
	if err := sys.Tick(&kernel.TickContext{State: ws2, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("ws2 tick 3: %v", err)
	}
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](doc, reg, modern.CompPerson)
	if len(pc2.ActiveCivilCases) != 1 || len(pc2.CivilHistory) != 2 {
		t.Fatalf("expected 1 future case and 2 resolved history rows, got %d active %d hist", len(pc2.ActiveCivilCases), len(pc2.CivilHistory))
	}
}
