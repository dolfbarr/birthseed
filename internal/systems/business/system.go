package business

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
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
	bus.Subscribe(modern.EventTradeSecretStolen, s.onTradeSecretStolen)
	bus.Subscribe(modern.EventSecretExposed, s.onSecretExposed)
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
		if v, mErr := kernel.MulDiv(fc.InvestorPrincipal, 1, p.Factor); mErr == nil {
			fc.InvestorPrincipal = v
		}
		if v, mErr := kernel.MulDiv(fc.LastValuation, 1, p.Factor); mErr == nil {
			fc.LastValuation = v
		}
		for i := range fc.CapTable {
			if v, mErr := kernel.MulDiv(fc.CapTable[i].InvestedPrincipal, 1, p.Factor); mErr == nil {
				fc.CapTable[i].InvestedPrincipal = v
			}
		}
		for i := range fc.TrailingEBITDA {
			if v, mErr := kernel.MulDiv(fc.TrailingEBITDA[i], 1, p.Factor); mErr == nil {
				fc.TrailingEBITDA[i] = v
			}
		}
		for i := range fc.Trailing4QtrEBITDA {
			if v, mErr := kernel.MulDiv(fc.Trailing4QtrEBITDA[i], 1, p.Factor); mErr == nil {
				fc.Trailing4QtrEBITDA[i] = v
			}
		}
		for i := range fc.DebtTranches {
			if v, mErr := kernel.MulDiv(fc.DebtTranches[i].Principal, 1, p.Factor); mErr == nil {
				fc.DebtTranches[i].Principal = v
			}
			if v, mErr := kernel.MulDiv(fc.DebtTranches[i].OriginalPrincipal, 1, p.Factor); mErr == nil {
				fc.DebtTranches[i].OriginalPrincipal = v
			}
		}
		for i := range fc.RDPrograms {
			if v, mErr := kernel.MulDiv(fc.RDPrograms[i].MonthlyBudget, 1, p.Factor); mErr == nil {
				fc.RDPrograms[i].MonthlyBudget = v
			}
		}
		if fc.ExternalCEOSalary > 0 {
			if v, mErr := kernel.MulDiv(fc.ExternalCEOSalary, 1, p.Factor); mErr == nil {
				fc.ExternalCEOSalary = v
			}
		}
		if fc.PayrollArrears > 0 {
			if v, mErr := kernel.MulDiv(fc.PayrollArrears, 1, p.Factor); mErr == nil {
				fc.PayrollArrears = v
			}
		}
		if fc.OpExArrears > 0 {
			if v, mErr := kernel.MulDiv(fc.OpExArrears, 1, p.Factor); mErr == nil {
				fc.OpExArrears = v
			}
		}
		if fc.QuarterNetProfitAcc != 0 {
			if v, mErr := kernel.MulDiv(fc.QuarterNetProfitAcc, 1, p.Factor); mErr == nil {
				fc.QuarterNetProfitAcc = v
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

		// v1.4.0 R&D moat effects, external CEO overhead, and trade-pact/tariff revenue modifiers.
		rdOpexDisc, rdRevAdd, rdShareAdd, _, hasPatentMoat := modern.ComputeRDMoatEffects(fc, ws.Clock.Tick)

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
			if hasPatentMoat && reactions[idx] == RivalPriceWar {
				idx = 1 // PatentMoat blocks rival price wars
			}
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
				ownerEnt.BaseStats["core:stat:stress"] = kernel.Clamp(ownerEnt.BaseStats["core:stat:stress"]+rawStress, 0, 100)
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
		arch := modern.NormalizeBusinessArchetype(fc.Archetype)
		archSpec, okArch := modern.LookupBusinessArchetype(arch)
		if !okArch {
			archSpec, _ = modern.LookupBusinessArchetype(modern.BizArchetypeStandard)
			arch = archSpec.ID
		}
		scaledWage := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[fc.Currency])
		poachMult := 1.0
		if fc.RivalReaction == RivalTalentPoach {
			poachMult = 1.10
		}
		payBps := int64(math.Round(poachMult * 10_000))
		unitWage, _ := kernel.MulDiv(scaledWage, payBps, 10_000)
		operatingPayroll, _ := kernel.MulDiv(unitWage, int64(fc.Headcount), 1)
		if rdOpexDisc > 0 {
			discBps := int64(math.Round((1.0 - rdOpexDisc) * 10_000.0))
			if dPay, dErr := kernel.MulDiv(operatingPayroll, discBps, 10_000); dErr == nil && dPay > 0 {
				operatingPayroll = dPay
			}
		}
		totalPayroll := operatingPayroll
		if execRole := modern.EffectiveExecutiveRole(fc); execRole == modern.ExecRoleExecChair || execRole == modern.ExecRoleNonExecChair {
			ceoSalary := fc.ExternalCEOSalary
			if ceoSalary <= 0 {
				ceoSalary, _ = kernel.MulDiv(scaledWage, 32, 10)
			}
			totalPayroll += ceoSalary
		}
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

		// Revenue driven solely by operatingPayroll, archetype economics, owner efficiency/hybrid drag, and macro/marketing levers.
		gdp := countryEnt.BaseStats[statGDPGrowth]
		secBonus := city.SectorBonuses[fc.SectorID]
		effPricing := fc.PricingLever
		if archSpec.PricingLocked {
			effPricing = 0
			fc.PricingLever = 0
		}
		// QA-27: Gate marketing boost strictly on actually paid upfront marketing spend (zero free-ride when cash-exhausted).
		effMktLever := kernel.Clamp(fc.MarketingLever, 0.0, 0.30)
		var mktPaid kernel.Amount
		mktFrac := 0.0
		if effMktLever > 0 && cc.HouseholdPoolID != 0 {
			mktBudget, _ := kernel.MulDiv(operatingPayroll, int64(math.Round(effMktLever*10_000)), 10_000)
			if mktBudget > 0 {
				payMkt := minAmount(mktBudget, ws.Ledger.Balance(bid, fc.Currency))
				if payMkt > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, payMkt, "business:marketing", false); err == nil {
						mktPaid = payMkt
						mktFrac = kernel.Clamp(float64(mktPaid)/float64(mktBudget), 0.0, 1.0)
					}
				}
			}
		}
		priceMult := (1.0 + effPricing) * (1.0 - 0.85*effPricing) // concave elasticity around 0
		mktBoost := 1.0 + effMktLever*mktFrac*1.35
		warPenalty := 1.0
		if fc.RivalReaction == RivalPriceWar {
			warPenalty = 0.88
		}
		noiseScale := 0.05
		noiseClamp := 0.15
		if modern.IsFranchiseArchetype(arch) {
			noiseScale = 0.02
			noiseClamp = 0.06
		}
		noise := 1.0 + kernel.Clamp(ws.RNG.NormFloat64()*noiseScale, -noiseClamp, noiseClamp)
		_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
		_, hasE := modern.HasActiveShock(mr, modern.ShockEnergy, city.CountryID)
		_, hasC := modern.HasActiveShock(mr, modern.ShockCreditCrisis, city.CountryID)
		_, hasTW := modern.HasActiveShock(mr, modern.ShockTradeWar, city.CountryID)
		_, hasHBoom := modern.HasActiveShock(mr, modern.ShockHousingBoom, city.CountryID)
		_, hasHBust := modern.HasActiveShock(mr, modern.ShockHousingBust, city.CountryID)
		shockRevMult := 1.0
		if hasE {
			if fc.SectorID == "energy" && modern.ActiveRuleset(ctx.Catalog).IsEnergyExporter(cc.ISO3) {
				shockRevMult *= 1.15
			} else if arch == modern.BizArchetypeHospitalityVenue {
				shockRevMult *= 0.88
			}
		}
		if hasC && arch != modern.BizArchetypeTradesContractor {
			shockRevMult *= 0.88
		}
		if hasTW {
			switch fc.SectorID {
			case "consumer":
				shockRevMult *= 0.95
			case "defense":
				shockRevMult *= 1.08
			}
		}
		// v2.18.0 H5: 8x8 Leontief I-O sector shock spillover into firm revenue/EBITDA margins.
		if secIdx := modern.SectorIndex(fc.SectorID); secIdx >= 0 {
			var zeroTW [8]float64
			ioOut := modern.PropagateLeontiefSectorShocks(hasE, modern.ActiveRuleset(ctx.Catalog).IsEnergyExporter(cc.ISO3), hasTW, hasC, hasHBoom, hasHBust, 0.0, zeroTW)
			shockRevMult *= (1.0 + ioOut[secIdx]*0.55)
		}
		ownerEdu := 50.0
		ownerRep := 0.0
		if ownerEnt != nil {
			if ed, okEdu := ownerEnt.BaseStats["core:stat:education"]; okEdu {
				ownerEdu = ed
			}
			if rep, okRep := ownerEnt.BaseStats["core:stat:reputation"]; okRep {
				ownerRep = rep
			}
		}
		var ownerTags []string
		if ownerEnt != nil {
			ownerTags = modern.ActiveCredTags(ws, ctx.Components, ctx.Catalog, ownerEnt, cc.ISO3)
		}
		revMult, maxRevClamp := computeArchetypeRevMult(
			ctx, ws, fc, arch, gdp, secBonus, priceMult, mktBoost, warPenalty, noise, shockRevMult,
			usingOwnPremises, ownerID, ownerEdu, ownerRep, ownerTags,
		)
		revMult, maxRevClamp = applyV2120HospitalityAndFranchiseRevMod(
			ws, ctx.Components, &fc, arch, cc.ISO3, ownerPC, hasOwnerPC, revMult, maxRevClamp,
		)
		revMult = applyV2130CasinoRevMod(ws, &fc, arch, revMult)
		if premisesRenovBonus {
			revMult = kernel.Clamp(revMult*1.05, 0.40, maxRevClamp)
		}
		if heirHandoverContinuity {
			revMult = kernel.Clamp(revMult*1.10, 0.40, maxRevClamp)
		}
		// v1.4.0 R&D revenue lift, scale drag for solo founder_ceo above 120 headcount, M&A integration drag, and trade pacts/tariffs.
		if rdRevAdd > 0 {
			revMult = kernel.Clamp(revMult*(1.0+rdRevAdd), 0.40, maxRevClamp+0.40)
		}
		if modern.EffectiveExecutiveRole(fc) == modern.ExecRoleFounderCEO && fc.Headcount > 120 && ownerEdu < 78.0 {
			revMult *= 0.92
		}
		if fc.IntegrationDragUntilTick > ws.Clock.Tick {
			revMult *= 0.90
		}
		// v2.20.0 J3: Endogenous RuleOfLaw & CorruptionIndex permitting/compliance friction multiplier.
		revMult *= modern.BusinessPermittingFrictionMult(cc.RuleOfLaw, cc.CorruptionIndex)
		var pactStr, tarStr float64
		for _, e := range ws.Graph.Incoming(city.CountryID, kernel.RelTradePact) {
			pactStr += e.Strength
		}
		for _, e := range ws.Graph.Incoming(city.CountryID, kernel.RelTariffs) {
			tarStr += e.Strength
		}
		if pactStr > 0 {
			pactMult := 1.0 + math.Min(0.10, pactStr*0.04)
			if fc.MNCGroupID != "" {
				pactMult = 1.0 + math.Min(0.10, pactStr*0.06)
			}
			revMult *= pactMult
		}
		if tarStr > 0 && (fc.SectorID == "industrial" || fc.SectorID == "tech" || fc.SectorID == "consumer") {
			revMult *= 1.0 - math.Min(0.14, tarStr*0.08)
		}
		if ownerEnt != nil && gdp < 0.01 {
			for _, ce := range ws.Graph.Outgoing(ownerEnt.ID, kernel.RelClient) {
				if ce.Strength >= 60 && modern.HasRelationTag(ce, "role:key_client") {
					if cEnt := ws.Entities.Get(ce.OtherEnd(ownerEnt.ID)); cEnt != nil && cEnt.Alive {
						revMult = kernel.Clamp(revMult*1.08, 0.40, maxRevClamp)
						break
					}
				}
			}
		}
		reinvProdMult := 1.0
		if !fc.HasGM && ownerEnt != nil {
			eff := ws.Modifiers.EvalValue([]kernel.EntityID{ownerEnt.ID}, "modern:stat:efficiency", 1.0, 0.50, 1.50, true)
			revMult *= kernel.Clamp(eff, 0.65, 1.15)
			if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ownerEnt, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
				revMult *= 0.82
				reinvProdMult = 0.50
			}
			if ownerEnt.ID == ws.ActiveActorID && ws.Focus == kernel.FocusRecover {
				fc.Productivity = kernel.Clamp(fc.Productivity-0.01, 0.70, 2.5)
			}
		}
		// v2.19.0 I5: City-level SEIR epidemic consumer demand shock.
		if cityEnt := ws.Entities.Get(fc.CityID); cityEnt != nil {
			if ci, okCi, _ := kernel.BorrowComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi && ci.EpidemicSEIR != nil && ci.EpidemicSEIR.Active {
				revMult *= modern.SEIRConsumerDemandShock(ci.EpidemicSEIR)
			}
		}
		revBps := int64(math.Round(revMult * 10_000))
		revPayrollBase := operatingPayroll
		if fc.Headcount > 50 {
			effHC := 50.0 + math.Pow(float64(fc.Headcount-50), 0.85)
			scaleBps := int64(math.Round((effHC / float64(fc.Headcount)) * 10_000))
			if scaled, sErr := kernel.MulDiv(operatingPayroll, scaleBps, 10_000); sErr == nil && scaled > 0 {
				revPayrollBase = scaled
			}
		}
		revenue, _ := kernel.MulDiv(revPayrollBase, revBps, 10_000)

		// SFC Transfers: HouseholdPool -> Business (revenue + franchisor network royalties),
		// Business -> HouseholdPool (franchisee royalties, payroll, marketing, premises).
		if cc.HouseholdPoolID != 0 && revenue > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, bid, fc.Currency, revenue, "business:revenue", true); err != nil {
				return err
			}
		}
		franchisorInflow := applyFranchisorRoyaltyTick(ws, bid, &fc, cc.HouseholdPoolID, scaledWage)
		totalRevenue := revenue + franchisorInflow
		var royaltyPaid kernel.Amount
		if modern.IsFranchiseArchetype(arch) && cc.HouseholdPoolID != 0 && revenue > 0 {
			rBps := fc.FranchiseRoyaltyBps
			if rBps <= 0 {
				rBps = archSpec.RoyaltyBps
				fc.FranchiseRoyaltyBps = rBps
			}
			_, extraBps := modern.RegionalFranchiseSaturationFactor(cc.ISO3, arch)
			effRoyaltyBps := rBps + extraBps
			royaltyAmt, _ := kernel.MulDiv(revenue, effRoyaltyBps, 10_000)
			if royaltyAmt > 0 {
				royaltyPaid = minAmount(royaltyAmt, ws.Ledger.Balance(bid, fc.Currency))
				if royaltyPaid > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, royaltyPaid, "business:franchise_royalty", false)
				}
			}
		}

		// QA-27: Settle prior OpEx arrears, lobby compliance fee, payroll, and premises rent; unpaid rent/compliance accrue to OpExArrears.
		if fc.OpExArrears > 0 && cc.HouseholdPoolID != 0 {
			payArr := minAmount(fc.OpExArrears, ws.Ledger.Balance(bid, fc.Currency))
			if payArr > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, payArr, "business:opex_arrears", false); err == nil {
					fc.OpExArrears -= payArr
				}
			}
		}
		var lobbyFee, lobbyPaid kernel.Amount
		if fc.RivalReaction == RivalLobbyRegulation && cc.TreasuryID != 0 {
			lobbyFee, _ = kernel.MulDiv(revenue, 500, 10_000)
			if lobbyFee > 0 {
				payLob := minAmount(lobbyFee, ws.Ledger.Balance(bid, fc.Currency))
				if payLob > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.TreasuryID, fc.Currency, payLob, "business:compliance", false); err == nil {
						lobbyPaid = payLob
					}
				}
				if lobbyFee > lobbyPaid {
					fc.OpExArrears += lobbyFee - lobbyPaid
				}
			}
		}

		payOut := minAmount(totalPayroll, ws.Ledger.Balance(bid, fc.Currency))
		if payOut > 0 && cc.HouseholdPoolID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, payOut, "business:payroll", false)
		}

		marketPremises := modern.ComputeBusinessPremisesRent(scaledWage, city.RentIndex, fc.Headcount, fc.SectorID)
		if archSpec.PremisesMarketMult != 1.0 && marketPremises > 0 {
			premBps := int64(math.Round(archSpec.PremisesMarketMult * 10_000))
			if scaledPrem, pErr := kernel.MulDiv(marketPremises, premBps, 10_000); pErr == nil && scaledPrem >= 100 {
				marketPremises = scaledPrem
			}
		}
		premisesCost := marketPremises
		premisesReason := "business:premises_rent"
		if usingOwnPremises {
			carryPct := archSpec.OwnedCRECarryPct
			if carryPct <= 0 {
				carryPct = 35
			}
			premisesCost, _ = kernel.MulDiv(marketPremises, carryPct, 100)
			premisesReason = "business:premises_carry"
		}
		var premisesPaid kernel.Amount
		if premisesCost > 0 && cc.HouseholdPoolID != 0 {
			payPrem := minAmount(premisesCost, ws.Ledger.Balance(bid, fc.Currency))
			if payPrem > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, payPrem, premisesReason, false); err == nil {
					premisesPaid = payPrem
				}
			}
			if premisesCost > premisesPaid {
				fc.OpExArrears += premisesCost - premisesPaid
			}
		}

		// v2.12.0 Hospitality hygiene upkeep, score/reputation drift, and inspection/critic interrupts.
		hygieneSpent := tickHospitalityOpsMonthly(ctx, ws, bid, &fc, arch, cc, scaledWage, ownerID)
		// v2.13.0 Casino gaming regulatory tax & compliance audits.
		casinoTaxSpent := tickCasinoComplianceMonthly(ctx, ws, bid, &fc, arch, cc, revenue, scaledWage, ownerID)

		fc.MonthlyRevenue = totalRevenue
		fc.MonthlyPayroll = totalPayroll
		fc.MonthlyPremisesCost = premisesCost
		ebitda := totalRevenue - royaltyPaid - totalPayroll - mktPaid - lobbyFee - premisesCost - hygieneSpent - casinoTaxSpent
		if len(fc.TrailingEBITDA) < 24 {
			fc.TrailingEBITDA = append(fc.TrailingEBITDA, ebitda)
		} else {
			copy(fc.TrailingEBITDA, fc.TrailingEBITDA[len(fc.TrailingEBITDA)-23:])
			fc.TrailingEBITDA[23] = ebitda
			fc.TrailingEBITDA = fc.TrailingEBITDA[:24]
		}

		// Update market share (grows with paid marketing, competitive pricing, and completed R&D adjacent SKUs; decays under rival pressure).
		shareDelta := effMktLever*mktFrac*0.08 - fc.PricingLever*0.04 + 0.002*float64(fc.Headcount)/10.0 + rdShareAdd*0.05 - 0.004
		if fc.RivalReaction != "" {
			shareDelta -= 0.008
		}
		shareMax := math.Min(0.95, 0.85+rdShareAdd*0.33)
		fc.MarketShare = kernel.Clamp(fc.MarketShare+shareDelta, 0.01, shareMax)

		ageMonths := int(ws.Clock.Tick - ent.CreatedAt)
		if ageMonths < 0 {
			ageMonths = 0
		}
		cofounderIDs := modern.ActiveCofounderIDs(ws, fc)
		// v2.11.0 N1: organic governance drag for large cofounder groups (>2) or sprawling portfolios (>5 firms without FO).
		if len(cofounderIDs) > 2 {
			fc.BoardPressure = kernel.Clamp(fc.BoardPressure+0.5*float64(len(cofounderIDs)-2), 0, 100)
		}
		if ownerID != 0 && hasOwnerPC {
			ownedActiveBiz := 0
			for _, oe := range ws.Graph.Outgoing(ownerID, kernel.RelOwns) {
				if oEnt := ws.Entities.Get(oe.To); oEnt != nil && oEnt.Alive && oEnt.Kind == kernel.KindBusiness {
					ownedActiveBiz++
				}
			}
			softPortThreshold := 5
			if ownerPC.FamilyOfficeID != 0 {
				if foEnt := ws.Entities.Get(ownerPC.FamilyOfficeID); foEnt != nil && foEnt.Alive {
					softPortThreshold = 10
				}
			}
			if ownedActiveBiz > softPortThreshold {
				fc.BoardPressure = kernel.Clamp(fc.BoardPressure+0.4*float64(ownedActiveBiz-softPortThreshold), 0, 100)
			}
		}
		if ageMonths >= 3 {
			ownerInnate := modern.DefaultInnateAttributes()
			var ownerCong []string
			if hasOwnerPC {
				ownerInnate = ownerPC.Innate
				ownerCong = ownerPC.CongenitalTraits
			}
			cashRunway := float64(ws.Ledger.Balance(bid, fc.Currency)) / float64(maxAmount(operatingPayroll, 1))
			_, hasCreditShock := modern.HasActiveShock(mr, modern.ShockCreditCrisis, city.CountryID)
			failHaz := modern.MonthlyBusinessFailureHazardForArchetype(fc.Archetype, ageMonths, fc.SectorID, gdp, fc.HasGM, fc.Productivity, ownerEdu, ownerInnate, ownerCong, fc.DistressStreak, hasCreditShock, cashRunway)
			if len(cofounderIDs) > 0 {
				failHaz = kernel.Clamp(failHaz*0.85, 0.0005, 0.25)
			}
			if kernel.SplitRNG(ws.Seed, "biz_viability", bid, ws.Clock.Tick).Float64() < failHaz {
				if cashRunway >= 3.0 && fc.DistressStreak < 2 {
					fc.DistressStreak += 2
					fc.Productivity = kernel.Clamp(fc.Productivity-0.08, 0.55, 2.5)
				} else {
					s.liquidatePlayerBusiness(ctx, ws, bid, ent, &fc, cc, ownerID, ownerEnt, &ownerPC, hasOwnerPC)
					if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
						return err
					}
					continue
				}
			}
		}

		if arch == modern.BizArchetypePrivatePractice && ageMonths >= 6 && ownerEnt != nil {
			maybeTriggerPracticeMalpractice(ctx, ws, bid, &fc, cc, scaledWage, revenue, ownerID, ownerEnt, &ownerPC, hasOwnerPC)
		}

		// AUD-11: Reserve statutory corporate tax on positive EBITDA BEFORE discretionary R&D drain so R&D cannot evade tax.
		var prePaidCorpTax kernel.Amount
		if ebitda > 0 && cc.TreasuryID != 0 {
			taxBps := int64(math.Round(cc.IncomeTaxRate * 6000))
			reinvEstBps := int64(math.Round(kernel.Clamp(fc.ReinvestLever, 0, 0.50) * 10_000))
			reinvEst, _ := kernel.MulDiv(ebitda, reinvEstBps, 10_000)
			taxableEst := maxAmount(0, ebitda-reinvEst)
			if taxAmt, tErr := kernel.MulDiv(taxableEst, taxBps, 10_000); tErr == nil && taxAmt > 0 {
				avail := ws.Ledger.Balance(bid, fc.Currency)
				payTax := minAmount(taxAmt, avail)
				if payTax > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.TreasuryID, fc.Currency, payTax, "business:corp_tax", false); err == nil {
						prePaidCorpTax = payTax
					}
				}
			}
		}

		// v1.4.0 / v2.11.0 Advance active R&D programs (monthly budget, concurrent DR >3 tracks, & completion roll).
		if len(fc.RDPrograms) > 0 && cc.HouseholdPoolID != 0 {
			activeRDCount := 0
			for _, rdp := range fc.RDPrograms {
				if !rdp.Completed {
					activeRDCount++
				}
			}
			for i := range fc.RDPrograms {
				prog := &fc.RDPrograms[i]
				if prog.Completed {
					continue
				}
				spend := prog.MonthlyBudget
				if fc.RDAllocBps > 0 && revenue > 0 {
					if allocAmt, aErr := kernel.MulDiv(revenue, fc.RDAllocBps, 10_000); aErr == nil && allocAmt > spend {
						spend = allocAmt
					}
				}
				if spend > 0 && ws.Ledger.Balance(bid, fc.Currency) >= spend {
					if tErr := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, spend, "business:rd_spend", false); tErr == nil {
						// Concurrent R&D diminishing returns beyond 3 active tracks (diluted engineering focus).
						if activeRDCount <= 3 || kernel.SplitRNG(ws.Seed, "biz_rd_dr", bid, ws.Clock.Tick+kernel.Tick(i)).Float64() < 3.0/float64(activeRDCount) {
							prog.ProgressTicks++
						}
					}
				}
				if prog.ProgressTicks >= prog.TargetTicks {
					if prog.Kind == modern.RDKindBreakthrough {
						odds := 0.55
						if ownerEdu >= 80.0 {
							odds += 0.10
						}
						if fc.RDAllocBps >= 1200 {
							odds += 0.10
						}
						rngRD := kernel.SplitRNG(ws.Seed, "biz_rd_breakthrough", bid, ws.Clock.Tick+kernel.Tick(i))
						if rngRD.Float64() < odds {
							prog.Completed = true
							prog.MoatUntilTick = ws.Clock.Tick + 60
						} else {
							prog.Completed = true
							prog.MoatUntilTick = ws.Clock.Tick // failed breakthrough (no moat)
						}
					} else {
						prog.Completed = true
					}
				}
			}
		}

		// v1.4.0 Settle matured corporate debt tranches (payoff, auto-refinance rollover, or distress).
		if len(fc.DebtTranches) > 0 {
			s.settleMaturedDebtTranches(ctx, ws, bid, &fc, cc, countryEnt, ebitda, ownerID)
		}

		// v1.4.0 Update rolling 4-quarter EBITDA ring on quarter boundaries.
		if ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick) {
			var qtrEBITDA kernel.Amount
			nT := len(fc.TrailingEBITDA)
			start := nT - 3
			if start < 0 {
				start = 0
			}
			for _, v := range fc.TrailingEBITDA[start:] {
				qtrEBITDA += v
			}
			fc.Trailing4QtrEBITDA[0] = fc.Trailing4QtrEBITDA[1]
			fc.Trailing4QtrEBITDA[1] = fc.Trailing4QtrEBITDA[2]
			fc.Trailing4QtrEBITDA[2] = fc.Trailing4QtrEBITDA[3]
			fc.Trailing4QtrEBITDA[3] = qtrEBITDA
			// Excess idle cash (> 36m OpEx) draws activist board pressure.
			if operatingPayroll > 0 && ws.Ledger.Balance(bid, fc.Currency) > operatingPayroll*36 {
				fc.BoardPressure = kernel.Clamp(fc.BoardPressure+2.0, 0, 100)
			}
		}

		// Reinvestment improves productivity proportionally to actual capex spent; remaining positive EBITDA pays corp tax + configured dividend payout.
		if ebitda > 0 {
			fc.DistressStreak = 0
			fc.PositiveEBITDAStreak++
			reinvBps := int64(math.Round(kernel.Clamp(fc.ReinvestLever, 0, 0.50) * 10_000))
			reinvAmt, _ := kernel.MulDiv(ebitda, reinvBps, 10_000)
			var actualReinv kernel.Amount
			if reinvAmt > 0 && cc.HouseholdPoolID != 0 {
				bizCash := ws.Ledger.Balance(bid, fc.Currency)
				if bizCash > 0 {
					actualReinv = minAmount(reinvAmt, bizCash)
					if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, actualReinv, "business:reinvest_capex", false); err == nil {
						frac := float64(actualReinv) / float64(reinvAmt)
						fc.Productivity = kernel.Clamp(fc.Productivity+0.015*fc.ReinvestLever*reinvProdMult*frac, 0.5, 2.5)
					} else {
						actualReinv = 0
					}
				}
			}
			taxable := ebitda - actualReinv
			taxBps := int64(math.Round(cc.IncomeTaxRate * 6000))
			taxAmt, _ := kernel.MulDiv(taxable, taxBps, 10_000)
			remTax := maxAmount(0, taxAmt-prePaidCorpTax)
			paidRemTax := kernel.Amount(0)
			if remTax > 0 && cc.TreasuryID != 0 {
				avail := ws.Ledger.Balance(bid, fc.Currency)
				payNow := minAmount(remTax, avail)
				if payNow > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.TreasuryID, fc.Currency, payNow, "business:corp_tax", false); err == nil {
						paidRemTax = payNow
					}
				}
			}
			totalTaxPaid := prePaidCorpTax + paidRemTax
			netProfit := taxable - totalTaxPaid
			fc.QuarterNetProfitAcc += netProfit
			payoutBps := modern.EffectiveDividendPayoutBps(fc)
			if fc.PublicMarketID != 0 {
				// QA-27: Public firms pay quarterly dividends strictly from post-tax net profit and available cash after arrears.
				if ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick) {
					qtrNetProfit := fc.QuarterNetProfitAcc
					fc.QuarterNetProfitAcc = 0
					if payoutBps > 0 && qtrNetProfit > 0 {
						pubDiv, _ := kernel.MulDiv(qtrNetProfit, payoutBps, 10_000)
						availCash := maxAmount(0, ws.Ledger.Balance(bid, fc.Currency)-fc.OpExArrears)
						pubDiv = minAmount(pubDiv, availCash)
						if pubDiv > 0 {
							s.distributePublicCompanyDividend(ctx, ws, bid, &fc, cc, pubDiv)
						}
					}
				}
			} else if netProfit > 0 && payoutBps > 0 && ownerID != 0 {
				divAmt, _ := kernel.MulDiv(netProfit, payoutBps, 10_000)
				availCash := maxAmount(0, ws.Ledger.Balance(bid, fc.Currency)-fc.OpExArrears)
				if divAmt > 0 && availCash >= divAmt {
					s.distributeBusinessDividend(ws, bid, &fc, cc, ownerID, divAmt)
				}
			}
			if modern.HasBoardSeat(fc) && fc.PositiveEBITDAStreak >= 3 {
				fc.BoardPressure = kernel.Clamp(fc.BoardPressure-4.0, 0, 100)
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
			fc.QuarterNetProfitAcc += ebitda
			if ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick) {
				fc.QuarterNetProfitAcc = 0
			}
			fc.DistressStreak++
			fc.PositiveEBITDAStreak = 0
			if modern.HasBoardSeat(fc) {
				fc.BoardPressure = kernel.Clamp(fc.BoardPressure+6.0, 0, 100)
			}
			if fc.DistressStreak >= 4 && ws.Ledger.Balance(bid, fc.Currency) < operatingPayroll/2 {
				s.liquidatePlayerBusiness(ctx, ws, bid, ent, &fc, cc, ownerID, ownerEnt, &ownerPC, hasOwnerPC)
			}
		}
		// v1.4.0 Board ouster check when founder lacks majority voting control and BoardPressure >= 85.
		if ent.Alive && fc.BoardPressure >= 85.0 && modern.EffectiveExecutiveRole(fc) != modern.ExecRoleOusted {
			board := modern.ComputeBoardComposition(fc, ownerID)
			if board.FounderVotingBps < 5000 {
				fc.ExecutiveRole = modern.ExecRoleOusted
				if ownerID == ws.ActiveActorID {
					ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.biz_board_ousted", map[string]kernel.ParamValue{
						"Firm": kernel.EntityParam(bid),
					}), nil)
				}
			}
		}
		if ent.Alive {
			s.maybeEnqueueBusinessInterrupts(ws, bid, &fc, cc, scaledWage, ageMonths, ownerID, cofounderIDs)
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
		ownerEnt.BaseStats["core:stat:reputation"] = kernel.Clamp(ownerEnt.BaseStats["core:stat:reputation"]-8.0, -100, 100)
		rawShock := 14.0
		if !fc.HasGM {
			rawShock = 22.0
		}
		if hasOwnerPC {
			shock := modern.StressEventShock(rawShock, ownerPC.Innate, ownerPC.CongenitalTraits, ownerPC.CrisisAdaptation)
			ownerEnt.BaseStats["core:stat:stress"] = kernel.Clamp(ownerEnt.BaseStats["core:stat:stress"]+shock, 0, 100)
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
			// P0-4: Losing the last owned business restores job-market eligibility for working-age non-retired founders.
			if ownerPC.NotSeekingJob && !ownerPC.Retired && ownerPC.AgeYears >= 18 && ownerPC.AgeYears < 65 {
				hasOtherBiz := false
				for _, edge := range ws.Graph.Outgoing(ownerID, kernel.RelOwns) {
					if edge.To == bid {
						continue
					}
					if bEnt := ws.Entities.Get(edge.To); bEnt != nil && bEnt.Alive && bEnt.Kind == kernel.KindBusiness {
						hasOtherBiz = true
						break
					}
				}
				if !hasOtherBiz {
					ownerPC.NotSeekingJob = false
				}
			}
			_ = kernel.SetComponent(ownerEnt, ctx.Components, modern.CompPerson, *ownerPC)
		} else {
			ownerEnt.BaseStats["core:stat:stress"] = kernel.Clamp(ownerEnt.BaseStats["core:stat:stress"]+rawShock, 0, 100)
		}
		if ownerID == ws.ActiveActorID {
			cause := kernel.NewTextRef("modern.cause.distress", nil)
			ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.firm_bankrupt", map[string]kernel.ParamValue{
				"Firm": kernel.EntityParam(bid),
			}), &cause)
		}
	}
}

