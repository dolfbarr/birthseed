package sim

import (
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

// HUDView is the compact top-bar projection consumed by TUI/Web/Godot clients.
type HUDView struct {
	Date                  string
	Tick                  kernel.Tick
	AgeYears              int
	CityName              string
	CountryISO3           string
	CountryName           string
	Cadence               string
	FocusKey              string
	FocusText             string
	Health                float64
	Stress                float64
	BandwidthUsed         int
	BandwidthCap          int
	ChronicBurnout        bool
	Bankrupt              bool
	Alive                 bool
	CashLocal             kernel.Amount
	CashSymbol            string
	CashCurrency          kernel.ResourceID
	NetWorthUSD           kernel.Amount
	MonthlyDebtUSD        kernel.Amount
	PendingInterrupts     int
	ActiveTimelineName    string
	Mode                  string
	LegalStatus           string
	ComplianceRisk        float64
	OffshoreBalanceUSD    kernel.Amount
	IncarceratedUntilTick kernel.Tick
	BioAgeOffsetYears     float64
}

// OpportunityRow is one rendered desk opportunity card.
type OpportunityRow struct {
	ID        string
	Kind      string
	Title     string
	Detail    string
	PriceText string
	Pinned    bool
	ExpiresIn kernel.Tick
	Locked    bool
}

// ChronicleRow is one localized chronicle feed line.
type ChronicleRow struct {
	Tick     kernel.Tick
	Date     string
	Category string
	Text     string
	Cause    string
}

// DeskView projects Tab 1 (Desk): Opportunities, Focus, and paginated Chronicle.
type DeskView struct {
	Opportunities []OpportunityRow
	Chronicle     []ChronicleRow
	LockedByIntr  bool
}

// EquityRow projects one sector equity with 24-tick price history for sparklines.
type EquityRow struct {
	MarketID          kernel.EntityID
	Name              string
	SectorID          string
	CountryISO3       string
	Currency          kernel.ResourceID
	Symbol            string
	Price             kernel.Amount
	PrevPrice         kernel.Amount
	DeltaPct          float64
	History           []kernel.Amount
	OwnedMillis       int64
	QuarterlyDividend kernel.Amount
	Beta              float64
	RateSensitivity   float64
	MarketDepthUSD    kernel.Amount
}

// BondRow projects one sovereign bond issuer and current actor holding.
type BondRow struct {
	CountryID      kernel.EntityID
	CountryName    string
	ISO3           string
	Currency       kernel.ResourceID
	Symbol         string
	PolicyRate     float64
	OwnedPrincipal kernel.Amount
	BondEntityID   kernel.EntityID
}

// DebtRow projects one active recurring debt outflow contract.
type DebtRow struct {
	ContractID   kernel.ContractID
	Kind         string
	MonthlyAmt   kernel.Amount
	Arrears      kernel.Amount
	Currency     kernel.ResourceID
	Symbol       string
	MissedStreak int
}

// MarketsView projects Tab 2 (Markets & Assets/Debt).
type MarketsView struct {
	Equities []EquityRow
	Bonds    []BondRow
	Debts    []DebtRow
}

// CareerOptionRow projects a pack career role for the Career tab.
type CareerOptionRow struct {
	DefID         string
	Name          string
	SectorID      string
	MinEducation  float64
	WageMult      float64
	BandwidthCost int
	RemoteTier    string
	RemoteText    string
}

// OwnedItemRow projects an owned durable item instance.
type OwnedItemRow struct {
	EntityID  kernel.EntityID
	DefID     string
	Name      string
	PriceText string
}

// CharacterView projects Tab 3 (Character & Career).
type CharacterView struct {
	Education             float64
	Reputation            float64
	CreditScore           float64
	LifestyleTier         string
	LifestyleText         string
	ResidencyMonths       int
	TaxResidencyCountry   string
	BankruptUntilTick     kernel.Tick
	LegalStatus           string
	LegalStatusText       string
	ComplianceRisk        float64
	OffshoreBalanceUSD    kernel.Amount
	OffshoreJurisdiction  string
	LegalDefenseTier      int
	IncarceratedUntilTick kernel.Tick
	BioAgeOffsetYears     float64
	Employed              bool
	EmployerName          string
	RoleName              string
	RemoteTierText        string
	SalaryText            string
	TenureMonths          int
	Careers               []CareerOptionRow
	OwnedItems            []OwnedItemRow
}

// CountryRow projects one macro economy row for Tab 6 (World).
type CountryRow struct {
	CountryID          kernel.EntityID
	ISO3               string
	Name               string
	Currency           kernel.ResourceID
	Symbol             string
	GDPGrowth          float64
	Inflation          float64
	PolicyRate         float64
	Unemployment       float64
	FXRate             float64
	Epoch              int
	RulingCoalition    string
	CoalitionText      string
	NextElectionTick   kernel.Tick
	CapitalControlRate float64
	IncomeTaxRate      float64
	CapGainsTaxRate    float64
}

// CityRow projects one city row for relocation on Tab 6 (World).
type CityRow struct {
	CityID        kernel.EntityID
	DefID         string
	Name          string
	CountryISO3   string
	Currency      kernel.ResourceID
	Symbol        string
	Population    int64
	MedianWage    kernel.Amount
	COLMult       float64
	PropertyIndex float64
	RentIndex     float64
	IsCurrent     bool
}

// WorldView projects Tab 4 (World & Geography).
type WorldView struct {
	Countries []CountryRow
	Cities    []CityRow
}

// SocialContactRow projects a family member, social contact, or Branching Timelines peer for the Social tab.
type SocialContactRow struct {
	PersonID    kernel.EntityID
	Name        string
	Relation    string
	AgeYears    int
	CityName    string
	Strength    float64
	NetWorthUSD kernel.Amount
	IsPeer      bool
	Alive       bool
	Traits      []string
}

// SocialView projects contacts, family, and Branching Timelines peers.
type SocialView struct {
	Contacts []SocialContactRow
	Peers    []SocialContactRow
}

// BusinessRow projects an owned player business for the Businesses tab and Inspect Drawer.
type BusinessRow struct {
	BusinessID         kernel.EntityID
	Name               string
	SectorID           string
	CityName           string
	Currency           kernel.ResourceID
	Symbol             string
	Headcount          int
	HasGM              bool
	PricingLever       float64
	MarketingLever     float64
	ReinvestLever      float64
	Productivity       float64
	MarketShare        float64
	MonthlyRevenue     kernel.Amount
	MonthlyPayroll     kernel.Amount
	DebtPrincipal      kernel.Amount
	RivalReaction      string
	RivalReactionText  string
	RivalReactionUntil kernel.Tick
}

// StatProvenanceRow projects one active modifier contributor returned by ModifierStack.InspectStat.
type StatProvenanceRow struct {
	SourceText string
	Op         kernel.ModOp
	Value      float64
	ExpiresAt  kernel.Tick
}

// StatInspectionDTO holds base value, effective modified value, and localized modifier breakdown.
type StatInspectionDTO struct {
	StatID    kernel.StatID
	Base      float64
	Effective float64
	Modifiers []StatProvenanceRow
}

// InspectActorStat returns the active actor's stat value and ModifierStack provenance across Global->Country->City->Actor scopes.
func (e *Engine) InspectActorStat(lang string, statID kernel.StatID) StatInspectionDTO {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return StatInspectionDTO{StatID: statID}
	}
	base := actor.BaseStats[statID]
	scopes := []kernel.EntityID{0}
	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		if pc.ResidenceCountryID != 0 {
			scopes = append(scopes, pc.ResidenceCountryID)
		}
		if pc.ResidenceCityID != 0 {
			scopes = append(scopes, pc.ResidenceCityID)
		}
	}
	scopes = append(scopes, actor.ID)

	var minVal, maxVal float64
	hasBounds := false
	if sd, ok := e.Bundle.Stats[statID]; ok && sd.HasBounds {
		minVal = sd.Min
		maxVal = sd.Max
		hasBounds = true
	}
	eff, items := ws.Modifiers.InspectStat(scopes, statID, base, minVal, maxVal, hasBounds)
	rows := make([]StatProvenanceRow, 0, len(items))
	for _, it := range items {
		rows = append(rows, StatProvenanceRow{
			SourceText: e.RenderTextRef(lang, it.Source),
			Op:         it.Op,
			Value:      it.Value,
			ExpiresAt:  it.ExpiresAt,
		})
	}
	return StatInspectionDTO{
		StatID:    statID,
		Base:      base,
		Effective: eff,
		Modifiers: rows,
	}
}

