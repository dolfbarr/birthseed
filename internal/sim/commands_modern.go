package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
	"birthseed/internal/systems/legal"
)

// Modern domain two-phase command names.
const (
	CmdBuyAsset           = "buy_asset"
	CmdSellAsset          = "sell_asset"
	CmdSellAllAssets      = "modern:sell_all_assets"
	CmdBuyBond            = "buy_bond"
	CmdSellBond           = "sell_bond"
	CmdBuyItem            = "buy_item"
	CmdSellItem           = "sell_item"
	CmdCancelSubscription = "cancel_subscription"
	CmdSetLifestyle       = "set_lifestyle"
	CmdApplyJob           = "apply_job"
	CmdRelocate           = "relocate"
	CmdAcceptOpportunity  = "accept_opportunity"
	CmdPinOpportunity     = "pin_opportunity"
	CmdTakeMortgage       = "take_mortgage"
	CmdNegotiateCOLARaise = "negotiate_cola_raise"
	CmdManageUnion        = "manage_union"
)

func (e *Engine) registerModernCommands() {
	e.RegisterCommand(CmdBuyAsset, &buyAssetHandler{eng: e})
	e.RegisterCommand(CmdSellAsset, &sellAssetHandler{eng: e})
	e.RegisterCommand(CmdSellAllAssets, &sellAllAssetsHandler{eng: e})
	e.RegisterCommand(CmdBuyBond, &buyBondHandler{eng: e})
	e.RegisterCommand(CmdSellBond, &sellBondHandler{eng: e})
	e.RegisterCommand(CmdOpenCD, &openCDHandler{eng: e})
	e.RegisterCommand(CmdRedeemCD, &redeemCDHandler{eng: e})
	e.RegisterCommand(CmdBuyItem, &buyItemHandler{eng: e})
	e.RegisterCommand(CmdSellItem, &sellItemHandler{eng: e})
	e.RegisterCommand(CmdCancelSubscription, &cancelSubscriptionHandler{eng: e})
	e.RegisterCommand(CmdSetLifestyle, &setLifestyleHandler{eng: e})
	e.RegisterCommand(CmdApplyJob, &applyJobHandler{eng: e})
	e.RegisterCommand(CmdRelocate, &relocateHandler{eng: e})
	e.RegisterCommand(CmdAcceptOpportunity, &acceptOpportunityHandler{eng: e})
	e.RegisterCommand(CmdPinOpportunity, &pinOpportunityHandler{eng: e})
	e.RegisterCommand(CmdTakeMortgage, &takeMortgageHandler{eng: e})
	e.RegisterCommand(CmdNegotiateCOLARaise, &negotiateCOLARaiseHandler{eng: e})
	e.RegisterCommand(CmdManageUnion, &manageUnionHandler{eng: e})
	e.RegisterCommand(CmdRetire, &retireHandler{eng: e})
	e.RegisterCommand(CmdResignJob, &resignJobHandler{eng: e})
	e.RegisterCommand(CmdToggleSideHustle, &toggleSideHustleHandler{eng: e})
}

func (e *Engine) applyStoryletChoiceWithInterrupt(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	storyletID := intr.StoryletID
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
				localAmt := modern.ScaleUSDReal2026ToLocal(absUSD, modern.USCPIIndex(ws, e.Components), fx)
				if chosen.CashDeltaUSD > 0 && localAmt > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, localAmt, "storylet:choice", true)
				} else if localAmt > 0 {
					_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, localAmt, 1_000_000_000, "storylet:choice_cost")
				}
			}
		}
	}
	e.applyStoryletExtendedHooks(ctx, actor, chosen)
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

func (e *Engine) itemAggregateEffects(state *kernel.WorldState, actorID kernel.EntityID) modern.ItemAggregateEffects {
	if e == nil || state == nil || state.Entities == nil {
		return modern.ItemAggregateEffects{}
	}
	actor := state.Entities.Get(actorID)
	if actor == nil {
		return modern.ItemAggregateEffects{}
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	var pcPtr *modern.PersonComponent
	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	var carPtr *modern.CareerComponent
	if okPC {
		pcPtr = &pc
		if cEnt := state.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
				cityPtr = &ci
			}
		}
		if ctEnt := state.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC {
				ccPtr = &cc
			}
		}
	}
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		carPtr = &car
	}
	return modern.AggregateActorItemEffects(state, e.Components, e.Bundle, actorID, cityPtr, ccPtr, pcPtr, carPtr)
}

func (e *Engine) medicalStoryletDiscount(state *kernel.WorldState, actor *kernel.Entity, st modern.StoryletDef) float64 {
	if actor == nil {
		return 0
	}
	if st.Category != "health" && st.ID != "health_scare" && st.ID != "burnout_warning" && st.ID != "stress_overwork_crisis" {
		return 0
	}
	return e.itemAggregateEffects(state, actor.ID).MedicalCostDiscount
}

func applyPercentDiscountAmount(amt kernel.Amount, disc float64) kernel.Amount {
	if amt <= 0 || disc <= 0 {
		return amt
	}
	if disc > 0.85 {
		disc = 0.85
	}
	keepBps := int64(math.Round((1.0 - disc) * 10_000))
	if scaled, err := kernel.MulDiv(amt, keepBps, 10_000); err == nil && scaled > 0 {
		return scaled
	}
	return amt
}

func (e *Engine) reconcileOwnedItemsOnLoad(simVersion string) {
	if e == nil || e.State == nil || e.State.Entities == nil || !kernel.SemVerLess(simVersion, "0.10.5") {
		return
	}
	ws := e.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		actor := ws.Entities.Get(pid)
		if actor == nil || !actor.Alive {
			continue
		}
		pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
		if !hasPC {
			continue
		}
		var city modern.CityComponent
		var cc modern.CountryComponent
		var cityPtr *modern.CityComponent
		var ccPtr *modern.CountryComponent
		var carPtr *modern.CareerComponent
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
				city = ci
				cityPtr = &city
			}
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if ctry, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC {
				cc = ctry
				ccPtr = &cc
			}
		}
		if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
			carPtr = &car
		}
		nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, pid)

		hasRetainerItem := false
		for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.To)
			if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
				continue
			}
			ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, e.Components, modern.CompItem)
			if !okIC {
				continue
			}
			if ic.DefID == "tax_legal_retainer" {
				hasRetainerItem = true
			}
			def, hasDef := kernel.ItemDef{}, false
			if e.Bundle != nil {
				def, hasDef = e.Bundle.ItemDef(ic.DefID)
			}
			changed := false
			if ic.AcquiredTick == 0 && itEnt.CreatedAt > 0 {
				ic.AcquiredTick = itEnt.CreatedAt
				changed = true
			}
			if hasDef {
				surface := string(def.EffectiveSurface())
				if ic.Surface == "" {
					ic.Surface = surface
					if surface == string(kernel.SurfaceSubscription) {
						ic.SubscriptionActive = true
						ic.SubscribedMonths = 1
					}
					changed = true
				}
				if ic.Slot == "" && def.Slot != "" {
					ic.Slot = def.Slot
					changed = true
				}
				if ic.DepreciationPerMonth == 0 && def.DepreciationPerMonth > 0 {
					ic.DepreciationPerMonth = def.DepreciationPerMonth
					changed = true
				}
				if ic.AppreciationPerMonth == 0 && def.AppreciationPerMonth > 0 {
					ic.AppreciationPerMonth = def.AppreciationPerMonth
					changed = true
				}
				if ic.Surface == string(kernel.SurfaceSubscription) && ccPtr != nil {
					_, upLoc := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
					if upLoc > 0 {
						ic.PurchasePrice = 0
						ic.UpkeepMonthly = upLoc
						ic.Currency = ccPtr.Currency
						ic.Liquidity = 0
						changed = true
					}
				}
				tag := fmt.Sprintf("item:%d", itEnt.ID)
				ws.Modifiers.RemoveBySourceTag(tag)
				if ic.IsActivePaid() {
					for i, m := range def.GrantedModifiers {
						_ = ws.Modifiers.Add(kernel.Modifier{
							ID:        fmt.Sprintf("%s:%d", tag, i),
							EntityID:  pid,
							Stat:      m.Stat,
							Op:        m.Op,
							Value:     m.Value,
							Source:    kernel.NewTextRef(def.NameKey, nil),
							SourceTag: tag,
						})
					}
				}
			}
			if changed {
				_ = kernel.SetComponent(itEnt, e.Components, modern.CompItem, ic)
			}
		}

		legacyContractActive := false
		if ws.Contracts != nil {
			contractsChanged := false
			for _, c := range ws.Contracts.ActiveOutflows() {
				if c.Payer == pid && c.Kind == "tax_retainer" {
					legacyContractActive = true
					c.Active = false
					contractsChanged = true
				}
			}
			if contractsChanged {
				ws.Contracts.RebuildIndexes()
			}
		}
		if (pc.TaxRetainerActive || legacyContractActive) && !hasRetainerItem && ccPtr != nil {
			upkeepLoc := kernel.Amount(32_000)
			if e.Bundle != nil {
				if retDef, okDef := e.Bundle.ItemDef("tax_legal_retainer"); okDef {
					if _, u := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, retDef, nwUSD); u > 0 {
						upkeepLoc = u
					}
				}
			}
			retEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindItem,
				DefID:     "tax_legal_retainer",
				NameRef:   kernel.NewTextRef("modern.item.tax_legal_retainer", nil),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			_ = kernel.SetComponent(retEnt, e.Components, modern.CompItem, modern.ItemComponent{
				DefID:              "tax_legal_retainer",
				Surface:            string(kernel.SurfaceSubscription),
				Slot:               "legal_retainer",
				Currency:           ccPtr.Currency,
				PurchasePrice:      0,
				UpkeepMonthly:      upkeepLoc,
				Liquidity:          0,
				AcquiredTick:       ws.Clock.Tick,
				JurisdictionISO3:   ccPtr.ISO3,
				SubscriptionActive: true,
				SubscribedMonths:   1,
			})
			ws.Graph.Add(kernel.Relation{From: pid, To: retEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
			pc.TaxRetainerActive = true
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		}

		if e.Bundle != nil {
			modern.RebuildActorItemTags(ws, e.Components, e.Bundle, actor)
		}
	}
}

func addSoftCapStatDelta(actor *kernel.Entity, pc modern.PersonComponent, hasPC bool, statID kernel.StatID, baseDelta float64) {
	if actor == nil || baseDelta == 0 {
		return
	}
	effDelta := baseDelta
	if hasPC && baseDelta > 0 {
		switch statID {
		case "core:stat:education":
			effDelta = modern.ApplySoftCapGain(
				actor.BaseStats[statID],
				baseDelta,
				modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
				modern.SoftCapFor(pc.Innate.Normalized().Intellect),
			)
		case "core:stat:reputation":
			effDelta = modern.ApplySoftCapGain(
				actor.BaseStats[statID],
				baseDelta,
				modern.SocialRateMult(pc.Innate, pc.CongenitalTraits),
				modern.SoftCapFor(pc.Innate.Normalized().Charisma),
			)
		}
	}
	lo, hi := 0.0, 100.0
	if statID == "core:stat:reputation" {
		lo, hi = -100.0, 100.0
	}
	actor.BaseStats[statID] = clampFloat(actor.BaseStats[statID]+effDelta, lo, hi)
}

func spawnStoryletFriend(ctx *kernel.TickContext, ws *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent) {
	var firstFriendEdgeID kernel.RelationID
	livingFriends := 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelFriend) {
		if other := ws.Entities.Get(edge.OtherEnd(actor.ID)); other != nil && other.Alive {
			livingFriends++
			if firstFriendEdgeID == 0 {
				firstFriendEdgeID = edge.ID
			}
		}
	}
	if livingFriends >= 8 {
		if rel := ws.Graph.Get(firstFriendEdgeID); rel != nil {
			rel.Strength = clampFloat(rel.Strength+10, 0, 100)
		}
		return
	}
	iso := "USA"
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC && cc.ISO3 != "" {
			iso = cc.ISO3
		}
	}
	fRNG := kernel.SplitRNG(ws.Seed, "storylet_friend", actor.ID, ws.Clock.Tick)
	ident := statsdb.GenerateIdentity(fRNG, iso)
	friendAge := pc.AgeYears + fRNG.IntN(9) - 4
	if friendAge < 18 {
		friendAge = 18
	}
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	traitPool := [][]string{{"loyal"}, {"curious"}, {"gregarious"}, {"empathetic"}, {"diligent"}}
	friend := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: fmt.Sprintf("modern:friend:story_%d", ws.Clock.Tick),
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       88,
			"core:stat:stress":       12,
			"core:stat:education":    clampFloat(actor.BaseStats["core:stat:education"], 25, 75),
			"core:stat:credit_score": 660,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(friend, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:            ident.FullNameEN,
		FullNameRU:            ident.FullNameRU,
		NationalityEN:         ident.NationalityEN,
		NationalityRU:         ident.NationalityRU,
		BirthCityID:           pc.ResidenceCityID,
		BirthTick:             ws.Clock.Tick - kernel.Tick(friendAge*int(tpy)),
		AgeYears:              friendAge,
		CitizenshipCountryID:  pc.ResidenceCountryID,
		ResidenceCountryID:    pc.ResidenceCountryID,
		ResidenceCityID:       pc.ResidenceCityID,
		TaxResidencyCountryID: pc.ResidenceCountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		Traits:                traitPool[fRNG.IntN(len(traitPool))],
	})
	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        friend.ID,
		Kind:      kernel.RelFriend,
		Strength:  58 + float64(fRNG.IntN(12)),
		CreatedAt: ws.Clock.Tick,
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.new_friend", map[string]kernel.ParamValue{
		"Context": kernel.RefParam(kernel.NewTextRef("modern.friend_ctx.community", nil)),
		"Target":  kernel.EntityParam(friend.ID),
	}), nil)
}

func (e *Engine) activeActorContext(ws *kernel.WorldState) (*kernel.Entity, modern.PersonComponent, modern.CityComponent, modern.CountryComponent, error) {
	if ws.ActiveActorID == 0 {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: no active character", ErrInvalidCommand)
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if err != nil || !ok {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: invalid residence geo", ErrInvalidCommand)
	}
	city, ok1, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)
	cc, ok2, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry)
	if !ok1 || !ok2 {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: missing city/country component", ErrInvalidCommand)
	}
	return actor, pc, city, cc, nil
}

// --- 1. BuyAsset (supports whole Qty or fractional Millis where 1000 == 1.000 share) ---

type BuyAssetPayload struct {
	MarketID kernel.EntityID `json:"market_id"`
	Qty      int64           `json:"qty"`
	Millis   int64           `json:"millis,omitempty"` // optional fractional share units (1000 = 1 share)
}

type buyAssetPlan struct {
	ActorID  kernel.EntityID
	MarketID kernel.EntityID
	Millis   int64
	Cost     kernel.Amount
	Currency kernel.ResourceID
	ResCcy   kernel.ResourceID
	DepthUSD kernel.Amount
	FlowUSD  kernel.Amount
}

type buyAssetHandler struct{ eng *Engine }

func (h *buyAssetHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p BuyAssetPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, _, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	millis := p.Millis
	if millis <= 0 {
		millis = p.Qty * 1000
	}
	if millis <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: share quantity must be > 0", ErrInvalidCommand)
	}
	mEnt := state.Entities.Get(p.MarketID)
	if mEnt == nil || !mEnt.Alive || mEnt.Kind != kernel.KindMarket {
		return ActionPlan{}, fmt.Errorf("%w: unknown market %d", ErrInvalidCommand, p.MarketID)
	}
	mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
	if !ok || mc.Price <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: invalid market component", ErrInvalidCommand)
	}
	baseCost, err := kernel.MulDiv(mc.Price, millis, 1000)
	if err != nil || baseCost <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: order value below minimum unit", ErrInvalidCommand)
	}
	fx := state.Ledger.FXRates[mc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	flowUSD := kernel.Amount(math.Round(float64(baseCost) / fx))
	depth := mc.MarketDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	// Quadratic slippage based on cumulative tick order flow vs market depth.
	cumFlow := float64(mc.TickSignedFlowUSD+flowUSD) / float64(depth)
	slipBps := int64(math.Round((1.0 + math.Min(0.05*cumFlow*cumFlow, 0.25)) * 10_000))
	totalCost, err := kernel.MulDiv(baseCost, slipBps, 10_000)
	if err != nil {
		return ActionPlan{}, err
	}
	if !canAffordWithAutoFX(state, actor.ID, mc.Currency, cc.Currency, totalCost) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalCost,
			RequiredCcy:   mc.Currency,
			Detail:        "insufficient funds for equity purchase",
		}
	}

	balBefore := state.Ledger.Balance(actor.ID, mc.Currency)
	return ActionPlan{
		CommandType: CmdBuyAsset,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(mc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, mc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-totalCost, mc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(totalCost, mc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.shares", nil),
				Before: "0",
				After:  fmt.Sprintf("%.3f", float64(millis)/1000.0),
				Delta:  fmt.Sprintf("+%.3f", float64(millis)/1000.0),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: buyAssetPlan{
			ActorID:  actor.ID,
			MarketID: mEnt.ID,
			Millis:   millis,
			Cost:     totalCost,
			Currency: mc.Currency,
			ResCcy:   cc.Currency,
			DepthUSD: city.MonthlyDepthUSD,
			FlowUSD:  flowUSD,
		},
	}, nil
}

func (h *buyAssetHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(buyAssetPlan)
	if !ok {
		return fmt.Errorf("%w: invalid buy_asset plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, h.eng.CapPoolID, p.Currency, p.ResCcy, p.Cost, depth, "market:buy"); err != nil {
		return err
	}
	mEnt := ws.Entities.Get(p.MarketID)
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
	mc.TickSignedFlowUSD += p.FlowUSD
	if err := kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc); err != nil {
		return err
	}

	existing := ws.Graph.FindBetween(p.ActorID, p.MarketID, kernel.RelOwns)
	if len(existing) > 0 {
		rel := ws.Graph.Get(existing[0])
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		prevMillis := rel.Meta["qty_millis"]
		if prevMillis <= 0 {
			prevMillis = rel.Meta["qty"] * 1000
		}
		prevAcq := rel.Meta["acquired_tick"]
		if prevAcq <= 0 && prevMillis > 0 {
			prevAcq = float64(rel.CreatedAt)
		}
		nextMillis := prevMillis + float64(p.Millis)
		if nextMillis > 0 {
			rel.Meta["acquired_tick"] = (prevAcq*prevMillis + float64(ws.Clock.Tick)*float64(p.Millis)) / nextMillis
		}
		rel.Meta["qty_millis"] = nextMillis
		rel.Meta["qty"] = math.Floor(nextMillis / 1000.0)
		rel.Meta["cost_basis"] += float64(p.Cost)
	} else {
		ws.Graph.Add(kernel.Relation{
			From: p.ActorID,
			To:   p.MarketID,
			Kind: kernel.RelOwns,
			Meta: map[string]float64{
				"qty_millis":    float64(p.Millis),
				"qty":           math.Floor(float64(p.Millis) / 1000.0),
				"cost_basis":    float64(p.Cost),
				"acquired_tick": float64(ws.Clock.Tick),
			},
			CreatedAt: ws.Clock.Tick,
		})
	}
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.equity_trade", map[string]kernel.ParamValue{
		"Market": kernel.EntityParam(p.MarketID),
		"Qty":    kernel.StrParam(fmt.Sprintf("+%.2f", float64(p.Millis)/1000.0)),
	}), nil)
	return nil
}

// --- 2. SellAsset (with Capital Gains Tax withholding to tax-residency Treasury) ---

type SellAssetPayload struct {
	MarketID kernel.EntityID `json:"market_id"`
	Qty      int64           `json:"qty"`
	Millis   int64           `json:"millis,omitempty"`
}

type sellAssetPlan struct {
	ActorID            kernel.EntityID
	MarketID           kernel.EntityID
	RelID              kernel.RelationID
	Millis             int64
	PrevMillis         int64
	GrossProceeds      kernel.Amount
	FlowUSD            kernel.Amount
	CapGainsTax        kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	Currency           kernel.ResourceID
	TreasuryID         kernel.EntityID
	USTreasuryID       kernel.EntityID
}

type sellAssetHandler struct{ eng *Engine }

func (h *sellAssetHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellAssetPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	millis := p.Millis
	if millis <= 0 {
		millis = p.Qty * 1000
	}
	if millis <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: sell quantity must be > 0", ErrInvalidCommand)
	}
	rels := state.Graph.FindBetween(actor.ID, p.MarketID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: no holdings in market %d", ErrInvalidCommand, p.MarketID)
	}
	rel := state.Graph.Get(rels[0])
	ownedMillis := int64(math.Round(rel.Meta["qty_millis"]))
	if ownedMillis <= 0 {
		ownedMillis = int64(math.Round(rel.Meta["qty"])) * 1000
	}
	if millis > ownedMillis {
		return ActionPlan{}, fmt.Errorf("%w: cannot sell %d millis (owned %d)", ErrInvalidCommand, millis, ownedMillis)
	}
	mEnt := state.Entities.Get(p.MarketID)
	mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid market", ErrInvalidCommand)
	}
	if mc.IsCompanyListing && mc.FounderID == actor.ID && state.Clock.Tick < mc.FounderLockupUntil {
		left := int(mc.FounderLockupUntil - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: left,
			PrereqTextEN:   fmt.Sprintf("IPO lockup (%dm left)", left),
			PrereqTextRU:   fmt.Sprintf("IPO локап (%d мес.)", left),
			Detail:         "ipo_lockup",
		}
	}
	gross, err := kernel.MulDiv(mc.Price, millis, 1000)
	if err != nil || gross <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: proceeds too small", ErrInvalidCommand)
	}
	if err := checkSBLOCCollateralSellGuard(state, h.eng.Components, actor.ID, gross, mc.Currency); err != nil {
		return ActionPlan{}, err
	}

	// Capital gains tax on realized profit honoring tax-residency EqCGTExemptMonths holding exemptions + US CBT FTC residual.
	var capTax, hostCapTax, usResidual kernel.Amount
	var treasuryID, usTreasuryID kernel.EntityID
	costBasisPortion := kernel.Amount(math.Round(rel.Meta["cost_basis"] * (float64(millis) / float64(ownedMillis))))
	if gross > costBasisPortion {
		gain := gross - costBasisPortion
		acqTick := rel.Meta["acquired_tick"]
		if acqTick <= 0 {
			acqTick = float64(rel.CreatedAt)
		}
		heldMonths := max(int(state.Clock.Tick)-int(math.Round(acqTick)), 0)
		hostCapTax, treasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplitWithHolding(state, h.eng.Components, pc, mc.CountryID, gain, heldMonths, false)
		capTax = hostCapTax + usResidual
		if capTax > gross {
			capTax = gross
			hostCapTax = min(hostCapTax, capTax)
			usResidual = capTax - hostCapTax
		}
	}

	fxSell := state.Ledger.FXRates[mc.Currency]
	if fxSell <= 0 {
		fxSell = 1.0
	}
	flowUSD := kernel.Amount(math.Round(float64(gross) / fxSell))

	net := gross - capTax
	balBefore := state.Ledger.Balance(actor.ID, mc.Currency)
	return ActionPlan{
		CommandType: CmdSellAsset,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(mc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, mc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore+net, mc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(net, mc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sellAssetPlan{
			ActorID:            actor.ID,
			MarketID:           p.MarketID,
			RelID:              rels[0],
			Millis:             millis,
			PrevMillis:         ownedMillis,
			GrossProceeds:      gross,
			FlowUSD:            flowUSD,
			CapGainsTax:        capTax,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			Currency:           mc.Currency,
			TreasuryID:         treasuryID,
			USTreasuryID:       usTreasuryID,
		},
	}, nil
}

func (h *sellAssetHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellAssetPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_asset plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, p.ActorID, p.Currency, p.GrossProceeds, "market:sell", true); err != nil {
		return err
	}
	if p.HostCapGainsTax > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.HostCapGainsTax, "tax:cap_gains", false); err != nil {
			return err
		}
	}
	if p.USCapGainsResidual > 0 && p.USTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USTreasuryID, p.Currency, p.USCapGainsResidual, "tax:us_cbt_cap_gains", false); err != nil {
			return err
		}
	}
	if mEnt := ws.Entities.Get(p.MarketID); mEnt != nil {
		if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket); okM {
			mc.TickSignedFlowUSD -= p.FlowUSD
			if err := kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc); err != nil {
				return err
			}
		}
	}
	rem := p.PrevMillis - p.Millis
	if rem <= 0 {
		ws.Graph.Remove(p.RelID)
	} else {
		rel := ws.Graph.Get(p.RelID)
		ratio := float64(rem) / float64(p.PrevMillis)
		rel.Meta["qty_millis"] = float64(rem)
		rel.Meta["qty"] = math.Floor(float64(rem) / 1000.0)
		rel.Meta["cost_basis"] *= ratio
	}
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.equity_trade", map[string]kernel.ParamValue{
		"Market": kernel.EntityParam(p.MarketID),
		"Qty":    kernel.StrParam(fmt.Sprintf("-%.2f", float64(p.Millis)/1000.0)),
	}), nil)
	return nil
}

