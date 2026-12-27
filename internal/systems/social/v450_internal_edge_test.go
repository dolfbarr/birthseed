package social

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func v450InternalWorld(t *testing.T, seed uint64, iso3, cityDefID string, ccy kernel.ResourceID) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "E", Kind: "currency", BaseFX: 0.9},
		{ID: "brl", Name: "BRL", Symbol: "R$", Kind: "currency", BaseFX: 5.0},
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), res, 1, 2, 3)
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ctry := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:policy_rate": 0.04, "modern:stat:stability": 75, "modern:stat:inflation": 0.02},
	})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: iso3, Currency: ccy, CPIIndex: 1.0, IncomeTaxRate: 0.25,
		TreasuryID: treas.ID, HouseholdPoolID: hhPool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: cityDefID, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, Population: 5_000_000, MedianFormalWage: 500_000,
	})
	return ws, reg, capPool.ID, ctry.ID, city.ID, hhPool.ID
}

func TestV450InternalHelpersKinshipRelocAndIdentityHomophily(t *testing.T) {
	t.Parallel()

	// 1. Nil/zero guards on autonomy & dating/identity helpers.
	if countLivingPersons(nil) != 0 || countOwnedBonds(nil, nil, 0) != 0 ||
		npcHasRomanticEdgeWith(nil, 0, 0) || npcCountLivingChildren(nil, 0) != 0 ||
		isKinOfActiveActor(nil, 0) != "" || isFamilyOrPartnerOfActiveActor(nil, 0) {
		t.Fatal("expected zero/false returns on nil WorldState helpers")
	}
	if _, ok := npcLivingSpouseID(nil, 0); ok {
		t.Fatal("expected false npcLivingSpouseID on nil ws")
	}
	setEntityLocatedCity(nil, 0, 0)
	if cityDefIDForEntity(nil, 0) != "" || primaryEthIDOf(nil) != "" {
		t.Fatal("expected empty string on nil/empty identity helpers")
	}
	ComputePairCompatOnGraph(nil, nil, 0, 0, "", nil)
	if collectActiveFamilyIDs(&kernel.WorldState{}) != nil {
		t.Fatal("expected nil family map when ActiveActorID == 0")
	}

	ws, reg, capPoolID, ctryID, cityID, hhPoolID := v450InternalWorld(t, 505, "USA", "modern:city:nyc", "usd")
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID

	// 2. Verify ALL reverse-edge kinship inversions in isKinOfActiveActor.
	revCases := []struct {
		edgeKind string
		want     string
	}{
		{kernel.RelAuntUncle, kernel.RelNieceNephew},
		{kernel.RelNieceNephew, kernel.RelAuntUncle},
		{kernel.RelParent, kernel.RelChild},
		{kernel.RelChild, kernel.RelParent},
		{kernel.RelGrandparent, kernel.RelGrandchild},
		{kernel.RelGrandchild, kernel.RelGrandparent},
		{kernel.RelSibling, kernel.RelSibling},
	}
	for _, tc := range revCases {
		relEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: relEnt.ID, To: actor.ID, Kind: tc.edgeKind, Strength: 60})
		if got := isKinOfActiveActor(ws, relEnt.ID); got != tc.want {
			t.Fatalf("reverse kin %s -> want %s, got %s", tc.edgeKind, tc.want, got)
		}
		if !isFamilyOrPartnerOfActiveActor(ws, relEnt.ID) {
			t.Fatalf("expected reverse kin %s recognized as family", tc.edgeKind)
		}
	}
	// Divorced spouse skipped by npcLivingSpouseID.
	divP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: divP.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageDivorced}})
	if _, ok := npcLivingSpouseID(ws, actor.ID); ok {
		t.Fatal("expected divorced spouse skipped")
	}

	// 3. pickAutonomousRelocCity: dead city, bare city, dead country, bare country, no-dest -> (0,0), then abroad-only pick.
	rng := kernel.SplitRNG(505, "reloc_test", 1, 1)
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	deadCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: false})
	cDeadCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cDeadCtry, reg, modern.CompCity, modern.CityComponent{CountryID: deadCtry.ID})
	bareCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cBareCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cBareCtry, reg, modern.CompCity, modern.CityComponent{CountryID: bareCtry.ID})
	if dc, dco := pickAutonomousRelocCity(ws, reg, cityID, ctryID, 0, rng); dc != 0 || dco != 0 {
		t.Fatalf("expected (0,0) when no valid destination cities, got (%d,%d)", dc, dco)
	}
	abroadCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(abroadCtry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur"})
	abroadCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(abroadCity, reg, modern.CompCity, modern.CityComponent{CountryID: abroadCtry.ID})
	if dc, dco := pickAutonomousRelocCity(ws, reg, cityID, ctryID, 0, rng); dc != abroadCity.ID || dco != abroadCtry.ID {
		t.Fatalf("expected abroad-only pick (%d,%d), got (%d,%d)", abroadCity.ID, abroadCtry.ID, dc, dco)
	}

	// 4. sampleContactHeritageAndBelief homophily fallback for both Devout & Observant rare-religion actors.
	for _, obs := range []string{string(modern.ReligiosityDevout), string(modern.ReligiosityObservant)} {
		actPC := modern.PersonComponent{ReligionID: string(modern.ReligionSikh), Religiosity: obs}
		matched := false
		for i := 0; i < 40; i++ {
			_, _, _, r, _ := sampleContactHeritageAndBelief(kernel.SplitRNG(uint64(i+1), "hom", 1, 1), "USA", "modern:city:nyc", modern.BioSexFemale, actPC, true)
			if r == modern.ReligionSikh {
				matched = true
				break
			}
		}
		if !matched {
			t.Fatalf("expected homophily redraw to match actor religion for %s", obs)
		}
	}

	// 5. hostLangFriendMult & whvSocialMult zero-country fallback, ComputePairCompatOnGraph missing CompPerson.
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if hostLangFriendMult(ctx, modern.PersonComponent{}) != 1.0 || whvSocialMult(ctx, modern.PersonComponent{}) != 1.0 {
		t.Fatal("expected 1.0 fallback for zero ResidenceCountryID")
	}
	ComputePairCompatOnGraph(ws, reg, 999999, actor.ID, "", &kernel.Relation{})
	ComputePairCompatOnGraph(ws, reg, actor.ID, divP.ID, "", &kernel.Relation{})

	// 6. DualSurnameSpanish, DualSurnamePortuguese, single-parent father-only & mother-only, NameOrderSurnameFirst in spawnDeliveredChildren.
	sys := New(capPoolID)
	for _, tc := range []struct {
		iso     string
		cityDef string
		ccy     kernel.ResourceID
		single  bool
		sex     string
		sur1st  bool
	}{
		{"ESP", "modern:city:madrid", "eur", false, modern.BioSexFemale, false},
		{"BRA", "modern:city:sao_paulo", "brl", false, modern.BioSexFemale, false},
		{"USA", "modern:city:nyc", "usd", true, modern.BioSexMale, false},
		{"USA", "modern:city:nyc", "usd", true, modern.BioSexFemale, false},
		{"CHN", "modern:city:beijing", "usd", false, modern.BioSexFemale, true},
	} {
		wsD, regD, capD, ctryD, cityD, _ := v450InternalWorld(t, 606, tc.iso, tc.cityDef, tc.ccy)
		sysD := New(capD)
		ctxD := &kernel.TickContext{State: wsD, Bus: kernel.NewEventBus(), Components: regD}
		ciD, _, _ := kernel.GetComponent[modern.CityComponent](wsD.Entities.Get(cityD), regD, modern.CompCity)
		ccD, _, _ := kernel.GetComponent[modern.CountryComponent](wsD.Entities.Get(ctryD), regD, modern.CompCountry)

		pA := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		wsD.ActiveActorID = pA.ID
		pAPC := modern.PersonComponent{
			AgeYears: 29, BiologicalSex: tc.sex, FullNameEN: "Maria Lopez", FullNameRU: "Elena Smirnova",
			ResidenceCountryID: ctryD, ResidenceCityID: cityD, CitizenshipCountryID: ctryD,
		}
		_ = kernel.SetComponent(pA, regD, modern.CompPerson, pAPC)
		var otherID kernel.EntityID
		if !tc.single {
			pB := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
			pBPC := modern.PersonComponent{
				AgeYears: 31, BiologicalSex: modern.BioSexMale, FullNameEN: "Carlos Garcia", FullNameRU: "Ivan Petrov",
				ResidenceCountryID: ctryD, ResidenceCityID: cityD, CitizenshipCountryID: ctryD,
			}
			if tc.sur1st {
				pBPC.NameOrder = statsdb.NameOrderSurnameFirst
				pBPC.GivenNameEN = "Wei"
				pBPC.GivenNameRU = "Wei"
			}
			_ = kernel.SetComponent(pB, regD, modern.CompPerson, pBPC)
			otherID = pB.ID
		}
		kids, _ := sysD.spawnDeliveredChildren(ctxD, pA, &pAPC, pA, &pAPC, otherID, otherID, 1, "natural", ciD, ccD, true)
		if len(kids) != 1 {
			t.Fatalf("spawnDeliveredChildren (%s single=%v): kids=%v", tc.iso, tc.single, kids)
		}
	}

	// 7. System guards: ActiveActorID==0, dead actor, missing CompPerson, incarcerated actor (child floor 5.0 + milestone skip),
	// ChildCareFamily, audFamilyDecay on RelPartner (<3 ticks) & RelSibling, runSimpleActorPolicy expensive market & bond cap.
	ws.ActiveActorID = 0
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick no actor: %v", err)
	}
	deadAct := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.ActiveActorID = deadAct.ID
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick dead actor: %v", err)
	}
	ws.ActiveActorID = actor.ID
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick bare actor: %v", err)
	}

	// Incarcerated actor with ChildCareFamily & dependent alcohol habit + minor child (<30 inv) + fresh partner + sibling.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, LegalStatus: modern.LegalStatusIncarcerated, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		ChildCareTier: modern.ChildCareFamily,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent}},
	})
	kid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(kid, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		ChildDev: &modern.ChildDevState{ParentInvolvement: 10},
	})
	kidMid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(kidMid, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		ChildDev: &modern.ChildDevState{ParentInvolvement: 45},
	})
	freshP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(freshP, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	sib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sib, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: kid.ID, Kind: kernel.RelChild, Strength: 30})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: kidMid.ID, Kind: kernel.RelChild, Strength: 50})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: freshP.ID, Kind: kernel.RelPartner, Strength: 70, Meta: map[string]float64{modern.MetaLastInteractTick: 10}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sib.ID, Kind: kernel.RelSibling, Strength: 70})

	// Peer with expensive market (shares < 1 -> breaks to bond buy) and missing-city peer.
	expMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(expMkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctryID, Currency: "usd", Price: 500_000_000})
	richPeer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(richPeer, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID, Traits: []string{"risk_taker"},
	})
	_ = ws.Ledger.Transfer(0, hhPoolID, richPeer.ID, "usd", 12_000_000, "seed:rp", true)
	orphanPeer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(orphanPeer, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 32, IsPeer: true, ResidenceCityID: 999999})

	ws.Clock.Tick = 12
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Incarcerated/peer tick 12: %v", err)
	}

	// 8. Networking PinHigh partner, PinLow blood relative, PrioHigh/PrioNorm partner, Apprenticeship MasterID mentor bonus,
	// and spawnStyledNPC for mentor/rival/protege/investor/client on a fresh low-contact adult.
	wsNet, regNet, capNet, ctryNet, cityNet, hhNet := v450InternalWorld(t, 707, "USA", "modern:city:nyc", "usd")
	sysNet := New(capNet)
	ctxNet := &kernel.TickContext{State: wsNet, Bus: kernel.NewEventBus(), Components: regNet}
	firmNet := wsNet.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmNet, regNet, modern.CompFirm, modern.FirmComponent{CityID: cityNet, SectorID: "tech"})
	actNet := wsNet.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 75, "core:stat:reputation": 70},
	})
	wsNet.ActiveActorID = actNet.ID
	_ = wsNet.Ledger.Transfer(0, hhNet, actNet.ID, "usd", 50_000_000, "seed:net", true)
	_ = kernel.SetComponent(actNet, regNet, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidenceCountryID: ctryNet, ResidenceCityID: cityNet, CitizenshipCountryID: ctryNet,
		Patents: []modern.PatentRecord{{ID: "p1"}},
	})
	_ = kernel.SetComponent(actNet, regNet, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmNet.ID, SectorID: "tech", Rung: 5, TenureMonths: 24, Performance: 85,
	})
	pHigh := wsNet.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pHigh, regNet, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctryNet, ResidenceCityID: cityNet})
	pNorm := wsNet.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pNorm, regNet, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctryNet, ResidenceCityID: cityNet})
	mom := wsNet.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(mom, regNet, modern.CompPerson, modern.PersonComponent{AgeYears: 58, ResidenceCountryID: ctryNet, ResidenceCityID: cityNet})
	master := wsNet.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(master, regNet, modern.CompPerson, modern.PersonComponent{AgeYears: 50, ResidenceCountryID: ctryNet, ResidenceCityID: cityNet})

	wsNet.Graph.Add(kernel.Relation{From: actNet.ID, To: pHigh.ID, Kind: kernel.RelPartner, Strength: 75, Tags: []string{modern.StageCohabiting}})
	wsNet.Graph.Add(kernel.Relation{From: actNet.ID, To: pNorm.ID, Kind: kernel.RelPartner, Strength: 75, Tags: []string{modern.StageCohabitingCommon}})
	wsNet.Graph.Add(kernel.Relation{From: actNet.ID, To: mom.ID, Kind: kernel.RelParent, Strength: 30})
	wsNet.Graph.Add(kernel.Relation{From: actNet.ID, To: master.ID, Kind: kernel.RelMentor, Strength: 60})
	// Add 6 alumni friends to hit drifted >= 5 cap in annual alumni drift.
	for i := 0; i < 6; i++ {
		al := wsNet.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(al, regNet, modern.CompPerson, modern.PersonComponent{AgeYears: 32, ResidenceCountryID: ctryNet, ResidenceCityID: cityNet})
		wsNet.Graph.Add(kernel.Relation{From: actNet.ID, To: al.ID, Kind: kernel.RelFriend, Strength: 60, Tags: []string{"alumni:uni"}, Meta: map[string]float64{modern.MetaNpcRung: 2}})
	}
	_ = kernel.SetComponent(actNet, regNet, modern.CompSocial, modern.SocialProfileComponent{
		CirclePriorities: map[string]string{modern.CirclePartner: modern.PrioHigh},
		ContactPins:      map[kernel.EntityID]string{pHigh.ID: modern.PinHigh, mom.ID: modern.PinLow},
		Apprenticeship:   &modern.ApprenticeshipState{MasterID: master.ID, MonthlyStipend: 100_000, Currency: "usd", MonthsCompleted: 14, MonthsRemaining: 1},
	})
	for q := 1; q <= 45; q++ {
		wsNet.Clock.Tick = kernel.Tick(q * 3)
		wsNet.PendingInterrupts = nil
		if err := sysNet.Tick(ctxNet); err != nil {
			t.Fatalf("Networking spawn tick %d: %v", wsNet.Clock.Tick, err)
		}
	}
	if countKindOut(wsNet, actNet.ID, kernel.RelInvestor) == 0 && countKindOut(wsNet, actNet.ID, kernel.RelClient) == 0 {
		t.Error("expected investor or key client spawned on global hub for high-rung patent holder")
	}

	// 9. Cover secrets_cascade.go edge.Meta == nil on HiddenAffair & HiddenPaternity.
	busSec := kernel.NewEventBus()
	sysNet.Subscribe(busSec)
	ctxSec := &kernel.TickContext{State: wsNet, Bus: busSec, Components: regNet}
	spNilMeta := wsNet.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	wsNet.Graph.Add(kernel.Relation{From: actNet.ID, To: spNilMeta.ID, Kind: kernel.RelSpouse, Strength: 80}) // Meta is nil
	busSec.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{SubjectID: actNet.ID, Kind: modern.SecretKindHiddenAffair, Severity: 50}})
	spNilMeta2 := wsNet.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	wsNet.Graph.Add(kernel.Relation{From: actNet.ID, To: spNilMeta2.ID, Kind: kernel.RelSpouse, Strength: 80}) // Meta is nil
	busSec.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{SubjectID: actNet.ID, Kind: modern.SecretKindHiddenPaternity, Severity: 50}})
	if err := busSec.Drain(ctxSec); err != nil {
		t.Fatalf("Drain nil-meta secrets: %v", err)
	}
}

