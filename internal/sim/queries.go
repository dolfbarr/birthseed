package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/household"
)

// HUDView is the top-bar projection consumed by TUI/Web/Godot clients.
type HUDView struct {
	FullName              string
	Nationality           string
	LifeStage             string
	LifeStageText         string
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
	Education             float64
	Reputation            float64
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
	MonthlyIncomeLocal    kernel.Amount
	MonthlyTaxLocal       kernel.Amount
	MonthlyRentLocal      kernel.Amount
	MonthlyLivingLocal    kernel.Amount
	PendingInterrupts     int
	ActiveTimelineName    string
	Mode                  string
	LegalStatus           string
	ComplianceRisk        float64
	OffshoreBalanceUSD    kernel.Amount
	IncarceratedUntilTick kernel.Tick
	BioAgeOffsetYears     float64
}

// OpportunityChoiceRow describes one selectable choice inside the multi-option Opportunity Dialog.
type OpportunityChoiceRow struct {
	ID      string
	Label   string
	Summary string
}

// OpportunityRow is one rendered desk opportunity card with multi-option decision choices.
type OpportunityRow struct {
	ID        string
	Kind      string
	KindLabel string
	Title     string
	Detail    string
	PriceText string
	Pinned    bool
	ExpiresIn kernel.Tick
	Locked    bool
	Choices   []OpportunityChoiceRow
}

// ChronicleRow is one localized chronicle feed line with sentiment Tone ("good", "bad", or "").
type ChronicleRow struct {
	Tick     kernel.Tick
	Date     string
	Category string
	Tone     string
	Text     string
	Cause    string
}

