package macro_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/macro"
)

func v450MacroWorld(t *testing.T, seed uint64, startYear int) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	cal := kernel.CalendarDef{StartYear: startYear, TicksPerYear: 12}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "E", Kind: "currency", BaseFX: 0.9},
		{ID: "try", Name: "TRY", Symbol: "T", Kind: "currency", BaseFX: 30.0},
		{ID: "uah", Name: "UAH", Symbol: "U", Kind: "currency", BaseFX: 38.0},
	}
	ws := kernel.NewWorldState(seed, cal, res, 1, 2, 3)
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	return ws, reg, capPool.ID
}

func TestV450MacroSystemBudgetsFXInstitutionsAndFilters(t *testing.T) {
	t.Parallel()

	var nilSys *macro.System
	nilSys.SetContentFilter("classroom")
	nilSys.SetLeaveOutFrightening(true)

	sys := macro.New()
	sys.SetContentFilter("classroom")
	sys.SetContentFilter("standard")
	sys.SetLeaveOutFrightening(false)

	ws, reg, _ := v450MacroWorld(t, 42, 2026)
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Guard entities: dead country, bare country, dead city, bare city, orphan city, bare-country city.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: false})
	bareCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	orphanCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(orphanCity, reg, modern.CompCity, modern.CityComponent{CountryID: 999999})
	bareCtryCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(bareCtryCity, reg, modern.CompCity, modern.CityComponent{CountryID: bareCtry.ID})

	// Reserve anchor USA + EUR country (NationalBudget + ProMarket + trade pact cap) + TRY country (huge CPI/Redenom normalization + FXFlows + zero FX fallback).
	usa := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth:    0.025,
			macro.StatInflation:    0.025,
			macro.StatPolicyRate:   0.04,
			macro.StatUnemployment: 0.045,
			macro.StatStability:    75,
		},
	})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", PotentialGDP: 0.02, TargetInflation: 0.02, NaturalUnemp: 0.045, NeutralRate: 0.03,
		CPIIndex: 1.0, GDPPerCapitaUSD: 80_000, AnnualBirths: 3_600_000,
	})

	deu := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth:    0.01,
			macro.StatInflation:    0.02,
			macro.StatPolicyRate:   0.03,
			macro.StatUnemployment: 0.07,
			macro.StatStability:    80,
		},
	})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", PotentialGDP: 0.015, TargetInflation: 0.02, NaturalUnemp: 0.05, NeutralRate: 0.025,
		RulingCoalition: modern.CoalitionProMarket, CPIIndex: 0.30, // tests < 0.50 clamp
		GDPPerCapitaUSD: 55_000, AnnualBirths: 700_000,
		NationalBudget: &modern.NationalBudgetState{FiscalBalancePct: -0.02, LastEnactedTick: 1},
	})
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:berlin", Alive: true})
	_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{CountryID: deu.ID})

	tur := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth:    0.03,
			macro.StatInflation:    0.25,
			macro.StatPolicyRate:   0.30,
			macro.StatUnemployment: 0.09,
			macro.StatStability:    48,
		},
	})
	_ = kernel.SetComponent(tur, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "TUR", Currency: "try", PotentialGDP: 0.03, TargetInflation: 0.05, NaturalUnemp: 0.08, NeutralRate: 0.08,
		RulingCoalition: modern.CoalitionPopulist, CPIIndex: 2e9, // tests > 1e9 normalization with RedenomFactor > 1e9
		GDPPerCapitaUSD: 0, AnnualBirths: 0, // tests w <= 0 -> 1.0
	})
	ws.RedenomFactor["try"] = 2e9
	ws.Ledger.FXRates["try"] = 0     // tests fx <= 0 -> 1.0 fallback
	ws.Ledger.FXRates["eur"] = 0.005 // tests nextFX < 0.01 floor clamp
	ws.Ledger.FXFlows["eur"] = &kernel.FXFlowState{DecayedNetFlowUSD: -5e11}

	// Non-symmetric outgoing RelTradePact edges with large strength to hit !edge.Symmetric and tradeBoost > 0.012 clamp.
	ws.Graph.Add(kernel.Relation{From: deu.ID, To: usa.ID, Kind: kernel.RelTradePact, Strength: 5.0, Symmetric: false})

	// Run 2 ticks so Berlin institutions are seeded on tick 1 and drifted via TickCityInstitutions on tick 2.
	for tick := kernel.Tick(1); tick <= 2; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
	}

	ccDeu, _, _ := kernel.GetComponent[modern.CountryComponent](deu, reg, modern.CompCountry)
	if ccDeu.CPIIndex < 0.50 {
		t.Fatalf("expected DEU CPIIndex clamped >= 0.50, got %f", ccDeu.CPIIndex)
	}
	ccTur, _, _ := kernel.GetComponent[modern.CountryComponent](tur, reg, modern.CompCountry)
	if ccTur.CPIIndex > 1e6 || ws.RedenomFactor["try"] > 1e6 {
		t.Fatalf("expected TUR CPI & RedenomFactor normalized by /1e6, got cpi=%e redenom=%e", ccTur.CPIIndex, ws.RedenomFactor["try"])
	}
	if ws.Ledger.FXRates["eur"] < 0.01 {
		t.Fatalf("expected EUR FX floor >= 0.01, got %f", ws.Ledger.FXRates["eur"])
	}
	ciBerlin, _, _ := kernel.GetComponent[modern.CityComponent](berlin, reg, modern.CompCity)
	if len(ciBerlin.Institutions) == 0 {
		t.Fatal("expected Berlin local city institutions seeded and ticked")
	}
}

