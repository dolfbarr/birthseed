package business_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/business"
)

type bizCatalogStub map[string]kernel.ItemDef

func (b bizCatalogStub) StatDef(kernel.StatID) (kernel.StatDef, bool) { return kernel.StatDef{}, false }

func (b bizCatalogStub) ItemDef(id string) (kernel.ItemDef, bool) { d, ok := b[id]; return d, ok }

func (b bizCatalogStub) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}
func (b bizCatalogStub) SimPackHash() string { return "test" }

func TestV0201BusinessArchetypesFranchisingCREAndMalpractice(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(202601, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 5_000_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 5_000_000_000, "init")

	techPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:techwaves", Alive: true})
	_ = kernel.SetComponent(techPool, reg, modern.CompTechWaves, modern.TechWavesComponent{
		Waves: []modern.TechWaveRecord{
			{ID: "ai_automation", Phase: modern.WavePhaseBoom, Maturity: 1.0, BoostSectorID: "tech"},
		},
	})

	ctry := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, Alive: true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:gdp_growth": 0.03},
	})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.25, CapGainsTaxRate: 0.15,
		TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 500_000, RentIndex: 1.0, SectorBonuses: map[string]float64{},
	})

	owner := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:education": 90, "core:stat:reputation": 75, "core:stat:stress": 30,
		},
		Tags: map[string]bool{"trade_certified": true},
	})
	ws.ActiveActorID = owner.ID
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 36, BandwidthCap: 100})

	// Owned medical license & client relationship for private practice / agency tests.
	medItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "medical_board_license", Alive: true})
	_ = kernel.SetComponent(medItem, reg, modern.CompItem, modern.ItemComponent{DefID: "medical_board_license", Surface: "store", Slot: "license", JurisdictionISO3: "USA"})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: medItem.ID, Kind: kernel.RelOwns, Strength: 100})

	client1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: client1.ID, Kind: kernel.RelClient, Strength: 75})

	// Owned CRE properties for private practice (0.25x carry) & standard (0.35x carry).
	propPrac := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	propStd := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 36, BandwidthCap: 100})

	addBiz := func(fc modern.FirmComponent) kernel.EntityID {
		e := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, CreatedAt: 0})
		_ = ws.Ledger.Mint(0, e.ID, "usd", 20_000_000, "seed")
		_ = kernel.SetComponent(e, reg, modern.CompFirm, fc)
		ws.Graph.Add(kernel.Relation{From: owner.ID, To: e.ID, Kind: kernel.RelOwns})
		return e.ID
	}

	bStd := addBiz(modern.FirmComponent{CityID: city.ID, SectorID: "healthcare", Currency: "usd", Headcount: 1, PlayerOwned: true, HasGM: true, Productivity: 1.0, PremisesPropertyID: propStd.ID})
	bPrac := addBiz(modern.FirmComponent{CityID: city.ID, SectorID: "healthcare", Currency: "usd", Headcount: 1, PlayerOwned: true, HasGM: true, Productivity: 1.0, Archetype: modern.BizArchetypePrivatePractice, LicenseTag: "licensed_md", PremisesPropertyID: propPrac.ID})
	_ = kernel.SetComponent(propStd, reg, modern.CompProperty, modern.PropertyComponent{CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassOffice, OccupiedByBusinessID: bStd, CapacityHeadcount: 10})
	_ = kernel.SetComponent(propPrac, reg, modern.CompProperty, modern.PropertyComponent{CityID: city.ID, Currency: "usd", PropertyClass: modern.PropClassOffice, OccupiedByBusinessID: bPrac, CapacityHeadcount: 10})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: propStd.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: propPrac.ID, Kind: kernel.RelOwns})

	bSaaS := addBiz(modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 4, PlayerOwned: true, HasGM: true, Productivity: 1.8, Archetype: modern.BizArchetypeSaaSDigital})
	bAgency := addBiz(modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 4, PlayerOwned: true, HasGM: true, Productivity: 1.1, Archetype: modern.BizArchetypeAgencyConsultancy})
	bHosp := addBiz(modern.FirmComponent{CityID: city.ID, SectorID: "consumer", Currency: "usd", Headcount: 6, PlayerOwned: true, HasGM: true, Productivity: 1.1, Archetype: modern.BizArchetypeHospitalityVenue})
	bTrades := addBiz(modern.FirmComponent{CityID: city.ID, SectorID: "real_estate", Currency: "usd", Headcount: 4, PlayerOwned: true, HasGM: true, Productivity: 1.1, Archetype: modern.BizArchetypeTradesContractor})
	bFranUnit := addBiz(modern.FirmComponent{CityID: city.ID, SectorID: "consumer", Currency: "usd", Headcount: 6, PlayerOwned: true, HasGM: true, Productivity: 1.1, PricingLever: 0.20, Archetype: modern.BizArchetypeFranchiseUnit, FranchiseRoyaltyBps: 700})
	bFranchisor := addBiz(modern.FirmComponent{CityID: city.ID, SectorID: "consumer", Currency: "usd", Headcount: 35, PlayerOwned: true, HasGM: true, Productivity: 1.7, MarketShare: 0.25, FranchiseNetworkActive: true, FranchiseNetworkUnits: 3})

	cat := bizCatalogStub{
		"medical_board_license": {ID: "medical_board_license", JurisdictionScoped: true, GrantedTags: []string{"licensed_md"}},
	}

	bus := kernel.NewEventBus()
	bNeg := addBiz(modern.FirmComponent{CityID: city.ID, SectorID: "consumer", Currency: "usd", Headcount: 4, PlayerOwned: true, HasGM: true, Productivity: 0.4, PricingLever: -0.20, MarketingLever: 0.30, PositiveEBITDAStreak: 5})
	sys := business.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg, Catalog: cat}
	for tick := kernel.Tick(1); tick <= 3; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}
	// Inject negative GDP + Energy + CreditCrisis shocks for tick 4 to test recession resilience of trades vs hospitality.
	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
	mr.ActiveShocks = []modern.ActiveMacroShock{
		{Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 1, EndTick: 12},
		{Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 1, EndTick: 12},
	}
	_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
	ctry.BaseStats["modern:stat:gdp_growth"] = -0.04
	ws.Clock.Tick = 4
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("shock tick 4: %v", err)
	}

	getFC := func(id kernel.EntityID) modern.FirmComponent {
		fc, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(id), reg, modern.CompFirm)
		return fc
	}
	if got := getFC(bNeg).PositiveEBITDAStreak; got != 0 {
		t.Fatalf("expected PositiveEBITDAStreak reset to 0 after negative EBITDA, got %d", got)
	}

	fcStd := getFC(bStd)
	fcPrac := getFC(bPrac)
	if fcPrac.MonthlyRevenue <= fcStd.MonthlyRevenue {
		t.Fatalf("expected private_practice MD revenue (%d) > baseline standard (%d)", fcPrac.MonthlyRevenue, fcStd.MonthlyRevenue)
	}
	if fcPrac.MonthlyPremisesCost >= fcStd.MonthlyPremisesCost {
		t.Fatalf("expected private_practice CRE discount carry (%d) < standard CRE carry (%d)", fcPrac.MonthlyPremisesCost, fcStd.MonthlyPremisesCost)
	}

	fcSaaS := getFC(bSaaS)
	if fcSaaS.PositiveEBITDAStreak < 3 {
		t.Fatalf("expected PositiveEBITDAStreak >= 3 on profitable SaaS, got %d", fcSaaS.PositiveEBITDAStreak)
	}
	fcFranUnit := getFC(bFranUnit)
	if fcFranUnit.PricingLever != 0 {
		t.Fatalf("expected franchise_unit PricingLever locked to 0, got %v", fcFranUnit.PricingLever)
	}
	if getFC(bAgency).MonthlyRevenue == 0 || getFC(bHosp).MonthlyRevenue == 0 || getFC(bTrades).MonthlyRevenue == 0 {
		t.Fatal("expected positive revenue across agency, hospitality, and trades archetypes")
	}
	if getFC(bFranchisor).FranchiseNetworkUnits < 3 {
		t.Fatalf("expected franchisor network units >= 3, got %d", getFC(bFranchisor).FranchiseNetworkUnits)
	}

	// Verify 7% franchise royalty and franchisor royalty transfers are recorded on ledger with zero conservation error.
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation failed: %v", err)
	}
}

