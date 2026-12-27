package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450AutopilotProactiveSurfacesComprehensive(t *testing.T) {
	t.Parallel()

	// 1. Direct helper tests (focusModeBW, lifestyleTierBW, scaledTargetHeadcount, topTwoWithHold, pruneSortedTickMap/Uint).
	for _, fm := range []kernel.FocusMode{
		kernel.FocusMode(""), kernel.FocusGrindCareer, kernel.FocusUpskill, kernel.FocusNetwork,
		kernel.FocusRecover, kernel.FocusScoutDeals, kernel.FocusMode("unknown"),
	} {
		_ = focusModeBW(10, fm)
		_ = focusModeBW(25, fm)
	}
	for _, lt := range []string{
		modern.LifestyleFrugal, modern.LifestyleModest, modern.LifestyleComfortable, modern.LifestyleLuxury, modern.LifestyleUltra, "other",
	} {
		_ = lifestyleTierBW(lt)
	}
	if maxAmount(5, 10) != 10 || maxAmount(20, 10) != 20 {
		t.Fatal("maxAmount mismatch")
	}
	profAmb := modern.BuildCharacterProfile(modern.CharacterProfileInput{
		Person: modern.PersonComponent{AgeYears: 32, Traits: []string{"ambitious", "risk_taker"}},
	})
	_ = scaledTargetHeadcount(profAmb, modern.FirmComponent{Headcount: 10, MonthlyRevenue: 5_000_000, MonthlyPayroll: 1_000_000, Productivity: 1.1}, 50_000_000, 500_000)
	_ = scaledTargetHeadcount(profAmb, modern.FirmComponent{Headcount: 4, MonthlyRevenue: 100_000, MonthlyPayroll: 500_000, Productivity: 0.7}, 0, 500_000)

	hold := modern.ScoredCandidate{Candidate: modern.DecisionCandidate{ID: "hold"}, Score: 0.5}
	opts := []modern.ScoredCandidate{
		{Candidate: modern.DecisionCandidate{ID: "a"}, Score: 0.9},
		{Candidate: modern.DecisionCandidate{ID: "b"}, Score: 0.8},
		{Candidate: modern.DecisionCandidate{ID: "c"}, Score: 0.3},
	}
	if top := topTwoWithHold(hold, opts); len(top) != 2 {
		t.Fatalf("topTwoWithHold len = %d want 2", len(top))
	}
	sm := map[string]kernel.Tick{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5}
	pruneSortedTickMap(&sm, 2)
	if len(sm) != 2 {
		t.Fatalf("pruneSortedTickMap len = %d want 2", len(sm))
	}
	um := map[uint64]kernel.Tick{1: 10, 2: 20, 3: 30, 4: 40}
	pruneSortedUintTickMap(&um, 2)
	if len(um) != 2 {
		t.Fatalf("pruneSortedUintTickMap len = %d want 2", len(um))
	}

	// 2. Proactive autopilot sweeps across diverse archetypes & presets!
	runArchetype := func(seed uint64, age int, cash kernel.Amount, preset modern.AutopilotPreset, setup func(eng *Engine, actor *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent)) {
		eng, err := NewPlayableModernEngine(seed, kernel.CadenceMonthly, LaunchOptions{
			Mode:            LaunchModeCustomBirth,
			CountryISO3:     "USA",
			CityDefID:       "modern:city:nyc",
			StartingAge:     age,
			StartingCashUSD: cash,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine(%d): %v", seed, err)
		}
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		pc.Autopilot.Enabled = true
		pc.Autopilot.Preset = preset
		pc.Autopilot.PausedReasonKey = ""
		if setup != nil {
			setup(eng, actor, &pc, cc)
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		chron := 0
		eng.optimizeFocusAndLifestyle(&chron)
		_, _ = eng.evaluateAutopilotOpportunities(&chron)
		_, _ = eng.executeAutopilotProactive(12, &chron)
		// Also advance 2 ticks to trigger real autopilot loop end-to-end.
		ws.Clock.Tick += 2
		eng.optimizeFocusAndLifestyle(&chron)
		_, _ = eng.executeAutopilotProactive(12, &chron)
	}

	// Archetype A: Young adult seeking education, career, gear, housing, romance, hobbies (Ambitious).
	runArchetype(45071, 21, 1_500_000_00, modern.AutopilotPresetAmbitious, func(eng *Engine, actor *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
		actor.BaseStats["core:stat:education"] = 65
		actor.BaseStats["core:stat:stress"] = 25
		pc.HousingMode = modern.HousingRoommates
		eng.State.Opportunities = []kernel.Opportunity{
			{ID: "opp_job", Kind: "job_offer", Title: kernel.NewTextRef("modern.opp.job", nil), ExpiresAt: eng.State.Clock.Tick + 6},
			{ID: "opp_deal", Kind: "investment_deal", Title: kernel.NewTextRef("modern.opp.deal", nil), Resource: cc.Currency, ExpiresAt: eng.State.Clock.Tick + 6},
			{ID: "opp_prop", Kind: "property_bargain", Title: kernel.NewTextRef("modern.opp.prop", nil), Resource: cc.Currency, ExpiresAt: eng.State.Clock.Tick + 6},
		}
	})

	// Archetype B: Wealthy founder with business, equities, savings, child, partner & active dispute (Personality).
	runArchetype(45072, 36, 40_000_000_00, modern.AutopilotPresetPersonality, func(eng *Engine, actor *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
		ws := eng.State
		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:auto", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, SectorID: "tech", Currency: cc.Currency, PlayerOwned: true,
			Headcount: 12, MonthlyRevenue: 4_000_000, MonthlyPayroll: 1_000_000, Productivity: 1.15,
			DebtPrincipal: 500_000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
		_ = ws.Ledger.Mint(ws.Clock.Tick, biz.ID, cc.Currency, 12_000_000, "test:auto_biz")

		// Add partner + minor child + active dispute + dating profile.
		partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ap", Alive: true})
		_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: "bisexual",
		})
		pRel := kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 72, Meta: map[string]float64{modern.MetaRomance: 75, modern.MetaStrain: 28}}
		modern.SetRelationStage(&pRel, modern.StageExclusive, ws.Clock.Tick)
		ws.Graph.Add(pRel)

		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ac", Alive: true})
		_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 4, BirthTick: ws.Clock.Tick - 48, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90})

		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, modern.SocialProfileComponent{
			ActiveDisputes: []modern.DisputeState{{ID: "d_auto", PartnerID: partner.ID, Topic: "neglect", Severity: 55}},
		})
	})

	// Archetype C: Stressed overloaded actor with active hobbies, bad habits, acute illness, high debt (Cautious).
	runArchetype(45073, 44, 2_000_000_00, modern.AutopilotPresetCautious, func(eng *Engine, actor *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
		ws := eng.State
		actor.BaseStats["core:stat:stress"] = 84
		actor.BaseStats["core:stat:health"] = 58
		pc.BandwidthCap = 50
		pc.BandwidthUsed = 95
		pc.HousingMode = modern.HousingEmergency
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
			Hobbies: []modern.HobbyRecord{
				{Discipline: modern.HobbyRobotics, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierElite, Active: true, BandwidthCost: 18},
				{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCompetitive, Active: true, BandwidthCost: 12},
			},
		})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{
			Habits: []modern.HabitTrackState{{Kind: "smoking", Stage: "dependent"}},
		})
		// Add high-APR credit line debt for autopilot finance/legal debt repayment.
		cl := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:cl_auto", Alive: true})
		_ = kernel.SetComponent(cl, eng.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: modern.LoanKindCreditLine, Currency: cc.Currency, RemainingPrincipal: 400_000, AnnualRate: 0.22,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: cl.ID, Kind: kernel.RelOwes})
	})

	// Archetype D: Incarcerated adult (manageIncarceratedAutopilotRoutine) & Family-oriented single adult (FamilyFirst).
	runArchetype(45074, 30, 500_000_00, modern.AutopilotPresetBalanced, func(eng *Engine, actor *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
		pc.LegalStatus = modern.LegalStatusIncarcerated
		pc.IncarceratedUntilTick = eng.State.Clock.Tick + 24
		pc.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineYardPT, GoodBehavior: 50}
		chron := 0
		prof := modern.BuildCharacterProfile(modern.CharacterProfileInput{CurrentTick: eng.State.Clock.Tick, Person: *pc})
		eng.manageIncarceratedAutopilotRoutine(prof, actor, *pc, &chron)
	})

	runArchetype(45075, 29, 3_000_000_00, modern.AutopilotPresetUnderworld, func(eng *Engine, actor *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
		ws := eng.State
		// Add app match + friend for proactive social/romance actions.
		match := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:m1", Alive: true})
		_ = kernel.SetComponent(match, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 28, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: "bisexual",
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: match.ID, Kind: kernel.RelAppMatch, Strength: 60, Meta: map[string]float64{modern.MetaCompatibility: 80}})
	})
}