// DeskView projects View 1 (Life): Opportunities, personal Life Story, and separate World News.
type DeskView struct {
	Opportunities []OpportunityRow
	Chronicle     []ChronicleRow
	WorldNews     []ChronicleRow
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

// CareerOptionRow projects a pack career role for the Career tab with human-readable salary and workload.
type CareerOptionRow struct {
	DefID         string
	Name          string
	SectorID      string
	SectorText    string
	MinEducation  float64
	WageMult      float64
	EstSalaryText string
	BandwidthCost int
	WorkloadText  string
	RemoteTier    string
	RemoteText    string
}

// OwnedItemRow projects an owned durable item instance.
type OwnedItemRow struct {
	EntityID     kernel.EntityID
	DefID        string
	Name         string
	CategoryText string
	PriceText    string
	UpkeepText   string
	BonusesText  string
}

// PropertyRow projects an owned residential or rental property for the My Stuff & Shop tab.
type PropertyRow struct {
	EntityID        kernel.EntityID
	Name            string
	CityName        string
	ValueText       string
	IsPrimary       bool
	ManagedByAgency bool
}

// CatalogItemRow projects one purchasable shop item from packs/modern-2026/items.yaml.
type CatalogItemRow struct {
	DefID        string
	Name         string
	CategoryText string
	PriceLocal   kernel.Amount
	PriceText    string
	UpkeepText   string
	BonusesText  string
	AlreadyOwned bool
}

// ItemsView projects the dedicated My Stuff & Shop tab (Owned Gear, Homes/Rentals, and Shop Catalog).
type ItemsView struct {
	CashLocal       kernel.Amount
	CashSymbol      string
	OwnedItems      []OwnedItemRow
	OwnedProperties []PropertyRow
	Catalog         []CatalogItemRow
}

// CharacterView projects the Character Profile Frame, Budget, Career, Journal History, and Items.
type CharacterView struct {
	FullName               string
	Nationality            string
	BirthCityName          string
	ResidenceCityName      string
	ResidenceCountryName   string
	BackgroundText         string
	LifeStage              string
	LifeStageText          string
	AgeYears               int
	TraitsText             []string
	RevealedCongenitalText []string
	EduSoftCap             float64
	AboveEduSoftCap        bool
	SocialSoftCap          float64
	AboveSocialSoftCap     bool
	Innate                 modern.InnateAttributes
	IsSandbox              bool
	Education              float64
	Reputation             float64
	CreditScore            float64
	LifestyleTier          string
	LifestyleText          string
	ResidencyMonths        int
	ResidencyText          string
	TaxResidencyCountry    string
	BankruptUntilTick      kernel.Tick
	LegalStatus            string
	LegalStatusText        string
	ComplianceRisk         float64
	OffshoreBalanceUSD     kernel.Amount
	OffshoreJurisdiction   string
	LegalDefenseTier       int
	IncarceratedUntilTick  kernel.Tick
	BioAgeOffsetYears      float64
	CashLocal              kernel.Amount
	CashSymbol             string
	MonthlyIncomeLocal     kernel.Amount
	MonthlyTaxLocal        kernel.Amount
	MonthlyRentLocal       kernel.Amount
	MonthlyLivingLocal     kernel.Amount
	Employed               bool
	EmployerName           string
	RoleName               string
	RemoteTierText         string
	SalaryText             string
	TenureMonths           int
	TenureText             string
	Careers                []CareerOptionRow
	OwnedItems             []OwnedItemRow
	JournalHistory         []modern.JournalPoint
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

// WorldView projects Global Economies, Cities, and Global Macro Chronicle.
type WorldView struct {
	Countries      []CountryRow
	Cities         []CityRow
	WorldChronicle []ChronicleRow
}

// SocialContactRow projects a family member, social contact, or cohort peer for the Social tab.
type SocialContactRow struct {
	PersonID     kernel.EntityID
	Name         string
	Nationality  string
	Relation     string
	RelationText string
	AgeYears     int
	CityName     string
	Strength     float64
	NetWorthUSD  kernel.Amount
	IsPeer       bool
	Alive        bool
	Traits       []string
	TraitsText   []string
}

// SocialView projects contacts, family, and cohort peers.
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

// SuccessionHeirRow projects a potential heir or successor for the End-of-Life & Succession screen.
type SuccessionHeirRow struct {
	PersonID     kernel.EntityID
	Name         string
	Nationality  string
	RelationText string
	AgeYears     int
	CityName     string
	NetWorthUSD  kernel.Amount
	Eligible     bool
}

// LifeSummaryView projects the End-of-Life biography, trajectory, and eligible heirs for succession.
type LifeSummaryView struct {
	FullName         string
	Nationality      string
	BirthCityName    string
	FinalCityName    string
	FinalCountryName string
	AgeYears         int
	Alive            bool
	Retired          bool
	DeathCauseKey    string
	DeathCauseText   string
	FinalNetWorthUSD kernel.Amount
	PeakCashUSD      kernel.Amount
	Education        float64
	Reputation       float64
	InheritanceTax   float64
	Heirs            []SuccessionHeirRow
	Milestones       []ChronicleRow
	JournalHistory   []modern.JournalPoint
}

// QueryLifeSummary builds the End-of-Life / Succession biography and ordered list of eligible heirs.
func (e *Engine) QueryLifeSummary(lang string) LifeSummaryView {
	ws := e.State
	v := LifeSummaryView{}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	v.FullName = e.RenderTextRef(lang, actor.NameRef)
	v.Alive = actor.Alive
	v.FinalNetWorthUSD = e.NetWorthUSD(actor.ID)
	v.Education = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	v.Reputation = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)

	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		v.AgeYears = pc.AgeYears
		v.Retired = pc.Retired
		if !actor.Alive {
			causeKey := pc.DeathCauseKey
			if causeKey == "" {
				causeKey = "unknown"
			}
			v.DeathCauseKey = causeKey
			v.DeathCauseText = e.RenderTextRef(lang, kernel.NewTextRef("modern.death_cause."+causeKey, nil))
		}
		v.Nationality = pc.NationalityEN
		if lang == "ru" && pc.NationalityRU != "" {
			v.Nationality = pc.NationalityRU
		}
		if bEnt := ws.Entities.Get(pc.BirthCityID); bEnt != nil {
			v.BirthCityName = e.RenderTextRef(lang, bEnt.NameRef)
		}
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			v.FinalCityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			v.FinalCountryName = e.RenderTextRef(lang, ctEnt.NameRef)
		}
		if txEnt := ws.Entities.Get(pc.TaxResidencyCountryID); txEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](txEnt, e.Components, modern.CompCountry); hasCC {
				v.InheritanceTax = cc.InheritanceTaxRate
			}
		}
		v.JournalHistory = slices.Clone(pc.JournalHistory)
		for _, pt := range pc.JournalHistory {
			if pt.CashUSD > v.PeakCashUSD {
				v.PeakCashUSD = pt.CashUSD
			}
		}
	}

	// Gather heirs in family priority order: Children -> Spouse -> Peers -> Friends.
	seen := map[kernel.EntityID]bool{actor.ID: true}
	var eligible, ineligible []SuccessionHeirRow
	addHeirs := func(kind string) {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			otherID := edge.OtherEnd(actor.ID)
			if seen[otherID] {
				continue
			}
			ent := ws.Entities.Get(otherID)
			if ent == nil || ent.Kind != kernel.KindPerson {
				continue
			}
			seen[otherID] = true
			hpc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
			cityName := ""
			if cEnt := ws.Entities.Get(hpc.ResidenceCityID); cEnt != nil {
				cityName = e.RenderTextRef(lang, cEnt.NameRef)
			}
			nat := hpc.NationalityEN
			if lang == "ru" && hpc.NationalityRU != "" {
				nat = hpc.NationalityRU
			}
			relKey := kind
			if hpc.IsPeer && kind == kernel.RelPeer {
				relKey = "peer"
			}
			row := SuccessionHeirRow{
				PersonID:     otherID,
				Name:         e.RenderTextRef(lang, ent.NameRef),
				Nationality:  nat,
				RelationText: e.RenderTextRef(lang, kernel.NewTextRef("modern.rel."+relKey, nil)),
				AgeYears:     hpc.AgeYears,
				CityName:     cityName,
				NetWorthUSD:  e.NetWorthUSD(otherID),
				Eligible:     ent.Alive && hpc.AgeYears >= 18,
			}
			if row.Eligible {
				eligible = append(eligible, row)
			} else {
				ineligible = append(ineligible, row)
			}
		}
	}
	for _, k := range []string{kernel.RelChild, kernel.RelSpouse, kernel.RelPeer, kernel.RelFriend} {
		addHeirs(k)
	}
	v.Heirs = append(eligible, ineligible...)

	// Gather up to 8 personal biography milestones (newest first), strictly excluding global World News.
	for i := len(ws.Chronicle) - 1; i >= 0 && len(v.Milestones) < 8; i-- {
		entry := ws.Chronicle[i]
		if isWorldNewsEntry(entry) {
			continue
		}
		v.Milestones = append(v.Milestones, ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.Format(entry.Tick),
			Category: entry.Category,
			Text:     e.RenderTextRef(lang, entry.Text),
		})
	}
	return v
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

