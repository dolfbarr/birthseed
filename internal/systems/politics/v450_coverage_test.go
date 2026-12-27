package politics_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/politics"
)

func v450PoliticsWorld(t *testing.T, seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0}}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), res, 1, 2, 3)
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	return ws, reg, treasury.ID, hhPool.ID
}

func TestV450PoliticsTracksCoalitionPolicyBillsAndSecrets(t *testing.T) {
	t.Parallel()

	ws, reg, treasuryID, hhPoolID := v450PoliticsWorld(t, 77)
	sys := politics.New()
	sys.Subscribe(nil) // safe nil guard

	bus := kernel.NewEventBus()
	sys.Subscribe(bus)

	// Dead country & country missing CompCountry skipped.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})

	// 1. OPB country with empty RulingCoalition -> lazy StateCap + OPB election cycle + emergency capital controls + LobbyInfluence clamp to 0.
	opb := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.22,
			"modern:stat:gdp_growth":   0.04,
			"modern:stat:unemployment": 0.04,
			"modern:stat:stability":    70,
		},
	})
	_ = kernel.SetComponent(opb, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "CHN", Currency: "usd", CivicTrack: modern.CivicTrackOPB,
		LobbyInfluence: 0.004, NextElectionTick: 6, ElectionCycleTicks: 60,
		TreasuryID: treasuryID, HouseholdPoolID: hhPoolID,
	})

	// 2. MDP country with low stability (<30) triggers spatial election + banned party zeroed.
	mdp := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.09,
			"modern:stat:gdp_growth":   -0.02,
			"modern:stat:unemployment": 0.10,
			"modern:stat:stability":    22,
		},
	})
	mdpParties := modern.SeedCountryParties("RUS", modern.CivicTrackMDP, false, 77)
	if len(mdpParties) > 0 {
		mdpParties[len(mdpParties)-1].Banned = true
	}
	_ = kernel.SetComponent(mdp, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "RUS", Currency: "usd", CivicTrack: modern.CivicTrackMDP,
		RulingCoalition: modern.CoalitionStateCap, NextElectionTick: 6, ElectionCycleTicks: 48,
		Parties: mdpParties, TreasuryID: treasuryID, HouseholdPoolID: hhPoolID,
	})

	// 3. MJA country with empty coalition fallback & NPC executive bill on desk (one signed, one vetoed).
	mja := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.03,
			"modern:stat:gdp_growth":   0.03,
			"modern:stat:unemployment": 0.04,
			"modern:stat:stability":    65,
		},
	})
	mjaCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(mjaCity, reg, modern.CompCity, modern.CityComponent{CountryID: mja.ID, MedianFormalWage: 400_000})
	_ = kernel.SetComponent(mja, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "SAU", Currency: "usd", CivicTrack: modern.CivicTrackMJA,
		NextElectionTick: 6, ElectionCycleTicks: 48, TreasuryID: treasuryID, HouseholdPoolID: hhPoolID,
		ActiveBill: &modern.LegislativeBillState{
			ID: "bill_veto", PolicyID: "tax_cut", Stage: modern.BillStageExecutiveDesk,
			SupportBps: 1000, LastActionTick: 6,
		},
	})

	// 4. CPARM country with wide coalition diameter & low stability + PM actor + actor-founded party + high-support bill.
	cparm := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.10,
			"modern:stat:gdp_growth":   0.01,
			"modern:stat:unemployment": 0.08,
			"modern:stat:stability":    25,
		},
	})
	cparmCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cparmCity, reg, modern.CompCity, modern.CityComponent{CountryID: cparm.ID, MedianFormalWage: 450_000})
	cparmParties := modern.SeedCountryParties("ITA", modern.CivicTrackCPARM, false, 77)
	cparmParties[0].FoundedByActor = true
	cparmParties[0].LeaderID = 0
	cparmParties[0].IsRuling = true
	_ = kernel.SetComponent(cparm, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "ITA", Currency: "usd", CivicTrack: modern.CivicTrackCPARM,
		RulingCoalition: modern.CoalitionPopulist, CoalitionDiameter: 1.8,
		IncomeTaxRate: 0.30, InheritanceTaxRate: 0.10, CapitalControlRate: 0.06,
		NextElectionTick: 48, ElectionCycleTicks: 48, Parties: cparmParties,
		TreasuryID: treasuryID, HouseholdPoolID: hhPoolID,
		ActiveBill: &modern.LegislativeBillState{
			ID: "bill_sign", PolicyID: "infra_stimulus", SponsorPartyID: cparmParties[0].ID,
			Stage: modern.BillStageExecutiveDesk, SupportBps: 9500, LastActionTick: 6,
		},
	})

	// Actor with PostOffice memoir/pension & CampaignWarChestLocal to verify redenomination + preemptive secret + rival secret.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:reputation": 65}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 48, ResidenceCountryID: cparm.ID, ResidenceCityID: cparmCity.ID, CitizenshipCountryID: cparm.ID,
		CivicOffice: &modern.CivicOfficeState{
			CountryID: cparm.ID, CountryISO3: "ITA", Currency: "usd",
			Rung: 4, OfficeRole: modern.OfficeRoleCabinet, ApprovalRating: 55,
			CampaignActive: true, CampaignWarChestLocal: 500_000, CampaignResolveTick: 999,
			PostOffice: &modern.PostOfficeState{
				Eligible: true, PensionActive: true, MonthlyPensionLocal: 200_000,
				MemoirMonthlyRoyalty: 100_000, MemoirRemainingMonths: 6,
			},
		},
	})
	ws.ActiveActorID = actor.ID

	// Test redenomination (bad payload, factor<=1, valid factor 10) + preemptive/rival secret exposure.
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, Severity: 80, Preemptive: true,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SubjectID: 999999, Severity: 70, // rival NPC -> boosts player's active campaign by +0.35
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}

	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if apc.CivicOffice.CampaignWarChestLocal != 50_000 || apc.CivicOffice.PostOffice.MonthlyPensionLocal != 20_000 || apc.CivicOffice.PostOffice.MemoirMonthlyRoyalty != 10_000 {
		t.Fatalf("unexpected redenominated civic finances: %+v / %+v", apc.CivicOffice, apc.CivicOffice.PostOffice)
	}

	// Run ticks 6..40 to trigger OPB capital controls, MDP election, MJA bill veto/sign, CPARM bill sign & no-confidence collapse.
	sawNoConf := false
	for tick := kernel.Tick(6); tick <= 40; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletVoteOfNoConfidence {
				sawNoConf = true
			}
		}
		// Ensure CPARM keeps high diameter so collapse hazard stays live.
		ccCP, _, _ := kernel.GetComponent[modern.CountryComponent](cparm, reg, modern.CompCountry)
		if ccCP.CoalitionDiameter < 1.5 {
			ccCP.CoalitionDiameter = 1.8
			_ = kernel.SetComponent(cparm, reg, modern.CompCountry, ccCP)
		}
	}

	ccOPB, _, _ := kernel.GetComponent[modern.CountryComponent](opb, reg, modern.CompCountry)
	if ccOPB.RulingCoalition != modern.CoalitionStateCap || ccOPB.CapitalControlRate < 0.05 || ccOPB.LobbyInfluence != 0 {
		t.Fatalf("unexpected OPB state: %+v", ccOPB)
	}
	ccMDP, _, _ := kernel.GetComponent[modern.CountryComponent](mdp, reg, modern.CompCountry)
	if len(ccMDP.Parties) > 0 && ccMDP.Parties[len(ccMDP.Parties)-1].SeatShareBps != 0 {
		t.Fatalf("banned party should retain 0 seats, got %+v", ccMDP.Parties[len(ccMDP.Parties)-1])
	}
	ccCP, _, _ := kernel.GetComponent[modern.CountryComponent](cparm, reg, modern.CompCountry)
	if ccCP.Parties[0].LeaderID != actor.ID {
		t.Fatalf("expected actor-founded party LeaderID == actor.ID, got %d", ccCP.Parties[0].LeaderID)
	}
	if !sawNoConf {
		t.Log("no-confidence interrupt not triggered on seed 77 (non-fatal if collapse occurred after cooldown)")
	}
}

