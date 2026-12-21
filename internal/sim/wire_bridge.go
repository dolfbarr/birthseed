package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/storage"
)

// LocaleCatalogWithMorphology returns a complete LocaleCatalogDTO including CLDR plurals and RU morphology.
func (e *Engine) LocaleCatalogWithMorphology(lang string) wire.LocaleCatalogDTO {
	if e == nil || e.Bundle == nil || e.Bundle.Catalog == nil {
		return wire.LocaleCatalogDTO{Lang: lang}
	}
	base := e.LocaleCatalog(lang)
	keys := e.Bundle.Catalog.Keys(lang)
	entries := make(map[string]wire.LocaleEntryDTO, len(keys))
	for _, k := range keys {
		ent := e.Bundle.Catalog.Bundles[lang][k]
		dto := wire.LocaleEntryDTO{
			Text:   ent.Text,
			Gender: ent.Gender,
			Prep:   ent.Prep,
			Cases:  ent.Cases,
		}
		if len(ent.Forms) > 0 {
			dto.Forms = make(map[string]string, len(ent.Forms))
			for cat, txt := range ent.Forms {
				dto.Forms[string(cat)] = txt
			}
		}
		entries[k] = dto
	}
	base.Entries = entries
	return base
}

// WireMoney formats a fixed-point Amount into a transport-safe MoneyDTO with optional display-currency conversion.
func (e *Engine) WireMoney(a kernel.Amount, ccy kernel.ResourceID) wire.MoneyDTO {
	if ccy == "" && e != nil && e.State != nil {
		ccy = e.State.ReserveCurrency()
	}
	if ccy == "" {
		ccy = kernel.ReserveCurrency
	}
	sym := "$"
	if e != nil {
		sym = e.currencySymbol(ccy)
	}
	dto := wire.NewMoneyDTO(a, ccy, sym)
	if e != nil && e.DisplayCurrency() != DisplayCurrencyLocal {
		dispCcy := kernel.ResourceID(e.DisplayCurrency())
		if dispCcy != ccy {
			conv, dispSym := e.ConvertForDisplay(a, ccy)
			disp := wire.NewMoneyDTO(conv, dispCcy, dispSym)
			dto.Display = &disp
		}
	}
	return dto
}

// WireCommandCatalog returns the sorted command registry metadata for dynamic GUI clients.
func (e *Engine) WireCommandCatalog() wire.CommandCatalogDTO {
	cmds := e.RegisteredCommands()
	out := make([]wire.CommandSchemaDTO, 0, len(cmds))
	for _, cmdType := range cmds {
		out = append(out, wire.CommandSchemaDTO{
			Type:     cmdType,
			Category: categorizeWireCommand(cmdType),
		})
	}
	return wire.CommandCatalogDTO{
		WireVersion: wire.WireVersion,
		Commands:    out,
	}
}

func categorizeWireCommand(cmdType string) string {
	switch {
	case strings.Contains(cmdType, "equity"), strings.Contains(cmdType, "bond"), strings.Contains(cmdType, "deposit"), strings.Contains(cmdType, "invest"), strings.Contains(cmdType, "loan"), strings.Contains(cmdType, "heloc"), strings.Contains(cmdType, "bankrupt"), strings.Contains(cmdType, "pension"), strings.Contains(cmdType, "retire"), strings.Contains(cmdType, "tax"), strings.Contains(cmdType, "remit"):
		return "finance"
	case strings.Contains(cmdType, "career"), strings.Contains(cmdType, "job"), strings.Contains(cmdType, "study"), strings.Contains(cmdType, "degree"), strings.Contains(cmdType, "uni"), strings.Contains(cmdType, "side_hustle"), strings.Contains(cmdType, "promotion"), strings.Contains(cmdType, "license"), strings.Contains(cmdType, "credential"):
		return "career_education"
	case strings.Contains(cmdType, "business"), strings.Contains(cmdType, "firm"), strings.Contains(cmdType, "ipo"), strings.Contains(cmdType, "vc"), strings.Contains(cmdType, "family_office"):
		return "business"
	case strings.Contains(cmdType, "housing"), strings.Contains(cmdType, "property"), strings.Contains(cmdType, "mortgage"), strings.Contains(cmdType, "relocate"), strings.Contains(cmdType, "visa"), strings.Contains(cmdType, "travel"):
		return "housing_mobility"
	case strings.Contains(cmdType, "health"), strings.Contains(cmdType, "therapy"), strings.Contains(cmdType, "wellness"), strings.Contains(cmdType, "habit"), strings.Contains(cmdType, "hobby"), strings.Contains(cmdType, "pet"), strings.Contains(cmdType, "lifestyle"):
		return "health_lifestyle"
	case strings.Contains(cmdType, "social"), strings.Contains(cmdType, "date"), strings.Contains(cmdType, "marry"), strings.Contains(cmdType, "divorce"), strings.Contains(cmdType, "child"), strings.Contains(cmdType, "family"), strings.Contains(cmdType, "heir"), strings.Contains(cmdType, "estate"), strings.Contains(cmdType, "secret"):
		return "social_family"
	case strings.Contains(cmdType, "crime"), strings.Contains(cmdType, "syndicate"), strings.Contains(cmdType, "civic"), strings.Contains(cmdType, "election"), strings.Contains(cmdType, "lobby"):
		return "civic_crime"
	default:
		return "core"
	}
}

