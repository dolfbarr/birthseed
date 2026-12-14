package sim

import (
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// CountryPensionRow summarizes accrued pension credits and payout projection for one worked country.
type CountryPensionRow struct {
	CountryISO3   string
	CountryName   string
	ContribMonths int
	VestMonths    int
	Vested        bool
	IsProvident   bool
	MonthlyText   string
	StatusText    string
}

// RetirementAccountRow describes a held tax-advantaged retirement wrapper account.
type RetirementAccountRow struct {
	CountryISO3      string
	CountryName      string
	WrapperKey       string
	WrapperName      string
	TaxTreatment     string
	TaxTreatmentText string
	Currency         kernel.ResourceID
	Balance          kernel.Amount
	BalanceText      string
	YTDText          string
	UnlockAge        int
	EarlyPenaltyPct  float64
	Withdraw25Amount kernel.Amount
	Withdraw25Text   string
}

// RetirementView exposes the complete National State Pension & Tax-Advantaged Retirement snapshot for TUI/API callers.
type RetirementView struct {
	CountryISO3          string
	CountryName          string
	Currency             kernel.ResourceID
	AgeYears             int
	Retired              bool
	StatRetireAge        int
	WrapperArch          string
	WrapperArchText      string
	WrapperKey           string
	WrapperName          string
	TaxTreatment         string
	TaxTreatmentText     string
	HasWrapper           bool
	VestYears            int
	FullYears            int
	CurrentCountryMonths int
	TotalizedMonths      int
	EmpRatePct           float64
	ErRatePct            float64
	MatchRatePct         float64
	IsStateMatch         bool
	UnlockAge            int
	EarlyPenaltyPct      float64
	AnnualCapLocal       kernel.Amount
	AnnualCapText        string
	YTDContribLocal      kernel.Amount
	YTDContribText       string
	RemainingCapLocal    kernel.Amount
	RemainingCapText     string
	Quick10Amount        kernel.Amount
	Quick10Text          string
	QuickMaxAmount       kernel.Amount
	QuickMaxText         string
	CurrentProjLocal     kernel.Amount
	CurrentProjText      string
	FRAProjLocal         kernel.Amount
	FRAProjText          string
	DelayedProjLocal     kernel.Amount
	DelayedProjText      string
	SocialFloorText      string
	TotalRetBalanceUSD   kernel.Amount
	TotalRetBalanceText  string
	TotalizedNoteText    string
	Entitlements         []CountryPensionRow
	Accounts             []RetirementAccountRow
}

// QueryRetirement builds the localized state pension & retirement account projection for the active actor.
func (e *Engine) QueryRetirement(lang string) RetirementView {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	v := RetirementView{Currency: kernel.ReserveCurrency}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return v
	}
	pol := modern.EffectiveCountryPensionPolicy(cc)
	v.CountryISO3 = cc.ISO3
	v.CountryName = e.countryDisplayNameByISO3(lang, cc.ISO3)
	v.Currency = cc.Currency
	v.AgeYears = pc.AgeYears
	v.Retired = pc.Retired
	v.StatRetireAge = pol.StatRetireAge
	v.WrapperArch = pol.WrapperArch
	v.WrapperArchText = e.RenderTextRef(lang, kernel.NewTextRef("modern.wrapper_arch."+pol.WrapperArch, nil))
	v.WrapperKey = pol.WrapperKey
	v.WrapperName = e.RenderTextRef(lang, kernel.NewTextRef(pol.WrapperKey, nil))
	v.TaxTreatment = pol.TaxTreatment
	v.TaxTreatmentText = e.RenderTextRef(lang, kernel.NewTextRef("modern.ret.tax."+pol.TaxTreatment, nil))
	v.HasWrapper = pol.WrapperArch == modern.WrapperVoluntaryTaxDeferred || pol.WrapperArch == modern.WrapperMandatoryProvident
	v.VestYears = pol.VestYears
	v.FullYears = pol.FullYears
	v.CurrentCountryMonths = pc.PensionContribMonthsByISO[cc.ISO3]
	v.EmpRatePct = pol.EmpRate * 100.0
	v.ErRatePct = pol.ErRate * 100.0
	v.MatchRatePct = pol.WrapperMatchRate * 100.0
	v.IsStateMatch = pol.StateMatch
	v.UnlockAge = pol.UnlockAge
	v.EarlyPenaltyPct = pol.EarlyPenaltyRate * 100.0

	for iso, m := range pc.PensionContribMonthsByISO {
		if m > 0 && modern.IsPensionTotalizationISO(iso) {
			v.TotalizedMonths += m
		}
	}
	if v.TotalizedMonths > 0 && modern.IsPensionTotalizationISO(cc.ISO3) {
		v.TotalizedNoteText = fmt.Sprintf("%d mo", v.TotalizedMonths)
		if ru {
			v.TotalizedNoteText = fmt.Sprintf("%d мес.", v.TotalizedMonths)
		}
	}

	curYear := int(ws.Clock.Tick / 12)
	var curYTD kernel.Amount
	for _, acct := range pc.RetirementAccounts {
		if acct.CountryISO3 == cc.ISO3 {
			if acct.YTDResetYear == curYear {
				curYTD = acct.YTDContrib
			}
			break
		}
	}
	capLocal := modern.AnnualWrapperCapLocalWithCPI(ws, cc, pol, modern.USCPIIndex(ws, e.Components))
	v.AnnualCapLocal = capLocal
	v.AnnualCapText = e.FormatDisplayMoney(capLocal, cc.Currency)
	v.YTDContribLocal = curYTD
	v.YTDContribText = e.FormatDisplayMoney(curYTD, cc.Currency)
	remCap := max(capLocal-curYTD, 0)
	v.RemainingCapLocal = remCap
	v.RemainingCapText = e.FormatDisplayMoney(remCap, cc.Currency)

	cash := ws.Ledger.Balance(actor.ID, cc.Currency)
	if v.HasWrapper && pc.AgeYears >= 18 && cash > 0 {
		q10 := cash / 10
		if q10 < 100 && cash >= 100 {
			q10 = min(cash, 10_000)
		}
		if capLocal > 0 && q10 > remCap {
			q10 = remCap
		}
		v.Quick10Amount = q10
		v.Quick10Text = e.FormatDisplayMoney(q10, cc.Currency)

		qMax := cash
		if capLocal > 0 && qMax > remCap {
			qMax = remCap
		}
		v.QuickMaxAmount = qMax
		v.QuickMaxText = e.FormatDisplayMoney(qMax, cc.Currency)
	}

	curClaimAge := max(pc.AgeYears, 55)
	if pc.Retired && pc.PensionClaimAge > 0 {
		curClaimAge = pc.PensionClaimAge
	}
	curEntries, curFloor, _, curTotal := modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, curClaimAge)
	_, _, _, fraTotal := modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, pol.StatRetireAge)
	_, _, _, delTotal := modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, 70)

	v.CurrentProjLocal = curTotal
	v.CurrentProjText = e.FormatDisplayMoney(curTotal, cc.Currency)
	v.FRAProjLocal = fraTotal
	v.FRAProjText = e.FormatDisplayMoney(fraTotal, cc.Currency)
	v.DelayedProjLocal = delTotal
	v.DelayedProjText = e.FormatDisplayMoney(delTotal, cc.Currency)
	if curFloor > 0 {
		v.SocialFloorText = e.FormatDisplayMoney(curFloor, cc.Currency)
	}

	for _, ent := range curEntries {
		status := pick("Accruing", "Накопление")
		if ent.IsProvident {
			status = pick("Provident", "Накоп. счёт")
		} else if ent.Vested {
			status = pick("Vested", "Право есть")
		}
		cName := e.countryDisplayNameByISO3(lang, ent.CountryISO3)
		if cName == "" {
			cName = ent.CountryISO3
		}
		v.Entitlements = append(v.Entitlements, CountryPensionRow{
			CountryISO3:   ent.CountryISO3,
			CountryName:   cName,
			ContribMonths: ent.ContribMonths,
			VestMonths:    ent.VestMonths,
			Vested:        ent.Vested,
			IsProvident:   ent.IsProvident,
			MonthlyText:   e.FormatDisplayMoney(ent.MonthlyResidenceLocal, cc.Currency),
			StatusText:    status,
		})
	}

	v.TotalRetBalanceUSD = modern.EstimateTotalRetirementBalanceUSD(ws, pc)
	v.TotalRetBalanceText = e.FormatDisplayMoney(v.TotalRetBalanceUSD, kernel.ReserveCurrency)

	for _, acct := range pc.RetirementAccounts {
		if acct.Balance <= 0 && !strings.EqualFold(acct.CountryISO3, cc.ISO3) {
			continue
		}
		cName := e.countryDisplayNameByISO3(lang, acct.CountryISO3)
		if cName == "" {
			cName = acct.CountryISO3
		}
		ytd := acct.YTDContrib
		if acct.YTDResetYear != curYear {
			ytd = 0
		}
		w25 := acct.Balance / 4
		if w25 <= 0 && acct.Balance > 0 {
			w25 = acct.Balance
		}
		v.Accounts = append(v.Accounts, RetirementAccountRow{
			CountryISO3:      acct.CountryISO3,
			CountryName:      cName,
			WrapperKey:       acct.WrapperKey,
			WrapperName:      e.RenderTextRef(lang, kernel.NewTextRef(acct.WrapperKey, nil)),
			TaxTreatment:     acct.TaxTreatment,
			TaxTreatmentText: e.RenderTextRef(lang, kernel.NewTextRef("modern.ret.tax."+acct.TaxTreatment, nil)),
			Currency:         acct.Currency,
			Balance:          acct.Balance,
			BalanceText:      e.FormatDisplayMoney(acct.Balance, acct.Currency),
			YTDText:          e.FormatDisplayMoney(ytd, acct.Currency),
			UnlockAge:        acct.UnlockAge,
			EarlyPenaltyPct:  acct.EarlyPenaltyRate * 100.0,
			Withdraw25Amount: w25,
			Withdraw25Text:   e.FormatDisplayMoney(w25, acct.Currency),
		})
	}
	return v
}
