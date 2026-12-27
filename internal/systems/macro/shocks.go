package macro

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// stepMacroRegime updates housing heat cycles, endogenous sovereign debt restructurings,
// tariff edges, and global macro shock regimes deterministically on modern:pool:macro_regime.
func stepMacroRegime(ctx *kernel.TickContext) error {
	if ctx == nil || ctx.State == nil || ctx.Components == nil {
		return nil
	}
	ws := ctx.State
	ent, mr := modern.FindOrCreateMacroRegime(ws, ctx.Components)
	if ent == nil {
		return nil
	}
	if mr.HousingHeatByCty == nil {
		mr.HousingHeatByCty = make(map[kernel.EntityID]float64)
	}

	countryIDs := ws.Entities.ByKind(kernel.KindCountry)

	// 1. Expire elapsed shocks and clean up shock-spawned bilateral tariff edges.
	kept := make([]modern.ActiveMacroShock, 0, len(mr.ActiveShocks))
	for _, sh := range mr.ActiveShocks {
		if sh.EndTick <= ws.Clock.Tick {
			if sh.Kind == modern.ShockTradeWar {
				for _, cid := range countryIDs {
					for _, edge := range ws.Graph.Incoming(cid, kernel.RelTariffs) {
						if edge.CreatedAt == sh.StartTick {
							ws.Graph.Remove(edge.ID)
						}
					}
				}
			}
			if ctx.State.ActiveActorID != 0 {
				ctx.RecordWorldChronicle("macro", kernel.NewTextRef("modern.chron.macro_shock_ended", map[string]kernel.ParamValue{
					"Shock": kernel.RefParam(kernel.NewTextRef("modern.macro_shock."+sh.Kind, nil)),
				}), nil)
			}
			continue
		}
		kept = append(kept, sh)
	}
	mr.ActiveShocks = kept

	// Check current credit crisis status across countries for housing bust triggers.
	_, globalCreditCrisis := modern.HasActiveShock(mr, modern.ShockCreditCrisis, 0)

	// 2. Update per-country housing heat, boom/bust cycles, and endogenous sovereign haircuts.
	hotHousingCount := 0
	for _, cid := range countryIDs {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cc, hasCC, err := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if err != nil || !hasCC {
			continue
		}

		gdp := cEnt.BaseStats[StatGDPGrowth]
		cpi := cEnt.BaseStats[StatInflation]
		rate := cEnt.BaseStats[StatPolicyRate]
		stab := cEnt.BaseStats[StatStability]
		realRate := rate - cpi

		heat := kernel.Clamp(mr.HousingHeatByCty[cid], -1.0, 1.0)
		if realRate < 0.0 && gdp > cc.PotentialGDP {
			heat = kernel.Clamp(heat+0.035, -1.0, 1.0)
		} else if realRate > 0.03 {
			heat = kernel.Clamp(heat-0.04, -1.0, 1.0)
		} else {
			heat *= 0.96
		}
		mr.HousingHeatByCty[cid] = heat
		if heat > 0.65 {
			hotHousingCount++
		}

		_, hasBoom := modern.HasActiveShock(mr, modern.ShockHousingBoom, cid)
		_, hasBust := modern.HasActiveShock(mr, modern.ShockHousingBust, cid)
		rngCty := kernel.SplitRNG(ws.Seed, "macro_cty_shock", cid, ws.Clock.Tick)

		if ws.Clock.Tick >= 12 {
			if heat > 0.65 && (realRate > 0.03 || globalCreditCrisis) && !hasBust {
				mr.ActiveShocks = removeCountryShock(mr.ActiveShocks, modern.ShockHousingBoom, cid)
				dur := kernel.Tick(18 + rngCty.IntN(7))
				sh := modern.ActiveMacroShock{
					ID:                fmt.Sprintf("bust_%d_%d", cid, ws.Clock.Tick),
					Kind:              modern.ShockHousingBust,
					Severity:          1.0,
					StartTick:         ws.Clock.Tick,
					EndTick:           ws.Clock.Tick + dur,
					OriginCountryID:   cid,
					AffectedCountries: []kernel.EntityID{cid},
				}
				mr.ActiveShocks = append(mr.ActiveShocks, sh)
				mr.HousingHeatByCty[cid] = 0.20
				emitMacroShockStart(ctx, sh, dur)
			} else if !hasBoom && !hasBust && heat > 0.45 && realRate < 0.0 && rngCty.Float64() < modern.AnnualToTickHazard(0.38, 12) {
				dur := kernel.Tick(24 + rngCty.IntN(25))
				sh := modern.ActiveMacroShock{
					ID:                fmt.Sprintf("boom_%d_%d", cid, ws.Clock.Tick),
					Kind:              modern.ShockHousingBoom,
					Severity:          1.0,
					StartTick:         ws.Clock.Tick,
					EndTick:           ws.Clock.Tick + dur,
					OriginCountryID:   cid,
					AffectedCountries: []kernel.EntityID{cid},
				}
				mr.ActiveShocks = append(mr.ActiveShocks, sh)
				emitMacroShockStart(ctx, sh, dur)
			}

			// Endogenous Sovereign Debt Crisis & Haircut (v1.4.0 composite fiscal stress + legacy fallback).
			_, hasHaircut := modern.HasActiveShock(mr, modern.ShockSovereignHaircut, cid)
			debtToGDP := cc.DebtToGDP
			fxShare := cc.ForeignDebtShare
			if debtToGDP <= 0 {
				debtToGDP, fxShare, _ = modern.DefaultSovereignFiscalForISO(cc.ISO3)
			}
			isRes := modern.IsReserveCurrencyISO(cc.ISO3)
			var sancDrag float64
			for _, edge := range ws.Graph.Incoming(cid, kernel.RelSanctions) {
				sancDrag += edge.Strength * 0.03
			}
			rate := cEnt.BaseStats[StatPolicyRate]
			effRate := modern.SovereignBondYieldV140(rate, stab, cpi, 60, debtToGDP, fxShare, sancDrag, isRes, cc.ISO3)
			thresh := 0.55
			if isRes {
				thresh = 1.20
			}
			fiscalStress := math.Max(0, debtToGDP-thresh)*1.5 +
				math.Max(0, effRate-0.12)*2.0 +
				fxShare*math.Max(0, cpi-0.15)*2.0 +
				sancDrag*1.5 +
				math.Max(0, 50.0-stab)*0.02

			haircutHazard := 0.0
			if stab < 45.0 && cpi > 0.22 {
				// AUD-13: IMF Laeven-Valencia calibrated annual acute twin-crisis sovereign default hazard via AnnualToTickHazard.
				annualDefault := 0.45
				if globalCreditCrisis {
					annualDefault = 0.65
				}
				haircutHazard = modern.AnnualToTickHazard(annualDefault, 12)
			} else if fiscalStress >= 1.15 && (!isRes || debtToGDP > 2.80) {
				annualDefault := kernel.Clamp((fiscalStress-1.10)*0.18, 0.02, 0.25)
				if globalCreditCrisis {
					annualDefault = math.Min(0.32, annualDefault*1.35)
				}
				haircutHazard = modern.AnnualToTickHazard(annualDefault, 12)
			}
			if haircutHazard > 0 && !hasHaircut && rngCty.Float64() < haircutHazard {
				haircutFrac := 0.20 + rngCty.Float64()*0.25
				if err := ApplySovereignHaircut(ctx, cEnt, &cc, haircutFrac, 12); err != nil {
					return err
				}
				if cc.DebtToGDP > 0 {
					cc.DebtToGDP = kernel.Clamp(cc.DebtToGDP*(1.0-haircutFrac), 0.15, 3.20)
				}
				cc.SovereignRating = "D"
				if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
					return err
				}
				sh := modern.ActiveMacroShock{
					ID:                fmt.Sprintf("haircut_%d_%d", cid, ws.Clock.Tick),
					Kind:              modern.ShockSovereignHaircut,
					Severity:          haircutFrac / 0.30,
					StartTick:         ws.Clock.Tick,
					EndTick:           ws.Clock.Tick + 15,
					OriginCountryID:   cid,
					AffectedCountries: []kernel.EntityID{cid},
				}
				mr.ActiveShocks = append(mr.ActiveShocks, sh)
			}
			// v2.18.0 H2: Endogenous ShockCurrencyCrisis for high-inflation non-reserve economies (triggers retail FX capital controls).
			_, hasCurrCrisis := modern.HasActiveShock(mr, modern.ShockCurrencyCrisis, cid)
			if !isRes && !hasCurrCrisis && cpi > 0.22 && (sancDrag > 0.01 || stab < 55.0) {
				if rngCty.Float64() < modern.AnnualToTickHazard(0.50, 12) {
					mr.ActiveShocks = append(mr.ActiveShocks, modern.ActiveMacroShock{
						ID:                fmt.Sprintf("currency_crisis_%d_%d", cid, ws.Clock.Tick),
						Kind:              modern.ShockCurrencyCrisis,
						Severity:          kernel.Clamp(cpi/0.25, 0.8, 2.0),
						StartTick:         ws.Clock.Tick,
						EndTick:           ws.Clock.Tick + 18,
						OriginCountryID:   cid,
						AffectedCountries: []kernel.EntityID{cid},
					})
				}
			}
		}
	}

	// 3. Roll synchronized global shock regimes (Calm / Balanced / Intense preset scaled).
	hasAnyGlobal := false
	for _, sh := range mr.ActiveShocks {
		if sh.Kind == modern.ShockEnergy || sh.Kind == modern.ShockCreditCrisis || sh.Kind == modern.ShockTradeWar {
			hasAnyGlobal = true
			break
		}
	}
	tpyInt := ws.Clock.TicksPerYearInt()
	if tpyInt <= 0 {
		tpyInt = 12
	}
	if !hasAnyGlobal && ws.Clock.Tick >= kernel.Tick(tpyInt) && (mr.LastGlobalTick == 0 || ws.Clock.Tick-mr.LastGlobalTick >= kernel.Tick(tpyInt*3)) {
		freqMult := modern.StorytellerConfigFor(ws.StorytellerPreset).MacroShockFreqMult
		if freqMult <= 0 {
			freqMult = 1.0
		}
		rngGlob := kernel.SplitRNG(ws.Seed, "macro_global_shock", 0, ws.Clock.Tick)
		pEnergy := modern.AnnualToTickHazard(kernel.Clamp(0.030*freqMult, 0.001, 0.50), tpyInt)
		creditAnn := 0.022 * freqMult
		if hotHousingCount >= 2 {
			creditAnn *= 1.5
		}
		pCredit := modern.AnnualToTickHazard(kernel.Clamp(creditAnn, 0.001, 0.50), tpyInt)
		pTrade := modern.AnnualToTickHazard(kernel.Clamp(0.035*freqMult, 0.001, 0.50), tpyInt)

		u := rngGlob.Float64()
		switch {
		case u < pEnergy:
			dur := kernel.Tick(12 + rngGlob.IntN(13))
			sh := modern.ActiveMacroShock{
				ID:        fmt.Sprintf("energy_%d", ws.Clock.Tick),
				Kind:      modern.ShockEnergy,
				Severity:  1.0,
				StartTick: ws.Clock.Tick,
				EndTick:   ws.Clock.Tick + dur,
			}
			mr.ActiveShocks = append(mr.ActiveShocks, sh)
			mr.LastGlobalTick = ws.Clock.Tick
			emitMacroShockStart(ctx, sh, dur)
		case u < pEnergy+pCredit:
			dur := kernel.Tick(18 + rngGlob.IntN(13))
			sh := modern.ActiveMacroShock{
				ID:        fmt.Sprintf("credit_%d", ws.Clock.Tick),
				Kind:      modern.ShockCreditCrisis,
				Severity:  1.0,
				StartTick: ws.Clock.Tick,
				EndTick:   ws.Clock.Tick + dur,
			}
			mr.ActiveShocks = append(mr.ActiveShocks, sh)
			mr.LastGlobalTick = ws.Clock.Tick
			emitMacroShockStart(ctx, sh, dur)
		case u < pEnergy+pCredit+pTrade:
			dur := kernel.Tick(18 + rngGlob.IntN(19))
			sh := modern.ActiveMacroShock{
				ID:        fmt.Sprintf("trade_%d", ws.Clock.Tick),
				Kind:      modern.ShockTradeWar,
				Severity:  1.0,
				StartTick: ws.Clock.Tick,
				EndTick:   ws.Clock.Tick + dur,
			}
			if len(countryIDs) >= 2 {
				cA, cB := pickTradeWarPair(ws, ctx.Components, ctx.Catalog, countryIDs)
				ws.Graph.Add(kernel.Relation{
					From:      cA,
					To:        cB,
					Kind:      kernel.RelTariffs,
					Strength:  0.25,
					CreatedAt: ws.Clock.Tick,
				})
				ws.Graph.Add(kernel.Relation{
					From:      cB,
					To:        cA,
					Kind:      kernel.RelTariffs,
					Strength:  0.25,
					CreatedAt: ws.Clock.Tick,
				})
			}
			mr.ActiveShocks = append(mr.ActiveShocks, sh)
			mr.LastGlobalTick = ws.Clock.Tick
			emitMacroShockStart(ctx, sh, dur)
		}
	}

	if _, hasCC := modern.HasActiveShock(mr, modern.ShockCreditCrisis, 0); hasCC {
		mr.CreditSpreadAdd = 0.035
	} else {
		mr.CreditSpreadAdd = 0.0
	}

	return kernel.SetComponent(ent, ctx.Components, modern.CompMacroRegime, mr)
}

