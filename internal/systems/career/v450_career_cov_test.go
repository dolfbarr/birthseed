package career

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func setupV450CareerWorld(seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, *kernel.EventBus, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.90},
	}, 1, 2, 3)
	ws.RedenomFactor["usd"] = 1.0
	ws.RedenomFactor["eur"] = 1.0
	ws.Ledger.FXRates["eur"] = 0.90

	hhUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treasUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hhUS.ID, "usd", 500_000_000, "init")
	cUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cUS, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:                 "USA",
		Currency:             "usd",
		CPIIndex:             1.0,
		IncomeTaxRate:        0.25,
		TZOffset:             -5,
		NaturalUnemp:         0.04,
		LaborMarketTightness: 1.3,
		HouseholdPoolID:      hhUS.ID,
		TreasuryID:           treasUS.ID,
		Region:               "north_america",
	})
	cityUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityUS, reg, modern.CompCity, modern.CityComponent{
		CountryID:        cUS.ID,
		MedianFormalWage: 600_000,
	})

	hhEU := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treasEU := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hhEU.ID, "eur", 500_000_000, "init")
	cEU := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cEU, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "DEU",
		Currency:        "eur",
		CPIIndex:        1.0,
		IncomeTaxRate:   0.30,
		TZOffset:        1,
		HouseholdPoolID: hhEU.ID,
		TreasuryID:      treasEU.ID,
		Region:          "western_europe",
	})
	cityEU := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityEU, reg, modern.CompCity, modern.CityComponent{
		CountryID:        cEU.ID,
		MedianFormalWage: 450_000,
	})

	return ws, reg, kernel.NewEventBus(), hhUS.ID, treasUS.ID, cUS.ID, cityUS.ID, cEU.ID, cityEU.ID
}

