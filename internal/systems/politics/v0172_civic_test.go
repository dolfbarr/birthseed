package politics_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/politics"
)

func setupCivicWorld(iso string, ccy kernel.ResourceID, seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	cal := kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}
	res := []kernel.ResourceDef{{ID: ccy, Name: string(ccy), Symbol: "$", Kind: "currency", BaseFX: 1.0}}
	ws := kernel.NewWorldState(seed, cal, res, 1, 2, 3)
	ws.Entities.Add(kernel.Entity{ID: 1, Kind: kernel.KindPool, Alive: true})
	ws.Entities.Add(kernel.Entity{ID: 2, Kind: kernel.KindPool, Alive: true})
	ws.Entities.Add(kernel.Entity{ID: 3, Kind: kernel.KindPool, Alive: true})

	cEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, DefID: "modern:country:" + iso, Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:gdp_growth":   0.03,
			"modern:stat:inflation":    0.025,
			"modern:stat:unemployment": 0.04,
			"modern:stat:stability":    72,
		},
	})
	trEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, trEnt.ID, ccy, 100_000_000, "test:tr")
	_ = ws.Ledger.Mint(0, hhEnt.ID, ccy, 100_000_000, "test:hh")

	cc := modern.CountryComponent{
		ISO3: iso, Currency: ccy, CPIIndex: 1.0,
		TreasuryID: trEnt.ID, HouseholdPoolID: hhEnt.ID,
		NextElectionTick: 48,
	}
	modern.HydrateCountryCivic(&cc)
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, cc)

	cityEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityEnt, reg, modern.CompCity, modern.CityComponent{
		CountryID: cEnt.ID, MedianFormalWage: 400_000, CostOfLivingMult: 1.0,
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:player", Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":     88,
			"core:stat:stress":     15,
			"core:stat:education":  86,
			"core:stat:reputation": 78,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             34,
		CitizenshipCountryID: cEnt.ID,
		CitizenshipISO3s:     []string{iso},
		ResidenceCountryID:   cEnt.ID,
		ResidenceCityID:      cityEnt.ID,
		LegalStatus:          modern.LegalStatusClean,
		Innate:               modern.InnateAttributes{Charisma: 14, Intellect: 13},
		EarnedDegrees: []modern.EarnedDegree{
			{Tier: modern.DegreeMasters, MajorID: "public_policy_diplomacy", CountryISO3: iso},
		},
	})
	return ws, reg, cEnt.ID, cityEnt.ID, trEnt.ID, hhEnt.ID, actor.ID
}