// QuerySocial returns the active actor's social graph and 3 cohort peers.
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
		nat := pc.NationalityEN
		if lang == "ru" && pc.NationalityRU != "" {
			nat = pc.NationalityRU
		}
		traitsText := make([]string, 0, len(pc.Traits))
		for _, tr := range pc.Traits {
			traitsText = append(traitsText, e.RenderTextRef(lang, kernel.NewTextRef("modern.trait."+tr, nil)))
		}
		relKind := rel.Kind
		if pc.IsPeer || isPeer {
			relKind = "peer"
		}
		row := SocialContactRow{
			PersonID:     otherID,
			Name:         e.RenderTextRef(lang, ent.NameRef),
			Nationality:  nat,
			Relation:     rel.Kind,
			RelationText: e.RenderTextRef(lang, kernel.NewTextRef("modern.rel."+relKind, nil)),
			AgeYears:     pc.AgeYears,
			CityName:     cityName,
			Strength:     rel.Strength,
			NetWorthUSD:  e.NetWorthUSD(otherID),
			IsPeer:       pc.IsPeer || isPeer,
			Alive:        ent.Alive,
			Traits:       slices.Clone(pc.Traits),
			TraitsText:   traitsText,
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
	v.Education = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	v.Reputation = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	v.NetWorthUSD = e.NetWorthUSD(actor.ID)

	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if hasPC {
		v.FullName = e.RenderTextRef(lang, actor.NameRef)
		v.Nationality = pc.NationalityEN
		if lang == "ru" && pc.NationalityRU != "" {
			v.Nationality = pc.NationalityRU
		}
		v.AgeYears = pc.AgeYears
		v.LifeStage = lifeStageKey(pc.AgeYears)
		v.LifeStageText = e.RenderTextRef(lang, kernel.NewTextRef("modern.stage."+v.LifeStage, nil))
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

		var city modern.CityComponent
		var hasCity bool
		if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			v.CityName = e.RenderTextRef(lang, cityEnt.NameRef)
			city, hasCity, _ = kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)
		}
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			v.CountryName = e.RenderTextRef(lang, cEnt.NameRef)
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok {
				v.CountryISO3 = cc.ISO3
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
				if hasCity {
					ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
					rentL, livL, _ := household.EstimateMonthlyLivingCost(ws, city, cc, pc, ownsPrimary)
					v.MonthlyRentLocal = rentL
					v.MonthlyLivingLocal = livL
				}
				if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
					v.MonthlyIncomeLocal = car.MonthlySalary
					taxBps := int64(math.Round(cc.IncomeTaxRate * 10_000))
					v.MonthlyTaxLocal, _ = kernel.MulDiv(car.MonthlySalary, taxBps, 10_000)
				}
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
		priceTxt := FormatHumanMoney(o.Price, sym)
		if o.Price <= 0 {
			priceTxt = "Free"
			if lang == "ru" {
				priceTxt = "Бесплатно"
			}
		}
		exp := o.ExpiresAt - ws.Clock.Tick
		if exp < 0 {
			exp = 0
		}
		opps = append(opps, OpportunityRow{
			ID:        o.ID,
			Kind:      o.Kind,
			KindLabel: e.RenderTextRef(lang, kernel.NewTextRef("modern.opp_kind."+o.Kind, nil)),
			Title:     e.RenderTextRef(lang, o.Title),
			Detail:    e.RenderTextRef(lang, o.Detail),
			PriceText: priceTxt,
			Pinned:    o.Pinned,
			ExpiresIn: exp,
			Locked:    locked,
			Choices:   e.buildOpportunityChoices(lang, o, sym),
		})
	}

	// Strictly separate personal Life Story from global World News (politics, central banks, global tech waves, firm defaults).
	chron := make([]ChronicleRow, 0, chronicleLimit)
	worldNews := make([]ChronicleRow, 0, chronicleLimit)
	for i := len(ws.Chronicle) - 1; i >= 0 && (len(chron) < chronicleLimit || len(worldNews) < chronicleLimit); i-- {
		entry := ws.Chronicle[i]
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRef(lang, *entry.Cause)
		}
		row := ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.Format(entry.Tick),
			Category: entry.Category,
			Tone:     chronicleTone(entry.Text.Key),
			Text:     e.RenderTextRef(lang, entry.Text),
			Cause:    cause,
		}
		if isWorldNewsEntry(entry) {
			if len(worldNews) < chronicleLimit {
				worldNews = append(worldNews, row)
			}
		} else if len(chron) < chronicleLimit {
			chron = append(chron, row)
		}
	}
	return DeskView{
		Opportunities: opps,
		Chronicle:     chron,
		WorldNews:     worldNews,
		LockedByIntr:  locked,
	}
}

