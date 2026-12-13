package business

import (
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statGDPGrowth    kernel.StatID = "modern:stat:gdp_growth"
	statUnemployment kernel.StatID = "modern:stat:unemployment"

	RivalPriceWar        = "price_war"
	RivalTalentPoach     = "talent_poach"
	RivalLobbyRegulation = "lobby_regulation"
)

// System simulates player-owned KindBusiness entities (4 levers, GM delegation, 3 deterministic rival
// reactions when market share > 20%, anti-spike TTM Equity-Value valuation) and investment real-estate
// rental cashflows with vacancy shocks.
type System struct {
	CapitalMarketsPoolID kernel.EntityID
}

func New(capitalMarketsPoolID kernel.EntityID) *System {
	return &System{CapitalMarketsPoolID: capitalMarketsPoolID}
}

func (*System) Name() string        { return "business" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe wires atomic currency redenomination rescaling for player businesses.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	for _, bid := range ctx.State.Entities.ByKind(kernel.KindBusiness) {
		ent := ctx.State.Entities.Get(bid)
		if ent == nil {
			continue
		}
		fc, has, err := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
		if err != nil || !has || fc.Currency != p.Currency {
			continue
		}
		if v, mErr := kernel.MulDiv(fc.MonthlyRevenue, 1, p.Factor); mErr == nil {
			fc.MonthlyRevenue = v
		}
		if v, mErr := kernel.MulDiv(fc.MonthlyPayroll, 1, p.Factor); mErr == nil {
			fc.MonthlyPayroll = v
		}
		if v, mErr := kernel.MulDiv(fc.MonthlyPremisesCost, 1, p.Factor); mErr == nil {
			fc.MonthlyPremisesCost = v
		}
		if v, mErr := kernel.MulDiv(fc.DebtPrincipal, 1, p.Factor); mErr == nil {
			fc.DebtPrincipal = v
		}
		if v, mErr := kernel.MulDiv(fc.SeedCapital, 1, p.Factor); mErr == nil {
			fc.SeedCapital = v
		}
		for i := range fc.TrailingEBITDA {
			if v, mErr := kernel.MulDiv(fc.TrailingEBITDA[i], 1, p.Factor); mErr == nil {
				fc.TrailingEBITDA[i] = v
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
			return err
		}
	}
	return nil
}

// ComputeEquityValue computes anti-spike TTM Equity Value = max(0, 4 * CappedTTM_EBITDA + Cash - Debt).
// Every single-month EBITDA entry is clamped to <= 2.0x trailing median to prevent single-tick pump exploits.
func ComputeEquityValue(fc modern.FirmComponent, cashBalance kernel.Amount) kernel.Amount {
	return modern.ComputeFirmEquityValue(fc, cashBalance)
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	return s.tickBusinesses(ctx)
}

func (s *System) tickBusinesses(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, bid := range ws.Entities.ByKind(kernel.KindBusiness) {
		ent := ws.Entities.Get(bid)
		if ent == nil || !ent.Alive {
			continue
		}
		fc, has, err := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
		if err != nil || !has || !fc.PlayerOwned {
			continue
		}
		cityEnt := ws.Entities.Get(fc.CityID)
		if cityEnt == nil {
			continue
		}
		city, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if !hasCi {
			continue
		}
		countryEnt := ws.Entities.Get(city.CountryID)
		if countryEnt == nil {
			continue
		}
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
		if !hasCC {
			continue
		}

		if fc.Headcount < 1 {
			fc.Headcount = 1
		}
		if fc.Productivity < 0.5 {
			fc.Productivity = 1.0
		}
		_ = ws.RedenomFactor[fc.Currency]

		var ownerID kernel.EntityID
		var ownerEnt *kernel.Entity
		var ownerPC modern.PersonComponent
		var hasOwnerPC bool
		for _, edge := range ws.Graph.Incoming(bid, kernel.RelOwns) {
			if o := ws.Entities.Get(edge.From); o != nil && o.Alive {
				ownerID = edge.From
				ownerEnt = o
				ownerPC, hasOwnerPC, _ = kernel.GetComponent[modern.PersonComponent](o, ctx.Components, modern.CompPerson)
				break
			}
		}

		// Rival reaction expiration or trigger when MarketShare > 20% with >= 12-tick cooldown.
		if fc.RivalReaction != "" && ws.Clock.Tick >= fc.RivalReactionUntil {
			fc.RivalReaction = ""
			fc.RivalReactionUntil = 0
			fc.RivalReactionCooldownUntil = ws.Clock.Tick + 12
		}
		if fc.MarketShare > 0.20 && fc.RivalReaction == "" && ws.Clock.Tick >= fc.RivalReactionCooldownUntil {
			reactions := [3]string{RivalPriceWar, RivalTalentPoach, RivalLobbyRegulation}
			tMod := maxInt64(int64(ws.Clock.Tick), 0) % 3
			idx := (uint64(tMod) + uint64(bid%3)) % 3 // #nosec G115 -- tMod is strictly in [0, 2]
			chosen := reactions[idx]
			fc.RivalReaction = chosen
			fc.RivalReactionUntil = ws.Clock.Tick + 6
			if ownerID == ws.ActiveActorID {
				cause := kernel.NewTextRef("modern.cause.market_dominance", nil)
				ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.rival_reaction", map[string]kernel.ParamValue{
					"Business": kernel.EntityParam(bid),
					"Reaction": kernel.RefParam(kernel.NewTextRef("modern.rival."+chosen, nil)),
				}), &cause)
			}
			if ownerEnt != nil {
				rawStress := 3.0
				if !fc.HasGM {
					rawStress = 6.0
				}
				if hasOwnerPC {
					rawStress = modern.StressEventShock(rawStress, ownerPC.Innate, ownerPC.CongenitalTraits, ownerPC.CrisisAdaptation)
				}
				ownerEnt.BaseStats["core:stat:stress"] = clampVal(ownerEnt.BaseStats["core:stat:stress"]+rawStress, 0, 100)
			}
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventRivalReaction,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: bid,
				Payload: modern.RivalReactionPayload{
					BusinessID: bid,
					CityID:     fc.CityID,
					SectorID:   fc.SectorID,
					Reaction:   chosen,
				},
			})
		}

		// Compute worker payroll separately from fixed GM SG&A overhead so hiring a GM reduces EBITDA instead of inflating revenue.
		scaledWage := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[fc.Currency])
		poachMult := 1.0
		if fc.RivalReaction == RivalTalentPoach {
			poachMult = 1.10
		}
		payBps := int64(math.Round(poachMult * 10_000))
		unitWage, _ := kernel.MulDiv(scaledWage, payBps, 10_000)
		operatingPayroll, _ := kernel.MulDiv(unitWage, int64(fc.Headcount), 1)
		totalPayroll := operatingPayroll
		heirHandoverContinuity := false
		if fc.HasGM && fc.HeirGMID != 0 && ws.Clock.Tick < fc.HandoverBonusUntil {
			if heirEnt := ws.Entities.Get(fc.HeirGMID); heirEnt != nil && heirEnt.Alive {
				heirHandoverContinuity = true
			}
		}
		if fc.HasGM {
			gmNumerator := int64(16)
			if heirHandoverContinuity {
				gmNumerator = 8 // 50% reduced GM overhead during heir continuity handover
			}
			if gmPay, gErr := kernel.MulDiv(scaledWage, gmNumerator, 10); gErr == nil {
				totalPayroll += gmPay
			}
		}

		usingOwnPremises := false
		premisesRenovBonus := false
		if fc.PremisesPropertyID != 0 {
			if pEnt := ws.Entities.Get(fc.PremisesPropertyID); pEnt != nil && pEnt.Alive {
				if prop, hasP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, ctx.Components, modern.CompProperty); hasP &&
					prop.OccupiedByBusinessID == bid && fc.Headcount <= prop.CapacityHeadcount &&
					(ownerID == 0 || len(ws.Graph.FindBetween(ownerID, fc.PremisesPropertyID, kernel.RelOwns)) > 0) {
					usingOwnPremises = true
					if prop.Condition >= 75.0 && prop.RenovationLevel >= 1 {
						premisesRenovBonus = true
					}
				}
			}
			if !usingOwnPremises {
				fc.PremisesPropertyID = 0
			}
		}

		// Revenue driven solely by operatingPayroll, owner efficiency/hybrid drag when self-managed, and macro/marketing levers.
		gdp := countryEnt.BaseStats[statGDPGrowth]
		secBonus := city.SectorBonuses[fc.SectorID]
		priceMult := (1.0 + fc.PricingLever) * (1.0 - 0.85*fc.PricingLever) // concave elasticity around 0
		mktBoost := 1.0 + fc.MarketingLever*1.35
		warPenalty := 1.0
		if fc.RivalReaction == RivalPriceWar {
			warPenalty = 0.88
		}
		noise := 1.0 + clampVal(ws.RNG.NormFloat64()*0.05, -0.15, 0.15)
		_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
		shockRevMult := 1.0
		if _, hasE := modern.HasActiveShock(mr, modern.ShockEnergy, city.CountryID); hasE && fc.SectorID == "energy" && modern.IsEnergyExporterISO(cc.ISO3) {
			shockRevMult *= 1.15
		}
		if _, hasC := modern.HasActiveShock(mr, modern.ShockCreditCrisis, city.CountryID); hasC {
			shockRevMult *= 0.88
		}
		if _, hasTW := modern.HasActiveShock(mr, modern.ShockTradeWar, city.CountryID); hasTW {
			switch fc.SectorID {
			case "consumer":
				shockRevMult *= 0.95
			case "defense":
				shockRevMult *= 1.08
			}
		}
		revMult := clampVal((1.15+gdp*2.0+secBonus)*fc.Productivity*priceMult*mktBoost*warPenalty*noise*shockRevMult-float64(fc.Headcount)*0.0005, 0.40, 3.20)
		if premisesRenovBonus {
			revMult = clampVal(revMult*1.05, 0.40, 3.20)
		}
		if heirHandoverContinuity {
			revMult = clampVal(revMult*1.10, 0.40, 3.20)
		}
		if ownerEnt != nil && gdp < 0.01 {
			for _, ce := range ws.Graph.Outgoing(ownerEnt.ID, kernel.RelClient) {
				if ce.Strength >= 60 && modern.HasRelationTag(ce, "role:key_client") {
					if cEnt := ws.Entities.Get(ce.OtherEnd(ownerEnt.ID)); cEnt != nil && cEnt.Alive {
						revMult = clampVal(revMult*1.08, 0.40, 3.20)
						break
					}
				}
			}
		}
		reinvProdMult := 1.0
		if !fc.HasGM && ownerEnt != nil {
			eff := ws.Modifiers.EvalValue([]kernel.EntityID{ownerEnt.ID}, "modern:stat:efficiency", 1.0, 0.50, 1.50, true)
			revMult *= clampVal(eff, 0.65, 1.15)
			if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ownerEnt, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
				revMult *= 0.82
				reinvProdMult = 0.50
			}
			if ownerEnt.ID == ws.ActiveActorID && ws.Focus == kernel.FocusRecover {
				fc.Productivity = clampVal(fc.Productivity-0.01, 0.70, 2.5)
			}
		}
		revBps := int64(math.Round(revMult * 10_000))
		revenue, _ := kernel.MulDiv(operatingPayroll, revBps, 10_000)

		// SFC Transfers: HouseholdPool -> Business (revenue), Business -> HouseholdPool (payroll & marketing).
		if cc.HouseholdPoolID != 0 && revenue > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, bid, fc.Currency, revenue, "business:revenue", true); err != nil {
				return err
			}
		}

		// Marketing spend & lobby regulation compliance fee.
		mktCost, _ := kernel.MulDiv(revenue, int64(math.Round(fc.MarketingLever*10_000)), 10_000)
		if mktCost > 0 && cc.HouseholdPoolID != 0 && ws.Ledger.Balance(bid, fc.Currency) >= mktCost {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, mktCost, "business:marketing", false)
		}
		var lobbyFee kernel.Amount
		if fc.RivalReaction == RivalLobbyRegulation && cc.TreasuryID != 0 {
			lobbyFee, _ = kernel.MulDiv(revenue, 500, 10_000)
			if lobbyFee > 0 && ws.Ledger.Balance(bid, fc.Currency) >= lobbyFee {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.TreasuryID, fc.Currency, lobbyFee, "business:compliance", false)
			}
		}

		payOut := minAmount(totalPayroll, ws.Ledger.Balance(bid, fc.Currency))
		if payOut > 0 && cc.HouseholdPoolID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, payOut, "business:payroll", false)
		}

		marketPremises := modern.ComputeBusinessPremisesRent(scaledWage, city.RentIndex, fc.Headcount, fc.SectorID)
		premisesCost := marketPremises
		premisesReason := "business:premises_rent"
		if usingOwnPremises {
			premisesCost, _ = kernel.MulDiv(marketPremises, 35, 100)
			premisesReason = "business:premises_carry"
		}
		if premisesCost > 0 && cc.HouseholdPoolID != 0 && ws.Ledger.Balance(bid, fc.Currency) >= premisesCost {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, premisesCost, premisesReason, false)
		}

		fc.MonthlyRevenue = revenue
		fc.MonthlyPayroll = totalPayroll
		fc.MonthlyPremisesCost = premisesCost
		ebitda := revenue - totalPayroll - mktCost - lobbyFee - premisesCost
		fc.TrailingEBITDA = append(fc.TrailingEBITDA, ebitda)
		if len(fc.TrailingEBITDA) > 24 {
			fc.TrailingEBITDA = fc.TrailingEBITDA[len(fc.TrailingEBITDA)-24:]
		}

		// Update market share (grows with marketing & competitive pricing, decays under rival pressure).
		shareDelta := fc.MarketingLever*0.08 - fc.PricingLever*0.04 + 0.002*float64(fc.Headcount)/10.0 - 0.004
		if fc.RivalReaction != "" {
			shareDelta -= 0.008
		}
		fc.MarketShare = clampVal(fc.MarketShare+shareDelta, 0.01, 0.85)

		ageMonths := int(ws.Clock.Tick - ent.CreatedAt)
		if ageMonths < 0 {
			ageMonths = 0
		}
		if ageMonths >= 3 {
			ownerEdu := 50.0
			ownerInnate := modern.DefaultInnateAttributes()
			var ownerCong []string
			if ownerEnt != nil {
				if ed, okEdu := ownerEnt.BaseStats["core:stat:education"]; okEdu {
					ownerEdu = ed
				}
			}
			if hasOwnerPC {
				ownerInnate = ownerPC.Innate
				ownerCong = ownerPC.CongenitalTraits
			}
			cashRunway := float64(ws.Ledger.Balance(bid, fc.Currency)) / float64(maxAmount(operatingPayroll, 1))
			_, hasCreditShock := modern.HasActiveShock(mr, modern.ShockCreditCrisis, city.CountryID)
			failHaz := modern.MonthlyBusinessFailureHazard(ageMonths, fc.SectorID, gdp, fc.HasGM, fc.Productivity, ownerEdu, ownerInnate, ownerCong, fc.DistressStreak, hasCreditShock, cashRunway)
			if kernel.SplitRNG(ws.Seed, "biz_viability", bid, ws.Clock.Tick).Float64() < failHaz {
				if cashRunway >= 3.0 && fc.DistressStreak < 2 {
					fc.DistressStreak += 2
					fc.Productivity = clampVal(fc.Productivity-0.08, 0.55, 2.5)
				} else {
					s.liquidatePlayerBusiness(ctx, ws, bid, ent, &fc, cc, ownerID, ownerEnt, &ownerPC, hasOwnerPC)
					if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
						return err
					}
					continue
				}
			}
		}

		// Reinvestment improves productivity proportionally to actual capex spent; remaining positive EBITDA pays corp tax + owner dividend (+ withholding).
		if ebitda > 0 {
			fc.DistressStreak = 0
			reinvBps := int64(math.Round(clampVal(fc.ReinvestLever, 0, 0.50) * 10_000))
			reinvAmt, _ := kernel.MulDiv(ebitda, reinvBps, 10_000)
			var actualReinv kernel.Amount
			if reinvAmt > 0 && cc.HouseholdPoolID != 0 {
				bizCash := ws.Ledger.Balance(bid, fc.Currency)
				if bizCash > 0 {
					actualReinv = minAmount(reinvAmt, bizCash)
					if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, actualReinv, "business:reinvest_capex", false); err == nil {
						frac := float64(actualReinv) / float64(reinvAmt)
						fc.Productivity = clampVal(fc.Productivity+0.015*fc.ReinvestLever*reinvProdMult*frac, 0.5, 2.5)
					} else {
						actualReinv = 0
					}
				}
			}
			taxable := ebitda - actualReinv
			taxBps := int64(math.Round(cc.IncomeTaxRate * 6000))
			taxAmt, _ := kernel.MulDiv(taxable, taxBps, 10_000)
			if taxAmt > 0 && cc.TreasuryID != 0 && ws.Ledger.Balance(bid, fc.Currency) >= taxAmt {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.TreasuryID, fc.Currency, taxAmt, "business:corp_tax", false)
			}
			divAmt := taxable - taxAmt
			if divAmt > 0 && ws.Ledger.Balance(bid, fc.Currency) >= divAmt && ownerID != 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, ownerID, fc.Currency, divAmt, "business:dividend", false); err == nil && cc.CapGainsTaxRate > 0 && cc.TreasuryID != 0 {
					divTaxBps := int64(math.Round(clampVal(cc.CapGainsTaxRate, 0, 0.55) * 10_000))
					if divTax, tErr := kernel.MulDiv(divAmt, divTaxBps, 10_000); tErr == nil && divTax > 0 {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, ownerID, cc.TreasuryID, fc.Currency, divTax, "tax:dividend", false)
					}
				}
			}
			if !fc.ProfitMilestoneAwarded && len(fc.TrailingEBITDA) >= 3 {
				n := len(fc.TrailingEBITDA)
				if fc.TrailingEBITDA[n-3] > 0 && fc.TrailingEBITDA[n-2] > 0 && fc.TrailingEBITDA[n-1] > 0 {
					fc.ProfitMilestoneAwarded = true
					if ownerID == ws.ActiveActorID {
						ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.biz_profit_milestone", map[string]kernel.ParamValue{
							"Firm": kernel.EntityParam(bid),
						}), nil)
					}
					if ownerID != 0 {
						ctx.Bus.Emit(kernel.Event{
							Type:     modern.EventReliefShock,
							Tick:     ws.Clock.Tick,
							Seq:      ws.NextEventSeq(),
							SourceID: bid,
							Payload: modern.ReliefShockPayload{
								PersonID: ownerID,
								Key:      "biz_profit_milestone",
								Shock:    modern.ReliefShockBizProfitMilestone(),
							},
						})
					}
				}
			}
		} else {
			fc.DistressStreak++
			if fc.DistressStreak >= 4 && ws.Ledger.Balance(bid, fc.Currency) < operatingPayroll/2 {
				s.liquidatePlayerBusiness(ctx, ws, bid, ent, &fc, cc, ownerID, ownerEnt, &ownerPC, hasOwnerPC)
			}
		}

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
			return err
		}
	}
	return nil
}