func computeArchetypeRevMult(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	fc modern.FirmComponent,
	arch string,
	gdp, secBonus, priceMult, mktBoost, warPenalty, noise, shockRevMult float64,
	usingOwnPremises bool,
	ownerID kernel.EntityID,
	ownerEdu, ownerRep float64,
	ownerTags []string,
) (float64, float64) {
	if arch == modern.BizArchetypeStandard {
		base := (1.15 + gdp*2.0 + secBonus) * fc.Productivity * priceMult * mktBoost * warPenalty * noise * shockRevMult
		return kernel.Clamp(base-float64(fc.Headcount)*0.0005, 0.40, 3.20), 3.20
	}

	effProd := fc.Productivity
	maxClamp := 3.20
	macroSlope := gdp * 2.0
	extraMult := 1.0
	extraAdd := 0.0

	switch arch {
	case modern.BizArchetypePrivatePractice:
		maxClamp = 3.60
		licSpec, okLic := modern.MatchActivePrivatePracticeLicense(ownerTags, fc.LicenseTag, fc.SectorID)
		if okLic {
			extraAdd += licSpec.RevMultBonus
		} else if fbSpec, okFB := modern.LookupPrivatePracticeLicense(fc.LicenseTag); okFB {
			extraAdd += fbSpec.RevMultBonus
			if ctx.Catalog != nil && ownerID != 0 {
				extraMult *= 0.55
			}
		}
		extraAdd += kernel.Clamp((ownerEdu-60.0)/120.0, -0.08, 0.30)
		extraAdd += kernel.Clamp((ownerRep-20.0)/200.0, 0.0, 0.25)
	case modern.BizArchetypeSaaSDigital:
		maxClamp = 3.40
		effProd = math.Pow(kernel.Clamp(fc.Productivity, 0.5, 2.5), 1.08)
		waveBoost := modern.ActiveTechWaveBoostForSector(ws, ctx.Components, fc.SectorID)
		if fc.SectorID != "tech" {
			techBoost := modern.ActiveTechWaveBoostForSector(ws, ctx.Components, "tech")
			if techBoost > waveBoost {
				waveBoost = waveBoost*0.5 + techBoost*0.5
			}
		}
		extraAdd += waveBoost * 0.85
		// AUD-11: Rule-of-40 CAC/churn drag as SaaS scales into high market share (>15%).
		if fc.MarketShare > 0.15 {
			churnDrag := kernel.Clamp(1.0-(fc.MarketShare-0.15)*0.65, 0.55, 1.0)
			extraMult *= churnDrag
		}
	case modern.BizArchetypeAgencyConsultancy:
		maxClamp = 3.80
		extraAdd += kernel.Clamp((ownerRep-15.0)/200.0, -0.05, 0.35)
		if ownerID != 0 {
			clientLift := 0.0
			for _, ce := range ws.Graph.Outgoing(ownerID, kernel.RelClient) {
				if ce.Strength < 30 {
					continue
				}
				if cEnt := ws.Entities.Get(ce.OtherEnd(ownerID)); cEnt != nil && cEnt.Alive {
					clientLift += 0.06
					if clientLift >= 0.30 {
						break
					}
				}
			}
			extraAdd += clientLift
		}
	case modern.BizArchetypeHospitalityVenue:
		maxClamp = 3.40
		macroSlope = gdp * 3.2
		if usingOwnPremises {
			extraAdd += 0.18
		}
	case modern.BizArchetypeTradesContractor:
		maxClamp = 3.30
		if gdp < 0 {
			macroSlope = gdp * 0.8
		}
		extraAdd += 0.18
		if slices.Contains(ownerTags, "trade_certified") {
			extraAdd += 0.18
		}
	case modern.BizArchetypeFranchiseUnit:
		maxClamp = 3.10
		extraMult *= 1.12
	case modern.BizArchetypeSmallRetailShop:
		maxClamp = 3.00
		macroSlope = gdp * 2.2
		if usingOwnPremises {
			extraAdd += 0.14
		}
	case modern.BizArchetypeConvenienceMiniMart:
		maxClamp = 3.05
		macroSlope = gdp * 1.6
		extraMult *= 1.08
	case modern.BizArchetypeSpecialtyCafeChain:
		maxClamp = 3.25
		macroSlope = gdp * 2.6
		extraMult *= 1.10
	}

	base := (1.15 + macroSlope + secBonus + extraAdd) * effProd * priceMult * mktBoost * warPenalty * noise * shockRevMult * extraMult
	return kernel.Clamp(base-float64(fc.Headcount)*0.0005, 0.40, maxClamp), maxClamp
}

