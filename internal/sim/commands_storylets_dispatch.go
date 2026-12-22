package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/legal"
)

func (e *Engine) applyStoryletChoiceWithInterrupt(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	storyletID := intr.StoryletID
	if strings.HasPrefix(storyletID, "v2230_vow_crossroads:") {
		e.resolveV2230VowCrossroadsInterrupt(ctx, storyletID, choiceID)
		return
	}
	switch storyletID {
	case legal.StoryletTaxEnforcement:
		e.resolveTaxEnforcementChoice(ctx, choiceID)
		return
	case modern.StoryletCriminalArrestBooking, modern.StoryletCriminalCourtHearing,
		modern.StoryletPrisonParoleHearing, modern.StoryletPrisonYardConflict,
		modern.StoryletPrisonLegalClinic, modern.StoryletPrisonInfirmaryCheck,
		modern.StoryletGuardContrabandProp, modern.StoryletGuardParolePull,
		modern.StoryletInmateWhiteCollarCell, modern.StoryletInmateSyndicateLt,
		modern.StoryletPublicExpressionCitation,
		modern.StoryletSyndicateTurfConflict, modern.StoryletSyndicateInformant,
		modern.StoryletSyndicateInternalAudit, modern.StoryletRICOIndictment,
		modern.StoryletWitnessProtectionOffer, modern.StoryletInheritSyndicate,
		modern.StoryletWITSECRetaliation:
		e.resolveCrimeStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletPoliticalScandal, modern.StoryletCivicKickback,
		modern.StoryletCivicMediaDebate, modern.StoryletCivicCoupReshuffle:
		e.resolveCivicStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletConstitutionalImpeachment, modern.StoryletVoterRecall,
		modern.StoryletVoteOfNoConfidence:
		e.resolveV2200CivicInterrupt(ctx, intr, choiceID)
		return
	case modern.StoryletBlackmailDemand, modern.StoryletWhistleblowerWarning,
		modern.StoryletPressInquiry, modern.StoryletNDABreachNotice,
		modern.StoryletCorporateInsiderApproach, modern.StoryletDeadMansSwitch:
		_ = e.resolveSecretsStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletJobInterviewScreen:
		e.resolveJobInterviewScreen(ctx, choiceID)
		return
	case modern.StoryletJobInterviewPanel:
		e.resolveJobInterviewPanel(ctx, choiceID)
		return
	case modern.StoryletJobInterviewOffer:
		e.resolveJobInterviewOffer(ctx, choiceID)
		return
	case modern.StoryletCareerPromoFork:
		e.resolveCareerPromoFork(ctx, choiceID)
		return
	case modern.StoryletCareerLayoffNotice:
		e.resolveCareerLayoffNotice(ctx, choiceID)
		return
	case modern.StoryletFamilyPovertyWorkPressure:
		e.resolveFamilyPovertyWorkPressure(ctx, choiceID)
		return
	case modern.StoryletBereavementMourning:
		e.resolveBereavementMourning(ctx, intr, choiceID)
		return
	case modern.StoryletStressBreakTier1:
		e.resolveStressBreak(ctx, 1, choiceID)
		return
	case modern.StoryletStressBreakTier2:
		e.resolveStressBreak(ctx, 2, choiceID)
		return
	case modern.StoryletStressBreakTier3:
		e.resolveStressBreak(ctx, 3, choiceID)
		return
	case modern.StoryletHealthAcuteSevere:
		e.resolveHealthAcuteSevere(ctx, choiceID)
		return
	case modern.StoryletHealthInjurySevere:
		e.resolveHealthInjurySevere(ctx, choiceID)
		return
	case modern.StoryletPetVetEmergency:
		e.resolvePetVetEmergency(ctx, intr, choiceID)
		return
	case modern.StoryletPetMourningBeat:
		e.resolvePetMourningBeat(ctx, choiceID)
		return
	case modern.StoryletPetCareWarning:
		e.resolvePetCareWarning(ctx, intr, choiceID)
		return
	case modern.StoryletPetLitter:
		e.resolvePetLitter(ctx, intr, choiceID)
		return
	case modern.StoryletPetLostSearch:
		e.resolvePetLostSearch(ctx, intr, choiceID)
		return
	case modern.StoryletPauseReflect:
		e.resolvePauseAndReflect(ctx, choiceID)
		return
	case modern.StoryletFosterAgingOut, modern.StoryletInLawElderCare, modern.StoryletMHCrisisIntervention:
		e.resolveV2150ProgrammaticInterrupt(ctx, intr, choiceID)
		return
	case "v2180_housing_privatization_ussr_1991", "v2180_housing_privatization_china_1998":
		e.resolveHistoricalHousingPrivatization(ctx, storyletID, choiceID)
		return
	case modern.StoryletClinicalSymptomTriage, modern.StoryletClinicalAcuteMI,
		modern.StoryletClinicalCancerDiagnosis, modern.StoryletClinicalTransplantOffer,
		modern.StoryletClinicalDentalEmergency, modern.StoryletHikikomoriOutreach,
		modern.StoryletWorkplaceHarassment, modern.StoryletWrongfulConvictionAlert,
		modern.StoryletDeportationOrderNotice, modern.StoryletCivicJuryDuty:
		e.resolveV2190ProgrammaticInterrupt(ctx, intr, choiceID)
		return
	case modern.StoryletHabitCravingSmoking, modern.StoryletHabitCravingAlcohol, modern.StoryletHabitCravingSubstance:
		e.resolveHabitCraving(ctx, storyletID, choiceID)
		return
	case modern.StoryletHabitOverdoseCrisis:
		e.resolveHabitOverdoseCrisis(ctx, choiceID)
		return
	case modern.StoryletYouthExpulsion:
		e.resolveYouthExpulsion(ctx, choiceID)
		return
	case modern.StoryletRomanceFirstSpark, modern.StoryletRomanceDatingCatfish, modern.StoryletRomanceCohabitHabits,
		modern.StoryletRomanceActiveDispute, modern.StoryletRomanceWorkaholicNeglect, modern.StoryletRomanceLDRCrossroads,
		modern.StoryletRomanceFinancialStrain, modern.StoryletRomanceTemptation, modern.StoryletRomanceBetrayalDiscovered,
		modern.StoryletAffairDiscovery, modern.StoryletCivicAffairScandal, modern.StoryletCasualPregnancyCrossroads,
		modern.StoryletPolyJealousyCheckin, modern.StoryletRomanceEarlyMarriageFriction, modern.StoryletCommonLawRecognition:
		e.resolveRomanceStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletRivalCreditTheft, modern.StoryletRivalPromotionRace, modern.StoryletRivalReconcile:
		e.resolveV0130RivalStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletBeliefWorldviewCrossroads, modern.StoryletFamilyBeliefConversation,
		modern.StoryletRomanceInterfaithMarriage, modern.StoryletIdentityExpressionCitation,
		modern.StoryletIdentityPoliceInvestigationWarn:
		e.resolveV0131IdentityStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletPrenatalScreening35, modern.StoryletBirthParentalLeave, modern.StoryletFamilyAdoptionMatch:
		e.resolveV0132ReproductionStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletFamilyBereavementEstate, modern.StoryletFamilyBusinessHandover:
		e.resolveV0133EstateStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletImmigrationStatusExpiry:
		e.resolveImmigrationStatusExpiry(ctx, intr, choiceID)
		return
	case modern.StoryletImmigrationAsylumDenied:
		e.resolveImmigrationAsylumDenied(ctx, intr, choiceID)
		return
	case modern.StoryletWHVSponsorshipOffer:
		e.resolveWHVSponsorshipOffer(ctx, intr, choiceID)
		return
	case modern.StoryletConscriptionCallup:
		e.resolveConscriptionCallup(ctx, intr, choiceID)
		return
	case modern.StoryletConscriptionEvasionArrest:
		e.resolveConscriptionEvasionArrest(ctx, intr, choiceID)
		return
	case "emergency_outreach_rescue":
		e.resolveEmergencyOutreachRescue(ctx, choiceID)
		return
	case "biz_board_pressure", "biz_cofounder_dispute", "biz_strategic_buyout_offer":
		e.resolveBusinessStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletHospitalityInspection, modern.StoryletHospitalityFoodCritic, modern.StoryletRetireBizDisposition:
		e.resolveV2120BusinessInterrupt(ctx, intr, choiceID)
		return
	case modern.StoryletCasinoAudit, modern.StoryletGamblingComp:
		e.resolveV2130Interrupt(ctx, intr, choiceID)
		return
	case modern.StoryletRERenoPermitOverrun, modern.StoryletRENonpayingEviction,
		modern.StoryletREMunicipalRezoning, modern.StoryletREVocationSTRReg:
		e.resolveRealEstateStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletDisasterStrike, modern.StoryletDisasterTsunamiEvac:
		e.resolveDisasterStoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletMilestoneBirthday, modern.StoryletSandwichCaregiving,
		modern.StoryletFuneralRites, modern.StoryletEstateSiblingDispute,
		modern.StoryletGapYearCrossroads:
		e.resolveV0211StoryletChoice(ctx, intr, choiceID)
		return
	case modern.StoryletCivilLawsuit:
		e.resolveCivilLawsuitChoice(ctx, intr, choiceID)
		return
	case modern.StoryletChildSecondaryTrack:
		e.resolveChildSecondaryTrack(ctx, choiceID)
		return
	case modern.StoryletChildTeenCrossroads:
		e.resolveChildTeenCrossroads(ctx, choiceID)
		return
	case modern.StoryletElderReciprocalCare:
		e.resolveElderReciprocalCare(ctx, choiceID)
		return
	case modern.StoryletUniCrossroadsYouth, modern.StoryletUniCrossroadsAdult:
		e.resolveUniCrossroadsChoice(ctx, intr.StoryletID, choiceID)
		return
	case modern.StoryletNPCKinBailout, modern.StoryletNPCVentureInvite, modern.StoryletNPCReconciliation:
		e.resolveNPCBidirectionalStoryletChoice(ctx, intr, choiceID)
		return
	}
	st, ok := e.Bundle.Storylets[storyletID]
	if !ok {
		return
	}
	var chosen *modern.StoryletChoiceDef
	for i := range st.Choices {
		if st.Choices[i].ID == choiceID {
			chosen = &st.Choices[i]
			break
		}
	}
	if chosen == nil {
		return
	}
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	stressDelta := chosen.StressDelta
	if hasPC {
		stressDelta = modern.EffectiveChoiceStressDelta(chosen.StressDelta, pc.Traits, chosen.TraitAffinity, chosen.TraitConflict)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+stressDelta, 0, 100)
	actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+chosen.HealthDelta, 0, 100)
	addSoftCapStatDelta(actor, pc, hasPC, "core:stat:education", chosen.EducationDelta)
	addSoftCapStatDelta(actor, pc, hasPC, "core:stat:reputation", chosen.ReputationDelta)
	actor.BaseStats["core:stat:credit_score"] = clampFloat(actor.BaseStats["core:stat:credit_score"]+chosen.CreditDelta, 300, 850)

	pcDirty := false
	// v2.17.0 G1: Record MemoryAnchor for Teen First Crush/Dating, scale Bullying reporting by governance/school tier, and handle futoko resolution.
	if hasPC {
		switch st.ID {
		case "v217_teen_first_crush", "v217_adolescent_dating":
			if choiceID != "keep_it_secret" {
				modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
					ID: fmt.Sprintf("teen_crush_%d", ws.Clock.Tick), Kind: modern.AnchorKindChildhood,
					Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID,
					Tag: "teen_first_crush", Weight: 2,
				})
				pcDirty = true
			}
		case "v217_schoolyard_bullying", "v217_cyberbullying_groupchat":
			rol := 0.65
			if ctyEnt := ws.Entities.Get(pc.ResidenceCountryID); ctyEnt != nil {
				if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](ctyEnt, e.Components, modern.CompCountry); okC && cc.RuleOfLaw > 0 {
					rol = cc.RuleOfLaw
				}
			}
			odds := modern.BullyingResolutionOdds(choiceID, rol, pc.ChildSchoolPlan, pc.Innate.Normalized().Charisma)
			if ws.RNG.Float64() < odds {
				actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
			} else {
				actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)
			}
		case "v217_futoko_school_refusal":
			pc.FutokoActive = false
			pcDirty = true
		}
	}
	if hasPC && st.OneShot && !slices.Contains(pc.FiredOneShotStorylets, st.ID) {
		pc.FiredOneShotStorylets = append(pc.FiredOneShotStorylets, st.ID)
		pcDirty = true
	}
	if hasPC && chosen.GrantTrait != "" && !modern.HasTrait(pc.Traits, chosen.GrantTrait) {
		if chance := chosen.EffectiveTraitGrantChance(); chance > 0 && ws.RNG.Float64() < chance {
			updated := modern.AddPersonalityTrait(pc.Traits, chosen.GrantTrait, 4)
			if modern.HasTrait(updated, chosen.GrantTrait) {
				pc.Traits = updated
				pcDirty = true
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.trait_gained", map[string]kernel.ParamValue{
					"Trait": kernel.RefParam(kernel.NewTextRef("modern.trait."+chosen.GrantTrait, nil)),
				}), nil)
			}
		}
	}
	if hasPC && chosen.ComplianceRiskDelta != 0 {
		pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+chosen.ComplianceRiskDelta, 0, 100)
		pcDirty = true
	}
	if chosen.FocusMode != "" {
		ws.Focus = kernel.FocusMode(chosen.FocusMode)
	}
	if hasPC && chosen.SetChronicBurnout && !pc.ChronicBurnout {
		pc.ChronicBurnout = true
		pcDirty = true
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:       fmt.Sprintf("burnout_debuff:%d", actor.ID),
			EntityID: actor.ID,
			Stat:     "modern:stat:efficiency",
			Op:       kernel.ModAdd,
			Value:    -0.25,
			Source:   kernel.NewTextRef("modern.cause.bandwidth_overload", nil),
		})
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.burnout", nil), nil)
	}
	if hasPC && chosen.HealthNeglectMonths > 0 {
		until := ws.Clock.Tick + kernel.Tick(chosen.HealthNeglectMonths)
		if until > pc.HealthNeglectUntilTick {
			pc.HealthNeglectUntilTick = until
			pcDirty = true
		}
	}
	if hasPC && chosen.SuspendCredTag != "" && chosen.SuspendCredMonths > 0 {
		if pc.SuspendedCredUntil == nil {
			pc.SuspendedCredUntil = make(map[string]kernel.Tick)
		}
		until := ws.Clock.Tick + kernel.Tick(chosen.SuspendCredMonths)
		if until > pc.SuspendedCredUntil[chosen.SuspendCredTag] {
			pc.SuspendedCredUntil[chosen.SuspendCredTag] = until
			pcDirty = true
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chronicle.credential_suspended", map[string]kernel.ParamValue{
				"Tag":    kernel.StrParam(chosen.SuspendCredTag),
				"Months": kernel.IntParam(int64(chosen.SuspendCredMonths)),
			}), nil)
		}
	}
	if hasPC && chosen.RevokeCredTag != "" {
		if pc.RevokedCredTags == nil {
			pc.RevokedCredTags = make(map[string]bool)
		}
		if !pc.RevokedCredTags[chosen.RevokeCredTag] {
			pc.RevokedCredTags[chosen.RevokeCredTag] = true
			pcDirty = true
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chronicle.credential_revoked", map[string]kernel.ParamValue{
				"Tag": kernel.StrParam(chosen.RevokeCredTag),
			}), nil)
		}
	}
	if chosen.StripCareer {
		if carS, okS, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okS && carS.EmployerID != 0 {
			for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy) {
				ws.Graph.Remove(edge.ID)
			}
			carS.EmployerID = 0
			carS.MonthlySalary = 0
			carS.BaseMonthlySalary = 0
			carS.BandwidthCost = 0
			_ = kernel.SetComponent(actor, e.Components, modern.CompCareer, carS)
		}
	}
	if hasPC && chosen.DiscoverAptitudeAxis != "" {
		var newState string
		var adv bool
		pc.AptitudeDiscovery, newState, adv = modern.AdvanceAptitudeDiscovery(pc.AptitudeDiscovery, chosen.DiscoverAptitudeAxis)
		if adv {
			pcDirty = true
			lat := modern.EffectiveLatentAptitudes(pc, ws.Seed, actor.ID)
			if clueKey := modern.AptitudeClueLocaleKey(chosen.DiscoverAptitudeAxis, lat.Axis(chosen.DiscoverAptitudeAxis), newState); clueKey != "" {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chronicle.aptitude_clue", map[string]kernel.ParamValue{
					"Clue": kernel.RefParam(kernel.NewTextRef(clueKey, nil)),
				}), nil)
			}
		}
	}
	if pcDirty {
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
	}
	if hasPC && chosen.SpawnFriend {
		spawnStoryletFriend(ctx, ws, actor, pc)
	}
	e.applyYouthStoryletHabitEffects(ctx, storyletID, choiceID)
	if env, hasCmd, shouldRun := e.desireChoiceCommand(ws, chosen); hasCmd && shouldRun {
		if h, ok := e.handlers[env.Type]; ok && h != nil {
			if plan, err := h.Plan(ws, env.Payload); err == nil {
				_ = h.Execute(ctx, plan)
			}
		}
	}

	if chosen.CashDeltaUSD != 0 && hasPC {
		if countryEnt := ws.Entities.Get(pc.ResidenceCountryID); countryEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry); hasCC && cc.HouseholdPoolID != 0 {
				fx := ws.Ledger.FXRates[cc.Currency]
				if fx <= 0 {
					fx = 1.0
				}
				absUSD := chosen.CashDeltaUSD
				if absUSD < 0 {
					absUSD = -absUSD
					if disc := e.medicalStoryletDiscount(ws, actor, st); disc > 0 {
						absUSD = applyPercentDiscountAmount(absUSD, disc)
					}
				}
				absUSD = e.scaleStoryletUSDByPPP(ws, pc, st, chosen, absUSD)
				localAmt := modern.ScaleUSDReal2026ToLocal(absUSD, modern.USCPIIndex(ws, e.Components), fx)
				if chosen.CashDeltaUSD > 0 && localAmt > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, localAmt, "storylet:choice", true)
				} else if localAmt > 0 {
					_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, localAmt, 1_000_000_000, "storylet:choice_cost")
				}
			}
		}
	}
	if chosen.CashDeltaWageMult != 0 && hasPC {
		if localAmt, ccy, poolID, isGain := e.storyletWageDeltaLocal(ws, actor, pc, st, chosen); localAmt > 0 && poolID != 0 {
			if isGain {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, poolID, actor.ID, ccy, localAmt, "storylet:choice", true)
			} else {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, localAmt, 1_000_000_000, "storylet:choice_cost")
			}
		}
	}
	e.applyStoryletExtendedHooks(ctx, actor, chosen)
}

