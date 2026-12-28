package sim

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// --- 7. Relocate (with Exit Tax on departing high-wealth residents) ---

type RelocatePayload struct {
	TargetCityID    kernel.EntityID `json:"target_city_id"`
	PartnerPlan     string          `json:"partner_plan,omitempty"` // "" | "move_together" | "long_distance" | "split_up"
	AccompanyFamily bool            `json:"accompany_family,omitempty"`
}

type relocatePlan struct {
	ActorID           kernel.EntityID
	FromCountryID     kernel.EntityID
	FromTreasuryID    kernel.EntityID
	FromHHPool        kernel.EntityID
	FromCurrency      kernel.ResourceID
	TargetCityID      kernel.EntityID
	TargetCountryID   kernel.EntityID
	TargetCurrency    kernel.ResourceID
	TargetHHPool      kernel.EntityID
	MovingCostLocal   kernel.Amount
	ExitTaxFromLocal  kernel.Amount
	DepthUSD          kernel.Amount
	PartnerPlan       string
	AccompanyFamily   bool
	PartnerID         kernel.EntityID
	PartnerRelID      kernel.RelationID
	PartnerMoveOdds   float64
	OldLeaseID        kernel.ContractID
	LeaseCloseNet     kernel.Amount // >0 Actor pays break/arrears, <0 FromHHPool refunds deposit
	SchoolTransferFee kernel.Amount
	FromCityID        kernel.EntityID
	TargetLatitude    float64
}

type relocateHandler struct{ eng *Engine }

