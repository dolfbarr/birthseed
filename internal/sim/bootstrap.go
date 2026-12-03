package sim

import (
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/statsdb"
	"worldline/internal/systems/accounting"
	"worldline/internal/systems/agents"
	"worldline/internal/systems/business"
	"worldline/internal/systems/career"
	"worldline/internal/systems/events"
	"worldline/internal/systems/household"
	"worldline/internal/systems/legal"
	"worldline/internal/systems/macro"
	"worldline/internal/systems/markets"
	"worldline/internal/systems/opportunities"
	"worldline/internal/systems/policy"
	"worldline/internal/systems/politics"
	"worldline/internal/systems/simlod"
	"worldline/internal/systems/social"
	"worldline/internal/systems/techwaves"
	"worldline/packs"
)

// LaunchOptions configures the Age-18 Coming-of-Age Launch Fork ("random_birth" vs "custom_sandbox").
type LaunchOptions struct {
	Mode                string        // modern.LaunchModeTrueRandom Birth (default) or modern.LaunchModeCustomSandbox
	CountryISO3         string        // optional override in custom_sandbox (e.g. "NGA", "DEU", "TUR", "USA")
	CityDefID           string        // optional override in custom_sandbox (e.g. "modern:city:lagos")
	StartingCashUSD     kernel.Amount // >= 0 overrides sampled cash in custom_sandbox; < 0 uses 3-part mixture
	StartingEducation   float64       // > 0 overrides sampled starting education
	AutoPilotGuardrails bool
}

// DefaultLaunchOptions returns the canonical True Random Birth Age-18 launch configuration.
func DefaultLaunchOptions() LaunchOptions {
	return LaunchOptions{
		Mode:                modern.LaunchModeTrueRandom Birth,
		StartingCashUSD:     -1,
		AutoPilotGuardrails: true,
	}
}

// NewModernEngine bootstraps a complete Stock-Flow Consistent modern-2026 living world economy:
// 6 countries (each with Central Bank, Treasury, AggregateHousehold clearing pools),
// 8 cities, CapitalMarketsPool, 36 sector equities (6 countries x 6 sectors),
// 48 autonomous AI firms (>= 1 per city x sector), bilateral relations,
// all 9 domain systems (macro, policy, markets, agents, career, household, opportunities, events, accounting),
// and all modern two-phase player commands.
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
	eng.CapPoolID = capPool.ID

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
			PrevPolicyRate:     cdef.InitPolicyRate,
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

	// 6. Wire all 9 pluggable domain systems & EventBus subscriptions.
	macroSys := macro.New()
	policySys := policy.New()
	marketSys := markets.New(capPool.ID)
	marketSys.Subscribe(eng.Bus)
	agentSys := agents.New(capPool.ID, sectorIDs)
	agentSys.Subscribe(eng.Bus)
	careerSys := career.New()
	careerSys.Subscribe(eng.Bus)
	bizSys := business.New(capPool.ID)
	bizSys.Subscribe(eng.Bus)
	socialSys := social.New(capPool.ID)
	householdSys := household.New()
	householdSys.Subscribe(eng.Bus)
	oppSys := opportunities.New()
	eventSys := events.New(bundle.StoryletList())
	acctSys := accounting.New()

	eng.RegisterSystem(macroSys)
	eng.RegisterSystem(simlod.New())
	eng.RegisterSystem(techwaves.New())
	eng.RegisterSystem(policySys)
	eng.RegisterSystem(politics.New())
	eng.RegisterSystem(marketSys)
	eng.RegisterSystem(agentSys)
	eng.RegisterSystem(careerSys)
	eng.RegisterSystem(bizSys)
	eng.RegisterSystem(socialSys)
	eng.RegisterSystem(householdSys)
	eng.RegisterSystem(oppSys)
	eng.RegisterSystem(eventSys)
	eng.RegisterSystem(legal.New())
	eng.RegisterSystem(acctSys)

	// 7. Register all modern two-phase player commands and initialize 180-country / 1,080-city SimLOD cohort pool.
	eng.registerModernCommands()
	eng.registerBusinessCommands()
	eng.registerSocialCommands()
	eng.registerSimLODCommands()
	eng.registerPoliticsCommands()
	eng.registerTechWaveCommands()
	eng.registerLegalCommands()
	if err := eng.InitSimLODDefault(); err != nil {
		return nil, fmt.Errorf("init simlod cohort pool: %w", err)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		return nil, fmt.Errorf("post-bootstrap conservation check: %w", err)
	}
	return eng, nil
}

// NewPlayableModernEngine creates the modern-2026 living world and spawns an Age-18 protagonist via opts.
func NewPlayableModernEngine(seed uint64, cadence kernel.TurnCadence, opts LaunchOptions) (*Engine, error) {
	eng, err := NewModernEngine(seed, cadence)
	if err != nil {
		return nil, err
	}
	if _, err := eng.SpawnCharacter(opts); err != nil {
		return nil, err
	}
	return eng, nil
}

