package markets_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/markets"
)

func v450MarketsWorld(t *testing.T, seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "E", Kind: "currency", BaseFX: 1.1},
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), res, 1, 2, 3)
	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	return ws, reg, pool.ID
}

func TestV450SecretsCascadeAllTargetPathsAndAccountingFraud(t *testing.T) {
	t.Parallel()

	ws, reg, poolID := v450MarketsWorld(t, 101)
	sys := markets.New(poolID)
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)

	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})

	// Public IPO markets with > 36 history items to exercise history trim cap.
	longHist := make([]kernel.Amount, 40)
	for i := range longHist {
		longHist[i] = 10_000
	}
	mktRelBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktRelBiz, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: ctry.ID, SectorID: "tech", Currency: "usd", Price: 100_000, IsCompanyListing: true, History: append([]kernel.Amount(nil), longHist...),
	})
	relBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(relBiz, reg, modern.CompFirm, modern.FirmComponent{PublicMarketID: mktRelBiz.ID})

	mktSubjBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktSubjBiz, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: ctry.ID, SectorID: "finance", Currency: "usd", Price: 100_000, IsCompanyListing: true,
	})
	subjBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(subjBiz, reg, modern.CompFirm, modern.FirmComponent{PublicMarketID: mktSubjBiz.ID})

	deadMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: false})
	_ = kernel.SetComponent(deadMkt, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: ctry.ID, SectorID: "tech", Currency: "usd", Price: 50_000,
	})
	noCompMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	orphanMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(orphanMkt, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: 999999, SectorID: "tech", Currency: "usd", Price: 50_000,
	})
	sectorMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(sectorMkt, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: ctry.ID, SectorID: "industrial", Currency: "usd", Price: 80_000, History: append([]kernel.Amount(nil), longHist...),
	})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. Non-matching payload & non-financial category are ignored.
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		Category: modern.SecretCatPersonal, RelatedEntityID: mktRelBiz.ID, Severity: 80,
	}})
	// 2. RelatedEntityID pointing to KindBusiness with PublicMarketID (preemptive lowers crash magnitude).
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		Category: modern.SecretCatFinancial, RelatedEntityID: relBiz.ID, Severity: 100, Preemptive: true,
	}})
	// 3. SubjectID pointing to KindFirm with PublicMarketID (non-preemptive -> 38% crash at severity 100).
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		Category: modern.SecretCatFinancial, SubjectID: subjBiz.ID, Severity: 100, Preemptive: false,
	}})
	// 4. RelatedEntityID pointing to deadMkt and noCompMkt safely skipped.
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		Category: modern.SecretCatFinancial, RelatedEntityID: deadMkt.ID, Severity: 50,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		Category: modern.SecretCatFinancial, RelatedEntityID: noCompMkt.ID, Severity: 50,
	}})
	// 5. Non-IPO accounting fraud dips local non-IPO sector market (preemptive reduces dip by 45%).
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		Category: modern.SecretCatFinancial, Kind: modern.SecretKindAccountingFraud, CountryISO3: "USA", Severity: 100, Preemptive: true,
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}

	mcRel, _, _ := kernel.GetComponent[modern.MarketComponent](mktRelBiz, reg, modern.CompMarket)
	if mcRel.Price != 80_000 { // preemptive at sev=100 => 8%+12%=20% drop
		t.Fatalf("expected preemptive IPO crash to 80_000, got %d", mcRel.Price)
	}
	if len(mcRel.History) != 36 {
		t.Fatalf("expected history trimmed to 36, got %d", len(mcRel.History))
	}
	mcSubj, _, _ := kernel.GetComponent[modern.MarketComponent](mktSubjBiz, reg, modern.CompMarket)
	if mcSubj.Price != 62_000 { // non-preemptive sev=100 => 15%+23%=38% drop
		t.Fatalf("expected non-preemptive IPO crash to 62_000, got %d", mcSubj.Price)
	}
	mcSec, _, _ := kernel.GetComponent[modern.MarketComponent](sectorMkt, reg, modern.CompMarket)
	if mcSec.Price >= 80_000 || mcSec.Price < 75_000 {
		t.Fatalf("expected mild preemptive accounting fraud sector dip (~4.4%%), got %d", mcSec.Price)
	}
	if len(mcSec.History) != 36 {
		t.Fatalf("expected sector history trimmed to 36, got %d", len(mcSec.History))
	}
}