// WireOverview maps Engine HUD and active character dossier into wire.OverviewDTO.
func (e *Engine) WireOverview(lang, timelineID string) wire.OverviewDTO {
	if e == nil || e.State == nil {
		return wire.OverviewDTO{TimelineID: timelineID}
	}
	ws := e.State
	hud := e.QueryHUD(lang, timelineID)
	resCur := ws.ReserveCurrency()
	out := wire.OverviewDTO{
		TimelineID:        timelineID,
		ActorID:           wire.NewEntityIDStr(ws.ActiveActorID),
		FullName:          hud.FullName,
		AgeYears:          hud.AgeYears,
		Alive:             hud.Alive,
		Tick:              ws.Clock.Tick,
		Date:              ws.Clock.FormatLang(ws.Clock.Tick, lang),
		Cadence:           ws.Clock.Cadence.String(),
		Focus:             string(ws.Focus),
		Currency:          hud.CashCurrency,
		ReserveCurrency:   resCur,
		CashLocal:         e.WireMoney(hud.CashLocal, hud.CashCurrency),
		NetWorthReserve:   e.WireMoney(hud.NetWorthUSD, resCur),
		MonthlyIncome:     e.WireMoney(0, hud.CashCurrency),
		MonthlyExpenses:   e.WireMoney(0, hud.CashCurrency),
		Health:            hud.Health,
		Stress:            hud.Stress,
		Education:         hud.Education,
		Reputation:        hud.Reputation,
		BandwidthUsed:     hud.BandwidthUsed,
		BandwidthTotal:    hud.BandwidthCap,
		IronmanMode:       ws.IronmanMode,
		PendingInterrupts: len(ws.PendingInterrupts),
		Opportunities:     len(ws.Opportunities),
	}
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		out.Happiness = math.Max(0, math.Min(100, 100.0-hud.Stress*0.65+hud.Health*0.15))
		out.SocialCapital = actor.BaseStats["modern:stat:social_capital"]
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			out.LifestyleTier = pc.LifestyleTier
			out.HousingMode = pc.HousingMode
			if pc.ResidenceCountryID != 0 {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					out.CountryName = e.RenderTextRef(lang, cEnt.NameRef)
					if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC {
						out.CountryISO3 = cc.ISO3
						out.Currency = cc.Currency
					}
				}
			}
			if pc.ResidenceCityID != 0 {
				if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
					out.CityDefID = ciEnt.DefID
					out.CityName = e.RenderTextRef(lang, ciEnt.NameRef)
				}
			}
		}
		if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.CareerDefID != "" {
			if cDef, okDef := e.Bundle.Careers[car.CareerDefID]; okDef {
				out.CareerTitle = e.RenderTextRef(lang, kernel.NewTextRef(cDef.NameKey, nil))
			} else {
				out.CareerTitle = car.CareerDefID
			}
		}
		cf := e.QueryCashflow(lang)
		out.MonthlyIncome = e.WireMoney(cf.TotalGrossInflow, cf.Currency)
		out.MonthlyExpenses = e.WireMoney(cf.TotalOutflow, cf.Currency)
	}
	if sc := e.QueryActiveScenario(lang); sc.Active {
		out.ScenarioID = sc.ScenarioID
		out.ScenarioStatus = sc.Status
		out.ScenarioMedal = sc.BestMedal
	}
	return out
}