func applyFranchisorRoyaltyTick(
	ws *kernel.WorldState,
	bid kernel.EntityID,
	fc *modern.FirmComponent,
	hhPoolID kernel.EntityID,
	scaledWage kernel.Amount,
) kernel.Amount {
	if !fc.FranchiseNetworkActive || hhPoolID == 0 || scaledWage <= 0 {
		return 0
	}
	if fc.FranchiseNetworkUnits <= 0 {
		fc.FranchiseNetworkUnits = 2
	}
	if fc.DistressStreak == 0 && fc.FranchiseNetworkUnits < modern.FranchisorMaxUnits {
		growProb := kernel.Clamp(0.18+(fc.Productivity-1.5)*0.20+fc.MarketShare*0.45, 0.08, 0.55)
		if kernel.SplitRNG(ws.Seed, "biz:franchise_grow", bid, ws.Clock.Tick).Float64() < growProb {
			fc.FranchiseNetworkUnits++
		}
	}
	unitFee, err := kernel.MulDiv(scaledWage, 2800, 10_000)
	if err != nil || unitFee <= 0 {
		return 0
	}
	totalFee := unitFee * kernel.Amount(fc.FranchiseNetworkUnits)
	if totalFee <= 0 {
		return 0
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, bid, fc.Currency, totalFee, "business:franchisor_royalty", true); err != nil {
		return 0
	}
	return totalFee
}

