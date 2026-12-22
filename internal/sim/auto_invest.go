package sim

import (
	"math"
	"strings"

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
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return 0
	}
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "" || mode == "off" {
		return 0
	}
	hud := e.QueryHUD(lang, "")
	if !hud.Alive || hud.AutopilotEnabled || hud.AgeYears < 18 {
		return 0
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
		return 0
	}
	headroom := hud.CashLocal - reserve
	var budgetLocal kernel.Amount
	if strings.ToLower(strings.TrimSpace(cfg.Basis)) == "cash_surplus" {
		budgetLocal = (headroom * kernel.Amount(pct)) / 100
	} else {
		netCF := e.QueryCashflow(lang).NetMonthlySurplus
		if netCF <= 0 {
			return 0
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
		return 0
	}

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
			_, applyErr := e.Apply(kernel.CommandEnvelope{Type: CmdBuyBond, Payload: raw})
			return applyErr == nil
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
		millis, err := kernel.MulDiv(amtLocal, 1000, int64(chosen.Price))
		if err != nil || millis < 10 {
			return false
		}
		raw, _ := MarshalPayload(BuyAssetPayload{MarketID: chosen.MarketID, Millis: int64(millis)})
		_, applyErr := e.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: raw})
		return applyErr == nil
	}

	orders := 0
	switch mode {
	case "bonds":
		if buyBucket("bonds", budgetLocal) {
			orders++
		}
	case "index":
		if buyBucket("index", budgetLocal) {
			orders++
		}
	case "tech":
		if buyBucket("tech", budgetLocal) {
			orders++
		}
	case "balanced_50_50":
		bondAmt := budgetLocal / 2
		idxAmt := budgetLocal - bondAmt
		if buyBucket("bonds", bondAmt) {
			orders++
		}
		if buyBucket("index", idxAmt) {
			orders++
		}
	}
	return orders
}