// ComputeMaxSellableAssetMillis computes the maximum sellable share millis for actorID in marketID,
// clamping against IPO founder share lockup and active SBLOC 50% LTV collateral floors.
func ComputeMaxSellableAssetMillis(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	marketID kernel.EntityID,
) (maxMillis int64, lockReason string, lockMonths int) {
	if ws == nil || comps == nil || ws.Graph == nil || actorID == 0 || marketID == 0 {
		return 0, "", 0
	}
	rels := ws.Graph.FindBetween(actorID, marketID, kernel.RelOwns)
	if len(rels) == 0 {
		return 0, "", 0
	}
	var ownedMillis int64
	for _, rid := range rels {
		rel := ws.Graph.Get(rid)
		if rel == nil {
			continue
		}
		m := int64(math.Round(rel.Meta["qty_millis"]))
		if m <= 0 {
			m = int64(math.Round(rel.Meta["qty"])) * 1000
		}
		ownedMillis += m
	}
	if ownedMillis <= 0 {
		return 0, "", 0
	}
	mEnt := ws.Entities.Get(marketID)
	if mEnt == nil || !mEnt.Alive || mEnt.Kind != kernel.KindMarket {
		return 0, "", 0
	}
	mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, comps, modern.CompMarket)
	if !ok || mc.Price <= 0 {
		return 0, "", 0
	}
	if mc.IsCompanyListing && mc.FounderID == actorID && ws.Clock.Tick < mc.FounderLockupUntil {
		return 0, "ipo_lockup", int(mc.FounderLockupUntil - ws.Clock.Tick)
	}
	maxMillis = ownedMillis
	for _, lid := range modern.SortedLoanIDsForActor(ws, actorID) {
		lEnt := ws.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, comps, modern.CompLoan)
		if !okL || lc.LoanKind != modern.LoanKindSBLOC || lc.RemainingPrincipal <= 0 {
			continue
		}
		collatLocal, _, _ := modern.ComputeEligibleSBLOCCollateral(ws, comps, actorID, lc.Currency)
		minRequired := kernel.Amount(math.Ceil(float64(lc.RemainingPrincipal) / modern.SBLOCMaxDrawLTV))
		excessLoanCcy := collatLocal - minRequired
		if excessLoanCcy <= 0 {
			return 0, "sbloc_collateral", 0
		}
		excessAssetCcy := modern.ConvertCurrencyFX(ws, excessLoanCcy, lc.Currency, mc.Currency)
		if excessAssetCcy <= 0 {
			return 0, "sbloc_collateral", 0
		}
		allowedMillis, mErr := kernel.MulDiv(excessAssetCcy, 1000, int64(mc.Price))
		if mErr != nil || allowedMillis <= 0 {
			return 0, "sbloc_collateral", 0
		}
		if int64(allowedMillis) < maxMillis {
			maxMillis = int64(allowedMillis)
			lockReason = "sbloc_collateral"
		}
	}
	for steps := 0; steps < 8 && maxMillis > 0; steps++ {
		gross, gErr := kernel.MulDiv(mc.Price, maxMillis, 1000)
		if gErr != nil || gross <= 0 {
			maxMillis = 0
			break
		}
		if err := checkSBLOCCollateralSellGuard(ws, comps, actorID, gross, mc.Currency); err == nil {
			break
		}
		lockReason = "sbloc_collateral"
		maxMillis--
	}
	if maxMillis == 0 && lockReason == "" {
		lockReason = "sbloc_collateral"
	}
	return maxMillis, lockReason, 0
}

// SellAllAssetsPayload liquidates all unlocked equity holdings (optionally restricted to SectorID) above SBLOC floors.
type SellAllAssetsPayload struct {
	SectorID string `json:"sector_id,omitempty"`
}

type sellAllAssetLeg struct {
	MarketID           kernel.EntityID
	RelID              kernel.RelationID
	Millis             int64
	PrevMillis         int64
	GrossProceeds      kernel.Amount
	FlowUSD            kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	Currency           kernel.ResourceID
	TreasuryID         kernel.EntityID
	USTreasuryID       kernel.EntityID
}

type sellAllAssetsPlan struct {
	ActorID kernel.EntityID
	Legs    []sellAllAssetLeg
}

type sellAllAssetsHandler struct{ eng *Engine }

func (h *sellAllAssetsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellAllAssetsPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}

	type sblocHeadroom struct {
		loanID    kernel.EntityID
		currency  kernel.ResourceID
		principal kernel.Amount
		remExcess kernel.Amount
	}
	var sblocs []sblocHeadroom
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		lEnt := state.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan)
		if !okL || lc.LoanKind != modern.LoanKindSBLOC || lc.RemainingPrincipal <= 0 {
			continue
		}
		collatLocal, _, _ := modern.ComputeEligibleSBLOCCollateral(state, h.eng.Components, actor.ID, lc.Currency)
		minRequired := kernel.Amount(math.Ceil(float64(lc.RemainingPrincipal) / modern.SBLOCMaxDrawLTV))
		sblocs = append(sblocs, sblocHeadroom{
			loanID:    lid,
			currency:  lc.Currency,
			principal: lc.RemainingPrincipal,
			remExcess: max(0, collatLocal-minRequired),
		})
	}

	var legs []sellAllAssetLeg
	netByCcy := make(map[kernel.ResourceID]kernel.Amount)
	grossByCcy := make(map[kernel.ResourceID]kernel.Amount)
	taxByCcy := make(map[kernel.ResourceID]kernel.Amount)
	var ipoLockCount, sblocLockCount int
	var maxIPOLeft int

	for _, mid := range state.Entities.ByKind(kernel.KindMarket) {
		mEnt := state.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
		if !okM || mc.Price <= 0 {
			continue
		}
		if p.SectorID != "" && mc.SectorID != p.SectorID {
			continue
		}
		rels := state.Graph.FindBetween(actor.ID, mid, kernel.RelOwns)
		if len(rels) == 0 {
			continue
		}
		rel := state.Graph.Get(rels[0])
		if rel == nil {
			continue
		}
		ownedMillis := int64(math.Round(rel.Meta["qty_millis"]))
		if ownedMillis <= 0 {
			ownedMillis = int64(math.Round(rel.Meta["qty"])) * 1000
		}
		if ownedMillis <= 0 {
			continue
		}
		if mc.IsCompanyListing && mc.FounderID == actor.ID && state.Clock.Tick < mc.FounderLockupUntil {
			ipoLockCount++
			if rem := int(mc.FounderLockupUntil - state.Clock.Tick); rem > maxIPOLeft {
				maxIPOLeft = rem
			}
			continue
		}

		sellMillis := ownedMillis
		for _, sb := range sblocs {
			if sb.remExcess <= 0 {
				sellMillis = 0
				sblocLockCount++
				break
			}
			availAssetCcy := modern.ConvertCurrencyFX(state, sb.remExcess, sb.currency, mc.Currency)
			allowedMillis, mErr := kernel.MulDiv(availAssetCcy, 1000, int64(mc.Price))
			if mErr != nil || allowedMillis <= 0 {
				sellMillis = 0
				sblocLockCount++
				break
			}
			if int64(allowedMillis) < sellMillis {
				sellMillis = int64(allowedMillis)
				sblocLockCount++
			}
		}
		if sellMillis <= 0 {
			continue
		}
		gross, gErr := kernel.MulDiv(mc.Price, sellMillis, 1000)
		if gErr != nil || gross <= 0 {
			continue
		}
		for i := range sblocs {
			deduct := modern.ConvertCurrencyFX(state, gross, mc.Currency, sblocs[i].currency)
			sblocs[i].remExcess = max(0, sblocs[i].remExcess-deduct)
		}

		var capTax, hostCapTax, usResidual kernel.Amount
		var treasuryID, usTreasuryID kernel.EntityID
		costBasisPortion := kernel.Amount(math.Round(rel.Meta["cost_basis"] * (float64(sellMillis) / float64(ownedMillis))))
		if gross > costBasisPortion {
			gain := gross - costBasisPortion
			acqTick := rel.Meta["acquired_tick"]
			if acqTick <= 0 {
				acqTick = float64(rel.CreatedAt)
			}
			heldMonths := max(int(state.Clock.Tick)-int(math.Round(acqTick)), 0)
			hostCapTax, treasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplitWithHolding(state, h.eng.Components, pc, mc.CountryID, gain, heldMonths, false)
			capTax = hostCapTax + usResidual
			if capTax > gross {
				capTax = gross
				hostCapTax = min(hostCapTax, capTax)
				usResidual = capTax - hostCapTax
			}
		}
		fxSell := state.Ledger.FXRates[mc.Currency]
		if fxSell <= 0 {
			fxSell = 1.0
		}
		flowUSD := kernel.Amount(math.Round(float64(gross) / fxSell))
		net := gross - capTax

		legs = append(legs, sellAllAssetLeg{
			MarketID:           mid,
			RelID:              rels[0],
			Millis:             sellMillis,
			PrevMillis:         ownedMillis,
			GrossProceeds:      gross,
			FlowUSD:            flowUSD,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			Currency:           mc.Currency,
			TreasuryID:         treasuryID,
			USTreasuryID:       usTreasuryID,
		})
		netByCcy[mc.Currency] += net
		grossByCcy[mc.Currency] += gross
		taxByCcy[mc.Currency] += capTax
	}

	if len(legs) == 0 {
		if ipoLockCount > 0 && sblocLockCount == 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: maxIPOLeft,
				PrereqTextEN:   fmt.Sprintf("IPO lockup (%dm left)", maxIPOLeft),
				PrereqTextRU:   fmt.Sprintf("IPO локап (%d мес.)", maxIPOLeft),
				Detail:         "ipo_lockup",
			}
		}
		if sblocLockCount > 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "SBLOC collateral",
				PrereqTextRU: "Залог портфеля",
				Detail:       "sbloc_collateral_locked",
			}
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Holding",
			PrereqTextRU: "Актив",
			Detail:       "no holdings in market",
		}
	}

	ccys := make([]kernel.ResourceID, 0, len(netByCcy))
	for ccy := range netByCcy {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)
	deltas := make([]PlanDelta, 0, len(ccys)*2)
	for _, ccy := range ccys {
		balBefore := state.Ledger.Balance(actor.ID, ccy)
		net := netByCcy[ccy]
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(ccy))}),
			Before: h.eng.FormatDisplayMoney(balBefore, ccy),
			After:  h.eng.FormatDisplayMoney(balBefore+net, ccy),
			Delta:  "+" + h.eng.FormatDisplayMoney(net, ccy),
		})
		if tax := taxByCcy[ccy]; tax > 0 {
			deltas = append(deltas, PlanDelta{
				Label:  kernel.NewTextRef("modern.delta.cap_gains_tax", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(ccy))}),
				Before: h.eng.FormatDisplayMoney(grossByCcy[ccy], ccy),
				After:  h.eng.FormatDisplayMoney(net, ccy),
				Delta:  "-" + h.eng.FormatDisplayMoney(tax, ccy),
			})
		}
	}
	return ActionPlan{
		CommandType:      CmdSellAllAssets,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData:     sellAllAssetsPlan{ActorID: actor.ID, Legs: legs},
	}, nil
}

func (h *sellAllAssetsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellAllAssetsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_all_assets plan", ErrInvalidCommand)
	}
	ws := ctx.State
	for _, leg := range p.Legs {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, p.ActorID, leg.Currency, leg.GrossProceeds, "market:sell_all", true); err != nil {
			return err
		}
		if leg.HostCapGainsTax > 0 && leg.TreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, leg.TreasuryID, leg.Currency, leg.HostCapGainsTax, "tax:cap_gains", false); err != nil {
				return err
			}
		}
		if leg.USCapGainsResidual > 0 && leg.USTreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, leg.USTreasuryID, leg.Currency, leg.USCapGainsResidual, "tax:us_cbt_cap_gains", false); err != nil {
				return err
			}
		}
		if mEnt := ws.Entities.Get(leg.MarketID); mEnt != nil {
			if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket); okM {
				mc.TickSignedFlowUSD -= leg.FlowUSD
				if err := kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc); err != nil {
					return err
				}
			}
		}
		rem := leg.PrevMillis - leg.Millis
		if rem <= 0 {
			ws.Graph.Remove(leg.RelID)
		} else if rel := ws.Graph.Get(leg.RelID); rel != nil {
			ratio := float64(rem) / float64(leg.PrevMillis)
			rel.Meta["qty_millis"] = float64(rem)
			rel.Meta["qty"] = math.Floor(float64(rem) / 1000.0)
			rel.Meta["cost_basis"] *= ratio
		}
		ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.equity_trade", map[string]kernel.ParamValue{
			"Market": kernel.EntityParam(leg.MarketID),
			"Qty":    kernel.StrParam(fmt.Sprintf("-%.2f", float64(leg.Millis)/1000.0)),
		}), nil)
	}
	return nil
}

// --- 3. BuyBond / SellBond (Sovereign Bonds yielding local policy_rate) ---

type BuyBondPayload struct {
	CountryID   kernel.EntityID `json:"country_id"`
	Principal   kernel.Amount   `json:"principal"`
	TenorMonths int             `json:"tenor_months,omitempty"` // 24, 60 (default), or 120
}

type buyBondPlan struct {
	ActorID     kernel.EntityID
	CountryID   kernel.EntityID
	TreasuryID  kernel.EntityID
	Currency    kernel.ResourceID
	ResCcy      kernel.ResourceID
	Principal   kernel.Amount
	TenorMonths int
	YieldRate   float64
	DepthUSD    kernel.Amount
}

type buyBondHandler struct{ eng *Engine }

func (h *buyBondHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p BuyBondPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	if p.Principal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: bond principal must be > 0", ErrInvalidCommand)
	}
	actor, _, city, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	cEnt := state.Entities.Get(p.CountryID)
	if cEnt == nil || cEnt.Kind != kernel.KindCountry {
		return ActionPlan{}, fmt.Errorf("%w: unknown country %d", ErrInvalidCommand, p.CountryID)
	}
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry)
	if !ok || cc.TreasuryID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: country lacks treasury", ErrInvalidCommand)
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, resCC.Currency, p.Principal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: p.Principal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for sovereign bond",
		}
	}
	tenor := modern.NormalizeBondTenor(p.TenorMonths)
	couponRate := modern.SovereignBondYield(
		cEnt.BaseStats["modern:stat:policy_rate"],
		cEnt.BaseStats["modern:stat:stability"],
		cEnt.BaseStats["modern:stat:inflation"],
		tenor,
	)
	return ActionPlan{
		CommandType: CmdBuyBond,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.bond_principal", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(p.Principal, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(p.Principal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: buyBondPlan{
			ActorID:     actor.ID,
			CountryID:   cEnt.ID,
			TreasuryID:  cc.TreasuryID,
			Currency:    cc.Currency,
			ResCcy:      resCC.Currency,
			Principal:   p.Principal,
			TenorMonths: tenor,
			YieldRate:   couponRate,
			DepthUSD:    city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *buyBondHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(buyBondPlan)
	if !ok {
		return fmt.Errorf("%w: invalid buy_bond plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.ResCcy, p.Principal, depth, "bond:buy"); err != nil {
		return err
	}
	tenor := modern.NormalizeBondTenor(p.TenorMonths)
	bondEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindItem,
		DefID:     "modern:bond:sovereign",
		NameRef:   kernel.NewTextRef("modern.bond.name", map[string]kernel.ParamValue{"Country": kernel.EntityParam(p.CountryID)}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := kernel.SetComponent(bondEnt, ctx.Components, modern.CompBond, modern.BondHoldingComponent{
		CountryID:    p.CountryID,
		Currency:     p.Currency,
		Principal:    p.Principal,
		YieldRate:    p.YieldRate,
		CouponRate:   p.YieldRate,
		TenorMonths:  tenor,
		IssuedTick:   ws.Clock.Tick,
		MaturityTick: ws.Clock.Tick + kernel.Tick(tenor),
		PurchaseCost: p.Principal,
	}); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: bondEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.bond_bought", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(p.CountryID),
	}), nil)
	return nil
}

type SellBondPayload struct {
	BondID kernel.EntityID `json:"bond_id"`
}

type sellBondPlan struct {
	ActorID            kernel.EntityID
	BondID             kernel.EntityID
	CountryID          kernel.EntityID
	TreasuryID         kernel.EntityID
	Currency           kernel.ResourceID
	Principal          kernel.Amount
	GrossProceeds      kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	TaxTreasuryID      kernel.EntityID
	USTreasuryID       kernel.EntityID
	RelID              kernel.RelationID
}

type sellBondHandler struct{ eng *Engine }

func (h *sellBondHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellBondPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	rels := state.Graph.FindBetween(actor.ID, p.BondID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: bond %d not owned", ErrInvalidCommand, p.BondID)
	}
	bondEnt := state.Entities.Get(p.BondID)
	if bondEnt == nil || !bondEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: bond not active", ErrInvalidCommand)
	}
	bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](bondEnt, h.eng.Components, modern.CompBond)
	if !ok || bc.Principal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: invalid bond component", ErrInvalidCommand)
	}
	cEnt := state.Entities.Get(bc.CountryID)
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry)
	if !ok || cc.TreasuryID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: missing issuer treasury", ErrInvalidCommand)
	}
	liveYield := modern.SovereignBondYield(
		cEnt.BaseStats["modern:stat:policy_rate"],
		cEnt.BaseStats["modern:stat:stability"],
		cEnt.BaseStats["modern:stat:inflation"],
		modern.NormalizeBondTenor(bc.TenorMonths),
	)
	gross := modern.ComputeBondMarketValue(bc, liveYield, state.Clock.Tick)
	if gross <= 0 {
		gross = bc.Principal
	}
	if bc.MoratoriumUntilTick <= state.Clock.Tick {
		if err := checkSBLOCCollateralSellGuard(state, h.eng.Components, actor.ID, gross, bc.Currency); err != nil {
			return ActionPlan{}, err
		}
	}
	costBasis := bc.PurchaseCost
	if costBasis <= 0 {
		costBasis = bc.Principal
	}
	var capTax, hostCapTax, usResidual kernel.Amount
	var taxTreasuryID, usTreasuryID kernel.EntityID
	if gross > costBasis {
		gain := gross - costBasis
		hostCapTax, taxTreasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplit(state, h.eng.Components, pc, bc.CountryID, gain)
		capTax = hostCapTax + usResidual
		if capTax > gross {
			capTax = gross
			hostCapTax = min(hostCapTax, capTax)
			usResidual = capTax - hostCapTax
		}
	}
	net := gross - capTax
	balBefore := state.Ledger.Balance(actor.ID, bc.Currency)
	return ActionPlan{
		CommandType: CmdSellBond,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(bc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, bc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore+net, bc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(net, bc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sellBondPlan{
			ActorID:            actor.ID,
			BondID:             p.BondID,
			CountryID:          bc.CountryID,
			TreasuryID:         cc.TreasuryID,
			Currency:           bc.Currency,
			Principal:          gross,
			GrossProceeds:      gross,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			TaxTreasuryID:      taxTreasuryID,
			USTreasuryID:       usTreasuryID,
			RelID:              rels[0],
		},
	}, nil
}

func (h *sellBondHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellBondPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_bond plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, p.ActorID, p.Currency, p.GrossProceeds, "bond:redeem", true); err != nil {
		return err
	}
	if p.HostCapGainsTax > 0 && p.TaxTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TaxTreasuryID, p.Currency, p.HostCapGainsTax, "tax:cap_gains", false); err != nil {
			return err
		}
	}
	if p.USCapGainsResidual > 0 && p.USTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USTreasuryID, p.Currency, p.USCapGainsResidual, "tax:us_cbt_cap_gains", false); err != nil {
			return err
		}
	}
	ws.Graph.Remove(p.RelID)
	if ent := ws.Entities.Get(p.BondID); ent != nil {
		ent.Alive = false
	}
	h.revokeInvestorVisaOnBondSale(ctx, p)
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.bond_sold", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(p.CountryID),
	}), nil)
	return nil
}

// --- 4. BuyItem / SellItem ---

type BuyItemPayload struct {
	ItemDefID       string  `json:"item_def_id"`
	FinanceAutoLoan bool    `json:"finance_auto_loan,omitempty"`
	DownPaymentPct  float64 `json:"down_payment_pct,omitempty"`
	TermMonths      int     `json:"term_months,omitempty"` // 36, 48, 60
}

type buyItemPlan struct {
	ActorID         kernel.EntityID
	CountryID       kernel.EntityID
	ItemDef         kernel.ItemDef
	PriceLocal      kernel.Amount
	UpkeepLocal     kernel.Amount
	Currency        kernel.ResourceID
	CountryISO3     string
	HouseholdPool   kernel.EntityID
	DepthUSD        kernel.Amount
	IsExam          bool
	NeedsRecert     bool
	FinalOdds       float64
	FinanceAutoLoan bool
	DownPayment     kernel.Amount
	LoanPrincipal   kernel.Amount
	LoanRate        float64
	LoanSpread      float64
	LoanTermMonths  int
	LoanMonthlyPmt  kernel.Amount
}

type buyItemHandler struct{ eng *Engine }