// WireVitalStatus maps QueryVitalStatus into transport-safe wire.VitalStatusDTO.
func (e *Engine) WireVitalStatus(lang string) wire.VitalStatusDTO {
	if e == nil || e.State == nil {
		return wire.VitalStatusDTO{}
	}
	v := e.QueryVitalStatus(lang)
	ws := e.State
	alive := false
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		alive = actor.Alive
	}
	toContribs := func(drivers []VitalDriverView) []wire.VitalContributorDTO {
		out := make([]wire.VitalContributorDTO, 0, len(drivers))
		for _, d := range drivers {
			dir := "neutral"
			switch d.Severity {
			case "positive":
				dir = "positive"
			case "negative", "warning":
				dir = "negative"
			}
			out = append(out, wire.VitalContributorDTO{
				Label:     wire.LocalizedText{Key: d.DriverKey, Text: d.Label},
				Category:  d.Category,
				Delta:     d.Delta,
				Direction: dir,
			})
		}
		return out
	}
	healthStatus := "healthy"
	if v.HealthEffective < 35 {
		healthStatus = "critical"
	} else if v.HealthEffective < 60 {
		healthStatus = "caution"
	}
	stressStatus := "healthy"
	if v.StressEffective >= 78 {
		stressStatus = "critical"
	} else if v.StressEffective >= 55 {
		stressStatus = "caution"
	}
	bwStatus := "healthy"
	if v.BandwidthCap > 0 && v.BandwidthUsed > v.BandwidthCap {
		bwStatus = "critical"
	} else if v.BandwidthCap > 0 && float64(v.BandwidthUsed) >= float64(v.BandwidthCap)*0.85 {
		bwStatus = "caution"
	}
	conds := make([]string, 0, len(v.Conditions))
	for _, c := range v.Conditions {
		conds = append(conds, c.Label)
	}
	return wire.VitalStatusDTO{
		Tick:      ws.Clock.Tick,
		Date:      ws.Clock.FormatLang(ws.Clock.Tick, lang),
		AgeYears:  v.AgeYears,
		Alive:     alive,
		LifeStage: lifeStageKey(v.AgeYears),
		Bars: []wire.VitalBarDTO{
			{
				ID:           "health",
				Label:        wire.LocalizedText{Key: "hud.hp", Text: e.RenderTextRef(lang, kernel.NewTextRef("hud.hp", nil))},
				Value:        v.HealthEffective,
				Max:          100,
				Status:       healthStatus,
				Contributors: toContribs(v.HealthDrivers),
			},
			{
				ID:           "stress",
				Label:        wire.LocalizedText{Key: "hud.stress", Text: e.RenderTextRef(lang, kernel.NewTextRef("hud.stress", nil))},
				Value:        v.StressEffective,
				Max:          100,
				Status:       stressStatus,
				Contributors: toContribs(v.StressDrivers),
			},
			{
				ID:           "bandwidth",
				Label:        wire.LocalizedText{Key: "modern.delta.bandwidth", Text: e.RenderTextRef(lang, kernel.NewTextRef("modern.delta.bandwidth", nil))},
				Value:        float64(v.BandwidthUsed),
				Max:          float64(max(1, v.BandwidthCap)),
				Status:       bwStatus,
				Contributors: toContribs(v.BWDrivers),
			},
		},
		Conditions: conds,
	}
}

func (e *Engine) wireMarketsFromEquities(equities []EquityRow) []wire.MarketRowDTO {
	out := make([]wire.MarketRowDTO, 0, len(equities))
	for _, eq := range equities {
		defID := ""
		if ent := e.State.Entities.Get(eq.MarketID); ent != nil {
			defID = ent.DefID
		}
		out = append(out, wire.MarketRowDTO{
			EntityID:      wire.NewEntityIDStr(eq.MarketID),
			DefID:         defID,
			Ticker:        eq.Ticker,
			Name:          eq.Name,
			CountryISO3:   eq.CountryISO3,
			SectorID:      eq.SectorID,
			AssetClass:    eq.AssetClass,
			Currency:      eq.Currency,
			Price:         e.WireMoney(eq.Price, eq.Currency),
			Change1MPct:   eq.DeltaPct,
			DividendYield: eq.DividendYieldPct,
			Volatility:    eq.Volatility,
			HeldShares:    eq.OwnedMillis / 1000,
		})
	}
	return out
}

// WireMarkets maps active tradable markets into wire.MarketRowDTO slices without computing bonds/CDs/offers.
func (e *Engine) WireMarkets(lang string, offset, limit int) []wire.MarketRowDTO {
	if e == nil || e.State == nil {
		return nil
	}
	return e.wireMarketsFromEquities(e.queryMarketEquities(lang, offset, limit))
}

