package crime

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func scaleTaintedFirmsOnRedenom(ws *kernel.WorldState, reg *kernel.ComponentRegistry, factor int64) {
	for _, k := range []kernel.EntityKind{kernel.KindBusiness, kernel.KindFirm} {
		for _, fid := range ws.Entities.ByKind(k) {
			fEnt := ws.Entities.Get(fid)
			if fEnt == nil || !fEnt.Alive {
				continue
			}
			fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, reg, modern.CompFirm)
			if !hasF || fc.TaintedProceedsUSD <= 0 {
				continue
			}
			if scaled, err := kernel.MulDiv(fc.TaintedProceedsUSD, 1, factor); err == nil {
				fc.TaintedProceedsUSD = maxAmt(scaled, 100)
				_ = kernel.SetComponent(fEnt, reg, modern.CompFirm, fc)
			}
		}
	}
}

func scaleSyndicateBribesOnRedenom(ws *kernel.WorldState, reg *kernel.ComponentRegistry, ccy kernel.ResourceID, factor int64) {
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil {
			continue
		}
		syn, hasS, _ := kernel.GetComponent[modern.SyndicateProfileComponent](pEnt, reg, modern.CompSyndicate)
		if !hasS || len(syn.Bribes) == 0 {
			continue
		}
		changed := false
		for i := range syn.Bribes {
			if syn.Bribes[i].Currency == ccy && syn.Bribes[i].MonthlyRetainer > 0 {
				if scaled, err := kernel.MulDiv(syn.Bribes[i].MonthlyRetainer, 1, factor); err == nil {
					syn.Bribes[i].MonthlyRetainer = maxAmt(scaled, 100)
					changed = true
				}
			}
		}
		if changed {
			_ = kernel.SetComponent(pEnt, reg, modern.CompSyndicate, syn)
		}
	}
}

func deactivateFirmSyndicateRackets(ws *kernel.WorldState, reg *kernel.ComponentRegistry, firmID kernel.EntityID) {
	if ws == nil || reg == nil || firmID == 0 {
		return
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil {
			continue
		}
		syn, hasS, _ := kernel.GetComponent[modern.SyndicateProfileComponent](pEnt, reg, modern.CompSyndicate)
		if !hasS || len(syn.Rackets) == 0 {
			continue
		}
		changed := false
		for i := range syn.Rackets {
			if syn.Rackets[i].FrontFirmID == firmID && syn.Rackets[i].Active {
				syn.Rackets[i].Active = false
				changed = true
			}
		}
		if changed {
			_ = kernel.SetComponent(pEnt, reg, modern.CompSyndicate, syn)
		}
	}
}