// QuerySocial returns the active actor's asymmetric social graph and 3 Branching Timelines peers.
func (e *Engine) QuerySocial(lang string) SocialView {
	ws := e.State
	v := SocialView{}
	if ws.ActiveActorID == 0 {
		return v
	}
	seen := make(map[kernel.EntityID]bool)
	addRel := func(rel *kernel.Relation, isPeer bool) {
		otherID := rel.OtherEnd(ws.ActiveActorID)
		if seen[otherID] {
			return
		}
		ent := ws.Entities.Get(otherID)
		if ent == nil || ent.Kind != kernel.KindPerson {
			return
		}
		seen[otherID] = true
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
		cityName := ""
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			cityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		row := SocialContactRow{
			PersonID:    otherID,
			Name:        e.RenderTextRef(lang, ent.NameRef),
			Relation:    rel.Kind,
			AgeYears:    pc.AgeYears,
			CityName:    cityName,
			Strength:    rel.Strength,
			NetWorthUSD: e.NetWorthUSD(otherID),
			IsPeer:      pc.IsPeer || isPeer,
			Alive:       ent.Alive,
			Traits:      slices.Clone(pc.Traits),
		}
		if row.IsPeer {
			v.Peers = append(v.Peers, row)
		} else {
			v.Contacts = append(v.Contacts, row)
		}
	}
	for _, kind := range []string{kernel.RelSpouse, kernel.RelChild, kernel.RelMentor, kernel.RelFriend, kernel.RelRival} {
		for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kind) {
			addRel(edge, false)
		}
	}
	for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kernel.RelPeer) {
		addRel(edge, true)
	}
	return v
}