func (e *Engine) wirePortfolioFromEquities(lang string, equities []EquityRow) wire.PortfolioDTO {
	ws := e.State
	resCur := ws.ReserveCurrency()
	var totalEqReserve kernel.Amount
	holdings := make([]wire.HoldingRowDTO, 0)
	for _, eq := range equities {
		if eq.OwnedMillis <= 0 {
			continue
		}
		valLocal, _ := kernel.MulDiv(eq.Price, eq.OwnedMillis, 1000)
		valRes, _ := ws.Ledger.ConvertToReserve(eq.Currency, valLocal)
		totalEqReserve += valRes
		var avgCost kernel.Amount
		if eq.OwnedMillis > 0 {
			avgCost = kernel.Amount(math.Round(float64(eq.CostBasisLocal) * 1000.0 / float64(eq.OwnedMillis)))
		}
		pnl := eq.UnrealizedPnLLocal
		holdings = append(holdings, wire.HoldingRowDTO{
			MarketID:      wire.NewEntityIDStr(eq.MarketID),
			Ticker:        eq.Ticker,
			Name:          eq.Name,
			Shares:        eq.OwnedMillis / 1000,
			AvgCost:       e.WireMoney(avgCost, eq.Currency),
			MarketValue:   e.WireMoney(valLocal, eq.Currency),
			UnrealizedPnL: e.WireMoney(pnl, eq.Currency),
			ReturnPct:     eq.UnrealizedPnLPct,
		})
	}
	var totalCashRes, totalDebtRes kernel.Amount
	var trajectory []wire.TrajectoryPt
	if ws.ActiveActorID != 0 {
		for _, r := range e.Bundle.ResourceList() {
			bal := ws.Ledger.Balance(ws.ActiveActorID, r.ID)
			if bal > 0 {
				conv, _ := ws.Ledger.ConvertToReserve(r.ID, bal)
				totalCashRes += conv
			}
		}
		totalDebtRes = modern.EstimateTotalDebtReserve(ws, e.Components, ws.ActiveActorID)
		if actorEnt := ws.Entities.Get(ws.ActiveActorID); actorEnt != nil {
			if pc, okP, _ := kernel.BorrowComponent[modern.PersonComponent](actorEnt, e.Components, modern.CompPerson); okP && len(pc.JournalHistory) > 0 {
				trajectory = make([]wire.TrajectoryPt, 0, len(pc.JournalHistory))
				for _, pt := range pc.JournalHistory {
					nwPt := pt.EffectiveNetWorthUSD()
					trajectory = append(trajectory, wire.TrajectoryPt{
						Tick:    pt.Tick,
						Label:   ws.Clock.FormatLang(pt.Tick, lang),
						Value:   float64(nwPt) / 100.0,
						Display: e.FormatDisplayMoney(nwPt, resCur),
					})
				}
			}
		}
	}
	nw := e.NetWorthUSD(ws.ActiveActorID)
	return wire.PortfolioDTO{
		TotalEquityValue: e.WireMoney(totalEqReserve, resCur),
		TotalCashReserve: e.WireMoney(totalCashRes, resCur),
		TotalDebtReserve: e.WireMoney(totalDebtRes, resCur),
		NetWorthReserve:  e.WireMoney(nw, resCur),
		Holdings:         holdings,
		WealthTrajectory: trajectory,
	}
}

// WirePortfolio maps the active actor's holdings, cash, debt, and net worth into wire.PortfolioDTO.
func (e *Engine) WirePortfolio(lang string) wire.PortfolioDTO {
	if e == nil || e.State == nil {
		return wire.PortfolioDTO{}
	}
	return e.wirePortfolioFromEquities(lang, e.queryMarketEquities(lang, 0, 0))
}

// WireWorldCountries maps active world countries into wire.WorldCountryRowDTO slices.
func (e *Engine) WireWorldCountries(lang string) []wire.WorldCountryRowDTO {
	if e == nil || e.State == nil {
		return nil
	}
	wv := e.QueryWorld(lang)
	citiesPerCountry := make(map[string]int)
	for _, ci := range wv.Cities {
		citiesPerCountry[ci.CountryISO3]++
	}
	out := make([]wire.WorldCountryRowDTO, 0, len(wv.Countries))
	for _, c := range wv.Countries {
		region := ""
		stability := 0.0
		if cEnt := e.State.Entities.Get(c.CountryID); cEnt != nil {
			stability = cEnt.BaseStats["modern:stat:stability"]
			if cc, ok, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok {
				region = cc.Region
			}
		}
		out = append(out, wire.WorldCountryRowDTO{
			EntityID:     wire.NewEntityIDStr(c.CountryID),
			ISO3:         c.ISO3,
			Name:         c.Name,
			Region:       region,
			Currency:     c.Currency,
			Active:       true,
			GDPGrowth:    c.GDPGrowth,
			Inflation:    c.Inflation,
			PolicyRate:   c.PolicyRate,
			Unemployment: c.Unemployment,
			Stability:    stability,
			IncomeTax:    c.IncomeTaxRate,
			CitiesCount:  citiesPerCountry[c.ISO3],
		})
	}
	return out
}