func (h *buyItemHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p BuyItemPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	def, ok := h.eng.Bundle.ItemDef(p.ItemDefID)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown item %q", ErrInvalidCommand, p.ItemDefID)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	elig := h.eng.evaluateItemEligibility(state, actor, pc, cc, def)
	if !elig.Eligible {
		switch {
		case elig.AlreadyOwned:
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusCompleted,
				Detail: elig.RawErr,
			}
		case elig.MinAge > 0 || elig.MaxAge > 0:
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusAgeLocked,
				MinAge: elig.MinAge,
				MaxAge: elig.MaxAge,
				Detail: elig.RawErr,
			}
		case elig.CooldownMonths > 0:
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: elig.CooldownMonths,
				Detail:         elig.RawErr,
			}
		default:
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Prereq",
				PrereqTextRU: "Условие",
				Detail:       elig.RawErr,
			}
		}
	}
	var carPtr *modern.CareerComponent
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
	spreadAdd, _, tradeWar := macroCreditHooks(state, h.eng.Components, city.CountryID)
	priceLocal, upkeepLocal := modern.ComputeItemPricingWithShock(state, h.eng.Components, &city, &cc, carPtr, def, nwUSD, tradeWar)
	if def.EffectiveSurface() == kernel.SurfaceSubscription {
		priceLocal = upkeepLocal
	} else if elig.NeedsRecert {
		feeMult := elig.RecertFeeMult
		if feeMult <= 0 {
			feeMult = 0.35
		}
		priceLocal = kernel.Amount(math.Round(float64(priceLocal) * feeMult))
		if priceLocal < 100 {
			priceLocal = 100
		}
	}
	isExam := def.EffectiveSurface() == kernel.SurfaceCredential && def.ExamBaseOdds > 0 && def.ExamBaseOdds < 1.0
	if p.FinanceAutoLoan {
		if !slices.Contains(def.GrantedTags, "vehicle") || def.EffectiveSurface() != kernel.SurfaceStore || isExam || elig.NeedsRecert {
			return ActionPlan{}, fmt.Errorf("%w: auto loan financing only available on qualifying vehicles", ErrInvalidCommand)
		}
		if pc.AgeYears < 18 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
		}
		if pc.LegalStatus == modern.LegalStatusIncarcerated {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot finance vehicle while incarcerated"}
		}
		if state.Clock.Tick < pc.BankruptUntilTick {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Post-bankruptcy lock",
				PrereqTextRU: "Ограничение банкротства",
				Detail:       "auto loan unavailable during bankruptcy",
			}
		}
		cs := actor.BaseStats["core:stat:credit_score"]
		if cs < 580 {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusPrereq, PrereqTextEN: "Credit 580+", PrereqTextRU: "Рейтинг 580+",
				Detail: "credit score below minimum 580 for auto loan",
			}
		}
		pct := clampFloat(p.DownPaymentPct, 0.15, 0.80)
		if p.DownPaymentPct <= 0 {
			pct = 0.20
		}
		term := p.TermMonths
		if term != 36 && term != 48 && term != 60 {
			term = 48
		}
		downAmt, _ := kernel.MulDiv(priceLocal, int64(math.Round(pct*10_000)), 10_000)
		if downAmt < 100 {
			downAmt = 100
		}
		if downAmt >= priceLocal {
			downAmt = priceLocal - 1
		}
		loanPrincipal := priceLocal - downAmt
		policyRate := 0.04
		if cEnt := state.Entities.Get(city.CountryID); cEnt != nil {
			policyRate = cEnt.BaseStats["modern:stat:policy_rate"]
		}
		apr, baseSpread := modern.ComputeAutoLoanAnnualRate(policyRate, cs, spreadAdd)
		monthlyPmt := modern.AmortizedMonthlyPayment(loanPrincipal, apr, term)

		qualIncome := h.eng.qualifyingMonthlyIncomeLocal(state, actor, pc, cc)
		if carPtr != nil {
			gross := modern.ConvertCurrencyFX(state, carPtr.MonthlySalary, carPtr.Currency, cc.Currency)
			if gross > qualIncome {
				qualIncome = gross
			}
		}
		existingDebt := h.eng.activeMonthlyDebtLocal(state, actor.ID, cc.Currency)
		maxDebt, _ := kernel.MulDiv(qualIncome, 45, 100)
		if monthlyPmt+existingDebt > maxDebt {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusPrereq, PrereqTextEN: "Income/DTI", PrereqTextRU: "Доход/DTI",
				Detail: "auto loan fails 45% DTI underwriting",
			}
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, downAmt) {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusNeedCash, RequiredMinor: downAmt, RequiredCcy: cc.Currency,
				Detail: "insufficient funds for auto loan down payment",
			}
		}
		itemName := h.eng.RenderTextRef("en", kernel.NewTextRef(def.NameKey, nil))
		nameRef := kernel.NewTextRef(def.NameKey, nil)
		return ActionPlan{
			CommandType: CmdBuyItem,
			GuaranteedDeltas: []PlanDelta{
				{
					Label: kernel.NewTextRef("modern.delta.item", nil), Before: "—", After: itemName, AfterRef: &nameRef,
					Delta: "-" + h.eng.FormatDisplayMoney(downAmt, cc.Currency),
				},
				{
					Label:    kernel.NewTextRef("modern.delta.auto_loan", nil),
					Before:   h.eng.FormatDisplayMoney(existingDebt, cc.Currency),
					After:    h.eng.FormatDisplayMoney(existingDebt+monthlyPmt, cc.Currency),
					Delta:    fmt.Sprintf("+%s/mo (%dm)", h.eng.FormatDisplayMoney(monthlyPmt, cc.Currency), term),
					DeltaRef: bilingualRef(fmt.Sprintf("+%s/mo (%dm)", h.eng.FormatDisplayMoney(monthlyPmt, cc.Currency), term), fmt.Sprintf("+%s/мес. (%d мес.)", h.eng.FormatDisplayMoney(monthlyPmt, cc.Currency), term)),
				},
			},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: buyItemPlan{
				ActorID: actor.ID, CountryID: city.CountryID, ItemDef: def, PriceLocal: priceLocal, UpkeepLocal: upkeepLocal,
				Currency: cc.Currency, CountryISO3: cc.ISO3, HouseholdPool: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
				FinalOdds: 1.0, FinanceAutoLoan: true, DownPayment: downAmt, LoanPrincipal: loanPrincipal,
				LoanRate: apr, LoanSpread: baseSpread, LoanTermMonths: term, LoanMonthlyPmt: monthlyPmt,
			},
		}, nil
	}

	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, priceLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: priceLocal,
			RequiredCcy:   cc.Currency,
			Detail:        fmt.Sprintf("insufficient funds for item %q", def.ID),
		}
	}
	itemNameRef := kernel.NewTextRef(def.NameKey, nil)
	itemName := h.eng.RenderTextRef("en", itemNameRef)

	if isExam {
		odds := h.eng.computeCredentialExamOddsWithRecert(state, actor, pc, def, elig)
		dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
		for _, f := range odds.Factors {
			dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
				Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
				Delta:  f.Delta,
			})
		}
		return ActionPlan{
			CommandType: CmdBuyItem,
			GuaranteedDeltas: []PlanDelta{{
				Label:    kernel.NewTextRef("modern.delta.license_exam", nil),
				Before:   "—",
				After:    itemName,
				AfterRef: &itemNameRef,
				Delta:    "-" + h.eng.FormatDisplayMoney(priceLocal, cc.Currency),
			}},
			Odds: &wire.OddsBreakdownDTO{
				BaseRate:      odds.BaseRate,
				Factors:       dtoFactors,
				FinalOdds:     odds.FinalOdds,
				Deterministic: false,
			},
			OnSuccess: []PlanDelta{{
				Label:    kernel.NewTextRef("modern.delta.item", nil),
				Before:   "—",
				After:    itemName,
				AfterRef: &itemNameRef,
				Delta:    "Passed licensing exam",
				DeltaRef: bilingualRef("Passed licensing exam", "Экзамен сдан"),
			}},
			OnFailure: []PlanDelta{{
				Label:    kernel.NewTextRef("modern.delta.license_exam", nil),
				Before:   "—",
				After:    "Retake in 3 months",
				AfterRef: bilingualRef("Retake in 3 months", "Пересдача через 3 мес."),
				Delta:    "+6 Stress, +2 Education (fee non-refundable)",
				DeltaRef: bilingualRef("+6 Stress, +2 Education (fee non-refundable)", "+6 Стресс, +2 Образование (взнос не возвращается)"),
			}},
			InternalData: buyItemPlan{
				ActorID:       actor.ID,
				ItemDef:       def,
				PriceLocal:    priceLocal,
				UpkeepLocal:   upkeepLocal,
				Currency:      cc.Currency,
				CountryISO3:   cc.ISO3,
				HouseholdPool: cc.HouseholdPoolID,
				DepthUSD:      city.MonthlyDepthUSD,
				IsExam:        true,
				NeedsRecert:   elig.NeedsRecert,
				FinalOdds:     odds.FinalOdds,
			},
		}, nil
	}

	deltaLabel := kernel.NewTextRef("modern.delta.item", nil)
	deltaAfter := "-" + h.eng.FormatDisplayMoney(priceLocal, cc.Currency)
	var deltaRef *kernel.TextRef
	if def.EffectiveSurface() == kernel.SurfaceSubscription {
		deltaLabel = kernel.NewTextRef("modern.delta.subscription", nil)
		deltaAfter = "-" + h.eng.FormatDisplayMoney(priceLocal, cc.Currency) + "/mo"
		deltaRef = bilingualRef("-"+h.eng.FormatDisplayMoney(priceLocal, cc.Currency)+"/mo", "-"+h.eng.FormatDisplayMoney(priceLocal, cc.Currency)+"/мес.")
	}
	return ActionPlan{
		CommandType: CmdBuyItem,
		GuaranteedDeltas: []PlanDelta{{
			Label:    deltaLabel,
			Before:   "—",
			After:    itemName,
			AfterRef: &itemNameRef,
			Delta:    deltaAfter,
			DeltaRef: deltaRef,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: buyItemPlan{
			ActorID:       actor.ID,
			ItemDef:       def,
			PriceLocal:    priceLocal,
			UpkeepLocal:   upkeepLocal,
			Currency:      cc.Currency,
			CountryISO3:   cc.ISO3,
			HouseholdPool: cc.HouseholdPoolID,
			DepthUSD:      city.MonthlyDepthUSD,
			IsExam:        false,
			NeedsRecert:   elig.NeedsRecert,
			FinalOdds:     1.0,
		},
	}, nil
}

func (h *buyItemHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(buyItemPlan)
	if !ok {
		return fmt.Errorf("%w: invalid buy_item plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	catTag := "item:buy"
	if p.FinanceAutoLoan {
		catTag = "item:auto_down_payment"
	} else if p.ItemDef.EffectiveSurface() == kernel.SurfaceSubscription {
		catTag = "subscription:enroll"
	}
	upfront := p.PriceLocal
	if p.FinanceAutoLoan {
		upfront = p.DownPayment
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdPool, p.Currency, p.Currency, upfront, depth, catTag); err != nil {
		return err
	}
	if p.IsExam && ws.RNG.Float64() >= p.FinalOdds {
		// Failed licensing exam: fee retained, +6 Stress, +2 Education, 3-month retake cooldown.
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+2, 0, 100)
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			if pc.LicenseRetakeCooldown == nil {
				pc.LicenseRetakeCooldown = make(map[string]kernel.Tick)
			}
			pc.LicenseRetakeCooldown[p.ItemDef.ID] = ws.Clock.Tick + 3
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.license_failed", map[string]kernel.ParamValue{
			"Item": kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
		}), nil)
		return nil
	}

	if p.NeedsRecert {
		if existingEnt, existingIC, has := h.eng.findOwnedItemByDef(ws, p.ActorID, p.ItemDef.ID); has {
			existingIC.JurisdictionISO3 = p.CountryISO3
			if err := kernel.SetComponent(existingEnt, ctx.Components, modern.CompItem, existingIC); err != nil {
				return err
			}
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.license_recertified", map[string]kernel.ParamValue{
				"Item":    kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
				"Country": kernel.StrParam(p.CountryISO3),
			}), nil)
			h.refreshJobBoardAfterCredential(ctx, actor, p)
			return nil
		}
	}

	surface := p.ItemDef.EffectiveSurface()
	var itemEnt *kernel.Entity
	if surface == kernel.SurfaceSubscription {
		if existingEnt, existingIC, has := h.eng.findOwnedItemByDef(ws, p.ActorID, p.ItemDef.ID); has {
			existingIC.Surface = string(surface)
			existingIC.Slot = p.ItemDef.Slot
			existingIC.Currency = p.Currency
			existingIC.PurchasePrice = 0
			existingIC.UpkeepMonthly = p.UpkeepLocal
			existingIC.Liquidity = 0
			existingIC.AcquiredTick = ws.Clock.Tick
			existingIC.JurisdictionISO3 = p.CountryISO3
			existingIC.SubscriptionActive = true
			existingIC.SubscribedMonths = 1
			existingIC.MissedUpkeepMonths = 0
			existingIC.UpkeepLapsed = false
			if err := kernel.SetComponent(existingEnt, ctx.Components, modern.CompItem, existingIC); err != nil {
				return err
			}
			itemEnt = existingEnt
		}
	}
	if itemEnt == nil {
		purchasePrice := p.PriceLocal
		if surface == kernel.SurfaceSubscription {
			purchasePrice = 0
		}
		itemEnt = ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindItem,
			DefID:     p.ItemDef.ID,
			NameRef:   kernel.NewTextRef(p.ItemDef.NameKey, nil),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		if err := kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, modern.ItemComponent{
			DefID:                p.ItemDef.ID,
			Surface:              string(surface),
			Slot:                 p.ItemDef.Slot,
			Currency:             p.Currency,
			PurchasePrice:        purchasePrice,
			UpkeepMonthly:        p.UpkeepLocal,
			Liquidity:            p.ItemDef.Liquidity,
			DepreciationPerMonth: p.ItemDef.DepreciationPerMonth,
			AppreciationPerMonth: p.ItemDef.AppreciationPerMonth,
			AcquiredTick:         ws.Clock.Tick,
			JurisdictionISO3:     p.CountryISO3,
			SubscriptionActive:   surface == kernel.SurfaceSubscription,
			SubscribedMonths:     1,
		}); err != nil {
			return err
		}
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: itemEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	}

	tag := fmt.Sprintf("item:%d", itemEnt.ID)
	ws.Modifiers.RemoveBySourceTag(tag)
	for i, m := range p.ItemDef.GrantedModifiers {
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:        fmt.Sprintf("%s:%d", tag, i),
			EntityID:  p.ActorID,
			Stat:      m.Stat,
			Op:        m.Op,
			Value:     m.Value,
			Source:    kernel.NewTextRef(p.ItemDef.NameKey, nil),
			SourceTag: tag,
		})
	}
	if p.ItemDef.Effects.ExamPassOneShotEdu > 0 {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			addSoftCapStatDelta(actor, pc, true, "core:stat:education", p.ItemDef.Effects.ExamPassOneShotEdu)
		}
	}
	if p.ItemDef.ID == "tax_legal_retainer" {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC && !pc.TaxRetainerActive {
			pc.TaxRetainerActive = true
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}
	modern.RebuildActorItemTags(ws, ctx.Components, h.eng.Bundle, actor)

	if p.FinanceAutoLoan && p.LoanPrincipal > 0 && itemEnt != nil {
		loanEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindLoan, DefID: "modern:loan:auto",
			NameRef: kernel.NewTextRef("modern.loan_kind.auto", nil), CreatedAt: ws.Clock.Tick, Alive: true,
		})
		contract := ws.Contracts.Add(kernel.Contract{
			Kind: "auto_loan", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
			Payer: p.ActorID, Payee: p.HouseholdPool, Resource: p.Currency, Amount: p.LoanMonthlyPmt,
			CollateralEntityID: itemEnt.ID, OnDefault: kernel.DefaultGracePeriod, GraceLimit: 2,
			Source: kernel.NewTextRef(p.ItemDef.NameKey, nil), CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + kernel.Tick(p.LoanTermMonths), Active: true,
		})
		_ = kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: modern.LoanKindAuto, RateType: modern.RateTypeFixed, CountryID: p.CountryID,
			Currency: p.Currency, LenderID: p.HouseholdPool, CollateralEntityID: itemEnt.ID, ContractID: contract.ID,
			OriginalPrincipal: p.LoanPrincipal, RemainingPrincipal: p.LoanPrincipal,
			AnnualRate: p.LoanRate, BaseSpread: p.LoanSpread, InitialRate: p.LoanRate,
			TermMonths: p.LoanTermMonths, RemainingMonths: p.LoanTermMonths,
		})
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
	}

	switch {
	case p.IsExam:
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.license_passed", map[string]kernel.ParamValue{
			"Item": kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
		}), nil)
	case surface == kernel.SurfaceSubscription:
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.policy_enrolled", map[string]kernel.ParamValue{
			"Item":    kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
			"Monthly": kernel.MoneyValParam(p.UpkeepLocal, p.Currency),
		}), nil)
	default:
		ctx.RecordChronicle("item", kernel.NewTextRef("modern.chron.item_trade", map[string]kernel.ParamValue{
			"Item": kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
		}), nil)
	}
	h.refreshJobBoardAfterCredential(ctx, actor, p)
	return nil
}

func (h *buyItemHandler) refreshJobBoardAfterCredential(ctx *kernel.TickContext, actor *kernel.Entity, p buyItemPlan) {
	if actor == nil || h == nil || h.eng == nil || ctx == nil {
		return
	}
	isCredential := p.NeedsRecert || p.IsExam || p.ItemDef.Category == "credential" || len(p.ItemDef.GrantedTags) > 0
	if !isCredential {
		return
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC || (!pc.JobSearchActive && len(pc.JobBoardDefIDs) == 0) {
		return
	}
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	h.eng.refreshJobBoard(ctx.State, actor, &pc, activeCar, "job_search_cred")
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

type SellItemPayload struct {
	ItemID kernel.EntityID `json:"item_id"`
}

type sellItemPlan struct {
	ActorID            kernel.EntityID
	ItemID             kernel.EntityID
	DefID              string
	RelID              kernel.RelationID
	ResalePrice        kernel.Amount
	Currency           kernel.ResourceID
	ResCcy             kernel.ResourceID
	HouseholdPool      kernel.EntityID
	DepthUSD           kernel.Amount
	NameRef            kernel.TextRef
	IsCancelSub        bool
	LoanEntityID       kernel.EntityID
	LoanContractID     kernel.ContractID
	LenderID           kernel.EntityID
	LoanPayoff         kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	TaxTreasuryID      kernel.EntityID
	USTreasuryID       kernel.EntityID
}

type sellItemHandler struct{ eng *Engine }

func (h *sellItemHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellItemPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	rels := state.Graph.FindBetween(actor.ID, p.ItemID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: item %d not owned", ErrInvalidCommand, p.ItemID)
	}
	itemEnt := state.Entities.Get(p.ItemID)
	if itemEnt == nil || !itemEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: item not active", ErrInvalidCommand)
	}
	ic, ok, _ := kernel.GetComponent[modern.ItemComponent](itemEnt, h.eng.Components, modern.CompItem)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing item component", ErrInvalidCommand)
	}
	surface := ic.Surface
	if surface == "" && h.eng.Bundle != nil {
		if def, hasDef := h.eng.Bundle.ItemDef(ic.DefID); hasDef {
			surface = string(def.EffectiveSurface())
		}
	}
	if surface == string(kernel.SurfaceSubscription) {
		return ActionPlan{
			CommandType: CmdSellItem,
			GuaranteedDeltas: []PlanDelta{{
				Label:     kernel.NewTextRef("modern.delta.subscription", nil),
				Before:    "Active",
				BeforeRef: bilingualRef("Active", "Активна"),
				After:     "Canceled",
				AfterRef:  bilingualRef("Canceled", "Отменена"),
				Delta:     h.eng.FormatDisplayMoney(0, cc.Currency),
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: sellItemPlan{
				ActorID:     actor.ID,
				ItemID:      itemEnt.ID,
				DefID:       ic.DefID,
				RelID:       rels[0],
				Currency:    ic.Currency,
				NameRef:     itemEnt.NameRef,
				IsCancelSub: true,
			},
		}, nil
	}
	if surface == string(kernel.SurfaceCredential) || ic.Liquidity <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: this credential cannot be sold", ErrInvalidCommand)
	}
	if ic.IsHeirloom {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "item_is_protected_heirloom",
		}
	}
	ic.Surface = surface
	resale := modern.EstimateItemResaleValue(ic, state.Clock.Tick)

	var loanEntID kernel.EntityID
	var loanCID kernel.ContractID
	var lenderID kernel.EntityID
	var loanPayoff kernel.Amount
	var depth kernel.Amount = 1_000_000_000
	if cEnt := state.Entities.Get(actor.ID); cEnt != nil {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](cEnt, h.eng.Components, modern.CompPerson); okP {
			if ciEnt := state.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
				if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, h.eng.Components, modern.CompCity); hasC && ci.MonthlyDepthUSD > 0 {
					depth = ci.MonthlyDepthUSD
				}
			}
		}
	}
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.CollateralEntityID == itemEnt.ID {
				loanEntID = lid
				loanCID = lc.ContractID
				lenderID = lc.LenderID
				loanPayoff = lc.RemainingPrincipal
				if lc.ContractID != 0 {
					if mc := state.Contracts.Get(lc.ContractID); mc != nil && mc.ArrearsAmount > 0 {
						loanPayoff += mc.ArrearsAmount
					}
				}
				break
			}
		}
	}
	if lenderID == 0 {
		lenderID = cc.HouseholdPoolID
	}
	var capTax, hostCapTax, usResidual kernel.Amount
	var taxTreasuryID, usTreasuryID kernel.EntityID
	if ic.AppreciationPerMonth > 0 && resale > ic.PurchasePrice && ic.PurchasePrice > 0 {
		gain := resale - ic.PurchasePrice
		hostCapTax, taxTreasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplit(state, h.eng.Components, pc, pc.ResidenceCountryID, gain)
		capTax = hostCapTax + usResidual
		if capTax > resale {
			capTax = resale
			hostCapTax = min(hostCapTax, capTax)
			usResidual = capTax - hostCapTax
		}
	}
	shortfall := loanPayoff + capTax - resale
	if shortfall > 0 && !canAffordWithAutoFX(state, actor.ID, ic.Currency, cc.Currency, shortfall) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: shortfall, RequiredCcy: ic.Currency,
			Detail: "insufficient funds to cover underwater auto loan payoff",
		}
	}

	netCash := resale - loanPayoff - capTax
	balBefore := state.Ledger.Balance(actor.ID, ic.Currency)
	deltaStr := "+" + h.eng.FormatDisplayMoney(netCash, ic.Currency)
	if netCash < 0 {
		deltaStr = "-" + h.eng.FormatDisplayMoney(-netCash, ic.Currency)
	}
	return ActionPlan{
		CommandType: CmdSellItem,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(ic.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, ic.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore+netCash, ic.Currency),
			Delta:  deltaStr,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sellItemPlan{
			ActorID:            actor.ID,
			ItemID:             itemEnt.ID,
			DefID:              ic.DefID,
			RelID:              rels[0],
			ResalePrice:        resale,
			Currency:           ic.Currency,
			ResCcy:             cc.Currency,
			HouseholdPool:      cc.HouseholdPoolID,
			DepthUSD:           depth,
			NameRef:            itemEnt.NameRef,
			LoanEntityID:       loanEntID,
			LoanContractID:     loanCID,
			LenderID:           lenderID,
			LoanPayoff:         loanPayoff,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			TaxTreasuryID:      taxTreasuryID,
			USTreasuryID:       usTreasuryID,
		},
	}, nil
}

func (h *sellItemHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellItemPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_item plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if p.IsCancelSub {
		return h.eng.executeCancelSubscription(ctx, actor, ws.Entities.Get(p.ItemID), p.RelID, p.DefID, p.NameRef)
	}
	if p.ResalePrice > 0 && p.HouseholdPool != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdPool, p.ActorID, p.Currency, p.ResalePrice, "item:sell", true); err != nil {
			return err
		}
	}
	if p.LoanPayoff > 0 && p.LenderID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.LenderID, p.Currency, p.ResCcy, p.LoanPayoff, depth, "loan:auto_sale_payoff"); err != nil {
			return err
		}
	}
	if p.HostCapGainsTax > 0 && p.TaxTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TaxTreasuryID, p.Currency, p.HostCapGainsTax, "tax:cap_gains", false); err != nil {
			return err
		}
	}
	if p.USCapGainsResidual > 0 && p.USTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USTreasuryID, p.Currency, p.USCapGainsResidual, "tax:us_cbt_cap_gains", false); err != nil {
			return err
		}
	}
	if p.LoanEntityID != 0 {
		if lEnt := ws.Entities.Get(p.LoanEntityID); lEnt != nil {
			lEnt.Alive = false
		}
	}
	if p.LoanContractID != 0 {
		if c := ws.Contracts.Get(p.LoanContractID); c != nil {
			c.Active = false
			c.ArrearsAmount = 0
			ws.Contracts.RebuildIndexes()
		}
	}
	ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", p.ItemID))
	ws.Graph.Remove(p.RelID)
	if ent := ws.Entities.Get(p.ItemID); ent != nil {
		ent.Alive = false
	}
	if actor != nil {
		modern.RebuildActorItemTags(ws, ctx.Components, h.eng.Bundle, actor)
	}
	ctx.RecordChronicle("item", kernel.NewTextRef("modern.chron.item_trade", map[string]kernel.ParamValue{
		"Item": kernel.RefParam(p.NameRef),
	}), nil)
	return nil
}

// CancelSubscriptionPayload cancels an active recurring policy or retainer cleanly with $0 refund.
type CancelSubscriptionPayload struct {
	ItemID kernel.EntityID `json:"item_id,omitempty"`
	DefID  string          `json:"def_id,omitempty"`
}

type cancelSubscriptionPlan struct {
	ActorID kernel.EntityID
	ItemID  kernel.EntityID
	DefID   string
	RelID   kernel.RelationID
	NameRef kernel.TextRef
}

type cancelSubscriptionHandler struct{ eng *Engine }

func (h *cancelSubscriptionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CancelSubscriptionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, _, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	var targetEnt *kernel.Entity
	var targetIC modern.ItemComponent
	var relID kernel.RelationID
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		itEnt := state.Entities.Get(edge.To)
		if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
			continue
		}
		ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, h.eng.Components, modern.CompItem)
		if !okIC {
			continue
		}
		if p.ItemID != 0 && itEnt.ID != p.ItemID {
			continue
		}
		if p.DefID != "" && ic.DefID != p.DefID {
			continue
		}
		surface := ic.Surface
		if surface == "" && h.eng.Bundle != nil {
			if def, hasDef := h.eng.Bundle.ItemDef(ic.DefID); hasDef {
				surface = string(def.EffectiveSurface())
			}
		}
		if surface == string(kernel.SurfaceSubscription) && ic.SubscriptionActive {
			targetEnt = itEnt
			targetIC = ic
			relID = edge.ID
			break
		}
	}
	if targetEnt == nil {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: "subscription is not active",
		}
	}
	return ActionPlan{
		CommandType: CmdCancelSubscription,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.subscription", nil),
			Before:    h.eng.RenderTextRef("en", targetEnt.NameRef),
			BeforeRef: &targetEnt.NameRef,
			After:     "Canceled",
			AfterRef:  bilingualRef("Canceled", "Отменена"),
			Delta:     h.eng.FormatDisplayMoney(0, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: cancelSubscriptionPlan{
			ActorID: actor.ID,
			ItemID:  targetEnt.ID,
			DefID:   targetIC.DefID,
			RelID:   relID,
			NameRef: targetEnt.NameRef,
		},
	}, nil
}

func (h *cancelSubscriptionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(cancelSubscriptionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid cancel_subscription plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	ent := ctx.State.Entities.Get(p.ItemID)
	return h.eng.executeCancelSubscription(ctx, actor, ent, p.RelID, p.DefID, p.NameRef)
}

func (e *Engine) executeCancelSubscription(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	itemEnt *kernel.Entity,
	relID kernel.RelationID,
	defID string,
	nameRef kernel.TextRef,
) error {
	ws := ctx.State
	if itemEnt != nil {
		ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", itemEnt.ID))
		if ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itemEnt, ctx.Components, modern.CompItem); okIC {
			ic.SubscriptionActive = false
			ic.UpkeepLapsed = false
			ic.MissedUpkeepMonths = 0
			_ = kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, ic)
		}
		itemEnt.Alive = false
	}
	if relID != 0 {
		ws.Graph.Remove(relID)
	}
	if actor != nil {
		if defID == "tax_legal_retainer" {
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC && pc.TaxRetainerActive {
				pc.TaxRetainerActive = false
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
			if ws.Contracts != nil {
				changed := false
				for _, c := range ws.Contracts.ActiveOutflows() {
					if c.Payer == actor.ID && c.Kind == "tax_retainer" {
						c.Active = false
						changed = true
					}
				}
				if changed {
					ws.Contracts.RebuildIndexes()
				}
			}
		}
		modern.RebuildActorItemTags(ws, ctx.Components, e.Bundle, actor)
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.policy_canceled", map[string]kernel.ParamValue{
		"Item": kernel.RefParam(nameRef),
	}), nil)
	return nil
}

// --- 5. SetLifestyle ---

type SetLifestylePayload struct {
	Tier string `json:"tier"`
}

type setLifestylePlan struct {
	ActorID kernel.EntityID
	Tier    string
}

type setLifestyleHandler struct{ eng *Engine }

func (h *setLifestyleHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetLifestylePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	switch p.Tier {
	case modern.LifestyleFrugal, modern.LifestyleModest, modern.LifestyleComfortable, modern.LifestyleLuxury, modern.LifestyleUltra:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown lifestyle tier %q", ErrInvalidCommand, p.Tier)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	beforeRef := kernel.NewTextRef("modern.lifestyle."+pc.LifestyleTier, nil)
	afterRef := kernel.NewTextRef("modern.lifestyle."+p.Tier, nil)
	return ActionPlan{
		CommandType: CmdSetLifestyle,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.lifestyle", nil),
			Before:    pc.LifestyleTier,
			After:     p.Tier,
			Delta:     p.Tier,
			BeforeRef: &beforeRef,
			AfterRef:  &afterRef,
			DeltaRef:  &afterRef,
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setLifestylePlan{ActorID: actor.ID, Tier: p.Tier},
	}, nil
}

func (h *setLifestyleHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setLifestylePlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_lifestyle plan", ErrInvalidCommand)
	}
	ent := ctx.State.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
	pc.LifestyleTier = p.Tier
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.lifestyle", map[string]kernel.ParamValue{
		"Tier": kernel.RefParam(kernel.NewTextRef("modern.lifestyle."+p.Tier, nil)),
	}), nil)
	return nil
}

// --- 6. ApplyJob (Tiered Remote Work + Timezone/Visa Gates + Transparent Odds) ---

type ApplyJobPayload struct {
	CareerDefID  string          `json:"career_def_id"`
	TargetCityID kernel.EntityID `json:"target_city_id"`
	RemoteTier   string          `json:"remote_tier,omitempty"`
}

type applyJobPlan struct {
	ActorID         kernel.EntityID
	CareerDef       modern.CareerDef
	FirmID          kernel.EntityID
	TargetCityID    kernel.EntityID
	TargetCountryID kernel.EntityID
	Currency        kernel.ResourceID
	RemoteTier      string
	MonthlySalary   kernel.Amount
	FinalOdds       float64
}

type applyJobHandler struct{ eng *Engine }