// QueryBusinesses returns all alive player-owned businesses for the Businesses tab.
func (e *Engine) QueryBusinesses(lang string) []BusinessRow {
	ws := e.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	var out []BusinessRow
	for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindBusiness {
			continue
		}
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm)
		if !ok {
			continue
		}
		cityName := ""
		if cEnt := ws.Entities.Get(fc.CityID); cEnt != nil {
			cityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		rivalText := ""
		if fc.RivalReaction != "" {
			rivalText = e.RenderTextRef(lang, kernel.NewTextRef("modern.rival."+fc.RivalReaction, nil))
		}
		out = append(out, BusinessRow{
			BusinessID:         ent.ID,
			Name:               e.RenderTextRef(lang, ent.NameRef),
			SectorID:           fc.SectorID,
			CityName:           cityName,
			Currency:           fc.Currency,
			Symbol:             e.currencySymbol(fc.Currency),
			Headcount:          fc.Headcount,
			HasGM:              fc.HasGM,
			PricingLever:       fc.PricingLever,
			MarketingLever:     fc.MarketingLever,
			ReinvestLever:      fc.ReinvestLever,
			Productivity:       fc.Productivity,
			MarketShare:        fc.MarketShare,
			MonthlyRevenue:     fc.MonthlyRevenue,
			MonthlyPayroll:     fc.MonthlyPayroll,
			DebtPrincipal:      fc.DebtPrincipal,
			RivalReaction:      fc.RivalReaction,
			RivalReactionText:  rivalText,
			RivalReactionUntil: fc.RivalReactionUntil,
		})
	}
	return out
}