func maybeTriggerPracticeMalpractice(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	bid kernel.EntityID,
	fc *modern.FirmComponent,
	cc modern.CountryComponent,
	scaledWage, revenue kernel.Amount,
	ownerID kernel.EntityID,
	ownerEnt *kernel.Entity,
	ownerPC *modern.PersonComponent,
	hasOwnerPC bool,
) {
	if cc.HouseholdPoolID == 0 || ownerEnt == nil {
		return
	}
	licSpec, okLic := modern.LookupPrivatePracticeLicense(fc.LicenseTag)
	haz := 0.008
	if okLic && licSpec.MalpracticeMonth > 0 {
		haz = licSpec.MalpracticeMonth
	}
	if hasOwnerPC && (ownerPC.TaxRetainerActive || ownerPC.LegalDefenseTier >= 1) {
		haz *= 0.40
	}
	if stress, okS := ownerEnt.BaseStats["core:stat:stress"]; okS && stress > 75.0 {
		haz *= 1.50
	}
	if kernel.SplitRNG(ws.Seed, "biz:malpractice", bid, ws.Clock.Tick).Float64() >= haz {
		return
	}
	claim := maxAmount(scaledWage/2, (revenue*20)/100)
	bizCash := ws.Ledger.Balance(bid, fc.Currency)
	if bizPay := minAmount(claim, bizCash); bizPay > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, bizPay, "business:malpractice_claim", false)
		claim -= bizPay
	}
	if claim > 0 && ownerID != 0 {
		ownerCash := ws.Ledger.Balance(ownerID, fc.Currency)
		if ownerPay := minAmount(claim, ownerCash); ownerPay > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, ownerID, cc.HouseholdPoolID, fc.Currency, ownerPay, "business:malpractice_claim", false)
		}
	}
	if hasOwnerPC {
		ownerPC.ComplianceRisk = kernel.Clamp(ownerPC.ComplianceRisk+6.0, 0, 100)
		_ = kernel.SetComponent(ownerEnt, ctx.Components, modern.CompPerson, *ownerPC)
	}
	if ownerID == ws.ActiveActorID {
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.practice_malpractice_claim", map[string]kernel.ParamValue{
			"Firm": kernel.EntityParam(bid),
		}), nil)
	}
}