// ApplySovereignHaircut applies an atomically conserved debt write-down and coupon moratorium to all
// alive Sovereign Bonds issued by countryEnt, raising capital controls and devaluing non-reserve FX.
func ApplySovereignHaircut(ctx *kernel.TickContext, countryEnt *kernel.Entity, cc *modern.CountryComponent, haircutFrac float64, moratoriumMonths int) error {
	if ctx == nil || ctx.State == nil || countryEnt == nil || cc == nil {
		return nil
	}
	ws := ctx.State
	frac := kernel.Clamp(haircutFrac, 0.20, 0.45)
	if moratoriumMonths <= 0 {
		moratoriumMonths = 12
	}
	cutBps := int64(math.Round(frac * 10_000.0))
	affectedOwners := make(map[kernel.EntityID]bool)
	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		it := ws.Entities.Get(itemID)
		if it == nil || !it.Alive {
			continue
		}
		bond, ok, err := kernel.GetComponent[modern.BondHoldingComponent](it, ctx.Components, modern.CompBond)
		if err != nil || !ok || bond.CountryID != countryEnt.ID || bond.Principal <= 0 {
			continue
		}
		for _, own := range ws.Graph.Incoming(itemID, kernel.RelOwns) {
			if own.From != 0 {
				affectedOwners[own.From] = true
			}
		}
		cutAmt, mErr := kernel.MulDiv(bond.Principal, cutBps, 10_000)
		if mErr == nil && cutAmt > 0 {
			if cutAmt >= bond.Principal {
				cutAmt = bond.Principal - 1
			}
			bond.Principal -= cutAmt
		}
		if bond.OriginalPrincipal > 0 {
			if origCut, oErr := kernel.MulDiv(bond.OriginalPrincipal, cutBps, 10_000); oErr == nil && origCut > 0 {
				if origCut >= bond.OriginalPrincipal {
					origCut = bond.OriginalPrincipal - 1
				}
				bond.OriginalPrincipal -= origCut
			}
		}
		morUntil := ws.Clock.Tick + kernel.Tick(moratoriumMonths)
		if morUntil > bond.MoratoriumUntilTick {
			bond.MoratoriumUntilTick = morUntil
		}
		bond.HaircutCount++
		if err := kernel.SetComponent(it, ctx.Components, modern.CompBond, bond); err != nil {
			return err
		}
	}
	if len(affectedOwners) > 0 {
		ownerIDs := make([]kernel.EntityID, 0, len(affectedOwners))
		for oid := range affectedOwners {
			ownerIDs = append(ownerIDs, oid)
		}
		slices.Sort(ownerIDs)
		for _, oid := range ownerIDs {
			oEnt := ws.Entities.Get(oid)
			if oEnt == nil || !oEnt.Alive || oEnt.Kind != kernel.KindPerson {
				continue
			}
			if opc, ok, _ := kernel.GetComponent[modern.PersonComponent](oEnt, ctx.Components, modern.CompPerson); ok {
				opc.CrisisAdaptation = modern.BumpCrisisAdaptation(opc.CrisisAdaptation, 0.30)
				_ = kernel.SetComponent(oEnt, ctx.Components, modern.CompPerson, opc)
			}
		}
	}

	if cc.CapitalControlRate < 0.20 {
		cc.CapitalControlRate = 0.20
	}
	if cc.Currency != "" && cc.Currency != ws.ReserveCurrency() && ws.Ledger != nil {
		if fx := ws.Ledger.FXRates[cc.Currency]; fx > 0 {
			ws.Ledger.FXRates[cc.Currency] = fx * 1.20
		}
	}

	pct := int64(math.Round(frac * 100.0))
	ctx.RecordWorldChronicle("macro", kernel.NewTextRef("modern.chron.sovereign_haircut", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(countryEnt.ID),
		"Pct":     kernel.IntParam(pct),
	}), nil)
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventSovereignHaircut,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: countryEnt.ID,
		Payload: modern.SovereignHaircutPayload{
			CountryID:   countryEnt.ID,
			HaircutFrac: frac,
			Moratorium:  moratoriumMonths,
		},
	})
	return nil
}