func TestV450CareerFocusModesRegulatedGatesMobilityAndHelpers(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, _, cUS, cityUS, cEU, cityEU := setupV450CareerWorld(4550)
	sys := New().WithCatalog(nil, nil)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. Exercise ALL applyFocus branches across age brackets & special careers.
	for _, tc := range []struct {
		name  string
		focus kernel.FocusMode
		age   int
		defID string
	}{
		{"grind_toddler", kernel.FocusGrindCareer, 4, ""},
		{"grind_youth", kernel.FocusGrindCareer, 14, ""},
		{"grind_dancer", kernel.FocusGrindCareer, 32, "dancer_principal"},
		{"grind_pro_30", kernel.FocusGrindCareer, 31, "pro_athlete_football"},
		{"grind_pro_35", kernel.FocusGrindCareer, 35, "pro_athlete_football"},
		{"grind_esports_24", kernel.FocusGrindCareer, 25, "esports_pro"},
		{"grind_esports_28", kernel.FocusGrindCareer, 28, "esports_pro"},
		{"upskill_youth", kernel.FocusUpskill, 15, ""},
		{"upskill_adult", kernel.FocusUpskill, 28, ""},
		{"network_youth", kernel.FocusNetwork, 15, ""},
		{"network_adult", kernel.FocusNetwork, 28, ""},
		{"scout_toddler", kernel.FocusScoutDeals, 4, ""},
		{"scout_youth", kernel.FocusScoutDeals, 14, ""},
		{"scout_adult", kernel.FocusScoutDeals, 28, ""},
		{"recover_adult", kernel.FocusRecover, 28, "software_engineer"},
	} {
		ent := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			Alive: true,
			BaseStats: map[kernel.StatID]float64{
				statEducation:              40,
				statStress:                 30,
				statReputation:             10,
				statHealth:                 80,
				"core:stat:social_capital": 20,
			},
		})
		pc := modern.PersonComponent{AgeYears: tc.age, Innate: modern.DefaultInnateAttributes(), BandwidthCap: 100}
		car := modern.CareerComponent{EmployerID: 1, CareerDefID: tc.defID, Performance: 60}
		sys.applyFocus(tc.focus, ent, &car, tc.defID != "", pc, modern.ItemAggregateEffects{})
		if tc.focus == kernel.FocusRecover && car.Performance >= 60 {
			t.Fatalf("expected FocusRecover to decay performance from 60, got %.2f", car.Performance)
		}
		if tc.name == "scout_toddler" && ent.BaseStats[statStress] >= 30 {
			t.Fatalf("expected toddler FocusScoutDeals to lower stress, got %.2f", ent.BaseStats[statStress])
		}
		if tc.name == "scout_youth" && ent.BaseStats["core:stat:social_capital"] <= 20 {
			t.Fatalf("expected youth FocusScoutDeals to raise social_capital")
		}
	}

	// 2. meetsRegulatedCareerGate: MinAge, RequireCleanRecord, JudicialRole, SurgicalResidency (missing & history fallback).
	if meetsRegulatedCareerGate(modern.CareerDef{MinAge: 30}, modern.PersonComponent{AgeYears: 25}, modern.CareerComponent{}, "USA") {
		t.Fatalf("expected MinAge gate failure")
	}
	if meetsRegulatedCareerGate(modern.CareerDef{RequireCleanRecord: true}, modern.PersonComponent{CriminalRecord: []modern.ConvictionRecord{{OffenseID: modern.OffenseBurglary}}}, modern.CareerComponent{}, "USA") {
		t.Fatalf("expected RequireCleanRecord gate failure")
	}
	if meetsRegulatedCareerGate(modern.CareerDef{ID: "trial_judge"}, modern.PersonComponent{AgeYears: 22}, modern.CareerComponent{}, "USA") {
		t.Fatalf("expected judicial min age gate failure")
	}
	if meetsRegulatedCareerGate(modern.CareerDef{RequireSurgicalResidency: true}, modern.PersonComponent{AgeYears: 35}, modern.CareerComponent{CareerDefID: "intern"}, "USA") {
		t.Fatalf("expected surgical residency gate failure without residency or history")
	}
	if !meetsRegulatedCareerGate(modern.CareerDef{RequireSurgicalResidency: true}, modern.PersonComponent{
		AgeYears:      40,
		CareerHistory: []modern.TrackExperience{{PeakRoleDefID: "attending_surgeon"}},
	}, modern.CareerComponent{CareerDefID: "intern"}, "USA") {
		t.Fatalf("expected backward-compat practicing surgeon history to pass surgical residency gate")
	}

	// 3. applyMobilityPromoOdds: cross-country TZ desync + Rung>=3 + global_operator trait.
	pcMob := modern.PersonComponent{ResidenceCountryID: cEU, EarnedTraits: []string{"global_operator"}}
	carMob := modern.CareerComponent{EmployerCountryID: cUS, RemoteTier: modern.RemoteGlobal, Rung: 4, Branch: "mgmt"}
	pAdj := sys.applyMobilityPromoOdds(ctx, pcMob, carMob, 0.50)
	if pAdj <= 0 || pAdj >= 0.96 {
		t.Fatalf("unexpected applyMobilityPromoOdds result: %.4f", pAdj)
	}

	// 4. estimateOfferSalary: remote cross-country COLA + Nash tightness + TechWaves mature/disruption obsolescence + min 100 clamp.
	twPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:techwaves", Alive: true})
	_ = kernel.SetComponent(twPool, reg, modern.CompTechWaves, modern.TechWavesComponent{
		Waves: []modern.TechWaveRecord{
			{ID: "ai", Phase: "disruption"},
			{ID: "cloud", Phase: "mature"},
		},
	})
	ccUS, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cUS), reg, modern.CompCountry)
	ciUS, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityUS), reg, modern.CompCity)
	sal := sys.estimateOfferSalary(ws, reg, modern.PersonComponent{ResidenceCountryID: cEU, ResidenceCityID: cityEU}, ccUS, ciUS, cUS, 1.5, modern.RemoteGlobal, 2, 60)
	if sal <= 100 {
		t.Fatalf("expected positive remote offer salary, got %d", sal)
	}
	tinySal := sys.estimateOfferSalary(ws, reg, modern.PersonComponent{ResidenceCountryID: cUS, ResidenceCityID: cityUS}, ccUS, modern.CityComponent{MedianFormalWage: 1}, cUS, 0.1, modern.RemoteOnsite, 1, 0)
	if tinySal != 100 {
		t.Fatalf("expected floor salary 100, got %d", tinySal)
	}

	// 5. promoNetworkAdjustment: boss/mentor influence cap, unresolved rival drag, Granovetter cross-firm weak ties.
	if promoNetworkAdjustment(nil, 0) != 0 {
		t.Fatalf("expected 0 for nil ws")
	}
	pEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	myFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	otherFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	ws.Graph.Add(kernel.Relation{From: pEnt.ID, To: myFirm.ID, Kind: kernel.RelEmployedBy})
	for i := 0; i < 3; i++ {
		m := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: pEnt.ID, To: m.ID, Kind: kernel.RelMentor, Strength: 85, Meta: map[string]float64{modern.MetaInfluence: 0.80}})
	}
	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: pEnt.ID, To: rival.ID, Kind: kernel.RelRival, Strength: 10, Meta: map[string]float64{modern.MetaRivalry: 75}})
	lowBoss := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: pEnt.ID, To: lowBoss.ID, Kind: kernel.RelBoss, Strength: 40})
	// Weak ties: 1 same-firm + 4 cross-firm (capped at +0.045).
	sameCol := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: sameCol.ID, To: myFirm.ID, Kind: kernel.RelEmployedBy})
	ws.Graph.Add(kernel.Relation{From: pEnt.ID, To: sameCol.ID, Kind: kernel.RelColleague, Strength: 35})
	for i := 0; i < 4; i++ {
		ext := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: ext.ID, To: otherFirm.ID, Kind: kernel.RelEmployedBy})
		ws.Graph.Add(kernel.Relation{From: pEnt.ID, To: ext.ID, Kind: kernel.RelAcquaintance, Strength: 35})
	}
	netAdj := promoNetworkAdjustment(ws, pEnt.ID)
	// +0.08 mentor cap + 0.045 weak tie cap - 0.06 rival drag = +0.065.
	if math.Abs(netAdj-0.065) > 1e-6 {
		t.Fatalf("expected promoNetworkAdjustment=+0.065, got %.4f", netAdj)
	}

	// 6. Helper edge guards: resetCareerCOLABaseline, activeCredTags, countryISO3, householdPoolFor, resolveFirmOrPoolPayer, countryTZDiff, forfeitEmployerRSUs, decrementEmployerHeadcount.
	sys.resetCareerCOLABaseline(nil, nil, nil)
	if tags := sys.activeCredTags(nil, nil, "USA"); tags != nil {
		t.Fatalf("expected nil activeCredTags for nil ctx")
	}
	if iso := sys.countryISO3(ctx, 0, 99999); iso != "USA" {
		t.Fatalf("expected fallback USA ISO3, got %q", iso)
	}
	if pool := sys.householdPoolFor(ctx, 0, 99999); pool != 0 {
		t.Fatalf("expected 0 fallback pool, got %d", pool)
	}
	if payer, od := resolveFirmOrPoolPayer(ctx, 9999, 0, 0, "usd", 100); payer != 9999 || od {
		t.Fatalf("expected fallback employerID=9999 od=false, got %d %v", payer, od)
	}
	if _, ok := countryTZDiff(ctx, 99999, cUS); ok {
		t.Fatalf("expected false countryTZDiff for missing entity")
	}
	noCC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	if _, ok := countryTZDiff(ctx, noCC.ID, cUS); ok {
		t.Fatalf("expected false countryTZDiff for entity without CompCountry")
	}
	forfeitEmployerRSUs(nil, 1, 2)
	decrementEmployerHeadcount(nil, nil, 0)
	deadFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: false})
	decrementEmployerHeadcount(ws, reg, deadFirm.ID)
	liveFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(liveFirm, reg, modern.CompFirm, modern.FirmComponent{Headcount: 5})
	decrementEmployerHeadcount(ws, reg, liveFirm.ID)
	lfAfter, _, _ := kernel.GetComponent[modern.FirmComponent](liveFirm, reg, modern.CompFirm)
	if lfAfter.Headcount != 4 {
		t.Fatalf("expected Headcount decremented 5->4, got %d", lfAfter.Headcount)
	}
}