func (s *System) distributeBusinessDividend(
	ws *kernel.WorldState,
	bid kernel.EntityID,
	fc *modern.FirmComponent,
	cc modern.CountryComponent,
	ownerID kernel.EntityID,
	divAmt kernel.Amount,
) {
	if divAmt <= 0 || ownerID == 0 {
		return
	}
	hasCapSplit := len(fc.CapTable) > 0 || fc.InvestorID != 0 || fc.InvestorEquityBps > 0 || fc.InvestorPrincipal > 0
	if !hasCapSplit {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, ownerID, fc.Currency, divAmt, "business:dividend", false); err == nil && cc.CapGainsTaxRate > 0 && cc.TreasuryID != 0 {
			divTaxBps := int64(math.Round(kernel.Clamp(cc.CapGainsTaxRate, 0, 0.55) * 10_000))
			if divTax, tErr := kernel.MulDiv(divAmt, divTaxBps, 10_000); tErr == nil && divTax > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, ownerID, cc.TreasuryID, fc.Currency, divTax, "tax:dividend", false)
			}
		}
		return
	}

	modern.NormalizeCapTable(fc, ownerID)
	founderBps := modern.FounderEquityBps(*fc, ownerID)
	founderDiv, _ := kernel.MulDiv(divAmt, founderBps, 10_000)
	founderDiv = minAmount(founderDiv, ws.Ledger.Balance(bid, fc.Currency))
	if founderDiv > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, ownerID, fc.Currency, founderDiv, "business:dividend", false); err == nil && cc.CapGainsTaxRate > 0 && cc.TreasuryID != 0 {
			divTaxBps := int64(math.Round(kernel.Clamp(cc.CapGainsTaxRate, 0, 0.55) * 10_000))
			if divTax, tErr := kernel.MulDiv(founderDiv, divTaxBps, 10_000); tErr == nil && divTax > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, ownerID, cc.TreasuryID, fc.Currency, divTax, "tax:dividend", false)
			}
		}
	}

	cofIndices := make([]int, 0, len(fc.CapTable))
	for i, h := range fc.CapTable {
		if h.Active && h.HolderID != 0 && h.HolderID != ownerID && h.EquityBps > 0 &&
			(h.Role == modern.EquityRoleCofounder || h.HolderKind == modern.HolderKindFamilyOffice || h.HolderKind == modern.HolderKindPerson) {
			cofIndices = append(cofIndices, i)
		}
	}
	slices.SortFunc(cofIndices, func(a, b int) int {
		if fc.CapTable[a].HolderID < fc.CapTable[b].HolderID {
			return -1
		}
		if fc.CapTable[a].HolderID > fc.CapTable[b].HolderID {
			return 1
		}
		return a - b
	})

	paidOut := founderDiv
	for _, idx := range cofIndices {
		h := fc.CapTable[idx]
		cEnt := ws.Entities.Get(h.HolderID)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cofDiv, _ := kernel.MulDiv(divAmt, h.EquityBps, 10_000)
		cofDiv = minAmount(cofDiv, ws.Ledger.Balance(bid, fc.Currency))
		if cofDiv > 0 {
			cat := "business:cofounder_dividend"
			if h.HolderKind == modern.HolderKindFamilyOffice {
				cat = "business:fo_dividend"
			}
			if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, h.HolderID, fc.Currency, cofDiv, cat, false); err == nil {
				paidOut += cofDiv
			}
		}
	}

	outsidePool := s.CapitalMarketsPoolID
	if outsidePool == 0 {
		outsidePool = cc.HouseholdPoolID
	}
	if outsidePool != 0 && divAmt > paidOut {
		invRem := minAmount(divAmt-paidOut, ws.Ledger.Balance(bid, fc.Currency))
		if invRem > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, outsidePool, fc.Currency, invRem, "business:investor_dividend", false)
		}
	}
}