// chronicleTone classifies a chronicle entry key as "good" (positive highlight), "bad" (warning/negative highlight), or "" (neutral).
func chronicleTone(key string) string {
	switch key {
	case "modern.chron.born", "modern.chron.started_school", "modern.chron.came_of_age",
		"modern.chron.promoted", "modern.chron.hired", "modern.chron.business_started",
		"modern.chron.business_exit", "modern.chron.married", "modern.chron.child_born",
		"modern.chron.world_boom_hit", "modern.chron.world_tech_tailwind",
		"modern.chron.trial_acquitted", "modern.chron.released_prison",
		"modern.chron.lobby_success", "modern.chron.biotech_therapy",
		"modern.chron.opportunity", "modern.chron.milestone_peers":
		return "good"
	case "modern.chron.burnout", "modern.chron.bankruptcy", "modern.chron.job_lost",
		"modern.chron.job_rejected", "modern.chron.business_failed", "modern.chron.tax_audit",
		"modern.chron.rival_reaction", "modern.chron.divorced", "modern.chron.death",
		"modern.chron.incarcerated", "modern.chron.contract_default",
		"modern.chron.lobby_failed", "modern.chron.world_inflation_hit",
		"modern.chron.world_recession_hit", "modern.chron.exit_tax":
		return "bad"
	default:
		return ""
	}
}

// QueryItems projects owned gear, owned residential/rental properties, and the full bilingual shop catalog.
func (e *Engine) QueryItems(lang string) ItemsView {
	ws := e.State
	ru := lang == "ru"
	v := ItemsView{CashSymbol: "$"}
	if ws.ActiveActorID == 0 {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	fx := 1.0
	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasCC {
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
				if r := ws.Ledger.FXRates[cc.Currency]; r > 0 {
					fx = r
				}
			}
		}
	}

	itemCategoryLabel := func(cat string) string {
		switch cat {
		case "gear":
			if ru {
				return "Техника"
			}
			return "Gear"
		case "transport":
			if ru {
				return "Транспорт"
			}
			return "Transport"
		case "health":
			if ru {
				return "Здоровье"
			}
			return "Health"
		case "credential":
			if ru {
				return "Обучение"
			}
			return "Education"
		case "luxury":
			if ru {
				return "Статус"
			}
			return "Luxury"
		case "utility":
			if ru {
				return "Дом"
			}
			return "Home"
		default:
			if ru {
				return "Вещь"
			}
			return "Item"
		}
	}

	itemBonusesText := func(def kernel.ItemDef) string {
		var parts []string
		for _, m := range def.GrantedModifiers {
			lbl := string(m.Stat)
			switch m.Stat {
			case "core:stat:education":
				lbl = "Education"
				if ru {
					lbl = "Образование"
				}
			case "core:stat:reputation":
				lbl = "Reputation"
				if ru {
					lbl = "Репутация"
				}
			case "core:stat:health":
				lbl = "Health"
				if ru {
					lbl = "Здоровье"
				}
			case "core:stat:stress":
				lbl = "Stress"
				if ru {
					lbl = "Стресс"
				}
			}
			parts = append(parts, fmt.Sprintf("%s %+.0f", lbl, m.Value))
		}
		return strings.Join(parts, " · ")
	}

	ownedDefSet := make(map[string]bool)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindItem:
			ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, e.Components, modern.CompItem)
			if !ok {
				continue
			}
			ownedDefSet[ic.DefID] = true
			sym := e.currencySymbol(ic.Currency)
			upkeep := ""
			if ic.UpkeepMonthly > 0 {
				perMo := "/mo"
				if ru {
					perMo = "/мес."
				}
				upkeep = FormatHumanMoney(ic.UpkeepMonthly, sym) + perMo
			}
			catTxt := ""
			bonusTxt := ""
			if e.Bundle != nil {
				if def, hasDef := e.Bundle.Items[ic.DefID]; hasDef {
					catTxt = itemCategoryLabel(def.Category)
					bonusTxt = itemBonusesText(def)
				}
			}
			v.OwnedItems = append(v.OwnedItems, OwnedItemRow{
				EntityID:     ent.ID,
				DefID:        ic.DefID,
				Name:         e.RenderTextRef(lang, ent.NameRef),
				CategoryText: catTxt,
				PriceText:    FormatHumanMoney(ic.PurchasePrice, sym),
				UpkeepText:   upkeep,
				BonusesText:  bonusTxt,
			})
		case kernel.KindProperty:
			prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
			if !ok {
				continue
			}
			cityName := ""
			if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
				cityName = e.RenderTextRef(lang, cEnt.NameRef)
			}
			v.OwnedProperties = append(v.OwnedProperties, PropertyRow{
				EntityID:        ent.ID,
				Name:            e.RenderTextRef(lang, ent.NameRef),
				CityName:        cityName,
				ValueText:       FormatHumanMoney(prop.CurrentValue, e.currencySymbol(prop.Currency)),
				IsPrimary:       prop.IsPrimary,
				ManagedByAgency: prop.ManagedByAgency,
			})
		default:
		}
	}

	if e.Bundle != nil {
		ids := make([]string, 0, len(e.Bundle.Items))
		for id := range e.Bundle.Items {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		for _, id := range ids {
			def := e.Bundle.Items[id]
			priceLoc := kernel.Amount(math.Round(float64(def.BasePrice) * fx))
			if priceLoc < 100 {
				priceLoc = 100
			}
			upkeepTxt := ""
			if def.UpkeepPerMonth > 0 {
				upLoc := kernel.Amount(math.Round(float64(def.UpkeepPerMonth) * fx))
				perMo := "/mo"
				if ru {
					perMo = "/мес."
				}
				upkeepTxt = FormatHumanMoney(upLoc, v.CashSymbol) + perMo
			}
			v.Catalog = append(v.Catalog, CatalogItemRow{
				DefID:        def.ID,
				Name:         e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
				CategoryText: itemCategoryLabel(def.Category),
				PriceLocal:   priceLoc,
				PriceText:    FormatHumanMoney(priceLoc, v.CashSymbol),
				UpkeepText:   upkeepTxt,
				BonusesText:  itemBonusesText(def),
				AlreadyOwned: ownedDefSet[def.ID],
			})
		}
	}
	return v
}

