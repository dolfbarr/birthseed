package social_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/social"
)

func v450SocialWorld(t *testing.T, seed uint64, iso3 string, ccy kernel.ResourceID) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "E", Kind: "currency", BaseFX: 0.9},
		{ID: "rub", Name: "RUB", Symbol: "R", Kind: "currency", BaseFX: 90.0},
		{ID: "cny", Name: "CNY", Symbol: "Y", Kind: "currency", BaseFX: 7.2},
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), res, 1, 2, 3)
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})

	ctry := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:policy_rate": 0.04,
			"modern:stat:stability":   75,
			"modern:stat:inflation":   0.025,
		},
	})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: iso3, Currency: ccy, CPIIndex: 1.0, IncomeTaxRate: 0.25,
		GDPPerCapitaUSD: 65_000, TreasuryID: treas.ID, HouseholdPoolID: hhPool.ID,
		CrudeMarriageRate: 6.0, CrudeDivorceRate: 2.5,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:nyc", Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, Population: 8_000_000, MedianFormalWage: 500_000,
		RentIndex: 1.4, PropertyIndex: 1.4, MonthlyDepthUSD: 100_000_000,
	})
	return ws, reg, capPool.ID, ctry.ID, city.ID, treas.ID, hhPool.ID
}

func TestV450SocialRedenomRelationshipsAndSimpleActorPolicy(t *testing.T) {
	t.Parallel()

	ws, reg, capPoolID, ctryID, cityID, _, hhPoolID := v450SocialWorld(t, 41, "USA", "usd")
	sys := social.New(capPoolID)
	sys.Subscribe(nil) // nil guard

	bus := kernel.NewEventBus()
	sys.Subscribe(bus)

	// Second domestic city & foreign country for inter-city/cross-border decay, diaspora filial pressure, and NPC relocation.
	city2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:chicago", Alive: true})
	_ = kernel.SetComponent(city2, reg, modern.CompCity, modern.CityComponent{CountryID: ctryID, MedianFormalWage: 420_000})
	foreignCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(foreignCtry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, HouseholdPoolID: hhPoolID})
	foreignCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:berlin", Alive: true})
	_ = kernel.SetComponent(foreignCity, reg, modern.CompCity, modern.CityComponent{CountryID: foreignCtry.ID, MedianFormalWage: 120_000})

	// Domestic firm & equity market for adult child career + peer surplus investing.
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: cityID, SectorID: "tech"})
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctryID, SectorID: "tech", Currency: "usd", Price: 10_000})

	// Active actor with unmanaged depression + dependent alcohol habit + high salary + all SocialProfile commitments for redenom.
	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 80, "core:stat:stress": 30, "core:stat:education": 75, "core:stat:reputation": 50,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		ChildCareTier: modern.ChildCareNanny, BandwidthCap: 80, BandwidthUsed: 75,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, Currency: "usd", MonthlySalary: 2_000_000,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Chronics: []modern.ChronicCondition{{Kind: modern.MHKindDepression, Stage: "moderate"}},
		Habits:   []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent, ExposureMonths: 24}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		TermLifeFaceLocal:   500_000,
		TermLifeCurrency:    "", // falls back to residence currency "usd"
		Apprenticeship:      &modern.ApprenticeshipState{MonthlyStipend: 100_000, Currency: "usd", MonthsCompleted: 12, MonthsRemaining: 1},
		ActiveInvestorOffer: &modern.InvestorTermVoucher{MaxCheckLocal: 2_000_000, Currency: "usd", ExpiresAt: 5},
		ActiveIVF:           &modern.IVFCycleState{CostPaid: 50_000, Currency: "usd", MonthsLeft: 5},
		ActiveSurrogacy:     &modern.SurrogacyState{CostPaid: 80_000, Currency: "usd", MonthsLeft: 5},
		ActiveAdoption:      &modern.AdoptionState{CostPaid: 5, Currency: "usd", MonthsLeft: 5}, // < factor -> clamps to 1
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Test onRedenominate guards & rescaling of all 6 SocialProfile fields.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain redenom: %v", err)
	}
	socAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	if socAfter.TermLifeFaceLocal != 50_000 || socAfter.Apprenticeship.MonthlyStipend != 10_000 ||
		socAfter.ActiveInvestorOffer.MaxCheckLocal != 200_000 || socAfter.ActiveIVF.CostPaid != 5_000 ||
		socAfter.ActiveSurrogacy.CostPaid != 8_000 || socAfter.ActiveAdoption.CostPaid != 1 {
		t.Fatalf("unexpected redenominated social profile: %+v", socAfter)
	}

	// Set up relationships:
	// - dead spouse (widowhood sync)
	// - minor child in different city with low ParentInvolvement (<30, age 10) + reverse RelParent
	// - domestic inter-city friend + foreign friend + stale acquaintance (<15 strength, old tick -> pruned)
	// - diaspora elderly parent (no recent remit -> filial stress) & remitted elderly parent (+health)
	// - cohabiting partner (silent >= 3 ticks -> romance decay)
	// - adult child (unemployed -> SelectAdultChildCareer)
	// - wealthy risk-taker peer (buys equities twice) + wealthy conservative peer (buys sovereign bond)
	deadSp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadSp.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageMarried}})

	minorKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minorKid, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCountryID: ctryID, ResidenceCityID: city2.ID,
		ChildDev: &modern.ChildDevState{ParentInvolvement: 20},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: minorKid.ID, Kind: kernel.RelChild, Strength: 60})
	ws.Graph.Add(kernel.Relation{From: minorKid.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 60})

	interCityFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(interCityFriend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: ctryID, ResidenceCityID: city2.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: interCityFriend.ID, Kind: kernel.RelFriend, Strength: 60, CreatedAt: 0})

	foreignFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(foreignFriend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: foreignCtry.ID, ResidenceCityID: foreignCity.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: foreignFriend.ID, Kind: kernel.RelFriend, Strength: 60, CreatedAt: 0})

	staleAcq := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(staleAcq, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	staleEdge := ws.Graph.Add(kernel.Relation{From: actor.ID, To: staleAcq.ID, Kind: kernel.RelAcquaintance, Strength: 10, Tags: []string{modern.StageAcquaintance}, CreatedAt: 1})

	diasporaParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 70}})
	_ = kernel.SetComponent(diasporaParent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 70, ResidenceCountryID: foreignCtry.ID, ResidenceCityID: foreignCity.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: diasporaParent.ID, Kind: kernel.RelParent, Strength: 75, Meta: map[string]float64{}})

	remitParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 70}})
	_ = kernel.SetComponent(remitParent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 70, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: remitParent.ID, Kind: kernel.RelParent, Strength: 75, Meta: map[string]float64{"last_remit_tick": 29, "last_remit_ratio": 0.30}})

	cohabPartner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(cohabPartner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 36, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: cohabPartner.ID, Kind: kernel.RelPartner, Strength: 70, Tags: []string{modern.StageCohabiting}, Meta: map[string]float64{modern.MetaLastInteractTick: 1, modern.MetaRomance: 70}})

	adultChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 72}})
	_ = kernel.SetComponent(adultChild, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: ctryID, ResidenceCityID: cityID, Traits: []string{"ambitious"},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultChild.ID, Kind: kernel.RelChild, Strength: 80})

	riskPeer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 65}})
	_ = kernel.SetComponent(riskPeer, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID, Traits: []string{"risk_taker", "ambitious"},
	})
	_ = ws.Ledger.Transfer(0, hhPoolID, riskPeer.ID, "usd", 20_000_000, "seed:risk", true)

	consPeer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 65}})
	_ = kernel.SetComponent(consPeer, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID, Traits: []string{"frugal"},
	})
	_ = ws.Ledger.Transfer(0, hhPoolID, consPeer.ID, "usd", 20_000_000, "seed:cons", true)

	// Run 2 quarterly ticks (tick 30 & tick 33) so riskPeer buys equities twice (hit existing RelOwns qty_millis add)
	// and consPeer buys bonds, apprenticeship graduates, staleAcq pruned, widowhood synced.
	for _, tk := range []kernel.Tick{30, 33} {
		ws.Clock.Tick = tk
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tk, err)
		}
	}

	if ws.Graph.Get(staleEdge.ID) != nil {
		t.Fatal("expected stale acquaintance edge pruned after >= 24 silent ticks with strength < 15")
	}
	if remitParent.BaseStats["core:stat:health"] <= 70 {
		t.Fatalf("expected remitted elderly parent health increased, got %f", remitParent.BaseStats["core:stat:health"])
	}
	acCar, _, _ := kernel.GetComponent[modern.CareerComponent](adultChild, reg, modern.CompCareer)
	if acCar.EmployerID == 0 {
		t.Fatal("expected adult child assigned career via SelectAdultChildCareer")
	}
	if len(ws.Graph.FindBetween(riskPeer.ID, mkt.ID, kernel.RelOwns)) == 0 {
		t.Fatal("expected risk_taker peer to purchase domestic equity")
	}
	if len(ws.Graph.Outgoing(consPeer.ID, kernel.RelOwns)) == 0 {
		t.Fatal("expected conservative peer to purchase domestic sovereign bond")
	}
	socGrad, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	if socGrad.Apprenticeship != nil {
		t.Fatal("expected apprenticeship graduated and cleared")
	}
	apcGrad, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(apcGrad.EarnedDegrees) == 0 || apcGrad.EarnedDegrees[0].Tier != "vocational" {
		t.Fatalf("expected vocational degree granted upon apprenticeship graduation, got %+v", apcGrad.EarnedDegrees)
	}
}

