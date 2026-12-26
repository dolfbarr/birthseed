package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

const (
	// CmdRetire voluntarily retires an active character aged 55+, unlocking Life Review export.
	CmdRetire = "retire"

	minRetirementAge   = 55
	minFIRERetireAge   = 18
	fireMinNetWorthUSD = kernel.Amount(25_000_000) // $250,000 USD minimum FIRE floor
)

// meetsEarlyFIRECoverage reports whether an actor younger than minRetirementAge satisfies
// Financial Independence (net worth >= 25x annual living expenses with $250k floor, or passive income >= living expenses).
func (e *Engine) meetsEarlyFIRECoverage(state *kernel.WorldState, actorID kernel.EntityID, pc modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent) bool {
	if pc.AgeYears < minFIRERetireAge || state == nil {
		return false
	}
	nwUSD := modern.EstimateNetWorthUSD(state, e.Components, actorID)
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	rentLocal := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, pc.HousingMode, pc.HousingTier, false, false)
	lsCost := kernel.Amount(math.Round(float64(scaledWage) * 0.35 * modern.LifestyleLivingMult(pc.LifestyleTier)))
	monthlyBaseLocal := rentLocal + lsCost
	if monthlyBaseLocal <= 0 && scaledWage > 0 {
		monthlyBaseLocal = scaledWage * 6 / 10
	}
	monthlyUSD := modern.ConvertCurrencyFX(state, monthlyBaseLocal, cc.Currency, state.ReserveCurrency())
	if monthlyUSD < 100_000 { // $1,000/mo floor
		monthlyUSD = 100_000
	}
	annualLivingUSD := monthlyUSD * 12
	fireTargetUSD := annualLivingUSD * 25
	if fireTargetUSD < fireMinNetWorthUSD {
		fireTargetUSD = fireMinNetWorthUSD
	}
	if nwUSD >= fireTargetUSD {
		return true
	}
	// Also allow FIRE if monthly passive inflows (dividends/rent/interest/royalties) already cover >=100% of living expenses.
	var passiveUSD kernel.Amount
	if state.Contracts != nil {
		for _, c := range state.Contracts.InflowsForPayee(actorID) {
			if c.Active && (c.Kind == "rent_income" || c.Kind == "dividend" || c.Kind == "bond_coupon" || c.Kind == "royalty" || c.Kind == "business_dividend") {
				passiveUSD += modern.ConvertCurrencyFX(state, c.Amount, c.Resource, state.ReserveCurrency())
			}
		}
	}
	return passiveUSD >= monthlyUSD && nwUSD >= fireMinNetWorthUSD/2
}

// ErrLifeReviewNotEligible is returned when ExportLifeReviewMarkdown is requested while alive and not retired.
var ErrLifeReviewNotEligible = errors.New("sim: life review export requires death or retirement (age >= 55)")

type retirePlan struct {
	ActorID      kernel.EntityID
	Age          int
	EarlyFIRE    bool
	StatClaimAge int
}

type retireHandler struct {
	eng *Engine
}

func (h *retireHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.Retired {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: "character is already retired",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot retire while incarcerated",
		}
	}
	earlyFIRE := false
	pol := modern.EffectiveCountryPensionPolicy(cc)
	statClaimAge := pol.StatRetireAge
	if statClaimAge < minRetirementAge {
		statClaimAge = minRetirementAge
	}
	if pc.AgeYears < minRetirementAge {
		if h.eng.meetsEarlyFIRECoverage(state, actor.ID, pc, city, cc) {
			earlyFIRE = true
		} else {
			return ActionPlan{}, &ActionBlockedError{
				Status:    wire.ActionStatusAgeLocked,
				MinAge:    minRetirementAge,
				PrereqKey: "modern.prereq.retire_age_or_fire",
				Detail:    fmt.Sprintf("voluntary retirement requires age >= %d (current %d)", minRetirementAge, pc.AgeYears),
			}
		}
	}

	deltas := []PlanDelta{
		{
			Label:     kernel.NewTextRef("modern.delta.status", nil),
			Before:    "Active",
			BeforeRef: textRefPtr("modern.preview.active", nil),
			After:     "Retired",
			AfterRef:  textRefPtr("modern.preview.retired", nil),
			Delta:     "Life Review Unlocked",
			DeltaRef:  textRefPtr("modern.preview.life_review_unlocked", nil),
		},
	}
	if !earlyFIRE && cc.Currency != "" {
		_, _, _, estMonthlyPension := modern.EstimateMonthlyStatePensionBreakdown(state, h.eng.Components, actor.ID, pc, pc.AgeYears)
		actMult := modern.PensionActuarialMultiplier(pc.AgeYears, pol.StatRetireAge)
		penMoney := h.eng.FormatDisplayMoney(estMonthlyPension, cc.Currency)
		if actMult != 1.0 {
			penMoney = fmt.Sprintf("%s (%.0f%%)", penMoney, actMult*100)
		}
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.state_pension", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  penMoney,
			Delta:  "+" + h.eng.FormatDisplayMoney(estMonthlyPension, cc.Currency),
		})
	}
	if ccCar, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); ok && ccCar.EmployerID != 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.bandwidth", nil),
			Before: fmt.Sprintf("%d/%d", pc.BandwidthUsed, pc.BandwidthCap),
			After:  fmt.Sprintf("%d/%d", maxIntSim(pc.BandwidthUsed-ccCar.BandwidthCost, 0), pc.BandwidthCap),
			Delta:  fmt.Sprintf("-%d", ccCar.BandwidthCost),
		})
	}
	return ActionPlan{
		CommandType:      CmdRetire,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData:     retirePlan{ActorID: actor.ID, Age: pc.AgeYears, EarlyFIRE: earlyFIRE, StatClaimAge: statClaimAge},
	}, nil
}