func pickTradeWarPair(ws *kernel.WorldState, comps *kernel.ComponentRegistry, catalog kernel.WorldCatalog, countryIDs []kernel.EntityID) (kernel.EntityID, kernel.EntityID) {
	// v1.4.0 / v2.3.0: Prefer populist/state-capitalist rivals lacking a TradePact before falling back to ruleset trade-war poles.
	poles := modern.ActiveRuleset(catalog).EffectiveTradeWarPoles()
	poleA, poleB := "", ""
	if len(poles) >= 2 {
		poleA = strings.ToUpper(strings.TrimSpace(poles[0]))
		poleB = strings.ToUpper(strings.TrimSpace(poles[1]))
	}
	var hawkIDs, openIDs []kernel.EntityID
	var poleAID, poleBID kernel.EntityID
	for _, cid := range countryIDs {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, comps, modern.CompCountry); ok {
			if poleA != "" && strings.EqualFold(cc.ISO3, poleA) {
				poleAID = cid
			} else if poleB != "" && strings.EqualFold(cc.ISO3, poleB) {
				poleBID = cid
			}
			if cc.RulingCoalition == modern.CoalitionPopulist || cc.RulingCoalition == modern.CoalitionStateCap {
				hawkIDs = append(hawkIDs, cid)
			} else {
				openIDs = append(openIDs, cid)
			}
		}
	}
	if len(hawkIDs) > 0 && len(openIDs) > 0 {
		for _, h := range hawkIDs {
			for _, o := range openIDs {
				if h != o && len(ws.Graph.FindBetween(h, o, kernel.RelTradePact)) == 0 {
					return h, o
				}
			}
		}
	}
	if poleAID != 0 && poleBID != 0 {
		return poleAID, poleBID
	}
	return countryIDs[0], countryIDs[1]
}

