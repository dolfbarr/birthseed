package sim

import (
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// AutoInvestConfig controls deterministic monthly DCA auto-investing for Desktop/Server parity with TUI.
type AutoInvestConfig struct {
	Mode          string // "off" | "bonds" | "index" | "tech" | "balanced_50_50"
	Basis         string // "net_income" | "cash_surplus"
	Pct           int    // 5..75
	ReserveMonths int    // 3..24
}

// RunMonthlyAutoInvest executes one monthly auto-invest allocation matching TUI runMonthlyAutoInvest.
// Returns the number of executed orders (0, 1, or 2).
func (e *Engine) RunMonthlyAutoInvest(lang string, cfg AutoInvestConfig) int {
	return len(e.RunMonthlyAutoInvestEnvelopes(lang, cfg))
}

// RunMonthlyAutoInvestEnvelopes executes one monthly auto-invest allocation and returns the
// exact CommandEnvelopes applied so event-sourced servers can persist them in command_log (AUD-14).
func (e *Engine) RunMonthlyAutoInvestEnvelopes(lang string, cfg AutoInvestConfig) []kernel.CommandEnvelope {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return nil
	}
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "" || mode == "off" {
		return nil
	}
	hud := e.QueryHUD(lang, "")
	if !hud.Alive || hud.AutopilotEnabled || hud.AgeYears < 18 {
		return nil
	}
	localFX := e.State.Ledger.FXRates[hud.CashCurrency]
	if localFX <= 0 {
		localFX = 1.0
	}
	resMonths := cfg.ReserveMonths
	if resMonths <= 0 {
		resMonths = 6
	}
	pct := cfg.Pct
	if pct <= 0 {
		pct = 15
	}
	minReserve := kernel.Amount(math.Round(300_000 * localFX))
	reserve := (hud.MonthlyRentLocal + hud.MonthlyLivingLocal) * kernel.Amount(resMonths)
	if reserve < minReserve {
		reserve = minReserve
	}
	if hud.CashLocal <= reserve {
		return nil
	}
	headroom := hud.CashLocal - reserve
	var budgetLocal kernel.Amount
	if strings.ToLower(strings.TrimSpace(cfg.Basis)) == "cash_surplus" {
		budgetLocal = (headroom * kernel.Amount(pct)) / 100
	} else {
		netCF := e.QueryCashflow(lang).NetMonthlySurplus
		if netCF <= 0 {
			return nil
		}
		budgetLocal = (netCF * kernel.Amount(pct)) / 100
		if budgetLocal > headroom {
			budgetLocal = headroom
		}
	}
	minOrder := kernel.Amount(math.Round(1_000 * localFX))
	if minOrder < 1 {
		minOrder = 1
	}
	if budgetLocal < minOrder {
		return nil
	}

	var applied []kernel.CommandEnvelope
	buyBucket := func(bucket string, amtLocal kernel.Amount) bool {
		if amtLocal < minOrder {
			return false
		}
		if bucket == "bonds" {
			_, pc, _, _, err := e.activeActorContext(e.State)
			if err != nil || pc.ResidenceCountryID == 0 {
				return false
			}
			raw, _ := MarshalPayload(BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: amtLocal, TenorMonths: 24})
			env := kernel.CommandEnvelope{Type: CmdBuyBond, Payload: raw}
			if _, applyErr := e.Apply(env); applyErr != nil {
				return false
			}
			applied = append(applied, env)
			return true
		}
		mv := e.QueryMarkets(lang, 0, 0)
		mkts := mv.Equities
		var chosen *EquityRow
		for i := range mkts {
			m := &mkts[i]
			if m.Price <= 0 {
				continue
			}
			sec := strings.ToLower(m.SectorID)
			if bucket == "index" && (strings.Contains(sec, "index") || strings.Contains(sec, "global") || strings.Contains(sec, "etf")) {
				chosen = m
				break
			}
			if bucket == "tech" && strings.Contains(sec, "tech") {
				chosen = m
				break
			}
		}
		if chosen == nil && len(mkts) > 0 {
			chosen = &mkts[0]
		}
		if chosen == nil || chosen.Price <= 0 {
			return false
		}
		amtInMktCcy := modern.ConvertCurrencyFX(e.State, amtLocal, hud.CashCurrency, chosen.Currency)
		if amtInMktCcy <= 0 {
			return false
		}
		millis, err := kernel.MulDiv(amtInMktCcy, 1000, int64(chosen.Price))
		if err != nil || millis < 10 {
			return false
		}
		raw, _ := MarshalPayload(BuyAssetPayload{MarketID: chosen.MarketID, Millis: int64(millis)})
		env := kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: raw}
		if _, applyErr := e.Apply(env); applyErr != nil {
			return false
		}
		applied = append(applied, env)
		return true
	}

	switch mode {
	case "bonds":
		buyBucket("bonds", budgetLocal)
	case "index":
		buyBucket("index", budgetLocal)
	case "tech":
		buyBucket("tech", budgetLocal)
	case "balanced_50_50":
		bondAmt := budgetLocal / 2
		idxAmt := budgetLocal - bondAmt
		buyBucket("bonds", bondAmt)
		buyBucket("index", idxAmt)
	}
	return applied
}