func (h *applyJobHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyJobPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	cdef, ok := h.eng.Bundle.Careers[p.CareerDefID]
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown career %q", ErrInvalidCommand, p.CareerDefID)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	minCareerAge := 18
	switch {
	case cdef.ID == "esports_rookie":
		minCareerAge = 16
	case cdef.ID == "pro_athlete_rookie" || modern.IsEsportsProCareer(cdef.ID):
		minCareerAge = 17
	}
	if pc.AgeYears < minCareerAge {
		return ActionPlan{}, fmt.Errorf("%w: available from age %d", ErrInvalidCommand, minCareerAge)
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot apply for employment while incarcerated", ErrInvalidCommand)
	}
	if pc.Retired {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot apply for employment while retired",
		}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot apply for employment during compulsory military service",
		}
	}
	hcAct, hasHCAct, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	var hcPtr *modern.HealthComponent
	if hasHCAct {
		hcPtr = &hcAct
	}
	if cdef.ID == "field_technician" && modern.HasMobilityLimitation(pc.CongenitalTraits, hcPtr) {
		return ActionPlan{}, fmt.Errorf("%w: physical field role incompatible with mobility condition", ErrInvalidCommand)
	}
	if pc.ActiveInterview != nil {
		return ActionPlan{}, fmt.Errorf("%w: interview already in progress", ErrInvalidCommand)
	}
	targetCityID := p.TargetCityID
	if targetCityID == 0 {
		targetCityID = pc.ResidenceCityID
	}
	tCityEnt := state.Entities.Get(targetCityID)
	if tCityEnt == nil || tCityEnt.Kind != kernel.KindCity {
		return ActionPlan{}, fmt.Errorf("%w: invalid target city %d", ErrInvalidCommand, targetCityID)
	}
	tCity, ok, _ := kernel.GetComponent[modern.CityComponent](tCityEnt, h.eng.Components, modern.CompCity)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing city component", ErrInvalidCommand)
	}
	tCountryEnt := state.Entities.Get(tCity.CountryID)
	tCC, ok, _ := kernel.GetComponent[modern.CountryComponent](tCountryEnt, h.eng.Components, modern.CompCountry)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing target country component", ErrInvalidCommand)
	}

	activeTags := h.eng.actorActiveCredTags(state, actor, tCC.ISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, tCC.ISO3)
	hobAct := h.eng.actorHobbies(state, actor)
	techWaiver := modern.HasTechHobbySynergy(hobAct) && (cdef.ID == "it_support_tech" || cdef.ID == "junior_developer")
	if cdef.RequiredDegree != "" && !techWaiver && !modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, cdef.RequiredDegree, "", tCC.ISO3, hasMeister) {
		return ActionPlan{}, fmt.Errorf("%w: requires degree %q", ErrInvalidCommand, cdef.RequiredDegree)
	}
	mm := modern.EvaluateCareerMajorMatchWithFaculties(cdef, pc.EarnedDegrees, pc.Degrees, tCC.ISO3, hasMeister, h.eng.Bundle.FacultyList())
	if mm.HardBlocked {
		reqMaj := ""
		if len(cdef.RequiredMajors) > 0 {
			reqMaj = cdef.RequiredMajors[0]
		}
		return ActionPlan{}, fmt.Errorf("%w: requires regulated faculty %q", ErrInvalidCommand, reqMaj)
	}
	if cdef.RequiredCredTag != "" && !slices.Contains(activeTags, cdef.RequiredCredTag) {
		return ActionPlan{}, fmt.Errorf("%w: requires license %q in %s", ErrInvalidCommand, cdef.RequiredCredTag, tCC.ISO3)
	}
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	effHist := modern.EffectiveCareerHistory(pc.CareerHistory, activeCar, state.Clock.Tick)
	rep := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	mobImp := modern.HasMobilityLimitation(pc.CongenitalTraits, hcPtr)
	if modern.IsSpecialHobbyCareer(cdef.ID) {
		hasBach := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", tCC.ISO3, hasMeister)
		coachMo := modern.CoachingMonthsFromHistory(effHist)
		if okGate, reason := modern.MeetsHobbyCareerGate(cdef.ID, pc.AgeYears, rep, pc.Innate.Normalized().Charisma, hasBach, mobImp, coachMo, hobAct); !okGate {
			return ActionPlan{}, fmt.Errorf("%w: %s", ErrInvalidCommand, reason)
		}
	}

	remoteTier := p.RemoteTier
	if remoteTier == "" {
		remoteTier = cdef.RemoteTier
	}
	// Enforce tiered remote-work & timezone/residency gates.
	switch remoteTier {
	case modern.RemoteOnsite:
		if targetCityID != pc.ResidenceCityID {
			return ActionPlan{}, fmt.Errorf("%w: onsite role requires residing in target city", ErrInvalidCommand)
		}
	case modern.RemoteDomestic:
		if tCity.CountryID != pc.ResidenceCountryID {
			return ActionPlan{}, fmt.Errorf("%w: domestic remote role requires residing in employer country", ErrInvalidCommand)
		}
	case modern.RemoteRegional:
		if cdef.RemoteTier != modern.RemoteRegional && cdef.RemoteTier != modern.RemoteGlobal {
			return ActionPlan{}, fmt.Errorf("%w: role %q is not eligible for regional remote", ErrInvalidCommand, cdef.ID)
		}
		tzDiff := tCC.TZOffset - resCC.TZOffset
		if tzDiff < 0 {
			tzDiff = -tzDiff
		}
		if tzDiff > 6 {
			return ActionPlan{}, fmt.Errorf("%w: regional remote exceeds max timezone gap (%dh > 6h)", ErrInvalidCommand, tzDiff)
		}
	case modern.RemoteGlobal:
		if cdef.RemoteTier != modern.RemoteGlobal {
			return ActionPlan{}, fmt.Errorf("%w: role %q is not eligible for global remote", ErrInvalidCommand, cdef.ID)
		}
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid remote_tier %q", ErrInvalidCommand, remoteTier)
	}

	// Locate the healthiest alive firm in (targetCityID, cdef.SectorID), preferring a sponsoring employer when eligible.
	var firmID kernel.EntityID
	var firmSponsorTier int
	bestDistress := 1 << 30
	for _, fid := range state.Entities.ByKind(kernel.KindFirm) {
		fEnt := state.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, h.eng.Components, modern.CompFirm)
		if hasF && fc.CityID == targetCityID && fc.SectorID == cdef.SectorID {
			if firmID == 0 || fc.DistressStreak < bestDistress || (fc.DistressStreak == bestDistress && fc.VisaSponsorshipTier > firmSponsorTier) {
				firmID = fid
				firmSponsorTier = fc.VisaSponsorshipTier
				bestDistress = fc.DistressStreak
				if bestDistress == 0 && firmSponsorTier >= 1 {
					break
				}
			}
		}
	}
	if firmID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: no hiring firm in sector %q for city %d", ErrInvalidCommand, cdef.SectorID, targetCityID)
	}
	salaryMult := 1.0
	if remoteTier == modern.RemoteOnsite || remoteTier == modern.RemoteDomestic {
		citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
		if okW, wErr := modern.CanWorkLocally(pc, citISO, tCC.ISO3, firmID, firmSponsorTier, state.Clock.Tick); !okW {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: wErr}
		}
		if okRes, sMult, _, rErr := modern.CheckVisaJobRestrictions(pc, citISO, tCC.ISO3, cdef.SectorID, cdef.TrackID, cdef.Rung, firmID, state.Clock.Tick); !okRes {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: rErr}
		} else if sMult > 0 && sMult < 1.0 {
			salaryMult = sMult
		}
	}

	// Compute effective salary (scaled by CPI/Redenom and optional global COLA adjustment).
	scale := modern.NominalScale(tCC.CPIIndex, state.RedenomFactor[tCC.Currency])
	colaMult := 1.0
	if remoteTier == modern.RemoteGlobal && tCity.CountryID != pc.ResidenceCountryID {
		colaMult = 0.85 // global COLA geo-adjustment
	}
	tierMult := modern.UniTierStartingSalaryMult(pc.EarnedDegrees, cdef.Rung, modern.TotalCareerMonths(effHist))
	salary := kernel.Amount(math.Round(float64(tCity.MedianFormalWage) * cdef.WageMult * colaMult * scale * tierMult * salaryMult))
	if salary < 100 {
		salary = 100
	}

	// Compute transparent odds breakdown via unified v0.8.2 evaluator (pure read-only, zero RNG).
	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	unemp := tCountryEnt.BaseStats["modern:stat:unemployment"]
	expMatch := modern.EvaluateCareerExperienceMatch(
		cdef, pc.CareerHistory, activeCar, pc.EarnedDegrees, pc.Degrees,
		activeTags, tCC.ISO3, hasMeister, state.Clock.Tick,
	)
	agg := h.eng.itemAggregateEffects(state, actor.ID)
	extraCred := agg.NetworkingBonus
	if remoteTier != modern.RemoteOnsite {
		extraCred += agg.RemoteInterviewAdd
	}
	extraCred += modern.HobbyCareerExtraCredBonus(hobAct, cdef)
	if cdef.ID == "commissioned_officer" && actor.Tags[modern.TagVeteranService] && expMatch.ExperienceOnlyDelta < 0.04 {
		extraCred += 0.04
	}
	jobTrack := cdef.TrackID
	if jobTrack == "" {
		jobTrack = cdef.SectorID
	}
	prisonEdu := actor.Tags["prison_ged"] || (pc.PrisonState != nil && pc.PrisonState.PrisonEduCompleted)
	crimBlocked, crimDelta := modern.EvaluateCriminalCareerImpactForTrack(pc.CriminalRecord, cdef.SectorID, cdef.TrackID, cdef.Rung, prisonEdu)
	if crimBlocked {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Record Barred",
			PrereqTextRU: "Судимость",
			Detail:       "criminal_record_sector_blocked",
		}
	}
	langDelta := modern.ForeignJobLanguageLogDelta(pc.LanguageFluencies, tCC.ISO3, cdef.SectorID)
	unionBonus := modern.UnionInterviewBonus(pc.UnionActive, pc.UnionSectorID, cdef.SectorID)

	odds := h.eng.computeInterviewOdds(modern.InterviewOddsInput{
		Edu:                edu,
		Rep:                rep,
		Unemp:              unemp,
		Career:             cdef,
		RemoteTier:         remoteTier,
		ChronicBurnout:     pc.ChronicBurnout,
		Innate:             pc.Innate,
		CongenitalTraits:   pc.CongenitalTraits,
		EarnedTraits:       pc.EarnedTraits,
		MajorMatch:         mm,
		ExpMatch:           expMatch,
		CredBonus:          h.eng.careerCredentialBonus(cdef, activeTags) + extraCred,
		PublicationsCount:  pc.PublicationsCount,
		UniTierHiringDelta: modern.UniTierHiringDeltaForWorkISO(pc.EarnedDegrees, cdef.Rung, tCC.ISO3),
		VeteranHiringBonus: modern.VeteranInterviewBonus(actor.Tags, tCC.ISO3, jobTrack),
		PrepBonus:          0,
		PitchDelta:         0,
		CriminalLogDelta:   crimDelta,
		LanguageLogDelta:   langDelta,
		UnionBonus:         unionBonus,
	})

	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}

	roleRef := kernel.NewTextRef(cdef.NameKey, nil)
	salFmt := h.eng.FormatDisplayMoney(salary, tCC.Currency)
	perMoRef := kernel.NewTextRef("modern.delta.per_month", map[string]kernel.ParamValue{"Amount": kernel.StrParam(salFmt)})
	noOfferRef := kernel.NewTextRef("modern.delta.no_offer", nil)
	failDeltaRef := kernel.NewTextRef("modern.delta.interview_failed", nil)
	return ActionPlan{
		CommandType: CmdApplyJob,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", actor.BaseStats["core:stat:stress"]),
			After:  fmt.Sprintf("%.0f", clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)),
			Delta:  "+3",
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      odds.BaseRate,
			Factors:       dtoFactors,
			FinalOdds:     odds.FinalOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.interview", nil),
			Before:   "-",
			After:    salFmt + "/month",
			AfterRef: &perMoRef,
			Delta:    h.eng.RenderTextRef("en", roleRef),
			DeltaRef: &roleRef,
		}},
		OnFailure: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.job", nil),
			Before:   "-",
			After:    "No offer",
			AfterRef: &noOfferRef,
			Delta:    "Rejected at panel (+1 Education)",
			DeltaRef: &failDeltaRef,
		}},
		InternalData: applyJobPlan{
			ActorID:         actor.ID,
			CareerDef:       cdef,
			FirmID:          firmID,
			TargetCityID:    targetCityID,
			TargetCountryID: tCity.CountryID,
			Currency:        tCC.Currency,
			RemoteTier:      remoteTier,
			MonthlySalary:   salary,
			FinalOdds:       odds.FinalOdds,
		},
	}, nil
}

func (h *applyJobHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applyJobPlan)
	if !ok {
		return fmt.Errorf("%w: invalid apply_job plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)

	// Hybrid Pipeline (v0.8.0 Decision A4): targeted vacancy application queues Stage 1 Recruiter Screen
	// for the next monthly tick, unifying all hiring cleanly under the 3-stage interview loop!
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if hasPC {
		pc.ActiveInterview = &modern.InterviewState{
			Stage:           "screen_queued",
			CareerDefID:     p.CareerDef.ID,
			FirmID:          p.FirmID,
			TargetCityID:    p.TargetCityID,
			TargetCountryID: p.TargetCountryID,
			RemoteTier:      p.RemoteTier,
			Currency:        p.Currency,
			EstSalary:       p.MonthlySalary,
			ScheduledTick:   ws.Clock.Tick,
			TargetedApply:   true,
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
	}
	return nil
}

// --- 7. Relocate (with Exit Tax on departing high-wealth residents) ---

type RelocatePayload struct {
	TargetCityID    kernel.EntityID `json:"target_city_id"`
	PartnerPlan     string          `json:"partner_plan,omitempty"` // "" | "move_together" | "long_distance" | "split_up"
	AccompanyFamily bool            `json:"accompany_family,omitempty"`
}

type relocatePlan struct {
	ActorID          kernel.EntityID
	FromCountryID    kernel.EntityID
	FromTreasuryID   kernel.EntityID
	FromHHPool       kernel.EntityID
	FromCurrency     kernel.ResourceID
	TargetCityID     kernel.EntityID
	TargetCountryID  kernel.EntityID
	TargetCurrency   kernel.ResourceID
	TargetHHPool     kernel.EntityID
	MovingCostLocal  kernel.Amount
	ExitTaxFromLocal kernel.Amount
	DepthUSD         kernel.Amount
	PartnerPlan      string
	AccompanyFamily  bool
	PartnerID        kernel.EntityID
	PartnerRelID     kernel.RelationID
	PartnerMoveOdds  float64
	OldLeaseID       kernel.ContractID
	LeaseCloseNet    kernel.Amount // >0 Actor pays break/arrears, <0 FromHHPool refunds deposit
}

type relocateHandler struct{ eng *Engine }

func (h *relocateHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RelocatePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, _, fromCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot relocate while incarcerated",
		}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot relocate during compulsory military service",
		}
	}
	if p.TargetCityID == pc.ResidenceCityID {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: fmt.Sprintf("already residing in city %d", p.TargetCityID),
		}
	}
	tCityEnt := state.Entities.Get(p.TargetCityID)
	if tCityEnt == nil || tCityEnt.Kind != kernel.KindCity {
		return ActionPlan{}, fmt.Errorf("%w: unknown target city %d", ErrInvalidCommand, p.TargetCityID)
	}
	tCity, ok, _ := kernel.GetComponent[modern.CityComponent](tCityEnt, h.eng.Components, modern.CompCity)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing city component", ErrInvalidCommand)
	}
	tCountryEnt := state.Entities.Get(tCity.CountryID)
	tCC, ok, _ := kernel.GetComponent[modern.CountryComponent](tCountryEnt, h.eng.Components, modern.CompCountry)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing country component", ErrInvalidCommand)
	}

	tgt, okTgt := mobilityTargetFromEntity(state, h.eng.Components, p.TargetCityID)
	if !okTgt {
		return ActionPlan{}, fmt.Errorf("%w: missing city mobility target", ErrInvalidCommand)
	}
	quote := h.eng.EstimateCityMobilityQuote(state, actor.ID, tgt)
	if quote.VisaStatus == modern.VisaStatusVisaRequired || quote.VisaStatus == modern.VisaStatusSanctioned {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: quote.BlockReason,
		}
	}
	movingCost := quote.MoveCostLocal
	partnerPlan := p.PartnerPlan
	if partnerPlan != "" && partnerPlan != "move_together" && partnerPlan != "long_distance" && partnerPlan != "split_up" {
		return ActionPlan{}, fmt.Errorf("%w: unknown relocate partner_plan %q", ErrInvalidCommand, p.PartnerPlan)
	}
	accompanyFamily := p.AccompanyFamily || partnerPlan == "move_together"
	if p.AccompanyFamily && partnerPlan == "" {
		partnerPlan = "move_together"
	}
	if tCity.CountryID != pc.ResidenceCountryID && accompanyFamily && len(collectAccompanyingFamilyIDsForISO(state, h.eng.Components, actor.ID, tCC.ISO3)) > 0 {
		movingCost = kernel.Amount(math.Round(float64(movingCost) * modern.FamilyFinancialMultiplier(true)))
	}
	exitTaxFromLocal := quote.EstExitTaxLocal

	var oldLeaseID kernel.ContractID
	var leaseCloseNet kernel.Amount
	if pc.PrimaryLeaseContractID != 0 {
		if lc := state.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			oldLeaseID = lc.ID
			var breakFee kernel.Amount
			if state.Clock.Tick < pc.LeaseLockUntilTick {
				breakFee = lc.Amount * 2
			}
			leaseCloseNet = breakFee + lc.ArrearsAmount - pc.LeaseDepositHeld
		}
	}

	if !canAffordWithAutoFX(state, actor.ID, tCC.Currency, fromCC.Currency, movingCost) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: movingCost,
			RequiredCcy:   tCC.Currency,
			Detail:        "insufficient funds for relocation",
		}
	}
	fromCityName := fmt.Sprintf("%d", pc.ResidenceCityID)
	if fEnt := state.Entities.Get(pc.ResidenceCityID); fEnt != nil {
		fromCityName = h.eng.RenderTextRef("en", fEnt.NameRef)
	}
	toCityName := h.eng.RenderTextRef("en", tCityEnt.NameRef)
	deltas := []PlanDelta{{
		Label:     kernel.NewTextRef("modern.delta.city", nil),
		Before:    fromCityName,
		BeforeRef: entityNameRefPtr(state, pc.ResidenceCityID),
		After:     toCityName,
		AfterRef:  &tCityEnt.NameRef,
		Delta:     "-" + h.eng.FormatDisplayMoney(movingCost, tCC.Currency),
	}}
	if exitTaxFromLocal > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.exit_tax", nil),
			Before: h.eng.FormatDisplayMoney(0, fromCC.Currency),
			After:  h.eng.FormatDisplayMoney(exitTaxFromLocal, fromCC.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(exitTaxFromLocal, fromCC.Currency),
		})
	}
	pRel, pEnt := activeHouseholdPartnerRel(state, h.eng.Components, actor.ID)
	var pID kernel.EntityID
	var pRelID kernel.RelationID
	oddsDTO := &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true}
	moveOdds := 1.0
	if pRel != nil && pEnt != nil {
		pID = pEnt.ID
		pRelID = pRel.ID
		if partnerPlan == "move_together" {
			pPC, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, h.eng.Components, modern.CompPerson)
			pCar, hasPCar, _ := kernel.GetComponent[modern.CareerComponent](pEnt, h.eng.Components, modern.CompCareer)
			pRung := 0
			if hasPCar && pCar.EmployerID != 0 {
				pRung = pCar.Rung
			}
			wageRatio := 1.0
			if fromCityEnt := state.Entities.Get(pc.ResidenceCityID); fromCityEnt != nil {
				if fc, okF, _ := kernel.GetComponent[modern.CityComponent](fromCityEnt, h.eng.Components, modern.CompCity); okF && fc.MedianFormalWage > 0 {
					wageRatio = float64(tCity.MedianFormalWage) / float64(fc.MedianFormalWage)
				}
			}
			res := modern.ComputePartnerRelocateOdds(modern.RelationStage(pRel), pRel.Strength, wageRatio, pRung, pPC.Traits)
			moveOdds = res.FinalOdds
			oddsDTO = oddsFromResult(h.eng, "en", res)
		}
	}

	return ActionPlan{
		CommandType:      CmdRelocate,
		GuaranteedDeltas: deltas,
		Odds:             oddsDTO,
		InternalData: relocatePlan{
			ActorID:          actor.ID,
			FromCountryID:    pc.ResidenceCountryID,
			FromTreasuryID:   fromCC.TreasuryID,
			FromHHPool:       fromCC.HouseholdPoolID,
			FromCurrency:     fromCC.Currency,
			TargetCityID:     p.TargetCityID,
			TargetCountryID:  tCity.CountryID,
			TargetCurrency:   tCC.Currency,
			TargetHHPool:     tCC.HouseholdPoolID,
			MovingCostLocal:  movingCost,
			ExitTaxFromLocal: exitTaxFromLocal,
			DepthUSD:         tCity.MonthlyDepthUSD,
			PartnerPlan:      partnerPlan,
			AccompanyFamily:  accompanyFamily,
			PartnerID:        pID,
			PartnerRelID:     pRelID,
			PartnerMoveOdds:  moveOdds,
			OldLeaseID:       oldLeaseID,
			LeaseCloseNet:    leaseCloseNet,
		},
	}, nil
}

func (h *relocateHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(relocatePlan)
	if !ok {
		return fmt.Errorf("%w: invalid relocate plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TargetHHPool, p.TargetCurrency, p.FromCurrency, p.MovingCostLocal, depth, "relocate:move"); err != nil {
		return err
	}
	if p.ExitTaxFromLocal > 0 && p.FromTreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.FromTreasuryID, p.FromCurrency, p.FromCurrency, p.ExitTaxFromLocal, depth, "relocate:exit_tax"); err == nil {
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.exit_tax", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(p.FromCountryID),
			}), nil)
		}
	}

	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.ResidenceCityID = p.TargetCityID
	pc.SettledMonthsInCity = 0
	if pc.ResidenceCountryID != p.TargetCountryID {
		pc.ResidenceCountryID = p.TargetCountryID
		pc.ResidencyMonths = 0 // resets consecutive stay streak while preserving cumulative CountryStayMonths
		modern.RecordRecentMove(&pc, ws.Clock.Tick)
		tISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID)
		syncForeignUnionTagsOnCountryMove(ws, ctx.Components, p.ActorID, tISO)
		for _, v := range append([]modern.VisaRecord(nil), pc.ActiveVisas...) {
			if v.Kind == modern.VisaAsylum && v.AsylumOriginISO3 != "" && strings.EqualFold(v.AsylumOriginISO3, tISO) {
				modern.RemoveVisaRecord(&pc, v.CountryISO3, modern.VisaAsylum)
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_forfeited_origin", map[string]kernel.ParamValue{
					"Country": kernel.EntityParam(p.TargetCountryID),
				}), nil)
			}
		}
	}
	cleanupActorCityRelocationHousingAndJob(ws, ctx.Components, h.eng, actor, &pc, p.TargetCityID, p.TargetCountryID, p.OldLeaseID, p.LeaseCloseNet, p.FromHHPool, p.FromCurrency, depth)
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	if pc.JobSearchActive || len(pc.JobBoardDefIDs) > 0 {
		h.eng.refreshJobBoard(ws, actor, &pc, activeCar, "job_search_relocate")
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	if p.TargetCountryID != p.FromCountryID {
		h.eng.checkBorderDraftEvasionArrest(ctx, actor, &pc, p.TargetCountryID)
	}
	if tISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID); p.TargetCountryID != p.FromCountryID && p.AccompanyFamily && len(collectAccompanyingFamilyIDsForISO(ws, ctx.Components, p.ActorID, tISO)) > 0 {
		moveAccompanyingFamily(ctx, p.ActorID, &pc, tISO, p.TargetCountryID, p.TargetCityID)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	} else if p.PartnerID != 0 {
		if pRel := ws.Graph.Get(p.PartnerRelID); pRel != nil {
			if pRel.Meta == nil {
				pRel.Meta = make(map[string]float64)
			}
			pEnt := ws.Entities.Get(p.PartnerID)
			switch p.PartnerPlan {
			case "move_together":
				partnerCanMove := true
				if p.TargetCountryID != p.FromCountryID && pEnt != nil && (pRel.Kind == kernel.RelSpouse || pRel.Kind == kernel.RelCivilPartner) {
					if pPC, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP && modern.IsSameSexCouple(pc, pPC) {
						tISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID)
						if _, visaElig := modern.EvaluateForeignUnionOnRelocation(tISO, true, pRel.Kind == kernel.RelSpouse); !visaElig {
							pCit := resolveCountryISO3(ws, ctx.Components, pPC.CitizenshipCountryID)
							pAV := modern.FindActiveVisa(pPC.ActiveVisas, tISO, ws.Clock.Tick)
							if !modern.HasCitizenship(pPC, pCit, tISO) && pAV == nil {
								partnerCanMove = false
							}
						}
					}
				}
				rng := kernel.SplitRNG(ws.Seed, "relocate_partner", p.PartnerID, ws.Clock.Tick)
				if partnerCanMove && pEnt != nil && pEnt.Alive && rng.Float64() < p.PartnerMoveOdds {
					if pPC, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP {
						oldPartnerCity := pPC.ResidenceCityID
						pPC.ResidenceCityID = p.TargetCityID
						pPC.ResidenceCountryID = p.TargetCountryID
						_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompPerson, pPC)
						if pCar, okC, _ := kernel.GetComponent[modern.CareerComponent](pEnt, ctx.Components, modern.CompCareer); okC && pCar.EmployerID != 0 && pCar.RemoteTier == modern.RemoteOnsite {
							pPC.CareerHistory = modern.RecordCareerHistoryTick(pPC.CareerHistory, pCar, ws.Clock.Tick, 0)
							for _, eEmp := range ws.Graph.Outgoing(pEnt.ID, kernel.RelEmployedBy) {
								ws.Graph.Remove(eEmp.ID)
							}
							pCar.EmployerID = 0
							pCar.MonthlySalary = 0
							pCar.Rung = 0
							_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompCareer, pCar)
							_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompPerson, pPC)
						}
						// Relocate co-residing minor children atomically.
						for _, ce := range ws.Graph.Outgoing(p.ActorID, kernel.RelChild) {
							if ch := ws.Entities.Get(ce.To); ch != nil && ch.Alive {
								if cPC, okCh, _ := kernel.GetComponent[modern.PersonComponent](ch, ctx.Components, modern.CompPerson); okCh && cPC.AgeYears < 18 && cPC.ResidenceCityID == oldPartnerCity {
									cPC.ResidenceCityID = p.TargetCityID
									cPC.ResidenceCountryID = p.TargetCountryID
									_ = kernel.SetComponent(ch, ctx.Components, modern.CompPerson, cPC)
								}
							}
						}
					}
					modern.RemoveRelationTag(pRel, "ldr")
					pRel.Meta[modern.MetaLDRMonths] = 0
					pRel.Meta[modern.MetaStrain] = clampFloat(pRel.Meta[modern.MetaStrain]+12, 0, 100)
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.partner_moved_together", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.PartnerID)}), nil)
				} else {
					modern.SetRelationTag(pRel, "ldr")
					pRel.Meta[modern.MetaStrain] = clampFloat(pRel.Meta[modern.MetaStrain]+6, 0, 100)
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.partner_declined_move", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.PartnerID)}), nil)
				}
			case "split_up":
				if pRel.Kind == kernel.RelSpouse {
					modern.SetRelationStage(pRel, modern.StageSeparated, ws.Clock.Tick)
				} else {
					ws.Graph.Remove(pRel.ID)
					ws.Graph.Add(kernel.Relation{From: p.ActorID, To: p.PartnerID, Kind: kernel.RelExPartner, Symmetric: true, Strength: 35, Tags: []string{modern.StageBrokenUp}, CreatedAt: ws.Clock.Tick})
				}
			default: // "" or "long_distance"
				if pEnt != nil {
					if pPC, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP && pPC.ResidenceCityID != p.TargetCityID {
						modern.SetRelationTag(pRel, "ldr")
					}
				}
			}
		}
	}

	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{
		"City":    kernel.EntityParam(p.TargetCityID),
		"Country": kernel.EntityParam(p.TargetCountryID),
	}), nil)
	return nil
}

// --- 8. AcceptOpportunity & PinOpportunity ---

type OpportunityPayload struct {
	OpportunityID   string `json:"opportunity_id"`
	ChoiceID        string `json:"choice_id,omitempty"` // "full" (default), "light", or "pass"
	AccompanyFamily bool   `json:"accompany_family,omitempty"`
}