// WireSocialContacts maps active actor family, partner, friends, and peers into wire.SocialContactDTO slices.
func (e *Engine) WireSocialContacts(lang string) []wire.SocialContactDTO {
	if e == nil || e.State == nil {
		return nil
	}
	sv := e.QuerySocial(lang)
	appendRows := func(dst []wire.SocialContactDTO, rows []SocialContactRow, alive bool) []wire.SocialContactDTO {
		for _, r := range rows {
			dst = append(dst, wire.SocialContactDTO{
				EntityID:     wire.NewEntityIDStr(r.PersonID),
				FullName:     r.Name,
				Relation:     r.Relation,
				AgeYears:     r.AgeYears,
				Alive:        alive,
				Affinity:     r.Strength,
				Trust:        r.Strength,
				CityName:     r.CityName,
				DeathCause:   r.DeathCauseText,
				IsHeirTarget: r.Relation == "child" && alive,
			})
		}
		return dst
	}
	var out []wire.SocialContactDTO
	out = appendRows(out, sv.Contacts, true)
	out = appendRows(out, sv.Peers, true)
	out = appendRows(out, sv.Memorial, false)
	return out
}

// WireLedgerBalances returns all active actor currency balances with live FX rates.
func (e *Engine) WireLedgerBalances() []wire.LedgerRowDTO {
	if e == nil || e.State == nil || e.Bundle == nil {
		return nil
	}
	ws := e.State
	out := make([]wire.LedgerRowDTO, 0)
	for _, r := range e.Bundle.ResourceList() {
		bal := ws.Ledger.Balance(ws.ActiveActorID, r.ID)
		if bal == 0 && r.ID != ws.ReserveCurrency() {
			continue
		}
		fx, _ := e.LiveFXRatePerUSD(r.ID)
		out = append(out, wire.LedgerRowDTO{
			Resource: r.ID,
			Balance:  e.WireMoney(bal, r.ID),
			FXRate:   fx,
		})
	}
	return out
}

// WireScenarios maps pack scenarios and active progress into wire.ScenarioRowDTO slices.
func (e *Engine) WireScenarios(lang string) []wire.ScenarioRowDTO {
	if e == nil {
		return nil
	}
	list := e.QueryScenarios(lang)
	active := e.QueryActiveScenario(lang)
	out := make([]wire.ScenarioRowDTO, 0, len(list))
	for _, s := range list {
		row := wire.ScenarioRowDTO{
			ID:         s.ID,
			Title:      s.Title,
			Summary:    s.Summary,
			Difficulty: s.Difficulty,
			Category:   s.Category,
		}
		if active.Active && active.ScenarioID == s.ID {
			row.Active = true
			row.Status = active.Status
			row.Medal = active.BestMedal
		}
		out = append(out, row)
	}
	return out
}

// WireInterrupts maps all pending interrupts into transport-safe wire.InterruptDTO slices.
func (e *Engine) WireInterrupts(lang string) []wire.InterruptDTO {
	if e == nil || e.State == nil {
		return nil
	}
	resCur := e.State.ReserveCurrency()
	out := make([]wire.InterruptDTO, 0, len(e.State.PendingInterrupts))
	for _, intr := range e.State.PendingInterrupts {
		kind := "storylet"
		if intr.StoryletID == "" {
			kind = "notice"
		}
		dto := wire.InterruptDTO{
			ID:      intr.ID,
			Kind:    kind,
			Tick:    intr.Tick,
			Title:   wire.LocalizedText{Key: intr.Title.Key, Text: e.RenderTextRef(lang, intr.Title)},
			Body:    wire.LocalizedText{Key: intr.Body.Key, Text: e.RenderTextRef(lang, intr.Body)},
			StoryID: intr.StoryletID,
			ActorID: wire.NewEntityIDStr(intr.TargetID),
		}
		if len(intr.Choices) > 0 {
			for _, ch := range intr.Choices {
				cDTO := wire.InterruptChoiceDTO{
					ID:    ch.ID,
					Label: wire.LocalizedText{Key: ch.Label.Key, Text: e.RenderTextRef(lang, ch.Label)},
				}
				dto.Choices = append(dto.Choices, cDTO)
			}
		} else if intr.StoryletID != "" && e.Bundle != nil {
			if st, ok := e.Bundle.Storylets[intr.StoryletID]; ok {
				for _, ch := range st.Choices {
					cDTO := wire.InterruptChoiceDTO{
						ID:         ch.ID,
						Label:      wire.LocalizedText{Key: ch.LabelKey, Text: e.RenderTextRef(lang, kernel.NewTextRef(ch.LabelKey, nil))},
						StressHint: ch.StressDelta,
					}
					if ch.CostUSD > 0 {
						m := e.WireMoney(ch.CostUSD, resCur)
						cDTO.Cost = &m
					}
					dto.Choices = append(dto.Choices, cDTO)
				}
			}
		}
		dto.DismissOk = len(dto.Choices) == 0
		out = append(out, dto)
	}
	return out
}