func (h *retireHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(retirePlan)
	if !ok {
		return fmt.Errorf("%w: invalid retire plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if err != nil || !ok {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if pc.Retired {
		return fmt.Errorf("%w: already retired", ErrInvalidCommand)
	}
	if pc.AgeYears < minRetirementAge && !p.EarlyFIRE {
		return fmt.Errorf("%w: retirement requires age >= %d", ErrInvalidCommand, minRetirementAge)
	}

	employed := false
	if cc, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); hasCar && cc.EmployerID != 0 {
		employed = true
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, cc, ws.Clock.Tick, 0)
		for _, rid := range ws.Graph.FindBetween(actor.ID, cc.EmployerID, kernel.RelEmployedBy) {
			ws.Graph.Remove(rid)
		}
		pc.BandwidthUsed = maxIntSim(pc.BandwidthUsed-cc.BandwidthCost, 0)
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompCareer, modern.CareerComponent{})
	}
	if pc.ActiveSideHustle != "" {
		if spec, okH := modern.LookupSideHustle(pc.ActiveSideHustle); okH {
			bw := spec.BWCost
			if employed {
				bw += 4
			}
			pc.BandwidthUsed = maxIntSim(pc.BandwidthUsed-bw, 0)
		}
		pc.ActiveSideHustle = ""
		pc.SideHustleMonths = 0
		pc.TeenWorkRemitShare = 0
	}
	pc.JobSearchActive = false
	pc.NotSeekingJob = true
	pc.ActiveInterview = nil
	pc.JobBoardDefIDs = nil
	pc.UnionActive = false
	pc.UnionSectorID = ""
	pc.Retired = true
	pc.RetiredAtAge = pc.AgeYears
	if p.EarlyFIRE && p.StatClaimAge > pc.AgeYears {
		pc.PensionClaimAge = p.StatClaimAge
	} else {
		pc.PensionClaimAge = pc.AgeYears
	}
	if pc.WelfareProgram == modern.WelfareProgramUnemployment || pc.WelfareProgram == modern.WelfareProgramBasicAid {
		pc.WelfareProgram = ""
		pc.WelfareMonthsLeft = 0
		pc.WelfareMonthlyLocal = 0
		pc.WelfareCurrency = ""
		pc.WelfareCountryID = 0
	}
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{
		"Age": kernel.IntParam(int64(pc.AgeYears)),
	}), nil)
	// v2.12.0 B1: Structured Retirement Business Disposition Prompt when retiring with >=1 active owned firm.
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		bizEnt := ws.Entities.Get(edge.To)
		if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
			continue
		}
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
		if !okF {
			continue
		}
		bizCash := ws.Ledger.Balance(bizEnt.ID, fc.Currency)
		estEq := modern.ComputeOwnerFirmEquityValue(fc, bizCash, actor.ID, ws.Clock.Tick)
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("v212_retire_biz:%d:%d", bizEnt.ID, ws.Clock.Tick),
			StoryletID: modern.StoryletRetireBizDisposition,
			Tick:       ws.Clock.Tick,
			PhaseOrder: 45,
			EventSeq:   ws.NextEventSeq(),
			TargetID:   bizEnt.ID,
			Resource:   fc.Currency,
			Amount:     estEq,
			Title: kernel.NewTextRef("modern.story.v212_retire_biz.title", map[string]kernel.ParamValue{
				"Firm": kernel.EntityParam(bizEnt.ID),
			}),
			Body: kernel.NewTextRef("modern.story.v212_retire_biz.body", map[string]kernel.ParamValue{
				"Firm":   kernel.EntityParam(bizEnt.ID),
				"Amount": kernel.MoneyValParam(estEq, fc.Currency),
			}),
			Choices: []kernel.InterruptChoice{
				{ID: "keep_passive_gm", Label: kernel.NewTextRef("modern.story.v212_retire_biz.choice.keep_gm", nil)},
				{ID: "sell_equity", Label: kernel.NewTextRef("modern.story.v212_retire_biz.choice.sell", map[string]kernel.ParamValue{
					"Amount": kernel.MoneyValParam(estEq, fc.Currency),
				})},
				{ID: "handover_heir", Label: kernel.NewTextRef("modern.story.v212_retire_biz.choice.handover", nil)},
			},
		})
		break
	}
	return nil
}

// CanExportLifeReview reports whether the active character has reached Death or voluntary Retirement.
func (e *Engine) CanExportLifeReview() bool {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return false
	}
	if !actor.Alive {
		return true
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	return ok && pc.Retired
}

// ExportLifeReviewMarkdown exports a bilingual Markdown Life Review dossier strictly when the active
// character is deceased or voluntarily retired (age >= 55).
func (e *Engine) ExportLifeReviewMarkdown(lang string) (string, error) {
	if !e.CanExportLifeReview() {
		return "", ErrLifeReviewNotEligible
	}
	return e.ExportDossierMarkdown(lang)
}

// LifeReviewBusinessRow describes one owned business in the structured Life Review DTO.
type LifeReviewBusinessRow struct {
	Name        string
	CityName    string
	Headcount   int
	MarketShare float64
	RevenueText string
	DebtText    string
}

// LifeReviewPropertyRow describes one owned property in the structured Life Review DTO.
type LifeReviewPropertyRow struct {
	Name          string
	CityName      string
	ModeText      string
	IsPrimary     bool
	ValueText     string
	FloorAreaText string
}

// LifeReviewHoldingRow describes one financial position or durable item in the structured Life Review DTO.
type LifeReviewHoldingRow struct {
	Kind   string // "equity", "bond", "item"
	Name   string
	Detail string
}

// LifeReviewPersonRow describes one social contact or cohort peer in the structured Life Review DTO.
type LifeReviewPersonRow struct {
	RelationTag  string
	RelationText string
	Name         string
	CityName     string
	AgeYears     int
	Strength     float64
	NetWorthText string
	IsPeer       bool
}