func tickSyndicateProfile(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	cc modern.CountryComponent,
	city modern.CityComponent,
	gov modern.CountryGovernanceProfile,
	hasGeo bool,
	fx float64,
) (bool, error) {
	syn, hasSyn, err := kernel.GetComponent[modern.SyndicateProfileComponent](ent, ctx.Components, modern.CompSyndicate)
	if err != nil {
		return false, err
	}
	pcChanged := false
	synChanged := false
	inCustody := pc.LegalStatus == modern.LegalStatusIncarcerated || pc.LegalStatus == modern.LegalStatusArrested

	// Decay clean unbound front taint even if no active CompSyndicate component exists.
	ownedFirms := actorOwnedFirms(ws, ctx.Components, ent.ID)
	for _, fid := range ownedFirms {
		fEnt := ws.Entities.Get(fid)
		fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
		if !hasF {
			continue
		}
		if hasSyn && fc.HasGM && fc.IsSyndicateFront {
			hazGM := modern.ComputeFrontGMLeakHazard(true, true, syn.BossTrust)
			if hazGM > 0 && kernel.SplitRNG(ws.Seed, fmt.Sprintf("front_gm_leak_%d", fid), ent.ID, ws.Clock.Tick).Float64() < hazGM {
				syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence+15.0, 0, 100)
				pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+10.0, 0, 100)
				pcChanged = true
				synChanged = true
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.front_gm_leak", map[string]kernel.ParamValue{
					"Business": kernel.StrParam(firmLabel(fEnt, fc)),
				}), nil)
			}
		}
		if fc.TaintedProceedsUSD > 0 && (!hasSyn || !modern.IsFirmSyndicateFrontBound(syn, fid)) {
			decay := maxAmt(fc.TaintedProceedsUSD/10, 5_000)
			if decay >= fc.TaintedProceedsUSD {
				fc.TaintedProceedsUSD = 0
				fc.IsSyndicateFront = false
			} else {
				fc.TaintedProceedsUSD -= decay
			}
			_ = kernel.SetComponent(fEnt, ctx.Components, modern.CompFirm, fc)
		}
	}

	if !hasSyn {
		return pcChanged, nil
	}

	if syn.Rank > modern.SyndRankNone && !inCustody {
		syn.MonthsInRank++
		synChanged = true
	}

	// Legacy cold-case tail after quiet buyout/retirement.
	if syn.Rank == modern.SyndRankNone && syn.Investigation.LegacyTailUntilTick > 0 {
		if ws.Clock.Tick >= syn.Investigation.LegacyTailUntilTick {
			syn.Investigation.LegacyTailUntilTick = 0
			synChanged = true
		} else if syn.Investigation.PredicateCount >= 3 {
			if kernel.SplitRNG(ws.Seed, "syndicate_cold_tail", ent.ID, ws.Clock.Tick).Float64() < modern.AnnualToTickHazard(0.10, 12) {
				syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence+8.0, 0, 100)
				pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+6.0, 0, 100)
				pcChanged = true
				synChanged = true
			}
		}
	}

	// Settle active corrupt official retainers and roll sting hazard.
	if syn.Rank > modern.SyndRankNone && !inCustody && !syn.InWitnessProtection && len(syn.Bribes) > 0 && hasGeo {
		depth := city.MonthlyDepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		keptBribes := make([]modern.BribeHook, 0, len(syn.Bribes))
		for i, b := range syn.Bribes {
			dest := cc.HouseholdPoolID
			if b.OfficialID != 0 {
				if oEnt := ws.Entities.Get(b.OfficialID); oEnt != nil && oEnt.Alive {
					dest = b.OfficialID
				}
			}
			paid := true
			if b.MonthlyRetainer > 0 && dest != 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, dest, b.Currency, b.Currency, b.MonthlyRetainer, depth, "crime:bribe_payment"); err != nil {
					paid = false
					synChanged = true
					removeCorruptOfficialEdge(ws, ent.ID, b.OfficialID, b.Role)
				}
			}
			if !paid {
				continue
			}
			stingP := modern.ComputeBribeStingHazard(gov.RuleOfLaw, syn.Investigation.WiretapEvidence, b.Role)
			if kernel.SplitRNG(ws.Seed, fmt.Sprintf("bribe_sting_%d_%s", i, b.Role), ent.ID, ws.Clock.Tick).Float64() < stingP {
				synChanged = true
				pcChanged = true
				syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence+25.0, 0, 100)
				syn.Investigation.PredicateCount += 2
				pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+15.0, 0, 100)
				removeCorruptOfficialEdge(ws, ent.ID, b.OfficialID, b.Role)
				roleRef := kernel.NewTextRef("modern.bribe."+b.Role, nil)
				chronKey := "modern.chron.bribe_stung"
				if b.Role == modern.BribeCivicPolitician {
					chronKey = "modern.chron.political_scandal_hook"
				}
				ctx.RecordChronicle("legal", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
					"Role": kernel.RefParam(roleRef),
				}), nil)
				continue
			}
			keptBribes = append(keptBribes, b)
		}
		syn.Bribes = keptBribes
	}

	// Settle front-bound rackets when out of custody and not under witness protection.
	activeSettled := 0
	var totalGrossLocal kernel.Amount
	if syn.Rank > modern.SyndRankNone && !inCustody && !syn.InWitnessProtection && hasGeo && cc.HouseholdPoolID != 0 {
		wageLocal := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		if wageLocal <= 0 {
			wageLocal = kernel.Amount(math.Round(350_000 * fx))
		}
		arch, _ := modern.SyndicateArchetypeByID(syn.Archetype)
		hasPoliceBribe := modern.HasActiveBribeRole(syn, modern.BribePoliceChief)
		hasProsecutorBribe := modern.HasActiveBribeRole(syn, modern.BribeProsecutorJudge)
		hasCustomsBribe := modern.HasActiveBribeRole(syn, modern.BribeCustomsPort)
		hasCivicBribe := modern.HasActiveBribeRole(syn, modern.BribeCivicPolitician)
		effRoL := modern.CivicEffectiveRuleOfLaw(cc, ws.Clock.Tick)
		wgMult := modern.WiretapGrowthMult(effRoL)
		taskMult := modern.CivicTaskforceRacketMult(cc, ws.Clock.Tick)

		for i := range syn.Rackets {
			r := &syn.Rackets[i]
			if !r.Active {
				continue
			}
			if r.PausedUntilTick > ws.Clock.Tick {
				continue
			}
			if r.PausedUntilTick > 0 && ws.Clock.Tick >= r.PausedUntilTick {
				r.PausedUntilTick = 0
				r.TurfBonusMult = 1.0
			}
			fEnt := ws.Entities.Get(r.FrontFirmID)
			if fEnt == nil || !fEnt.Alive {
				r.Active = false
				synChanged = true
				continue
			}
			fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
			if !hasF || !fc.PlayerOwned {
				r.Active = false
				synChanged = true
				continue
			}
			rDef, okR := modern.SyndicateRacketByID(r.RacketID)
			if !okR || !rDef.AllowsSector(fc.SectorID) {
				r.Active = false
				synChanged = true
				continue
			}

			rngPay := kernel.SplitRNG(ws.Seed, fmt.Sprintf("synd_rkt_%d_%s", i, r.RacketID), ent.ID, ws.Clock.Tick)
			mult := rDef.MinWageMult + rngPay.Float64()*(rDef.MaxWageMult-rDef.MinWageMult)
			if r.RacketID == modern.RacketProtectionExtortion && fc.Headcount > 0 {
				hcBlocks := min(fc.Headcount, 40)
				mult += 0.015 * float64(hcBlocks)
			}
			if r.RacketID == modern.RacketSmugglingCorridor {
				mult *= 1.0 + 1.5*cc.SanctionRisk
				if arch.SmuggleMarginMult > 0 {
					mult *= arch.SmuggleMarginMult
				}
				if hasCustomsBribe {
					mult *= 1.28
				}
			}
			if r.RacketID == modern.RacketBidRiggingWaste && hasCivicBribe {
				mult *= 1.30
			}
			if r.TurfBonusMult > 0 {
				mult *= r.TurfBonusMult
			}
			mult *= taskMult
			if city.LocalPolicingBonusUntil > ws.Clock.Tick {
				mult *= 0.90
			}
			payoutLocal := kernel.Amount(math.Round(float64(wageLocal) * mult))
			if payoutLocal < 50_000 {
				payoutLocal = 50_000
			}
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, payoutLocal, "crime:racket_payout", true); err != nil {
				return pcChanged, err
			}
			payoutUSD := kernel.Amount(math.Round(float64(payoutLocal) / fx))
			if payoutUSD < 10_000 {
				payoutUSD = 10_000
			}

			totalGrossLocal += payoutLocal
			activeSettled++
			pc.DirtyProceedsUSD += payoutUSD
			fc.TaintedProceedsUSD += payoutUSD
			fc.IsSyndicateFront = true
			_ = kernel.SetComponent(fEnt, ctx.Components, modern.CompFirm, fc)

			heatDelta := rDef.HeatPerMonth
			if hasPoliceBribe {
				heatDelta *= 0.65
			}
			pc.IllicitHeat = kernel.Clamp(pc.IllicitHeat+heatDelta, 0, 100)
			pc.UnderworldRep = kernel.Clamp(pc.UnderworldRep+1.0, 0, 100)
			if rDef.CompliancePerMonth > 0 {
				cDelta := rDef.CompliancePerMonth
				if hasCivicBribe {
					cDelta *= 0.55
				}
				pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+cDelta, 0, 100)
			}

			wtDelta := rDef.WiretapPerMonth * wgMult
			if hasProsecutorBribe {
				wtDelta *= 0.65
			}
			if hasPoliceBribe && r.RacketID == modern.RacketProtectionExtortion {
				wtDelta *= 0.65
			}
			syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence+wtDelta, 0, 100)
			pcChanged = true
			synChanged = true
		}
	}

	// Crew kickbacks, loyalty decay & informant flips.
	rankSpec := modern.GetSyndicateRankSpec(syn.Rank)
	if syn.Rank > modern.SyndRankNone && !inCustody && !syn.InWitnessProtection && len(syn.Crew) > 0 && hasGeo {
		wageLocal := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		if wageLocal <= 0 {
			wageLocal = kernel.Amount(math.Round(350_000 * fx))
		}
		if syn.Investigation.WiretapEvidence >= 45 {
			syn.CrewLoyalty = kernel.Clamp(syn.CrewLoyalty-2.0, 0, 100)
			synChanged = true
		}
		for i := range syn.Crew {
			cm := &syn.Crew[i]
			// v2.19.0 V2230 §2.9: Synchronize real KindPerson entity status & loyalty when EntityID is linked.
			if cm.EntityID != 0 {
				if cEnt := ws.Entities.Get(cm.EntityID); cEnt == nil || !cEnt.Alive {
					cm.Arrested = true
					synChanged = true
					continue
				} else if cpc, okCP, _ := kernel.BorrowComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson); okCP && cpc.LegalStatus == modern.LegalStatusIncarcerated {
					cm.Arrested = true
					synChanged = true
					continue
				}
			}
			if cm.Arrested {
				continue
			}
			if cm.IsInformant && !cm.SuspectedRat {
				syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence+6.0, 0, 100)
				syn.Investigation.InformantTestifying = true
				synChanged = true
			}
			if syn.Rank >= modern.SyndRankCapo && rankSpec.KickbackRate > 0 && cm.Loyalty >= 30 && cc.HouseholdPoolID != 0 {
				rngCrew := kernel.SplitRNG(ws.Seed, fmt.Sprintf("crew_kick_%s", cm.ID), ent.ID, ws.Clock.Tick)
				comp := cm.Competence
				if comp <= 0 {
					comp = 1.0
				}
				kickMult := rankSpec.KickbackRate * (0.45 + rngCrew.Float64()*0.45) * comp
				kickLocal := kernel.Amount(math.Round(float64(wageLocal) * kickMult))
				if kickLocal > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, kickLocal, "crime:crew_kickback", true); err != nil {
						return pcChanged, err
					}
					kickUSD := kernel.Amount(math.Round(float64(kickLocal) / fx))
					if kickUSD > 0 {
						pc.DirtyProceedsUSD += kickUSD
						pcChanged = true
					}
				}
			}
			if !cm.IsInformant && activeSettled > 0 && syn.Investigation.WiretapEvidence >= 25 {
				flipP := modern.ComputeInformantFlipHazard(syn.Investigation.WiretapEvidence, minFloat(cm.Loyalty, syn.CrewLoyalty), modern.CivicEffectiveRuleOfLaw(cc, ws.Clock.Tick), cm.Arrested)
				if kernel.SplitRNG(ws.Seed, fmt.Sprintf("informant_flip_%s", cm.ID), ent.ID, ws.Clock.Tick).Float64() < flipP {
					cm.IsInformant = true
					cm.SuspectedRat = true
					syn.Investigation.InformantTestifying = true
					synChanged = true
					if !modern.HasPendingInterruptStorylet(ws, modern.StoryletSyndicateInformant) {
						intr := modern.BuildInformantSuspicionInterruptEntity(ws.Clock.Tick, cm.EntityID, cm.NameEN, cm.NameRU)
						intr.EventSeq = ws.NextEventSeq()
						ws.EnqueueInterrupt(intr)
					}
				}
			}
		}
	}

	// Upstream boss tribute (Associate..Underboss in an established syndicate).
	if syn.Rank > modern.SyndRankNone && syn.Rank < modern.SyndRankBoss && !syn.IsIndependentCrew && !inCustody && totalGrossLocal > 0 && hasGeo && cc.HouseholdPoolID != 0 {
		tribute := kernel.Amount(math.Round(float64(totalGrossLocal) * rankSpec.TributeRate))
		if tribute > 0 {
			depth := city.MonthlyDepthUSD
			if depth <= 0 {
				depth = 1_000_000_000
			}
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, tribute, depth, "crime:syndicate_tribute"); err != nil {
				syn.MissedTributeStreak++
				syn.BossTrust = kernel.Clamp(syn.BossTrust-12.0, 0, 100)
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.tribute_missed", nil), nil)
			} else {
				syn.MissedTributeStreak = 0
				syn.BossTrust = kernel.Clamp(syn.BossTrust+1.5, 0, 100)
			}
			synChanged = true
		}
	}

	// Triad/Yakuza high-RuleOfLaw Capo+ anti-gang banking compliance floor.
	effRoLNow := modern.CivicEffectiveRuleOfLaw(cc, ws.Clock.Tick)
	if syn.Archetype == modern.SyndicateTriadYakuza && syn.Rank >= modern.SyndRankCapo && effRoLNow >= 75 && pc.ComplianceRisk < 10 {
		pc.ComplianceRisk = 10
		pcChanged = true
	}

	// Wiretap heat escalation vs paused decay & CaseStage sync (v2.11.0 N1: quadratic wiretap risk for crew > 12 / bribes > 2).
	quadRisk := modern.SyndicateQuadraticWiretapRisk(len(syn.Crew), len(syn.Bribes))
	if quadRisk > 0 && !inCustody && !syn.InWitnessProtection {
		syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence+quadRisk*modern.WiretapGrowthMult(effRoLNow), 0, 100)
		synChanged = true
	}
	if activeSettled > 0 && pc.IllicitHeat >= 65 {
		syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence+2.0*modern.WiretapGrowthMult(effRoLNow), 0, 100)
		synChanged = true
	} else if activeSettled == 0 && quadRisk == 0 && syn.Investigation.WiretapEvidence > 0 {
		syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence-2.0, 0, 100)
		synChanged = true
	}
	nextStage := modern.CaseStageForEvidence(syn.Investigation.WiretapEvidence, syn.Investigation.PredicateCount, syn.Investigation.LegacyTailUntilTick > ws.Clock.Tick)
	if syn.Investigation.CaseStage != nextStage {
		syn.Investigation.CaseStage = nextStage
		synChanged = true
	}

	// Turf conflict & internal audit interrupts.
	if activeSettled > 0 && !inCustody && !syn.InWitnessProtection && syn.Archetype != modern.SyndicateCyber &&
		ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletSyndicateTurfConflict] &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletSyndicateTurfConflict) {
		arch, _ := modern.SyndicateArchetypeByID(syn.Archetype)
		haz := modern.ComputeTurfConflictHazard(activeSettled, arch.ViolenceMult, modern.HasActiveBribeRole(syn, modern.BribePoliceChief))
		if kernel.SplitRNG(ws.Seed, "syndicate_turf", ent.ID, ws.Clock.Tick).Float64() < haz {
			ws.StoryletCooldowns[modern.StoryletSyndicateTurfConflict] = ws.Clock.Tick + 18
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			feeLocal := modern.SyndicateTurfBribeCostLocal(scaledWage, fx)
			feeUSD := kernel.Amount(math.Round(float64(feeLocal) / fx))
			enforceOdds := modern.ComputeTurfEnforceOdds(modern.TurfEnforceInput{
				Innate:               pc.Innate,
				CrewCount:            len(syn.Crew),
				CrewLoyalty:          syn.CrewLoyalty,
				RegionalViolenceMult: arch.ViolenceMult,
			})
			intr := modern.BuildTurfConflictInterrupt(ws.Clock.Tick, modern.FormatUSDDisplay(maxAmt(feeUSD, 100_000)), enforceOdds.FinalOdds)
			intr.EventSeq = ws.NextEventSeq()
			ws.EnqueueInterrupt(intr)
		}
	}

	if syn.Rank > modern.SyndRankNone && !inCustody && !syn.InWitnessProtection && syn.HeatSuspicion >= 75 &&
		ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletSyndicateInternalAudit] &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletSyndicateInternalAudit) {
		ws.StoryletCooldowns[modern.StoryletSyndicateInternalAudit] = ws.Clock.Tick + 12
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		feeLocal := modern.SyndicateAuditBuyoutCostLocal(scaledWage, fx)
		feeUSD := maxAmt(kernel.Amount(math.Round(float64(feeLocal)/fx)), 150_000)
		intr := modern.BuildInternalAuditInterrupt(ws.Clock.Tick, modern.FormatUSDDisplay(feeUSD))
		intr.EventSeq = ws.NextEventSeq()
		ws.EnqueueInterrupt(intr)
	}

	if synChanged {
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompSyndicate, syn); err != nil {
			return pcChanged, err
		}
	}
	return pcChanged, nil
}

