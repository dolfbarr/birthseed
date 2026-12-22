package markets_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/markets"
)

func TestV2180MarketsCouplingsOrderFlowNewAssetClassesAndPoterbaGentrification(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	cal := kernel.DefaultMonthlyCalendar()
	cal.StartYear = 1980
	ws := kernel.NewWorldState(21805, cal, []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:gdp_growth":   0.04,
		"modern:stat:inflation":    0.03,
		"modern:stat:policy_rate":  0.045,
		"modern:stat:unemployment": 0.04,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", PotentialGDP: 0.02, TargetInflation: 0.02,
		NaturalUnemp: 0.05, NeutralRate: 0.04, PrevPolicyRate: 0.04, CPIIndex: 1.0,
		TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})

	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, Population: 3_000_000, PropertyIndex: 1.15, RentIndex: 1.05,
		SettlementTier: "metro", HousingVacancyRate: 0.04,
		GentrificationWave: &modern.GentrificationWave{
			Active: true, StartTick: 0, EndTick: 4, AnnualRentSurge: 0.09, AnnualPropSurge: 0.08,
		},
	})

	// Seed AI firms with EBITDA growth & distress to cover firm fundamentals coupling.
	firmA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmA, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 20,
		TrailingEBITDA: []kernel.Amount{100_000, 140_000},
	})
	firmB := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmB, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "finance", Currency: "usd", Headcount: 10, DistressStreak: 2,
		TrailingEBITDA: []kernel.Amount{80_000, 20_000},
	})

	// Seed active TechWaves pool for Leontief I-O shock propagation.
	twPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:techwaves", Alive: true})
	_ = kernel.SetComponent(twPool, reg, modern.CompTechWaves, modern.TechWavesComponent{
		Waves: []modern.TechWaveRecord{
			{ID: "ai_automation", Phase: modern.WavePhaseBoom, BoostSectorID: "tech", DisruptSectorID: "legal"},
			{ID: "clean_energy", Phase: modern.WavePhaseEmerging, BoostSectorID: "energy", DisruptSectorID: "consumer"},
		},
	})

	// Seed active MacroRegime shocks (HousingBoom + Energy) to cover REIT/Leontief branches.
	mrPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: modern.MacroRegimePoolDefID, Alive: true})
	_ = kernel.SetComponent(mrPool, reg, modern.CompMacroRegime, modern.MacroRegimeComponent{
		ActiveShocks: []modern.ActiveMacroShock{
			{ID: "boom1", Kind: modern.ShockHousingBoom, Severity: 1.0, StartTick: 0, EndTick: 30, AffectedCountries: []kernel.EntityID{country.ID}},
		},
	})

	// Seed markets covering all v2.18.0 asset classes + positive TickSignedFlowUSD order flow.
	mktSpecs := []modern.MarketComponent{
		{SectorID: "tech", CountryID: country.ID, Currency: "usd", AssetClass: modern.AssetClassSectorEquity, Price: 18_000, PrevPrice: 18_000, MarketDepthUSD: 10_000_000, TickSignedFlowUSD: 2_500_000, Beta: 1.2, Volatility: 0.04, DividendYieldBase: 0.01},
		{SectorID: "etf_balanced_6040", CountryID: 0, Currency: "usd", AssetClass: modern.AssetClassBalancedFund, Price: 10_000, PrevPrice: 10_000, MarketDepthUSD: 100_000_000, Beta: 0.62, Volatility: 0.02, DividendYieldBase: 0.028},
		{SectorID: "etf_target_date_2050", CountryID: 0, Currency: "usd", AssetClass: modern.AssetClassTargetDate, Price: 11_000, PrevPrice: 11_000, MarketDepthUSD: 100_000_000, Beta: 0.78, Volatility: 0.025, DividendYieldBase: 0.024},
		{SectorID: "reit_domestic", CountryID: country.ID, Currency: "usd", AssetClass: modern.AssetClassREIT, Price: 7_000, PrevPrice: 7_000, MarketDepthUSD: 50_000_000, Beta: 0.80, Volatility: 0.03, DividendYieldBase: 0.065},
		{SectorID: "finance", CountryID: country.ID, Currency: "usd", AssetClass: modern.AssetClassCompanyStock, Price: 12_000, PrevPrice: 12_000, MarketDepthUSD: 20_000_000, TickSignedFlowUSD: -1_500_000, Beta: 1.15, Volatility: 0.035, DividendYieldBase: 0.03},
	}
	mktIDs := make([]kernel.EntityID, 0, len(mktSpecs))
	for _, spec := range mktSpecs {
		mEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
		_ = kernel.SetComponent(mEnt, reg, modern.CompMarket, spec)
		mktIDs = append(mktIDs, mEnt.ID)
	}

	bus := kernel.NewEventBus()
	sys := markets.New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Run 24 ticks to cover 18-month Tobin's-q construction queue rollover, GentrificationWave expiry & re-trigger check,
	// quarterly dividends, and order-flow reset.
	for tk := kernel.Tick(1); tk <= 24; tk++ {
		ws.Clock.Tick = tk
		if tk == 12 {
			// Flip to HousingBust on tick 12 to exercise REIT & housing bust branches.
			_ = kernel.SetComponent(mrPool, reg, modern.CompMacroRegime, modern.MacroRegimeComponent{
				ActiveShocks: []modern.ActiveMacroShock{
					{ID: "bust1", Kind: modern.ShockHousingBust, Severity: 1.0, StartTick: 12, EndTick: 24, AffectedCountries: []kernel.EntityID{country.ID}},
				},
			})
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick(%d): %v", tk, err)
		}
	}

	// Verify order flow was reset and city construction queue + vacancy updated cleanly.
	mc0, _, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mktIDs[0]), reg, modern.CompMarket)
	if mc0.TickSignedFlowUSD != 0 || len(mc0.History) < 20 {
		t.Fatalf("expected order flow reset & history populated: flow=%d len=%d", mc0.TickSignedFlowUSD, len(mc0.History))
	}
	ciAfter, _, _ := kernel.GetComponent[modern.CityComponent](city, reg, modern.CompCity)
	if ciAfter.HousingPipelineUnits <= 0 || ciAfter.HousingVacancyRate < 0.015 || ciAfter.HousingVacancyRate > 0.22 {
		t.Fatalf("unexpected Poterba pipeline / vacancy state: %+v", ciAfter)
	}
	if ciAfter.GentrificationWave != nil && ciAfter.GentrificationWave.EndTick == 4 && ciAfter.GentrificationWave.Active {
		t.Fatal("expected initial GentrificationWave expired after tick 4")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