type acceptOppPlan struct {
	ActorID         kernel.EntityID
	Index           int
	Opp             kernel.Opportunity
	ChoiceID        string
	AccompanyFamily bool
	EffectivePrice  kernel.Amount
	ResCcy          kernel.ResourceID
	TargetCountryID kernel.EntityID
	HHPoolID        kernel.EntityID
	DepthUSD        kernel.Amount
	MedianWage      kernel.Amount
	FinalOdds       float64
}

type acceptOpportunityHandler struct{ eng *Engine }

func (h *acceptOpportunityHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p OpportunityPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	if len(state.PendingInterrupts) > 0 {
		return ActionPlan{}, ErrPendingInterrupt
	}
	choiceID := p.ChoiceID
	if choiceID == "" {
		choiceID = "full"
	}
	switch choiceID {
	case "full", "light", "pass":
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown opportunity choice %q", ErrInvalidCommand, choiceID)
	}
	actor, pcRes, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	idx := -1
	for i, o := range state.Opportunities {
		if o.ID == p.OpportunityID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ActionPlan{}, fmt.Errorf("%w: unknown opportunity %q", ErrInvalidCommand, p.OpportunityID)
	}
	opp := state.Opportunities[idx]
	tCity := city
	tCC := cc
	targetCountryID := pcRes.ResidenceCountryID
	if opp.TargetID != 0 {
		if tCityEnt := state.Entities.Get(opp.TargetID); tCityEnt != nil && tCityEnt.Alive {
			if tc, okTC, _ := kernel.GetComponent[modern.CityComponent](tCityEnt, h.eng.Components, modern.CompCity); okTC {
				tCity = tc
				if tc.CountryID != 0 {
					if tCountryEnt := state.Entities.Get(tc.CountryID); tCountryEnt != nil && tCountryEnt.Alive {
						if tCountry, okCty, _ := kernel.GetComponent[modern.CountryComponent](tCountryEnt, h.eng.Components, modern.CompCountry); okCty {
							tCC = tCountry
							targetCountryID = tc.CountryID
						}
					}
				}
			}
		}
	}
	effectivePrice := opp.Price
	switch choiceID {
	case "pass":
		effectivePrice = 0
	case "light":
		effectivePrice = opp.Price / 2
	}
	if effectivePrice > 0 && !canAffordWithAutoFX(state, actor.ID, opp.Resource, cc.Currency, effectivePrice) {
		return ActionPlan{}, fmt.Errorf("%w: insufficient funds for opportunity %q", ErrInvalidCommand, opp.ID)
	}

	oddsDTO := &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true}
	finalOdds := 1.0
	if choiceID == "full" && (opp.Kind == "micro_venture" || opp.Kind == "cofounder_pitch" || opp.Kind == "headhunter_pitch" || opp.Kind == "research_fellowship") {
		edu := actor.BaseStats["core:stat:education"]
		pcActor, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
		baseRate := 0.68
		switch opp.Kind {
		case "cofounder_pitch":
			baseRate = 0.56
		case "headhunter_pitch":
			baseRate = 0.60
		case "research_fellowship":
			baseRate = 0.54
		}
		facs := []statsdb.OddsFactor{
			{LabelKey: "modern.odds.skill_fit", Delta: clampFloat((edu-35)*0.005, -0.12, 0.22)},
		}
		if lb := modern.LuckOddsBias(pcActor.Innate, pcActor.CongenitalTraits); lb != 0 {
			facs = append(facs, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: lb})
		}
		res := statsdb.ComputeOdds(baseRate, facs)
		finalOdds = res.FinalOdds
		dtoFacs := make([]wire.OddsFactorDTO, 0, len(res.Factors))
		for _, f := range res.Factors {
			dtoFacs = append(dtoFacs, wire.OddsFactorDTO{
				Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
				Delta:  f.Delta,
			})
		}
		oddsDTO = &wire.OddsBreakdownDTO{
			BaseRate:      res.BaseRate,
			FinalOdds:     res.FinalOdds,
			Deterministic: false,
			Factors:       dtoFacs,
		}
	}

	var deltas []PlanDelta
	if choiceID == "pass" {
		curStress := actor.BaseStats["core:stat:stress"]
		deltas = []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", curStress),
			After:  fmt.Sprintf("%.0f", curStress),
			Delta:  "0",
		}}
	} else {
		balBefore := state.Ledger.Balance(actor.ID, opp.Resource)
		deltaStr := "Free"
		deltaRef := bilingualRef("Free", "Бесплатно")
		if effectivePrice > 0 {
			deltaStr = "-" + h.eng.FormatDisplayMoney(effectivePrice, opp.Resource)
			deltaRef = nil
		}
		deltas = []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(opp.Resource))}),
			Before:   h.eng.FormatDisplayMoney(balBefore, opp.Resource),
			After:    h.eng.FormatDisplayMoney(balBefore-effectivePrice, opp.Resource),
			Delta:    deltaStr,
			DeltaRef: deltaRef,
		}}
	}

	scaledMedianWage := modern.ScaledNominalAmount(tCity.MedianFormalWage, tCC.CPIIndex, state.RedenomFactor[tCC.Currency])
	return ActionPlan{
		CommandType:      CmdAcceptOpportunity,
		GuaranteedDeltas: deltas,
		Odds:             oddsDTO,
		InternalData: acceptOppPlan{
			ActorID:         actor.ID,
			Index:           idx,
			Opp:             opp,
			ChoiceID:        choiceID,
			AccompanyFamily: p.AccompanyFamily,
			EffectivePrice:  effectivePrice,
			ResCcy:          tCC.Currency,
			TargetCountryID: targetCountryID,
			HHPoolID:        tCC.HouseholdPoolID,
			DepthUSD:        tCity.MonthlyDepthUSD,
			MedianWage:      scaledMedianWage,
			FinalOdds:       finalOdds,
		},
	}, nil
}

func (h *acceptOpportunityHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(acceptOppPlan)
	if !ok {
		return fmt.Errorf("%w: invalid accept_opportunity plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	// Remove consumed opportunity.
	ws.Opportunities = append(ws.Opportunities[:p.Index], ws.Opportunities[p.Index+1:]...)

	pcStat, hasPCStat, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	kindRef := kernel.RefParam(kernel.NewTextRef("modern.opp_kind."+p.Opp.Kind, nil))
	if p.ChoiceID == "pass" {
		if p.Opp.Kind == "expat_posting" && hasPCStat {
			pcStat.ExpatCooldownUntil = ws.Clock.Tick + 24
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcStat)
		}
		ctx.RecordChronicle("event", kernel.NewTextRef("modern.chron.opportunity_passed", map[string]kernel.ParamValue{
			"Kind": kindRef,
		}), nil)
		return nil
	}

	isFullDirectBiz := (p.Opp.Kind == "franchise_buyout" || p.Opp.Kind == "cofounder_pitch") && p.ChoiceID == "full"
	if p.EffectivePrice > 0 && !isFullDirectBiz {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Opp.Resource, p.ResCcy, p.EffectivePrice, depth, "opp:cost"); err != nil {
			return err
		}
	}

	switch p.Opp.Kind {
	case "micro_venture":
		if p.ChoiceID == "light" {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 3)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 1)
		} else {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
			if ws.RNG.Float64() < p.FinalOdds {
				reward := p.EffectivePrice*2 + p.MedianWage/2
				if reward < 100 {
					reward = 100
				}
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, reward, "opp:micro_venture_payout", true)
				addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3)
			}
		}
	case "skill_grant":
		eduGain := 5.0
		if p.ChoiceID == "light" {
			eduGain = 2.5
		}
		if hasPCStat && pcStat.AgeYears < 18 {
			eduGain = 3.0
			if p.ChoiceID == "light" {
				eduGain = 1.5
			}
		}
		addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", eduGain)
	case "uni_scholarship":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 6)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3)
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
				if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 {
					var stipend kernel.Amount
					if p.HHPoolID != 0 && p.MedianWage > 0 {
						if amt, err := kernel.MulDiv(p.MedianWage, 40, 100); err == nil && amt > 0 {
							stipend = amt
							_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, stipend, "opp:scholarship_stipend", true)
						}
					}
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.scholarship_stipend", map[string]kernel.ParamValue{
						"Amount": kernel.MoneyValParam(stipend, p.Opp.Resource),
					}), nil)
				} else {
					pc.ScholarshipVoucherPct = 1.0
					pc.ScholarshipVoucherExpires = ws.Clock.Tick + 24
					_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.scholarship_awarded", nil), nil)
				}
			}
		}
	case "lab_exchange":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 10)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 8)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
		}
	case "headhunter_pitch":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			if p.HHPoolID != 0 && p.MedianWage > 0 {
				if fee := p.MedianWage * 2 / 5; fee > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, fee, "opp:headhunter_advisory", true)
				}
			}
		} else {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
			if ws.RNG.Float64() < p.FinalOdds {
				roleID := p.Opp.CareerDefID
				if roleID == "" {
					roleID = "software_engineer"
				}
				cdef, hasDef := h.eng.Bundle.Careers[roleID]
				for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
					fEnt := ws.Entities.Get(fid)
					if fEnt == nil || !fEnt.Alive {
						continue
					}
					fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
					if hasF && fc.CityID == p.Opp.TargetID && (!hasDef || fc.SectorID == cdef.SectorID) {
						pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
						hireDef := modern.CareerDef{
							ID:            roleID,
							SectorID:      fc.SectorID,
							TrackID:       fc.SectorID,
							Branch:        modern.BranchCore,
							GradeKey:      "middle",
							Rung:          3,
							BandwidthCost: 46,
							RemoteTier:    modern.RemoteRegional,
						}
						wageMult := 1.35
						if hasDef {
							hireDef = cdef
							wageMult = math.Max(cdef.WageMult, 1.25)
						}
						sal, _ := kernel.MulDiv(p.MedianWage, int64(math.Round(wageMult*100)), 100)
						h.eng.hireActorIntoCareer(ctx, actor, &pc, hireDef, fid, p.Opp.TargetID, p.TargetCountryID, p.Opp.Resource, hireDef.RemoteTier, sal)
						if hiredCar, hasHired, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasHired {
							hiredCar.Performance = 62
							_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, hiredCar)
						}
						break
					}
				}
			}
		}
	case "research_fellowship":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3)
		} else if ws.RNG.Float64() < p.FinalOdds {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 10)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 6)
			if p.HHPoolID != 0 && p.MedianWage > 0 {
				if stipend, _ := kernel.MulDiv(p.MedianWage, 80, 100); stipend > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, stipend, "opp:fellowship_stipend", true)
				}
			}
		}
	case "cofounder_pitch":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
		} else {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)
			if ws.RNG.Float64() < p.FinalOdds {
				// Spawn a persistent Co-Founder Partnership business on CapTable!
				cityID := pcStat.ResidenceCityID
				var cofID kernel.EntityID
				if p.Opp.TargetID != 0 {
					if te := ws.Entities.Get(p.Opp.TargetID); te != nil && te.Alive {
						if te.Kind == kernel.KindPerson && te.ID != p.ActorID {
							cofID = te.ID
						} else if te.Kind == kernel.KindCity {
							cityID = te.ID
						}
					}
				}
				if cofID == 0 {
					rows := h.eng.QueryEligibleCofounders("en", 0)
					if len(rows) > 0 {
						cofID = rows[0].PersonID
					}
				}
				if cofID == 0 {
					cofEnt := ws.Entities.Add(kernel.Entity{
						Kind:  kernel.KindPerson,
						DefID: "modern:person:cofounder",
						NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
							"en": kernel.StrParam("Alex Mercer"),
							"ru": kernel.StrParam("Алексей Мерсер"),
						}),
						CreatedAt: ws.Clock.Tick,
						Alive:     true,
					})
					_ = kernel.SetComponent(cofEnt, ctx.Components, modern.CompPerson, modern.PersonComponent{
						FullNameEN: "Alex Mercer", FullNameRU: "Алексей Мерсер", AgeYears: max(pcStat.AgeYears, 24),
						ResidenceCountryID: p.TargetCountryID, ResidenceCityID: cityID,
					})
					ws.Graph.Add(kernel.Relation{
						From: p.ActorID, To: cofEnt.ID, Kind: kernel.RelColleague, Symmetric: true, Strength: 72,
						Tags: []string{"cofounder"}, CreatedAt: ws.Clock.Tick,
					})
					cofID = cofEnt.ID
				} else {
					for _, kind := range []string{kernel.RelColleague, kernel.RelFriend, kernel.RelMentor, kernel.RelSpouse} {
						for _, rid := range ws.Graph.FindBetween(p.ActorID, cofID, kind) {
							if r := ws.Graph.Get(rid); r != nil {
								modern.SetRelationTag(r, "cofounder")
							}
						}
					}
				}
				selfManagedCnt := 0
				for _, oe := range ws.Graph.Outgoing(p.ActorID, kernel.RelOwns) {
					if be := ws.Entities.Get(oe.To); be != nil && be.Alive && be.Kind == kernel.KindBusiness {
						if bfc, okB, _ := kernel.GetComponent[modern.FirmComponent](be, ctx.Components, modern.CompFirm); okB && !bfc.HasGM {
							selfManagedCnt++
						}
					}
				}
				biz := ws.Entities.Add(kernel.Entity{
					Kind:  kernel.KindBusiness,
					DefID: "modern:business:tech",
					NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
						"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector.tech", nil)),
						"City":   kernel.EntityParam(cityID),
					}),
					CreatedAt: ws.Clock.Tick,
					Alive:     true,
				})
				if p.EffectivePrice > 0 {
					if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, biz.ID, p.Opp.Resource, p.ResCcy, p.EffectivePrice, depth, "opp:cofounder_seed"); err != nil {
						return err
					}
				}
				coSeed := max(p.EffectivePrice, p.MedianWage)
				poolID := h.eng.CapPoolID
				if poolID == 0 {
					poolID = p.HHPoolID
				}
				if coSeed > 0 && poolID != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, poolID, biz.ID, p.Opp.Resource, coSeed, "business:cofounder_buyin", true)
				}
				fcCof := modern.FirmComponent{
					CityID:       cityID,
					SectorID:     "tech",
					Currency:     p.Opp.Resource,
					Headcount:    5,
					PlayerOwned:  true,
					HasGM:        selfManagedCnt >= 2,
					SeedCapital:  p.EffectivePrice,
					Productivity: 1.15,
					MarketShare:  0.06,
				}
				modern.NormalizeCapTable(&fcCof, p.ActorID)
				modern.ApplyDilution(&fcCof, p.ActorID, modern.EquityHolder{
					HolderID:          cofID,
					Role:              modern.EquityRoleCofounder,
					EquityBps:         4000,
					InvestedPrincipal: coSeed,
					VestStartTick:     ws.Clock.Tick,
					VestCliffMonths:   modern.CofounderVestCliffMonths,
					VestTotalMonths:   modern.CofounderVestTotalMonths,
					JoinedAt:          ws.Clock.Tick,
					Active:            true,
				})
				_ = kernel.SetComponent(biz, ctx.Components, modern.CompFirm, fcCof)
				ws.Graph.Add(kernel.Relation{From: p.ActorID, To: biz.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
				ws.Graph.Add(kernel.Relation{From: biz.ID, To: cityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
				addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 6)
			} else if p.EffectivePrice > 0 && p.HHPoolID != 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Opp.Resource, p.ResCcy, p.EffectivePrice, depth, "opp:cost"); err != nil {
					return err
				}
			}
		}
	case "franchise_buyout":
		if p.ChoiceID == "light" {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 3)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			pct := int64(70)
			if ws.RNG.Float64() < p.FinalOdds {
				pct = 120
			}
			if retAmt, _ := kernel.MulDiv(p.EffectivePrice, pct, 100); retAmt > 0 && p.HHPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, retAmt, "opp:franchise_yield", true)
			}
		} else {
			biz := ws.Entities.Add(kernel.Entity{
				Kind:  kernel.KindBusiness,
				DefID: "modern:business:consumer",
				NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
					"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector.consumer", nil)),
					"City":   kernel.EntityParam(p.Opp.TargetID),
				}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			fcFr := modern.FirmComponent{
				CityID:       p.Opp.TargetID,
				SectorID:     "consumer",
				Currency:     p.Opp.Resource,
				Headcount:    6,
				PlayerOwned:  true,
				HasGM:        true,
				SeedCapital:  p.EffectivePrice,
				Productivity: 1.2,
			}
			modern.NormalizeCapTable(&fcFr, p.ActorID)
			_ = kernel.SetComponent(biz, ctx.Components, modern.CompFirm, fcFr)
			ws.Graph.Add(kernel.Relation{From: p.ActorID, To: biz.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
			ws.Graph.Add(kernel.Relation{From: biz.ID, To: p.Opp.TargetID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
			if p.EffectivePrice > 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, biz.ID, p.Opp.Resource, p.ResCcy, p.EffectivePrice, depth, "opp:franchise_seed"); err != nil {
					return err
				}
			}
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 5)
		}
	case "expat_posting":
		humMult := 1.0
		if hasPCStat && hasEarnedFaculty(pcStat.EarnedDegrees, "humanities_languages") {
			humMult = 1.12
		}
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 5*humMult)
			if fee, _ := kernel.MulDiv(p.MedianWage, int64(math.Round(40*humMult)), 100); fee > 0 && p.HHPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, fee, "opp:expat_remote", true)
			}
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 10*humMult)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 5*humMult)
			if stipend, _ := kernel.MulDiv(p.MedianWage, int64(math.Round(120*humMult)), 100); stipend > 0 && p.HHPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, stipend, "opp:expat_stipend", true)
			}
			if hasPCStat && p.Opp.TargetID != 0 && p.TargetCountryID != 0 && p.TargetCountryID != pcStat.ResidenceCountryID {
				tgtISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID)
				citISO := resolveCountryISO3(ws, ctx.Components, pcStat.CitizenshipCountryID)
				pcStat.ResidenceCountryID = p.TargetCountryID
				pcStat.ResidenceCityID = p.Opp.TargetID
				pcStat.ResidencyMonths = 0
				pcStat.SettledMonthsInCity = 0
				modern.RecordRecentMove(&pcStat, ws.Clock.Tick)
				clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, 0, p.Opp.TargetID)

				vKind := modern.VisaSkilledWork
				var sectorID string
				var mncGroupID string
				var sponsorFirmID kernel.EntityID
				car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
				if hasCar && car.EmployerID != 0 {
					sectorID = car.SectorID
					if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
						if empFC, okF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, ctx.Components, modern.CompFirm); okF && empFC.MNCGroupID != "" {
							vKind = modern.VisaICT
							mncGroupID = empFC.MNCGroupID
						}
					}
					var sisterFallback kernel.EntityID
					for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
						fEnt := ws.Entities.Get(fid)
						if fEnt == nil || !fEnt.Alive {
							continue
						}
						fFC, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
						if !okF || fFC.CityID != p.Opp.TargetID {
							continue
						}
						if mncGroupID != "" && fFC.MNCGroupID == mncGroupID {
							sponsorFirmID = fid
							break
						}
						if fFC.SectorID == car.SectorID && sponsorFirmID == 0 {
							sponsorFirmID = fid
						}
						if sisterFallback == 0 {
							sisterFallback = fid
						}
					}
					if sponsorFirmID == 0 {
						sponsorFirmID = sisterFallback
					}
					if sponsorFirmID != 0 {
						for _, edge := range ws.Graph.Outgoing(p.ActorID, kernel.RelEmployedBy) {
							ws.Graph.Remove(edge.ID)
						}
						ws.Graph.Add(kernel.Relation{From: p.ActorID, To: sponsorFirmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
						oldFX := ws.Ledger.FXRates[car.Currency]
						newCcy := p.ResCcy
						if newCcy == "" {
							newCcy = p.Opp.Resource
						}
						oldSalBase := car.BaseMonthlySalary
						if oldSalBase <= 0 {
							oldSalBase = car.MonthlySalary
						}
						var oldSalFX kernel.Amount
						if oldFX > 0 {
							oldSalFX = modern.ConvertCurrencyFX(ws, oldSalBase, car.Currency, newCcy)
						}
						roleSal := p.MedianWage
						if cdef, okDef := h.eng.Bundle.Careers[car.CareerDefID]; okDef && cdef.WageMult > 0 {
							roleSal, _ = kernel.MulDiv(p.MedianWage, int64(math.Round(cdef.WageMult*100)), 100)
						}
						newSal, moStipend := modern.ComputeExpatSalary(roleSal, oldSalFX, p.MedianWage)
						if newSal < 100 {
							newSal = 100
						}
						car.CumulativeMNCMonths += car.TenureMonths
						car.TenureMonths = 0
						car.EmployerID = sponsorFirmID
						car.EmployerCityID = p.Opp.TargetID
						car.EmployerCountryID = p.TargetCountryID
						car.Currency = newCcy
						car.MonthlySalary = newSal
						car.BaseMonthlySalary = newSal
						car.ExpatStipendMonthly = moStipend
						car.ExpatStipendMonthsLeft = 24
						_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, car)
					}
				}

				if !modern.HasCitizenship(pcStat, citISO, tgtISO) {
					hasBloc, _ := modern.SharesMobilityBloc(modern.EffectiveCitizenships(pcStat, citISO), tgtISO)
					if !hasBloc {
						edu := actor.BaseStats["core:stat:education"]
						_, flatRate, taxDurMo, _ := modern.AutoExpatTaxRegimeForArrival(tgtISO, sectorID, edu, vKind)
						var taxUntil kernel.Tick
						if taxDurMo > 0 {
							taxUntil = ws.Clock.Tick + kernel.Tick(taxDurMo)
						}
						var depIDs []kernel.EntityID
						if p.AccompanyFamily {
							depIDs = collectAccompanyingFamilyIDs(ws, ctx.Components, p.ActorID)
						}
						modern.UpsertVisaRecord(&pcStat, modern.VisaRecord{
							CountryISO3:         tgtISO,
							CountryID:           p.TargetCountryID,
							Kind:                vKind,
							SponsorFirmID:       sponsorFirmID,
							DependentIDs:        depIDs,
							GrantedAtTick:       ws.Clock.Tick,
							ExpiresAtTick:       ws.Clock.Tick + 36,
							RenewableLeft:       1,
							WorkRight:           modern.WorkRightEmployerBound,
							ExpatTaxActiveUntil: taxUntil,
							ExpatFlatTaxRate:    flatRate,
						})
					}
				}
				if p.AccompanyFamily {
					moveAccompanyingFamily(ctx, p.ActorID, &pcStat, tgtISO, p.TargetCountryID, p.Opp.TargetID)
				}
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcStat)
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.expat_posting_relocated", map[string]kernel.ParamValue{
					"City":    kernel.EntityParam(p.Opp.TargetID),
					"Country": kernel.EntityParam(p.TargetCountryID),
				}), nil)
			}
		}
	case "business_trip":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 2)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
				car.Performance = clampFloat(car.Performance+3, 0, 100)
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, car)
			}
			if perDiem, _ := kernel.MulDiv(p.MedianWage, 20, 100); perDiem > 0 && p.HHPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, perDiem, "opp:business_trip", true)
			}
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.business_trip_completed", map[string]kernel.ParamValue{
				"City": kernel.EntityParam(p.Opp.TargetID),
			}), nil)
		}
	case "cultural_exchange":
		humMult := 1.0
		if hasPCStat && hasEarnedFaculty(pcStat.EarnedDegrees, "humanities_languages") {
			humMult = 1.12
		}
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3*humMult)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
			if hasPCStat && p.TargetCountryID != 0 && p.TargetCountryID != pcStat.ResidenceCountryID {
				tgtISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID)
				if lp := modern.CountryLanguageProfileForISO(tgtISO); len(lp.PrimaryLangs) > 0 {
					if pcStat.LanguageFluencies == nil {
						pcStat.LanguageFluencies = make(map[string]float64, 4)
					}
					hostL := lp.PrimaryLangs[0]
					nextL := math.Min(100.0, pcStat.LanguageFluencies[hostL]+4.0)
					pcStat.LanguageFluencies[hostL] = nextL
					modern.RecordB2Achieved(&pcStat, hostL, nextL)
					_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcStat)
				}
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.cultural_exchange_local", nil), nil)
			}
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 5*humMult)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 6*humMult)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-6, 0, 100)
			if hasPCStat && p.Opp.TargetID != 0 && p.TargetCountryID != 0 && p.TargetCountryID != pcStat.ResidenceCountryID {
				tgtISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID)
				durMo := 12
				if pcStat.EnrolledDegree != "" && pcStat.AgeYears <= 29 {
					durMo = 4
				} else if !slices.Contains(pcStat.UsedWorkingHolidays, tgtISO) {
					pcStat.UsedWorkingHolidays = append(pcStat.UsedWorkingHolidays, tgtISO)
				}
				pcStat.ResidenceCountryID = p.TargetCountryID
				pcStat.ResidenceCityID = p.Opp.TargetID
				pcStat.ResidencyMonths = 0
				pcStat.SettledMonthsInCity = 0
				pcStat.WHVMonthsAbroad = 0
				pcStat.WHVCurrentEmployerID = 0
				pcStat.WHVCurrentEmployerMonths = 0
				modern.RecordRecentMove(&pcStat, ws.Clock.Tick)
				clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, 0, p.Opp.TargetID)
				if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
					if car.RemoteTier == modern.RemoteOnsite || car.RemoteTier == modern.RemoteDomestic {
						pcStat.CareerHistory = modern.RecordCareerHistoryTick(pcStat.CareerHistory, car, ws.Clock.Tick, 0)
						for _, edge := range ws.Graph.Outgoing(p.ActorID, kernel.RelEmployedBy) {
							ws.Graph.Remove(edge.ID)
						}
						_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, modern.CareerComponent{})
					}
				}
				modern.UpsertVisaRecord(&pcStat, modern.VisaRecord{
					CountryISO3:   tgtISO,
					CountryID:     p.TargetCountryID,
					Kind:          modern.VisaWorkingHoliday,
					GrantedAtTick: ws.Clock.Tick,
					ExpiresAtTick: ws.Clock.Tick + kernel.Tick(durMo),
					WorkRight:     modern.WorkRightSeasonal,
				})
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcStat)
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.cultural_exchange_abroad", map[string]kernel.ParamValue{
					"City":   kernel.EntityParam(p.Opp.TargetID),
					"Months": kernel.IntParam(int64(durMo)),
				}), nil)
			}
		}
	case "community_project":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 8)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 2)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		}
	case "school_club":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 2)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 2)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
		}
	case "job_offer":
		if p.ChoiceID == "light" {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-1, 0, 100)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			if p.HHPoolID != 0 && p.MedianWage > 0 {
				fee := p.MedianWage / 3
				if fee > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, fee, "opp:advisory_fee", true)
				}
			}
		} else {
			roleID := p.Opp.CareerDefID
			cdef, hasDef := h.eng.Bundle.Careers[roleID]
			for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
				fEnt := ws.Entities.Get(fid)
				if fEnt == nil || !fEnt.Alive {
					continue
				}
				fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
				if hasF && fc.CityID == p.Opp.TargetID && (!hasDef || fc.SectorID == cdef.SectorID) {
					pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
					hireDef := modern.CareerDef{
						ID:            "direct_offer",
						SectorID:      fc.SectorID,
						TrackID:       fc.SectorID,
						Branch:        modern.BranchCore,
						GradeKey:      "middle",
						Rung:          1,
						BandwidthCost: 44,
						RemoteTier:    modern.RemoteOnsite,
					}
					wageMult := 1.10
					if hasDef {
						hireDef = cdef
						wageMult = cdef.WageMult
					}
					sal, _ := kernel.MulDiv(p.MedianWage, int64(math.Round(wageMult*100)), 100)
					h.eng.hireActorIntoCareer(ctx, actor, &pc, hireDef, fid, p.Opp.TargetID, p.TargetCountryID, p.Opp.Resource, hireDef.RemoteTier, sal)
					if hiredCar, hasHired, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasHired {
						hiredCar.Performance = 60
						_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, hiredCar)
					}
					break
				}
			}
		}
	case "discount_property":
		oppPropIdx := 1.0
		oppCPI := 1.0
		if cEnt := ws.Entities.Get(p.Opp.TargetID); cEnt != nil {
			if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); okC && ci.PropertyIndex > 0 {
				oppPropIdx = ci.PropertyIndex
			}
		}
		if ctEnt := ws.Entities.Get(p.TargetCountryID); ctEnt != nil {
			if tCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, ctx.Components, modern.CompCountry); okCC && tCC.CPIIndex > 0 {
				oppCPI = tCC.CPIIndex
			}
		}
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 2)
			propEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindProperty,
				DefID:     "modern:property:residential",
				NameRef:   kernel.NewTextRef("modern.property.name", map[string]kernel.ParamValue{"City": kernel.EntityParam(p.Opp.TargetID)}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			val := p.EffectivePrice * 2
			if val < 10_000 {
				val = 10_000
			}
			_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, modern.PropertyComponent{
				CityID:                p.Opp.TargetID,
				Currency:              p.Opp.Resource,
				PurchasePrice:         val,
				CurrentValue:          val,
				IsPrimary:             false,
				ManagedByAgency:       true,
				BaselinePropertyIndex: oppPropIdx,
				BaselineCPIIndex:      oppCPI,
				AcquiredTick:          ws.Clock.Tick,
			})
			ws.Graph.Add(kernel.Relation{From: p.ActorID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		} else {
			propEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindProperty,
				DefID:     "modern:property:residential",
				NameRef:   kernel.NewTextRef("modern.property.name", map[string]kernel.ParamValue{"City": kernel.EntityParam(p.Opp.TargetID)}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			val := p.EffectivePrice * 5
			if val < 10_000 {
				val = 10_000
			}
			alreadyPrimary := hasPCStat && h.eng.actorOwnsPrimaryHome(p.ActorID, pcStat.ResidenceCityID)
			isPrim := hasPCStat && p.Opp.TargetID == pcStat.ResidenceCityID && !alreadyPrimary
			_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, modern.PropertyComponent{
				CityID:                p.Opp.TargetID,
				Currency:              p.Opp.Resource,
				PurchasePrice:         val,
				CurrentValue:          val,
				IsPrimary:             isPrim,
				ManagedByAgency:       !isPrim,
				BaselinePropertyIndex: oppPropIdx,
				BaselineCPIIndex:      oppCPI,
				AcquiredTick:          ws.Clock.Tick,
			})
			ws.Graph.Add(kernel.Relation{From: p.ActorID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		}
	}
	ctx.RecordChronicle("event", kernel.NewTextRef("modern.chron.opportunity", map[string]kernel.ParamValue{
		"Kind": kindRef,
	}), nil)
	return nil
}

type pinOpportunityHandler struct{ eng *Engine }

func (*pinOpportunityHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p OpportunityPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	idx := -1
	pinnedCount := 0
	for i, o := range state.Opportunities {
		if o.Pinned {
			pinnedCount++
		}
		if o.ID == p.OpportunityID {
			idx = i
		}
	}
	if idx < 0 {
		return ActionPlan{}, fmt.Errorf("%w: unknown opportunity %q", ErrInvalidCommand, p.OpportunityID)
	}
	if !state.Opportunities[idx].Pinned && pinnedCount >= 2 {
		return ActionPlan{}, fmt.Errorf("%w: max 2 opportunities may be pinned", ErrInvalidCommand)
	}
	return ActionPlan{
		CommandType:  CmdPinOpportunity,
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: idx,
	}, nil
}

func (*pinOpportunityHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	idx, ok := plan.InternalData.(int)
	if !ok || idx < 0 || idx >= len(ctx.State.Opportunities) {
		return fmt.Errorf("%w: invalid pin_opportunity plan", ErrInvalidCommand)
	}
	opp := &ctx.State.Opportunities[idx]
	opp.Pinned = !opp.Pinned
	if opp.Pinned {
		opp.ExpiresAt += 3
	}
	return nil
}

// --- 9. TakeMortgage (Hardened policy_rate+spread underwriting, DTI/credit/lock checks, recourse collateral) ---

type TakeMortgagePayload struct {
	CityID          kernel.EntityID `json:"city_id"`
	TargetCityDefID string          `json:"target_city_def_id,omitempty"`
	PurchasePrice   kernel.Amount   `json:"purchase_price"`
	DownPayment     kernel.Amount   `json:"down_payment"`
	IsPrimary       bool            `json:"is_primary"`
	UseMode         string          `json:"use_mode,omitempty"`          // primary | rental | vacation
	PropertyClass   string          `json:"property_class,omitempty"`    // residential | residential_multifamily | land_agri_timber | commercial_retail | commercial_office | commercial_warehouse
	PropertyTier    string          `json:"property_tier,omitempty"`     // studio..private_compound_island | mf_* | land_* | small..prime
	RateType        string          `json:"rate_type,omitempty"`         // fixed | variable
	TermMonths      int             `json:"term_months,omitempty"`       // 180 | 240 | 360
	CashPurchase    bool            `json:"cash_purchase,omitempty"`     // 100% cash (zero LoanEntity)
	JointWithSpouse bool            `json:"joint_with_spouse,omitempty"` // 50/50 spousal co-ownership & joint DTI
	Distressed      bool            `json:"distressed,omitempty"`        // -25% distressed fixer-upper
}

type takeMortgagePlan struct {
	ActorID          kernel.EntityID
	SpouseID         kernel.EntityID
	CityID           kernel.EntityID
	TargetCityDefID  string
	NeedsPromotion   bool
	CountryID        kernel.EntityID
	CountryISO3      string
	Currency         kernel.ResourceID
	ResCcy           kernel.ResourceID
	HHPoolID         kernel.EntityID
	TreasuryID       kernel.EntityID
	LenderID         kernel.EntityID
	PurchasePrice    kernel.Amount
	MarketValueBasis kernel.Amount
	DownPayment      kernel.Amount
	SpouseDownPay    kernel.Amount
	StampDuty        kernel.Amount
	SpouseStampPay   kernel.Amount
	MonthlyPayment   kernel.Amount
	AnnualRate       float64
	BaseSpread       float64
	PMISpread        float64
	RateType         string
	TermMonths       int
	IsPrimary        bool
	UseMode          string
	CashPurchase     bool
	JointWithSpouse  bool
	Distressed       bool
	PropertyClass    string
	PropertyTier     string
	EstMonthlyRent   kernel.Amount
	TotalUnits       int
	PropIndex        float64
	BaseCPIIndex     float64
	CapacityHC       int
	DepthUSD         kernel.Amount
	OldLeaseID       kernel.ContractID
	OldLeaseDeposit  kernel.Amount
	OldLeaseCcy      kernel.ResourceID
	OldLeaseHHPoolID kernel.EntityID
}

type realEstateCityContext struct {
	CityID           kernel.EntityID
	CityDefID        string
	CityName         string
	CountryID        kernel.EntityID
	CountryISO3      string
	CountryName      string
	Currency         kernel.ResourceID
	HHPoolID         kernel.EntityID
	TreasuryID       kernel.EntityID
	LenderID         kernel.EntityID
	HHPoolUSD        bool
	MedianFormalWage kernel.Amount
	RentIndex        float64
	PropertyIndex    float64
	CPIIndex         float64
	PolicyRate       float64
	FXRate           float64
	MonthlyDepthUSD  kernel.Amount
	NeedsPromotion   bool
}

func (e *Engine) resolveRealEstateCityContext(ws *kernel.WorldState, lang string, cityID kernel.EntityID, cityDefID string) (realEstateCityContext, error) {
	if cityID == 0 && strings.TrimSpace(cityDefID) == "" {
		return realEstateCityContext{}, fmt.Errorf("%w: missing city", ErrInvalidCommand)
	}
	if cityID == 0 && strings.TrimSpace(cityDefID) != "" {
		trimmed := strings.TrimSpace(cityDefID)
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if cEnt := ws.Entities.Get(cid); cEnt != nil && cEnt.Alive && (cEnt.DefID == trimmed || cEnt.DefID == "modern:city:"+trimmed) {
				cityID = cid
				break
			}
		}
	}
	if cityID != 0 {
		cEnt := ws.Entities.Get(cityID)
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		if !okCi {
			return realEstateCityContext{}, fmt.Errorf("%w: invalid city %d", ErrInvalidCommand, cityID)
		}
		ctryEnt := ws.Entities.Get(ci.CountryID)
		cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, e.Components, modern.CompCountry)
		if !okCC {
			return realEstateCityContext{}, fmt.Errorf("%w: invalid country", ErrInvalidCommand)
		}
		fx := ws.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		cpi := cc.CPIIndex
		if cpi <= 0 {
			cpi = 1.0
		}
		pIdx := ci.PropertyIndex
		if pIdx <= 0 {
			pIdx = 1.0
		}
		rIdx := ci.RentIndex
		if rIdx <= 0 {
			rIdx = 1.0
		}
		depth := ci.MonthlyDepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		return realEstateCityContext{
			CityID:           cityID,
			CityDefID:        cEnt.DefID,
			CityName:         e.RenderTextRef(lang, cEnt.NameRef),
			CountryID:        ci.CountryID,
			CountryISO3:      cc.ISO3,
			CountryName:      e.RenderTextRef(lang, ctryEnt.NameRef),
			Currency:         cc.Currency,
			HHPoolID:         cc.HouseholdPoolID,
			TreasuryID:       cc.TreasuryID,
			LenderID:         cc.CentralBankID,
			MedianFormalWage: ci.MedianFormalWage,
			RentIndex:        rIdx,
			PropertyIndex:    pIdx,
			CPIIndex:         cpi,
			PolicyRate:       ctryEnt.BaseStats["modern:stat:policy_rate"],
			FXRate:           fx,
			MonthlyDepthUSD:  depth,
		}, nil
	}

	// Fallback to unpromoted SimLOD statistical city cohort (read-only during Plan/Quote).
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return realEstateCityContext{}, fmt.Errorf("%w: invalid city %q", ErrInvalidCommand, cityDefID)
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if !ok {
		return realEstateCityContext{}, fmt.Errorf("%w: invalid city %q", ErrInvalidCommand, cityDefID)
	}
	trimmed := strings.TrimSpace(cityDefID)
	var foundCity *modern.SimLODCity
	for i := range comp.Cities {
		if comp.Cities[i].ID == trimmed || comp.Cities[i].ID == "world:city:"+trimmed {
			foundCity = &comp.Cities[i]
			break
		}
	}
	if foundCity == nil {
		return realEstateCityContext{}, fmt.Errorf("%w: invalid city %q", ErrInvalidCommand, cityDefID)
	}
	if foundCity.Promoted && foundCity.EntityID != 0 {
		return e.resolveRealEstateCityContext(ws, lang, foundCity.EntityID, "")
	}
	var foundCtry *modern.SimLODCountry
	for i := range comp.Countries {
		if comp.Countries[i].ISO3 == foundCity.CountryISO3 {
			foundCtry = &comp.Countries[i]
			break
		}
	}
	if foundCtry == nil {
		return realEstateCityContext{}, fmt.Errorf("%w: invalid country %q", ErrInvalidCommand, foundCity.CountryISO3)
	}
	ccy := kernel.ResourceID(strings.ToLower(foundCtry.CurrencyCode))
	fx := ws.Ledger.FXRates[ccy]
	if fx <= 0 {
		fx = foundCtry.FXRate
	}
	if fx <= 0 {
		fx = 1.0
	}
	cpi := foundCtry.CPIIndex
	if cpi <= 0 {
		cpi = 1.0
	}
	pIdx := foundCity.PropertyIndex
	if pIdx <= 0 {
		pIdx = 1.0
	}
	rIdx := foundCity.RentIndex
	if rIdx <= 0 {
		rIdx = 1.0
	}
	depth := foundCity.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	cityName := foundCity.NameEN
	ctryName := foundCtry.NameEN
	if lang == "ru" {
		if foundCity.NameRU != "" {
			cityName = foundCity.NameRU
		}
		if foundCtry.NameRU != "" {
			ctryName = foundCtry.NameRU
		}
	}
	return realEstateCityContext{
		CityDefID:        foundCity.ID,
		CityName:         cityName,
		CountryISO3:      foundCtry.ISO3,
		CountryName:      ctryName,
		Currency:         ccy,
		MedianFormalWage: foundCity.MedianFormalWage,
		RentIndex:        rIdx,
		PropertyIndex:    pIdx,
		CPIIndex:         cpi,
		PolicyRate:       foundCtry.PolicyRate,
		FXRate:           fx,
		MonthlyDepthUSD:  depth,
		NeedsPromotion:   true,
	}, nil
}