// storyletWageDeltaLocal computes the local-currency settlement for CashDeltaWageMult scaled by
// the residence city's MedianFormalWage (v2.4.0 Mod SDK F5).
func (e *Engine) storyletWageDeltaLocal(
	ws *kernel.WorldState,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	st modern.StoryletDef,
	chosen *modern.StoryletChoiceDef,
) (kernel.Amount, kernel.ResourceID, kernel.EntityID, bool) {
	if ws == nil || chosen == nil || chosen.CashDeltaWageMult == 0 {
		return 0, "", 0, false
	}
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if countryEnt == nil {
		return 0, "", 0, false
	}
	cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry)
	if !hasCC || cc.HouseholdPoolID == 0 {
		return 0, "", 0, false
	}
	var baseWage kernel.Amount
	if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
		if city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); okCi && city.MedianFormalWage > 0 {
			baseWage = city.MedianFormalWage
		}
	}
	if baseWage <= 0 {
		fx := ws.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		baseWage = modern.ScaleUSDReal2026ToLocal(300_000, modern.USCPIIndex(ws, e.Components), fx)
	}
	bps := int64(math.Round(math.Abs(chosen.CashDeltaWageMult) * 10_000))
	localAmt, err := kernel.MulDiv(baseWage, bps, 10_000)
	if err != nil || localAmt <= 0 {
		return 0, cc.Currency, cc.HouseholdPoolID, chosen.CashDeltaWageMult > 0
	}
	isGain := chosen.CashDeltaWageMult > 0
	if !isGain {
		if disc := e.medicalStoryletDiscount(ws, actor, st); disc > 0 {
			localAmt = applyPercentDiscountAmount(localAmt, disc)
		}
	}
	return localAmt, cc.Currency, cc.HouseholdPoolID, isGain
}