// SpawnCharacter creates an Age-18 Coming-of-Age protagonist using either the True Random Birth Vose Alias
// birth-weighted draw or Custom Sandbox overrides, funding starting wealth via SFC HouseholdPool transfer.
func (e *Engine) SpawnCharacter(opts LaunchOptions) (kernel.EntityID, error) {
	ws := e.State
	mode := opts.Mode
	if mode == "" {
		mode = modern.LaunchModeTrueRandom Birth
	}
	birthRNG := kernel.SplitRNG(ws.Seed, "coming_of_age", 0, ws.Clock.Tick)

	countryID, cityID, err := e.pickLaunchLocation(birthRNG, mode, opts.CountryISO3, opts.CityDefID)
	if err != nil {
		return 0, err
	}
	countryEnt := ws.Entities.Get(countryID)
	cityEnt := ws.Entities.Get(cityID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)

	// Sample 3-part starting wealth mixture (or apply custom sandbox USD override).
	wealthRes := statsdb.SampleStartingWealth(birthRNG, city.MedianFormalWage, cc.WealthGini)
	startCashLocal := wealthRes.Amount
	wealthTier := string(wealthRes.Tier)
	if mode == modern.LaunchModeCustomSandbox && opts.StartingCashUSD >= 0 {
		fx := ws.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		startCashLocal = kernel.Amount(math.Round(float64(opts.StartingCashUSD) * fx))
		wealthTier = "custom"
	}

	edu := 38.0 + birthRNG.Float64()*24.0
	switch wealthRes.Tier {
	case statsdb.WealthTierTop:
		edu = math.Min(edu+16.0, 90.0)
	case statsdb.WealthTierBottom:
		edu = math.Max(edu-12.0, 18.0)
	case statsdb.WealthTierMiddle:
	}
	if opts.StartingEducation > 0 {
		edu = opts.StartingEducation
	}

	person := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindPerson,
		DefID:   "modern:person:player",
		NameRef: kernel.NewTextRef("modern.person.player", nil),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       85,
			"core:stat:stress":       18,
			"core:stat:education":    math.Round(edu),
			"core:stat:credit_score": 650,
			"core:stat:reputation":   10,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})

	if startCashLocal > 0 && cc.HouseholdPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, person.ID, cc.Currency, startCashLocal, "launch:family_wealth", true); err != nil {
			return 0, fmt.Errorf("fund starting wealth: %w", err)
		}
	}

	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	if err := kernel.SetComponent(person, e.Components, modern.CompPerson, modern.PersonComponent{
		BirthTick:             ws.Clock.Tick - kernel.Tick(18*tpy),
		AgeYears:              18,
		CitizenshipCountryID:  countryID,
		ResidenceCountryID:    countryID,
		ResidenceCityID:       cityID,
		ResidencyMonths:       216,
		TaxResidencyCountryID: countryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		Mode:                  mode,
		StartingWealthTier:    wealthTier,
		AutoPilotGuardrails:   opts.AutoPilotGuardrails,
	}); err != nil {
		return 0, err
	}
	if err := kernel.SetComponent(person, e.Components, modern.CompCareer, modern.CareerComponent{}); err != nil {
		return 0, err
	}

	ws.ActiveActorID = person.ID
	if err := e.spawnParallelPeersAndContacts(person.ID, cityID, countryID); err != nil {
		return 0, err
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		return 0, err
	}
	return person.ID, nil
}