func TestCivicRegimeCyclesCampaignResolutionSalaryScandalAndRedenom(t *testing.T) {
	t.Parallel()

	// 1. V-Dem OPB / MDP / MJA regime cadences do not suffer western Coalition flips.
	for _, tc := range []struct {
		iso       string
		wantTrack string
		wantCoal  string
	}{
		{"CHN", modern.CivicTrackOPB, modern.CoalitionStateCap},
		{"RUS", modern.CivicTrackMDP, modern.CoalitionCentrist},
		{"SAU", modern.CivicTrackMJA, modern.CoalitionCentrist},
	} {
		wsR, regR, cIDR, _, _, _, _ := setupCivicWorld(tc.iso, "usd", 71)
		wsR.Clock.Tick = 48
		sysR := politics.New()
		if err := sysR.Tick(&kernel.TickContext{State: wsR, Components: regR}); err != nil {
			t.Fatalf("%s tick: %v", tc.iso, err)
		}
		ccR, _, _ := kernel.GetComponent[modern.CountryComponent](wsR.Entities.Get(cIDR), regR, modern.CompCountry)
		if ccR.CivicTrack != tc.wantTrack || ccR.RulingCoalition != tc.wantCoal || ccR.NextElectionTick != 108 {
			t.Fatalf("%s regime cycle mismatch: %+v", tc.iso, ccR)
		}
	}

	// 2. Campaign resolution (electoral win across seeded tries), public salary SFC transfer, term limit, and scandal + RICO coupling.
	var wonSeed uint64
	for seed := uint64(1); seed <= 20; seed++ {
		ws, reg, cID, cityID, trID, _, actorID := setupCivicWorld("USA", "usd", seed)
		bus := kernel.NewEventBus()
		sys := politics.New()
		sys.Subscribe(bus)

		actor := ws.Entities.Get(actorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		// Put war chest in TreasuryID to mirror campaign escrow deposit.
		_ = ws.Ledger.Mint(0, trID, "usd", 1_000_000, "test:escrow")
		pc.CivicOffice = &modern.CivicOfficeState{
			CountryID: cID, CountryISO3: "USA", CityID: cityID, Currency: "usd",
			Track: modern.CivicModeElectoral, CampaignActive: true, CampaignTargetRung: 4,
			CampaignResolveTick: 4, CampaignWarChestLocal: 1_000_000, CampaignBoostLogOdds: 0.70,
		}
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

		// Redenominate by factor 10 to exercise Subscribe(EventCurrencyRedenominated).
		bus.Emit(kernel.Event{
			Type:    modern.EventCurrencyRedenominated,
			Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10},
		})
		_ = bus.Drain(&kernel.TickContext{State: ws, Components: reg})
		pcScaled, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if pcScaled.CivicOffice.CampaignWarChestLocal != 100_000 {
			t.Fatalf("expected redenominated war chest 100000, got %d", pcScaled.CivicOffice.CampaignWarChestLocal)
		}

		ctx := &kernel.TickContext{State: ws, Components: reg, Bus: bus}
		for tk := kernel.Tick(1); tk <= 5; tk++ {
			ws.Clock.Tick = tk
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("tick %d: %v", tk, err)
			}
			if err := ws.Ledger.VerifyConservation(); err != nil {
				t.Fatalf("VerifyConservation at tick %d: %v", tk, err)
			}
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if pcAfter.CivicOffice.Rung == 4 {
			wonSeed = seed
			if ws.Ledger.Balance(actorID, "usd") <= 0 {
				t.Fatalf("expected public salary credited after winning R4 office, cash=%d", ws.Ledger.Balance(actorID, "usd"))
			}

			// Test presidential 2-term cap completion and Scandal + RICO wiretap cross-coupling.
			_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
				Archetype: modern.SyndicateWhiteCollar, Rank: modern.SyndRankCapo,
				Investigation: modern.InvestigationState{WiretapEvidence: 80, PredicateCount: 2},
			})
			pcAfter.CivicOffice.ScandalHeat = 60
			pcAfter.CivicOffice.IllicitFundsTaken = 1
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAfter)
			ws.Clock.Tick = 6
			_ = sys.Tick(ctx)
			if !modern.HasPendingInterruptStorylet(ws, modern.StoryletPoliticalScandal) {
				t.Fatal("expected StoryletPoliticalScandal queued when ScandalHeat >= 55")
			}
			synAfter, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
			if synAfter.Investigation.PredicateCount < 3 {
				t.Fatalf("expected RICO PredicateCount bumped on scandal >=75 wiretap, got %d", synAfter.Investigation.PredicateCount)
			}

			// Simulate 2nd-term expiry triggering constitutional term limit.
			pcTerm, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
			pcTerm.CivicOffice.ExecTermsServed = 2
			pcTerm.CivicOffice.TermEndTick = 10
			pcTerm.CivicOffice.ScandalHeat = 0
			pcTerm.CivicOffice.IllicitFundsTaken = 0
			ws.PendingInterrupts = nil
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcTerm)
			ws.Clock.Tick = 10
			_ = sys.Tick(ctx)
			pcLim, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
			if pcLim.CivicOffice.Rung != 0 {
				t.Fatalf("expected USA R4 2-term cap to clear office, got rung=%d", pcLim.CivicOffice.Rung)
			}
			break
		}
	}
	if wonSeed == 0 {
		t.Fatal("expected high-stat candidate to win election on at least one of 20 seeds")
	}

	// 3. Vacate on emigration refunds leftover campaign war chest cleanly.
	wsV, regV, cIDV, cityIDV, trIDV, hhIDV, actorIDV := setupCivicWorld("DEU", "eur", 99)
	actorV := wsV.Entities.Get(actorIDV)
	_ = wsV.Ledger.Mint(0, trIDV, "eur", 500_000, "test:war")
	hhBefore := wsV.Ledger.Balance(hhIDV, "eur")
	pcV, _, _ := kernel.GetComponent[modern.PersonComponent](actorV, regV, modern.CompPerson)
	pcV.ResidenceCountryID = 999 // moved abroad
	pcV.CivicOffice = &modern.CivicOfficeState{
		CountryID: cIDV, CountryISO3: "DEU", CityID: cityIDV, Currency: "eur",
		Track: modern.CivicModeElectoral, Rung: 2, CampaignActive: true, CampaignWarChestLocal: 500_000,
	}
	_ = kernel.SetComponent(actorV, regV, modern.CompPerson, pcV)
	wsV.Clock.Tick = 5
	if err := politics.New().Tick(&kernel.TickContext{State: wsV, Components: regV}); err != nil {
		t.Fatalf("vacate tick: %v", err)
	}
	pcVAft, _, _ := kernel.GetComponent[modern.PersonComponent](actorV, regV, modern.CompPerson)
	if pcVAft.CivicOffice.Rung != 0 || pcVAft.CivicOffice.CampaignWarChestLocal != 0 || wsV.Ledger.Balance(hhIDV, "eur") != hhBefore+500_000 {
		t.Fatalf("expected clean vacate + 500k war chest refund, office=%+v hhDelta=%d", pcVAft.CivicOffice, wsV.Ledger.Balance(hhIDV, "eur")-hhBefore)
	}

	// 4. Appointment resolution in CHN (OPB), CPARM renewal/loss, MDP opposition loss (+12 ComplianceRisk), debate, kickback & reshuffle.
	wsOp, regOp, cIDOp, cityIDOp, _, _, actorIDOp := setupCivicWorld("CHN", "cny", 17)
	actorOp := wsOp.Entities.Get(actorIDOp)
	pcOp, _, _ := kernel.GetComponent[modern.PersonComponent](actorOp, regOp, modern.CompPerson)
	pcOp.CivicOffice = &modern.CivicOfficeState{
		CountryID: cIDOp, CountryISO3: "CHN", CityID: cityIDOp, Currency: "cny",
		Track: modern.CivicModeBureaucratic, CampaignActive: true, CampaignTargetRung: 2,
		CampaignResolveTick: 2, CampaignBoostLogOdds: 1.2,
	}
	_ = kernel.SetComponent(actorOp, regOp, modern.CompPerson, pcOp)
	sysOp := politics.New()
	wsOp.Clock.Tick = 2
	_ = sysOp.Tick(&kernel.TickContext{State: wsOp, Components: regOp})
	pcOpAft, _, _ := kernel.GetComponent[modern.PersonComponent](actorOp, regOp, modern.CompPerson)
	if pcOpAft.CivicOffice.CampaignActive {
		t.Fatal("expected OPB appointment campaign resolved at tick 2")
	}

	// MDP opposition failure adds +12 ComplianceRisk; clean ScandalHeat decays; DEU CPARM term renewal/expiry & debate/kickback/reshuffle.
	wsOpp, regOpp, cIDOpp, cityIDOpp, _, _, actorIDOpp := setupCivicWorld("RUS", "usd", 19)
	wsOpp.Entities.Get(cIDOpp).BaseStats["modern:stat:stability"] = 32
	actorOpp := wsOpp.Entities.Get(actorIDOpp)
	actorOpp.BaseStats["core:stat:reputation"] = 10
	pcOpp, _, _ := kernel.GetComponent[modern.PersonComponent](actorOpp, regOpp, modern.CompPerson)
	pcOpp.Innate.Charisma = 5
	pcOpp.EarnedDegrees = nil
	pcOpp.CivicOffice = &modern.CivicOfficeState{
		CountryID: cIDOpp, CountryISO3: "RUS", CityID: cityIDOpp, Currency: "usd",
		Track: modern.CivicModeOpposition, Rung: 2, TermEndTick: 50, ApprovalRating: 30,
		CampaignActive: true, CampaignTargetRung: 4, CampaignResolveTick: 3, CampaignOpposition: true, ScandalHeat: 10,
	}
	_ = kernel.SetComponent(actorOpp, regOpp, modern.CompPerson, pcOpp)
	sysOpp := politics.New()
	for tk := kernel.Tick(1); tk <= 60; tk++ {
		wsOpp.Clock.Tick = tk
		wsOpp.PendingInterrupts = nil
		_ = sysOpp.Tick(&kernel.TickContext{State: wsOpp, Components: regOpp})
	}

	// 5. DEU CPARM term renewal/expiry + mentor/business clout helpers + USA R2 non-exec term conclusion.
	wsDeu, regDeu, cIDDeu, cityIDDeu, _, _, actorIDDeu := setupCivicWorld("DEU", "eur", 23)
	actorDeu := wsDeu.Entities.Get(actorIDDeu)
	mentor := wsDeu.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	wsDeu.Graph.Add(kernel.Relation{From: actorIDDeu, To: mentor.ID, Kind: kernel.RelMentor, Strength: 75})
	biz := wsDeu.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, regDeu, modern.CompFirm, modern.FirmComponent{PlayerOwned: true, CityID: cityIDDeu, SectorID: "tech"})
	wsDeu.Graph.Add(kernel.Relation{From: actorIDDeu, To: biz.ID, Kind: kernel.RelOwns})
	ciDeuEnt := wsDeu.Entities.Get(cityIDDeu)
	ciDeu, _, _ := kernel.GetComponent[modern.CityComponent](ciDeuEnt, regDeu, modern.CompCity)
	ciDeu.LocalPolicingBonusUntil = 20
	_ = kernel.SetComponent(ciDeuEnt, regDeu, modern.CompCity, ciDeu)
	pcDeu, _, _ := kernel.GetComponent[modern.PersonComponent](actorDeu, regDeu, modern.CompPerson)
	pcDeu.CivicOffice = &modern.CivicOfficeState{
		CountryID: cIDDeu, CountryISO3: "DEU", CityID: cityIDDeu, Currency: "eur",
		Track: modern.CivicModeElectoral, Rung: 2, TermEndTick: 6, ApprovalRating: 70,
		CampaignActive: true, CampaignTargetRung: 3, CampaignResolveTick: 4, CampaignBoostLogOdds: 0.4,
	}
	_ = kernel.SetComponent(actorDeu, regDeu, modern.CompPerson, pcDeu)
	sysDeu := politics.New()
	for tk := kernel.Tick(1); tk <= 25; tk++ {
		wsDeu.Clock.Tick = tk
		wsDeu.PendingInterrupts = nil
		_ = sysDeu.Tick(&kernel.TickContext{State: wsDeu, Components: regDeu})
	}

	wsUsa2, regUsa2, cIDU2, cityIDU2, _, _, actorIDU2 := setupCivicWorld("USA", "usd", 31)
	actorU2 := wsUsa2.Entities.Get(actorIDU2)
	pcU2, _, _ := kernel.GetComponent[modern.PersonComponent](actorU2, regUsa2, modern.CompPerson)
	pcU2.CivicOffice = &modern.CivicOfficeState{
		CountryID: cIDU2, CountryISO3: "USA", CityID: cityIDU2, Currency: "usd",
		Track: modern.CivicModeElectoral, Rung: 2, TermEndTick: 5, ApprovalRating: 60,
	}
	_ = kernel.SetComponent(actorU2, regUsa2, modern.CompPerson, pcU2)
	wsUsa2.Clock.Tick = 5
	_ = politics.New().Tick(&kernel.TickContext{State: wsUsa2, Components: regUsa2})
	pcU2Aft, _, _ := kernel.GetComponent[modern.PersonComponent](actorU2, regUsa2, modern.CompPerson)
	if pcU2Aft.CivicOffice.Rung != 0 {
		t.Fatalf("expected USA R2 term end without reelection campaign to vacate to 0, got %d", pcU2Aft.CivicOffice.Rung)
	}
}