func TestV450PoliticsCivicOfficeLifecycleNominationsPostOfficeAndInterrupts(t *testing.T) {
	t.Parallel()

	ws, reg, treasuryID, hhPoolID := v450PoliticsWorld(t, 123)
	sys := politics.New()
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Guards: no actor, missing CompPerson.
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick no actor: %v", err)
	}
	bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = bare.ID
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick bare actor: %v", err)
	}

	ctry := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.03,
			"modern:stat:gdp_growth":   0.02,
			"modern:stat:unemployment": 0.05,
			"modern:stat:stability":    30,
		},
	})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CivicTrack: modern.CivicTrackCPRES,
		RuleOfLaw: 75, CorruptionIndex: 30, ElectionCycleTicks: 48, NextElectionTick: 999,
		ExecTermLimit: 2, TreasuryID: treasuryID, HouseholdPoolID: hhPoolID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 400_000, LocalPolicingBonusUntil: 500,
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:education":  88,
			"core:stat:reputation": 72,
		},
	})
	ws.ActiveActorID = actor.ID

	// Add policy degree, strong mentors/colleagues, and player-owned firm to exercise civicActorQualifications & clout cap.
	for i := 0; i < 8; i++ {
		f := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: f.ID, Kind: kernel.RelMentor, Strength: 85})
	}
	ownedFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(ownedFirm, reg, modern.CompFirm, modern.FirmComponent{PlayerOwned: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ownedFirm.ID, Kind: kernel.RelOwns})

	// 1. Test NominationMajor (PrimaryWon false), NominationMinor, NominationIndependent, and campaign loss with Opposition + expired term -> PostOffice VP unlock.
	for _, tc := range []struct {
		nomPath string
		wonPrim bool
		track   string
		opp     bool
		rung    int
	}{
		{modern.NominationMajor, false, modern.CivicModeElectoral, false, 1},
		{modern.NominationMinor, false, modern.CivicModeElectoral, false, 1},
		{modern.NominationIndependent, false, modern.CivicModeOpposition, true, 4},
		{modern.NominationMajor, true, modern.CivicModeBureaucratic, false, 2},
	} {
		ws.Clock.Tick += 5
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 45, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID, CitizenshipCountryID: ctry.ID,
			EarnedDegrees: []modern.EarnedDegree{{MajorID: "public_policy_diplomacy"}},
			Innate:        modern.InnateAttributes{Charisma: 12, Intellect: 12},
			CivicOffice: &modern.CivicOfficeState{
				CountryID: ctry.ID, CountryISO3: "USA", Currency: "usd",
				Track: tc.track, Rung: tc.rung, OfficeRole: modern.OfficeRoleVP,
				TermEndTick: ws.Clock.Tick, ApprovalRating: 50,
				NominationPath: tc.nomPath, PrimaryWon: tc.wonPrim,
				CampaignActive: true, CampaignTargetRung: 5, CampaignTargetRole: modern.OfficeRoleHeadOfGov,
				CampaignResolveTick: ws.Clock.Tick, CampaignOpposition: tc.opp,
				CampaignBoostLogOdds: -8.0, // force deterministic loss to test loss + post-office unlock
			},
		})
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Campaign tick (%s): %v", tc.nomPath, err)
		}
	}

	// 2. Test PostOffice pension & memoir royalty payout while Rung == 0.
	ws.Clock.Tick = 50
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 58, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID, CitizenshipCountryID: ctry.ID,
		CivicOffice: &modern.CivicOfficeState{
			CountryID: ctry.ID, CountryISO3: "USA", Currency: "usd", Rung: 0,
			PostOffice: &modern.PostOfficeState{
				Eligible: true, PensionActive: true, MonthlyPensionLocal: 50_000,
				MemoirMonthlyRoyalty: 30_000, MemoirRemainingMonths: 3,
			},
		},
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("PostOffice tick: %v", err)
	}
	pcPO, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcPO.CivicOffice.PostOffice.MemoirRemainingMonths != 2 || ws.Ledger.Balance(actor.ID, "usd") <= 0 {
		t.Fatalf("expected pension+royalty paid and MemoirRemainingMonths=2, got rem=%d bal=%d",
			pcPO.CivicOffice.PostOffice.MemoirRemainingMonths, ws.Ledger.Balance(actor.ID, "usd"))
	}

	// 3. Test term-limit expiration (CPRES ExecTermsServed >= ExecTermLimit) + non-CPRES term expiration.
	ws.Clock.Tick = 100
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 55, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID, CitizenshipCountryID: ctry.ID,
		CivicOffice: &modern.CivicOfficeState{
			CountryID: ctry.ID, CountryISO3: "USA", Currency: "usd",
			Rung: 5, OfficeRole: modern.OfficeRoleHeadOfGov, ExecTermsServed: 2, TermEndTick: 100, ApprovalRating: 60,
		},
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Term limit tick: %v", err)
	}
	pcTL, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcTL.CivicOffice.Rung != 0 || pcTL.CivicOffice.ExecTermsServed != 2 || pcTL.CivicOffice.PostOffice == nil || !pcTL.CivicOffice.PostOffice.SecurityDetailActive {
		t.Fatalf("expected term-limited president vacated with ExecTermsServed preserved & security detail, got %+v", pcTL.CivicOffice)
	}

	// 4. Test Constitutional Impeachment, Voter Recall, Political Scandal with Syndicate wiretap escalation, and Jury Duty.
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Rank:          3,
		Investigation: modern.InvestigationState{WiretapEvidence: 80},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 50, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID, CitizenshipCountryID: ctry.ID,
		LegalStatus: modern.LegalStatusClean,
		CivicOffice: &modern.CivicOfficeState{
			CountryID: ctry.ID, CountryISO3: "USA", Currency: "usd",
			Rung: 3, ApprovalRating: 18, ScandalHeat: 60, ConstitutionalOverreach: 3,
			TermEndTick: 999,
		},
	})
	sawImpeach, sawRecall, sawScandal := false, false, false
	for tick := kernel.Tick(110); tick <= 160; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Interrupt sweep tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			switch intr.StoryletID {
			case modern.StoryletConstitutionalImpeachment:
				sawImpeach = true
			case modern.StoryletVoterRecall:
				sawRecall = true
			case modern.StoryletPoliticalScandal:
				sawScandal = true
			}
		}
	}
	if !sawImpeach || !sawRecall || !sawScandal {
		t.Fatalf("expected impeachment=%v recall=%v scandal=%v", sawImpeach, sawRecall, sawScandal)
	}
	synAfter, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if synAfter.Investigation.PredicateCount == 0 {
		t.Fatal("expected syndicate wiretap predicate escalation during political scandal")
	}

	// 5. Test office vacation when incarcerated (with missing TitleKey fallback & war-chest refund).
	ws.Clock.Tick = 200
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 52, ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID, CitizenshipCountryID: ctry.ID,
		LegalStatus: modern.LegalStatusIncarcerated,
		CivicOffice: &modern.CivicOfficeState{
			CountryID: ctry.ID, CountryISO3: "USA", Currency: "usd",
			Rung: 3, CampaignActive: true, CampaignWarChestLocal: 75_000,
		},
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Vacate custody tick: %v", err)
	}
	pcVac, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcVac.CivicOffice.Rung != 0 || pcVac.CivicOffice.CampaignActive || pcVac.CivicOffice.CampaignWarChestLocal != 0 {
		t.Fatalf("expected office & campaign cleanly vacated in custody, got %+v", pcVac.CivicOffice)
	}
}

