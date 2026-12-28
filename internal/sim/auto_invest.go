package sim

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// AutoInvestRoboFeeBps is the automated robo-advisor execution & management fee (0.75% = 75 bps)
// applied to Auto-Invest buy, bond, and cash-reserve sell orders so automated DCA carries a real
// fee trade-off versus manual self-directed brokerage execution (0 bps).
const AutoInvestRoboFeeBps = 75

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
	minOrder := kernel.Amount(math.Round(1_000 * localFX))
	if minOrder < 1 {
		minOrder = 1
	}

	var arrearsLocal kernel.Amount
	for _, c := range e.State.Contracts.ActiveOutflows() {
		if c.Payer == e.State.ActiveActorID && c.ArrearsAmount > 0 {
			arrearsLocal += modern.ConvertCurrencyFX(e.State, c.ArrearsAmount, c.Resource, hud.CashCurrency)
		}
	}

	// Reverse DCA: automatically sell liquid equities to replenish the cash reserve when cash drops
	// below 75% of the configured reserve floor or unpaid arrears exist.
	if hud.CashLocal < reserve || arrearsLocal > 0 {
		if hud.CashLocal < (reserve*3)/4 || arrearsLocal > 0 {
			targetCash := reserve + arrearsLocal
			shortfall := targetCash - hud.CashLocal
			if shortfall >= minOrder {
				return e.runAutoInvestReverseSell(lang, hud, targetCash, minOrder)
			}
		}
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
	if budgetLocal < minOrder {
		return nil
	}

	var applied []kernel.CommandEnvelope
	buyBucket := func(bucket string, amtLocal kernel.Amount) bool {
		if amtLocal < minOrder {
			return false
		}
		// Net out robo-advisor fee headroom so orders never breach cash reserve or affordability.
		netAmtLocal := (amtLocal * 10_000) / (10_000 + AutoInvestRoboFeeBps)
		if netAmtLocal < minOrder {
			return false
		}
		if bucket == "bonds" {
			_, pc, _, _, err := e.activeActorContext(e.State)
			if err != nil || pc.ResidenceCountryID == 0 {
				return false
			}
			raw, _ := MarshalPayload(BuyBondPayload{
				CountryID:        pc.ResidenceCountryID,
				Principal:        netAmtLocal,
				TenorMonths:      24,
				AutoInvestFeeBps: AutoInvestRoboFeeBps,
			})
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
		amtInMktCcy := modern.ConvertCurrencyFX(e.State, netAmtLocal, hud.CashCurrency, chosen.Currency)
		if amtInMktCcy <= 0 {
			return false
		}
		millis, err := kernel.MulDiv(amtInMktCcy, 1000, int64(chosen.Price))
		if err != nil || millis < 10 {
			return false
		}
		raw, _ := MarshalPayload(BuyAssetPayload{
			MarketID:         chosen.MarketID,
			Millis:           int64(millis),
			AutoInvestFeeBps: AutoInvestRoboFeeBps,
		})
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

func (e *Engine) runAutoInvestReverseSell(lang string, hud HUDView, targetCash, minOrder kernel.Amount) []kernel.CommandEnvelope {
	ws := e.State
	actorID := ws.ActiveActorID
	mv := e.QueryMarkets(lang, 0, 0)

	type eqCand struct {
		row      EquityRow
		valueUSD kernel.Amount
	}
	var cands []eqCand
	for _, eq := range mv.Equities {
		if eq.OwnedMillis < 100 || eq.Price <= 0 || eq.FrozenByCountryID != 0 || eq.FounderLockupLeft > 0 {
			continue
		}
		// Anti-churn guard: never auto-sell a position bought on the exact same tick (avoids wash-sale round-trips).
		rels := ws.Graph.FindBetween(actorID, eq.MarketID, kernel.RelOwns)
		if len(rels) == 0 {
			continue
		}
		if rel := ws.Graph.Get(rels[0]); rel != nil {
			if lastBuy := rel.Meta["last_buy_tick"]; lastBuy > 0 && ws.Clock.Tick <= kernel.Tick(math.Round(lastBuy)) {
				continue
			}
		}
		valLocal, errVal := kernel.MulDiv(eq.Price, eq.OwnedMillis, 1000)
		if errVal != nil || valLocal <= 0 {
			continue
		}
		valUSD := modern.ConvertCurrencyFX(ws, valLocal, eq.Currency, kernel.ReserveCurrency)
		cands = append(cands, eqCand{row: eq, valueUSD: valUSD})
	}
	if len(cands) == 0 {
		return nil
	}
	slices.SortFunc(cands, func(a, b eqCand) int {
		if c := cmp.Compare(b.valueUSD, a.valueUSD); c != 0 {
			return c
		}
		return cmp.Compare(a.row.MarketID, b.row.MarketID)
	})

	var applied []kernel.CommandEnvelope
	liquidNowLocal := func() kernel.Amount {
		liquidUSD := modern.ComputeLiquidUSD(ws, actorID)
		return modern.ConvertCurrencyFX(ws, liquidUSD, kernel.ReserveCurrency, hud.CashCurrency)
	}
	shortfall := targetCash - max(hud.CashLocal, liquidNowLocal())
	for _, ec := range cands {
		if shortfall < minOrder {
			break
		}
		eq := ec.row
		maxSellable, _, _ := ComputeMaxSellableAssetMillis(ws, e.Components, actorID, eq.MarketID)
		if maxSellable > eq.OwnedMillis {
			maxSellable = eq.OwnedMillis
		}
		if maxSellable < 10 {
			continue
		}
		// Gross-up ~12% to absorb capital gains withholding, sell slippage, and robo-advisor fee.
		grossNeedLocal := kernel.Amount(math.Ceil(float64(shortfall) * 1.12))
		needMktCcy := modern.ConvertCurrencyFX(ws, grossNeedLocal, hud.CashCurrency, eq.Currency)
		if needMktCcy <= 0 {
			needMktCcy = 1
		}
		needMillisF := math.Ceil(float64(needMktCcy) * 1000.0 / float64(eq.Price))
		var sellMillis int64
		if needMillisF >= float64(maxSellable) {
			sellMillis = maxSellable
		} else {
			sellMillis = max(int64(needMillisF), 10)
		}
		raw, _ := MarshalPayload(SellAssetPayload{
			MarketID:         eq.MarketID,
			Millis:           sellMillis,
			AutoInvestFeeBps: AutoInvestRoboFeeBps,
		})
		env := kernel.CommandEnvelope{Type: CmdSellAsset, Payload: raw}
		if _, applyErr := e.Apply(env); applyErr != nil {
			continue
		}
		applied = append(applied, env)
		shortfall = targetCash - liquidNowLocal()
	}
	return applied
}