func removeCountryShock(shocks []modern.ActiveMacroShock, kind string, cid kernel.EntityID) []modern.ActiveMacroShock {
	out := shocks[:0]
	for _, sh := range shocks {
		if sh.Kind == kind && len(sh.AffectedCountries) == 1 && sh.AffectedCountries[0] == cid {
			continue
		}
		out = append(out, sh)
	}
	return out
}

func emitMacroShockStart(ctx *kernel.TickContext, sh modern.ActiveMacroShock, dur kernel.Tick) {
	ctx.RecordWorldChronicle("macro", kernel.NewTextRef("modern.chron.macro_shock_started", map[string]kernel.ParamValue{
		"Shock":  kernel.RefParam(kernel.NewTextRef("modern.macro_shock."+sh.Kind, nil)),
		"Months": kernel.IntParam(int64(dur)),
	}), nil)
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventMacroShockStarted,
		Tick:     ctx.State.Clock.Tick,
		Seq:      ctx.State.NextEventSeq(),
		SourceID: sh.OriginCountryID,
		Payload: modern.MacroShockStartedPayload{
			ShockID:           sh.ID,
			Kind:              sh.Kind,
			Severity:          sh.Severity,
			EndTick:           sh.EndTick,
			AffectedCountries: append([]kernel.EntityID(nil), sh.AffectedCountries...),
		},
	})
}