// WireOpportunities maps active opportunities into transport-safe wire.OpportunityDTO slices.
func (e *Engine) WireOpportunities(lang string) []wire.OpportunityDTO {
	if e == nil || e.State == nil {
		return nil
	}
	out := make([]wire.OpportunityDTO, 0, len(e.State.Opportunities))
	for _, opp := range e.State.Opportunities {
		out = append(out, wire.OpportunityDTO{
			ID:          opp.ID,
			Kind:        opp.Kind,
			Title:       wire.LocalizedText{Key: opp.Title.Key, Text: e.RenderTextRef(lang, opp.Title)},
			ExpiresTick: opp.ExpiresAt,
		})
	}
	return out
}

// WireChronicleEntries localizes kernel ChronicleEntry rows into wire.ChronicleEntryWireDTO slices.
func (e *Engine) WireChronicleEntries(lang string, entries []kernel.ChronicleEntry) []wire.ChronicleEntryWireDTO {
	if e == nil || e.State == nil {
		return nil
	}
	out := make([]wire.ChronicleEntryWireDTO, 0, len(entries))
	for _, c := range entries {
		row := wire.ChronicleEntryWireDTO{
			Seq:      c.Seq,
			Tick:     c.Tick,
			Date:     e.State.Clock.FormatLang(c.Tick, lang),
			Category: c.Category,
			Key:      c.Text.Key,
			Text:     e.RenderTextRef(lang, c.Text),
		}
		if c.ActorID != 0 {
			row.ActorID = wire.NewEntityIDStr(c.ActorID)
		}
		if c.Cause != nil {
			row.Cause = e.RenderTextRef(lang, *c.Cause)
		}
		out = append(out, row)
	}
	return out
}

// WorkstationBundleOptions tunes optional lazy sections in WireWorkstationBundleWithOptions.
type WorkstationBundleOptions struct {
	IncludeCountries bool
	MarketsLimit     int
}

// WireWorkstationBundle composes the full multi-pane desktop snapshot in a single call.
func (e *Engine) WireWorkstationBundle(lang, timelineID string, timelines []wire.TimelineMetaDTO) wire.WorkstationBundle {
	return e.WireWorkstationBundleWithOptions(lang, timelineID, timelines, WorkstationBundleOptions{
		IncludeCountries: true,
		MarketsLimit:     60,
	})
}

// WireWorkstationBundleWithOptions composes the multi-pane desktop snapshot while computing
// market equities once and optionally skipping heavy off-tab sections (e.g. Countries).
func (e *Engine) WireWorkstationBundleWithOptions(lang, timelineID string, timelines []wire.TimelineMetaDTO, opts WorkstationBundleOptions) wire.WorkstationBundle {
	if e == nil || e.State == nil {
		return wire.WorkstationBundle{Timelines: timelines}
	}
	recent := e.State.Chronicle
	if len(recent) > 40 {
		recent = recent[len(recent)-40:]
	}
	allEquities := e.queryMarketEquities(lang, 0, 0)
	mktSlice := allEquities
	if opts.MarketsLimit > 0 && len(mktSlice) > opts.MarketsLimit {
		mktSlice = mktSlice[:opts.MarketsLimit]
	}
	var countries []wire.WorldCountryRowDTO
	if opts.IncludeCountries {
		countries = e.WireWorldCountries(lang)
	}
	return wire.WorkstationBundle{
		Overview:      e.WireOverview(lang, timelineID),
		VitalStatus:   e.WireVitalStatus(lang),
		Portfolio:     e.wirePortfolioFromEquities(lang, allEquities),
		Chronicle:     e.WireChronicleEntries(lang, recent),
		Interrupts:    e.WireInterrupts(lang),
		Opportunities: e.WireOpportunities(lang),
		Markets:       e.wireMarketsFromEquities(mktSlice),
		Countries:     countries,
		Contacts:      e.WireSocialContacts(lang),
		Balances:      e.WireLedgerBalances(),
		Timelines:     timelines,
		Scenarios:     e.WireScenarios(lang),
	}
}

// WireExportBiography handles export.biography for Markdown or structured JSON LifeBookDTO.
func (e *Engine) WireExportBiography(req wire.ExportBiographyRequestDTO) (wire.ExportBiographyResultDTO, error) {
	if e == nil || e.State == nil {
		return wire.ExportBiographyResultDTO{}, fmt.Errorf("sim: engine not initialized")
	}
	lang := strings.TrimSpace(req.Lang)
	if lang == "" {
		lang = "en"
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "markdown"
	}
	voice := strings.TrimSpace(req.Voice)
	scope := strings.TrimSpace(req.Scope)
	if format == "json" {
		book := e.QueryLifeBookWithOptions(lang, voice, scope)
		return wire.ExportBiographyResultDTO{
			Format: "json",
			Lang:   lang,
			Book:   &book,
		}, nil
	}
	raw, _, err := e.ExportBiographyWithOptions(lang, format, voice, scope)
	if err != nil {
		return wire.ExportBiographyResultDTO{}, err
	}
	return wire.ExportBiographyResultDTO{
		Format:   format,
		Lang:     lang,
		Markdown: string(raw),
	}, nil
}

