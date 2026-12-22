package sim

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
	"birthseed/packs"
)

// domesticIndexTickerForISO returns the canonical broad domestic equity index ticker per country (v2.18.0 H2).
func domesticIndexTickerForISO(iso3 string) string {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "USA":
		return "US1000"
	case "DEU":
		return "DAX"
	case "JPN":
		return "NKY"
	case "GBR":
		return "FTSE"
	case "IND":
		return "NIFTY"
	case "BRA":
		return "BVSP"
	case "KOR":
		return "KOSPI"
	case "FRA":
		return "CAC"
	case "CAN":
		return "TSX"
	case "AUS":
		return "ASX"
	case "RUS":
		return "MOEX"
	case "CHN":
		return "SSE"
	case "SGP":
		return "STI"
	case "TUR":
		return "BIST"
	case "NGA":
		return "NGX"
	case "CHE":
		return "SMI"
	case "NLD":
		return "AEX"
	case "ESP":
		return "IBEX"
	case "ITA":
		return "FTMIB"
	case "MEX":
		return "IPC"
	case "ZAF":
		return "JSE"
	case "SAU":
		return "TASI"
	case "IDN":
		return "JKSE"
	case "SWE":
		return "OMXS"
	case "POL":
		return "WIG"
	case "PAK":
		return "KSE"
	default:
		u := strings.ToUpper(strings.TrimSpace(iso3))
		if len(u) > 3 {
			u = u[:3]
		}
		return u + "IDX"
	}
}

func mncTickerFromID(mncID string) string {
	raw := strings.TrimPrefix(mncID, "mnc:")
	parts := strings.Split(raw, "_")
	var b strings.Builder
	for _, part := range parts {
		if len(part) > 0 {
			b.WriteByte(part[0])
		}
		if b.Len() >= 4 {
			break
		}
	}
	if b.Len() < 4 {
		clean := strings.ReplaceAll(raw, "_", "")
		for i := 0; i < len(clean) && b.Len() < 4; i++ {
			b.WriteByte(clean[i])
		}
	}
	return strings.ToUpper(b.String())
}

// seedAllExpandedMarkets seeds v2.18.0 global benchmarks plus per-country Domestic ETFs, REITs, and Listed MNC Stocks
// after initial character/family bootstrap so existing deterministic EntityIDs stay invariant.
func (e *Engine) seedAllExpandedMarkets() error {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	if err := seedV2180GlobalMarkets(ws, e.Components, e.Bundle); err != nil {
		return err
	}
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cc, okCC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !okCC || cc.ISO3 == "" {
			continue
		}
		fx := 1.0
		if ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
			fx = ws.Ledger.FXRates[cc.Currency]
		}
		if err := seedCountryExpandedMarkets(ws, e.Components, e.Bundle, cid, cc.ISO3, cc.Currency, fx); err != nil {
			return err
		}
	}
	return nil
}