// isWorldNewsEntry classifies global macro, politics, FX redenomination, global tech wave transitions,
// and background AI firm closures as World News so they never mix into the character's personal Life Story.
func isWorldNewsEntry(entry kernel.ChronicleEntry) bool {
	switch entry.Text.Key {
	case "modern.chron.tech_wave_phase", "modern.chron.firm_bankrupt", "modern.chron.election",
		"modern.chron.capital_controls", "modern.chron.policy_rate", "modern.chron.redenom",
		"modern.chron.contract_default", "modern.chron.country_promoted":
		return true
	case "modern.chron.lobby_success", "modern.chron.lobby_failed", "modern.chron.biotech_therapy":
		return false
	}
	switch entry.Category {
	case "macro", "fx", "politics":
		return true
	default:
		return false
	}
}

// FormatInterruptChoiceEffects returns a clean, human-readable summary of the real simulation effects
// applied by storyletID + choiceID (sourced directly from pack storylet definitions).
func (e *Engine) FormatInterruptChoiceEffects(lang, storyletID, choiceID string) string {
	ru := lang == "ru"
	if storyletID == "tax_enforcement_hearing" {
		if choiceID == "settle_fine" {
			if ru {
				return "Оплата штрафа (25% офшора / мин. $25,000) · Снятие обвинений"
			}
			return "Pay compliance fine (25% offshore / min $25,000) · Clear indictment"
		}
		if choiceID == "contest_trial" {
			if ru {
				return "Судебное разбирательство · Победа снимает обвинения, поражение — 12 мес. заключения"
			}
			return "Court trial · Acquittal clears charges, loss brings 12-month custody"
		}
	}
	if storyletID == "autopilot_guardrail" {
		if ru {
			return "Поставить на паузу для проверки здоровья, стресса и финансов"
		}
		return "Pause simulation to review your health, stress, and finances"
	}
	if e.Bundle == nil {
		return ""
	}
	st, ok := e.Bundle.Storylets[storyletID]
	if !ok {
		return ""
	}
	var ch *modern.StoryletChoiceDef
	for i := range st.Choices {
		if st.Choices[i].ID == choiceID {
			ch = &st.Choices[i]
			break
		}
	}
	if ch == nil {
		return ""
	}
	var parts []string
	if ch.CostUSD > 0 {
		if ru {
			parts = append(parts, "Стоимость "+FormatHumanMoney(ch.CostUSD, "$"))
		} else {
			parts = append(parts, "Cost "+FormatHumanMoney(ch.CostUSD, "$"))
		}
	} else if ch.CashDeltaUSD > 0 {
		if ru {
			parts = append(parts, "Доход +"+FormatHumanMoney(ch.CashDeltaUSD, "$"))
		} else {
			parts = append(parts, "Cash +"+FormatHumanMoney(ch.CashDeltaUSD, "$"))
		}
	}
	addDelta := func(val float64, enName, ruName string) {
		if val == 0 {
			return
		}
		name := enName
		if ru {
			name = ruName
		}
		parts = append(parts, fmt.Sprintf("%s %+.0f", name, val))
	}
	stressDelta := ch.StressDelta
	if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); hasPC {
			stressDelta += modern.TraitStressDelta(pc.Traits, ch.TraitAffinity, ch.TraitConflict)
		}
	}
	addDelta(ch.HealthDelta, "Health", "Здоровье")
	addDelta(stressDelta, "Stress", "Стресс")
	addDelta(ch.EducationDelta, "Education", "Образование")
	addDelta(ch.ReputationDelta, "Reputation", "Репутация")
	addDelta(ch.CreditDelta, "Credit", "Кредит")
	if ch.GrantTrait != "" {
		traitName := e.RenderTextRef(lang, kernel.NewTextRef("modern.trait."+ch.GrantTrait, nil))
		if ru {
			parts = append(parts, "Черта: "+traitName)
		} else {
			parts = append(parts, "Trait: "+traitName)
		}
	}
	if len(parts) == 0 {
		if ru {
			return "Без изменений параметров"
		}
		return "No stat changes"
	}
	return strings.Join(parts, " · ")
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
	var curCity modern.CityComponent
	var curCC modern.CountryComponent
	var hasCurGeo bool
	if actor != nil {
		v.FullName = e.RenderTextRef(lang, actor.NameRef)
		v.Education = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		v.Reputation = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
		v.CreditScore = actor.BaseStats["core:stat:credit_score"]

		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			v.AgeYears = pc.AgeYears
			v.LifeStage = lifeStageKey(pc.AgeYears)
			v.LifeStageText = e.RenderTextRef(lang, kernel.NewTextRef("modern.stage."+v.LifeStage, nil))
			v.Nationality = pc.NationalityEN
			if lang == "ru" && pc.NationalityRU != "" {
				v.Nationality = pc.NationalityRU
			}
			for _, tr := range pc.Traits {
				v.TraitsText = append(v.TraitsText, e.RenderTextRef(lang, kernel.NewTextRef("modern.trait."+tr, nil)))
			}
			v.IsSandbox = pc.Mode == modern.LaunchModeCustomBirth
			v.Innate = pc.Innate.Normalized()
			v.EduSoftCap = modern.SoftCapFor(v.Innate.Intellect)
			v.AboveEduSoftCap = actor.BaseStats["core:stat:education"] > v.EduSoftCap
			v.SocialSoftCap = modern.SoftCapFor(v.Innate.Charisma)
			v.AboveSocialSoftCap = actor.BaseStats["core:stat:reputation"] > v.SocialSoftCap
			congList := pc.RevealedCongenital
			if v.IsSandbox {
				congList = pc.CongenitalTraits
			}
			for _, ctr := range congList {
				v.RevealedCongenitalText = append(v.RevealedCongenitalText, e.RenderTextRef(lang, kernel.NewTextRef("modern.congenital."+ctr, nil)))
			}
			bgKey := pc.StartingWealthTier
			if bgKey == "" {
				bgKey = "middle"
			}
			v.BackgroundText = e.RenderTextRef(lang, kernel.NewTextRef("modern.background."+bgKey, nil))
			if bEnt := ws.Entities.Get(pc.BirthCityID); bEnt != nil {
				v.BirthCityName = e.RenderTextRef(lang, bEnt.NameRef)
			}
			if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
				v.ResidenceCityName = e.RenderTextRef(lang, cEnt.NameRef)
				curCity, hasCurGeo, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
			}
			if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
				v.ResidenceCountryName = e.RenderTextRef(lang, ctEnt.NameRef)
				if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); hasCC {
					curCC = cc
					v.CashSymbol = e.currencySymbol(cc.Currency)
					v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
					if hasCurGeo {
						ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
						rentL, livL, _ := household.EstimateMonthlyLivingCost(ws, curCity, curCC, pc, ownsPrimary)
						v.MonthlyRentLocal = rentL
						v.MonthlyLivingLocal = livL
					}
				}
			}
			v.LifestyleTier = pc.LifestyleTier
			v.LifestyleText = e.RenderTextRef(lang, kernel.NewTextRef("modern.lifestyle."+pc.LifestyleTier, nil))
			v.ResidencyMonths = pc.ResidencyMonths
			v.ResidencyText = FormatHumanDuration(pc.ResidencyMonths, lang)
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
			v.JournalHistory = slices.Clone(pc.JournalHistory)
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
			} else if car.CareerDefID == "direct_offer" {
				v.RoleName = e.RenderTextRef(lang, kernel.NewTextRef("modern.career.direct_offer", nil))
			} else {
				v.RoleName = car.CareerDefID
			}
			v.RemoteTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.remote."+car.RemoteTier, nil))
			v.SalaryText = FormatHumanMoney(car.MonthlySalary, e.currencySymbol(car.Currency))
			v.TenureMonths = car.TenureMonths
			v.TenureText = FormatHumanDuration(car.TenureMonths, lang)
			v.MonthlyIncomeLocal = car.MonthlySalary
			if hasCurGeo {
				taxBps := int64(math.Round(curCC.IncomeTaxRate * 10_000))
				v.MonthlyTaxLocal, _ = kernel.MulDiv(car.MonthlySalary, taxBps, 10_000)
			}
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
					PriceText: FormatHumanMoney(ic.PurchasePrice, e.currencySymbol(ic.Currency)),
				})
			}
		}
	}

	perMonth := "/month"
	if lang == "ru" {
		perMonth = "/мес."
	}
	for _, cdef := range e.Bundle.CareerList() {
		estSal := ""
		if hasCurGeo && curCity.MedianFormalWage > 0 {
			scaledWage := modern.ScaledNominalAmount(curCity.MedianFormalWage, curCC.CPIIndex, ws.RedenomFactor[curCC.Currency])
			bps := int64(math.Round(cdef.WageMult * 10_000))
			if sal, err := kernel.MulDiv(scaledWage, bps, 10_000); err == nil {
				estSal = FormatHumanMoney(sal, e.currencySymbol(curCC.Currency)) + perMonth
			}
		}
		wlKey := "standard"
		if cdef.BandwidthCost <= 44 {
			wlKey = "light"
		} else if cdef.BandwidthCost >= 50 {
			wlKey = "demanding"
		}
		v.Careers = append(v.Careers, CareerOptionRow{
			DefID:         cdef.ID,
			Name:          e.RenderTextRef(lang, kernel.NewTextRef(cdef.NameKey, nil)),
			SectorID:      cdef.SectorID,
			SectorText:    e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+cdef.SectorID, nil)),
			MinEducation:  cdef.MinEducation,
			WageMult:      cdef.WageMult,
			EstSalaryText: estSal,
			BandwidthCost: cdef.BandwidthCost,
			WorkloadText:  e.RenderTextRef(lang, kernel.NewTextRef("modern.workload."+wlKey, nil)),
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
		cpi := 1.0
		if cEnt := ws.Entities.Get(ci.CountryID); cEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasCC {
				cpi = cc.CPIIndex
			}
		}
		cities = append(cities, CityRow{
			CityID:        cityID,
			DefID:         ent.DefID,
			Name:          e.RenderTextRef(lang, ent.NameRef),
			CountryISO3:   isoByCountry[ci.CountryID],
			Currency:      ccy,
			Symbol:        e.currencySymbol(ccy),
			Population:    ci.Population,
			MedianWage:    modern.ScaledNominalAmount(ci.MedianFormalWage, cpi, ws.RedenomFactor[ccy]),
			COLMult:       ci.CostOfLivingMult,
			PropertyIndex: ci.PropertyIndex,
			RentIndex:     ci.RentIndex,
			IsCurrent:     cityID == curCityID,
		})
	}
	worldChron := make([]ChronicleRow, 0, 14)
	for i := len(ws.Chronicle) - 1; i >= 0 && len(worldChron) < 14; i-- {
		entry := ws.Chronicle[i]
		if !isWorldNewsEntry(entry) {
			continue
		}
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRef(lang, *entry.Cause)
		}
		worldChron = append(worldChron, ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.Format(entry.Tick),
			Category: entry.Category,
			Text:     e.RenderTextRef(lang, entry.Text),
			Cause:    cause,
		})
	}
	return WorldView{Countries: countries, Cities: cities, WorldChronicle: worldChron}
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