// QueryHUD returns the borderless 2-line HUD projection localized in lang.
func (e *Engine) QueryHUD(lang, timelineName string) HUDView {
	ws := e.State
	if timelineName == "" {
		timelineName = "main"
	}
	v := HUDView{
		Date:               ws.Clock.Format(ws.Clock.Tick),
		Tick:               ws.Clock.Tick,
		Cadence:            ws.Clock.Cadence.String(),
		FocusKey:           string(ws.Focus),
		FocusText:          e.RenderTextRef(lang, kernel.NewTextRef("core.focus."+string(ws.Focus), nil)),
		PendingInterrupts:  len(ws.PendingInterrupts),
		ActiveTimelineName: timelineName,
		CashSymbol:         "$",
		CashCurrency:       kernel.ReserveCurrency,
		BandwidthCap:       100,
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	v.Alive = actor.Alive
	v.Health = actor.BaseStats["core:stat:health"]
	v.Stress = actor.BaseStats["core:stat:stress"]
	v.NetWorthUSD = e.NetWorthUSD(actor.ID)

	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if hasPC {
		v.AgeYears = pc.AgeYears
		v.BandwidthUsed = pc.BandwidthUsed
		if pc.BandwidthCap > 0 {
			v.BandwidthCap = pc.BandwidthCap
		}
		v.ChronicBurnout = pc.ChronicBurnout
		v.Bankrupt = ws.Clock.Tick < pc.BankruptUntilTick
		v.Mode = pc.Mode
		v.LegalStatus = pc.LegalStatus
		if v.LegalStatus == "" {
			v.LegalStatus = modern.LegalStatusClean
		}
		v.ComplianceRisk = pc.ComplianceRisk
		v.OffshoreBalanceUSD = pc.OffshoreBalanceUSD
		v.IncarceratedUntilTick = pc.IncarceratedUntilTick
		v.BioAgeOffsetYears = pc.BioAgeOffsetYears

		if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			v.CityName = e.RenderTextRef(lang, cityEnt.NameRef)
		}
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			v.CountryName = e.RenderTextRef(lang, cEnt.NameRef)
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok {
				v.CountryISO3 = cc.ISO3
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
			}
		}
	}

	var monthlyDebtUSD kernel.Amount
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actor.ID && (c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt) {
			fx := ws.Ledger.FXRates[c.Resource]
			if fx <= 0 {
				fx = 1.0
			}
			monthlyDebtUSD += kernel.Amount(math.Round(float64(c.Amount) / fx))
		}
	}
	v.MonthlyDebtUSD = monthlyDebtUSD
	return v
}

// QueryDesk projects active opportunities and the latest chronicleLimit entries in reverse chronological order.
func (e *Engine) QueryDesk(lang string, chronicleLimit int) DeskView {
	ws := e.State
	if chronicleLimit <= 0 {
		chronicleLimit = 14
	}
	locked := len(ws.PendingInterrupts) > 0
	opps := make([]OpportunityRow, 0, len(ws.Opportunities))
	for _, o := range ws.Opportunities {
		sym := e.currencySymbol(o.Resource)
		priceTxt := FormatCompactMoney(o.Price, sym)
		if o.Price <= 0 {
			priceTxt = "FREE"
			if lang == "ru" {
				priceTxt = "0"
			}
		}
		exp := o.ExpiresAt - ws.Clock.Tick
		if exp < 0 {
			exp = 0
		}
		opps = append(opps, OpportunityRow{
			ID:        o.ID,
			Kind:      o.Kind,
			Title:     e.RenderTextRef(lang, o.Title),
			Detail:    e.RenderTextRef(lang, o.Detail),
			PriceText: priceTxt,
			Pinned:    o.Pinned,
			ExpiresIn: exp,
			Locked:    locked,
		})
	}

	total := len(ws.Chronicle)
	start := 0
	if total > chronicleLimit {
		start = total - chronicleLimit
	}
	chron := make([]ChronicleRow, 0, total-start)
	for i := total - 1; i >= start; i-- {
		entry := ws.Chronicle[i]
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRef(lang, *entry.Cause)
		}
		chron = append(chron, ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.Format(entry.Tick),
			Category: entry.Category,
			Text:     e.RenderTextRef(lang, entry.Text),
			Cause:    cause,
		})
	}
	return DeskView{
		Opportunities: opps,
		Chronicle:     chron,
		LockedByIntr:  locked,
	}
}