func TestV450MacroShocksHaircutsAndGeopoliticsWarsAndFreezes(t *testing.T) {
	t.Parallel()

	ws, reg, capPoolID := v450MacroWorld(t, 88, 2022)
	sys := macro.New()
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Nil-safe ApplySovereignHaircut guard.
	if err := macro.ApplySovereignHaircut(nil, nil, nil, 0.30, 0); err != nil {
		t.Fatalf("ApplySovereignHaircut nil: %v", err)
	}

	usa := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth:    0.03,
			macro.StatInflation:    0.02,
			macro.StatPolicyRate:   0.06,
			macro.StatUnemployment: 0.04,
			macro.StatStability:    82,
		},
	})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", PotentialGDP: 0.02, TargetInflation: 0.02, NaturalUnemp: 0.045, NeutralRate: 0.03,
		RulingCoalition: modern.CoalitionCentrist, CPIIndex: 1.0,
	})
	usCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(usCity, reg, modern.CompCity, modern.CityComponent{CountryID: usa.ID})

	deu := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth:    0.02,
			macro.StatInflation:    0.02,
			macro.StatPolicyRate:   0.04,
			macro.StatUnemployment: 0.05,
			macro.StatStability:    80,
		},
	})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", PotentialGDP: 0.015, TargetInflation: 0.02, NaturalUnemp: 0.05, NeutralRate: 0.025,
		RulingCoalition: modern.CoalitionProMarket, CPIIndex: 1.0,
	})

	// High-stress non-reserve country (TUR) for fiscal-stress haircut + currency crisis + sanctions de-escalation/escalation.
	tur := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth:    0.01,
			macro.StatInflation:    0.26,
			macro.StatPolicyRate:   0.20,
			macro.StatUnemployment: 0.12,
			macro.StatStability:    50, // >= 45 so hits fiscalStress branch instead of twin-crisis branch
		},
	})
	_ = kernel.SetComponent(tur, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "TUR", Currency: "try", PotentialGDP: 0.03, TargetInflation: 0.05, NaturalUnemp: 0.08, NeutralRate: 0.08,
		RulingCoalition: modern.CoalitionStateCap, DebtToGDP: 2.2, ForeignDebtShare: 0.65,
		SanctionRisk: 0.80, CPIIndex: 1.0,
	})
	turCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(turCity, reg, modern.CompCity, modern.CityComponent{CountryID: tur.ID})

	// Active historical war country (UKR in 2022) with active resident actor for ClimateTPS + regional_war_shock.
	ukr := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth:    -0.02,
			macro.StatInflation:    0.10,
			macro.StatPolicyRate:   0.15,
			macro.StatUnemployment: 0.10,
			macro.StatStability:    40,
		},
	})
	_ = kernel.SetComponent(ukr, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "UKR", Currency: "uah", PotentialGDP: 0.02, TargetInflation: 0.05, NaturalUnemp: 0.08, NeutralRate: 0.08,
		CPIIndex: 1.0,
	})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: ukr.ID, CitizenshipCountryID: ukr.ID,
	})
	ws.ActiveActorID = actor.ID

	// Historical scars: positive (skipped), peace+trade healing, and sanctions worsening.
	ws.Graph.Add(kernel.Relation{From: usa.ID, To: deu.ID, Kind: kernel.RelHistoricalScar, Strength: -0.20, Symmetric: true})
	ws.Graph.Add(kernel.Relation{From: usa.ID, To: deu.ID, Kind: kernel.RelTradePact, Strength: 0.50, Symmetric: true})
	ws.Graph.Add(kernel.Relation{From: usa.ID, To: ukr.ID, Kind: kernel.RelHistoricalScar, Strength: 0.20, Symmetric: true})
	ws.Graph.Add(kernel.Relation{From: deu.ID, To: tur.ID, Kind: kernel.RelTradePact, Strength: 0.20, Symmetric: true})

	// Pre-seed macro regime with hot housing on USA & DEU (hotHousingCount >= 2), expiring ShockTradeWar + tariff edge,
	// and existing ShockHousingBoom on USA (triggers Bust removal).
	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
	mr.HousingHeatByCty = map[kernel.EntityID]float64{usa.ID: 0.85, deu.ID: 0.85}
	mr.ActiveShocks = []modern.ActiveMacroShock{
		{ID: "tw_exp", Kind: modern.ShockTradeWar, StartTick: 3, EndTick: 12},
		{ID: "boom_usa", Kind: modern.ShockHousingBoom, StartTick: 1, EndTick: 50, AffectedCountries: []kernel.EntityID{usa.ID}},
	}
	ws.Graph.Add(kernel.Relation{From: usa.ID, To: tur.ID, Kind: kernel.RelTariffs, Strength: 0.25, CreatedAt: 3})
	_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)

	// Assets & people for cross-border freeze/counter-freeze/unfreeze & bond haircut (including dead item, non-person owner, tiny principal).
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: false})

	turNational := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(turNational, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, CitizenshipCountryID: tur.ID, ResidenceCountryID: tur.ID,
		OffshoreBalanceUSD: 5_000_000, FrozenEscrowByCcy: map[kernel.ResourceID]kernel.Amount{"usd": 25_000},
	})
	usNational := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(usNational, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, CitizenshipCountryID: usa.ID, ResidenceCountryID: usa.ID,
	})
	// Owned assets: US market, property, bond, deposit, business (for turNational); TUR bond & deposit (for usNational counter-freeze).
	usMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(usMkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: usa.ID, Price: 10_000})
	usProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(usProp, reg, modern.CompProperty, modern.PropertyComponent{CityID: usCity.ID})
	usBond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(usBond, reg, modern.CompBond, modern.BondHoldingComponent{CountryID: usa.ID, Principal: 100_000, OriginalPrincipal: 100_000})
	usDep := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(usDep, reg, modern.CompDeposit, modern.DepositComponent{CountryID: usa.ID, Principal: 50_000})
	usBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(usBiz, reg, modern.CompFirm, modern.FirmComponent{CityID: usCity.ID})
	deadOwned := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: false})
	for _, eid := range []kernel.EntityID{usMkt.ID, usProp.ID, usBond.ID, usDep.ID, usBiz.ID, deadOwned.ID} {
		ws.Graph.Add(kernel.Relation{From: turNational.ID, To: eid, Kind: kernel.RelOwns})
	}
	turBond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(turBond, reg, modern.CompBond, modern.BondHoldingComponent{CountryID: tur.ID, Principal: 100_000, OriginalPrincipal: 100_000})
	turTinyBond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(turTinyBond, reg, modern.CompBond, modern.BondHoldingComponent{CountryID: tur.ID, Principal: 1, OriginalPrincipal: 1})
	turDep := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(turDep, reg, modern.CompDeposit, modern.DepositComponent{CountryID: tur.ID, Principal: 40_000})
	ws.Graph.Add(kernel.Relation{From: usNational.ID, To: turBond.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: usNational.ID, To: turDep.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: capPoolID, To: turTinyBond.ID, Kind: kernel.RelOwns}) // non-person owner guard

	// Add 2 Tier-2 sanctions edges (USA->TUR and DEU->TUR) to exercise deterministic pair sorting in ApplySanctionsAssetFreezeAudit.
	sancUS := ws.Graph.Add(kernel.Relation{From: usa.ID, To: tur.ID, Kind: kernel.RelSanctions, Strength: 0.70})
	ws.Graph.Add(kernel.Relation{From: deu.ID, To: tur.ID, Kind: kernel.RelSanctions, Strength: 0.60})
	ws.Graph.Add(kernel.Relation{From: usa.ID, To: tur.ID, Kind: kernel.RelHistoricalScar, Strength: -0.30, Symmetric: true})

	// Run ticks 12..36 (2022-2024): triggers TradeWar expiry, HousingBust on USA, War shock + extension on UKR,
	// fiscal-stress haircut + currency crisis on TUR, cross-border freezes & counter-freezes, and coalition trade dynamics.
	for tick := kernel.Tick(12); tick <= 36; tick++ {
		ws.Clock.Tick = tick
		// Keep TUR inflation high & stability 50 for fiscal-stress/currency-crisis triggers.
		tur.BaseStats[macro.StatInflation] = 0.26
		tur.BaseStats[macro.StatStability] = 50
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
	}

	// Verify UKR war shock activated & TPS granted on resident actor.
	ccUKR, _, _ := kernel.GetComponent[modern.CountryComponent](ukr, reg, modern.CompCountry)
	if ccUKR.ActiveWarKind == "" {
		t.Fatal("expected UKR historical war active in 2022-2024")
	}
	// Verify cross-border assets frozen on turNational (USA assets) and counter-frozen on usNational (TUR assets).
	pProp, _, _ := kernel.GetComponent[modern.PropertyComponent](usProp, reg, modern.CompProperty)
	pDep, _, _ := kernel.GetComponent[modern.DepositComponent](usDep, reg, modern.CompDeposit)
	pBiz, _, _ := kernel.GetComponent[modern.FirmComponent](usBiz, reg, modern.CompFirm)
	if pProp.FrozenByCountryID != usa.ID || pDep.FrozenByCountryID != usa.ID || pBiz.FrozenByCountryID != usa.ID {
		t.Fatalf("expected US assets of TUR national frozen by USA, got prop=%d dep=%d biz=%d",
			pProp.FrozenByCountryID, pDep.FrozenByCountryID, pBiz.FrozenByCountryID)
	}
	cDep, _, _ := kernel.GetComponent[modern.DepositComponent](turDep, reg, modern.CompDeposit)
	if cDep.FrozenByCountryID != tur.ID {
		t.Fatalf("expected retaliatory counter-freeze by TUR on US national's TUR deposit, got %d", cDep.FrozenByCountryID)
	}

	// Now stabilize TUR (SanctionRisk: 0.10, Stability: 75) & enable classroom mode to verify:
	// 1. War cleared under classroom mode;
	// 2. Sanctions step-down (0.70 -> 0.40) unfreezes assets and releases escrow;
	// 3. Second quarter lifts sanction (<= 0.35 -> removed, EventSanctionsLifted).
	sys.SetContentFilter("classroom")
	ccTur, _, _ := kernel.GetComponent[modern.CountryComponent](tur, reg, modern.CompCountry)
	ccTur.SanctionRisk = 0.10
	_ = kernel.SetComponent(tur, reg, modern.CompCountry, ccTur)
	tur.BaseStats[macro.StatStability] = 75
	sancUS.Strength = 0.70
	ws.Clock.Tick = 39 // quarter boundary: step down 0.70 -> 0.40 (< 0.50 -> unfreeze)
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("De-escalate tick 39: %v", err)
	}
	sancUS.Strength = 0.30
	ws.Clock.Tick = 42 // quarter boundary: lift sanction <= 0.35
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Lift tick 42: %v", err)
	}
	ccUKRClear, _, _ := kernel.GetComponent[modern.CountryComponent](ukr, reg, modern.CompCountry)
	if ccUKRClear.ActiveWarKind != "" {
		t.Fatalf("expected classroom mode to suppress active war, got %q", ccUKRClear.ActiveWarKind)
	}
	if ws.Ledger.Balance(turNational.ID, "usd") != 25_000 {
		t.Fatalf("expected frozen escrow 25_000 released on unfreeze, got %d", ws.Ledger.Balance(turNational.ID, "usd"))
	}

	// Verify direct ApplySovereignHaircut with moratoriumMonths=0 (defaults to 12) on TUR bonds.
	ccTurNow, _, _ := kernel.GetComponent[modern.CountryComponent](tur, reg, modern.CompCountry)
	if err := macro.ApplySovereignHaircut(ctx, tur, &ccTurNow, 0.30, 0); err != nil {
		t.Fatalf("ApplySovereignHaircut: %v", err)
	}
	tbAfter, _, _ := kernel.GetComponent[modern.BondHoldingComponent](turBond, reg, modern.CompBond)
	if tbAfter.HaircutCount == 0 || tbAfter.Principal >= 100_000 {
		t.Fatalf("expected TUR bond written down by haircut, got %+v", tbAfter)
	}
}