func actorOwnedFirms(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID) []kernel.EntityID {
	if ws == nil || ws.Graph == nil || actorID == 0 {
		return nil
	}
	var ids []kernel.EntityID
	for _, e := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		fEnt := ws.Entities.Get(e.To)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if _, ok, _ := kernel.GetComponent[modern.FirmComponent](fEnt, reg, modern.CompFirm); ok {
			ids = append(ids, fEnt.ID)
		}
	}
	slices.Sort(ids)
	return ids
}

func firmLabel(fEnt *kernel.Entity, fc modern.FirmComponent) string {
	if fEnt != nil && fEnt.DefID != "" {
		return fEnt.DefID
	}
	return fmt.Sprintf("Firm#%s", fc.SectorID)
}

func removeCorruptOfficialEdge(ws *kernel.WorldState, actorID, officialID kernel.EntityID, role string) {
	if ws == nil || ws.Graph == nil || actorID == 0 {
		return
	}
	for _, e := range ws.Graph.Outgoing(actorID, kernel.RelCorruptOfficial) {
		if (officialID != 0 && e.To == officialID) || slices.Contains(e.Tags, "role:"+role) {
			ws.Graph.Remove(e.ID)
		}
	}
}

func minFloat(a, b float64) float64 {
	if a <= b {
		return a
	}
	return b
}