func TestV450CareerMilitaryOfficerBoardsPensionRSUsAndSideHustles(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, treasUS, cUS, cityUS, cEU, cityEU := setupV450CareerWorld(4551)
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. Military 20yr pension vesting + Officer Grade 1..5 board promotion -> senior_command_officer,
	// top grade O-6 window reset, and 2-strike Up-or-Out discharge!
	empFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(empFirm, reg, modern.CompFirm, modern.FirmComponent{Headcount: 12, CityID: cityUS, SectorID: "defense"})
	officer := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statEducation: 90, "core:stat:reputation": 85},
	})
	ws.ActiveActorID = officer.ID
	ws.Graph.Add(kernel.Relation{From: officer.ID, To: empFirm.ID, Kind: kernel.RelEmployedBy})
	ccUS, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cUS), reg, modern.CompCountry)

	pcMil := modern.PersonComponent{
		AgeYears:              42,
		ResidenceCountryID:    cUS,
		ResidenceCityID:       cityUS,
		MilitaryServiceMonths: modern.MilitaryPensionVestMonths,
		Degrees:               []string{modern.DegreeMasters},
		Innate:                modern.InnateAttributes{Intellect: 16, Charisma: 16, Willpower: 16},
		Military:              &modern.MilitaryCareerState{OfficerGrade: 0, BoardMonthsUntilReview: 0},
	}
	carMil := modern.CareerComponent{
		EmployerID:        empFirm.ID,
		EmployerCountryID: 0, // exercises fallback to ResidenceCountryID
		TrackID:           "military",
		CareerDefID:       "commissioned_officer",
		Rung:              4,
		Currency:          "usd",
		MonthlySalary:     500_000,
		BaseMonthlySalary: 550_000, // > MonthlySalary branch
		Performance:       92,
	}
	// First tick initializes OfficerGrade=1, vests pension, sets BoardMonthsUntilReview.
	sys.applyV2170MilitaryCareerTick(ctx, officer, officer.ID, &pcMil, &carMil, ccUS, true)
	if !pcMil.Military.PensionVested || pcMil.Military.OfficerGrade != 1 || pcMil.Military.PensionCountryID != cUS {
		t.Fatalf("expected pension vested and OfficerGrade=1: %+v", pcMil.Military)
	}
	// Test Rung>=5 initial OfficerGrade=5.
	pcMil.Military.OfficerGrade = 0
	carMil.Rung = 5
	sys.applyV2170MilitaryCareerTick(ctx, officer, officer.ID, &pcMil, &carMil, ccUS, true)
	if pcMil.Military.OfficerGrade != 5 {
		t.Fatalf("expected Rung>=5 init OfficerGrade=5, got %d", pcMil.Military.OfficerGrade)
	}
	// Promote O-4 -> O-5 (triggers senior_command_officer upgrade).
	pcMil.Military.OfficerGrade = 4
	var promotedO5 bool
	for tick := kernel.Tick(1); tick <= 80; tick++ {
		ws.Clock.Tick = tick
		pcMil.Military.BoardMonthsUntilReview = 1
		pcMil.Military.BoardNonSelections = 0
		sys.applyV2170MilitaryCareerTick(ctx, officer, officer.ID, &pcMil, &carMil, ccUS, true)
		if pcMil.Military.OfficerGrade == 5 && carMil.CareerDefID == "senior_command_officer" {
			promotedO5 = true
			break
		}
	}
	if !promotedO5 {
		t.Fatalf("expected officer board promotion to O-5 senior_command_officer")
	}
	// Top O-6 flag/general grade resets window cleanly without discharge.
	pcMil.Military.OfficerGrade = modern.MilitaryMaxOfficerGrade
	pcMil.Military.BoardMonthsUntilReview = 1
	if discharged := sys.applyV2170MilitaryCareerTick(ctx, officer, officer.ID, &pcMil, &carMil, ccUS, true); discharged || pcMil.Military.BoardMonthsUntilReview <= 0 {
		t.Fatalf("expected O-6 review window reset without discharge")
	}
	// Force 2-strike Up-or-Out discharge (low stats/perf -> fails board twice).
	officer.BaseStats[statEducation] = 5
	officer.BaseStats["core:stat:reputation"] = 0
	carMil.Performance = 10
	pcMil.Innate = modern.InnateAttributes{Intellect: 4, Charisma: 4, Willpower: 4}
	pcMil.Military.OfficerGrade = 3
	pcMil.Military.BoardNonSelections = 0
	var upOrOut bool
	for tick := kernel.Tick(100); tick <= 260; tick++ {
		ws.Clock.Tick = tick
		pcMil.Military.BoardMonthsUntilReview = 1
		if sys.applyV2170MilitaryCareerTick(ctx, officer, officer.ID, &pcMil, &carMil, ccUS, true) {
			upOrOut = true
			break
		}
	}
	if !upOrOut || pcMil.SeveranceMonthsLeft != 6 || carMil.EmployerID != 0 {
		t.Fatalf("expected Up-or-Out discharge with 6m severance and cleared career: upOrOut=%v sev=%d emp=%d", upOrOut, pcMil.SeveranceMonthsLeft, carMil.EmployerID)
	}

	// 2. processRSUVesting: dead market, zero price, cross-currency FX withholding via pool fallback, existing qty RelOwns merge, cliff relief shock, employer mismatch deactivation!
	mktDead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: false})
	mktZero := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktZero, reg, modern.CompMarket, modern.MarketComponent{Currency: "eur", Price: 0})
	mktLive := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktLive, reg, modern.CompMarket, modern.MarketComponent{Currency: "eur", Price: 100_000})

	rsuActor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	// Pre-existing RelOwns with qty (no qty_millis) to test qty*1000 fallback!
	ws.Graph.Add(kernel.Relation{From: rsuActor.ID, To: mktLive.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 2}})
	grantor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true}) // 0 cash -> triggers household pool fallback

	ws.Clock.Tick = 24
	ws.Contracts.Vesting = []kernel.VestingSchedule{
		{ID: 1, Active: true, Recipient: rsuActor.ID, Grantor: 99999, TargetEntityID: mktLive.ID, TotalUnits: 10_000, CliffTick: 12, EndTick: 24},
		{ID: 2, Active: true, Recipient: rsuActor.ID, Grantor: grantor.ID, TargetEntityID: mktDead.ID, TotalUnits: 10_000, CliffTick: 12, EndTick: 24},
		{ID: 3, Active: true, Recipient: rsuActor.ID, Grantor: grantor.ID, TargetEntityID: mktZero.ID, TotalUnits: 10_000, CliffTick: 12, EndTick: 24},
		{ID: 4, Active: true, Recipient: rsuActor.ID, Grantor: grantor.ID, TargetEntityID: mktLive.ID, TotalUnits: 20_000, CliffTick: 12, EndTick: 24},
	}
	treasBefore := ws.Ledger.Balance(treasUS, "usd")
	sys.processRSUVesting(ctx, rsuActor.ID, modern.PersonComponent{ResidenceCountryID: cUS}, modern.CareerComponent{
		EmployerID: grantor.ID, EmployerCountryID: cUS, MonthlySalary: 200_000,
	}, true)
	if ws.Contracts.Vesting[0].Active {
		t.Fatalf("expected mismatched grantor vesting schedule deactivated")
	}
	if ws.Contracts.Vesting[3].Active {
		t.Fatalf("expected fully vested schedule deactivated at EndTick")
	}
	if ws.Ledger.Balance(treasUS, "usd") <= treasBefore {
		t.Fatalf("expected cross-currency RSU tax withheld to US treasury via pool fallback")
	}

	// 3. processSideHustle: STEM tutoring, skilled handyman (trade degree + health>=70), rideshare (EV+status), gig delivery (active commute + EU deactivation).
	hActor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statEducation: 75, statHealth: 85, statStress: 85},
	})
	ws.ActiveActorID = hActor.ID
	pcH := modern.PersonComponent{
		AgeYears:           26,
		ResidenceCountryID: cEU,
		ResidenceCityID:    cityEU,
		ChronicBurnout:     true,
		EarnedDegrees: []modern.EarnedDegree{
			{Tier: modern.DegreeBachelors, MajorID: "cs_ict"},
			{Tier: modern.DegreeBachelors, MajorID: "elec_energy_eng"},
		},
		ActiveSideHustles: []modern.ActiveSideHustleRecord{
			{HustleID: modern.SideHustleTeenPartTime, MonthsActive: 2}, // pruned because age >= 18
			{HustleID: "nonexistent_hustle", MonthsActive: 1},          // pruned because unknown
			{HustleID: modern.SideHustleAcademicTutoring, MonthsActive: 2},
			{HustleID: modern.SideHustleSkilledHandyman, MonthsActive: 2},
			{HustleID: modern.SideHustleRideshareDriver, MonthsActive: 4},
			{HustleID: modern.SideHustleGigDelivery, MonthsActive: 4},
		},
	}
	aggFull := modern.ItemAggregateEffects{HasVehicle: true, HasEVDrivetrain: true, HasStatus: true, FreelanceYieldBonus: 0.25}
	sys.processSideHustle(ctx, hActor, &pcH, aggFull)
	// Also test GigDelivery with HasActiveCommute (no vehicle) and sweep for EU gig deactivation.
	var gigDeactivated bool
	for tick := kernel.Tick(1); tick <= 400; tick++ {
		ws.Clock.Tick = tick
		pcH.ActiveSideHustles = []modern.ActiveSideHustleRecord{{HustleID: modern.SideHustleGigDelivery, MonthsActive: 6}}
		beforeChron := len(ctx.NewChronicle)
		sys.processSideHustle(ctx, hActor, &pcH, modern.ItemAggregateEffects{HasActiveCommute: true})
		for _, ch := range ctx.NewChronicle[beforeChron:] {
			if ch.Text.Key == "modern.chron.v400_gig_deactivated" {
				gigDeactivated = true
			}
		}
		if gigDeactivated {
			break
		}
	}
	if !gigDeactivated {
		t.Fatalf("expected EU gig delivery deactivation within 400 ticks")
	}
}

