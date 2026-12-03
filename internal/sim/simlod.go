package sim

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
	"worldline/internal/storage"
	"worldline/internal/systems/macro"
	"worldline/internal/systems/simlod"
)

// CmdPromoteAndRelocate atomically promotes a SimLOD cohort country/city to full SFC simulation
// (if not already active) and relocates the active protagonist there.
const CmdPromoteAndRelocate = "promote_and_relocate"

// GlobalCityRow projects one of the 1,080+ global cities for TUI search and promotion preview.
type GlobalCityRow struct {
	CityID           string
	CountryISO3      string
	CountryName      string
	CityName         string
	Region           string
	CurrencyCode     string
	CurrencySymbol   string
	Population       int64
	MedianFormalWage kernel.Amount
	COLMult          float64
	GDPGrowth        float64
	Inflation        float64
	Promoted         bool
	EntityID         kernel.EntityID
}

// SimLODSummary summarizes active vs statistical cohort scale across Earth.
type SimLODSummary struct {
	TotalCountries  int
	ActiveCountries int
	TotalCities     int
	ActiveCities    int
	CohortCountries int
	CohortCities    int
}

func (e *Engine) registerSimLODCommands() {
	e.RegisterCommand(CmdPromoteAndRelocate, &promoteAndRelocateHandler{eng: e})
}

// InitSimLODDefault initializes the full 180-country / 1,080-city SimLOD statistical cohort pool
// from the curated offline World Bank / BIS / GeoNames baseline dataset.
func (e *Engine) InitSimLODDefault() error {
	countries, cities, _, _ := storage.DefaultFullEarthDataset()
	return e.InitSimLODFromDataset(countries, cities)
}

// InitSimLODFromStore initializes SimLOD directly from an immutable read-only worlddata.sqlite store.
func (e *Engine) InitSimLODFromStore(ctx context.Context, store *storage.WorldDataStore) error {
	countries, err := store.ListCountries(ctx)
	if err != nil {
		return fmt.Errorf("load worlddata countries: %w", err)
	}
	cities, err := store.ListCities(ctx, 0)
	if err != nil {
		return fmt.Errorf("load worlddata cities: %w", err)
	}
	return e.InitSimLODFromDataset(countries, cities)
}

// InitSimLODFromDataset attaches or replaces the canonical SimLOD pool entity and binds any already-active SFC entities.
func (e *Engine) InitSimLODFromDataset(countries []storage.WorldCountryRecord, cities []storage.WorldCityRecord) error {
	ws := e.State

	activeCountryByISO := make(map[string]kernel.EntityID)
	for _, id := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(id)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry); ok {
			activeCountryByISO[cc.ISO3] = id
		}
	}
	activeCityByDef := make(map[string]kernel.EntityID)
	for _, id := range ws.Entities.ByKind(kernel.KindCity) {
		ent := ws.Entities.Get(id)
		if ent != nil && ent.Alive {
			activeCityByDef[ent.DefID] = id
		}
	}

	lodCountries := make([]modern.SimLODCountry, 0, len(countries))
	for _, c := range countries {
		entID := activeCountryByISO[c.ISO3]
		lodCountries = append(lodCountries, modern.SimLODCountry{
			ISO3:                c.ISO3,
			NameEN:              c.NameEN,
			NameRU:              c.NameRU,
			Region:              c.Region,
			CurrencyCode:        c.CurrencyCode,
			CurrencySymbol:      c.CurrencySymbol,
			BaseFX:              c.BaseFX,
			FXRate:              c.BaseFX,
			Population:          c.Population,
			AnnualBirths:        c.AnnualBirths,
			GDPPerCapitaUSD:     c.GDPPerCapitaUSD,
			PotentialGDP:        c.PotentialGDP,
			GDPGrowth:           c.InitGDPGrowth,
			Inflation:           c.InitInflation,
			PolicyRate:          c.InitPolicyRate,
			Unemployment:        c.InitUnemployment,
			Stability:           c.InitStability,
			CPIIndex:            1.0,
			LifeExpectancy:      c.LifeExpectancy,
			IncomeGini:          c.IncomeGini,
			WealthGini:          c.WealthGini,
			IncomeTaxRate:       c.IncomeTaxRate,
			CapGainsTaxRate:     c.CapGainsTaxRate,
			InheritanceTaxRate:  c.InheritanceTaxRate,
			TZOffset:            c.TZOffset,
			RegimeType:          c.RegimeType,
			PrimaryEnrollRate:   c.PrimaryEnrollRate,
			SecondaryEnrollRate: c.SecondaryEnrollRate,
			TertiaryEnrollRate:  c.TertiaryEnrollRate,
			ChildLabourRate:     c.ChildLabourRate,
			Promoted:            entID != 0,
			EntityID:            entID,
		})
	}

	lodCities := make([]modern.SimLODCity, 0, len(cities))
	for _, ci := range cities {
		entID := activeCityByDef[ci.ID]
		lodCities = append(lodCities, modern.SimLODCity{
			ID:               ci.ID,
			CountryISO3:      ci.CountryISO3,
			NameEN:           ci.NameEN,
			NameRU:           ci.NameRU,
			Population:       ci.Population,
			TZOffset:         ci.TZOffset,
			MedianFormalWage: kernel.Amount(ci.MedianFormalWage),
			CostOfLivingMult: ci.CostOfLivingMult,
			PropertyIndex:    ci.PropertyIndex,
			RentIndex:        ci.RentIndex,
			MonthlyDepthUSD:  kernel.Amount(ci.MonthlyDepthUSD),
			IsCapital:        ci.IsCapital,
			Promoted:         entID != 0,
			EntityID:         entID,
		})
	}

	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		poolEnt = ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPool,
			DefID:     simlod.PoolDefID,
			NameRef:   kernel.NewTextRef("modern.pool.simlod", nil),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
	}
	return kernel.SetComponent(poolEnt, e.Components, modern.CompSimLOD, modern.SimLODComponent{
		Countries: lodCountries,
		Cities:    lodCities,
	})
}