func (h *relocateHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RelocatePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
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
	partnerPlan := p.PartnerPlan
	if partnerPlan != "" && partnerPlan != "move_together" && partnerPlan != "long_distance" && partnerPlan != "split_up" {
		return ActionPlan{}, fmt.Errorf("%w: unknown relocate partner_plan %q", ErrInvalidCommand, p.PartnerPlan)
	}
	accompanyFamily := p.AccompanyFamily || partnerPlan == "move_together"
	if p.AccompanyFamily && partnerPlan == "" {
		partnerPlan = "move_together"
	}
	isDomestic := tCity.CountryID == pc.ResidenceCountryID
	// v5.0.0: International relocation institutional gates (wartime male exit ban, guardianship travel gate, Hague child consent).
	if !isDomestic {
		minorResChildren := 0
		hasNonAccompCoParent := false
		for _, ce := range state.Graph.Outgoing(actor.ID, kernel.RelChild) {
			if ch := state.Entities.Get(ce.To); ch != nil && ch.Alive {
				if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](ch, h.eng.Components, modern.CompPerson); okC && cpc.AgeYears < 18 {
					minorResChildren++
					if cpID := kernel.EntityID(ce.Meta["coparent_id"]); cpID != 0 && cpID != actor.ID {
						if cpEnt := state.Entities.Get(cpID); cpEnt != nil && cpEnt.Alive && !accompanyFamily {
							hasNonAccompCoParent = true
						}
					}
				}
			}
		}
		if blocked, errCode := modern.IsBlockedByWartimeExitBan(fromCC.ISO3, state.Clock.Year(state.Clock.Tick), pc, minorResChildren); blocked {
			return ActionPlan{}, &ActionBlockedError{Code: ErrorCode(errCode), Status: wire.ActionStatusBlocked, Detail: errCode}
		}
		if gProf := modern.GenderInstitutionProfileForISO3(fromCC.ISO3, state.Clock.Year(state.Clock.Tick)); gProf.MaleGuardianshipRequired && gProf.WBLMobility < 50.0 &&
			(pc.BiologicalSex == modern.BioSexFemale || pc.GenderIdentity == modern.GenderWoman) {
			return ActionPlan{}, &ActionBlockedError{
				Code:   ErrorCode(modern.ErrCodeGuardianshipRequired),
				Status: wire.ActionStatusPrereq,
				Detail: modern.ErrCodeGuardianshipRequired,
			}
		}
		if modern.RequiresHagueChildConsent(fromCC.ISO3, tCC.ISO3, minorResChildren > 0 && accompanyFamily, hasNonAccompCoParent, pc.HagueConsentObtained) {
			return ActionPlan{}, &ActionBlockedError{
				Code:   "modern.err.hague_consent_required",
				Status: wire.ActionStatusPrereq,
				Detail: "modern.err.hague_consent_required",
			}
		}
	}
	// v1.4.0 Distance- and household-scaled relocation cost for BOTH domestic & international moves.
	var fromCity modern.CityComponent
	if fCityEnt := state.Entities.Get(pc.ResidenceCityID); fCityEnt != nil {
		fromCity, _, _ = kernel.GetComponent[modern.CityComponent](fCityEnt, h.eng.Components, modern.CompCity)
	}
	fromWageTarget := modern.ConvertCurrencyFX(state, modern.ScaledNominalAmount(fromCity.MedianFormalWage, fromCC.CPIIndex, state.RedenomFactor[fromCC.Currency]), fromCC.Currency, tCC.Currency)
	toWageTarget := modern.ScaledNominalAmount(tCity.MedianFormalWage, tCC.CPIIndex, state.RedenomFactor[tCC.Currency])
	distKm := modern.ApproxCityDistanceKm(fromCity.Latitude, fromCC.TZOffset, tCity.Latitude, tCC.TZOffset)
	hasPartner := false
	minorChildren := 0
	var schoolTransferFee kernel.Amount
	for _, ce := range state.Graph.Outgoing(actor.ID, kernel.RelChild) {
		if ch := state.Entities.Get(ce.To); ch != nil && ch.Alive {
			if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](ch, h.eng.Components, modern.CompPerson); okC && cpc.AgeYears < 18 && cpc.ResidenceCityID == pc.ResidenceCityID {
				minorChildren++
				if cpc.AgeYears >= 6 && cpc.SchoolStatus == modern.SchoolStatusEnrolled {
					schoolTransferFee += modern.ComputeSchoolTransferFee(toWageTarget, cpc.ChildSchoolPlan)
				}
			}
		}
	}
	if pRelTmp, _ := activeHouseholdPartnerRel(state, h.eng.Components, actor.ID); pRelTmp != nil && accompanyFamily {
		hasPartner = true
	}
	ownsVehicle := false
	for _, ie := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if it := state.Entities.Get(ie.To); it != nil && it.Alive && it.Kind == kernel.KindItem {
			if ic, okI, _ := kernel.GetComponent[modern.ItemComponent](it, h.eng.Components, modern.CompItem); okI && ic.Slot == "vehicle" {
				ownsVehicle = true
				break
			}
		}
	}
	movingCost := modern.ComputeRelocationCostLocal(isDomestic, distKm, fromWageTarget, toWageTarget, hasPartner, minorChildren, ownsVehicle)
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

	// v1.4.0 Check total upfront affordability (moving + positive lease break + exit tax + school transfer fee).
	totalUpfrontTarget := movingCost + schoolTransferFee
	if leaseCloseNet > 0 {
		totalUpfrontTarget += modern.ConvertCurrencyFX(state, leaseCloseNet, fromCC.Currency, tCC.Currency)
	}
	if exitTaxFromLocal > 0 {
		totalUpfrontTarget += modern.ConvertCurrencyFX(state, exitTaxFromLocal, fromCC.Currency, tCC.Currency)
	}
	if !canAffordWithAutoFX(state, actor.ID, tCC.Currency, fromCC.Currency, totalUpfrontTarget) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalUpfrontTarget,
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
	if leaseCloseNet > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.lease_break", nil),
			Before: h.eng.FormatDisplayMoney(0, fromCC.Currency),
			After:  h.eng.FormatDisplayMoney(leaseCloseNet, fromCC.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(leaseCloseNet, fromCC.Currency),
		})
	}
	if schoolTransferFee > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.school_transfer", nil),
			Before: h.eng.FormatDisplayMoney(0, tCC.Currency),
			After:  h.eng.FormatDisplayMoney(schoolTransferFee, tCC.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(schoolTransferFee, tCC.Currency),
		})
	}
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
			ActorID:           actor.ID,
			FromCountryID:     pc.ResidenceCountryID,
			FromTreasuryID:    fromCC.TreasuryID,
			FromHHPool:        fromCC.HouseholdPoolID,
			FromCurrency:      fromCC.Currency,
			TargetCityID:      p.TargetCityID,
			TargetCountryID:   tCity.CountryID,
			TargetCurrency:    tCC.Currency,
			TargetHHPool:      tCC.HouseholdPoolID,
			MovingCostLocal:   movingCost,
			ExitTaxFromLocal:  exitTaxFromLocal,
			DepthUSD:          tCity.MonthlyDepthUSD,
			PartnerPlan:       partnerPlan,
			AccompanyFamily:   accompanyFamily,
			PartnerID:         pID,
			PartnerRelID:      pRelID,
			PartnerMoveOdds:   moveOdds,
			OldLeaseID:        oldLeaseID,
			LeaseCloseNet:     leaseCloseNet,
			SchoolTransferFee: schoolTransferFee,
			FromCityID:        pc.ResidenceCityID,
			TargetLatitude:    tCity.Latitude,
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
	if p.SchoolTransferFee > 0 && p.TargetHHPool != 0 {
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TargetHHPool, p.TargetCurrency, p.FromCurrency, p.SchoolTransferFee, depth, "education:school_transfer")
	}
	if p.ExitTaxFromLocal > 0 && p.FromTreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.FromTreasuryID, p.FromCurrency, p.TargetCurrency, p.ExitTaxFromLocal, depth, "relocate:exit_tax"); err == nil {
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.exit_tax", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(p.FromCountryID),
			}), nil)
		} else {
			// E-P0-9: Record enforceable non-dischargeable tax lien if exit tax cannot be settled immediately.
			installment := max(p.ExitTaxFromLocal/24, 100)
			ws.Contracts.Add(kernel.Contract{
				Kind:          "tax",
				Direction:     kernel.DirectionOutflow,
				Priority:      kernel.PriorityTax,
				Payer:         p.ActorID,
				Payee:         p.FromTreasuryID,
				Resource:      p.FromCurrency,
				Amount:        installment,
				ArrearsAmount: p.ExitTaxFromLocal,
				OnDefault:     kernel.DefaultAccrueArrears,
				Source:        kernel.NewTextRef("modern.chron.exit_tax", map[string]kernel.ParamValue{"Country": kernel.EntityParam(p.FromCountryID)}),
				CreatedAt:     ws.Clock.Tick,
				ExpiresAt:     ws.Clock.Tick + 60,
				Active:        true,
			})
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

	// v1.4.0 Domestic inter-city social & stress friction + school-age child transition & emigrant <12 heritage seeding.
	if p.TargetCountryID == p.FromCountryID && p.FromCityID != p.TargetCityID {
		for _, kind := range []string{kernel.RelAcquaintance, kernel.RelColleague} {
			for _, edge := range ws.Graph.Outgoing(p.ActorID, kind) {
				if oEnt := ws.Entities.Get(edge.To); oEnt != nil && oEnt.Alive {
					if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](oEnt, ctx.Components, modern.CompPerson); okO && opc.ResidenceCityID == p.FromCityID {
						edge.Strength = kernel.Clamp(edge.Strength-4.0, 0, 100)
					}
				}
			}
		}
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:        fmt.Sprintf("domestic_relocation_stress_%d", ws.Clock.Tick),
			EntityID:  p.ActorID,
			Stat:      "core:stat:stress",
			Op:        kernel.ModAdd,
			Value:     3.0,
			Source:    kernel.NewTextRef("modern.cause.domestic_relocation", nil),
			ExpiresAt: ws.Clock.Tick + 3,
		})
	}
	monthOfYear := int(ws.Clock.Tick%12) + 1
	isMidTerm := modern.IsMidTermSchoolMonth(monthOfYear, p.TargetLatitude)
	fromISO := resolveCountryISO3(ws, ctx.Components, p.FromCountryID)
	for _, ce := range ws.Graph.Outgoing(p.ActorID, kernel.RelChild) {
		ch := ws.Entities.Get(ce.To)
		if ch == nil || !ch.Alive {
			continue
		}
		cPC, okCh, _ := kernel.GetComponent[modern.PersonComponent](ch, ctx.Components, modern.CompPerson)
		if !okCh || cPC.AgeYears >= 18 || cPC.ResidenceCityID != p.FromCityID {
			continue
		}
		cPC.ResidenceCityID = p.TargetCityID
		cPC.ResidenceCountryID = p.TargetCountryID
		if cPC.AgeYears >= 6 && cPC.SchoolStatus == modern.SchoolStatusEnrolled {
			if isMidTerm {
				cPC.SchoolTransitionMonths = 3
				ch.BaseStats["core:stat:stress"] = kernel.Clamp(ch.BaseStats["core:stat:stress"]+6.0, 0, 100)
			} else {
				ch.BaseStats["core:stat:stress"] = kernel.Clamp(ch.BaseStats["core:stat:stress"]+3.0, 0, 100)
			}
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
		}
		if p.TargetCountryID != p.FromCountryID && cPC.AgeYears < 12 && fromISO != "" {
			for _, l := range modern.CountryLanguageProfileForISO(fromISO).PrimaryLangs {
				if !slices.Contains(cPC.HeritageLangIDs, l) {
					cPC.HeritageLangIDs = append(cPC.HeritageLangIDs, l)
				}
			}
			cPC.EmigratedUnderAge12 = true
			if cPC.HeritageLangPlan == "" {
				cPC.HeritageLangPlan = modern.HeritagePlanHomeOnly
			}
		}
		_ = kernel.SetComponent(ch, ctx.Components, modern.CompPerson, cPC)
	}

	if p.TargetCountryID != p.FromCountryID {
		h.eng.checkBorderDraftEvasionArrest(ctx, actor, &pc, p.TargetCountryID)
		// V32-SIM-18: Convert incompatible domestic full-time on-campus degrees on cross-border relocation.
		targetISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID)
		if targetISO != "" && len(pc.EnrolledDegrees) > 0 {
			for i := range pc.EnrolledDegrees {
				ed := &pc.EnrolledDegrees[i]
				if ed.CountryISO3 != "" && !strings.EqualFold(ed.CountryISO3, targetISO) && ed.StudyMode != modern.StudyModeOpenUniversity {
					ed.StudyMode = modern.StudyModeOpenUniversity
				}
			}
			pc.SyncEnrolledDegrees(pc.EnrolledDegrees)
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}
	if tISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID); p.TargetCountryID != p.FromCountryID && p.AccompanyFamily && len(collectAccompanyingFamilyIDsForISO(ws, ctx.Components, p.ActorID, tISO)) > 0 {
		// V32-SIM-18: Honor PartnerMoveOdds roll before relocating the partner on international family moves.
		skipPartnerID := kernel.EntityID(0)
		if p.PartnerID != 0 && p.PartnerPlan == "move_together" {
			rng := kernel.SplitRNG(ws.Seed, "relocate_partner", p.PartnerID, ws.Clock.Tick)
			pRel := ws.Graph.Get(p.PartnerRelID)
			if rng.Float64() >= p.PartnerMoveOdds {
				skipPartnerID = p.PartnerID
				if pRel != nil {
					if pRel.Meta == nil {
						pRel.Meta = make(map[string]float64)
					}
					modern.SetRelationTag(pRel, "ldr")
					pRel.Meta[modern.MetaStrain] = clampFloat(pRel.Meta[modern.MetaStrain]+6, 0, 100)
				}
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.partner_declined_move", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.PartnerID)}), nil)
			} else if pRel != nil {
				if pRel.Meta == nil {
					pRel.Meta = make(map[string]float64)
				}
				pRel.Meta[modern.MetaStrain] = clampFloat(pRel.Meta[modern.MetaStrain]+12, 0, 100)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.partner_moved_together", map[string]kernel.ParamValue{"Target": kernel.EntityParam(p.PartnerID)}), nil)
			}
		}
		moveAccompanyingFamilyExcluding(ctx, p.ActorID, &pc, tISO, p.TargetCountryID, p.TargetCityID, skipPartnerID)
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
		// V32-SIM-17 & V32-SIM-18: Decrement old employer headcount, forfeit unvested RSUs, and tag former_boss.
		if empEnt := ws.Entities.Get(activeCar.EmployerID); empEnt != nil && empEnt.Alive {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, comps, modern.CompFirm); hasF && fc.Headcount > 1 {
				fc.Headcount--
				_ = kernel.SetComponent(empEnt, comps, modern.CompFirm, fc)
			}
		}
		forfeitActiveRSUs(ws, actor.ID, activeCar.EmployerID)
		for _, br := range ws.Graph.Outgoing(actor.ID, kernel.RelBoss) {
			modern.SetRelationTag(br, "former_boss")
		}
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy) {
			ws.Graph.Remove(edge.ID)
		}
		pc.BandwidthUsed = maxIntSim(pc.BandwidthUsed-activeCar.BandwidthCost, 0)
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