// LifeReviewChronicleRow describes one chronicle highlight in the structured Life Review DTO.
type LifeReviewChronicleRow struct {
	Date     string
	Category string
	Tone     string
	Text     string
}

// LifeReviewCrimeSummary projects criminal record, prison time, syndicate standing & WITSEC status for the Life Dossier.
type LifeReviewCrimeSummary struct {
	LegalStatusText   string
	ConvictionsCount  int
	TotalPrisonMonths int
	SyndicateRankText string
	SyndicateArchText string
	InWITSEC          bool
}

// LifeReviewCivicSummary projects civic officeholding, career peak, terms served & regime track for the Life Dossier.
type LifeReviewCivicSummary struct {
	CountryISO3      string
	TrackText        string
	CurrentTitleText string
	PeakRung         int
	ExecTermsServed  int
}

// LifeReviewView is the structured, zero-Markdown projection consumed by the native Lipgloss Life Dossier modal.
type LifeReviewView struct {
	ActorName             string
	Status                string
	StatusKey             string // "active", "retired", "deceased"
	IsFinal               bool
	DeathCauseText        string
	Date                  string
	Tick                  kernel.Tick
	AgeYears              int
	CityName              string
	CountryISO3           string
	BirthCityName         string
	Nationality           string
	TaxResidencyCountry   string
	ResidencyMonths       int
	LaunchMode            string
	Health                float64
	Stress                float64
	Education             float64
	Reputation            float64
	CreditScore           float64
	NetWorthText          string
	CashText              string
	MonthlyDebtText       string
	Employed              bool
	RoleName              string
	EmployerName          string
	RemoteTierText        string
	SalaryText            string
	TenureMonths          int
	RoleBadge             string
	OccupationLine        string
	LifestyleText         string
	Degrees               []string
	Resume                []ResumeTrackRow
	PublicationsCount     int
	PatentsCount          int
	MonthlyRoyaltyText    string
	StatePensionText      string
	RetirementBalanceText string
	Crime                 LifeReviewCrimeSummary
	Civic                 LifeReviewCivicSummary
	BucketCompleted       int
	BucketTotal           int
	BucketRatingText      string
	BucketGoals           []BucketGoalViewRow
	CivilHistory          []CivilHistoryRow
	Businesses            []LifeReviewBusinessRow
	Properties            []LifeReviewPropertyRow
	Holdings              []LifeReviewHoldingRow
	Contacts              []LifeReviewPersonRow
	Peers                 []LifeReviewPersonRow
	Highlights            []LifeReviewChronicleRow
}