func TestV450CareerCatalogPromotionsAndJobSearchSelection(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, _, cUS, cityUS, _, _ := setupV450CareerWorld(4552)
	defs := []modern.CareerDef{
		{ID: "pro_athlete_starter", SectorID: "sports", TrackID: "sports", Rung: 1, NextCareerID: "pro_athlete_allstar", WageMult: 1.5},
		{ID: "pro_athlete_allstar", SectorID: "sports", TrackID: "sports", Rung: 2, NextCareerID: "pro_athlete_legend", WageMult: 3.0},
		{ID: "pro_athlete_legend", SectorID: "sports", TrackID: "sports", Rung: 3, WageMult: 5.0},
		{ID: "esports_starter", SectorID: "tech", TrackID: "esports", Rung: 1, NextCareerID: "esports_world_finalist", WageMult: 1.2},
		{ID: "esports_world_finalist", SectorID: "tech", TrackID: "esports", Rung: 2, NextCareerID: "esports_hall_of_famer", WageMult: 2.5},
		{ID: "esports_hall_of_famer", SectorID: "tech", TrackID: "esports", Rung: 3, WageMult: 4.0},
		{ID: "artist_mid", SectorID: "arts", TrackID: "arts", Rung: 2, NextCareerID: "cultural_icon", WageMult: 2.0},
		{ID: "cultural_icon", SectorID: "arts", TrackID: "arts", Rung: 3, WageMult: 4.0},
		{ID: "field_technician", SectorID: "energy", TrackID: "trades", Rung: 1, RemoteTier: modern.RemoteOnsite, WageMult: 1.0},
		{ID: "eng_ic", SectorID: "tech", TrackID: "engineering", Branch: modern.BranchIC, Rung: 1, RemoteTier: modern.RemoteGlobal, WageMult: 1.4, NextICCareerID: "eng_ic_2"},
		{ID: "eng_ic_2", SectorID: "tech", TrackID: "engineering", Branch: modern.BranchIC, Rung: 2, RemoteTier: modern.RemoteGlobal, WageMult: 2.0, RequiredCredTag: "pe_license", MajorGateMode: modern.MajorGateHard},
		{ID: "eng_mgr", SectorID: "tech", TrackID: "engineering", Branch: modern.BranchManagement, Rung: 1, RemoteTier: modern.RemoteRegional, WageMult: 1.5, NextMgmtCareerID: "eng_mgr_2"},
		{ID: "eng_mgr_2", SectorID: "tech", TrackID: "engineering", Branch: modern.BranchManagement, Rung: 2, RemoteTier: modern.RemoteRegional, WageMult: 2.1, MinEducation: 90},
	}
	sys := New().WithCatalog(defs, nil)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Add hiring firms in cityUS (one distressed, one healthy) + a dead firm.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: false})
	fDist := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(fDist, reg, modern.CompFirm, modern.FirmComponent{CityID: cityUS, SectorID: "tech", DistressStreak: 3})
	fGood := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(fGood, reg, modern.CompFirm, modern.FirmComponent{CityID: cityUS, SectorID: "tech", DistressStreak: 0})

	// Test findHiringFirmForRole across all RemotePref values + missing sector returning ok=false.
	for _, pref := range []string{modern.RemoteOnsite, modern.RemoteDomestic, modern.RemoteRegional, modern.RemoteGlobal} {
		pcPref := modern.PersonComponent{ResidenceCityID: cityUS, ResidenceCountryID: cUS, JobSearchRemotePref: pref}
		_, _, fid, rem, _, _, ok := sys.findHiringFirmForRole(ctx, pcPref, defs[9])
		if !ok || fid != fGood.ID || rem != pref {
			t.Fatalf("pref %s: expected healthy firm %d rem=%s, got fid=%d rem=%s ok=%v", pref, fGood.ID, pref, fid, rem, ok)
		}
	}
	if _, _, _, _, _, _, ok := sys.findHiringFirmForRole(ctx, modern.PersonComponent{ResidenceCityID: cityUS}, modern.CareerDef{SectorID: "nonexistent"}); ok {
		t.Fatalf("expected ok=false for nonexistent sector")
	}

	// Test pickInterviewCandidate: target track miss -> false; multi-candidate weighted pick with mobImpaired skipping field_technician!
	if _, ok := sys.pickInterviewCandidate(ws, 1, modern.PersonComponent{JobSearchTargetTrack: "missing_track"}, modern.CareerComponent{}, false, 0, 50, 20, "USA", nil, false, nil, false, false); ok {
		t.Fatalf("expected false when target track has zero candidates")
	}
	cand, ok := sys.pickInterviewCandidate(ws, 1, modern.PersonComponent{AgeYears: 25, Innate: modern.DefaultInnateAttributes()}, modern.CareerComponent{}, false, 0, 60, 20, "USA", nil, false, nil, true, false)
	if !ok || cand.ID == "field_technician" {
		t.Fatalf("expected valid candidate skipping field_technician for mobility-impaired actor, got %+v ok=%v", cand, ok)
	}

	// Test tryAnnualPromotion special hobby gates (allstar, legend, cultural_icon, esports_world_finalist, esports_hall_of_famer) + cred/edu gates!
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statEducation: 60, statReputation: 20},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Skill: 50, Active: true},
			{Discipline: modern.HobbyEsports, Domain: modern.HobbyDomainTech, Skill: 50, Active: true},
		},
	})
	for _, curID := range []string{"pro_athlete_starter", "pro_athlete_allstar", "artist_mid", "esports_starter", "esports_world_finalist", "eng_ic", "eng_mgr"} {
		pcP := modern.PersonComponent{AgeYears: 31, ResidenceCountryID: cUS, ResidenceCityID: cityUS, Innate: modern.DefaultInnateAttributes()}
		carP := modern.CareerComponent{CareerDefID: curID, Rung: 1, Performance: 95, TenureMonths: 36, EmployerCountryID: cUS, EmployerCityID: cityUS}
		if sys.tryAnnualPromotion(ctx, actor, actor.ID, &pcP, &carP, 0) {
			t.Fatalf("expected unmet gate to block promotion from %s", curID)
		}
	}

	// Test WithCatalog with faculties + empty ID skip, dual-track IC/Mgmt promotion choosing Mgmt when Charisma > Intellect,
	// and PublicationsCount science promo boost!
	facDefs := []modern.CareerDef{
		{ID: "", SectorID: "tech"}, // skipped
		{ID: "sci_1", SectorID: "tech", TrackID: "science", Rung: 1, WageMult: 1.2, NextICCareerID: "sci_ic", NextMgmtCareerID: "sci_mgmt"},
		{ID: "sci_ic", SectorID: "tech", TrackID: "science", Branch: modern.BranchIC, Rung: 2, WageMult: 1.8},
		{ID: "sci_mgmt", SectorID: "tech", TrackID: "science", Branch: modern.BranchManagement, Rung: 2, WageMult: 1.9},
	}
	sysDual := New().WithCatalog(facDefs, []modern.FacultyDef{{ID: "cs_ict", NameKey: "cs"}})
	// Non-active actor with Charisma > Intellect triggers dual-track auto-selection of Mgmt!
	dualActor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statEducation: 85, statReputation: 50},
	})
	pcDual := modern.PersonComponent{
		AgeYears:           30,
		ResidenceCountryID: cUS,
		ResidenceCityID:    cityUS,
		PublicationsCount:  5,
		Innate:             modern.InnateAttributes{Intellect: 10, Charisma: 18, Willpower: 14},
	}
	carDual := modern.CareerComponent{
		EmployerID: fGood.ID, CareerDefID: "sci_1", TrackID: "science", SectorID: "tech",
		Rung: 1, Performance: 98, TenureMonths: 36, MonthlySalary: 400_000, EmployerCountryID: cUS, EmployerCityID: cityUS,
	}
	var promotedMgmt bool
	for tick := kernel.Tick(1); tick <= 60; tick++ {
		ws.Clock.Tick = tick
		carDual.CareerDefID = "sci_1"
		carDual.Rung = 1
		carDual.TenureMonths = 36
		carDual.Performance = 98
		if sysDual.tryAnnualPromotion(ctx, dualActor, dualActor.ID, &pcDual, &carDual, 0) && carDual.CareerDefID == "sci_mgmt" {
			promotedMgmt = true
			break
		}
	}
	if !promotedMgmt {
		t.Fatalf("expected dual-track promotion to choose sci_mgmt when Charisma > Intellect")
	}

	// Test onRedenominate rescaling PendingLayoff, ActiveInterview, LastLayoffSalaryLocal, and SeveranceMonthlyAmt!
	rActor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(rActor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:              32,
		ResidenceCountryID:    cUS,
		LastLayoffSalaryLocal: 500_000,
		SeveranceCurrency:     "usd",
		SeveranceMonthlyAmt:   400_000,
		PendingLayoff:         &modern.LayoffContext{Currency: "usd", MonthlySalary: 300_000, SeveranceMonthly: 200_000},
		ActiveInterview:       &modern.InterviewState{Currency: "usd", EstSalary: 450_000},
		PendingPromotionFork:  &modern.PromotionForkContext{Currency: "usd", ICSalary: 600_000, MgmtSalary: 700_000},
	})
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}}); err != nil {
		t.Fatalf("onRedenominate failed: %v", err)
	}
	pcR, _, _ := kernel.GetComponent[modern.PersonComponent](rActor, reg, modern.CompPerson)
	if pcR.ActiveInterview.EstSalary != 45_000 || pcR.SeveranceMonthlyAmt != 40_000 || pcR.PendingLayoff.MonthlySalary != 30_000 {
		t.Fatalf("expected 10x redenom on interview/severance/layoff, got iv=%d sev=%d lay=%d", pcR.ActiveInterview.EstSalary, pcR.SeveranceMonthlyAmt, pcR.PendingLayoff.MonthlySalary)
	}
}