// seedV2180GlobalMarkets seeds the v2.18.0 global Balanced 60/40, Target-Date Glidepath, and Global REIT funds
// on new worlds without mutating EntityCount of legacy v1.0.0/v2.0.0 golden saves.
func seedV2180GlobalMarkets(ws *kernel.WorldState, comps *kernel.ComponentRegistry, bundle *packs.LoadedBundle) error {
	if ws == nil || ws.Entities == nil || comps == nil {
		return nil
	}
	if bundle != nil && bundle.RulesetDef != nil && !bundle.RulesetDef.InheritModern2026 {
		return nil
	}
	v2180GlobalSpecs := []globalBenchmarkSpec{
		{SectorID: "etf_balanced_6040", Ticker: "BAL60", AssetClass: modern.AssetClassBalancedFund, Currency: kernel.ReserveCurrency, BasePrice: 10_000, Volatility: 0.020, DivYield: 0.028, Beta: 0.62, RateSensitivity: 1.80, InflationPassthrough: 0.45, DepthUSD: 350_000_000_000},
		{SectorID: "etf_target_date_2050", Ticker: "TDF50", AssetClass: modern.AssetClassTargetDate, Currency: kernel.ReserveCurrency, BasePrice: 11_000, Volatility: 0.026, DivYield: 0.024, Beta: 0.78, RateSensitivity: 1.60, InflationPassthrough: 0.52, DepthUSD: 300_000_000_000},
		{SectorID: "reit_global", Ticker: "REIT", AssetClass: modern.AssetClassREIT, Currency: kernel.ReserveCurrency, BasePrice: 8_500, Volatility: 0.030, DivYield: 0.062, Beta: 0.80, RateSensitivity: 2.40, InflationPassthrough: 0.72, DepthUSD: 250_000_000_000},
	}
	existing := make(map[string]bool)
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		if mEnt := ws.Entities.Get(mid); mEnt != nil && mEnt.DefID != "" {
			existing[mEnt.DefID] = true
		}
	}
	for _, sp := range v2180GlobalSpecs {
		defID := "modern:market:global:" + sp.SectorID
		if existing[defID] {
			continue
		}
		qDiv := kernel.Amount(math.Round(float64(sp.BasePrice) * sp.DivYield / 4.0))
		mEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindMarket,
			DefID:     defID,
			NameRef:   kernel.NewTextRef("modern.sector."+sp.SectorID, nil),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		if err := kernel.SetComponent(mEnt, comps, modern.CompMarket, modern.MarketComponent{
			SectorID:             sp.SectorID,
			CountryID:            0,
			Currency:             sp.Currency,
			Ticker:               sp.Ticker,
			AssetClass:           sp.AssetClass,
			Price:                sp.BasePrice,
			PrevPrice:            sp.BasePrice,
			QuarterlyDividend:    qDiv,
			MarketDepthUSD:       sp.DepthUSD,
			History:              []kernel.Amount{sp.BasePrice},
			Beta:                 sp.Beta,
			RateSensitivity:      sp.RateSensitivity,
			InflationPassthrough: sp.InflationPassthrough,
			Volatility:           sp.Volatility,
			DividendYieldBase:    sp.DivYield,
		}); err != nil {
			return err
		}
	}
	return nil
}