// BuildLifeReviewView constructs the deterministic structured Life Dossier projection localized in lang
// with all monetary values converted via the active DisplayCurrency.
func (e *Engine) BuildLifeReviewView(lang string) (LifeReviewView, error) {
	ws := e.State
	if ws.ActiveActorID == 0 {
		return LifeReviewView{}, fmt.Errorf("%w: no active character", ErrInvalidCommand)
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return LifeReviewView{}, fmt.Errorf("%w: active character missing", ErrInvalidCommand)
	}
	if lang != "ru" {
		lang = "en"
	}
	ru := lang == "ru"

	hud := e.QueryHUD(lang, "")
	ch := e.QueryCharacter(lang)
	items := e.QueryItems(lang)
	bizList := e.QueryBusinesses(lang)
	soc := e.QuerySocial(lang)
	mkts := e.QueryMarkets(lang, 0, 0)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)

	statusKey := "active"
	status := "Active"
	if !actor.Alive {
		statusKey = "deceased"
		status = "Deceased"
	} else if pc.Retired {
		statusKey = "retired"
		status = "Retired"
	}
	if ru {
		switch statusKey {
		case "deceased":
			status = "Умер"
		case "retired":
			status = "На пенсии"
		default:
			status = "Активен"
		}
	}

	deathCauseText := ""
	if !actor.Alive {
		causeKey := pc.DeathCauseKey
		if causeKey == "" {
			causeKey = "unknown"
		}
		deathCauseText = e.RenderTextRef(lang, kernel.NewTextRef("modern.death_cause."+causeKey, nil))
	}

	var occLine string
	if ch.Employed {
		if ru {
			occLine = fmt.Sprintf("%s (%s) — %s · %s/мес. (%d мес.)", ch.RoleName, ch.RemoteTierText, ch.EmployerName, ch.SalaryText, ch.TenureMonths)
		} else {
			occLine = fmt.Sprintf("%s (%s) at %s · %s/mo (%d mo)", ch.RoleName, ch.RemoteTierText, ch.EmployerName, ch.SalaryText, ch.TenureMonths)
		}
	} else if ch.OwnedBusinessCount > 0 {
		occLine = e.RenderTextRef(lang, kernel.NewTextRef("modern.career.business_owner", map[string]kernel.ParamValue{
			"Count": kernel.IntParam(int64(ch.OwnedBusinessCount)),
		}))
	} else {
		occLine = status
	}

	v := LifeReviewView{
		ActorName:             e.RenderTextRef(lang, actor.NameRef),
		Status:                status,
		StatusKey:             statusKey,
		IsFinal:               !actor.Alive || pc.Retired,
		DeathCauseText:        deathCauseText,
		Date:                  hud.Date,
		Tick:                  hud.Tick,
		AgeYears:              hud.AgeYears,
		CityName:              hud.CityName,
		CountryISO3:           hud.CountryISO3,
		BirthCityName:         ch.BirthCityName,
		Nationality:           ch.Nationality,
		TaxResidencyCountry:   ch.TaxResidencyCountry,
		ResidencyMonths:       ch.ResidencyMonths,
		LaunchMode:            pc.Mode,
		Health:                hud.Health,
		Stress:                hud.Stress,
		Education:             ch.Education,
		Reputation:            ch.Reputation,
		CreditScore:           ch.CreditScore,
		NetWorthText:          e.FormatDisplayMoney(hud.NetWorthUSD, kernel.ReserveCurrency),
		CashText:              e.FormatDisplayMoney(hud.CashLocal, hud.CashCurrency),
		MonthlyDebtText:       e.FormatDisplayMoney(hud.MonthlyDebtUSD, kernel.ReserveCurrency),
		Employed:              ch.Employed,
		RoleName:              ch.RoleName,
		EmployerName:          ch.EmployerName,
		RemoteTierText:        ch.RemoteTierText,
		SalaryText:            ch.SalaryText,
		TenureMonths:          ch.TenureMonths,
		RoleBadge:             ch.RoleBadge,
		OccupationLine:        occLine,
		LifestyleText:         ch.LifestyleText,
		Degrees:               slices.Clone(ch.DegreesText),
		Resume:                slices.Clone(ch.Resume),
		PublicationsCount:     ch.PublicationsCount,
		PatentsCount:          ch.PatentsCount,
		MonthlyRoyaltyText:    ch.MonthlyRoyaltyText,
		StatePensionText:      ch.StatePensionText,
		RetirementBalanceText: ch.RetirementBalanceText,
		Crime:                 e.buildLifeReviewCrimeSummary(lang, actor, pc),
		Civic:                 e.buildLifeReviewCivicSummary(lang, pc),
		Businesses:            make([]LifeReviewBusinessRow, 0, len(bizList)),
	}
	bl := e.QueryBucketList(lang)
	v.BucketCompleted = bl.CompletedCount
	v.BucketTotal = bl.SelectedCount
	v.BucketRatingText = bl.FulfillmentText
	for _, g := range bl.Goals {
		if g.Selected {
			v.BucketGoals = append(v.BucketGoals, g)
		}
	}
	cl := e.QueryCivilLegal(lang)
	v.CivilHistory = cl.History
	v.Businesses = v.Businesses[:0]

	for _, bz := range bizList {
		v.Businesses = append(v.Businesses, LifeReviewBusinessRow{
			Name:        bz.Name,
			CityName:    bz.CityName,
			Headcount:   bz.Headcount,
			MarketShare: bz.MarketShare,
			RevenueText: e.FormatDisplayMoney(bz.MonthlyRevenue, bz.Currency),
			DebtText:    e.FormatDisplayMoney(bz.DebtPrincipal, bz.Currency),
		})
	}
	for _, pr := range items.OwnedProperties {
		mode := "Rental"
		if pr.IsPrimary {
			mode = "Primary"
		}
		if ru {
			mode = "Аренда"
			if pr.IsPrimary {
				mode = "Основное"
			}
		}
		v.Properties = append(v.Properties, LifeReviewPropertyRow{
			Name:          pr.Name,
			CityName:      pr.CityName,
			ModeText:      mode,
			IsPrimary:     pr.IsPrimary,
			ValueText:     pr.ValueText,
			FloorAreaText: pr.FloorAreaText,
		})
	}
	for _, eq := range mkts.Equities {
		if eq.OwnedMillis <= 0 {
			continue
		}
		qtyStr := fmt.Sprintf("%.2f", float64(eq.OwnedMillis)/1000.0)
		val := kernel.Amount(math.Round(float64(eq.Price) * float64(eq.OwnedMillis) / 1000.0))
		v.Holdings = append(v.Holdings, LifeReviewHoldingRow{
			Kind:   "equity",
			Name:   fmt.Sprintf("%s (%s)", eq.Name, eq.CountryISO3),
			Detail: fmt.Sprintf("%s × %s = %s", qtyStr, e.FormatDisplayMoney(eq.Price, eq.Currency), e.FormatDisplayMoney(val, eq.Currency)),
		})
	}
	for _, bd := range mkts.Bonds {
		if bd.OwnedPrincipal <= 0 {
			continue
		}
		v.Holdings = append(v.Holdings, LifeReviewHoldingRow{
			Kind:   "bond",
			Name:   fmt.Sprintf("%s (%s)", bd.CountryName, bd.ISO3),
			Detail: fmt.Sprintf("%s @ %.1f%%", e.FormatDisplayMoney(bd.OwnedPrincipal, bd.Currency), bd.PolicyRate*100),
		})
	}
	for _, it := range ch.OwnedItems {
		v.Holdings = append(v.Holdings, LifeReviewHoldingRow{
			Kind:   "item",
			Name:   it.Name,
			Detail: it.PriceText,
		})
	}
	for _, c := range soc.Contacts {
		v.Contacts = append(v.Contacts, LifeReviewPersonRow{
			RelationTag:  c.Relation,
			RelationText: c.RelationText,
			Name:         c.Name,
			CityName:     c.CityName,
			AgeYears:     c.AgeYears,
			Strength:     c.Strength,
			NetWorthText: e.FormatDisplayMoney(c.NetWorthUSD, kernel.ReserveCurrency),
		})
	}
	for _, p := range soc.Peers {
		v.Peers = append(v.Peers, LifeReviewPersonRow{
			RelationTag:  "peer",
			RelationText: p.RelationText,
			Name:         p.Name,
			CityName:     p.CityName,
			AgeYears:     p.AgeYears,
			Strength:     p.Strength,
			NetWorthText: e.FormatDisplayMoney(p.NetWorthUSD, kernel.ReserveCurrency),
			IsPeer:       true,
		})
	}

	personalEntries := make([]kernel.ChronicleEntry, 0, len(ws.Chronicle))
	for _, entry := range ws.Chronicle {
		if kernel.IsWorldNewsEntry(entry) {
			continue
		}
		if ws.ActiveActorID != 0 && entry.ActorID != 0 && entry.ActorID != ws.ActiveActorID {
			continue
		}
		personalEntries = append(personalEntries, entry)
	}
	start := 0
	if len(personalEntries) > 20 {
		start = len(personalEntries) - 20
	}
	for _, entry := range personalEntries[start:] {
		v.Highlights = append(v.Highlights, LifeReviewChronicleRow{
			Date:     ws.Clock.FormatLang(entry.Tick, lang),
			Category: entry.Category,
			Tone:     chronicleTone(entry.Text.Key),
			Text:     e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
		})
	}
	return v, nil
}