func TestV450CareerTickLeaveStabilityCommodityHabitsShocksAndProCuts(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, _, cUS, cityUS, cEU, cityEU := setupV450CareerWorld(4553)
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Set low country stability (<62) & active CreditCrisis + Energy shocks on cUS.
	cUSEnt := ws.Entities.Get(cUS)
	cUSEnt.BaseStats["modern:stat:stability"] = 45.0
	cUSEnt.BaseStats["modern:stat:unemployment"] = 0.16
	mrEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:macro_regime", Alive: true})
	_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, modern.MacroRegimeComponent{
		ActiveShocks: []modern.ActiveMacroShock{
			{Kind: modern.ShockCreditCrisis, AffectedCountries: []kernel.EntityID{cUS}, EndTick: 500},
			{Kind: modern.ShockEnergy, AffectedCountries: []kernel.EntityID{cUS}, EndTick: 500},
		},
	})

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 50_000_000, "payroll")
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: cityUS, SectorID: "mining", Currency: "usd", Headcount: 20, DistressStreak: 3,
	})

	// 1. Actor with UnionActive (missing ResidenceCountryID -> falls back to EmployerCountryID), ActiveSideHustle over bandwidth,
	// T3 pregnancy onsite (-5% eff), commodity-indexed track ("mining"), low stability, dependent Alcohol+Substance,
	// remote TZ desync, low performance -> tests all performance/eff/layoff modifiers in Tick!
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statEducation: 60, statHealth: 80, statStress: 30},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 1_000_000, "dues")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:            32,
		ResidenceCountryID:  0, // forces union fallback to EmployerCountryID
		ResidenceCityID:     cityEU,
		UnionActive:         true,
		UnionSectorID:       "mining",
		ActiveSideHustle:    modern.SideHustleGigDelivery,
		BandwidthCap:        100,
		BandwidthUsed:       120,
		PregnancyMonthsLeft: 2,
		Innate:              modern.DefaultInnateAttributes(),
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent},
			{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent},
		},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID:        firm.ID,
		EmployerCountryID: cUS,
		EmployerCityID:    cityUS,
		CareerDefID:       "mining_engineer",
		SectorID:          "mining",
		TrackID:           "mining",
		RemoteTier:        modern.RemoteOnsite,
		Currency:          "usd",
		MonthlySalary:     400_000,
		BaseMonthlySalary: 400_000,
		Performance:       35,
		TenureMonths:      24,
	})

	// 2. MedicalLeave (payRatio=0) and ParentalLeave (payRatio=0 and >0) + Dancer drag + ProAthlete & Esports cuts!
	medLeave := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 50, statHealth: 70}})
	_ = kernel.SetComponent(medLeave, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: cUS, ResidenceCityID: cityUS})
	_ = kernel.SetComponent(medLeave, reg, modern.CompHealth, modern.HealthComponent{MedicalLeaveUntilTick: 50, MedicalLeavePayRatio: 0})
	_ = kernel.SetComponent(medLeave, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID, EmployerCountryID: cUS, Currency: "usd", MonthlySalary: 300_000})

	parLeave := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 50, statHealth: 70}})
	_ = kernel.SetComponent(parLeave, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: cUS, ResidenceCityID: cityUS, ParentalLeaveUntilTick: 50, ParentalLeavePayRatio: 0.5})
	_ = kernel.SetComponent(parLeave, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID, EmployerCountryID: cUS, Currency: "usd", MonthlySalary: 300_000})

	dancer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 50, statHealth: 70}})
	_ = kernel.SetComponent(dancer, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: cUS, ResidenceCityID: cityUS})
	_ = kernel.SetComponent(dancer, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID, EmployerCountryID: cUS, CareerDefID: "dancer_principal", SectorID: "tech", Currency: "usd", MonthlySalary: 300_000, Performance: 60})

	proAth := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 50, statHealth: 70}})
	_ = kernel.SetComponent(proAth, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: cUS, ResidenceCityID: cityUS})
	_ = kernel.SetComponent(proAth, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID, EmployerCountryID: cUS, CareerDefID: "pro_athlete_football", Rung: 3, Currency: "usd", MonthlySalary: 500_000, Performance: 15})

	esp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 50, statHealth: 70}})
	_ = kernel.SetComponent(esp, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: cUS, ResidenceCityID: cityUS})
	_ = kernel.SetComponent(esp, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID, EmployerCountryID: cUS, CareerDefID: "esports_pro", Rung: 3, Currency: "usd", MonthlySalary: 300_000, Performance: 15})

	for tick := kernel.Tick(1); tick <= 36; tick++ {
		ws.Clock.Tick = tick
		// Switch actor to ResidenceCountryID=cEU on tick 2 to also exercise tzLayoffFriction + low stability!
		if tick == 2 {
			pcA, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
			pcA.ResidenceCountryID = cEU
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcA)
			carA, _, _ := kernel.GetComponent[modern.CareerComponent](actor, reg, modern.CompCareer)
			carA.RemoteTier = modern.RemoteGlobal
			_ = kernel.SetComponent(actor, reg, modern.CompCareer, carA)
			// Also flip ParentalLeavePayRatio to 0 on tick 2 to cover zero-pay parental leave branch.
			pcPL, _, _ := kernel.GetComponent[modern.PersonComponent](parLeave, reg, modern.CompPerson)
			pcPL.ParentalLeavePayRatio = 0
			_ = kernel.SetComponent(parLeave, reg, modern.CompPerson, pcPL)
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d failed: %v", tick, err)
		}
	}
	// Verify medical leave (0% pay) paid 0 salary while parental leave (50% pay on tick 1) paid positive salary.
	if ws.Ledger.Balance(medLeave.ID, "usd") != 0 {
		t.Fatalf("expected 0 salary on 0%% medical leave, got %d", ws.Ledger.Balance(medLeave.ID, "usd"))
	}
	if ws.Ledger.Balance(parLeave.ID, "usd") <= 0 {
		t.Fatalf("expected positive salary from 50%% parental leave tick 1")
	}
}