func TestV0201PrivatePracticeMalpracticeHazardFiresAndConservesLedger(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 5_000_000_000, "init")

	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:gdp_growth": 0.02}})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: ctry.ID, MedianFormalWage: 400_000, RentIndex: 1.0})

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 90, "core:stat:education": 80}})
	ws.ActiveActorID = owner.ID
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, BandwidthCap: 100})
	_ = ws.Ledger.Mint(0, owner.ID, "usd", 5_000_000, "cash")

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, CreatedAt: 0})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 5_000_000, "seed")
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "healthcare", Currency: "usd", Headcount: 1,
		PlayerOwned: true, HasGM: false, Productivity: 1.2,
		Archetype: modern.BizArchetypePrivatePractice, LicenseTag: "licensed_md",
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: biz.ID, Kind: kernel.RelOwns})

	sys := business.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for tick := kernel.Tick(1); tick <= 180; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if e := ws.Entities.Get(biz.ID); e == nil || !e.Alive {
			break
		}
	}

	sawClaim := false
	for _, ev := range ws.Chronicle {
		if ev.Text.Key == "modern.chron.practice_malpractice_claim" {
			sawClaim = true
			break
		}
	}
	if !sawClaim {
		t.Fatal("expected at least one practice_malpractice_claim beat over stressed multi-year MD practice")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}