// ExportDossierMarkdown renders a complete deterministic Markdown dossier for the active character
// (status-tagged Deceased, Retired, or Active) localized in lang ("en" or "ru").
func (e *Engine) ExportDossierMarkdown(lang string) (string, error) {
	ws := e.State
	if ws.ActiveActorID == 0 {
		return "", fmt.Errorf("%w: no active character", ErrInvalidCommand)
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return "", fmt.Errorf("%w: active character missing", ErrInvalidCommand)
	}
	if lang != "ru" {
		lang = "en"
	}
	ru := lang == "ru"

	hud := e.QueryHUD(lang, "")
	ch := e.QueryCharacter(lang)
	bizList := e.QueryBusinesses(lang)
	soc := e.QuerySocial(lang)
	mkts := e.QueryMarkets(lang, 0, 0)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)

	status := "Active"
	if !actor.Alive {
		status = "Deceased"
	} else if pc.Retired {
		status = "Retired"
	}
	if ru {
		g := e.personGenderAtTick("ru", pc, ws.Clock.Tick)
		switch status {
		case "Deceased":
			switch g {
			case i18n.GenderFem:
				status = "Умерла"
			case i18n.GenderPlural:
				status = "Умерли"
			default:
				status = "Умер"
			}
		case "Retired":
			status = "На пенсии"
		default:
			switch g {
			case i18n.GenderFem:
				status = "Активна"
			case i18n.GenderPlural:
				status = "Активны"
			default:
				status = "Активен"
			}
		}
	}

	deathCauseText := ""
	if !actor.Alive {
		causeKey := pc.DeathCauseKey
		if causeKey == "" {
			causeKey = "unknown"
		}
		deathCauseText = e.RenderTextRef(lang, kernel.NewTextRef("modern.death_cause."+causeKey, nil))
	}

	var b strings.Builder
	actorName := e.RenderTextRef(lang, actor.NameRef)
	if ru {
		fmt.Fprintf(&b, "# Birthseed — Итоги жизни (%s)\n\n", actorName)
		fmt.Fprintf(&b, "- **Статус:** %s\n", status)
		if deathCauseText != "" {
			fmt.Fprintf(&b, "- **Причина смерти:** %s\n", deathCauseText)
		}
		fmt.Fprintf(&b, "- **Дата и тик:** %s (тик %d)\n", hud.Date, hud.Tick)
		fmt.Fprintf(&b, "- **Возраст:** %d\n", hud.AgeYears)
		fmt.Fprintf(&b, "- **Город и страна:** %s (%s)\n", hud.CityName, hud.CountryISO3)
		fmt.Fprintf(&b, "- **Налоговое резидентство:** %s (%d мес.)\n", ch.TaxResidencyCountry, ch.ResidencyMonths)
		fmt.Fprintf(&b, "- **Режим старта:** %s\n", pc.Mode)
		bl := e.QueryBucketList(lang)
		fmt.Fprintf(&b, "- **Список желаний:** %d/%d (%s)\n", bl.CompletedCount, bl.SelectedCount, bl.FulfillmentText)
		fmt.Fprintf(&b, "- **Чистый капитал (USD):** %s\n", e.FormatDisplayMoney(hud.NetWorthUSD, kernel.ReserveCurrency))
		fmt.Fprintf(&b, "- **Наличные (локальные):** %s\n", e.FormatDisplayMoney(hud.CashLocal, hud.CashCurrency))
		fmt.Fprintf(&b, "- **Ежемесячный долг (USD):** %s\n", e.FormatDisplayMoney(hud.MonthlyDebtUSD, kernel.ReserveCurrency))
		fmt.Fprintf(&b, "- **Здоровье / Стресс:** %.0f / %.0f\n", hud.Health, hud.Stress)
		fmt.Fprintf(&b, "- **Образование / Репутация / Кредитный рейтинг:** %.0f / %.0f / %.0f\n\n", ch.Education, ch.Reputation, ch.CreditScore)
	} else {
		fmt.Fprintf(&b, "# Birthseed — Life Review (%s)\n\n", actorName)
		fmt.Fprintf(&b, "- **Status:** %s\n", status)
		if deathCauseText != "" {
			fmt.Fprintf(&b, "- **Cause of Death:** %s\n", deathCauseText)
		}
		fmt.Fprintf(&b, "- **Date & Tick:** %s (tick %d)\n", hud.Date, hud.Tick)
		fmt.Fprintf(&b, "- **Age:** %d\n", hud.AgeYears)
		fmt.Fprintf(&b, "- **Location:** %s (%s)\n", hud.CityName, hud.CountryISO3)
		fmt.Fprintf(&b, "- **Tax Residency:** %s (%d months)\n", ch.TaxResidencyCountry, ch.ResidencyMonths)
		fmt.Fprintf(&b, "- **Launch Mode:** %s\n", pc.Mode)
		bl := e.QueryBucketList(lang)
		fmt.Fprintf(&b, "- **Bucket List:** %d/%d (%s)\n", bl.CompletedCount, bl.SelectedCount, bl.FulfillmentText)
		fmt.Fprintf(&b, "- **Net Worth (USD):** %s\n", e.FormatDisplayMoney(hud.NetWorthUSD, kernel.ReserveCurrency))
		fmt.Fprintf(&b, "- **Liquid Cash:** %s\n", e.FormatDisplayMoney(hud.CashLocal, hud.CashCurrency))
		fmt.Fprintf(&b, "- **Monthly Debt Service (USD):** %s\n", e.FormatDisplayMoney(hud.MonthlyDebtUSD, kernel.ReserveCurrency))
		fmt.Fprintf(&b, "- **Health / Stress:** %.0f / %.0f\n", hud.Health, hud.Stress)
		fmt.Fprintf(&b, "- **Education / Reputation / Credit Score:** %.0f / %.0f / %.0f\n\n", ch.Education, ch.Reputation, ch.CreditScore)
	}

	// Career section.
	if ru {
		b.WriteString("## Карьера и образ жизни\n\n")
		if ch.Employed {
			fmt.Fprintf(&b, "- **Должность:** %s (%s) — %s, %s/мес., стаж %d мес.\n", ch.RoleName, ch.RemoteTierText, ch.EmployerName, ch.SalaryText, ch.TenureMonths)
		} else if ch.OwnedBusinessCount > 0 {
			ownerTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.career.business_owner", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(ch.OwnedBusinessCount))}))
			fmt.Fprintf(&b, "- **Занятость:** %s\n", ownerTxt)
		} else {
			fmt.Fprintf(&b, "- **Должность:** %s\n", status)
		}
		if len(ch.Resume) > 0 {
			b.WriteString("- **Опыт работы:**\n")
			for _, r := range ch.Resume {
				staleNote := ""
				if r.IsStale {
					staleNote = fmt.Sprintf(" (перерыв %s)", FormatHumanDuration(r.GapMonths, lang))
				}
				fmt.Fprintf(&b, "  - %s — %s (%s)%s\n", r.TrackText, r.PeakRoleName, r.DurationText, staleNote)
			}
		}
		if len(ch.DegreesText) > 0 {
			fmt.Fprintf(&b, "- **Дипломы:** %s\n", strings.Join(ch.DegreesText, ", "))
		}
		if ch.PublicationsCount > 0 || ch.PatentsCount > 0 {
			ipLine := fmt.Sprintf("- **Наука и патенты:** %d публ. · %d пат.", ch.PublicationsCount, ch.PatentsCount)
			if ch.MonthlyRoyaltyText != "" {
				ipLine += fmt.Sprintf(" · %s/мес. роялти", ch.MonthlyRoyaltyText)
			}
			b.WriteString(ipLine + "\n")
		}
		fmt.Fprintf(&b, "- **Уровень жизни:** %s\n", ch.LifestyleText)
		if ch.StatePensionText != "" {
			fmt.Fprintf(&b, "- **Госпенсия:** %s/мес.\n", ch.StatePensionText)
		}
		if ch.RetirementBalanceText != "" {
			fmt.Fprintf(&b, "- **Пенсионные счета:** %s\n", ch.RetirementBalanceText)
		}
		b.WriteString("\n")
	} else {
		b.WriteString("## Career & Lifestyle\n\n")
		if ch.Employed {
			fmt.Fprintf(&b, "- **Role:** %s (%s) at %s — %s/mo (%d mo tenure)\n", ch.RoleName, ch.RemoteTierText, ch.EmployerName, ch.SalaryText, ch.TenureMonths)
		} else if ch.OwnedBusinessCount > 0 {
			ownerTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.career.business_owner", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(ch.OwnedBusinessCount))}))
			fmt.Fprintf(&b, "- **Occupation:** %s\n", ownerTxt)
		} else {
			fmt.Fprintf(&b, "- **Role:** %s\n", status)
		}
		if len(ch.Resume) > 0 {
			b.WriteString("- **Resume:**\n")
			for _, r := range ch.Resume {
				staleNote := ""
				if r.IsStale {
					staleNote = fmt.Sprintf(" (gap %s)", FormatHumanDuration(r.GapMonths, lang))
				}
				fmt.Fprintf(&b, "  - %s — %s (%s)%s\n", r.TrackText, r.PeakRoleName, r.DurationText, staleNote)
			}
		}
		if len(ch.DegreesText) > 0 {
			fmt.Fprintf(&b, "- **Degrees:** %s\n", strings.Join(ch.DegreesText, ", "))
		}
		if ch.PublicationsCount > 0 || ch.PatentsCount > 0 {
			ipLine := fmt.Sprintf("- **Research & IP:** %d publications · %d patents", ch.PublicationsCount, ch.PatentsCount)
			if ch.MonthlyRoyaltyText != "" {
				ipLine += fmt.Sprintf(" · %s/mo IP royalties", ch.MonthlyRoyaltyText)
			}
			b.WriteString(ipLine + "\n")
		}
		fmt.Fprintf(&b, "- **Lifestyle Tier:** %s\n", ch.LifestyleText)
		if ch.StatePensionText != "" {
			fmt.Fprintf(&b, "- **State Pension:** %s/mo\n", ch.StatePensionText)
		}
		if ch.RetirementBalanceText != "" {
			fmt.Fprintf(&b, "- **Retirement Accounts:** %s\n", ch.RetirementBalanceText)
		}
		b.WriteString("\n")
	}

	crimeSum := e.buildLifeReviewCrimeSummary(lang, actor, pc)
	civicSum := e.buildLifeReviewCivicSummary(lang, pc)
	if crimeSum.ConvictionsCount > 0 || crimeSum.TotalPrisonMonths > 0 || crimeSum.SyndicateRankText != "" || crimeSum.InWITSEC || crimeSum.LegalStatusText != "" {
		if ru {
			b.WriteString("## Право, судимости и подполье\n\n")
			fmt.Fprintf(&b, "- **Правовой статус:** %s\n", crimeSum.LegalStatusText)
			if crimeSum.ConvictionsCount > 0 || crimeSum.TotalPrisonMonths > 0 {
				fmt.Fprintf(&b, "- **Судимости / срок:** %d · %s\n", crimeSum.ConvictionsCount, FormatHumanDuration(crimeSum.TotalPrisonMonths, lang))
			}
			if crimeSum.SyndicateRankText != "" {
				fmt.Fprintf(&b, "- **Синдикат:** %s (%s)\n", crimeSum.SyndicateRankText, crimeSum.SyndicateArchText)
			}
			if crimeSum.InWITSEC {
				b.WriteString("- **Программа защиты свидетелей (WITSEC):** Активна\n")
			}
		} else {
			b.WriteString("## Law, Justice & Underworld\n\n")
			fmt.Fprintf(&b, "- **Legal Status:** %s\n", crimeSum.LegalStatusText)
			if crimeSum.ConvictionsCount > 0 || crimeSum.TotalPrisonMonths > 0 {
				fmt.Fprintf(&b, "- **Convictions / Custody:** %d · %s\n", crimeSum.ConvictionsCount, FormatHumanDuration(crimeSum.TotalPrisonMonths, lang))
			}
			if crimeSum.SyndicateRankText != "" {
				fmt.Fprintf(&b, "- **Syndicate Standing:** %s (%s)\n", crimeSum.SyndicateRankText, crimeSum.SyndicateArchText)
			}
			if crimeSum.InWITSEC {
				b.WriteString("- **Witness Protection (WITSEC):** Active\n")
			}
		}
		b.WriteString("\n")
	}
	if civicSum.PeakRung > 0 || civicSum.CurrentTitleText != "" {
		if ru {
			b.WriteString("## Государственная служба и политика\n\n")
			fmt.Fprintf(&b, "- **Должность / пик:** %s (уровень %d", civicSum.CurrentTitleText, civicSum.PeakRung)
			if civicSum.CountryISO3 != "" {
				fmt.Fprintf(&b, ", %s", civicSum.CountryISO3)
			}
			b.WriteString(")\n")
			if civicSum.TrackText != "" {
				fmt.Fprintf(&b, "- **Политическая система:** %s\n", civicSum.TrackText)
			}
			if civicSum.ExecTermsServed > 0 {
				fmt.Fprintf(&b, "- **Исполнительных сроков:** %d\n", civicSum.ExecTermsServed)
			}
		} else {
			b.WriteString("## Civic Office & Politics\n\n")
			fmt.Fprintf(&b, "- **Office / Peak Title:** %s (Rung %d", civicSum.CurrentTitleText, civicSum.PeakRung)
			if civicSum.CountryISO3 != "" {
				fmt.Fprintf(&b, ", %s", civicSum.CountryISO3)
			}
			b.WriteString(")\n")
			if civicSum.TrackText != "" {
				fmt.Fprintf(&b, "- **Political Track:** %s\n", civicSum.TrackText)
			}
			if civicSum.ExecTermsServed > 0 {
				fmt.Fprintf(&b, "- **Executive Terms Served:** %d\n", civicSum.ExecTermsServed)
			}
		}
		b.WriteString("\n")
	}

	// Owned Businesses & Real Estate.
	if ru {
		b.WriteString("## Бизнес и недвижимость\n\n")
	} else {
		b.WriteString("## Businesses & Real Estate\n\n")
	}
	propRows := e.collectActorProperties(lang, actor.ID)
	if len(bizList) == 0 && len(propRows) == 0 {
		if ru {
			b.WriteString("- Нет активов в бизнесе и недвижимости.\n\n")
		} else {
			b.WriteString("- No owned businesses or real estate.\n\n")
		}
	} else {
		for _, bz := range bizList {
			if ru {
				fmt.Fprintf(&b, "- **Бизнес:** %s (%s) — штат %d, доля %.1f%%, выручка %s/мес., долг %s\n",
					bz.Name, bz.CityName, bz.Headcount, bz.MarketShare*100, e.FormatDisplayMoney(bz.MonthlyRevenue, bz.Currency), e.FormatDisplayMoney(bz.DebtPrincipal, bz.Currency))
			} else {
				fmt.Fprintf(&b, "- **Business:** %s (%s) — headcount %d, share %.1f%%, rev %s/mo, debt %s\n",
					bz.Name, bz.CityName, bz.Headcount, bz.MarketShare*100, e.FormatDisplayMoney(bz.MonthlyRevenue, bz.Currency), e.FormatDisplayMoney(bz.DebtPrincipal, bz.Currency))
			}
		}
		for _, pr := range propRows {
			fmt.Fprintf(&b, "- %s\n", pr)
		}
		b.WriteString("\n")
	}

	// Financial Portfolio.
	if ru {
		b.WriteString("## Финансовый портфель и имущество\n\n")
	} else {
		b.WriteString("## Financial Portfolio & Gear\n\n")
	}
	holdingCount := 0
	for _, eq := range mkts.Equities {
		if eq.OwnedMillis <= 0 {
			continue
		}
		holdingCount++
		qtyStr := fmt.Sprintf("%.2f", float64(eq.OwnedMillis)/1000.0)
		val := kernel.Amount(math.Round(float64(eq.Price) * float64(eq.OwnedMillis) / 1000.0))
		fmt.Fprintf(&b, "- %s (%s): %s × %s = %s\n", eq.Name, eq.CountryISO3, qtyStr, e.FormatDisplayMoney(eq.Price, eq.Currency), e.FormatDisplayMoney(val, eq.Currency))
	}
	for _, bd := range mkts.Bonds {
		if bd.OwnedPrincipal <= 0 {
			continue
		}
		holdingCount++
		fmt.Fprintf(&b, "- %s (%s): %s @ %.1f%%\n", bd.CountryName, bd.ISO3, e.FormatDisplayMoney(bd.OwnedPrincipal, bd.Currency), bd.PolicyRate*100)
	}
	for _, it := range ch.OwnedItems {
		holdingCount++
		fmt.Fprintf(&b, "- %s (%s)\n", it.Name, it.PriceText)
	}
	if holdingCount == 0 {
		if ru {
			b.WriteString("- Нет финансовых позиций или имущества.\n")
		} else {
			b.WriteString("- No financial holdings or gear.\n")
		}
	}
	b.WriteString("\n")

	// Family & Cohort Peers.
	if ru {
		b.WriteString("## Семья, контакты и сверстники\n\n")
	} else {
		b.WriteString("## Family, Network & Cohort Peers\n\n")
	}
	if len(soc.Contacts) == 0 && len(soc.Peers) == 0 {
		if ru {
			b.WriteString("- Нет зарегистрированных связей.\n\n")
		} else {
			b.WriteString("- No recorded social connections.\n\n")
		}
	} else {
		for _, c := range soc.Contacts {
			fmt.Fprintf(&b, "- [%s] %s (%s, %d) — trust %.0f, NetW %s\n",
				c.Relation, c.Name, c.CityName, c.AgeYears, c.Strength, e.FormatDisplayMoney(c.NetWorthUSD, kernel.ReserveCurrency))
		}
		for _, p := range soc.Peers {
			fmt.Fprintf(&b, "- [peer] %s (%s, %d) — NetW %s\n",
				p.Name, p.CityName, p.AgeYears, e.FormatDisplayMoney(p.NetWorthUSD, kernel.ReserveCurrency))
		}
		b.WriteString("\n")
	}

	// Chronicle Highlights (up to last 20 entries in chronological order).
	if ru {
		b.WriteString("## Хроника ключевых событий\n\n")
	} else {
		b.WriteString("## Chronicle Highlights\n\n")
	}
	total := len(ws.Chronicle)
	start := 0
	if total > 20 {
		start = total - 20
	}
	if total == 0 {
		if ru {
			b.WriteString("- Записей хроники пока нет.\n")
		} else {
			b.WriteString("- No chronicle entries yet.\n")
		}
	} else {
		for _, entry := range ws.Chronicle[start:] {
			fmt.Fprintf(&b, "- **%s** [%s]: %s\n", ws.Clock.FormatLang(entry.Tick, lang), entry.Category, e.RenderTextRefAtTick(lang, entry.Text, entry.Tick))
		}
	}
	return b.String(), nil
}