func (e *Engine) spawnParallelPeersAndContacts(playerID, homeCityID, homeCountryID kernel.EntityID) error {
	ws := e.State
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	peerRNG := kernel.SplitRNG(ws.Seed, "parallel_peers", playerID, ws.Clock.Tick)
	cityIDs := ws.Entities.ByKind(kernel.KindCity)
	if len(cityIDs) == 0 {
		return nil
	}

	// Spawn 3 Age-18 Branching Timelines Peers across distinct global cities with distinct autonomous traits.
	peerTraits := [][]string{
		{"ambitious", "risk_taker"},
		{"frugal", "loyal"},
		{"connected", "ambitious"},
	}
	for i := 0; i < 3; i++ {
		pCityID := cityIDs[(i*3+peerRNG.IntN(len(cityIDs)))%len(cityIDs)]
		pCityEnt := ws.Entities.Get(pCityID)
		pCity, okCi, _ := kernel.GetComponent[modern.CityComponent](pCityEnt, e.Components, modern.CompCity)
		if !okCi {
			continue
		}
		pCtryEnt := ws.Entities.Get(pCity.CountryID)
		pCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](pCtryEnt, e.Components, modern.CompCountry)
		if !okCC {
			continue
		}
		peer := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: fmt.Sprintf("modern:peer:%d", i+1),
			NameRef: kernel.NewTextRef("modern.person.peer", map[string]kernel.ParamValue{
				"Num":  kernel.IntParam(int64(i + 1)),
				"City": kernel.EntityParam(pCityID),
			}),
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":       85,
				"core:stat:stress":       18,
				"core:stat:education":    45 + float64(i*10),
				"core:stat:credit_score": 660,
				"core:stat:reputation":   12,
			},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		wealth := statsdb.SampleStartingWealth(peerRNG, pCity.MedianFormalWage, pCC.WealthGini)
		if wealth.Amount > 0 && pCC.HouseholdPoolID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, pCC.HouseholdPoolID, peer.ID, pCC.Currency, wealth.Amount, "peer:init_wealth", true)
		}
		if err := kernel.SetComponent(peer, e.Components, modern.CompPerson, modern.PersonComponent{
			BirthTick:             ws.Clock.Tick - kernel.Tick(18*tpy),
			AgeYears:              18,
			CitizenshipCountryID:  pCity.CountryID,
			ResidenceCountryID:    pCity.CountryID,
			ResidenceCityID:       pCityID,
			ResidencyMonths:       216,
			TaxResidencyCountryID: pCity.CountryID,
			LifestyleTier:         modern.LifestyleModest,
			BandwidthCap:          100,
			IsPeer:                true,
			Traits:                peerTraits[i],
		}); err != nil {
			return err
		}
		ws.Graph.Add(kernel.Relation{
			From: playerID, To: peer.ID, Kind: kernel.RelPeer,
			Symmetric: true, Strength: 55, CreatedAt: ws.Clock.Tick,
		})
	}

	// Spawn 2 local social contacts (1 Mentor + 1 Friend) for immediate Give-side social depth.
	contactSpecs := []struct {
		kind   string
		traits []string
		age    int
	}{
		{kernel.RelMentor, []string{"connected"}, 42},
		{kernel.RelFriend, []string{"loyal"}, 19},
	}
	for i, cs := range contactSpecs {
		c := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: fmt.Sprintf("modern:contact:%d", i+1),
			NameRef: kernel.NewTextRef("modern.person.contact", map[string]kernel.ParamValue{
				"Num":  kernel.IntParam(int64(i + 1)),
				"City": kernel.EntityParam(homeCityID),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 82, "core:stat:stress": 20, "core:stat:education": 60},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		_ = kernel.SetComponent(c, e.Components, modern.CompPerson, modern.PersonComponent{
			BirthTick:             ws.Clock.Tick - kernel.Tick(cs.age*int(tpy)),
			AgeYears:              cs.age,
			CitizenshipCountryID:  homeCountryID,
			ResidenceCountryID:    homeCountryID,
			ResidenceCityID:       homeCityID,
			TaxResidencyCountryID: homeCountryID,
			LifestyleTier:         modern.LifestyleModest,
			BandwidthCap:          100,
			Traits:                cs.traits,
		})
		ws.Graph.Add(kernel.Relation{
			From: playerID, To: c.ID, Kind: cs.kind,
			Strength: 55, CreatedAt: ws.Clock.Tick,
		})
	}
	return nil
}