// scaleStoryletUSDByPPP scales domestic storylet USD cash amounts by local purchasing power
// (clamp(cityMedianWageUSD/5000, 0.12, 1.50), v2.2.0 B9), while preserving international USD pricing
// for travel, migration, and explicitly RawUSD choices.
func (e *Engine) scaleStoryletUSDByPPP(ws *kernel.WorldState, pc modern.PersonComponent, st modern.StoryletDef, chosen *modern.StoryletChoiceDef, amtUSD kernel.Amount) kernel.Amount {
	if ws == nil || amtUSD <= 0 || st.Category == "travel" || st.Category == "migration" || (chosen != nil && chosen.RawUSD) {
		return amtUSD
	}
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return amtUSD
	}
	city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)
	cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry)
	if !okCi || !okCC || city.MedianFormalWage <= 0 {
		return amtUSD
	}
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	cityMedUSD := float64(city.MedianFormalWage) / fx / 100.0
	pppMult := clampFloat(cityMedUSD/5000.0, 0.12, 1.50)
	bps := int64(pppMult*10_000 + 0.5)
	if scaled, err := kernel.MulDiv(amtUSD, bps, 10_000); err == nil && scaled > 0 {
		return scaled
	}
	return amtUSD
}

func (e *Engine) desireChoiceCommand(state *kernel.WorldState, chosen *modern.StoryletChoiceDef) (kernel.CommandEnvelope, bool, bool) {
	if state == nil || chosen == nil {
		return kernel.CommandEnvelope{}, false, false
	}
	var cmdType string
	var payload any
	switch {
	case chosen.AdoptPetSpecies != "":
		cmdType = CmdAdoptPet
		payload = AdoptPetPayload{Species: chosen.AdoptPetSpecies}
	case chosen.StartHobbyDiscipline != "":
		cmdType = CmdStartHobby
		payload = StartHobbyPayload{Discipline: chosen.StartHobbyDiscipline}
	case chosen.ActivateDatingApp:
		actor := state.Entities.Get(state.ActiveActorID)
		if actor != nil {
			if soc, ok, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial); ok && soc.DatingProfile.Active {
				return kernel.CommandEnvelope{}, true, false
			}
		}
		cmdType = CmdManageDatingProfile
		payload = ManageDatingProfilePayload{Action: "toggle"}
	case chosen.UpgradeHousingRentTier != "":
		cmdType = CmdChangeHousing
		payload = ChangeHousingPayload{Mode: modern.HousingRent, Tier: chosen.UpgradeHousingRentTier}
	case chosen.EnrollSubscriptionID != "":
		cmdType = CmdBuyItem
		payload = BuyItemPayload{ItemDefID: chosen.EnrollSubscriptionID}
	case chosen.BuyItemDefID != "":
		cmdType = CmdBuyItem
		payload = BuyItemPayload{ItemDefID: chosen.BuyItemDefID}
	default:
		return kernel.CommandEnvelope{}, false, false
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return kernel.CommandEnvelope{}, true, false
	}
	return kernel.CommandEnvelope{Type: cmdType, Payload: raw}, true, true
}