// TimelineMetaToWire converts storage.TimelineMeta into a transport-safe wire.TimelineMetaDTO.
func TimelineMetaToWire(m storage.TimelineMeta) wire.TimelineMetaDTO {
	return wire.TimelineMetaDTO{
		ID:               m.ID,
		Name:             m.Name,
		ParentID:         m.ParentID,
		ForkTick:         m.ForkTick,
		ForkSeq:          m.ForkSeq,
		Seed:             strconv.FormatUint(m.Seed, 10),
		PackSimHash:      m.PackSimHash,
		Packs:            slices.Clone(m.Packs),
		HeadTick:         m.HeadTick,
		HeadSeq:          m.HeadSeq,
		CreatedAt:        m.CreatedAt,
		IsIronman:        m.IsIronman,
		ScenarioID:       m.ScenarioID,
		QuickStartPreset: m.QuickStartPreset,
		WorldEpochYear:   m.WorldEpochYear,
	}
}

// ParseLaunchOptionsDTO converts a wire.LaunchOptionsDTO into Engine LaunchOptions with safe BigInt parsing.
func ParseLaunchOptionsDTO(dto wire.LaunchOptionsDTO) (LaunchOptions, error) {
	opts := DefaultLaunchOptions()
	if strings.TrimSpace(dto.Mode) != "" {
		opts.Mode = strings.TrimSpace(dto.Mode)
	}
	if strings.TrimSpace(dto.BirthRegion) != "" {
		opts.BirthRegion = strings.TrimSpace(dto.BirthRegion)
	}
	if dto.StartingAge > 0 {
		opts.StartingAge = dto.StartingAge
	}
	opts.CountryISO3 = strings.TrimSpace(dto.CountryISO3)
	opts.CityDefID = strings.TrimSpace(dto.CityDefID)
	if strings.TrimSpace(dto.StartingCashMinor) != "" {
		v, err := strconv.ParseInt(strings.TrimSpace(dto.StartingCashMinor), 10, 64)
		if err != nil {
			return LaunchOptions{}, fmt.Errorf("invalid starting_cash_minor %q: %w", dto.StartingCashMinor, err)
		}
		opts.StartingCashUSD = kernel.Amount(v)
	}
	opts.StartingEducation = dto.StartingEducation
	opts.FamilyWealthClass = strings.TrimSpace(dto.FamilyWealthClass)
	opts.BiologicalSex = strings.TrimSpace(dto.BiologicalSex)
	opts.GenderIdentity = strings.TrimSpace(dto.GenderIdentity)
	opts.RomanticOrientation = strings.TrimSpace(dto.RomanticOrientation)
	opts.StorytellerPreset = strings.TrimSpace(dto.StorytellerPreset)
	opts.QuickStartPreset = strings.TrimSpace(dto.QuickStartPreset)
	opts.ScenarioID = strings.TrimSpace(dto.ScenarioID)
	opts.Ironman = dto.Ironman
	return opts, nil
}

// MapErrorToWireCode maps internal sim/storage errors to canonical JSON-RPC 2.0 wire error codes.
func MapErrorToWireCode(err error) int {
	if err == nil {
		return 0
	}
	switch {
	case errors.Is(err, ErrPendingInterrupt):
		return wire.CodeInterruptPending
	case errors.Is(err, ErrUnknownCommand):
		return wire.CodeMethodNotFound
	case errors.Is(err, ErrInvalidCommand):
		return wire.CodeInvalidParams
	case errors.Is(err, storage.ErrTimelineNotFound):
		return wire.CodeTimelineNotFound
	case errors.Is(err, storage.ErrPackHashMismatch):
		return wire.CodePackHashMismatch
	case errors.Is(err, storage.ErrIronmanForkForbidden), errors.Is(err, storage.ErrIronmanRewindForbidden):
		return wire.CodeIronmanForbidden
	default:
		var blk *ActionBlockedError
		if errors.As(err, &blk) {
			return wire.CodeSimBlocked
		}
		return wire.CodeSimBlocked
	}
}