func (e *Engine) pickLaunchLocation(rng *kernel.RNG, mode, iso3Override, cityDefOverride string) (kernel.EntityID, kernel.EntityID, error) {
	ws := e.State
	countryIDs := ws.Entities.ByKind(kernel.KindCountry)
	cityIDs := ws.Entities.ByKind(kernel.KindCity)
	if len(countryIDs) == 0 || len(cityIDs) == 0 {
		return 0, 0, fmt.Errorf("sim: no countries/cities initialized")
	}

	// Custom Sandbox explicit city override.
	if mode == modern.LaunchModeCustomSandbox && cityDefOverride != "" {
		for _, cid := range cityIDs {
			ent := ws.Entities.Get(cid)
			if ent != nil && ent.DefID == cityDefOverride {
				ci, ok, _ := kernel.GetComponent[modern.CityComponent](ent, e.Components, modern.CompCity)
				if ok {
					return ci.CountryID, cid, nil
				}
			}
		}
	}

	var chosenCountry kernel.EntityID
	if mode == modern.LaunchModeCustomSandbox && iso3Override != "" {
		for _, cid := range countryIDs {
			ent := ws.Entities.Get(cid)
			cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry)
			if ok && cc.ISO3 == iso3Override {
				chosenCountry = cid
				break
			}
		}
	}

	// True Random Birth: exact uint64 Vose Alias Table weighted by annual_births.
	if chosenCountry == 0 {
		weights := make([]uint64, 0, len(countryIDs))
		for _, cid := range countryIDs {
			cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), e.Components, modern.CompCountry)
			w := uint64(1)
			if ok && cc.AnnualBirths > 0 {
				w = uint64(cc.AnnualBirths)
			}
			weights = append(weights, w)
		}
		tbl, err := statsdb.NewAliasTable(weights)
		if err != nil {
			return 0, 0, fmt.Errorf("build birth alias table: %w", err)
		}
		chosenCountry = countryIDs[tbl.Sample(rng)]
	}

	// Pick city inside chosenCountry weighted by population via Vose Alias Table.
	matchingCities := make([]kernel.EntityID, 0, 2)
	cityWeights := make([]uint64, 0, 2)
	for _, cityID := range cityIDs {
		ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), e.Components, modern.CompCity)
		if ok && ci.CountryID == chosenCountry {
			matchingCities = append(matchingCities, cityID)
			w := uint64(1)
			if ci.Population > 0 {
				w = uint64(ci.Population)
			}
			cityWeights = append(cityWeights, w)
		}
	}
	if len(matchingCities) == 0 {
		return chosenCountry, cityIDs[0], nil
	}
	cityTbl, err := statsdb.NewAliasTable(cityWeights)
	if err != nil {
		return chosenCountry, matchingCities[0], nil
	}
	return chosenCountry, matchingCities[cityTbl.Sample(rng)], nil
}

// NetWorthUSD computes total deterministic USD minor-unit net worth for actorID
// (all liquid currencies + equity holdings + sovereign bonds + properties - active arrears).
func (e *Engine) NetWorthUSD(actorID kernel.EntityID) kernel.Amount {
	ws := e.State
	ccys := make([]kernel.ResourceID, 0, len(ws.Ledger.FXRates))
	for ccy := range ws.Ledger.FXRates {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)

	toUSD := func(amt kernel.Amount, ccy kernel.ResourceID) kernel.Amount {
		fx := ws.Ledger.FXRates[ccy]
		if fx <= 0 {
			fx = 1.0
		}
		return kernel.Amount(math.Round(float64(amt) / fx))
	}

	var total kernel.Amount
	if actor := ws.Entities.Get(actorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok && pc.OffshoreBalanceUSD > 0 {
			if s, err := kernel.SafeAdd(total, pc.OffshoreBalanceUSD); err == nil {
				total = s
			}
		}
	}
	for _, ccy := range ccys {
		if bal := ws.Ledger.Balance(actorID, ccy); bal != 0 {
			if s, err := kernel.SafeAdd(total, toUSD(bal, ccy)); err == nil {
				total = s
			}
		}
	}
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindMarket:
			mc, ok, _ := kernel.GetComponent[modern.MarketComponent](target, e.Components, modern.CompMarket)
			if !ok {
				continue
			}
			millis := int64(edge.Meta["qty_millis"])
			if millis <= 0 {
				millis = int64(edge.Meta["qty"]) * 1000
			}
			if val, err := kernel.MulDiv(mc.Price, millis, 1000); err == nil && val > 0 {
				if s, err := kernel.SafeAdd(total, toUSD(val, mc.Currency)); err == nil {
					total = s
				}
			}
		case kernel.KindItem:
			if bond, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](target, e.Components, modern.CompBond); ok && bond.Principal > 0 {
				if s, err := kernel.SafeAdd(total, toUSD(bond.Principal, bond.Currency)); err == nil {
					total = s
				}
			} else if item, ok, _ := kernel.GetComponent[modern.ItemComponent](target, e.Components, modern.CompItem); ok && item.PurchasePrice > 0 {
				resale := kernel.Amount(math.Round(float64(item.PurchasePrice) * item.Liquidity))
				if s, err := kernel.SafeAdd(total, toUSD(resale, item.Currency)); err == nil {
					total = s
				}
			}
		case kernel.KindProperty:
			if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](target, e.Components, modern.CompProperty); ok && prop.CurrentValue > 0 {
				if s, err := kernel.SafeAdd(total, toUSD(prop.CurrentValue, prop.Currency)); err == nil {
					total = s
				}
			}
		case kernel.KindBusiness:
			if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](target, e.Components, modern.CompFirm); ok {
				eq := business.ComputeEquityValue(fc, ws.Ledger.Balance(target.ID, fc.Currency))
				if eq > 0 {
					if s, err := kernel.SafeAdd(total, toUSD(eq, fc.Currency)); err == nil {
						total = s
					}
				}
			}
		default:
		}
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actorID && c.ArrearsAmount > 0 {
			if s, err := kernel.SafeSub(total, toUSD(c.ArrearsAmount, c.Resource)); err == nil {
				total = s
			}
		}
	}
	return total
}