func (s *System) distributePublicCompanyDividend(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	bid kernel.EntityID,
	fc *modern.FirmComponent,
	cc modern.CountryComponent,
	totalDiv kernel.Amount,
) {
	if totalDiv <= 0 || fc.PublicMarketID == 0 {
		return
	}
	avail := ws.Ledger.Balance(bid, fc.Currency)
	if avail <= 0 {
		return
	}
	if totalDiv > avail {
		totalDiv = avail
	}
	mktEnt := ws.Entities.Get(fc.PublicMarketID)
	if mktEnt == nil || !mktEnt.Alive {
		return
	}
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mktEnt, ctx.Components, modern.CompMarket)
	if !okM {
		return
	}
	totShares := mc.TotalSharesMillis
	if totShares <= 0 {
		totShares = 100_000_000
	}
	outsidePool := s.CapitalMarketsPoolID
	if outsidePool == 0 {
		outsidePool = cc.HouseholdPoolID
	}
	var paid kernel.Amount
	for _, edge := range ws.Graph.Incoming(fc.PublicMarketID, kernel.RelOwns) {
		millis := int64(edge.Meta["qty_millis"])
		if millis <= 0 {
			continue
		}
		shareAmt, err := kernel.MulDiv(totalDiv, millis, totShares)
		if err != nil || shareAmt <= 0 {
			continue
		}
		shareAmt = minAmount(shareAmt, ws.Ledger.Balance(bid, fc.Currency))
		if shareAmt <= 0 {
			continue
		}
		if edge.Meta["frozen_by"] > 0 && outsidePool != 0 {
			if tErr := ws.Ledger.Transfer(ws.Clock.Tick, bid, outsidePool, fc.Currency, shareAmt, "sanctions:escrow_accrual", false); tErr == nil {
				paid += shareAmt
				if oEnt := ws.Entities.Get(edge.From); oEnt != nil && oEnt.Alive {
					if opc, okP, _ := kernel.GetComponent[modern.PersonComponent](oEnt, ctx.Components, modern.CompPerson); okP {
						if opc.FrozenEscrowByCcy == nil {
							opc.FrozenEscrowByCcy = make(map[kernel.ResourceID]kernel.Amount)
						}
						opc.FrozenEscrowByCcy[fc.Currency] += shareAmt
						_ = kernel.SetComponent(oEnt, ctx.Components, modern.CompPerson, opc)
					}
				}
			}
			continue
		}
		if tErr := ws.Ledger.Transfer(ws.Clock.Tick, bid, edge.From, fc.Currency, shareAmt, "business:public_dividend", false); tErr == nil {
			paid += shareAmt
			if cc.CapGainsTaxRate > 0 && cc.TreasuryID != 0 {
				divTaxBps := int64(math.Round(kernel.Clamp(cc.CapGainsTaxRate, 0, 0.55) * 10_000))
				if divTax, dtErr := kernel.MulDiv(shareAmt, divTaxBps, 10_000); dtErr == nil && divTax > 0 && ws.Ledger.Balance(edge.From, fc.Currency) >= divTax {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, edge.From, cc.TreasuryID, fc.Currency, divTax, "tax:dividend", false)
				}
			}
		}
	}
	if outsidePool != 0 && totalDiv > paid {
		rem := minAmount(totalDiv-paid, ws.Ledger.Balance(bid, fc.Currency))
		if rem > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, outsidePool, fc.Currency, rem, "business:public_dividend", false)
		}
	}
}