func TestV450RedenomAndSanctionsEdgeGuards(t *testing.T) {
	t.Parallel()

	ws, reg, poolID := v450MarketsWorld(t, 202)
	sys := markets.New(poolID)
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)

	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "RUS", Currency: "usd"})

	deadMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: false})
	_ = kernel.SetComponent(deadMkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctry.ID, Currency: "usd", Price: 10_000})
	floorMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(floorMkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctry.ID, Currency: "usd", Price: 100})
	liveMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(liveMkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctry.ID, Currency: "usd", Price: 10_000})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Bad payloads & factor <= 1 must no-op cleanly.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "invalid"})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1}})
	bus.Emit(kernel.Event{Type: modern.EventSanctionsImposed, Payload: "invalid"})
	bus.Emit(kernel.Event{Type: modern.EventSanctionsImposed, Payload: modern.SanctionsImposedPayload{
		FromCountryID: 99, ToCountryID: ctry.ID, Severity: 1.0,
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}

	mcDead, _, _ := kernel.GetComponent[modern.MarketComponent](deadMkt, reg, modern.CompMarket)
	if mcDead.Price != 10_000 {
		t.Fatalf("dead market should not be shocked, got %d", mcDead.Price)
	}
	mcFloor, _, _ := kernel.GetComponent[modern.MarketComponent](floorMkt, reg, modern.CompMarket)
	if mcFloor.Price != 100 {
		t.Fatalf("floor market should stay at 100, got %d", mcFloor.Price)
	}
	mcLive, _, _ := kernel.GetComponent[modern.MarketComponent](liveMkt, reg, modern.CompMarket)
	if mcLive.Price != 9_200 { // -8% * 1.0 severity
		t.Fatalf("expected live market shocked -8%% to 9200, got %d", mcLive.Price)
	}
}

func TestV450MarketsAssetClassesShocksDividendsIPOAndRealEstate(t *testing.T) {
	t.Parallel()

	ws, reg, poolID := v450MarketsWorld(t, 303)
	ws.Clock.Tick = 12 // both quarter (12%3==0) and year (12%12==0) boundary
	sys := markets.New(poolID)

	// Setup EUR country with PrevPolicyRate & US country.
	deu := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:gdp_growth":   0.03,
			"modern:stat:inflation":    0.04,
			"modern:stat:policy_rate":  0.045,
			"modern:stat:unemployment": 0.05,
		},
	})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", PrevPolicyRate: 0.035, PotentialGDP: 0.015, NeutralRate: 0.025, TargetInflation: 0.02, NaturalUnemp: 0.05, CPIIndex: 1.1,
	})
	usa := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"modern:stat:gdp_growth":   -0.01,
			"modern:stat:inflation":    0.05,
			"modern:stat:policy_rate":  0.05,
			"modern:stat:unemployment": 0.07,
		},
	})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", PrevPolicyRate: 0.04, PotentialGDP: 0.02, NeutralRate: 0.03, TargetInflation: 0.02, NaturalUnemp: 0.045, CPIIndex: 1.2,
	})

	// Cities: one valid EUR city with active GentrificationWave expiring at tick 12 + 19-entry ConstructionQueue;
	// one dead city; one missing CompCity; one missing country; one country missing CompCountry.
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	q19 := make([]int64, 19)
	for i := range q19 {
		q19[i] = 100
	}
	_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{
		CountryID:          deu.ID,
		Population:         3_500_000,
		PropertyIndex:      1.2,
		RentIndex:          1.1,
		HousingVacancyRate: 0.04,
		ConstructionQueue:  q19,
		GentrificationWave: &modern.GentrificationWave{Active: true, StartTick: 0, EndTick: 12, AnnualRentSurge: 0.08, AnnualPropSurge: 0.075},
	})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	orphanCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(orphanCity, reg, modern.CompCity, modern.CityComponent{CountryID: 888888, Population: 100_000})
	noCompCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	badCtryCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(badCtryCity, reg, modern.CompCity, modern.CityComponent{CountryID: noCompCtry.ID, Population: 100_000})

	// MacroRegime pool with Energy, CreditCrisis, TradeWar, HousingBoom, HousingBust active on USA.
	mrPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:macro_regime", Alive: true})
	_ = kernel.SetComponent(mrPool, reg, modern.CompMacroRegime, modern.MacroRegimeComponent{
		ActiveShocks: []modern.ActiveMacroShock{
			{ID: "s1", Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 0, EndTick: 24, AffectedCountries: []kernel.EntityID{usa.ID}},
			{ID: "s2", Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 0, EndTick: 24, AffectedCountries: []kernel.EntityID{usa.ID}},
			{ID: "s3", Kind: modern.ShockTradeWar, Severity: 1.0, StartTick: 0, EndTick: 24, AffectedCountries: []kernel.EntityID{usa.ID}},
			{ID: "s4", Kind: modern.ShockHousingBoom, Severity: 1.0, StartTick: 0, EndTick: 24, AffectedCountries: []kernel.EntityID{usa.ID}},
			{ID: "s5", Kind: modern.ShockHousingBust, Severity: 1.0, StartTick: 0, EndTick: 24, AffectedCountries: []kernel.EntityID{usa.ID}},
		},
	})

	// TechWaves pool with dormant + emerging + boom waves.
	twPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:techwaves", Alive: true})
	_ = kernel.SetComponent(twPool, reg, modern.CompTechWaves, modern.TechWavesComponent{
		Waves: []modern.TechWaveRecord{
			{ID: "dormant", Phase: modern.WavePhaseDormant, BoostSectorID: "tech"},
			{ID: "ai", Phase: modern.WavePhaseBoom, BoostSectorID: "tech", DisruptSectorID: "finance"},
			{ID: "green", Phase: modern.WavePhaseEmerging, BoostSectorID: "energy", DisruptSectorID: "consumer"},
		},
	})

	// Firms exercising dead firm, missing CityID, orphan city, 1-element EBITDA, and 2-element EBITDA + distress.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: false})
	noCityFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(noCityFirm, reg, modern.CompFirm, modern.FirmComponent{SectorID: "tech"})
	orphanFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(orphanFirm, reg, modern.CompFirm, modern.FirmComponent{SectorID: "tech", CityID: 777777})
	singleEbitdaFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(singleEbitdaFirm, reg, modern.CompFirm, modern.FirmComponent{
		SectorID: "tech", CityID: berlin.ID, DistressStreak: 1, TrailingEBITDA: []kernel.Amount{50_000},
	})

	// Markets covering all asset class branches + dead/missing/orphan guards.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	orphanEq := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(orphanEq, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: 0, AssetClass: modern.AssetClassSectorEquity, SectorID: "tech", Currency: "usd", Price: 10_000,
	})
	euETF := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(euETF, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: 0, AssetClass: modern.AssetClassIndexETF, Currency: "eur", Price: 25_000,
	})
	balanced := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(balanced, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, AssetClass: modern.AssetClassBalancedFund, Currency: "usd", Price: 20_000,
	})
	targetDate := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(targetDate, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, AssetClass: modern.AssetClassTargetDate, Currency: "usd", Price: 20_000,
	})
	reit := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(reit, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, AssetClass: modern.AssetClassREIT, SectorID: "real_estate", Currency: "usd", Price: 15_000,
	})
	gold := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(gold, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, AssetClass: modern.AssetClassGold, Currency: "usd", Price: 250_000, QuarterlyDividend: 500,
	})
	comm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(comm, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, AssetClass: modern.AssetClassCommodity, Currency: "usd", Price: 50_000,
	})
	crypto := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(crypto, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, AssetClass: modern.AssetClassCrypto, Currency: "usd", Price: 600_000,
	})
	defense := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(defense, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, AssetClass: modern.AssetClassSectorEquity, SectorID: "defense", Currency: "usd", Price: 30_000,
	})
	consumer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(consumer, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, AssetClass: modern.AssetClassSectorEquity, SectorID: "consumer", Currency: "usd", Price: 30_000,
	})
	// Dividend edge cases: capped to Price/10 and maxDroppable, legacy qty, zero qty, same-tick buy, overflow guard.
	divMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(divMkt, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: deu.ID, AssetClass: modern.AssetClassSectorEquity, SectorID: "tech", Currency: "eur",
		Price: 120, QuarterlyDividend: 50, LastDividendTick: 0, TickSignedFlowUSD: 100_000, MarketDepthUSD: 1_000_000,
	})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: deu.ID})
	ws.ActiveActorID = actor.ID
	richActor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(richActor, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: deu.ID})
	// Force richActor near maxSafeAbs to exercise overflow guard without breaking SFC conservation.
	_ = ws.Ledger.Transfer(0, poolID, richActor.ID, "eur", kernel.Amount(math.MaxInt64/4), "test:overflow_guard", true)
	// Same-tick edge (excluded), zero-qty edge (excluded), legacy qty edge (paid), richActor edge (overflow-skipped).
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: divMkt.ID, Kind: kernel.RelOwns, CreatedAt: 12, Meta: map[string]float64{"qty": 5}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: divMkt.ID, Kind: kernel.RelOwns, CreatedAt: 1, Meta: map[string]float64{"qty": 0}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: divMkt.ID, Kind: kernel.RelOwns, CreatedAt: 1, Meta: map[string]float64{"qty": 10}})
	ws.Graph.Add(kernel.Relation{From: richActor.ID, To: divMkt.ID, Kind: kernel.RelOwns, CreatedAt: 1, Meta: map[string]float64{"qty": 10}})

	// Live IPO listing with TrailingEBITDA fallback (no Trailing4QtrEBITDA) & huge DebtPrincipal (triggers fairEV clamp & negative surprise).
	ipoBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(ipoBiz, reg, modern.CompFirm, modern.FirmComponent{
		SectorID:       "tech",
		Currency:       "usd",
		DebtPrincipal:  999_000_000,
		TrailingEBITDA: []kernel.Amount{1_000, 1_000},
	})
	ipoMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(ipoMkt, reg, modern.CompMarket, modern.MarketComponent{
		CountryID:        usa.ID,
		AssetClass:       modern.AssetClassCompanyStock,
		SectorID:         "tech",
		Currency:         "usd",
		Ticker:           "DIVE",
		Price:            500_000,
		IsCompanyListing: true,
		IssuerBusinessID: ipoBiz.ID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ipoMkt.ID, Kind: kernel.RelOwns, CreatedAt: 1, Meta: map[string]float64{"qty_millis": 1000}})

	// Synthetic IPO (no alive issuer) under CreditCrisis to hit synthetic credit penalty.
	synIPO := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(synIPO, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, AssetClass: modern.AssetClassCompanyIPO, SectorID: "finance", Currency: "usd", Ticker: "SYN", Price: 100_000, IsCompanyListing: true,
	})

	ctx := &kernel.TickContext{State: ws, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick: %v", err)
	}

	// Verify behavioral outcomes.
	mcGold, _, _ := kernel.GetComponent[modern.MarketComponent](gold, reg, modern.CompMarket)
	if mcGold.QuarterlyDividend != 0 {
		t.Fatalf("gold must remain non-dividend, got %d", mcGold.QuarterlyDividend)
	}
	mcOrphan, _, _ := kernel.GetComponent[modern.MarketComponent](orphanEq, reg, modern.CompMarket)
	if mcOrphan.Price != 10_000 || len(mcOrphan.History) != 0 {
		t.Fatalf("orphan sector equity with CountryID=0 must be skipped, got price=%d hist=%d", mcOrphan.Price, len(mcOrphan.History))
	}
	mcEU, _, _ := kernel.GetComponent[modern.MarketComponent](euETF, reg, modern.CompMarket)
	if len(mcEU.History) != 1 {
		t.Fatalf("EUR ETF with CountryID=0 should reprice using EU macro aggregates, hist=%d", len(mcEU.History))
	}
	mcDiv, _, _ := kernel.GetComponent[modern.MarketComponent](divMkt, reg, modern.CompMarket)
	if mcDiv.TickSignedFlowUSD != 0 {
		t.Fatalf("expected TickSignedFlowUSD cleared after tick, got %d", mcDiv.TickSignedFlowUSD)
	}
	if mcDiv.Price < 100 {
		t.Fatalf("ex-dividend price must respect floor 100, got %d", mcDiv.Price)
	}
	mcIPO, _, _ := kernel.GetComponent[modern.MarketComponent](ipoMkt, reg, modern.CompMarket)
	if mcIPO.LastEarningsTick != 12 || mcIPO.LastEarningsSurpriseBps >= 0 {
		t.Fatalf("expected negative fundamental earnings surprise for over-leveraged IPO, got tick=%d bps=%d", mcIPO.LastEarningsTick, mcIPO.LastEarningsSurpriseBps)
	}
	if len(ctx.NewChronicle) == 0 {
		t.Fatal("expected IPO quarterly earnings chronicle entry for owned stock")
	}
	mcSyn, _, _ := kernel.GetComponent[modern.MarketComponent](synIPO, reg, modern.CompMarket)
	if mcSyn.LastEarningsTick != 12 {
		t.Fatalf("expected synthetic IPO earnings processed at tick 12, got %d", mcSyn.LastEarningsTick)
	}
	ciBerlin, _, _ := kernel.GetComponent[modern.CityComponent](berlin, reg, modern.CompCity)
	if ciBerlin.GentrificationWave.Active {
		t.Fatal("expected GentrificationWave to expire at EndTick == 12")
	}
	if len(ciBerlin.ConstructionQueue) != 19 {
		// Appended 1 (20), shifted 1 (19) -> wait: if > 18 it drops index 0 so 19->20->19.
		t.Fatalf("expected rolling ConstructionQueue shift, got len=%d", len(ciBerlin.ConstructionQueue))
	}
	for _, id := range []kernel.EntityID{balanced.ID, targetDate.ID, reit.ID, comm.ID, crypto.ID, defense.ID, consumer.ID} {
		mc, _, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(id), reg, modern.CompMarket)
		if len(mc.History) != 1 || mc.Price < 100 {
			t.Fatalf("market %d failed repricing: price=%d hist=%d", id, mc.Price, len(mc.History))
		}
	}
}