// seedCountryExpandedMarkets seeds per-country Broad Domestic Index ETFs, Domestic REITs (70-90% payout),
// and publicly listed Blue-Chip / MNC Stocks derived from mncs.yaml (v2.18.0 H2).
func seedCountryExpandedMarkets(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	bundle *packs.LoadedBundle,
	countryID kernel.EntityID,
	iso3 string,
	ccy kernel.ResourceID,
	fx float64,
) error {
	if ws == nil || comps == nil || countryID == 0 {
		return nil
	}
	if fx <= 0 {
		fx = 1.0
	}
	existing := make(map[string]bool)
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		if mEnt := ws.Entities.Get(mid); mEnt != nil && mEnt.DefID != "" {
			existing[mEnt.DefID] = true
		}
	}

	// 1. Per-Country Broad Domestic Index ETF (DAX, NKY, FTSE, NIFTY, BVSP, KOSPI, CAC, TSX, ASX, MOEX, SSE, etc.)
	etfDefID := fmt.Sprintf("modern:market:%s:domestic_etf", iso3)
	if !existing[etfDefID] {
		ticker := domesticIndexTickerForISO(iso3)
		px := kernel.Amount(math.Round(10_000.0 * fx))
		if px < 100 {
			px = 100
		}
		divYield := 0.024
		qDiv := kernel.Amount(math.Round(float64(px) * divYield / 4.0))
		mEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindMarket,
			DefID: etfDefID,
			NameRef: kernel.NewTextRef("modern.market.domestic_etf_name", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(countryID),
				"Ticker":  kernel.StrParam(ticker),
			}),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		if err := kernel.SetComponent(mEnt, comps, modern.CompMarket, modern.MarketComponent{
			SectorID:             "etf_domestic",
			CountryID:            countryID,
			Currency:             ccy,
			Ticker:               ticker,
			AssetClass:           modern.AssetClassIndexETF,
			Price:                px,
			PrevPrice:            px,
			QuarterlyDividend:    qDiv,
			MarketDepthUSD:       200_000_000_000,
			History:              []kernel.Amount{px},
			RateSensitivity:      1.40,
			InflationPassthrough: 0.62,
			Beta:                 1.00,
			Volatility:           0.036,
			DividendYieldBase:    divYield,
		}); err != nil {
			return err
		}
	}

	// 2. Domestic REIT (coupled to regional property/rent indices & policy rates, 70-90% mandatory payout)
	reitDefID := fmt.Sprintf("modern:market:%s:reit", iso3)
	if !existing[reitDefID] {
		ticker := iso3 + "REIT"
		px := kernel.Amount(math.Round(6_500.0 * fx))
		if px < 100 {
			px = 100
		}
		divYield := 0.064 // reflects 80% mandatory REIT payout ratio
		qDiv := kernel.Amount(math.Round(float64(px) * divYield / 4.0))
		mEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindMarket,
			DefID: reitDefID,
			NameRef: kernel.NewTextRef("modern.market.reit_name", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(countryID),
				"Ticker":  kernel.StrParam(ticker),
			}),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		if err := kernel.SetComponent(mEnt, comps, modern.CompMarket, modern.MarketComponent{
			SectorID:             "reit_domestic",
			CountryID:            countryID,
			Currency:             ccy,
			Ticker:               ticker,
			AssetClass:           modern.AssetClassREIT,
			Price:                px,
			PrevPrice:            px,
			QuarterlyDividend:    qDiv,
			MarketDepthUSD:       80_000_000_000,
			History:              []kernel.Amount{px},
			RateSensitivity:      2.50,
			InflationPassthrough: 0.72,
			Beta:                 0.82,
			Volatility:           0.030,
			DividendYieldBase:    divYield,
		}); err != nil {
			return err
		}
	}

	// 3. Individual Listed Blue-Chip / MNC Stocks derived from mncs.yaml (up to 3 national bellwethers per promoted country)
	if bundle != nil {
		seededMNCs := 0
		for _, mnc := range bundle.MNCList() {
			if !strings.EqualFold(mnc.HQISO3, iso3) {
				continue
			}
			if seededMNCs >= 3 {
				break
			}
			defID := fmt.Sprintf("modern:market:stock:%s", strings.TrimPrefix(mnc.ID, "mnc:"))
			if existing[defID] {
				seededMNCs++
				continue
			}
			secVol, secDiv := modern.DefaultSectorVolAndDiv(mnc.SectorID)
			baseUSD := 14_000.0
			if sec, okSec := bundle.Sectors[mnc.SectorID]; okSec && sec.BasePriceUSD > 0 {
				baseUSD = float64(sec.BasePriceUSD) * 1.15
				if sec.Volatility > 0 {
					secVol = sec.Volatility
				}
				if sec.DividendYield > 0 {
					secDiv = sec.DividendYield
				}
			}
			px := kernel.Amount(math.Round(baseUSD * fx))
			if px < 100 {
				px = 100
			}
			qDiv := kernel.Amount(math.Round(float64(px) * secDiv / 4.0))
			ticker := mncTickerFromID(mnc.ID)
			mEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindMarket,
				DefID:     defID,
				NameRef:   kernel.NewTextRef(mnc.NameKey, nil),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			if err := kernel.SetComponent(mEnt, comps, modern.CompMarket, modern.MarketComponent{
				SectorID:             mnc.SectorID,
				CountryID:            countryID,
				Currency:             ccy,
				Ticker:               ticker,
				AssetClass:           modern.AssetClassCompanyStock,
				Price:                px,
				PrevPrice:            px,
				QuarterlyDividend:    qDiv,
				MarketDepthUSD:       40_000_000_000,
				History:              []kernel.Amount{px},
				RateSensitivity:      1.55,
				InflationPassthrough: 0.60,
				Beta:                 1.15,
				Volatility:           secVol,
				DividendYieldBase:    secDiv,
			}); err != nil {
				return err
			}
			seededMNCs++
		}
	}
	return nil
}