func (s *System) settleMaturedDebtTranches(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	bid kernel.EntityID,
	fc *modern.FirmComponent,
	cc modern.CountryComponent,
	countryEnt *kernel.Entity,
	ebitda kernel.Amount,
	ownerID kernel.EntityID,
) {
	lenderFallback := s.CapitalMarketsPoolID
	if lenderFallback == 0 {
		lenderFallback = cc.HouseholdPoolID
	}
	annEBITDA := ebitda * 12
	for i := range fc.DebtTranches {
		tr := &fc.DebtTranches[i]
		if tr.Principal <= 0 || ws.Clock.Tick < tr.MaturityTick {
			continue
		}
		lender := tr.LenderID
		if lender == 0 {
			lender = lenderFallback
		}
		bizCash := ws.Ledger.Balance(bid, fc.Currency)
		if lender != 0 && bizCash >= tr.Principal {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, lender, fc.Currency, tr.Principal, "business:debt_maturity_payoff", false); err == nil {
				tr.Principal = 0
				if tr.ContractID != 0 && ws.Contracts != nil {
					if c := ws.Contracts.Get(tr.ContractID); c != nil {
						c.Active = false
					}
				}
				continue
			}
		}
		// Auto-rollover refinance if healthy EBITDA and Debt/AnnualEBITDA <= 4.5.
		if annEBITDA > 0 && float64(fc.DebtPrincipal)/float64(annEBITDA) <= 4.5 {
			rate := countryEnt.BaseStats["modern:stat:policy_rate"] + 0.04
			rate = kernel.Clamp(rate, 0.045, 0.45)
			fee, _ := kernel.MulDiv(tr.Principal, 150, 10_000)
			if fee > 0 && lender != 0 && ws.Ledger.Balance(bid, fc.Currency) >= fee {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, lender, fc.Currency, fee, "business:debt_rollover_fee", false)
			}
			tr.AnnualRate = rate
			tr.MaturityTick = ws.Clock.Tick + 60
			if tr.ContractID != 0 && ws.Contracts != nil {
				if c := ws.Contracts.Get(tr.ContractID); c != nil {
					c.Active = true
					c.ExpiresAt = tr.MaturityTick
					c.Amount = modern.MonthlyLoanInterest(tr.Principal, rate)
				}
			}
		} else {
			// Corporate debt distress.
			fc.DistressStreak += 2
			fc.BoardPressure = kernel.Clamp(fc.BoardPressure+20.0, 0, 100)
			tr.MaturityTick = ws.Clock.Tick + 12
			if ownerID == ws.ActiveActorID {
				ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.biz_debt_distress", map[string]kernel.ParamValue{
					"Firm": kernel.EntityParam(bid),
				}), nil)
			}
		}
	}
	modern.SyncFirmDebtPrincipal(fc)
}