// FormatCompactMoney formats fixed-point minor units (100 = 1.00) using compact readable currency.
func FormatCompactMoney(minor kernel.Amount, symbol string) string {
	return FormatHumanMoney(minor, symbol)
}

// FormatHumanMoney formats fixed-point minor units (100 = 1.00) into clean human-readable currency
// with thousands separators ($12,450, €4,510, -$380) and compact M/B suffixes for large sums.
func FormatHumanMoney(minor kernel.Amount, symbol string) string {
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
	default:
		whole := int64(math.Round(absVal))
		return fmt.Sprintf("%s%s%s", sign, symbol, formatWithCommas(whole))
	}
}

func formatWithCommas(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append(parts, s[len(s)-3:])
		s = s[:len(s)-3]
	}
	parts = append(parts, s)
	slices.Reverse(parts)
	return strings.Join(parts, ",")
}

// FormatHumanDuration renders a month count as natural years and months ("3 years, 2 months" / "3 г. 2 мес.").
func FormatHumanDuration(months int, lang string) string {
	if months <= 0 {
		if lang == "ru" {
			return "меньше месяца"
		}
		return "< 1 month"
	}
	y := months / 12
	m := months % 12
	if lang == "ru" {
		switch {
		case y > 0 && m > 0:
			return fmt.Sprintf("%d г. %d мес.", y, m)
		case y > 0:
			return fmt.Sprintf("%d г.", y)
		default:
			return fmt.Sprintf("%d мес.", m)
		}
	}
	switch {
	case y > 0 && m > 0:
		return fmt.Sprintf("%dy %dm", y, m)
	case y > 0:
		if y == 1 {
			return "1 year"
		}
		return fmt.Sprintf("%d years", y)
	default:
		if m == 1 {
			return "1 month"
		}
		return fmt.Sprintf("%d months", m)
	}
}

