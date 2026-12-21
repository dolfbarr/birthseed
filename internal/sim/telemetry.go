package sim

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// CanonicalMonthlyTelemetryMetrics lists all 12 monthly telemetry metrics persisted into SQLite telemetry_monthly (v2.3.0 S1).
var CanonicalMonthlyTelemetryMetrics = []string{
	"net_worth_usd",
	"cash_usd",
	"debt_usd",
	"income_usd",
	"expenses_usd",
	"passive_income_usd",
	"health",
	"stress",
	"education",
	"reputation",
	"social_capital",
	"bandwidth_used",
}

// CollectMonthlyTelemetry captures the 12 canonical monthly telemetry points for the active actor
// without mutating simulation state or consuming RNG (v2.3.0 S1).
func (e *Engine) CollectMonthlyTelemetry() []TelemetryPoint {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return nil
	}
	ws := e.State
	aid := ws.ActiveActorID
	actor := ws.Entities.Get(aid)
	if actor == nil {
		return nil
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	tick := ws.Clock.Tick
	resCcy := ws.ReserveCurrency()

	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, aid)
	cashUSD := modern.ComputeLiquidUSD(ws, aid)
	var debtUSD kernel.Amount
	for _, lid := range modern.SortedLoanIDsForActor(ws, aid) {
		if lEnt := ws.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan); okL && lc.RemainingPrincipal > 0 {
				debtUSD += modern.ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, resCcy)
			}
		}
	}
	for _, icl := range pc.ActiveICLLoans {
		if icl.RemainingPrincipal > 0 {
			debtUSD += modern.ConvertCurrencyFX(ws, icl.RemainingPrincipal, icl.Currency, resCcy)
		}
	}

	cf := e.QueryCashflow("en")
	incUSD := modern.ConvertCurrencyFX(ws, cf.TotalGrossInflow, cf.Currency, resCcy)
	expUSD := modern.ConvertCurrencyFX(ws, cf.TotalOutflow, cf.Currency, resCcy)
	passUSD := modern.ConvertCurrencyFX(ws, cf.TotalPassiveInflow, cf.Currency, resCcy)

	scopes := []kernel.EntityID{0}
	if pc.ResidenceCountryID != 0 {
		scopes = append(scopes, pc.ResidenceCountryID)
	}
	if pc.ResidenceCityID != 0 {
		scopes = append(scopes, pc.ResidenceCityID)
	}
	hp := ws.Modifiers.EvalValue(scopes, "core:stat:health", actor.BaseStats["core:stat:health"], 0, 100, true)
	st := ws.Modifiers.EvalValue(scopes, "core:stat:stress", actor.BaseStats["core:stat:stress"], 0, 100, true)
	edu := kernel.Clamp(actor.BaseStats["core:stat:education"], 0, 100)
	rep := kernel.Clamp(actor.BaseStats["core:stat:reputation"], 0, 100)
	socCap := kernel.Clamp(actor.BaseStats["core:stat:social_capital"], 0, 100)

	return []TelemetryPoint{
		{Tick: tick, EntityID: aid, Metric: "net_worth_usd", Value: float64(nwUSD) / 100.0},
		{Tick: tick, EntityID: aid, Metric: "cash_usd", Value: float64(cashUSD) / 100.0},
		{Tick: tick, EntityID: aid, Metric: "debt_usd", Value: float64(debtUSD) / 100.0},
		{Tick: tick, EntityID: aid, Metric: "income_usd", Value: float64(incUSD) / 100.0},
		{Tick: tick, EntityID: aid, Metric: "expenses_usd", Value: float64(expUSD) / 100.0},
		{Tick: tick, EntityID: aid, Metric: "passive_income_usd", Value: float64(passUSD) / 100.0},
		{Tick: tick, EntityID: aid, Metric: "health", Value: hp},
		{Tick: tick, EntityID: aid, Metric: "stress", Value: st},
		{Tick: tick, EntityID: aid, Metric: "education", Value: edu},
		{Tick: tick, EntityID: aid, Metric: "reputation", Value: rep},
		{Tick: tick, EntityID: aid, Metric: "social_capital", Value: socCap},
		{Tick: tick, EntityID: aid, Metric: "bandwidth_used", Value: float64(pc.BandwidthUsed)},
	}
}