func TestV450CareerPensionProvidentSpecialPromotionsAndVerticalGuards(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, _, cUS, cityUS, _, _ := setupV450CareerWorld(4554)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. applyPayrollPensionContribution guards + Mandatory Provident (SGP CPF) with wage cap, netSalary cap, & existing account credit.
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	sgpTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	sgpCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(sgpCty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:           "SGP",
		Currency:       "usd",
		CPIIndex:       1.0,
		TreasuryID:     sgpTreas.ID,
		PensionEmpRate: 0.20,
		PensionErRate:  0.17,
		StatRetireAge:  65,
		WrapperArch:    modern.WrapperMandatoryProvident,
	})
	sgpCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(sgpCity, reg, modern.CompCity, modern.CityComponent{CountryID: sgpCty.ID, MedianFormalWage: 500_000})

	sys := New()
	pPen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(0, pPen.ID, "usd", 10_000_000, "sal")
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 10_000_000, "er")

	// Guards: gross<=0, taxCountryID==0, missing entity.
	pcZero := modern.PersonComponent{}
	if got := sys.applyPayrollPensionContribution(ctx, pPen.ID, &pcZero, "usd", firm.ID, sgpCty.ID, 0, 100); got != 100 {
		t.Fatalf("expected unchanged netSalary for gross<=0, got %d", got)
	}
	if got := sys.applyPayrollPensionContribution(ctx, pPen.ID, &pcZero, "usd", firm.ID, sgpCty.ID, 100_000, 80_000); got != 80_000 {
		t.Fatalf("expected unchanged netSalary for taxCountryID==0, got %d", got)
	}
	pcMissing := modern.PersonComponent{ResidenceCountryID: 99999}
	if got := sys.applyPayrollPensionContribution(ctx, pPen.ID, &pcMissing, "usd", firm.ID, sgpCty.ID, 100_000, 80_000); got != 80_000 {
		t.Fatalf("expected unchanged netSalary for missing country, got %d", got)
	}

	// Huge gross (> 3x median cap) + small netSalary (< empAmt cap) + existing SGP retirement account!
	pcSGP := modern.PersonComponent{
		ResidenceCountryID: sgpCty.ID,
		RetirementAccounts: []modern.RetirementAccount{{CountryISO3: "SGP", Currency: "usd", Balance: 50_000}},
	}
	netAfter := sys.applyPayrollPensionContribution(ctx, pPen.ID, &pcSGP, "usd", firm.ID, sgpCty.ID, 5_000_000, 10_000)
	if netAfter != 0 || ws.Ledger.Balance(capPool.ID, "usd") <= 0 || pcSGP.RetirementAccounts[0].Balance <= 50_000 {
		t.Fatalf("expected provident pension capped to netSalary=10k and credited to capPool/account: net=%d bal=%d", netAfter, pcSGP.RetirementAccounts[0].Balance)
	}

	// 2. onRedenominate ExpatStipendMonthly + clearCareerFields(nil) + v2120/v2210 nil/dead guards!
	clearCareerFields(nil)
	carExp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(carExp, reg, modern.CompCareer, modern.CareerComponent{
		Currency: "usd", MonthlySalary: 500_000, BaseMonthlySalary: 500_000, ExpatStipendMonthly: 100_000,
	})
	_ = sys.onRedenominate(ctx, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}})
	ccExpAfter, _, _ := kernel.GetComponent[modern.CareerComponent](carExp, reg, modern.CompCareer)
	if ccExpAfter.ExpatStipendMonthly != 10_000 {
		t.Fatalf("expected ExpatStipendMonthly scaled 100k->10k, got %d", ccExpAfter.ExpatStipendMonthly)
	}
	if err := sys.tickV2120OperationalVerticals(&kernel.TickContext{}); err != nil {
		t.Fatalf("nil state v2120 failed: %v", err)
	}
	if err := sys.tickV2210ArtsAndSports(&kernel.TickContext{}); err != nil {
		t.Fatalf("nil state v2210 failed: %v", err)
	}
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}) // no CompPerson
	_ = sys.tickV2120OperationalVerticals(ctx)
	_ = sys.tickV2210ArtsAndSports(ctx)

	// 3. Pass all 5 special hobby promotion gates (pro_athlete_allstar, pro_athlete_legend, cultural_icon, esports_world_finalist, esports_hall_of_famer)
	// plus pickInterviewCandidate branch/degree mismatch and empty broad pool!
	defs := []modern.CareerDef{
		{ID: "pro_athlete_starter", SectorID: "sports", TrackID: "sports", Rung: 1, NextCareerID: "pro_athlete_allstar", WageMult: 1.5},
		{ID: "pro_athlete_allstar", SectorID: "sports", TrackID: "sports", Rung: 2, NextCareerID: "pro_athlete_legend", WageMult: 3.0},
		{ID: "pro_athlete_legend", SectorID: "sports", TrackID: "sports", Rung: 3, WageMult: 5.0},
		{ID: "esports_starter", SectorID: "tech", TrackID: "esports", Rung: 1, NextCareerID: "esports_world_finalist", WageMult: 1.2},
		{ID: "esports_world_finalist", SectorID: "tech", TrackID: "esports", Rung: 2, NextCareerID: "esports_hall_of_famer", WageMult: 2.5},
		{ID: "esports_hall_of_famer", SectorID: "tech", TrackID: "esports", Rung: 3, WageMult: 4.0},
		{ID: "artist_mid", SectorID: "arts", TrackID: "arts", Rung: 2, NextCareerID: "cultural_icon", WageMult: 2.0},
		{ID: "cultural_icon", SectorID: "arts", TrackID: "arts", Rung: 3, WageMult: 4.0},
		{ID: "phd_only", SectorID: "science", TrackID: "science", Branch: modern.BranchIC, Rung: 1, RequiredDegree: modern.DegreePhD, WageMult: 2.0},
	}
	sysSp := New().WithCatalog(defs, nil)
	star := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statEducation: 85, statReputation: 85},
	})
	_ = kernel.SetComponent(star, reg, modern.CompHobbies, modern.HobbiesComponent{
		PublishedWorks:    6,
		CompetitionMedals: 4,
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Skill: 99, Active: true},
			{Discipline: modern.HobbyEsports, Domain: modern.HobbyDomainTech, Skill: 99, Active: true},
		},
	})
	mentor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: star.ID, To: mentor.ID, Kind: kernel.RelMentor, Strength: 90, Meta: map[string]float64{modern.MetaInfluence: 0.90}})
	for _, startRole := range []string{"pro_athlete_starter", "pro_athlete_allstar", "esports_starter", "esports_world_finalist", "artist_mid"} {
		pcS := modern.PersonComponent{
			AgeYears:           25,
			ResidenceCountryID: cUS,
			ResidenceCityID:    cityUS,
			Innate:             modern.InnateAttributes{Physique: 18, Intellect: 16, Charisma: 16, Willpower: 16},
			EarnedDegrees:      []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", InstitutionTier: modern.UniTier1GlobalElite}},
		}
		carS := modern.CareerComponent{CareerDefID: startRole, Rung: 1, Performance: 98, TenureMonths: 36, EmployerCountryID: cUS, EmployerCityID: cityUS, MonthlySalary: 500_000}
		ws.Clock.Tick = 36
		_ = sysSp.tryAnnualPromotion(ctx, star, star.ID, &pcS, &carS, 0)
	}
	// pickInterviewCandidate with RequiredDegree PhD unmet + JobSearchTargetBranch mismatch + empty pool!
	sysPhd := New().WithCatalog([]modern.CareerDef{defs[8]}, nil)
	if _, ok := sysPhd.pickInterviewCandidate(ws, star.ID, modern.PersonComponent{AgeYears: 25, JobSearchTargetBranch: modern.BranchManagement}, modern.CareerComponent{}, false, 0, 80, 20, "USA", nil, false, nil, false, false); ok {
		t.Fatalf("expected false when only PhD-gated role is unmet")
	}
	// Satisfy PhD but mismatch JobSearchTargetBranch -> falls back to broad pool!
	if cand, ok := sysPhd.pickInterviewCandidate(ws, star.ID, modern.PersonComponent{AgeYears: 28, Degrees: []string{modern.DegreePhD}, JobSearchTargetBranch: modern.BranchManagement}, modern.CareerComponent{}, false, 0, 80, 20, "USA", nil, false, nil, false, false); !ok || cand.ID != "phd_only" {
		t.Fatalf("expected fallback to broad pool phd_only, got %+v ok=%v", cand, ok)
	}

	// 4. tickJobSearchAndInterviews with CompHobbies, CompHealth, HousingEmergency, RemoteGlobal candidate -> covers lines 498-597!
	fSci := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(fSci, reg, modern.CompFirm, modern.FirmComponent{CityID: cityUS, SectorID: "science"})
	remDef := modern.CareerDef{ID: "rem_sci", SectorID: "science", TrackID: "science", Rung: 1, RemoteTier: modern.RemoteGlobal, WageMult: 1.5}
	sysRem := New().WithCatalog([]modern.CareerDef{remDef}, nil)
	ws.ActiveActorID = star.ID
	_ = kernel.SetComponent(star, reg, modern.CompHealth, modern.HealthComponent{})
	pcJS := modern.PersonComponent{
		AgeYears:           26,
		ResidenceCountryID: cUS,
		ResidenceCityID:    cityUS,
		JobSearchActive:    true,
		HousingMode:        modern.HousingEmergency,
		Innate:             modern.DefaultInnateAttributes(),
	}
	var gotInvite bool
	for tick := kernel.Tick(1); tick <= 30; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		pcJS.ActiveInterview = nil
		sysRem.tickJobSearchAndInterviews(ctx, star, &pcJS, modern.CareerComponent{}, false)
		if pcJS.ActiveInterview != nil {
			gotInvite = true
			break
		}
	}
	if !gotInvite {
		t.Fatalf("expected job search interview invite for remote science role")
	}
	// Also cover okFirm==false in tickJobSearchAndInterviews when no firm exists in that sector.
	sysNoFirm := New().WithCatalog([]modern.CareerDef{{ID: "no_firm_role", SectorID: "unheard_sector", TrackID: "x", Rung: 1}}, nil)
	pcJS.ActiveInterview = nil
	sysNoFirm.tickJobSearchAndInterviews(ctx, star, &pcJS, modern.CareerComponent{}, false)
	if pcJS.ActiveInterview != nil {
		t.Fatalf("expected no interview when no hiring firm exists")
	}
}