// WireQueryGenericView exposes secondary read-only domain views over JSON-RPC as safe JSON summaries.
func (e *Engine) WireQueryGenericView(lang, viewName string, params json.RawMessage) (wire.GenericViewDTO, error) {
	if e == nil || e.State == nil {
		return wire.GenericViewDTO{}, fmt.Errorf("sim: engine not initialized")
	}
	out := wire.GenericViewDTO{
		View: viewName,
		Tick: e.State.Clock.Tick,
		Date: e.State.Clock.FormatLang(e.State.Clock.Tick, lang),
		Meta: map[string]any{},
	}
	switch viewName {
	case "query.cashflow":
		cf := e.QueryCashflow(lang)
		out.Meta["total_income"] = e.WireMoney(cf.TotalGrossInflow, cf.Currency)
		out.Meta["total_expenses"] = e.WireMoney(cf.TotalOutflow, cf.Currency)
		out.Meta["net_monthly"] = e.WireMoney(cf.NetMonthlySurplus, cf.Currency)
	case "query.housing":
		h := e.QueryHousingSummary(lang)
		out.Meta["housing_mode"] = h.ModeText
		out.Meta["tier"] = h.TierText
		out.Meta["current_rent_text"] = h.CurrentRentText
	case "query.businesses":
		b := e.QueryBusinesses(lang)
		out.Meta["count"] = len(b)
		for _, row := range b {
			out.Items = append(out.Items, map[string]any{
				"entity_id": wire.NewEntityIDStr(row.BusinessID),
				"name":      row.Name,
				"sector":    row.SectorID,
				"headcount": row.Headcount,
				"valuation": e.WireMoney(row.EstimatedEquityValue, row.Currency),
				"revenue":   e.WireMoney(row.MonthlyRevenue, row.Currency),
			})
		}
	case "query.education":
		edu := e.QueryEducationCatalog(lang)
		out.Meta["country_iso3"] = edu.CountryISO3
		out.Meta["enrolled_degree"] = edu.EnrolledDegree
		out.Meta["has_bachelors"] = edu.HasBachelors
	case "query.family_office":
		fo := e.QueryFamilyOffice(lang)
		out.Meta["active"] = fo.Established
		out.Meta["aum"] = e.WireMoney(fo.TotalNAV, fo.Currency)
	case "query.geopolitics":
		gp := e.QueryGeopolitics(lang)
		out.Meta["edges_count"] = len(gp.Edges)
		out.Meta["has_frozen_assets"] = gp.HasFrozenAssets
	case "query.remittances":
		rm := e.QueryRemittances(lang)
		out.Meta["recipients_count"] = len(rm.Recipients)
	case "query.secrets":
		sc := e.QuerySecrets(lang)
		out.Meta["own_count"] = len(sc.OwnSecrets)
		out.Meta["leverage_count"] = len(sc.LeverageSecrets)
	case "query.crime_legal":
		cl := e.QueryCrimeLegal(lang)
		out.Meta["legal_status"] = cl.LegalStatus
		out.Meta["heat"] = cl.IllicitHeat
	case "query.civic":
		cv := e.QueryCivicOffice(lang)
		out.Meta["civic_track"] = cv.CivicTrackText
		out.Meta["is_electoral"] = cv.IsElectoral
	case "query.retirement":
		rt := e.QueryRetirement(lang)
		out.Meta["retired"] = rt.Retired
		out.Meta["stat_retire_age"] = rt.StatRetireAge
	case "query.items":
		it := e.QueryItems(lang)
		out.Meta["owned_count"] = len(it.OwnedItems)
		out.Meta["catalog_count"] = len(it.Catalog)
	case "query.bucket_list":
		bl := e.QueryBucketList(lang)
		out.Meta["completed"] = bl.CompletedCount
		out.Meta["total"] = len(bl.Goals)
	case "query.planner_visa":
		var f VisaMatrixFilter
		if len(params) > 0 {
			_ = json.Unmarshal(params, &f)
		}
		vm := e.QueryVisaMatrix(lang, f)
		out.Meta["rows_count"] = len(vm.Rows)
	case "query.planner_city_compare":
		var req struct {
			Cities []string `json:"cities"`
		}
		if len(params) > 0 {
			_ = json.Unmarshal(params, &req)
		}
		cc := e.QueryCityComparison(lang, req.Cities)
		out.Meta["cities_count"] = len(cc.Columns)
	case "query.planner_tax_fire":
		var p TaxFIRESimParams
		if len(params) > 0 {
			_ = json.Unmarshal(params, &p)
		}
		tf := e.QueryTaxFIRESimulation(lang, p)
		out.Meta["fi_progress_pct"] = tf.FIProgressPct
		out.Meta["fi_number"] = e.WireMoney(tf.FINumberUSD, e.State.ReserveCurrency())
	default:
		return wire.GenericViewDTO{}, fmt.Errorf("%w: %s", ErrUnknownCommand, viewName)
	}
	return out, nil
}