func lifeStageKey(age int) string {
	switch {
	case age < 6:
		return "childhood"
	case age < 13:
		return "school"
	case age < 18:
		return "teen"
	case age < 60:
		return "adult"
	default:
		return "elder"
	}
}

func (e *Engine) actorOwnsPrimaryHome(actorID, cityID kernel.EntityID) bool {
	for _, edge := range e.State.Graph.Outgoing(actorID, kernel.RelOwns) {
		target := e.State.Entities.Get(edge.To)
		if target == nil || !target.Alive || target.Kind != kernel.KindProperty {
			continue
		}
		if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](target, e.Components, modern.CompProperty); ok && prop.IsPrimary && prop.CityID == cityID {
			return true
		}
	}
	return false
}

func (e *Engine) buildOpportunityChoices(lang string, o kernel.Opportunity, sym string) []OpportunityChoiceRow {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	costFull := FormatHumanMoney(o.Price, sym)
	costHalf := FormatHumanMoney(o.Price/2, sym)
	if o.Price <= 0 {
		costFull = pick("Free", "Бесплатно")
		costHalf = pick("Free", "Бесплатно")
	}
	switch o.Kind {
	case "job_offer":
		return []OpportunityChoiceRow{
			{ID: "full", Label: pick("Accept Full-Time Offer", "Принять предложение"), Summary: pick("Start working immediately at competitive local pay", "Начать работу сразу на полной ставке")},
			{ID: "light", Label: pick("Take Advisory / Part-Time", "Взять частичную занятость"), Summary: pick("Lighter workload, lower stress, +Reputation", "Меньше нагрузка и стресс, +Репутация")},
			{ID: "pass", Label: pick("Decline & Rest", "Отказаться и отдохнуть"), Summary: pick("Skip this offer (-3 Stress)", "Пропустить предложение (-3 стресса)")},
		}
	case "skill_grant":
		return []OpportunityChoiceRow{
			{ID: "full", Label: pick("Enroll Full Program ("+costFull+")", "Пройти полный курс ("+costFull+")"), Summary: pick("+8 Education, career boost", "+8 к образованию, рост перспектив")},
			{ID: "light", Label: pick("Audit Self-Paced ("+costHalf+")", "Сокращённый формат ("+costHalf+")"), Summary: pick("+4 Education, half cost, zero stress", "+4 к образованию, полцены, без стресса")},
			{ID: "pass", Label: pick("Skip For Now", "Отложить"), Summary: pick("Save cash & rest (-3 Stress)", "Сохранить деньги и отдохнуть (-3 стресса)")},
		}
	case "cultural_exchange":
		return []OpportunityChoiceRow{
			{ID: "full", Label: pick("Join Full Immersion ("+costFull+")", "Поехать по полной программе ("+costFull+")"), Summary: pick("+5 Education, +6 Reputation, -6 Stress", "+5 к образованию, +6 к репутации, -6 стресса")},
			{ID: "light", Label: pick("Attend Local Workshop ("+costHalf+")", "Посетить локальную встречу ("+costHalf+")"), Summary: pick("+3 Reputation, -3 Stress, half cost", "+3 к репутации, -3 стресса, полцены")},
			{ID: "pass", Label: pick("Stay Home & Relax", "Остаться дома"), Summary: pick("Rest quietly (-3 Stress)", "Спокойный отдых (-3 стресса)")},
		}
	case "community_project":
		return []OpportunityChoiceRow{
			{ID: "full", Label: pick("Lead the Initiative (Free)", "Возглавить проект (Бесплатно)"), Summary: pick("+8 Reputation, +2 Education, -2 Stress", "+8 к репутации, +2 к образованию, -2 стресса")},
			{ID: "light", Label: pick("Volunteer One Weekend (Free)", "Помочь на выходных (Бесплатно)"), Summary: pick("+4 Reputation, -4 Stress", "+4 к репутации, -4 стресса")},
			{ID: "pass", Label: pick("Pass & Rest", "Пропустить"), Summary: pick("Take personal downtime (-3 Stress)", "Посвятить время отдыху (-3 стресса)")},
		}
	case "discount_property":
		return []OpportunityChoiceRow{
			{ID: "full", Label: pick("Buy Residence ("+costFull+")", "Купить жильё ("+costFull+")"), Summary: pick("Own primary home — cuts monthly housing costs by 75%", "Своё жильё — снижает расходы на проживание на 75%")},
			{ID: "light", Label: pick("Co-Invest Minority Share ("+costHalf+")", "Войти в долю ("+costHalf+")"), Summary: pick("Half cost, +4 Reputation & investment experience", "Полцены, +4 к репутации и опыт инвестиций")},
			{ID: "pass", Label: pick("Walk Away", "Отказаться"), Summary: pick("Keep cash liquid (-3 Stress)", "Сохранить свободные деньги (-3 стресса)")},
		}
	default: // micro_venture
		return []OpportunityChoiceRow{
			{ID: "full", Label: pick("Launch Full Side Project ("+costFull+")", "Запустить проект полностью ("+costFull+")"), Summary: pick("Higher upside payout + Reputation (with execution odds)", "Высокий доход + Репутация (зависит от навыков)")},
			{ID: "light", Label: pick("Run Small Pilot ("+costHalf+")", "Запустить малый пилот ("+costHalf+")"), Summary: pick("Half cost, lower stress, guaranteed +3 Education", "Полцены, меньше стресса, +3 к образованию")},
			{ID: "pass", Label: pick("Pass & Rest", "Отказаться"), Summary: pick("Keep cash and recharge (-3 Stress)", "Сохранить деньги и отдохнуть (-3 стресса)")},
		}
	}
}

// EstimateCommandExtraMonths returns additional preparation months (0..2) when an action pushes
// beyond the active character's natural aptitude soft cap (e.g. applying for an over-cap career role).
func (e *Engine) EstimateCommandExtraMonths(cmd kernel.CommandEnvelope) int {
	if cmd.Type != CmdApplyJob || e.Bundle == nil {
		return 0
	}
	var p ApplyJobPayload
	if err := json.Unmarshal(cmd.Payload, &p); err != nil {
		return 0
	}
	cdef, ok := e.Bundle.Careers[p.CareerDefID]
	if !ok {
		return 0
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil {
		return 0
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return 0
	}
	return modern.OverCapExtraMonths(cdef.MinEducation, modern.SoftCapFor(pc.Innate.Normalized().Intellect))
}