// QueryMarkets projects paginated equities, sovereign bonds, and active debts.
func (e *Engine) QueryMarkets(lang string, offset, limit int) MarketsView {
	ws := e.State
	actorID := ws.ActiveActorID

	allMkts := ws.Entities.ByKind(kernel.KindMarket)
	if offset < 0 {
		offset = 0
	}
	if offset > len(allMkts) {
		offset = len(allMkts)
	}
	end := len(allMkts)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}

	equities := make([]EquityRow, 0, end-offset)
	for _, mid := range allMkts[offset:end] {
		ent := ws.Entities.Get(mid)
		mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket)
		if !ok {
			continue
		}
		iso3 := ""
		if cEnt := ws.Entities.Get(mc.CountryID); cEnt != nil {
			if cc, hasC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasC {
				iso3 = cc.ISO3
			}
		}
		var deltaPct float64
		if mc.PrevPrice > 0 {
			deltaPct = (float64(mc.Price-mc.PrevPrice) / float64(mc.PrevPrice)) * 100.0
		}
		var ownedMillis int64
		if actorID != 0 {
			for _, rid := range ws.Graph.FindBetween(actorID, mid, kernel.RelOwns) {
				rel := ws.Graph.Get(rid)
				m := int64(math.Round(rel.Meta["qty_millis"]))
				if m <= 0 {
					m = int64(math.Round(rel.Meta["qty"])) * 1000
				}
				ownedMillis += m
			}
		}
		equities = append(equities, EquityRow{
			MarketID:          mid,
			Name:              e.RenderTextRef(lang, ent.NameRef),
			SectorID:          mc.SectorID,
			CountryISO3:       iso3,
			Currency:          mc.Currency,
			Symbol:            e.currencySymbol(mc.Currency),
			Price:             mc.Price,
			PrevPrice:         mc.PrevPrice,
			DeltaPct:          deltaPct,
			History:           slices.Clone(mc.History),
			OwnedMillis:       ownedMillis,
			QuarterlyDividend: mc.QuarterlyDividend,
			Beta:              mc.Beta,
			RateSensitivity:   mc.RateSensitivity,
			MarketDepthUSD:    mc.MarketDepthUSD,
		})
	}

	// Sovereign bonds by country + actor holdings.
	bondByCountry := make(map[kernel.EntityID]struct {
		id        kernel.EntityID
		principal kernel.Amount
	})
	if actorID != 0 {
		for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.To)
			if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
				continue
			}
			if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](itEnt, e.Components, modern.CompBond); ok && bc.Principal > 0 {
				cur := bondByCountry[bc.CountryID]
				cur.id = itEnt.ID
				cur.principal += bc.Principal
				bondByCountry[bc.CountryID] = cur
			}
		}
	}
	bonds := make([]BondRow, 0, 6)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !ok {
			continue
		}
		held := bondByCountry[cid]
		bonds = append(bonds, BondRow{
			CountryID:      cid,
			CountryName:    e.RenderTextRef(lang, cEnt.NameRef),
			ISO3:           cc.ISO3,
			Currency:       cc.Currency,
			Symbol:         e.currencySymbol(cc.Currency),
			PolicyRate:     cEnt.BaseStats["modern:stat:policy_rate"],
			OwnedPrincipal: held.principal,
			BondEntityID:   held.id,
		})
	}

	// Active debt contracts.
	var debts []DebtRow
	if actorID != 0 {
		for _, c := range ws.Contracts.ActiveOutflows() {
			if c.Payer == actorID && (c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt) {
				debts = append(debts, DebtRow{
					ContractID:   c.ID,
					Kind:         c.Kind,
					MonthlyAmt:   c.Amount,
					Arrears:      c.ArrearsAmount,
					Currency:     c.Resource,
					Symbol:       e.currencySymbol(c.Resource),
					MissedStreak: c.MissedStreak,
				})
			}
		}
	}

	return MarketsView{Equities: equities, Bonds: bonds, Debts: debts}
}