func (e *Engine) findSimLODPool() *kernel.Entity {
	for _, id := range e.State.Entities.ByKind(kernel.KindPool) {
		ent := e.State.Entities.Get(id)
		if ent != nil && ent.Alive && ent.DefID == simlod.PoolDefID {
			return ent
		}
	}
	return nil
}

// QuerySimLODSummary returns counts of active SFC vs lightweight statistical cohort countries & cities.
func (e *Engine) QuerySimLODSummary() SimLODSummary {
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return SimLODSummary{}
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if !ok {
		return SimLODSummary{}
	}
	var sum SimLODSummary
	sum.TotalCountries = len(comp.Countries)
	sum.TotalCities = len(comp.Cities)
	for _, c := range comp.Countries {
		if c.Promoted {
			sum.ActiveCountries++
		} else {
			sum.CohortCountries++
		}
	}
	for _, ci := range comp.Cities {
		if ci.Promoted {
			sum.ActiveCities++
		} else {
			sum.CohortCities++
		}
	}
	return sum
}

// SearchGlobalCities searches all 1,080+ global SimLOD cities in English or Russian (matching city, country, or ISO3).
func (e *Engine) SearchGlobalCities(lang, query string, limit int) []GlobalCityRow {
	if limit <= 0 {
		limit = 20
	}
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return nil
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if !ok {
		return nil
	}
	byISO := make(map[string]modern.SimLODCountry, len(comp.Countries))
	for _, c := range comp.Countries {
		byISO[c.ISO3] = c
	}
	q := strings.TrimSpace(strings.ToLower(query))
	out := make([]GlobalCityRow, 0, limit)
	for _, ci := range comp.Cities {
		c, hasC := byISO[ci.CountryISO3]
		if !hasC {
			continue
		}
		if q != "" {
			if !strings.Contains(strings.ToLower(ci.NameEN), q) &&
				!strings.Contains(strings.ToLower(ci.NameRU), q) &&
				!strings.Contains(strings.ToLower(c.NameEN), q) &&
				!strings.Contains(strings.ToLower(c.NameRU), q) &&
				!strings.Contains(strings.ToLower(c.ISO3), q) {
				continue
			}
		}
		cityName, countryName := ci.NameEN, c.NameEN
		if lang == "ru" {
			cityName, countryName = ci.NameRU, c.NameRU
		}
		out = append(out, GlobalCityRow{
			CityID:           ci.ID,
			CountryISO3:      c.ISO3,
			CountryName:      countryName,
			CityName:         cityName,
			Region:           c.Region,
			CurrencyCode:     c.CurrencyCode,
			CurrencySymbol:   c.CurrencySymbol,
			Population:       ci.Population,
			MedianFormalWage: ci.MedianFormalWage,
			COLMult:          ci.CostOfLivingMult,
			GDPGrowth:        c.GDPGrowth,
			Inflation:        c.Inflation,
			Promoted:         ci.Promoted,
			EntityID:         ci.EntityID,
		})
		if len(out) >= limit {
			break
		}
	}
	return out
}