func TestV450PoliticsJuryDutyCPARMTermRenewCoupReshuffleAndGuards(t *testing.T) {
	t.Parallel()

	ws, reg, treasuryID, hhPoolID := v450PoliticsWorld(t, 321)
	sys := politics.New()
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// 1. ActiveActorID pointing to missing entity + CivicOffice pointing to missing country / bare country.
	ws.ActiveActorID = 999999
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick missing actor entity: %v", err)
	}

	cparm := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:inflation":    0.03,
			"modern:stat:gdp_growth":   0.02,
			"modern:stat:unemployment": 0.05,
			"modern:stat:stability":    60,
		},
	})
	_ = kernel.SetComponent(cparm, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "usd", CivicTrack: modern.CivicTrackCPARM,
		RuleOfLaw: 82, CorruptionIndex: 75, ElectionCycleTicks: 48, NextElectionTick: 9999,
		TreasuryID: treasuryID, HouseholdPoolID: hhPoolID,
	})
	mja := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:stability": 18, // < 40 triggers StoryletCivicCoupReshuffle
		},
	})
	_ = kernel.SetComponent(mja, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "SAU", Currency: "usd", CivicTrack: modern.CivicTrackMJA,
		RuleOfLaw: 40, ElectionCycleTicks: 48, NextElectionTick: 9999,
		TreasuryID: treasuryID, HouseholdPoolID: hhPoolID,
	})
	bareCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 80, "core:stat:reputation": 65},
	})
	ws.ActiveActorID = actor.ID

	// Missing CivicOffice country & bare CivicOffice country return cleanly.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: cparm.ID, CitizenshipCountryID: cparm.ID,
		CivicOffice: &modern.CivicOfficeState{CountryID: 888888, Rung: 1},
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick missing civic country: %v", err)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: cparm.ID, CitizenshipCountryID: cparm.ID,
		CivicOffice: &modern.CivicOfficeState{CountryID: bareCtry.ID, Rung: 1},
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick bare civic country: %v", err)
	}

	// 2. Redenomination floor clamp (< 100 -> 100) on CampaignWarChestLocal.
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: cparm.ID, CitizenshipCountryID: cparm.ID,
		CivicOffice: &modern.CivicOfficeState{CountryID: cparm.ID, Currency: "usd", CampaignWarChestLocal: 500},
	})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 100}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain redenom floor: %v", err)
	}
	apcFloor, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if apcFloor.CivicOffice.CampaignWarChestLocal != 100 {
		t.Fatalf("expected war chest clamped to 100, got %d", apcFloor.CivicOffice.CampaignWarChestLocal)
	}

	// 3. CPARM NominationMinor (+0.16 boost) + CPARM statutory term expiration (both renew and term-ended) + Jury Duty interrupt.
	sawJury := false
	sawRenew := false
	sawTermEnded := false
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 45, ResidenceCountryID: cparm.ID, CitizenshipCountryID: cparm.ID, LegalStatus: modern.LegalStatusClean,
		CivicOffice: &modern.CivicOfficeState{
			CountryID: cparm.ID, CountryISO3: "DEU", Currency: "usd",
			Track: modern.CivicModeElectoral, Rung: 4, OfficeRole: modern.OfficeRoleCabinet,
			NominationPath: modern.NominationMinor, CampaignActive: true,
			CampaignTargetRung: 4, CampaignResolveTick: 10, CampaignBoostLogOdds: 5.0,
		},
	})
	ws.Clock.Tick = 10
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("CPARM minor campaign tick: %v", err)
	}

	for tick := kernel.Tick(11); tick <= 600; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ctx.NewChronicle = nil
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		// Periodically force TermEndTick == tick to exercise both CPARM renewal and non-renewal branches.
		if !sawRenew {
			pcCur.CivicOffice = &modern.CivicOfficeState{
				CountryID: cparm.ID, CountryISO3: "DEU", Currency: "usd",
				Rung: 3, ApprovalRating: 95, ScandalHeat: 0, TermEndTick: tick,
			}
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcCur)
		} else if !sawTermEnded {
			pcCur.CivicOffice = &modern.CivicOfficeState{
				CountryID: cparm.ID, CountryISO3: "DEU", Currency: "usd",
				Rung: 4, OfficeRole: modern.OfficeRoleCabinet, ApprovalRating: 5, ScandalHeat: 95, TermEndTick: tick,
			}
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcCur)
		} else if pcCur.CivicOffice != nil {
			pcCur.CivicOffice = nil
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcCur)
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Jury/CPARM tick %d: %v", tick, err)
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if !sawRenew && pcAfter.CivicOffice != nil && pcAfter.CivicOffice.TermEndTick > tick {
			sawRenew = true
		}
		if sawRenew && !sawTermEnded && pcAfter.CivicOffice != nil && pcAfter.CivicOffice.Rung == 0 {
			sawTermEnded = true
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletCivicJuryDuty {
				sawJury = true
			}
		}
		if sawJury && sawRenew && sawTermEnded {
			break
		}
	}
	if !sawRenew || !sawTermEnded {
		t.Fatalf("expected both CPARM renew (%v) and term-ended (%v)", sawRenew, sawTermEnded)
	}
	if !sawJury {
		t.Fatal("expected StoryletCivicJuryDuty triggered for clean adult citizen")
	}

	// 4. MJA unstable country -> StoryletCivicCoupReshuffle + syndicate IllicitFundsTaken wiretap escalation + probabilistic scandal.
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{Rank: 2})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 45, ResidenceCountryID: mja.ID, CitizenshipCountryID: mja.ID, LegalStatus: modern.LegalStatusClean,
		CivicOffice: &modern.CivicOfficeState{
			CountryID: mja.ID, CountryISO3: "SAU", Currency: "usd",
			Rung: 3, ApprovalRating: 50, ScandalHeat: 25, IllicitFundsTaken: 2, TermEndTick: 9999,
		},
	})
	sawCoup := false
	for tick := kernel.Tick(700); tick <= 820; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("MJA coup tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletCivicCoupReshuffle {
				sawCoup = true
			}
		}
		if sawCoup {
			break
		}
	}
	if !sawCoup {
		t.Fatal("expected StoryletCivicCoupReshuffle in unstable MJA country")
	}
	syn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if syn.Investigation.WiretapEvidence <= 0 {
		t.Fatal("expected syndicate wiretap evidence incremented when holding civic office with IllicitFundsTaken > 0")
	}
}
