package social_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestSocialCirclesVIPDriftPruningApprenticeshipAndRivalryV130(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actorID, contactID, cityA, _ := setupSocialConflictFixture(t, 91300)
	actor := ws.Entities.Get(actorID)
	actor.BaseStats["core:stat:education"] = 72
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.AgeYears = 19
	apc.EnrolledDegree = modern.DegreeBachelors
	apc.EnrolledMajor = "engineering"
	apc.EnrolledUniTier = modern.UniTier1GlobalElite
	apc.DegreeMonthsLeft = 24
	apc.Traits = []string{modern.TraitAmbitious, modern.TraitCurious}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)

	// Upgrade cityA to Global Hub metrics and add firm/career + hobby so spawning triggers all tracks.
	cityEnt := ws.Entities.Get(cityA)
	_ = kernel.SetComponent(cityEnt, reg, modern.CompCity, modern.CityComponent{
		CountryID:        apc.ResidenceCountryID,
		Population:       9_500_000,
		MedianFormalWage: 750_000,
		MonthlyDepthUSD:  20_000_000_000,
		SectorBonuses:    map[string]float64{"tech": 0.22},
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, CareerDefID: "tech_lead", SectorID: "tech", Rung: 5, TenureMonths: 14, Performance: 82, Currency: "usd",
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCompetitive, Active: true}},
	})

	// Master craftsman for 1-month-left apprenticeship graduation.
	master := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(master, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 48, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: cityA})
	ws.Graph.Add(kernel.Relation{From: actorID, To: master.ID, Kind: kernel.RelMentor, Strength: 60, Tags: []string{"role:master_craftsman"}})

	// Family PinLow (floor 25) vs Non-family PinHigh VIP + PinLow (floor 10) + Friend cooling.
	fam := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(fam, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 52})
	ws.Graph.Add(kernel.Relation{From: actorID, To: fam.ID, Kind: kernel.RelParent, Strength: 26})

	lowFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(lowFriend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 24})
	ws.Graph.Add(kernel.Relation{From: actorID, To: lowFriend.ID, Kind: kernel.RelFriend, Strength: 11})

	vipBoss := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(vipBoss, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 42})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: vipBoss.ID, Kind: kernel.RelBoss, Strength: 60,
		Meta: map[string]float64{modern.MetaEmployerID: float64(firm.ID), modern.MetaInfluence: 0.78},
	})

	// Add 18 acquaintances first (<28 cap) so quarterly life-stage spawning creates RelProfessor & others cleanly.
	for i := 0; i < 18; i++ {
		c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(c, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25})
		ws.Graph.Add(kernel.Relation{From: actorID, To: c.ID, Kind: kernel.RelAcquaintance, Strength: 15 + float64(i)})
	}
	// Extra alumni friend for annual drift at tick % 12 == 0.
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: contactID, Kind: kernel.RelFriend, Strength: 65,
		Tags: []string{"alumni:uni"},
		Meta: map[string]float64{modern.MetaNpcRung: 3, modern.MetaInfluence: 0.50},
	})
	// Rival at threshold for rivalry storylet.
	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(rival, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: rival.ID, Kind: kernel.RelRival, Symmetric: true, Strength: 30,
		Meta: map[string]float64{modern.MetaRivalry: 60},
	})

	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		CirclePriorities: map[string]string{
			modern.CircleFamily:  modern.PrioHigh,
			modern.CircleWork:    modern.PrioHigh,
			modern.CircleUseful:  modern.PrioNorm,
			modern.CircleFriends: modern.PrioOff,
		},
		ContactPins: map[kernel.EntityID]string{
			vipBoss.ID:   modern.PinHigh,
			fam.ID:       modern.PinLow,
			lowFriend.ID: modern.PinLow,
		},
		ActiveLetters: []modern.RecommendationLetter{
			{ID: "expired", Category: modern.LetterCareer, IssuerID: vipBoss.ID, ExpiresAt: 5},
			{ID: "valid", Category: modern.LetterGradPhD, IssuerID: vipBoss.ID, ExpiresAt: 40},
		},
		ActiveInvestorOffer: &modern.InvestorTermVoucher{InvestorID: vipBoss.ID, ExpiresAt: 10},
		Apprenticeship: &modern.ApprenticeshipState{
			TradeSpec: modern.TradeElecHVAC, MasterID: master.ID, MonthsRemaining: 1, CountryISO3: "DEU",
			Currency: "usd", MonthlyStipend: 200_000, BandwidthCost: 38,
		},
	})

	ws.Clock.Tick = 12 // Quarter boundary AND Annual boundary!
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("v130 tick: %v", err)
	}

	// Verify apprenticeship graduation & expired letter/investor offer cleanup.
	apcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(apcAfter.EarnedDegrees) == 0 || apcAfter.EarnedDegrees[0].SpecializationID != modern.TradeElecHVAC {
		t.Fatalf("expected apprenticeship graduation into vocational degree, got %+v", apcAfter.EarnedDegrees)
	}
	socAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	if socAfter.Apprenticeship != nil || socAfter.ActiveInvestorOffer != nil || len(socAfter.ActiveLetters) != 1 {
		t.Fatalf("expected cleanup of graduated apprenticeship, expired offer & expired letter; got app=%v inv=%v letters=%d",
			socAfter.Apprenticeship, socAfter.ActiveInvestorOffer, len(socAfter.ActiveLetters))
	}

	// Verify PinLow floors (25 family, 10 friend) and VIP PinHigh boost + favor drip.
	for _, eid := range ws.Graph.FindBetween(actorID, fam.ID, kernel.RelParent) {
		if r := ws.Graph.Get(eid); r.Strength != 25 {
			t.Fatalf("expected PinLow family floor 25, got %.2f", r.Strength)
		}
	}
	for _, eid := range ws.Graph.FindBetween(actorID, lowFriend.ID, kernel.RelFriend) {
		if r := ws.Graph.Get(eid); r.Strength < 10 || r.Strength > 10.5 {
			t.Fatalf("expected PinLow friend floor 10, got %.2f", r.Strength)
		}
	}
	for _, eid := range ws.Graph.FindBetween(actorID, vipBoss.ID, kernel.RelBoss) {
		r := ws.Graph.Get(eid)
		if r.Strength <= 60 || r.Meta[modern.MetaFavor] <= 0 {
			t.Fatalf("expected VIP boss strength boost & favor drip, got str=%.2f favor=%.2f", r.Strength, r.Meta[modern.MetaFavor])
		}
	}

	if len(ws.Graph.Outgoing(actorID, kernel.RelProfessor)) == 0 {
		t.Fatal("expected enrolled university student to keep/spawn RelProfessor")
	}
	if len(ws.Graph.Outgoing(actorID, kernel.RelMentor)) == 0 {
		t.Fatal("expected mentor preserved")
	}

	// Now overflow non-family contacts above 28 and verify O(1) ceiling pruning preserves VIP boss.
	for i := 0; i < 16; i++ {
		c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(c, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25})
		ws.Graph.Add(kernel.Relation{From: actorID, To: c.ID, Kind: kernel.RelAcquaintance, Strength: 10 + float64(i)})
	}
	ws.Clock.Tick = 15
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("prune tick: %v", err)
	}
	if cnt := modern.CountNonFamilyLivingContacts(ws, actorID); cnt > modern.MaxNonFamilyLivingContacts {
		t.Fatalf("expected non-family contacts pruned <= %d, got %d", modern.MaxNonFamilyLivingContacts, cnt)
	}
	if len(ws.Graph.FindBetween(actorID, vipBoss.ID, kernel.RelBoss)) == 0 {
		t.Fatal("expected VIP boss preserved during <=28 contact pruning")
	}

	// Ledger conservation intact after stipend & tax transfers.
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation violated: %v", err)
	}

	// Verify host language fluency multiplier feeds black-box quarterly social contact growth cleanly.
	if mult := modern.SocialLanguageFriendMult(map[string]float64{modern.LangJapanese: 15}, "JPN"); mult != 0.85 {
		t.Fatalf("expected SocialLanguageFriendMult 0.85 for low JPN fluency, got %.2f", mult)
	}
	jpnEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(jpnEnt, reg, modern.CompCountry, modern.CountryComponent{ISO3: "JPN"})
	pcLang := apcAfter
	pcLang.ResidenceCountryID = jpnEnt.ID
	pcLang.LanguageFluencies = map[string]float64{modern.LangJapanese: 15}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcLang)
	ws.Clock.Tick = 18
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("lang social tick: %v", err)
	}
}