type takeMortgageHandler struct{ eng *Engine }

func (h *takeMortgageHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TakeMortgagePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "available from age 18",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot take mortgage while incarcerated",
		}
	}
	propClass := modern.NormalizePropertyClass(p.PropertyClass)
	isCRE := modern.IsCommercialPropertyClass(propClass)
	isIncomeOnly := modern.IsIncomeOnlyPropertyClass(propClass)
	if isIncomeOnly && (p.IsPrimary || p.UseMode == modern.PropUsePrimary) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Residential home",
			PrereqTextRU: "Жилая недвижимость",
			Detail:       "commercial real estate cannot be primary residence",
		}
	}
	if p.UseMode == modern.PropUseVacation && isIncomeOnly {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Residential home",
			PrereqTextRU: "Жилая недвижимость",
			Detail:       "vacation home requires residential property",
		}
	}
	propTier := p.PropertyTier
	if propTier == "" {
		switch {
		case isCRE:
			propTier = modern.CommGradeMid
		case modern.IsMultifamilyPropertyClass(propClass):
			propTier = modern.MFGrade4Plex
		case modern.IsLandAgriPropertyClass(propClass):
			propTier = modern.LandGradeSmallPlot
		default:
			propTier = modern.Tier1BR
		}
	}

	useMode := p.UseMode
	if useMode == "" {
		if p.IsPrimary {
			useMode = modern.PropUsePrimary
		} else if isCRE {
			useMode = modern.PropUseCommercialRent
		} else {
			useMode = modern.PropUseRental
		}
	}
	if isCRE {
		useMode = modern.PropUseCommercialRent
		p.IsPrimary = false
	} else if isIncomeOnly {
		useMode = modern.PropUseRental
		p.IsPrimary = false
	} else if useMode == modern.PropUseVacation {
		p.IsPrimary = false
	} else if useMode == modern.PropUsePrimary {
		p.IsPrimary = true
	} else {
		useMode = modern.PropUseRental
		p.IsPrimary = false
	}

	if p.Distressed {
		if modern.IsLandAgriPropertyClass(propClass) || propTier == modern.TierPrivateIsland ||
			propTier == modern.MFGrade40Unit || isCRE {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Eligible Tier",
				PrereqTextRU: "Подходящий тип",
				Detail:       "distressed fixer-upper not available",
			}
		}
	}

	var spouseID kernel.EntityID
	var spouseEnt *kernel.Entity
	if p.JointWithSpouse {
		spouseID, spouseEnt = findLivingSpouseOrCivilPartner(state, actor.ID)
		if spouseID == 0 || spouseEnt == nil {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Spouse / Partner",
				PrereqTextRU: "Супруг / Партнёр",
				Detail:       "joint_mortgage_requires_spouse",
			}
		}
	}

	cs := actor.BaseStats["core:stat:credit_score"]
	if spouseEnt != nil {
		sc := spouseEnt.BaseStats["core:stat:credit_score"]
		if blend := 0.6*cs + 0.4*sc; blend > cs {
			cs = blend
		}
	}
	if !p.CashPurchase {
		if state.Clock.Tick < pc.MortgageLockUntilTick || state.Clock.Tick < pc.BankruptUntilTick {
			lockUntil := pc.MortgageLockUntilTick
			if pc.BankruptUntilTick > lockUntil {
				lockUntil = pc.BankruptUntilTick
			}
			rem := int(lockUntil - state.Clock.Tick)
			if rem < 1 {
				rem = 1
			}
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: rem,
				Detail:         "mortgage locked due to prior foreclosure or bankruptcy",
			}
		}
		if cs < 580 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Credit 580+",
				PrereqTextRU: "Рейтинг 580+",
				Detail:       "credit score below minimum 580",
			}
		}
	}

	cityID := p.CityID
	targetDefID := strings.TrimSpace(p.TargetCityDefID)
	if cityID == 0 && targetDefID == "" {
		cityID = pc.ResidenceCityID
	}
	tgtCtx, err := h.eng.resolveRealEstateCityContext(state, "en", cityID, targetDefID)
	if err != nil {
		return ActionPlan{}, err
	}
	if p.IsPrimary && tgtCtx.CityID != pc.ResidenceCityID {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Local city",
			PrereqTextRU: "Текущий город",
			Detail:       "primary residence must be in current residence city",
		}
	}

	citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
	cits := modern.EffectiveCitizenships(pc, citISO)
	hasBloc, _ := modern.SharesMobilityBloc(cits, tgtCtx.CountryISO3)
	av := modern.FindActiveVisa(pc.ActiveVisas, tgtCtx.CountryISO3, state.Clock.Tick)
	if !modern.HasCitizenship(pc, citISO, tgtCtx.CountryISO3) && !hasBloc {
		if !p.CashPurchase && av != nil && (av.Kind == modern.VisaDigitalNomad || av.Kind == modern.VisaShortStay) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Long-Term Residency",
				PrereqTextRU: "Долгосрочный ВНЖ",
				Detail:       "nomad_visa_forbids_mortgage",
			}
		}
	}
	isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
	foreignPol := modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, tgtCtx.CountryISO3)

	if p.CashPurchase {
		p.DownPayment = p.PurchasePrice
	}
	if p.PurchasePrice <= 0 || p.DownPayment <= 0 || p.DownPayment > p.PurchasePrice {
		return ActionPlan{}, fmt.Errorf("%w: invalid mortgage price/down payment", ErrInvalidCommand)
	}
	if !p.CashPurchase && p.DownPayment >= p.PurchasePrice {
		return ActionPlan{}, fmt.Errorf("%w: invalid mortgage price/down payment", ErrInvalidCommand)
	}

	marketBasis := p.PurchasePrice
	if p.Distressed {
		if mb, mErr := kernel.MulDiv(p.PurchasePrice, 100, 75); mErr == nil && mb > marketBasis {
			marketBasis = mb
		}
	}
	stampDuty := kernel.Amount(0)
	if foreignPol.StampDutyBps > 0 {
		if sd, mErr := kernel.MulDiv(p.PurchasePrice, foreignPol.StampDutyBps, 10_000); mErr == nil && sd > 0 {
			stampDuty = sd
		}
	}

	rateType := p.RateType
	if rateType != modern.RateTypeVariable {
		rateType = modern.RateTypeFixed
	}
	termMonths := p.TermMonths
	if termMonths != 180 && termMonths != 240 && termMonths != 360 {
		termMonths = 240
	}

	var spreadAdd float64
	var creditCrisis bool
	if tgtCtx.CountryID != 0 {
		spreadAdd, creditCrisis, _ = macroCreditHooks(state, h.eng.Components, tgtCtx.CountryID)
	}
	spreadAdd += foreignPol.RateSpreadAdd

	var monthlyPayment kernel.Amount
	var annualRate, baseSpread, pmiSpread float64
	if !p.CashPurchase {
		minPct := int64(20)
		if isIncomeOnly {
			minPct = 25
			if creditCrisis {
				minPct = 35
			}
		} else if p.PropertyTier != "" && p.IsPrimary && cs >= 700 && !foreignPol.IsForeign {
			minPct = 10
		}
		if foreignPol.IsForeign {
			if fMin := int64(100 - foreignPol.MaxLTVPct); fMin > minPct {
				minPct = fMin
			}
		}
		if p.Distressed && minPct < 25 {
			minPct = 25
		}
		minDown, _ := kernel.MulDiv(p.PurchasePrice, minPct, 100)
		if p.DownPayment < minDown {
			return ActionPlan{}, fmt.Errorf("%w: minimum %d%% down payment required (%d)", ErrInvalidCommand, minPct, minDown)
		}
	}

	var spouseDownPay, spouseStampPay kernel.Amount
	if spouseID != 0 {
		halfDown := p.DownPayment / 2
		halfStamp := stampDuty / 2
		spouseAvailTarget := maxAffordableInTargetCcy(state, spouseID, tgtCtx.Currency, halfDown+halfStamp, tgtCtx.FXRate)
		spouseDownPay = min(spouseAvailTarget, halfDown)
		remSpouse := max(spouseAvailTarget-spouseDownPay, 0)
		spouseStampPay = min(remSpouse, halfStamp)
	}
	actorCashReq := (p.DownPayment - spouseDownPay) + (stampDuty - spouseStampPay)
	if !canAffordWithAutoFX(state, actor.ID, tgtCtx.Currency, resCC.Currency, actorCashReq, tgtCtx.FXRate) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: actorCashReq,
			RequiredCcy:   tgtCtx.Currency,
			Detail:        "insufficient funds for down payment",
		}
	}

	// Compute income & existing debt safely in residence currency, then convert to target currency via tgtCtx.FXRate/resFX.
	resFX := state.Ledger.FXRates[resCC.Currency]
	if resFX <= 0 {
		resFX = 1.0
	}
	convertResToTarget := func(amt kernel.Amount) kernel.Amount {
		if amt == 0 || resCC.Currency == tgtCtx.Currency {
			return amt
		}
		return kernel.Amount(math.Round(float64(amt) * (tgtCtx.FXRate / resFX)))
	}
	existingDebtLocal := convertResToTarget(h.eng.activeMonthlyDebtLocal(state, actor.ID, resCC.Currency))

	if !p.CashPurchase {
		loanPrincipal := p.PurchasePrice - p.DownPayment
		ltv := float64(loanPrincipal) / float64(p.PurchasePrice)
		annualRate, baseSpread, pmiSpread = modern.ComputeMortgageAnnualRate(tgtCtx.PolicyRate, cs, propClass, p.IsPrimary, rateType, termMonths, ltv, spreadAdd)
		monthlyPayment = modern.AmortizedMonthlyPayment(loanPrincipal, annualRate, termMonths)

		actorIncRes := h.eng.qualifyingMonthlyIncomeLocal(state, actor, pc, resCC)
		if careerComp, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); hasCar && careerComp.MonthlySalary > 0 {
			grossRes := modern.ConvertCurrencyFX(state, careerComp.MonthlySalary, careerComp.Currency, resCC.Currency)
			if passiveRes := h.eng.monthlyPassiveIncomeLocal(state, actor, resCC); grossRes+passiveRes > actorIncRes {
				actorIncRes = grossRes + passiveRes
			}
		}
		monthlyIncomeLocal := convertResToTarget(actorIncRes)
		if spouseEnt != nil {
			if spPC, hasSPC, _ := kernel.GetComponent[modern.PersonComponent](spouseEnt, h.eng.Components, modern.CompPerson); hasSPC {
				spIncRes := h.eng.qualifyingMonthlyIncomeLocal(state, spouseEnt, spPC, resCC)
				if spCar, hasSC, _ := kernel.GetComponent[modern.CareerComponent](spouseEnt, h.eng.Components, modern.CompCareer); hasSC && spCar.MonthlySalary > 0 {
					grossSp := modern.ConvertCurrencyFX(state, spCar.MonthlySalary, spCar.Currency, resCC.Currency)
					if passiveSp := h.eng.monthlyPassiveIncomeLocal(state, spouseEnt, resCC); grossSp+passiveSp > spIncRes {
						spIncRes = grossSp + passiveSp
					}
				}
				monthlyIncomeLocal += convertResToTarget(spIncRes)
			}
		}
		dtiCapPct := int64(45)
		if creditCrisis {
			dtiCapPct = 36
		}
		maxAllowedDebt, _ := kernel.MulDiv(monthlyIncomeLocal, dtiCapPct, 100)
		if monthlyPayment+existingDebtLocal > maxAllowedDebt {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Income/DTI",
				PrereqTextRU: "Доход/DTI",
				Detail: fmt.Sprintf("mortgage fails %d%% DTI underwriting (payment %s > allowed %s)",
					dtiCapPct,
					h.eng.FormatDisplayMoney(monthlyPayment+existingDebtLocal, tgtCtx.Currency),
					h.eng.FormatDisplayMoney(maxAllowedDebt, tgtCtx.Currency)),
			}
		}
	}

	scaledTargetWage := modern.ScaledNominalAmount(tgtCtx.MedianFormalWage, tgtCtx.CPIIndex, state.RedenomFactor[tgtCtx.Currency])
	_, estMonthlyRent, _, capHC := modern.EstimatePropertyMarketQuote(scaledTargetWage, tgtCtx.RentIndex, tgtCtx.PropertyIndex, propClass, propTier)
	totalUnits := 0
	if modern.IsMultifamilyPropertyClass(propClass) {
		totalUnits = modern.LookupMultifamilySpec(propTier).Units
	}

	var oldLeaseID kernel.ContractID
	var oldLeaseDeposit kernel.Amount
	var oldLeaseCcy kernel.ResourceID
	var oldLeaseHHPoolID kernel.EntityID
	if p.IsPrimary && pc.PrimaryLeaseContractID != 0 {
		if oldC := state.Contracts.Get(pc.PrimaryLeaseContractID); oldC != nil && oldC.Active && oldC.Kind == "rent" {
			oldLeaseID = oldC.ID
			oldLeaseDeposit = pc.LeaseDepositHeld
			oldLeaseCcy = resCC.Currency
			oldLeaseHHPoolID = resCC.HouseholdPoolID
		}
	}

	mortDeltaEN := "100% Cash"
	mortDeltaRU := "100% Наличными"
	if !p.CashPurchase {
		mortDeltaEN = "+" + h.eng.FormatDisplayMoney(monthlyPayment, tgtCtx.Currency) + "/mo"
		mortDeltaRU = "+" + h.eng.FormatDisplayMoney(monthlyPayment, tgtCtx.Currency) + "/мес."
	}

	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.property", nil),
			Before: h.eng.FormatDisplayMoney(0, tgtCtx.Currency),
			After:  h.eng.FormatDisplayMoney(marketBasis, tgtCtx.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(p.DownPayment-spouseDownPay, tgtCtx.Currency),
		},
		{
			Label:    kernel.NewTextRef("modern.delta.mortgage", nil),
			Before:   h.eng.FormatDisplayMoney(existingDebtLocal, tgtCtx.Currency),
			After:    h.eng.FormatDisplayMoney(existingDebtLocal+monthlyPayment, tgtCtx.Currency),
			Delta:    mortDeltaEN,
			DeltaRef: bilingualRef(mortDeltaEN, mortDeltaRU),
		},
	}
	if stampDuty > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.stamp_duty", nil),
			Before: fmt.Sprintf("%.1f%%", float64(foreignPol.StampDutyBps)/100.0),
			After:  h.eng.FormatDisplayMoney(stampDuty, tgtCtx.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(stampDuty-spouseStampPay, tgtCtx.Currency),
		})
	}
	if p.JointWithSpouse {
		deltas = append(deltas, PlanDelta{
			Label:    kernel.NewTextRef("modern.delta.co_owner", nil),
			Before:   "100%",
			After:    "50% / 50%",
			Delta:    fmt.Sprintf("-%s", h.eng.FormatDisplayMoney(spouseDownPay+spouseStampPay, tgtCtx.Currency)),
			DeltaRef: bilingualRef("Spouse Share", "Доля супруга"),
		})
	}

	return ActionPlan{
		CommandType:      CmdTakeMortgage,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: takeMortgagePlan{
			ActorID:          actor.ID,
			SpouseID:         spouseID,
			CityID:           tgtCtx.CityID,
			TargetCityDefID:  tgtCtx.CityDefID,
			NeedsPromotion:   tgtCtx.NeedsPromotion,
			CountryID:        tgtCtx.CountryID,
			CountryISO3:      tgtCtx.CountryISO3,
			Currency:         tgtCtx.Currency,
			ResCcy:           resCC.Currency,
			HHPoolID:         tgtCtx.HHPoolID,
			TreasuryID:       tgtCtx.TreasuryID,
			LenderID:         tgtCtx.LenderID,
			PurchasePrice:    p.PurchasePrice,
			MarketValueBasis: marketBasis,
			DownPayment:      p.DownPayment,
			SpouseDownPay:    spouseDownPay,
			StampDuty:        stampDuty,
			SpouseStampPay:   spouseStampPay,
			MonthlyPayment:   monthlyPayment,
			AnnualRate:       annualRate,
			BaseSpread:       baseSpread,
			PMISpread:        pmiSpread,
			RateType:         rateType,
			TermMonths:       termMonths,
			IsPrimary:        p.IsPrimary,
			UseMode:          useMode,
			CashPurchase:     p.CashPurchase,
			JointWithSpouse:  p.JointWithSpouse,
			Distressed:       p.Distressed,
			PropertyClass:    propClass,
			PropertyTier:     propTier,
			EstMonthlyRent:   estMonthlyRent,
			TotalUnits:       totalUnits,
			PropIndex:        tgtCtx.PropertyIndex,
			BaseCPIIndex:     tgtCtx.CPIIndex,
			CapacityHC:       capHC,
			DepthUSD:         tgtCtx.MonthlyDepthUSD,
			OldLeaseID:       oldLeaseID,
			OldLeaseDeposit:  oldLeaseDeposit,
			OldLeaseCcy:      oldLeaseCcy,
			OldLeaseHHPoolID: oldLeaseHHPoolID,
		},
	}, nil
}