func (s *System) maybeEnqueueBusinessInterrupts(
	ws *kernel.WorldState,
	bid kernel.EntityID,
	fc *modern.FirmComponent,
	cc modern.CountryComponent,
	scaledWage kernel.Amount,
	ageMonths int,
	ownerID kernel.EntityID,
	cofounderIDs []kernel.EntityID,
) {
	if ws == nil || ownerID == 0 || ownerID != ws.ActiveActorID || len(ws.PendingInterrupts) > 0 || fc.PublicMarketID != 0 {
		return
	}

	// 1. Institutional VC Board Pressure Interrupt (Choices[0] strictly free/unblocked for MC safety).
	if modern.HasBoardSeat(*fc) && fc.BoardPressure >= 75.0 && ws.Clock.Tick >= fc.BoardPressureCooldownUntil {
		fc.BoardPressureCooldownUntil = ws.Clock.Tick + 24
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("biz_board:%d:%d", bid, ws.Clock.Tick),
			StoryletID: "biz_board_pressure",
			Tick:       ws.Clock.Tick,
			PhaseOrder: 40,
			EventSeq:   ws.NextEventSeq(),
			TargetID:   bid,
			Title: kernel.NewTextRef("modern.story.biz_board_pressure.title", map[string]kernel.ParamValue{
				"Firm": kernel.EntityParam(bid),
			}),
			Body: kernel.NewTextRef("modern.story.biz_board_pressure.body", map[string]kernel.ParamValue{
				"Firm": kernel.EntityParam(bid),
			}),
			Choices: []kernel.InterruptChoice{
				{ID: "growth_plan", Label: kernel.NewTextRef("modern.story.biz_board_pressure.choice.growth_plan", nil)},
				{ID: "install_gm", Label: kernel.NewTextRef("modern.story.biz_board_pressure.choice.install_gm", nil)},
				{ID: "bridge_dilution", Label: kernel.NewTextRef("modern.story.biz_board_pressure.choice.bridge_dilution", nil)},
			},
		})
		return
	}

	// 2. Persistent Co-Founder Dispute Interrupt (Choices[0] compromise strictly free/unblocked).
	if len(cofounderIDs) > 0 && ageMonths >= 12 && ws.Clock.Tick >= fc.CofounderDisputeCooldownUntil {
		cofID := cofounderIDs[0]
		minRel := 100.0
		for _, kind := range []string{kernel.RelColleague, kernel.RelFriend, kernel.RelMentor, kernel.RelSpouse} {
			for _, rid := range ws.Graph.FindBetween(ownerID, cofID, kind) {
				if r := ws.Graph.Get(rid); r != nil && r.Strength < minRel {
					minRel = r.Strength
				}
			}
		}
		inTension := fc.DistressStreak >= 1 || fc.BoardPressure >= 45.0 || minRel < 50.0
		if inTension && kernel.SplitRNG(ws.Seed, "biz:cof_dispute", bid, ws.Clock.Tick).Float64() < 0.08 {
			var cofBps int64 = 2000
			for _, h := range fc.CapTable {
				if h.Active && h.Role == modern.EquityRoleCofounder && h.HolderID == cofID {
					cofBps = h.EquityBps
					break
				}
			}
			ev := modern.ComputeFirmEquityValue(*fc, ws.Ledger.Balance(bid, fc.Currency))
			buyoutCost, _ := kernel.MulDiv(maxAmount(ev, fc.SeedCapital), cofBps, 10_000)
			if floor := scaledWage * 6; buyoutCost < floor {
				buyoutCost = floor
			}
			fc.CofounderDisputeCooldownUntil = ws.Clock.Tick + 36
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:                fmt.Sprintf("biz_cof_dispute:%d:%d", bid, ws.Clock.Tick),
				StoryletID:        "biz_cofounder_dispute",
				Tick:              ws.Clock.Tick,
				PhaseOrder:        41,
				EventSeq:          ws.NextEventSeq(),
				TargetID:          bid,
				SecondaryTargetID: cofID,
				Resource:          fc.Currency,
				Amount:            buyoutCost,
				Title: kernel.NewTextRef("modern.story.biz_cofounder_dispute.title", map[string]kernel.ParamValue{
					"Firm":      kernel.EntityParam(bid),
					"Cofounder": kernel.EntityParam(cofID),
				}),
				Body: kernel.NewTextRef("modern.story.biz_cofounder_dispute.body", map[string]kernel.ParamValue{
					"Firm":      kernel.EntityParam(bid),
					"Cofounder": kernel.EntityParam(cofID),
					"Amount":    kernel.MoneyValParam(buyoutCost, fc.Currency),
				}),
				Choices: []kernel.InterruptChoice{
					{ID: "compromise", Label: kernel.NewTextRef("modern.story.biz_cofounder_dispute.choice.compromise", nil)},
					{ID: "buyout", Label: kernel.NewTextRef("modern.story.biz_cofounder_dispute.choice.buyout", map[string]kernel.ParamValue{
						"Amount": kernel.MoneyValParam(buyoutCost, fc.Currency),
					})},
					{ID: "part_ways", Label: kernel.NewTextRef("modern.story.biz_cofounder_dispute.choice.part_ways", nil)},
				},
			})
			return
		}
	}

	// 3. Inbound 5x-9x EBITDA Strategic Buyout Offer when MarketShare >= 25% (Choices[0] decline free/unblocked).
	locked, _ := modern.HasActiveLockup(*fc, ws.Clock.Tick)
	if !locked && fc.MarketShare >= 0.25 && fc.DistressStreak == 0 && len(fc.TrailingEBITDA) >= 6 &&
		ws.Clock.Tick >= fc.StrategicOfferCooldownUntil &&
		kernel.SplitRNG(ws.Seed, "biz:buyout_offer", bid, ws.Clock.Tick).Float64() < 0.12 {
		bizCash := ws.Ledger.Balance(bid, fc.Currency)
		baseEV := modern.ComputeFirmEquityValue(*fc, bizCash)
		if baseEV > 0 {
			premBps := int64(13_500 + kernel.SplitRNG(ws.Seed, "biz:buyout_mult", bid, ws.Clock.Tick).IntN(6_500)) // 1.35x-2.00x base multiple (~5.4x-9.0x EBITDA)
			offerAmt, err := kernel.MulDiv(baseEV, premBps, 10_000)
			if err == nil && offerAmt > baseEV {
				_ = cc
				fc.StrategicOfferCooldownUntil = ws.Clock.Tick + 36
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("biz_buyout:%d:%d", bid, ws.Clock.Tick),
					StoryletID: "biz_strategic_buyout_offer",
					Tick:       ws.Clock.Tick,
					PhaseOrder: 42,
					EventSeq:   ws.NextEventSeq(),
					TargetID:   bid,
					Resource:   fc.Currency,
					Amount:     offerAmt,
					Title: kernel.NewTextRef("modern.story.biz_strategic_buyout.title", map[string]kernel.ParamValue{
						"Firm":   kernel.EntityParam(bid),
						"Amount": kernel.MoneyValParam(offerAmt, fc.Currency),
					}),
					Body: kernel.NewTextRef("modern.story.biz_strategic_buyout.body", map[string]kernel.ParamValue{
						"Firm":   kernel.EntityParam(bid),
						"Amount": kernel.MoneyValParam(offerAmt, fc.Currency),
					}),
					Choices: []kernel.InterruptChoice{
						{ID: "decline", Label: kernel.NewTextRef("modern.story.biz_strategic_buyout.choice.decline", nil)},
						{ID: "accept", Label: kernel.NewTextRef("modern.story.biz_strategic_buyout.choice.accept", map[string]kernel.ParamValue{
							"Amount": kernel.MoneyValParam(offerAmt, fc.Currency),
						})},
					},
				})
			}
		}
	}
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