func TestV450InternalFinalSocialMargin(t *testing.T) {
	t.Parallel()

	ws, reg, capPoolID, ctryID, cityID, hhPoolID := v450InternalWorld(t, 808, "CAN", "modern:city:toronto", "usd")
	sys := New(capPoolID)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// 1. onRedenominate ws==nil & dead/no-social person guards.
	if err := sys.onRedenominate(&kernel.TickContext{}, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}}); err != nil {
		t.Fatalf("onRedenominate nil ws: %v", err)
	}
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})

	// 2. Non-incarcerated actor with ChildCareFamily, ChildCareNanny, ParentInvolvement >= 60, future MetaLastActionTick,
	// dead lover / divorced spouse / already StageCohabitingCommon / broken-up fling / sterile & bare TTC partners.
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 20, "core:stat:education": 75, "core:stat:reputation": 65},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		ElderAutonomy: &modern.ElderAutonomyState{MobilityTier: 1},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		ChildCareTier: modern.ChildCareFamily, TryingToConceive: true,
		PrenatalPrepTier: modern.PrenatalPrepStandard,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		CirclePriorities: map[string]string{modern.CirclePartner: modern.PrioNorm},
		ActiveSurrogacy:  &modern.SurrogacyState{MonthsLeft: 1, RetryCount: 1},
		ActiveAdoption:   &modern.AdoptionState{MonthsLeft: 1, TotalMonths: 2, CostPaid: 50_000, Currency: ""},
	})

	happyKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(happyKid, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 9, ResidenceCountryID: ctryID, ResidenceCityID: cityID, ChildDev: &modern.ChildDevState{ParentInvolvement: 75},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: happyKid.ID, Kind: kernel.RelChild, Strength: 75})

	futFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(futFriend, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: futFriend.ID, Kind: kernel.RelFriend, Strength: 60, Meta: map[string]float64{modern.MetaLastActionTick: 999}})

	// Partners exercising dead/divorced/bare/sterile/cohabiting_common/2-committed sort/PrioNorm partner & TTC actor-gestating.
	deadP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	divP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	bareP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	sterileP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sterileP, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	fertileP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90}})
	_ = kernel.SetComponent(fertileP, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexMale, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadP.ID, Kind: kernel.RelPartner, Tags: []string{modern.StageCohabiting}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: divP.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageDivorced}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bareP.ID, Kind: kernel.RelPartner, Tags: []string{modern.StageCohabiting}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sterileP.ID, Kind: kernel.RelPartner, Tags: []string{modern.StageCohabitingCommon}, CreatedAt: 1})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: fertileP.ID, Kind: kernel.RelPartner, Tags: []string{modern.StageCohabiting}, CreatedAt: 1})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadP.ID, Kind: kernel.RelFling, Tags: []string{"rel_mode:" + modern.RelModeAffairSecret}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: divP.ID, Kind: kernel.RelFling, Tags: []string{modern.StageBrokenUp}})

	// Dead & nil-meta rivals for tickRivalryEvents guards.
	deadRiv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	liveRiv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadRiv.ID, Kind: kernel.RelRival})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: liveRiv.ID, Kind: kernel.RelRival})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1})

	// ComputePairCompatOnGraph with nil Meta on rel.
	nilMetaRel := &kernel.Relation{From: actor.ID, To: fertileP.ID, Kind: kernel.RelFriend}
	ComputePairCompatOnGraph(ws, reg, actor.ID, fertileP.ID, modern.DatingIntentLongTerm, nilMetaRel)
	if nilMetaRel.Meta == nil {
		t.Fatal("expected ComputePairCompatOnGraph to initialize nil Meta map")
	}

	// Adult child in city with tiny wage (hits sal<100 clamp & firstFirmByCity fallback), plus dead/crypto/listing markets for equity loop skip,
	// plus wealthy comfortable peer (cash > 18*scaledWage) and low-surplus peer (investAmt < 1000).
	tinyCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(tinyCity, reg, modern.CompCity, modern.CityComponent{CountryID: ctryID, MedianFormalWage: 10})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: false})
	tinyFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(tinyFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: tinyCity.ID, SectorID: "other_sector"})
	adultKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 70}})
	_ = kernel.SetComponent(adultKid, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 24, ResidenceCountryID: ctryID, ResidenceCityID: tinyCity.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultKid.ID, Kind: kernel.RelChild, Strength: 75})

	ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: false})
	cryptoMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(cryptoMkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctryID, AssetClass: modern.AssetClassCrypto, Currency: "usd", Price: 10_000})
	comfyPeer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(comfyPeer, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	_ = ws.Ledger.Transfer(0, hhPoolID, comfyPeer.ID, "usd", 12_000_000, "seed:comfy", true)
	tinyPeer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(tinyPeer, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: tinyCity.ID})
	_ = ws.Ledger.Transfer(0, hhPoolID, tinyPeer.ID, "usd", 100, "seed:tiny", true)

	// Purpose-shaped civic & creative NPCs + same-sex married NPC couple (viaAdopt) + co-residing child for ReciprocalModeCoResidence.
	civKin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(civKin, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		Typology: [4]int8{modern.AxisPurpose: 90, modern.AxisVenture: -50},
	})
	creKin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(creKin, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		Typology: [4]int8{modern.AxisPurpose: 90, modern.AxisVenture: 50},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: civKin.ID, Kind: kernel.RelSibling, Strength: 70})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: creKin.ID, Kind: kernel.RelSibling, Strength: 70})

	ssA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ssB := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(ssA, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexMale, IsPeer: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	_ = kernel.SetComponent(ssB, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexMale, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: ssA.ID, To: ssB.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85, Tags: []string{modern.StageMarried}})

	// Run multiple ticks including tick%12==6 to hit purpose chronicles, TTC actor-gestating, surrogacy, adoption, comfy lifestyle, etc.
	for k := 0; k < 25; k++ {
		ws.Clock.Tick = kernel.Tick(30 + k*12) // 30%12==6!
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Final margin tick %d: %v", ws.Clock.Tick, err)
		}
	}

	// Switch actor to ChildCareNanny + no-geo check + minor NotEnrolled without hobby (contextKey=="") + FocusUpskill adult.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 14, SchoolStatus: modern.SchoolStatusNotEnrolled, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		ChildCareTier: modern.ChildCareNanny,
	})
	ws.Clock.Tick = 360
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Minor no-hobby tick: %v", err)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 22, EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12,
		ResidenceCountryID: ctryID, ResidenceCityID: cityID,
	})
	ws.Focus = kernel.FocusUpskill
	ws.Clock.Tick = 363
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("FocusUpskill tick: %v", err)
	}

	// Saudi domestic Sunni NPC turning 18 on birthday tick -> hits !abroad majority-religion protection & UpbringingReligionID fallback.
	wsSAU, regSAU, capSAU, sauID, riyID, _ := v450InternalWorld(t, 919, "SAU", "modern:city:riyadh", "usd")
	actSAU := wsSAU.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	wsSAU.ActiveActorID = actSAU.ID
	_ = kernel.SetComponent(actSAU, regSAU, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: sauID, ResidenceCityID: riyID, CitizenshipCountryID: sauID,
	})
	sauNPC := wsSAU.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sauNPC, regSAU, modern.CompPerson, modern.PersonComponent{
		AgeYears: 18, BirthTick: 0, ResidenceCountryID: sauID, ResidenceCityID: riyID, CitizenshipCountryID: sauID,
		ReligionID: string(modern.ReligionSunniIslam), UpbringingReligionID: "", Religiosity: string(modern.ReligiosityObservant),
	})
	wsSAU.Clock.Tick = 216
	if err := New(capSAU).Tick(&kernel.TickContext{State: wsSAU, Bus: kernel.NewEventBus(), Components: regSAU}); err != nil {
		t.Fatalf("SAU belief tick: %v", err)
	}
}