// QueryCharacter projects Tab 3 (Character, Career, and Items).
func (e *Engine) QueryCharacter(lang string) CharacterView {
	ws := e.State
	v := CharacterView{}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor != nil {
		v.Education = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		v.Reputation = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
		v.CreditScore = actor.BaseStats["core:stat:credit_score"]

		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			v.LifestyleTier = pc.LifestyleTier
			v.LifestyleText = e.RenderTextRef(lang, kernel.NewTextRef("modern.lifestyle."+pc.LifestyleTier, nil))
			v.ResidencyMonths = pc.ResidencyMonths
			v.BankruptUntilTick = pc.BankruptUntilTick
			legalStatus := pc.LegalStatus
			if legalStatus == "" {
				legalStatus = modern.LegalStatusClean
			}
			v.LegalStatus = legalStatus
			v.LegalStatusText = e.RenderTextRef(lang, kernel.NewTextRef("modern.legal."+legalStatus, nil))
			v.ComplianceRisk = pc.ComplianceRisk
			v.OffshoreBalanceUSD = pc.OffshoreBalanceUSD
			v.OffshoreJurisdiction = pc.OffshoreJurisdiction
			v.LegalDefenseTier = pc.LegalDefenseTier
			v.IncarceratedUntilTick = pc.IncarceratedUntilTick
			v.BioAgeOffsetYears = pc.BioAgeOffsetYears
			if taxEnt := ws.Entities.Get(pc.TaxResidencyCountryID); taxEnt != nil {
				v.TaxResidencyCountry = e.RenderTextRef(lang, taxEnt.NameRef)
			}
		}
		if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); ok && car.EmployerID != 0 {
			v.Employed = true
			if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
				v.EmployerName = e.RenderTextRef(lang, empEnt.NameRef)
			}
			if def, hasDef := e.Bundle.Careers[car.CareerDefID]; hasDef {
				v.RoleName = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
			} else {
				v.RoleName = car.CareerDefID
			}
			v.RemoteTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.remote."+car.RemoteTier, nil))
			v.SalaryText = FormatCompactMoney(car.MonthlySalary, e.currencySymbol(car.Currency))
			v.TenureMonths = car.TenureMonths
		}
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.To)
			if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
				continue
			}
			if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](itEnt, e.Components, modern.CompItem); ok {
				v.OwnedItems = append(v.OwnedItems, OwnedItemRow{
					EntityID:  itEnt.ID,
					DefID:     ic.DefID,
					Name:      e.RenderTextRef(lang, itEnt.NameRef),
					PriceText: FormatCompactMoney(ic.PurchasePrice, e.currencySymbol(ic.Currency)),
				})
			}
		}
	}

	for _, cdef := range e.Bundle.CareerList() {
		v.Careers = append(v.Careers, CareerOptionRow{
			DefID:         cdef.ID,
			Name:          e.RenderTextRef(lang, kernel.NewTextRef(cdef.NameKey, nil)),
			SectorID:      cdef.SectorID,
			MinEducation:  cdef.MinEducation,
			WageMult:      cdef.WageMult,
			BandwidthCost: cdef.BandwidthCost,
			RemoteTier:    cdef.RemoteTier,
			RemoteText:    e.RenderTextRef(lang, kernel.NewTextRef("modern.remote."+cdef.RemoteTier, nil)),
		})
	}
	return v
}

