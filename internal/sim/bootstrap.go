package sim

import (
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/accounting"
	"worldline/internal/systems/agents"
	"worldline/internal/systems/macro"
	"worldline/internal/systems/markets"
	"worldline/internal/systems/policy"
	"worldline/packs"
)

// NewModernEngine bootstraps a complete Stock-Flow Consistent modern-2026 living world economy:
// 6 countries (each with Central Bank, Treasury, AggregateHousehold clearing pools),
// 8 cities, CapitalMarketsPool, 36 sector equities (6 countries x 6 sectors),
// 48 autonomous AI firms (>= 1 per city x sector), bilateral relations, and all 5 economy systems.
func NewModernEngine(seed uint64, cadence kernel.TurnCadence) (*Engine, error) {
	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		return nil, fmt.Errorf("load modern-2026 pack: %w", err)
	}
	eng, err := NewEngine(EngineConfig{
		Seed:    seed,
		Cadence: cadence,
		Bundle:  bundle,
	})
	if err != nil {
		return nil, err
	}

	ws := eng.State
	// Global CapitalMarketsPool clearing entity (ID 4).
	capPool := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPool,
		DefID:     "modern:pool:capital_markets",
		NameRef:   kernel.NewTextRef("modern.pool.capital_markets", nil),
		CreatedAt: 0,
		Alive:     true,
	})

	// 1. Spawn countries + SFC per-country clearing entities (Central Bank, Treasury, HouseholdPool).
	countryIDByDef := make(map[string]kernel.EntityID, len(bundle.Countries))
	for _, cdef := range bundle.CountryList() {
		cEnt := ws.Entities.Add(kernel.Entity{
			Kind:    kernel.KindCountry,
			DefID:   cdef.ID,
			NameRef: kernel.NewTextRef(cdef.NameKey, nil),
			BaseStats: map[kernel.StatID]float64{
				macro.StatGDPGrowth:    cdef.InitGDP,
				macro.StatInflation:    cdef.InitInflation,
				macro.StatPolicyRate:   cdef.InitPolicyRate,
				macro.StatUnemployment: cdef.InitUnemployment,
				macro.StatStability:    cdef.InitStability,
			},
			CreatedAt: 0,
			Alive:     true,
		})
		countryIDByDef[cdef.ID] = cEnt.ID

		cbEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindBank,
			DefID:     "modern:bank:" + cdef.ISO3,
			NameRef:   kernel.NewTextRef("modern.pool.central_bank", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
			CreatedAt: 0,
			Alive:     true,
		})
		trEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindTreasury,
			DefID:     "modern:treasury:" + cdef.ISO3,
			NameRef:   kernel.NewTextRef("modern.pool.treasury", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
			CreatedAt: 0,
			Alive:     true,
		})
		hhEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPool,
			DefID:     "modern:household:" + cdef.ISO3,
			NameRef:   kernel.NewTextRef("modern.pool.household", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
			CreatedAt: 0,
			Alive:     true,
		})

		if err := kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, modern.CountryComponent{
			ISO3:               cdef.ISO3,
			Currency:           cdef.Currency,
			PotentialGDP:       cdef.PotentialGDP,
			TargetInflation:    cdef.TargetInflation,
			NaturalUnemp:       cdef.NaturalUnemp,
			NeutralRate:        cdef.NeutralRate,
			CPIIndex:           1.0,
			IncomeTaxRate:      cdef.IncomeTaxRate,
			CapGainsTaxRate:    cdef.CapGainsTaxRate,
			InheritanceTaxRate: cdef.InheritanceTaxRate,
			ExitTaxThreshold:   cdef.ExitTaxThreshold,
			LifeExpectancy:     cdef.LifeExpectancy,
			IncomeGini:         cdef.IncomeGini,
			WealthGini:         cdef.WealthGini,
			AnnualBirths:       cdef.AnnualBirths,
			TZOffset:           cdef.TZOffset,
			CentralBankID:      cbEnt.ID,
			TreasuryID:         trEnt.ID,
			HouseholdPoolID:    hhEnt.ID,
		}); err != nil {
			return nil, err
		}

		// Seed initial domestic money supply from Central Bank -> HouseholdPool & CapitalMarketsPool.
		fx := ws.Ledger.FXRates[cdef.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		hhSeed := kernel.Amount(math.Round(100_000_000_000 * fx))
		if hhSeed <= 0 {
			hhSeed = 100_000_000_000
		}
		if err := ws.Ledger.Mint(0, hhEnt.ID, cdef.Currency, hhSeed, "bootstrap:hh_supply"); err != nil {
			return nil, err
		}
		if err := ws.Ledger.Mint(0, capPool.ID, cdef.Currency, hhSeed/2, "bootstrap:cap_pool"); err != nil {
			return nil, err
		}
		if err := ws.Ledger.Mint(0, trEnt.ID, cdef.Currency, hhSeed/4, "bootstrap:treasury"); err != nil {
			return nil, err
		}
	}

	// 2. Bilateral relations (trade pacts, tariffs).
	for _, bi := range bundle.Bilateral {
		fromID := countryIDByDef[bi.From]
		toID := countryIDByDef[bi.To]
		if fromID == 0 || toID == 0 {
			continue
		}
		ws.Graph.Add(kernel.Relation{
			From:      fromID,
			To:        toID,
			Kind:      bi.Kind,
			Strength:  bi.Strength,
			Symmetric: bi.Kind == kernel.RelTradePact,
			CreatedAt: 0,
		})
	}

	// 3. Spawn 8 cities linked via RelLocatedIn -> Country.
	cityIDs := make([]kernel.EntityID, 0, len(bundle.Cities))
	for _, cidef := range bundle.CityList() {
		countryID := countryIDByDef[cidef.CountryID]
		cityEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindCity,
			DefID:     cidef.ID,
			NameRef:   kernel.NewTextRef(cidef.NameKey, nil),
			CreatedAt: 0,
			Alive:     true,
		})
		if err := kernel.SetComponent(cityEnt, eng.Components, modern.CompCity, modern.CityComponent{
			CountryID:        countryID,
			Population:       cidef.Population,
			CostOfLivingMult: cidef.CostOfLivingMult,
			MedianFormalWage: cidef.MedianFormalWage,
			PropertyIndex:    cidef.PropertyIndex,
			RentIndex:        cidef.RentIndex,
			MonthlyDepthUSD:  cidef.MonthlyDepthUSD,
			SectorBonuses:    cidef.SectorBonuses,
		}); err != nil {
			return nil, err
		}
		ws.Graph.Add(kernel.Relation{
			From:      cityEnt.ID,
			To:        countryID,
			Kind:      kernel.RelLocatedIn,
			CreatedAt: 0,
		})
		cityIDs = append(cityIDs, cityEnt.ID)
	}

	// 4. Spawn 36 sector equities (6 countries x 6 sectors).
	sectors := bundle.SectorList()
	sectorIDs := make([]string, 0, len(sectors))
	for _, s := range sectors {
		sectorIDs = append(sectorIDs, s.ID)
	}
	for _, cdef := range bundle.CountryList() {
		countryID := countryIDByDef[cdef.ID]
		fx := ws.Ledger.FXRates[cdef.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		for _, sec := range sectors {
			localPrice := kernel.Amount(math.Round(float64(sec.BasePriceUSD) * fx))
			if localPrice < 100 {
				localPrice = 100
			}
			qDiv := kernel.Amount(math.Round(float64(localPrice) * sec.DividendYield / 4.0))
			mEnt := ws.Entities.Add(kernel.Entity{
				Kind:  kernel.KindMarket,
				DefID: fmt.Sprintf("modern:market:%s:%s", cdef.ISO3, sec.ID),
				NameRef: kernel.NewTextRef("modern.market.name", map[string]kernel.ParamValue{
					"Country": kernel.EntityParam(countryID),
					"Sector":  kernel.RefParam(kernel.NewTextRef(sec.NameKey, nil)),
				}),
				CreatedAt: 0,
				Alive:     true,
			})
			if err := kernel.SetComponent(mEnt, eng.Components, modern.CompMarket, modern.MarketComponent{
				SectorID:             sec.ID,
				CountryID:            countryID,
				Currency:             cdef.Currency,
				Price:                localPrice,
				PrevPrice:            localPrice,
				QuarterlyDividend:    qDiv,
				MarketDepthUSD:       sec.MarketDepthUSD,
				History:              []kernel.Amount{localPrice},
				RateSensitivity:      sec.RateSensitivity,
				InflationPassthrough: sec.InflationPassthrough,
				Beta:                 sec.Beta,
			}); err != nil {
				return nil, err
			}
		}
	}

	// 5. Spawn 48 autonomous AI firms (1 per City x Sector = 8 x 6 = 48).
	firmNum := int64(1)
	for _, cityID := range cityIDs {
		cityEnt := ws.Entities.Get(cityID)
		ci, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
		countryEnt := ws.Entities.Get(ci.CountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, eng.Components, modern.CompCountry)

		for _, sec := range sectors {
			fEnt := ws.Entities.Add(kernel.Entity{
				Kind:  kernel.KindFirm,
				DefID: fmt.Sprintf("modern:firm:%s:%s", sec.ID, cc.ISO3),
				NameRef: kernel.NewTextRef("modern.firm.name", map[string]kernel.ParamValue{
					"Sector": kernel.RefParam(kernel.NewTextRef(sec.NameKey, nil)),
					"Num":    kernel.IntParam(firmNum),
					"City":   kernel.EntityParam(cityID),
				}),
				CreatedAt: 0,
				Alive:     true,
			})
			firmNum++
			seedCap, err := kernel.MulDiv(ci.MedianFormalWage, 40, 1)
			if err != nil || seedCap < 10_000 {
				seedCap = 10_000
			}
			if err := ws.Ledger.Transfer(0, capPool.ID, fEnt.ID, cc.Currency, seedCap, "bootstrap:firm_seed", true); err != nil {
				return nil, err
			}
			ws.Graph.Add(kernel.Relation{
				From:      fEnt.ID,
				To:        cityID,
				Kind:      kernel.RelLocatedIn,
				CreatedAt: 0,
			})
			if err := kernel.SetComponent(fEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
				CityID:    cityID,
				SectorID:  sec.ID,
				Currency:  cc.Currency,
				Headcount: 15,
			}); err != nil {
				return nil, err
			}
		}
	}

	// 6. Wire all 5 pluggable economy systems & EventBus subscriptions.
	macroSys := macro.New()
	policySys := policy.New()
	marketSys := markets.New(capPool.ID)
	marketSys.Subscribe(eng.Bus)
	agentSys := agents.New(capPool.ID, sectorIDs)
	agentSys.Subscribe(eng.Bus)
	acctSys := accounting.New()

	eng.RegisterSystem(macroSys)
	eng.RegisterSystem(policySys)
	eng.RegisterSystem(marketSys)
	eng.RegisterSystem(agentSys)
	eng.RegisterSystem(acctSys)

	if err := ws.Ledger.VerifyConservation(); err != nil {
		return nil, fmt.Errorf("post-bootstrap conservation check: %w", err)
	}
	return eng, nil
}