func (h *takeMortgageHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(takeMortgagePlan)
	if !ok {
		return fmt.Errorf("%w: invalid take_mortgage plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.NeedsPromotion && p.TargetCityDefID != "" {
		promotedCtryID, promotedCityID, err := h.eng.PromoteCityToActive(p.TargetCityDefID)
		if err != nil {
			return err
		}
		p.CountryID = promotedCtryID
		p.CityID = promotedCityID
		if ctEnt := ws.Entities.Get(promotedCtryID); ctEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, ctx.Components, modern.CompCountry); hasCC {
				p.Currency = cc.Currency
				p.HHPoolID = cc.HouseholdPoolID
				p.TreasuryID = cc.TreasuryID
				p.LenderID = cc.CentralBankID
			}
		}
	}

	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	payReason := "mortgage:down_payment"
	if p.CashPurchase {
		payReason = "property:cash_purchase"
	}
	actorDown := p.DownPayment - p.SpouseDownPay
	if actorDown > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.ResCcy, actorDown, depth, payReason); err != nil {
			return err
		}
	}
	if p.SpouseDownPay > 0 && p.SpouseID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.SpouseID, p.HHPoolID, p.Currency, p.ResCcy, p.SpouseDownPay, depth, payReason+":co_owner"); err != nil {
			return err
		}
	}
	if p.StampDuty > 0 && p.TreasuryID != 0 {
		actorStamp := p.StampDuty - p.SpouseStampPay
		if actorStamp > 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.ResCcy, actorStamp, depth, "property:foreign_stamp_duty"); err != nil {
				return err
			}
		}
		if p.SpouseStampPay > 0 && p.SpouseID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.SpouseID, p.TreasuryID, p.Currency, p.ResCcy, p.SpouseStampPay, depth, "property:foreign_stamp_duty:co_owner"); err != nil {
				return err
			}
		}
	}

	defID := "modern:property:residential"
	nameKey := "modern.property.name"
	if modern.IsCommercialPropertyClass(p.PropertyClass) {
		defID = "modern:property:" + p.PropertyClass
		nameKey = "modern.property.cre_name"
	} else if modern.IsMultifamilyPropertyClass(p.PropertyClass) {
		defID = "modern:property:" + p.PropertyClass
	} else if modern.IsLandAgriPropertyClass(p.PropertyClass) {
		defID = "modern:property:" + p.PropertyClass
	}
	propEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindProperty,
		DefID:     defID,
		NameRef:   kernel.NewTextRef(nameKey, map[string]kernel.ParamValue{"City": kernel.EntityParam(p.CityID)}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	cond := 100.0
	vacMo := 0
	var monthlyRent kernel.Amount
	if modern.IsMultifamilyPropertyClass(p.PropertyClass) || modern.IsLandAgriPropertyClass(p.PropertyClass) {
		monthlyRent = p.EstMonthlyRent
	}
	if p.Distressed {
		cond = 38.0
		vacMo = 3
	}
	var coOwnerID kernel.EntityID
	var coShareBps int64
	if p.JointWithSpouse && p.SpouseID != 0 {
		coOwnerID = p.SpouseID
		coShareBps = 5000
	}
	propComp := modern.PropertyComponent{
		CityID:                p.CityID,
		Currency:              p.Currency,
		PurchasePrice:         p.PurchasePrice,
		MarketValueBasis:      p.MarketValueBasis,
		PurchaseStampDuty:     p.StampDuty,
		CurrentValue:          p.PurchasePrice,
		MonthlyRent:           monthlyRent,
		IsPrimary:             p.IsPrimary,
		UseMode:               p.UseMode,
		OccupancyLockUntil:    ws.Clock.Tick + 12,
		VacantMonths:          vacMo,
		PropertyClass:         p.PropertyClass,
		PropertyTier:          p.PropertyTier,
		BaselinePropertyIndex: p.PropIndex,
		BaselineCPIIndex:      p.BaseCPIIndex,
		Condition:             cond,
		RentAskMult:           1.0,
		CapacityHeadcount:     p.CapacityHC,
		AcquiredTick:          ws.Clock.Tick,
		CoOwnerID:             coOwnerID,
		CoOwnerShareBps:       coShareBps,
		JointMortgage:         p.JointWithSpouse && !p.CashPurchase,
		DistressedPurchase:    p.Distressed,
		TotalUnits:            p.TotalUnits,
		OccupiedUnits:         p.TotalUnits,
	}
	propComp.CurrentValue = modern.ComputePropertyCurrentValueWithCPI(propComp, p.PropIndex, p.BaseCPIIndex)

	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	if !p.CashPurchase && p.PurchasePrice > p.DownPayment {
		loanPrincipal := p.PurchasePrice - p.DownPayment
		lender := p.LenderID
		if lender == 0 {
			lender = p.HHPoolID
		}
		loanEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindLoan,
			DefID:     "modern:loan:mortgage",
			NameRef:   kernel.NewTextRef("modern.loan_kind.mortgage", nil),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		contract := ws.Contracts.Add(kernel.Contract{
			Kind:               "mortgage",
			Direction:          kernel.DirectionOutflow,
			Priority:           kernel.PrioritySecuredDebt,
			Payer:              p.ActorID,
			Payee:              lender,
			Resource:           p.Currency,
			Amount:             p.MonthlyPayment,
			CollateralEntityID: propEnt.ID,
			OnDefault:          kernel.DefaultGracePeriod,
			GraceLimit:         3,
			Source:             kernel.NewTextRef(nameKey, map[string]kernel.ParamValue{"City": kernel.EntityParam(p.CityID)}),
			CreatedAt:          ws.Clock.Tick,
			ExpiresAt:          ws.Clock.Tick + kernel.Tick(p.TermMonths),
			Active:             true,
		})
		resetCadence := 0
		var nextReset kernel.Tick
		if p.RateType == modern.RateTypeVariable {
			resetCadence = 12
			nextReset = ws.Clock.Tick + 12
		}
		var coBorrowID kernel.EntityID
		var coBorrowBps int64
		if p.JointWithSpouse && p.SpouseID != 0 {
			coBorrowID = p.SpouseID
			coBorrowBps = 5000
		}
		_ = kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind:           modern.LoanKindMortgage,
			RateType:           p.RateType,
			CountryID:          p.CountryID,
			Currency:           p.Currency,
			LenderID:           lender,
			CollateralEntityID: propEnt.ID,
			ContractID:         contract.ID,
			OriginalPrincipal:  loanPrincipal,
			RemainingPrincipal: loanPrincipal,
			AnnualRate:         p.AnnualRate,
			BaseSpread:         p.BaseSpread,
			InitialRate:        p.AnnualRate,
			TermMonths:         p.TermMonths,
			RemainingMonths:    p.TermMonths,
			ResetCadenceTicks:  resetCadence,
			NextResetTick:      nextReset,
			PMISpread:          p.PMISpread,
			CoBorrowerID:       coBorrowID,
			CoBorrowerShareBps: coBorrowBps,
		})
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
		propComp.LoanEntityID = loanEnt.ID
	}

	if err := kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, propComp); err != nil {
		return err
	}
	if p.IsPrimary {
		clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, propEnt.ID, p.CityID)
		if p.OldLeaseID != 0 {
			if c := ws.Contracts.Get(p.OldLeaseID); c != nil {
				c.Active = false
				c.ArrearsAmount = 0
			}
			ws.Contracts.RebuildIndexes()
		}
		if p.OldLeaseDeposit > 0 && p.OldLeaseHHPoolID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.OldLeaseHHPoolID, p.ActorID, p.OldLeaseCcy, p.OldLeaseDeposit, "housing:deposit_refund_on_purchase", true); err != nil {
				return err
			}
		}
		if actor := ws.Entities.Get(p.ActorID); actor != nil {
			if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP {
				pc.PrimaryLeaseContractID = 0
				pc.LeaseDepositHeld = 0
				pc.LeaseLockUntilTick = 0
				pc.HousingMode = modern.HousingOwnedPrimary
				pc.HousingTier = p.PropertyTier
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
		}
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.mortgage", map[string]kernel.ParamValue{
		"City": kernel.EntityParam(p.CityID),
	}), nil)
	return nil
}

func maxAffordableInTargetCcy(ws *kernel.WorldState, personID kernel.EntityID, reqCcy kernel.ResourceID, maxTarget kernel.Amount, fallbackFX float64) kernel.Amount {
	if maxTarget <= 0 {
		return 0
	}
	if canAffordWithAutoFX(ws, personID, reqCcy, reqCcy, maxTarget, fallbackFX) {
		return maxTarget
	}
	lo, hi := kernel.Amount(0), maxTarget
	best := kernel.Amount(0)
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if canAffordWithAutoFX(ws, personID, reqCcy, reqCcy, mid, fallbackFX) {
			best = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

func findLivingSpouseOrCivilPartner(ws *kernel.WorldState, actorID kernel.EntityID) (kernel.EntityID, *kernel.Entity) {
	if ws == nil || ws.Graph == nil {
		return 0, nil
	}
	var ids []kernel.EntityID
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, e := range ws.Graph.Outgoing(actorID, kind) {
			otherID := e.OtherEnd(actorID)
			if oEnt := ws.Entities.Get(otherID); oEnt != nil && oEnt.Alive {
				ids = append(ids, otherID)
			}
		}
	}
	if len(ids) == 0 {
		return 0, nil
	}
	slices.Sort(ids)
	return ids[0], ws.Entities.Get(ids[0])
}

// cleanupActorCityRelocationHousingAndJob closes prior rental leases, demotes foreign primary homes,
// updates HousingMode for targetCityID, and severs city/country/timezone-incompatible jobs cleanly.
func cleanupActorCityRelocationHousingAndJob(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	eng *Engine,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	targetCityID, targetCountryID kernel.EntityID,
	oldLeaseID kernel.ContractID,
	leaseCloseNet kernel.Amount,
	fromHHPool kernel.EntityID,
	fromCcy kernel.ResourceID,
	depth kernel.Amount,
) {
	if oldLeaseID != 0 {
		if lc := ws.Contracts.Get(oldLeaseID); lc != nil {
			lc.Active = false
			lc.ArrearsAmount = 0
			ws.Contracts.RebuildIndexes()
		}
		if leaseCloseNet > 0 && fromHHPool != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, fromHHPool, fromCcy, fromCcy, leaseCloseNet, depth, "housing:relocate_lease_break")
		} else if leaseCloseNet < 0 && fromHHPool != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, fromHHPool, actor.ID, fromCcy, -leaseCloseNet, "housing:deposit_refund", true)
		}
		pc.PrimaryLeaseContractID = 0
		pc.LeaseDepositHeld = 0
		pc.LeaseLockUntilTick = 0
	}
	clearOtherPrimaryResidences(ws, comps, actor.ID, 0, targetCityID)
	if eng.actorOwnsPrimaryHome(actor.ID, targetCityID) {
		pc.HousingMode = modern.HousingOwnedPrimary
	} else if actorHasLivingLocalParent(ws, comps, actor.ID, targetCityID) {
		pc.HousingMode = modern.HousingParents
	} else {
		pc.HousingMode = modern.HousingRoommates
	}

	activeCar, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, comps, modern.CompCareer)
	if !hasCar || activeCar.EmployerID == 0 {
		return
	}
	severJob := (activeCar.RemoteTier == modern.RemoteOnsite && activeCar.EmployerCityID != targetCityID) ||
		(activeCar.RemoteTier == modern.RemoteDomestic && activeCar.EmployerCountryID != targetCountryID)
	if !severJob && activeCar.RemoteTier == modern.RemoteRegional && activeCar.EmployerCountryID != 0 && targetCountryID != activeCar.EmployerCountryID {
		if empEnt := ws.Entities.Get(activeCar.EmployerCountryID); empEnt != nil {
			if tEnt := ws.Entities.Get(targetCountryID); tEnt != nil {
				empCC, okE, _ := kernel.GetComponent[modern.CountryComponent](empEnt, comps, modern.CompCountry)
				tCC, okT, _ := kernel.GetComponent[modern.CountryComponent](tEnt, comps, modern.CompCountry)
				if okE && okT {
					tzDiff := tCC.TZOffset - empCC.TZOffset
					if tzDiff < 0 {
						tzDiff = -tzDiff
					}
					if tzDiff > 6 {
						severJob = true
					}
				}
			}
		}
	}
	if severJob {
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, activeCar, ws.Clock.Tick, 0)
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy) {
			ws.Graph.Remove(edge.ID)
		}
		activeCar.EmployerID = 0
		activeCar.MonthlySalary = 0
		activeCar.BaseMonthlySalary = 0
		activeCar.BandwidthCost = 0
		activeCar.TenureMonths = 0
		activeCar.Rung = 0
		_ = kernel.SetComponent(actor, comps, modern.CompCareer, activeCar)
	}
}

// clearOtherPrimaryResidences enforces the single active primary residence invariant deterministically.
// Any other owned IsPrimary property is demoted to rental (ManagedByAgency = true if outside currentCityID).
func clearOtherPrimaryResidences(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID, keepPropID, currentCityID kernel.EntityID) {
	edges := ws.Graph.Outgoing(actorID, kernel.RelOwns)
	propIDs := make([]kernel.EntityID, 0, len(edges))
	for _, e := range edges {
		if e.To != keepPropID {
			propIDs = append(propIDs, e.To)
		}
	}
	slices.Sort(propIDs)
	for _, pid := range propIDs {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive || pEnt.Kind != kernel.KindProperty {
			continue
		}
		prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, comps, modern.CompProperty)
		if !ok || !prop.IsPrimary {
			continue
		}
		if keepPropID == 0 && currentCityID != 0 && prop.CityID == currentCityID {
			continue
		}
		prop.IsPrimary = false
		prop.UseMode = modern.PropUseRental
		if keepPropID != 0 || (currentCityID != 0 && prop.CityID != currentCityID) {
			prop.ManagedByAgency = true
		}
		_ = kernel.SetComponent(pEnt, comps, modern.CompProperty, prop)
	}
}

// EstimateCityHomeQuote computes the deterministic on-demand market residential home quote and live
// 20%/30%/50% mortgage underwriting previews for the active character's residence city (zero RNG).
func (e *Engine) EstimateCityHomeQuote(lang string) *HomeMortgageQuoteView {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return nil
	}
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return nil
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	propIdx := clampFloat(city.PropertyIndex, 0.45, 3.50)
	purchasePrice := kernel.Amount(math.Round(60.0 * float64(scaledWage) * propIdx))
	if purchasePrice < 100 {
		purchasePrice = 100
	}
	areaSqm := estimateCityUnitFloorAreaSqm(city.PropertyIndex)
	policyRate := countryEnt.BaseStats["modern:stat:policy_rate"]
	cs := actor.BaseStats["core:stat:credit_score"]
	defaultPrimary := !e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
	const termMonths = 240
	spreadAdd, _, _ := macroCreditHooks(ws, e.Components, city.CountryID)
	annualRate, _, _ := modern.ComputeMortgageAnnualRate(policyRate, cs, modern.PropClassResidential, defaultPrimary, modern.RateTypeFixed, termMonths, 0.80, spreadAdd)

	presets := make([]MortgagePresetRow, 0, 3)
	for _, pct := range []int{20, 30, 50} {
		downAmt, _ := kernel.MulDiv(purchasePrice, int64(pct), 100)
		if downAmt < 100 {
			downAmt = 100
		}
		loanAmt := purchasePrice - downAmt
		monthlyPmt := modern.AmortizedMonthlyPayment(loanAmt, annualRate, termMonths)
		raw, _ := MarshalPayload(TakeMortgagePayload{
			CityID:        pc.ResidenceCityID,
			PurchasePrice: purchasePrice,
			DownPayment:   downAmt,
			IsPrimary:     defaultPrimary,
		})
		prev := e.Preview(lang, kernel.CommandEnvelope{
			Type:    CmdTakeMortgage,
			Payload: raw,
		})
		presets = append(presets, MortgagePresetRow{
			DownPct:             pct,
			DownPaymentLocal:    downAmt,
			MonthlyPaymentLocal: monthlyPmt,
			DownPaymentText:     e.FormatDisplayMoney(downAmt, cc.Currency),
			MonthlyPaymentText:  e.FormatDisplayMoney(monthlyPmt, cc.Currency),
			Preview:             prev,
		})
	}

	return &HomeMortgageQuoteView{
		CityID:             pc.ResidenceCityID,
		CityName:           e.RenderTextRef(lang, cityEnt.NameRef),
		Currency:           cc.Currency,
		PurchasePriceLocal: purchasePrice,
		PurchasePriceText:  e.FormatDisplayMoney(purchasePrice, cc.Currency),
		FloorAreaSqm:       areaSqm,
		FloorAreaText:      i18n.FormatArea(areaSqm, e.MeasurementUnits(), lang),
		AnnualRate:         annualRate,
		TermMonths:         termMonths,
		DefaultIsPrimary:   defaultPrimary,
		CreditScore:        cs,
		PropertyClass:      modern.PropClassResidential,
		PropertyTier:       modern.Tier1BR,
		RateType:           modern.RateTypeFixed,
		CashPurchaseText:   e.FormatDisplayMoney(purchasePrice, cc.Currency),
		Presets:            presets,
	}
}

// EstimatePropertyQuote computes deterministic purchase quotes for any local residential tier or commercial class/grade.
func (e *Engine) EstimatePropertyQuote(lang, propClass, propTier, rateType string, termMonths int, isPrimary bool) *HomeMortgageQuoteView {
	useMode := modern.PropUseRental
	if isPrimary {
		useMode = modern.PropUsePrimary
	}
	return e.EstimatePropertyQuoteForCity(lang, 0, "", propClass, propTier, rateType, termMonths, useMode, false, false)
}

// EstimatePropertyQuoteForCity computes deterministic purchase quotes across local/global/unpromoted cities,
// vacation/income classes, foreign stamp duty/LTV limits, spousal co-ownership, and distressed fixer-uppers.
func (e *Engine) EstimatePropertyQuoteForCity(
	lang string,
	cityID kernel.EntityID,
	cityDefID string,
	propClass, propTier, rateType string,
	termMonths int,
	useMode string,
	jointSpouse, distressed bool,
) *HomeMortgageQuoteView {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	actor, pc, _, _, err := e.activeActorContext(ws)
	if err != nil {
		return nil
	}
	if cityID == 0 && strings.TrimSpace(cityDefID) == "" {
		cityID = pc.ResidenceCityID
	}
	tgtCtx, err := e.resolveRealEstateCityContext(ws, lang, cityID, cityDefID)
	if err != nil {
		return nil
	}
	cls := modern.NormalizePropertyClass(propClass)
	isCRE := modern.IsCommercialPropertyClass(cls)
	isIncomeOnly := modern.IsIncomeOnlyPropertyClass(cls)
	if propTier == "" {
		switch {
		case isCRE:
			propTier = modern.CommGradeMid
		case modern.IsMultifamilyPropertyClass(cls):
			propTier = modern.MFGrade4Plex
		case modern.IsLandAgriPropertyClass(cls):
			propTier = modern.LandGradeSmallPlot
		default:
			propTier = modern.Tier1BR
		}
	}
	isPrimary := false
	var effUseMode string
	switch {
	case isCRE:
		effUseMode = modern.PropUseCommercialRent
	case isIncomeOnly:
		effUseMode = modern.PropUseRental
	case useMode == modern.PropUseVacation:
		effUseMode = modern.PropUseVacation
	case useMode == modern.PropUsePrimary && tgtCtx.CityID == pc.ResidenceCityID:
		effUseMode = modern.PropUsePrimary
		isPrimary = true
	default:
		effUseMode = modern.PropUseRental
	}

	distressedAllowed := !modern.IsLandAgriPropertyClass(cls) && !isCRE &&
		propTier != modern.TierPrivateIsland && propTier != modern.MFGrade40Unit
	if !distressedAllowed {
		distressed = false
	}

	if rateType != modern.RateTypeVariable {
		rateType = modern.RateTypeFixed
	}
	if termMonths != 180 && termMonths != 240 && termMonths != 360 {
		termMonths = 240
	}

	scaledWage := modern.ScaledNominalAmount(tgtCtx.MedianFormalWage, tgtCtx.CPIIndex, ws.RedenomFactor[tgtCtx.Currency])
	marketPrice, estMonthlyRent, floorSqm, _ := modern.EstimatePropertyMarketQuote(scaledWage, tgtCtx.RentIndex, tgtCtx.PropertyIndex, cls, propTier)
	purchasePrice := marketPrice
	if distressed {
		purchasePrice = modern.DistressedDiscountedPrice(marketPrice)
	}
	areaSqm := float64(floorSqm)

	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	cits := modern.EffectiveCitizenships(pc, citISO)
	hasBloc, _ := modern.SharesMobilityBloc(cits, tgtCtx.CountryISO3)
	av := modern.FindActiveVisa(pc.ActiveVisas, tgtCtx.CountryISO3, ws.Clock.Tick)
	isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
	foreignPol := modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, tgtCtx.CountryISO3)

	stampDutyLocal := kernel.Amount(0)
	if foreignPol.StampDutyBps > 0 {
		stampDutyLocal, _ = kernel.MulDiv(purchasePrice, foreignPol.StampDutyBps, 10_000)
	}

	var gvMinText string
	var gvEligible bool
	mobProf := modern.CountryMobilityProfileForISO(tgtCtx.CountryISO3, 45_000)
	if mobProf.GoldenVisaAllowRealEstate && mobProf.GoldenVisaMinUSD > 0 {
		gvMinLocal := modern.ScaleUSDReal2026ToLocal(mobProf.GoldenVisaMinUSD, 1.0, tgtCtx.FXRate)
		gvMinText = e.FormatDisplayMoney(gvMinLocal, tgtCtx.Currency)
		gvEligible = purchasePrice >= gvMinLocal
	}

	spouseID, spouseEnt := findLivingSpouseOrCivilPartner(ws, actor.ID)
	spouseEligible := spouseID != 0 && spouseEnt != nil
	if !spouseEligible {
		jointSpouse = false
	}

	cs := actor.BaseStats["core:stat:credit_score"]
	if jointSpouse && spouseEnt != nil {
		if blend := 0.6*cs + 0.4*spouseEnt.BaseStats["core:stat:credit_score"]; blend > cs {
			cs = blend
		}
	}
	var spreadAdd float64
	var creditCrisis bool
	if tgtCtx.CountryID != 0 {
		spreadAdd, creditCrisis, _ = macroCreditHooks(ws, e.Components, tgtCtx.CountryID)
	}
	spreadAdd += foreignPol.RateSpreadAdd
	annualRate, _, pmiSpread := modern.ComputeMortgageAnnualRate(tgtCtx.PolicyRate, cs, cls, isPrimary, rateType, termMonths, 0.80, spreadAdd)

	minDownPct := 20
	if isIncomeOnly {
		if creditCrisis {
			minDownPct = 35
		} else {
			minDownPct = 25
		}
	} else if isPrimary && cs >= 700 && !foreignPol.IsForeign {
		minDownPct = 10
	}
	if foreignPol.IsForeign {
		if fDown := 100 - foreignPol.MaxLTVPct; fDown > minDownPct {
			minDownPct = fDown
		}
	}
	if distressed && minDownPct < 25 {
		minDownPct = 25
	}
	var pcts []int
	for _, cPct := range []int{minDownPct, minDownPct + 10, 50, 100} {
		if cPct > 100 {
			cPct = 100
		}
		if !slices.Contains(pcts, cPct) {
			pcts = append(pcts, cPct)
		}
	}

	presets := make([]MortgagePresetRow, 0, len(pcts))
	for _, pct := range pcts {
		cashPurchase := pct == 100
		downAmt := purchasePrice
		var monthlyPmt kernel.Amount
		if !cashPurchase {
			downAmt, _ = kernel.MulDiv(purchasePrice, int64(pct), 100)
			loanAmt := purchasePrice - downAmt
			ltv := float64(loanAmt) / float64(purchasePrice)
			tierRate, _, _ := modern.ComputeMortgageAnnualRate(tgtCtx.PolicyRate, cs, cls, isPrimary, rateType, termMonths, ltv, spreadAdd)
			monthlyPmt = modern.AmortizedMonthlyPayment(loanAmt, tierRate, termMonths)
		}
		raw, _ := MarshalPayload(TakeMortgagePayload{
			CityID:          tgtCtx.CityID,
			TargetCityDefID: tgtCtx.CityDefID,
			PurchasePrice:   purchasePrice,
			DownPayment:     downAmt,
			IsPrimary:       isPrimary,
			UseMode:         effUseMode,
			PropertyClass:   cls,
			PropertyTier:    propTier,
			RateType:        rateType,
			TermMonths:      termMonths,
			CashPurchase:    cashPurchase,
			JointWithSpouse: jointSpouse,
			Distressed:      distressed,
		})
		prev := e.Preview(lang, kernel.CommandEnvelope{Type: CmdTakeMortgage, Payload: raw})
		pmtTxt := e.FormatDisplayMoney(monthlyPmt, tgtCtx.Currency)
		if cashPurchase {
			pmtTxt = pickLangLocal(lang, "100% Cash", "100% Нал.")
		}
		presets = append(presets, MortgagePresetRow{
			DownPct:             pct,
			DownPaymentLocal:    downAmt,
			MonthlyPaymentLocal: monthlyPmt,
			DownPaymentText:     e.FormatDisplayMoney(downAmt, tgtCtx.Currency),
			MonthlyPaymentText:  pmtTxt,
			Preview:             prev,
		})
	}
	unitsCnt := 0
	if modern.IsMultifamilyPropertyClass(cls) {
		unitsCnt = modern.LookupMultifamilySpec(propTier).Units
	}
	return &HomeMortgageQuoteView{
		CityID:               tgtCtx.CityID,
		TargetCityDefID:      tgtCtx.CityDefID,
		CityName:             tgtCtx.CityName,
		TargetISO3:           tgtCtx.CountryISO3,
		CountryName:          tgtCtx.CountryName,
		Currency:             tgtCtx.Currency,
		PurchasePriceLocal:   purchasePrice,
		PurchasePriceText:    e.FormatDisplayMoney(purchasePrice, tgtCtx.Currency),
		EstMonthlyRentLocal:  estMonthlyRent,
		EstMonthlyRentText:   e.FormatDisplayMoney(estMonthlyRent, tgtCtx.Currency),
		FloorAreaSqm:         areaSqm,
		FloorAreaText:        i18n.FormatArea(areaSqm, e.MeasurementUnits(), lang),
		UnitsCount:           unitsCnt,
		AnnualRate:           annualRate,
		TermMonths:           termMonths,
		DefaultIsPrimary:     isPrimary,
		UseMode:              effUseMode,
		UseModeText:          propertyUseModeLabel(lang, effUseMode),
		CreditScore:          cs,
		PropertyClass:        cls,
		PropertyTier:         propTier,
		RateType:             rateType,
		PMISpread:            pmiSpread,
		CashPurchaseText:     e.FormatDisplayMoney(purchasePrice, tgtCtx.Currency),
		IsForeignBuyer:       foreignPol.IsForeign,
		StampDutyBps:         foreignPol.StampDutyBps,
		StampDutyLocal:       stampDutyLocal,
		StampDutyText:        e.FormatDisplayMoney(stampDutyLocal, tgtCtx.Currency),
		NonResidentMaxLTVPct: foreignPol.MaxLTVPct,
		GoldenVisaREEligible: gvEligible,
		GoldenVisaMinText:    gvMinText,
		JointWithSpouse:      jointSpouse,
		SpouseEligible:       spouseEligible,
		Distressed:           distressed,
		DistressedAllowed:    distressedAllowed,
		Presets:              presets,
	}
}