// QueryWorld projects Tab 4 (Macro Economies & Cities).
func (e *Engine) QueryWorld(lang string) WorldView {
	ws := e.State
	var curCityID kernel.EntityID
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			curCityID = pc.ResidenceCityID
		}
	}

	countries := make([]CountryRow, 0, 6)
	isoByCountry := make(map[kernel.EntityID]string, 6)
	ccyByCountry := make(map[kernel.EntityID]kernel.ResourceID, 6)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !ok {
			continue
		}
		isoByCountry[cid] = cc.ISO3
		ccyByCountry[cid] = cc.Currency
		coalition := cc.RulingCoalition
		if coalition == "" {
			coalition = modern.CoalitionCentrist
		}
		countries = append(countries, CountryRow{
			CountryID:          cid,
			ISO3:               cc.ISO3,
			Name:               e.RenderTextRef(lang, cEnt.NameRef),
			Currency:           cc.Currency,
			Symbol:             e.currencySymbol(cc.Currency),
			GDPGrowth:          cEnt.BaseStats["modern:stat:gdp_growth"],
			Inflation:          cEnt.BaseStats["modern:stat:inflation"],
			PolicyRate:         cEnt.BaseStats["modern:stat:policy_rate"],
			Unemployment:       cEnt.BaseStats["modern:stat:unemployment"],
			FXRate:             ws.Ledger.FXRates[cc.Currency],
			Epoch:              ws.CurrencyEpoch[cc.Currency],
			RulingCoalition:    coalition,
			CoalitionText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.coalition."+coalition, nil)),
			NextElectionTick:   cc.NextElectionTick,
			CapitalControlRate: cc.CapitalControlRate,
			IncomeTaxRate:      cc.IncomeTaxRate,
			CapGainsTaxRate:    cc.CapGainsTaxRate,
		})
	}

	cities := make([]CityRow, 0, 8)
	for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
		ent := ws.Entities.Get(cityID)
		ci, ok, _ := kernel.GetComponent[modern.CityComponent](ent, e.Components, modern.CompCity)
		if !ok {
			continue
		}
		ccy := ccyByCountry[ci.CountryID]
		cities = append(cities, CityRow{
			CityID:        cityID,
			DefID:         ent.DefID,
			Name:          e.RenderTextRef(lang, ent.NameRef),
			CountryISO3:   isoByCountry[ci.CountryID],
			Currency:      ccy,
			Symbol:        e.currencySymbol(ccy),
			Population:    ci.Population,
			MedianWage:    ci.MedianFormalWage,
			COLMult:       ci.CostOfLivingMult,
			PropertyIndex: ci.PropertyIndex,
			RentIndex:     ci.RentIndex,
			IsCurrent:     cityID == curCityID,
		})
	}
	return WorldView{Countries: countries, Cities: cities}
}

func (e *Engine) currencySymbol(r kernel.ResourceID) string {
	if def, ok := e.Bundle.ResourceDef(r); ok && def.Symbol != "" {
		return def.Symbol
	}
	if e.State != nil {
		if def, ok := e.State.Ledger.Defs[r]; ok && def.Symbol != "" {
			return def.Symbol
		}
	}
	return "$"
}

// FormatCompactMoney formats fixed-point minor units (100 = 1.00) using compact SI suffixes ($12.4K, $2.1M).
func FormatCompactMoney(minor kernel.Amount, symbol string) string {
	neg := minor < 0
	absVal := math.Abs(float64(minor)) / 100.0
	sign := ""
	if neg {
		sign = "-"
	}
	switch {
	case absVal >= 1_000_000_000:
		return fmt.Sprintf("%s%s%.2fB", sign, symbol, absVal/1_000_000_000)
	case absVal >= 1_000_000:
		return fmt.Sprintf("%s%s%.2fM", sign, symbol, absVal/1_000_000)
	case absVal >= 10_000:
		return fmt.Sprintf("%s%s%.1fK", sign, symbol, absVal/1_000)
	default:
		return fmt.Sprintf("%s%s%.0f", sign, symbol, absVal)
	}
}