func (e *Engine) resolveUniCrossroadsChoice(ctx *kernel.TickContext, storyletID, choiceID string) {
	ws := ctx.State
	if ws == nil || ws.ActiveActorID == 0 {
		return
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	switch choiceID {
	case "open_uni_modal":
		addSoftCapStatDelta(actor, pc, true, "core:stat:education", 1.0)
		pc.PendingOpenEduModal = true
		ctx.RecordChronicle("education", kernel.NewTextRef("modern.chronicle.uni_crossroads_apply", nil), nil)
	case "seek_scholarship_bridge":
		pct := 0.35
		if pc.FamilyWealthClass == modern.FamilyClassExtremePoverty || pc.FamilyWealthClass == modern.FamilyClassWorkingClass {
			pct = 0.60
		}
		if pct > pc.ScholarshipVoucherPct || ws.Clock.Tick > pc.ScholarshipVoucherExpires {
			pc.ScholarshipVoucherPct = pct
			pc.ScholarshipVoucherExpires = ws.Clock.Tick + 12
		}
		pc.PendingOpenEduModal = true
		addSoftCapStatDelta(actor, pc, true, "core:stat:education", 1.5)
		ctx.RecordChronicle("education", kernel.NewTextRef("modern.chronicle.uni_crossroads_scholarship", map[string]kernel.ParamValue{
			"Pct": kernel.IntParam(int64(pct * 100)),
		}), nil)
	default: // enter_workforce
		pc.JobSearchActive = true
		pc.NotSeekingJob = false
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2.0, 0, 100)
		addSoftCapStatDelta(actor, pc, true, "core:stat:reputation", 1.0)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chronicle.uni_crossroads_work", nil), nil)
	}
	_ = storyletID
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

// ConsumePendingOpenEduModal atomically clears and returns whether a university crossroads choice
// requested launching the interactive [U] EducationModal on the client UI.
func (e *Engine) ConsumePendingOpenEduModal() bool {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return false
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil || !actor.Alive {
		return false
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok || !pc.PendingOpenEduModal {
		return false
	}
	pc.PendingOpenEduModal = false
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
	return true
}