func (e *Engine) realEstateInterruptCostLocal(ws *kernel.WorldState, intr kernel.PendingInterrupt, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if e == nil || ws == nil || intr.TargetID == 0 {
		return 0, "", 0
	}
	propEnt := ws.Entities.Get(intr.TargetID)
	if propEnt == nil || !propEnt.Alive || propEnt.Kind != kernel.KindProperty {
		return 0, "", 0
	}
	prop, hasP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, e.Components, modern.CompProperty)
	if !hasP {
		return 0, "", 0
	}
	cEnt := ws.Entities.Get(prop.CityID)
	if cEnt == nil {
		return 0, "", 0
	}
	ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
	if !hasCi {
		return 0, "", 0
	}
	ctryEnt := ws.Entities.Get(ci.CountryID)
	if ctryEnt == nil {
		return 0, "", 0
	}
	cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, e.Components, modern.CompCountry)
	if !hasCC {
		return 0, "", 0
	}
	fx := ws.Ledger.FXRates[prop.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	scaleUSD := func(usdMinor kernel.Amount) kernel.Amount {
		return maxAmount(modern.ScaleUSDReal2026ToLocal(usdMinor, cc.CPIIndex, fx), 100)
	}
	destPool := cc.HouseholdPoolID
	switch intr.StoryletID {
	case modern.StoryletRERenoPermitOverrun:
		if choiceID == "pay_expedite" {
			cost, _ := kernel.MulDiv(maxAmount(prop.CurrentValue, prop.PurchasePrice), 5, 100)
			return maxAmount(cost, 100), prop.Currency, destPool
		}
	case modern.StoryletREVocationSTRReg:
		if choiceID == "register_str_license" {
			if cc.TreasuryID != 0 {
				destPool = cc.TreasuryID
			}
			return scaleUSD(200_000), prop.Currency, destPool
		}
	case modern.StoryletRENonpayingEviction:
		switch choiceID {
		case "file_formal_eviction":
			return scaleUSD(150_000), prop.Currency, destPool
		case "cash_for_keys":
			return scaleUSD(250_000), prop.Currency, destPool
		}
	case modern.StoryletREMunicipalRezoning:
		if choiceID == "hire_zoning_counsel" {
			return scaleUSD(400_000), prop.Currency, destPool
		}
	}
	return 0, "", 0
}

func (e *Engine) resolveRealEstateStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	if e == nil || ctx == nil || ctx.State == nil {
		return
	}
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	propEnt := ws.Entities.Get(intr.TargetID)
	if propEnt == nil || !propEnt.Alive || propEnt.Kind != kernel.KindProperty {
		return
	}
	prop, hasP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty)
	if !hasP {
		return
	}

	propIdx := prop.BaselinePropertyIndex
	cpiIdx := prop.BaselineCPIIndex
	depth := kernel.Amount(1_000_000_000)
	if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
		if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); hasCi {
			if ci.PropertyIndex > 0 {
				propIdx = ci.PropertyIndex
			}
			if ci.MonthlyDepthUSD > 0 {
				depth = ci.MonthlyDepthUSD
			}
			if ctEnt := ws.Entities.Get(ci.CountryID); ctEnt != nil {
				if pCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, ctx.Components, modern.CompCountry); hasCC && pCC.CPIIndex > 0 {
					cpiIdx = pCC.CPIIndex
				}
			}
		}
	}
	resCcy := prop.Currency
	if resEnt := ws.Entities.Get(pc.ResidenceCountryID); resEnt != nil {
		if rCC, hasRCC, _ := kernel.GetComponent[modern.CountryComponent](resEnt, ctx.Components, modern.CompCountry); hasRCC {
			resCcy = rCC.Currency
		}
	}

	cost, costCcy, poolID := e.realEstateInterruptCostLocal(ws, intr, choiceID)
	if cost > 0 && poolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, costCcy, resCcy, cost, depth, "property:storylet_"+choiceID); err != nil {
			return
		}
	}

	switch intr.StoryletID {
	case modern.StoryletRERenoPermitOverrun:
		switch choiceID {
		case "pay_expedite":
			prop.RenovationCostBasis += cost
			prop.Condition = clampFloat(prop.Condition+5.0, 20.0, 100.0)
		case "delay_permits":
			prop.RenovationLockUntil += 2
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
		case "cut_corners":
			prop.Condition = clampFloat(prop.Condition-8.0, 20.0, 100.0)
			pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+3.0, 0, 100)
		}
	case modern.StoryletREVocationSTRReg:
		switch choiceID {
		case "register_str_license":
			if prop.RentAskMult < 1.0 {
				prop.RentAskMult = 1.0
			}
			prop.RentAskMult = math.Min(1.15, prop.RentAskMult+0.05)
		case "convert_long_term":
			prop.UseMode = modern.PropUseRental
		case "private_retreat_only":
			prop.ManagedByAgency = false
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3.0, 0, 100)
		}
	case modern.StoryletRENonpayingEviction:
		prop.TenantEvictionActive = false
		prop.TenantArrearsMonths = 0
		switch choiceID {
		case "file_formal_eviction":
			prop.VacantMonths = 2
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_eviction", map[string]kernel.ParamValue{
				"Property": kernel.EntityParam(propEnt.ID),
				"City":     kernel.EntityParam(prop.CityID),
			}), nil)
		case "cash_for_keys":
			prop.VacantMonths = 1
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2.0, 0, 100)
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_eviction", map[string]kernel.ParamValue{
				"Property": kernel.EntityParam(propEnt.ID),
				"City":     kernel.EntityParam(prop.CityID),
			}), nil)
		case "negotiate_payment_plan":
			if kernel.SplitRNG(ws.Seed, "re_evict_neg", propEnt.ID, ws.Clock.Tick).Float64() < 0.55 {
				prop.VacantMonths = 0
				prop.LeaseMonthsLeft = 6
			} else {
				prop.VacantMonths = 2
				prop.Condition = clampFloat(prop.Condition-8.0, 20.0, 100.0)
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_eviction", map[string]kernel.ParamValue{
					"Property": kernel.EntityParam(propEnt.ID),
					"City":     kernel.EntityParam(prop.CityID),
				}), nil)
			}
		}
	case modern.StoryletREMunicipalRezoning:
		switch choiceID {
		case "hire_zoning_counsel", "attend_public_hearing":
			prob := 0.40
			bonusBps := int64(2000)
			if choiceID == "hire_zoning_counsel" {
				prob = 0.70
				bonusBps = 2500
			} else {
				actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5.0, 0, 100)
			}
			if kernel.SplitRNG(ws.Seed, "re_rezone", propEnt.ID, ws.Clock.Tick).Float64() < prob {
				prop.RezonedBonusBps = bonusBps
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_rezoned", map[string]kernel.ParamValue{
					"Property": kernel.EntityParam(propEnt.ID),
					"City":     kernel.EntityParam(prop.CityID),
					"Pct":      kernel.IntParam(bonusBps / 100),
				}), nil)
			}
		case "decline_rezoning":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2.0, 0, 100)
		}
	}
	prop.CurrentValue = modern.ComputePropertyCurrentValueWithCPI(prop, propIdx, cpiIdx)
	_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

func pickLangLocal(lang, en, ru string) string {
	if lang == "ru" {
		return ru
	}
	return en
}

func canAffordWithAutoFX(ws *kernel.WorldState, actorID kernel.EntityID, reqCcy, _ kernel.ResourceID, amt kernel.Amount, fallbackReqFX ...float64) bool {
	if amt <= 0 {
		return true
	}
	if ws.Ledger.Balance(actorID, reqCcy) >= amt {
		return true
	}
	reqFX := ws.Ledger.FXRates[reqCcy]
	if reqFX <= 0 && len(fallbackReqFX) > 0 && fallbackReqFX[0] > 0 {
		reqFX = fallbackReqFX[0]
	}
	if reqFX <= 0 {
		return false
	}
	reqUSD := float64(amt) / reqFX
	var availUSD float64
	if acc, ok := ws.Ledger.Accounts[actorID]; ok {
		ccys := make([]kernel.ResourceID, 0, len(acc))
		for ccy := range acc {
			ccys = append(ccys, ccy)
		}
		slices.Sort(ccys)
		for _, ccy := range ccys {
			bal := acc[ccy]
			fx := ws.Ledger.FXRates[ccy]
			if bal > 0 && fx > 0 {
				availUSD += float64(bal) / fx
			}
		}
	}
	// Include 3% buffer for FX spread when converting from non-target currencies.
	return availUSD >= reqUSD*1.03
}

func clampFloat(v, lo, hi float64) float64 {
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

func addCopingTrait(pc *modern.PersonComponent, trait string) {
	if pc == nil || trait == "" || slices.Contains(pc.CopingTraits, trait) {
		return
	}
	pc.CopingTraits = append(pc.CopingTraits, trait)
	slices.Sort(pc.CopingTraits)
}

func adjustRelKindStrength(ws *kernel.WorldState, actorID kernel.EntityID, kind string, delta float64) {
	if ws == nil || ws.Graph == nil {
		return
	}
	for _, rel := range ws.Graph.Outgoing(actorID, kind) {
		target := ws.Entities.Get(rel.OtherEnd(actorID))
		if target == nil || !target.Alive {
			continue
		}
		rel.Strength = clampFloat(rel.Strength+delta, 0, 100)
	}
}

func (e *Engine) resolveFamilyPovertyWorkPressure(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch choiceID {
	case "take_teen_work":
		pc.ActiveSideHustle = modern.SideHustleTeenPartTime
		pc.TeenWorkRemitShare = 0.50
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
		adjustRelKindStrength(ws, actor.ID, kernel.RelParent, 4)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.side_hustle_changed", map[string]kernel.ParamValue{
			"Hustle": kernel.RefParam(kernel.NewTextRef("modern.hustle."+modern.SideHustleTeenPartTime, nil)),
		}), nil)
	case "refuse_stay_school":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		addSoftCapStatDelta(actor, pc, true, "core:stat:education", 2)
		adjustRelKindStrength(ws, actor.ID, kernel.RelParent, -4)
	case "seek_aid_stipend":
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		shield := modern.WelfarePolicyFor(modern.EffectiveWelfareTier(cc)).FamilyPovertyShield
		multBps := int64(math.Round((0.50 + shield) * 1000))
		grant, _ := kernel.MulDiv(scaledWage/4, multBps, 1000)
		if grant < 25_000 {
			grant = 25_000
		}
		payer := cc.TreasuryID
		if payer == 0 {
			payer = cc.HouseholdPoolID
		}
		if payer != 0 && cc.Currency != "" {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, payer, actor.ID, cc.Currency, grant, "family:youth_aid_grant", true)
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
		addSoftCapStatDelta(actor, pc, true, "core:stat:education", 1)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

func (e *Engine) resolveEmergencyOutreachRescue(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch choiceID {
	case "accept_clinic_aid":
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+14, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-6, 0, 100)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.emergency_outreach_rescue", nil), nil)
	case "accept_caseworker_plan":
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+6, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
		pc.JobSearchActive = true
		pc.NotSeekingJob = false
		if pc.WelfareProgram == "" || pc.WelfareMonthsLeft <= 0 {
			pol := modern.WelfarePolicyFor(modern.EffectiveWelfareTier(cc))
			citOrPR := modern.IsCitizenOrPermanentResident(pc, cc.ISO3, ws.Clock.Tick)
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			if monthly := modern.ComputeSocialAssistMonthly(pol, scaledWage, citOrPR); monthly > 0 {
				payer := cc.TreasuryID
				if payer == 0 {
					payer = cc.HouseholdPoolID
				}
				if payer != 0 && cc.Currency != "" {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, payer, actor.ID, cc.Currency, monthly, "welfare:"+modern.WelfareProgramBasicAid, true)
				}
				pc.WelfareProgram = modern.WelfareProgramBasicAid
				pc.WelfareMonthsLeft = 5
				pc.WelfareMonthlyLocal = monthly
				pc.WelfareCurrency = cc.Currency
				pc.WelfareCountryID = pc.ResidenceCountryID
			}
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.emergency_outreach_rescue", nil), nil)
	default: // decline_aid
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

func (e *Engine) resolveBereavementMourning(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor, pc, _, _, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch choiceID {
	case "leave":
		ws.Focus = kernel.FocusRecover
		if until := ws.Clock.Tick + 3; until > pc.TherapyBufferUntilTick {
			pc.TherapyBufferUntilTick = until
		}
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventReliefShock,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: actor.ID,
			Payload: modern.ReliefShockPayload{
				PersonID: actor.ID,
				Key:      "bereavement_leave",
				Shock: modern.ReliefEventShock{
					ID:             "bereavement_leave",
					ImmediateDelta: -6.0,
					AfterglowPeak:  -4.0,
					HalfLifeMonths: 2.0,
					MaxMonths:      4,
					Source:         kernel.NewTextRef("modern.delta.stress", nil),
				},
			},
		})
	case "family":
		for _, rk := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelSpouse, kernel.RelChild} {
			adjustRelKindStrength(ws, actor.ID, rk, 6)
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventReliefShock,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: actor.ID,
			Payload: modern.ReliefShockPayload{
				PersonID: actor.ID,
				Key:      "bereavement_family",
				Shock: modern.ReliefEventShock{
					ID:             "bereavement_family",
					ImmediateDelta: -4.0,
					AfterglowPeak:  -3.0,
					HalfLifeMonths: 2.0,
					MaxMonths:      3,
					Source:         kernel.NewTextRef("modern.delta.stress", nil),
				},
			},
		})
	case "work":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-2, 0, 100)
		addCopingTrait(&pc, modern.CopingWorkaholicNumbing)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
	if intr.TargetID != 0 && pc.AgeYears >= 16 && pc.LegalStatus != modern.LegalStatusIncarcerated && !hasPendingStoryletSim(ws, modern.StoryletFuneralRites) {
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletFuneralRites, intr.TargetID, ws.Clock.Tick),
			StoryletID: modern.StoryletFuneralRites,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   ws.NextEventSeq(),
			TargetID:   intr.TargetID,
			Title:      kernel.NewTextRef("modern.story.funeral_rites.title", map[string]kernel.ParamValue{"Target": kernel.EntityParam(intr.TargetID)}),
			Body:       kernel.NewTextRef("modern.story.funeral_rites.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(intr.TargetID)}),
			Choices: []kernel.InterruptChoice{
				{ID: "simple_memorial", Label: kernel.NewTextRef("modern.story.funeral_rites.choice_simple", nil)},
				{ID: "religious_funeral", Label: kernel.NewTextRef("modern.story.funeral_rites.choice_religious", nil)},
				{ID: "celebration_of_life", Label: kernel.NewTextRef("modern.story.funeral_rites.choice_celebration", nil)},
			},
		})
	}
}

func (e *Engine) resolveStressBreak(ctx *kernel.TickContext, tier int, choiceID string) {
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch tier {
	case 1:
		switch choiceID {
		case "adaptive":
			adaptPool := []string{modern.CopingJournaling, modern.CopingExerciseOutlet, modern.CopingConfidant}
			picked := adaptPool[kernel.SplitRNG(ws.Seed, "stress_coping_adapt", actor.ID, ws.Clock.Tick).IntN(len(adaptPool))]
			addCopingTrait(&pc, picked)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-8, 0, 100)
			ws.Focus = kernel.FocusRecover
		case "maladaptive":
			malPool := []string{modern.CopingComfortSpending, modern.CopingSubstanceUse, modern.CopingWorkaholicNumbing}
			picked := malPool[kernel.SplitRNG(ws.Seed, "stress_coping_mal", actor.ID, ws.Clock.Tick).IntN(len(malPool))]
			addCopingTrait(&pc, picked)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-12, 0, 100)
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-3, 0, 100)
		case "stoic":
			addCopingTrait(&pc, modern.CopingCynicalDetachment)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-2, 0, 100)
		}
	case 2:
		switch choiceID {
		case "leave":
			ws.Focus = kernel.FocusRecover
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-14, 0, 100)
			pc.JobSearchActive = false
			if until := ws.Clock.Tick + 6; until > pc.TherapyBufferUntilTick {
				pc.TherapyBufferUntilTick = until
			}
		case "retreat":
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			fee := (scaledWage * 3) / 4
			if cc.HouseholdPoolID != 0 && cc.Currency != "" && fee > 0 {
				depth := city.MonthlyDepthUSD
				if depth <= 0 {
					depth = 1_000_000_000
				}
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, fee, depth, "health:stress_retreat")
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-22, 0, 100)
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+6, 0, 100)
			if until := ws.Clock.Tick + 6; until > pc.TherapyBufferUntilTick {
				pc.TherapyBufferUntilTick = until
			}
		case "push":
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-6, 0, 100)
			if until := ws.Clock.Tick + 6; until > pc.HealthNeglectUntilTick {
				pc.HealthNeglectUntilTick = until
			}
			addCopingTrait(&pc, modern.CopingWorkaholicNumbing)
		}
	default:
		ws.Focus = kernel.FocusRecover
		pc.ActiveSideHustle = ""
		pc.SideHustleMonths = 0
		pc.TeenWorkRemitShare = 0
		if until := ws.Clock.Tick + 6; until > pc.TherapyBufferUntilTick {
			pc.TherapyBufferUntilTick = until
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-8, 0, 100)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

func (e *Engine) applyStoryletExtendedHooks(ctx *kernel.TickContext, actor *kernel.Entity, chosen *modern.StoryletChoiceDef) {
	if ctx == nil || ctx.State == nil || actor == nil || !actor.Alive || chosen == nil {
		return
	}
	ws := ctx.State
	if chosen.RelStrengthDelta != 0 && ws.Graph != nil {
		for _, rk := range []string{
			kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner,
			kernel.RelParent, kernel.RelChild, kernel.RelFriend,
		} {
			adjustRelKindStrength(ws, actor.ID, rk, chosen.RelStrengthDelta)
		}
	}
	if chosen.EmitReliefShock != "" && ctx.Bus != nil {
		if shock, ok := modern.ReliefShockForStoryletPreset(chosen.EmitReliefShock); ok {
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventReliefShock,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: actor.ID,
				Payload: modern.ReliefShockPayload{
					PersonID: actor.ID,
					Key:      "storylet:" + chosen.EmitReliefShock,
					Shock:    shock,
				},
			})
		}
	}
	if (chosen.PropertyConditionDelta != 0 || chosen.BusinessProdDelta != 0) && ws.Graph != nil {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			target := ws.Entities.Get(edge.To)
			if target == nil || !target.Alive {
				continue
			}
			if chosen.PropertyConditionDelta != 0 && target.Kind == kernel.KindProperty {
				if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](target, e.Components, modern.CompProperty); ok {
					if prop.Condition <= 0 {
						prop.Condition = 100
					}
					prop.Condition = clampFloat(prop.Condition+chosen.PropertyConditionDelta, 20, 100)
					_ = kernel.SetComponent(target, e.Components, modern.CompProperty, prop)
				}
			}
			if chosen.BusinessProdDelta != 0 && (target.Kind == kernel.KindBusiness || target.Kind == kernel.KindFirm) {
				if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](target, e.Components, modern.CompFirm); ok {
					if fc.Productivity <= 0 {
						fc.Productivity = 1.0
					}
					fc.Productivity = clampFloat(fc.Productivity+chosen.BusinessProdDelta, 0.25, 2.50)
					_ = kernel.SetComponent(target, e.Components, modern.CompFirm, fc)
				}
			}
		}
	}
}

func (e *Engine) disasterInterruptCostLocal(ws *kernel.WorldState, storyletID, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if e == nil || ws == nil || (storyletID != modern.StoryletDisasterStrike && storyletID != modern.StoryletDisasterTsunamiEvac) {
		return 0, "", 0
	}
	if choiceID != "evacuate" {
		return 0, "", 0
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return 0, "", 0
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return 0, "", 0
	}
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cEnt == nil {
		return 0, "", 0
	}
	cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
	if !hasCC || cc.HouseholdPoolID == 0 || cc.Currency == "" {
		return 0, "", 0
	}
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	localAmt := modern.ScaleUSDReal2026ToLocal(35_000, modern.USCPIIndex(ws, e.Components), fx)
	if localAmt < 100 {
		localAmt = 100
	}
	return localAmt, cc.Currency, cc.HouseholdPoolID
}

func (e *Engine) resolveDisasterStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	if e == nil || ctx == nil || ctx.State == nil {
		return
	}
	ws := ctx.State
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch choiceID {
	case "evacuate":
		if cost, ccy, poolID := e.disasterInterruptCostLocal(ws, intr.StoryletID, choiceID); cost > 0 && poolID != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, cost, 1_000_000_000, "disaster:evacuate")
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4.0, 0, 100)
		hpBoost := 2.0
		if intr.StoryletID == modern.StoryletDisasterTsunamiEvac {
			hpBoost = 3.0
		}
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+hpBoost, 0, 100)
	case "shelter_rebuild":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-1.5, 0, 100)
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			target := ws.Entities.Get(edge.To)
			if target == nil || !target.Alive || target.Kind != kernel.KindProperty {
				continue
			}
			if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](target, e.Components, modern.CompProperty); ok && prop.CityID == pc.ResidenceCityID {
				if prop.Condition <= 0 {
					prop.Condition = 100
				}
				prop.Condition = clampFloat(prop.Condition+3.0, 20, 100)
				_ = kernel.SetComponent(target, e.Components, modern.CompProperty, prop)
			}
		}
	case "mutual_aid":
		addSoftCapStatDelta(actor, pc, true, "core:stat:reputation", 2.5)
		adjustRelKindStrength(ws, actor.ID, kernel.RelFriend, 2.0)
		if ctx.Bus != nil {
			if shock, ok := modern.ReliefShockForStoryletPreset("community_bond"); ok {
				ctx.Bus.Emit(kernel.Event{
					Type:     modern.EventReliefShock,
					Tick:     ws.Clock.Tick,
					Seq:      ws.NextEventSeq(),
					SourceID: actor.ID,
					Payload: modern.ReliefShockPayload{
						PersonID: actor.ID,
						Key:      "disaster:mutual_aid",
						Shock:    shock,
					},
				})
			}
		}
	}
	_ = cc
}