// PromoteCountryToActive atomically upgrades a SimLOD cohort country and its cities into full Stock-Flow Consistent
// entities (Country, Central Bank, Treasury, HouseholdPool, Currency, 6 Sector Equities, 6 AI Firms) with exact conservation.
func (e *Engine) PromoteCountryToActive(iso3 string) (kernel.EntityID, error) {
	iso3 = strings.ToUpper(strings.TrimSpace(iso3))
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return 0, fmt.Errorf("simlod pool not initialized")
	}
	comp, ok, err := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if err != nil || !ok {
		return 0, fmt.Errorf("missing simlod component")
	}

	cIdx := -1
	for i := range comp.Countries {
		if comp.Countries[i].ISO3 == iso3 {
			cIdx = i
			break
		}
	}
	if cIdx < 0 {
		return 0, fmt.Errorf("simlod country %q not found", iso3)
	}
	lc := &comp.Countries[cIdx]
	if lc.Promoted && lc.EntityID != 0 {
		return lc.EntityID, nil
	}

	ws := e.State
	resID := kernel.ResourceID(strings.ToLower(lc.CurrencyCode))
	fx := lc.FXRate
	if fx <= 0 {
		fx = math.Max(lc.BaseFX, 0.1)
	}
	if _, exists := ws.Ledger.Defs[resID]; !exists {
		ws.Ledger.Defs[resID] = kernel.ResourceDef{
			ID:     resID,
			Name:   lc.CurrencyCode,
			Symbol: lc.CurrencySymbol,
			Kind:   "currency",
			BaseFX: fx,
		}
		ws.Ledger.FXRates[resID] = fx
		ws.Ledger.FXFlows[resID] = &kernel.FXFlowState{}
	}

	cEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		DefID: "modern:country:" + strings.ToLower(lc.ISO3),
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(lc.NameEN),
			"ru": kernel.StrParam(lc.NameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth:    lc.GDPGrowth,
			macro.StatInflation:    lc.Inflation,
			macro.StatPolicyRate:   lc.PolicyRate,
			macro.StatUnemployment: lc.Unemployment,
			macro.StatStability:    lc.Stability,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	cbEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindBank, DefID: "modern:bank:" + lc.ISO3,
		NameRef:   kernel.NewTextRef("modern.pool.central_bank", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
		CreatedAt: ws.Clock.Tick, Alive: true,
	})
	trEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindTreasury, DefID: "modern:treasury:" + lc.ISO3,
		NameRef:   kernel.NewTextRef("modern.pool.treasury", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
		CreatedAt: ws.Clock.Tick, Alive: true,
	})
	hhEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPool, DefID: "modern:household:" + lc.ISO3,
		NameRef:   kernel.NewTextRef("modern.pool.household", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
		CreatedAt: ws.Clock.Tick, Alive: true,
	})

	if err := kernel.SetComponent(cEnt, e.Components, modern.CompCountry, modern.CountryComponent{
		ISO3:                lc.ISO3,
		Currency:            resID,
		PotentialGDP:        lc.PotentialGDP,
		TargetInflation:     clampFloat(lc.Inflation*0.6+0.02*0.4, 0.02, 0.08),
		NaturalUnemp:        clampFloat(lc.Unemployment, 0.03, 0.14),
		NeutralRate:         clampFloat(lc.PolicyRate, 0.02, 0.12),
		PrevPolicyRate:      lc.PolicyRate,
		CPIIndex:            math.Max(lc.CPIIndex, 1.0),
		IncomeTaxRate:       lc.IncomeTaxRate,
		CapGainsTaxRate:     lc.CapGainsTaxRate,
		InheritanceTaxRate:  lc.InheritanceTaxRate,
		ExitTaxThreshold:    200_000_000,
		LifeExpectancy:      lc.LifeExpectancy,
		IncomeGini:          lc.IncomeGini,
		WealthGini:          lc.WealthGini,
		AnnualBirths:        lc.AnnualBirths,
		TZOffset:            lc.TZOffset,
		CentralBankID:       cbEnt.ID,
		TreasuryID:          trEnt.ID,
		HouseholdPoolID:     hhEnt.ID,
		PrimaryEnrollRate:   lc.PrimaryEnrollRate,
		SecondaryEnrollRate: lc.SecondaryEnrollRate,
		TertiaryEnrollRate:  lc.TertiaryEnrollRate,
		ChildLabourRate:     lc.ChildLabourRate,
	}); err != nil {
		return 0, err
	}

	// Seed SFC domestic currency liquidity cleanly via conservation-tracked Mint.
	hhSeed := kernel.Amount(math.Round(100_000_000_000 * fx))
	if hhSeed <= 0 {
		hhSeed = 100_000_000_000
	}
	if err := ws.Ledger.Mint(ws.Clock.Tick, hhEnt.ID, resID, hhSeed, "simlod:hh_supply"); err != nil {
		return 0, err
	}
	if e.CapPoolID != 0 {
		if err := ws.Ledger.Mint(ws.Clock.Tick, e.CapPoolID, resID, hhSeed/2, "simlod:cap_pool"); err != nil {
			return 0, err
		}
	}
	if err := ws.Ledger.Mint(ws.Clock.Tick, trEnt.ID, resID, hhSeed/4, "simlod:treasury"); err != nil {
		return 0, err
	}

	// Promote all cohort cities belonging to this country.
	var promotedCityIDs []kernel.EntityID
	for i := range comp.Cities {
		ci := &comp.Cities[i]
		if ci.CountryISO3 != lc.ISO3 {
			continue
		}
		cityEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindCity,
			DefID: ci.ID,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(ci.NameEN),
				"ru": kernel.StrParam(ci.NameRU),
			}),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		if err := kernel.SetComponent(cityEnt, e.Components, modern.CompCity, modern.CityComponent{
			CountryID:        cEnt.ID,
			Population:       ci.Population,
			CostOfLivingMult: ci.CostOfLivingMult,
			MedianFormalWage: ci.MedianFormalWage,
			PropertyIndex:    ci.PropertyIndex,
			RentIndex:        ci.RentIndex,
			MonthlyDepthUSD:  ci.MonthlyDepthUSD,
		}); err != nil {
			return 0, err
		}
		ws.Graph.Add(kernel.Relation{From: cityEnt.ID, To: cEnt.ID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
		ci.Promoted = true
		ci.EntityID = cityEnt.ID
		promotedCityIDs = append(promotedCityIDs, cityEnt.ID)
	}

	// Spawn 6 sector equity markets + 6 autonomous AI firms in the capital/primary city.
	sectors := e.Bundle.SectorList()
	for idx, sec := range sectors {
		localPrice := kernel.Amount(math.Round(float64(sec.BasePriceUSD) * fx))
		if localPrice < 100 {
			localPrice = 100
		}
		qDiv := kernel.Amount(math.Round(float64(localPrice) * sec.DividendYield / 4.0))
		mEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindMarket,
			DefID: fmt.Sprintf("modern:market:%s:%s", lc.ISO3, sec.ID),
			NameRef: kernel.NewTextRef("modern.market.name", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(cEnt.ID),
				"Sector":  kernel.RefParam(kernel.NewTextRef(sec.NameKey, nil)),
			}),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		if err := kernel.SetComponent(mEnt, e.Components, modern.CompMarket, modern.MarketComponent{
			SectorID:             sec.ID,
			CountryID:            cEnt.ID,
			Currency:             resID,
			Price:                localPrice,
			PrevPrice:            localPrice,
			QuarterlyDividend:    qDiv,
			MarketDepthUSD:       sec.MarketDepthUSD,
			History:              []kernel.Amount{localPrice},
			RateSensitivity:      sec.RateSensitivity,
			InflationPassthrough: sec.InflationPassthrough,
			Beta:                 sec.Beta,
		}); err != nil {
			return 0, err
		}

		if len(promotedCityIDs) > 0 {
			primaryCityID := promotedCityIDs[0]
			cityComp, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(primaryCityID), e.Components, modern.CompCity)
			firmEnt := ws.Entities.Add(kernel.Entity{
				Kind:  kernel.KindFirm,
				DefID: fmt.Sprintf("modern:firm:%s:%s", lc.ISO3, sec.ID),
				NameRef: kernel.NewTextRef("modern.firm.name", map[string]kernel.ParamValue{
					"Sector": kernel.RefParam(kernel.NewTextRef(sec.NameKey, nil)),
					"Num":    kernel.IntParam(int64(100 + idx)),
					"City":   kernel.EntityParam(primaryCityID),
				}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			payroll := cityComp.MedianFormalWage * 12
			if payroll < 100_000 {
				payroll = 100_000
			}
			_ = kernel.SetComponent(firmEnt, e.Components, modern.CompFirm, modern.FirmComponent{
				CityID:         primaryCityID,
				SectorID:       sec.ID,
				Currency:       resID,
				Headcount:      12,
				MonthlyPayroll: payroll,
				MonthlyRevenue: payroll * 12 / 10,
				Productivity:   1.0,
			})
			ws.Graph.Add(kernel.Relation{From: firmEnt.ID, To: primaryCityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
			_ = ws.Ledger.Mint(ws.Clock.Tick, firmEnt.ID, resID, payroll*12, "simlod:firm_capital")
		}
	}

	lc.Promoted = true
	lc.EntityID = cEnt.ID
	if err := kernel.SetComponent(poolEnt, e.Components, modern.CompSimLOD, comp); err != nil {
		return 0, err
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		return 0, fmt.Errorf("simlod promotion conservation check: %w", err)
	}
	return cEnt.ID, nil
}

// --- Two-Phase Command: PromoteAndRelocate ---

type PromoteAndRelocatePayload struct {
	GlobalCityID string `json:"global_city_id"`
}

type promoteRelocPlan struct {
	GlobalCityID  string
	CountryISO3   string
	NeedsPromote  bool
	ActorID       kernel.EntityID
	MoveCostLocal kernel.Amount
	Currency      kernel.ResourceID
}

type promoteAndRelocateHandler struct{ eng *Engine }

func (h *promoteAndRelocateHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PromoteAndRelocatePayload
	if err := json.Unmarshal(payload, &p); err != nil || p.GlobalCityID == "" {
		return ActionPlan{}, fmt.Errorf("%w: invalid global_city_id", ErrInvalidCommand)
	}
	actor, _, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	poolEnt := h.eng.findSimLODPool()
	if poolEnt == nil {
		return ActionPlan{}, fmt.Errorf("%w: simlod pool unavailable", ErrInvalidCommand)
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, h.eng.Components, modern.CompSimLOD)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing simlod component", ErrInvalidCommand)
	}
	var targetCity *modern.SimLODCity
	for i := range comp.Cities {
		if comp.Cities[i].ID == p.GlobalCityID {
			targetCity = &comp.Cities[i]
			break
		}
	}
	if targetCity == nil {
		return ActionPlan{}, fmt.Errorf("%w: unknown global city %q", ErrInvalidCommand, p.GlobalCityID)
	}

	moveCost := city.MedianFormalWage
	if moveCost < 50_000 {
		moveCost = 50_000
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, moveCost) {
		return ActionPlan{}, fmt.Errorf("%w: insufficient funds for international relocation", ErrInvalidCommand)
	}

	sym := h.eng.currencySymbol(cc.Currency)
	tierAfter := "Active SFC"
	if targetCity.Promoted {
		tierAfter = "Already Active"
	}
	return ActionPlan{
		CommandType: CmdPromoteAndRelocate,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.simlod", nil),
				Before: targetCity.CountryISO3,
				After:  targetCity.NameEN + " (" + tierAfter + ")",
				Delta:  "-" + FormatCompactMoney(moveCost, sym),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: promoteRelocPlan{
			GlobalCityID:  targetCity.ID,
			CountryISO3:   targetCity.CountryISO3,
			NeedsPromote:  !targetCity.Promoted,
			ActorID:       actor.ID,
			MoveCostLocal: moveCost,
			Currency:      cc.Currency,
		},
	}, nil
}

func (h *promoteAndRelocateHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(promoteRelocPlan)
	if !ok {
		return fmt.Errorf("%w: invalid promote_and_relocate plan", ErrInvalidCommand)
	}
	if p.NeedsPromote {
		cID, err := h.eng.PromoteCountryToActive(p.CountryISO3)
		if err != nil {
			return err
		}
		ctx.RecordChronicle("macro", kernel.NewTextRef("modern.chron.country_promoted", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(cID),
		}), nil)
	}

	// Resolve promoted KindCity entity ID.
	var targetCityEntID kernel.EntityID
	for _, cid := range ctx.State.Entities.ByKind(kernel.KindCity) {
		ent := ctx.State.Entities.Get(cid)
		if ent != nil && ent.DefID == p.GlobalCityID {
			targetCityEntID = cid
			break
		}
	}
	if targetCityEntID == 0 {
		return fmt.Errorf("%w: promoted city entity %q not found", ErrInvalidCommand, p.GlobalCityID)
	}

	// Execute standard relocation onto the promoted active city entity.
	raw, err := MarshalPayload(RelocatePayload{TargetCityID: targetCityEntID})
	if err != nil {
		return err
	}
	relocHandler := h.eng.handlers[CmdRelocate]
	relocPlan, err := relocHandler.Plan(ctx.State, raw)
	if err != nil {
		return err
	}
	return relocHandler.Execute(ctx, relocPlan)
}