func (s *System) liquidatePlayerBusiness(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	bid kernel.EntityID,
	ent *kernel.Entity,
	fc *modern.FirmComponent,
	cc modern.CountryComponent,
	ownerID kernel.EntityID,
	ownerEnt *kernel.Entity,
	ownerPC *modern.PersonComponent,
	hasOwnerPC bool,
) {
	sweepPool := s.CapitalMarketsPoolID
	if sweepPool == 0 {
		sweepPool = cc.HouseholdPoolID
	}
	remCash := ws.Ledger.Balance(bid, fc.Currency)
	if remCash > 0 && sweepPool != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, sweepPool, fc.Currency, remCash, "business:insolvency_sweep", false)
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == bid {
			c.Active = false
		}
	}
	ws.Contracts.RebuildIndexes()
	if fc.PremisesPropertyID != 0 {
		if pEnt := ws.Entities.Get(fc.PremisesPropertyID); pEnt != nil && pEnt.Alive {
			if prop, hasP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, ctx.Components, modern.CompProperty); hasP && prop.OccupiedByBusinessID == bid {
				prop.OccupiedByBusinessID = 0
				if prop.VacantMonths < 2 {
					prop.VacantMonths = 2
				}
				_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompProperty, prop)
			}
		}
		fc.PremisesPropertyID = 0
	}
	ent.Alive = false
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventFirmBankrupt,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: bid,
		Payload: modern.FirmBankruptPayload{
			FirmID:   bid,
			CityID:   fc.CityID,
			SectorID: fc.SectorID,
		},
	})
	if ownerEnt != nil && ownerEnt.Alive {
		ownerEnt.BaseStats["core:stat:reputation"] = clampVal(ownerEnt.BaseStats["core:stat:reputation"]-8.0, -100, 100)
		rawShock := 14.0
		if !fc.HasGM {
			rawShock = 22.0
		}
		if hasOwnerPC {
			shock := modern.StressEventShock(rawShock, ownerPC.Innate, ownerPC.CongenitalTraits, ownerPC.CrisisAdaptation)
			ownerEnt.BaseStats["core:stat:stress"] = clampVal(ownerEnt.BaseStats["core:stat:stress"]+shock, 0, 100)
			ownerPC.ActiveTraumas = modern.UpsertTrauma(ownerPC.ActiveTraumas, modern.StressTrauma{
				ID:            fmt.Sprintf("biz_insolvency:%d", bid),
				Kind:          "business",
				SourceKey:     "modern.chron.firm_bankrupt",
				TargetID:      bid,
				InitialLoad:   14.0,
				HalfLifeMo:    5.0,
				StartTick:     ws.Clock.Tick,
				ExpiresTick:   ws.Clock.Tick + 12,
				BWPenalty:     6,
				BWExpiresTick: ws.Clock.Tick + 2,
			}, ws.Clock.Tick)
			ownerPC.CrisisAdaptation = math.Min(0.60, ownerPC.CrisisAdaptation+0.25)
			_ = kernel.SetComponent(ownerEnt, ctx.Components, modern.CompPerson, *ownerPC)
		} else {
			ownerEnt.BaseStats["core:stat:stress"] = clampVal(ownerEnt.BaseStats["core:stat:stress"]+rawShock, 0, 100)
		}
		if ownerID == ws.ActiveActorID {
			cause := kernel.NewTextRef("modern.cause.distress", nil)
			ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.firm_bankrupt", map[string]kernel.ParamValue{
				"Firm": kernel.EntityParam(bid),
			}), &cause)
		}
	}
}

func clampVal(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minAmount(a, b kernel.Amount) kernel.Amount {
	if a < b {
		return a
	}
	return b
}

func maxAmount(a, b kernel.Amount) kernel.Amount {
	if a > b {
		return a
	}
	return b
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