func TestV450MacroGeopoliticsEscalationPactErosionAndTradeWarFallback(t *testing.T) {
	t.Parallel()

	ws, reg, _ := v450MacroWorld(t, 314, 2026)
	ws.StorytellerPreset = "intense"
	sys := macro.New()
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Unstable initiator country (stability < 55) skipped in sanctions loop.
	unstableUS := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{macro.StatStability: 40, macro.StatInflation: 0.02, macro.StatPolicyRate: 0.03},
	})
	_ = kernel.SetComponent(unstableUS, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "GBR", Currency: "usd", RulingCoalition: modern.CoalitionCentrist, CPIIndex: 1.0,
	})

	// Stable initiator USA + two sanctioned targets (TUR and IRN) so ApplySanctionsAssetFreezeAudit sorts equal-from pairs
	// AND sanctions escalate from 0.60 -> 0.90.
	usa := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{macro.StatStability: 80, macro.StatInflation: 0.02, macro.StatPolicyRate: 0.03, macro.StatGDPGrowth: 0.02},
	})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", RulingCoalition: modern.CoalitionCentrist, CPIIndex: 1.0,
	})
	tur := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{macro.StatStability: 40, macro.StatInflation: 0.25, macro.StatPolicyRate: 0.20, macro.StatGDPGrowth: 0.01},
	})
	_ = kernel.SetComponent(tur, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "TUR", Currency: "try", RulingCoalition: modern.CoalitionPopulist, SanctionRisk: 0.90, DebtToGDP: 2.3, ForeignDebtShare: 0.7, CPIIndex: 1.0,
	})
	irn := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{macro.StatStability: 50, macro.StatInflation: 0.28, macro.StatPolicyRate: 0.25, macro.StatGDPGrowth: 0.0},
	})
	_ = kernel.SetComponent(irn, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "IRN", Currency: "try", RulingCoalition: modern.CoalitionStateCap, SanctionRisk: 0.90, DebtToGDP: 2.5, ForeignDebtShare: 0.6, CPIIndex: 1.0,
	})

	// Two open non-sanctioned countries + populist pair with an existing thin RelTradePact (Strength: 0.20) so populist erodes & removes it.
	deu := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{macro.StatStability: 80, macro.StatInflation: 0.02, macro.StatPolicyRate: 0.03},
	})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", RulingCoalition: modern.CoalitionProMarket, CPIIndex: 1.0,
	})
	pactEdge := ws.Graph.Add(kernel.Relation{From: deu.ID, To: tur.ID, Kind: kernel.RelTradePact, Strength: 0.20, Symmetric: true})
	sancEsc := ws.Graph.Add(kernel.Relation{From: usa.ID, To: tur.ID, Kind: kernel.RelSanctions, Strength: 0.60})
	ws.Graph.Add(kernel.Relation{From: usa.ID, To: irn.ID, Kind: kernel.RelSanctions, Strength: 0.60})

	// Seed active global CreditCrisis so sovereign haircut branches hit globalCreditCrisis == true multipliers.
	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
	mr.ActiveShocks = []modern.ActiveMacroShock{
		{ID: "cc_glob", Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 1, EndTick: 400},
	}
	_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)

	pactRemoved := false
	escalated90 := false
	for q := 1; q <= 120; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		tur.BaseStats[macro.StatInflation] = 0.25
		tur.BaseStats[macro.StatStability] = 40
		irn.BaseStats[macro.StatInflation] = 0.28
		irn.BaseStats[macro.StatStability] = 50
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Geopolitics tick %d: %v", ws.Clock.Tick, err)
		}
		if ws.Graph.Get(pactEdge.ID) == nil {
			pactRemoved = true
		}
		if e := ws.Graph.Get(sancEsc.ID); e != nil && e.Strength >= 0.89 {
			escalated90 = true
		}
		if pactRemoved && escalated90 {
			break
		}
	}
	if !pactRemoved {
		t.Fatal("expected populist coalition to erode and remove thin RelTradePact")
	}
	if !escalated90 {
		t.Fatal("expected Tier-2 sanctions to escalate to 0.90 under high SanctionRisk")
	}

	// Dedicated 2-country open non-pole world with intense preset to exercise pickTradeWarPair fallback to countryIDs[0], countryIDs[1].
	ws2, reg2, _ := v450MacroWorld(t, 999, 2026)
	ws2.StorytellerPreset = "intense"
	c1 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{macro.StatStability: 80}})
	_ = kernel.SetComponent(c1, reg2, modern.CompCountry, modern.CountryComponent{ISO3: "CHE", Currency: "usd", RulingCoalition: modern.CoalitionCentrist, CPIIndex: 1.0})
	c2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{macro.StatStability: 80}})
	_ = kernel.SetComponent(c2, reg2, modern.CompCountry, modern.CountryComponent{ISO3: "NOR", Currency: "eur", RulingCoalition: modern.CoalitionProMarket, CPIIndex: 1.0})
	ctx2 := &kernel.TickContext{State: ws2, Bus: kernel.NewEventBus(), Components: reg2}
	sawTradeWar := false
	for tick := kernel.Tick(12); tick <= 400; tick++ {
		ws2.Clock.Tick = tick
		// Clear non-trade-war global shocks so TradeWar can roll rapidly.
		mrE2, mr2 := modern.FindOrCreateMacroRegime(ws2, reg2)
		if _, hasTW := modern.HasActiveShock(mr2, modern.ShockTradeWar, 0); hasTW {
			sawTradeWar = true
			break
		}
		mr2.ActiveShocks = nil
		mr2.LastGlobalTick = 0
		_ = kernel.SetComponent(mrE2, reg2, modern.CompMacroRegime, mr2)
		if err := sys.Tick(ctx2); err != nil {
			t.Fatalf("TradeWar fallback tick %d: %v", tick, err)
		}
	}
	if !sawTradeWar {
		t.Fatal("expected ShockTradeWar rolled on 2-country open non-pole world")
	}
}