func (e *Engine) collectActorProperties(lang string, actorID kernel.EntityID) []string {
	ws := e.State
	var rows []string
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindProperty {
			continue
		}
		pc, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
		if !ok {
			continue
		}
		mode := "Rental"
		if pc.IsPrimary {
			mode = "Primary"
		}
		if lang == "ru" {
			mode = "Аренда"
			if pc.IsPrimary {
				mode = "Основное"
			}
		}
		rows = append(rows, fmt.Sprintf("**%s** (%s) — %s", e.RenderTextRef(lang, ent.NameRef), mode, e.FormatDisplayMoney(pc.CurrentValue, pc.Currency)))
	}
	slices.Sort(rows)
	return rows
}

func maxIntSim(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (e *Engine) buildLifeReviewCrimeSummary(lang string, actor *kernel.Entity, pc modern.PersonComponent) LifeReviewCrimeSummary {
	status := pc.LegalStatus
	if status == "" {
		status = modern.LegalStatusClean
	}
	out := LifeReviewCrimeSummary{
		LegalStatusText: e.RenderTextRef(lang, kernel.NewTextRef("modern.legal."+status, nil)),
	}
	for _, rec := range pc.CriminalRecord {
		if !rec.Expunged {
			out.ConvictionsCount++
		}
		if rec.CompletedTick > 0 {
			out.TotalPrisonMonths += rec.SentenceMonths
		}
	}
	if pc.PrisonState != nil {
		out.TotalPrisonMonths += pc.PrisonState.ServedMonths
	}
	if actor != nil {
		syn := loadSyndicate(actor, e.Components)
		if syn.Rank > modern.SyndRankNone {
			out.SyndicateRankText = e.RenderTextRef(lang, kernel.NewTextRef(fmt.Sprintf("modern.syndicate.rank.%d", syn.Rank), nil))
		}
		if syn.Archetype != "" {
			out.SyndicateArchText = e.RenderTextRef(lang, kernel.NewTextRef("modern.syndicate.arch."+syn.Archetype, nil))
		}
		out.InWITSEC = syn.InWitnessProtection
	}
	return out
}

func (e *Engine) buildLifeReviewCivicSummary(lang string, pc modern.PersonComponent) LifeReviewCivicSummary {
	co := pc.CivicOffice
	if co == nil {
		return LifeReviewCivicSummary{}
	}
	out := LifeReviewCivicSummary{
		CountryISO3:     co.CountryISO3,
		PeakRung:        co.PeakRung,
		ExecTermsServed: co.ExecTermsServed,
	}
	ws := e.State
	cID := co.CountryID
	if cID == 0 {
		cID = pc.ResidenceCountryID
	}
	var prof modern.CountryCivicProfile
	var hasProf bool
	if ws != nil && cID != 0 {
		if cc, okC := getCountryComp(ws, e.Components, cID); okC {
			prof = modern.EffectiveCountryCivic(cc)
			hasProf = true
			if out.CountryISO3 == "" {
				out.CountryISO3 = cc.ISO3
			}
			out.TrackText = e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.track."+prof.CivicTrack, nil))
		}
	}
	tKey := co.TitleKey
	if tKey == "" && co.PeakRung > 0 && hasProf {
		tKey = modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, co.PeakRung)
	}
	if tKey != "" {
		out.CurrentTitleText = e.RenderTextRef(lang, kernel.NewTextRef(tKey, nil))
	}
	return out
}