func TestV450SocialNPCAutonomyBidirectionalElderCareAndNetworking(t *testing.T) {
	t.Parallel()

	ws, reg, capPoolID, ctryID, cityID, _, hhPoolID := v450SocialWorld(t, 73, "USA", "usd")
	sys := social.New(capPoolID)
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Second city & firm for NPC relocation + mini-graph colleague/rival/partner formation + networking spawns.
	city2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:sf", Alive: true})
	_ = kernel.SetComponent(city2, reg, modern.CompCity, modern.CityComponent{CountryID: ctryID, MedianFormalWage: 520_000})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: cityID, SectorID: "tech"})

	// 1. Aging wealthy active actor (age 70) with severe elder autonomy need -> receives ReciprocalCareOffer + NPC bidirectional interrupts.
	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 45, "core:stat:stress": 25, "core:stat:education": 80, "core:stat:reputation": 70,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, hhPoolID, actor.ID, "usd", 25_000_000, "seed:actor", true)
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 70, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		EnrolledDegree: modern.DegreePhD, EnrolledMajor: "engineering", DegreeMonthsLeft: 12,
		Patents: []modern.PatentRecord{{ID: "pat1"}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		ElderAutonomy: &modern.ElderAutonomyState{MobilityTier: 3, CognitiveTier: 3},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, SectorID: "tech", Rung: 5, TenureMonths: 24, Performance: 85,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyTennis, Domain: "sports", Skill: 55, Active: true}},
	})

	// Adult child in city2 with savings (triggers ReciprocalModeCostFac 35% cost-share) + high Purpose typology for civic/creative chronicle.
	richChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 75}})
	_ = kernel.SetComponent(richChild, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: city2.ID, CitizenshipCountryID: ctryID,
		AlumniInstitutionID: "mit",
		Typology:            [4]int8{modern.AxisHorizon: 80, modern.AxisVenture: 50, modern.AxisPurpose: 75},
	})
	_ = ws.Ledger.Transfer(0, hhPoolID, richChild.ID, "usd", 15_000_000, "seed:child", true)
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: richChild.ID, Kind: kernel.RelChild, Strength: 70})

	// Broke sibling (kin bailout), wealthy peer friend (venture invite), estranged friend (reconciliation), married sibling (NPC birth + relocation).
	brokeSib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(brokeSib, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 36, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		AlumniInstitutionID: "mit", Typology: [4]int8{modern.AxisHorizon: 90, modern.AxisVenture: -40, modern.AxisPurpose: 80},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: brokeSib.ID, Kind: kernel.RelSibling, Strength: 65})

	ventureFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(ventureFriend, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		AlumniInstitutionID: "mit", Typology: [4]int8{modern.AxisVenture: 90},
	})
	_ = kernel.SetComponent(ventureFriend, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID, Rung: 2})
	_ = ws.Ledger.Transfer(0, hhPoolID, ventureFriend.ID, "usd", 5_000_000, "seed:vf", true)
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ventureFriend.ID, Kind: kernel.RelFriend, Strength: 75})

	estrangedFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(estrangedFriend, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
	})
	_ = kernel.SetComponent(estrangedFriend, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID, Rung: 2})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: estrangedFriend.ID, Kind: kernel.RelFriend, Strength: 20})

	// Married NPC sibling couple to hit NPC autonomous reproduction & relocation with spouse/minor child.
	marSib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	marSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(marSib, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, BiologicalSex: modern.BioSexFemale, FullNameEN: "Anna Smith", FullNameRU: "Anna Smith",
		ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		Typology: [4]int8{modern.AxisHorizon: 95},
	})
	_ = kernel.SetComponent(marSpouse, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, BiologicalSex: modern.BioSexMale, FullNameEN: "John Doe", FullNameRU: "John Doe",
		ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: marSib.ID, Kind: kernel.RelSibling, Strength: 75})
	ws.Graph.Add(kernel.Relation{From: marSib.ID, To: marSpouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85, Tags: []string{modern.StageMarried}})

	// Networking: VIP pins (High/Low), circle priorities (High/Norm/Off), Boss favor, Prison fixer prune, Alumni drift, Rivals (high & low rivalry), and >28 contacts pruning.
	bossEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(bossEnt, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 48, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bossEnt.ID, Kind: kernel.RelBoss, Strength: 60, Meta: map[string]float64{modern.MetaEmployerID: float64(firm.ID)}})

	prisonFixer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(prisonFixer, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	prisonEdge := ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: prisonFixer.ID, Kind: kernel.RelFixer, Strength: 15,
		Tags: []string{"origin:prison"}, Meta: map[string]float64{modern.MetaLastActionTick: 0},
	})

	alumniFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(alumniFriend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: alumniFriend.ID, Kind: kernel.RelFriend, Strength: 70, Tags: []string{"alumni:uni"}, Meta: map[string]float64{modern.MetaNpcRung: 2, modern.MetaInfluence: 0.4}})

	rivalHigh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(rivalHigh, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: rivalHigh.ID, Kind: kernel.RelRival, Strength: 30, Meta: map[string]float64{modern.MetaRivalry: 60}})

	rivalLow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(rivalLow, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: rivalLow.ID, Kind: kernel.RelRival, Strength: 30, Meta: map[string]float64{modern.MetaRivalry: 20}})

	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		CirclePriorities: map[string]string{
			modern.CircleFamily: modern.PrioHigh,
			modern.CircleUseful: modern.PrioOff,
		},
		ContactPins: map[kernel.EntityID]string{
			ventureFriend.ID:   modern.PinHigh,
			estrangedFriend.ID: modern.PinLow,
		},
		ActiveLetters: []modern.RecommendationLetter{{ExpiresAt: 5}, {ExpiresAt: 999}},
	})

	// Sweep quarterly & monthly ticks across 150 ticks to exercise elder care offer, bidirectional interrupts,
	// NPC births/marriages/relocations, mini-graph triadic edges, networking spawns, and rivalry storylets.
	seenStories := make(map[string]int)
	for tick := kernel.Tick(24); tick <= 180; tick += 3 {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		// Keep actor ReciprocalCare nil until triggered once; keep estrangedFriend strength in 5..35.
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Sweep tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			seenStories[intr.StoryletID]++
		}
		// Keep estrangedFriend within reconciliation range so PinLow doesn't floor it past 5.
		for _, rid := range ws.Graph.FindBetween(actor.ID, estrangedFriend.ID, kernel.RelFriend) {
			if r := ws.Graph.Get(rid); r != nil && r.Strength < 15 {
				r.Strength = 20
			}
		}
	}

	if ws.Graph.Get(prisonEdge.ID) != nil {
		t.Fatal("expected stale prison fixer contact pruned after 24 silent ticks")
	}
	if seenStories[modern.StoryletElderReciprocalCare] == 0 {
		t.Error("expected StoryletElderReciprocalCare triggered for age-70 actor needing elder care")
	}
	if seenStories[modern.StoryletRivalCreditTheft]+seenStories[modern.StoryletRivalPromotionRace]+seenStories[modern.StoryletRivalReconcile] == 0 {
		t.Error("expected at least one workplace rivalry storylet triggered")
	}

	// Verify hard O(1) contact ceiling pruning (> MaxNonFamilyLivingContacts = 28) while preserving PinHigh and cofounder tags.
	cofounder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(cofounder, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 32, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	cofEdge := ws.Graph.Add(kernel.Relation{From: actor.ID, To: cofounder.ID, Kind: kernel.RelColleague, Strength: 5, Tags: []string{"cofounder"}, CreatedAt: 182})
	for i := 0; i < 32; i++ {
		c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(c, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: c.ID, Kind: kernel.RelAcquaintance, Strength: float64(10 + i)})
	}
	beforePrune := modern.CountNonFamilyLivingContacts(ws, actor.ID)
	ws.Clock.Tick = 183
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Pruning tick 183: %v", err)
	}
	if afterPrune := modern.CountNonFamilyLivingContacts(ws, actor.ID); afterPrune >= beforePrune {
		t.Fatalf("expected non-family contacts pruned below %d, got %d", beforePrune, afterPrune)
	}
	if ws.Graph.Get(cofEdge.ID) == nil {
		t.Fatal("expected cofounder contact protected from hard ceiling pruning")
	}
}