// ensureNamedRoommateNPC spawns or links a persistent named Roommate NPC contact (kernel.RelRoommate)
// when the actor lives in HousingRoommates so shared-flat comedy & co-ownership interactions have a real person (v2.18.0 H4).
func ensureNamedRoommateNPC(ctx *kernel.TickContext, ws *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent) {
	if ws == nil || actor == nil {
		return
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelRoommate) {
		if other := ws.Entities.Get(edge.OtherEnd(actor.ID)); other != nil && other.Alive {
			return
		}
	}
	iso3 := "USA"
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, okCC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC && cc.ISO3 != "" {
			iso3 = cc.ISO3
		}
	}
	rng := kernel.SplitRNG(ws.Seed, "spawn_roommate_v2180", actor.ID, ws.Clock.Tick)
	ident := statsdb.GenerateIdentity(rng, iso3)
	rmAge := max(18, pc.AgeYears+rng.IntN(5)-2)
	rmEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       84,
			"core:stat:stress":       24,
			"core:stat:education":    55,
			"core:stat:reputation":   12,
			"core:stat:credit_score": 665,
		},
	})
	_ = kernel.SetComponent(rmEnt, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:           ident.FullNameEN,
		FullNameRU:           ident.FullNameRU,
		NationalityEN:        ident.NationalityEN,
		NationalityRU:        ident.NationalityRU,
		AgeYears:             rmAge,
		BirthTick:            ws.Clock.Tick - kernel.Tick(rmAge*12),
		CitizenshipCountryID: pc.ResidenceCountryID,
		ResidenceCountryID:   pc.ResidenceCountryID,
		ResidenceCityID:      pc.ResidenceCityID,
		HousingMode:          modern.HousingRoommates,
		LifestyleTier:        modern.LifestyleModest,
		BandwidthCap:         100,
	})
	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        rmEnt.ID,
		Kind:      kernel.RelRoommate,
		Strength:  48,
		Symmetric: true,
		CreatedAt: ws.Clock.Tick,
	})
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.roommate_moved_in", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(rmEnt.ID),
	}), nil)
}

// resolveHistoricalHousingPrivatization converts a state/danwei apartment into private residential equity (v2.18.0 H4).
func (e *Engine) resolveHistoricalHousingPrivatization(ctx *kernel.TickContext, storyletID, choiceID string) {
	if choiceID != "claim_privatized_flat" {
		return
	}
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	// Subsidized buyout fee: nominal 0.15x wage for USSR voucher, 2.5x wage for China danwei buyout (capped at available cash).
	buyoutFee := scaledWage / 6
	if storyletID == "v2180_housing_privatization_china_1998" {
		buyoutFee = scaledWage * 2
	}
	avail := ws.Ledger.Balance(actor.ID, cc.Currency)
	if buyoutFee > avail {
		buyoutFee = avail
	}
	if buyoutFee > 0 && cc.TreasuryID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.TreasuryID, cc.Currency, buyoutFee, "housing:privatization_buyout", false)
	}
	mktVal := modern.ComputeSelfBuildTargetValue(scaledWage, city.SettlementTier, city.PropertyIndex)
	if mktVal < 100_000 {
		mktVal = 100_000
	}
	propEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindProperty,
		DefID:     "modern:property:privatized_flat",
		NameRef:   kernel.NewTextRef("modern.property.privatized_flat_name", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, modern.PropertyComponent{
		CityID:                pc.ResidenceCityID,
		Currency:              cc.Currency,
		PurchasePrice:         buyoutFee,
		CurrentValue:          mktVal,
		IsPrimary:             true,
		UseMode:               modern.PropUsePrimary,
		PropertyClass:         modern.PropClassResidential,
		PropertyTier:          modern.Tier1BR,
		BaselinePropertyIndex: city.PropertyIndex,
		BaselineCPIIndex:      cc.CPIIndex,
		Condition:             72.0,
		AcquiredTick:          ws.Clock.Tick,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	pc.HousingMode = modern.HousingOwnedPrimary
	pc.HousingTier = modern.Tier1BR
	pc.ShelterStage = ""
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID:       fmt.Sprintf("priv_flat_%d", ws.Clock.Tick),
		Kind:     modern.AnchorKindFamily,
		Tick:     ws.Clock.Tick,
		AgeYears: pc.AgeYears,
		CityID:   pc.ResidenceCityID,
		Tag:      "privatized_flat",
		Weight:   9,
	})
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	ctx.RecordChronicle("housing", kernel.NewTextRef("modern.chron.housing_privatized", map[string]kernel.ParamValue{
		"City":  kernel.EntityParam(pc.ResidenceCityID),
		"Value": kernel.MoneyValParam(mktVal, cc.Currency),
	}), nil)
}
