package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

// v0.13.2 Reproduction, Fertility, Pregnancy, Prenatal Prep, IVF/Surrogacy, Adoption & Parental Leave commands.
const (
	CmdFamilyPlan            = "modern:family_plan"
	CmdEndParentalLeaveEarly = "modern:end_parental_leave_early"
)

func registerV0132ReproductionCommands(e *Engine) {
	e.RegisterCommand(CmdFamilyPlan, &familyPlanHandler{eng: e})
	e.RegisterCommand(CmdEndParentalLeaveEarly, &endParentalLeaveEarlyHandler{eng: e})
}

// FamilyPlanPayload selects a unified v0.13.2 family-planning operation.
type FamilyPlanPayload struct {
	Kind          string          `json:"kind"` // "toggle_ttc" | "set_prenatal_prep" | "preserve_fertility" | "start_ivf" | "start_surrogacy" | "start_adoption"
	PartnerID     kernel.EntityID `json:"partner_id,omitempty"`
	PrepTier      string          `json:"prep_tier,omitempty"` // "standard" | "comprehensive"
	UseDonorEgg   bool            `json:"use_donor_egg,omitempty"`
	UseDonorSperm bool            `json:"use_donor_sperm,omitempty"`
	CrossBorder   bool            `json:"cross_border,omitempty"`
	AdoptBracket  string          `json:"adopt_bracket,omitempty"` // "infant" | "young" | "older"
	International bool            `json:"international,omitempty"`
}

type familyPlanInternal struct {
	Payload              FamilyPlanPayload
	ActorID              kernel.EntityID
	PartnerID            kernel.EntityID
	GestatorID           kernel.EntityID
	CountryID            kernel.EntityID
	CityID               kernel.EntityID
	HHPoolID             kernel.EntityID
	Currency             kernel.ResourceID
	DepthUSD             kernel.Amount
	Cost                 kernel.Amount
	EnableTTC            bool
	TargetPrepTier       string
	EggAgeYears          int
	QueueMonths          int
	ExtraterritorialRisk bool
	CountryISO3          string
}

type familyPlanHandler struct{ eng *Engine }

func (e *Engine) resolveFamilyPartner(state *kernel.WorldState, actorID, requestedID kernel.EntityID) (*kernel.Entity, modern.PersonComponent, bool) {
	if state == nil || actorID == 0 {
		return nil, modern.PersonComponent{}, false
	}
	checkPartner := func(pid kernel.EntityID) (*kernel.Entity, modern.PersonComponent, bool) {
		pEnt := state.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			return nil, modern.PersonComponent{}, false
		}
		ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, e.Components, modern.CompPerson)
		if !okP {
			return nil, modern.PersonComponent{}, false
		}
		modern.EnsurePersonIdentity(state.Seed, pEnt.ID, &ppc)
		return pEnt, ppc, true
	}
	kinds := []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner}
	if requestedID != 0 {
		for _, k := range kinds {
			for _, eid := range state.Graph.FindBetween(actorID, requestedID, k) {
				if rel := state.Graph.Get(eid); rel != nil {
					st := modern.RelationStage(rel)
					if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp || st == modern.StageSeparated {
						continue
					}
					if pEnt, ppc, ok := checkPartner(requestedID); ok {
						return pEnt, ppc, true
					}
				}
			}
		}
		return nil, modern.PersonComponent{}, false
	}
	var candIDs []kernel.EntityID
	for _, k := range kinds {
		for _, edge := range state.Graph.Outgoing(actorID, k) {
			st := modern.RelationStage(edge)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp || st == modern.StageSeparated {
				continue
			}
			candIDs = append(candIDs, edge.OtherEnd(actorID))
		}
	}
	slices.Sort(candIDs)
	for _, cid := range candIDs {
		if pEnt, ppc, ok := checkPartner(cid); ok {
			return pEnt, ppc, true
		}
	}
	return nil, modern.PersonComponent{}, false
}

func (e *Engine) activePregnantGestator(state *kernel.WorldState, actor *kernel.Entity, actorPC modern.PersonComponent) (*kernel.Entity, modern.PersonComponent, bool) {
	if actor != nil && actorPC.PregnancyMonthsLeft > 0 {
		return actor, actorPC, true
	}
	if actor == nil || state == nil {
		return nil, modern.PersonComponent{}, false
	}
	for _, pid := range state.Entities.ByKind(kernel.KindPerson) {
		if pid == actor.ID {
			continue
		}
		pEnt := state.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, e.Components, modern.CompPerson)
		if okP && ppc.PregnancyMonthsLeft > 0 && ppc.PregnancyPartnerID == actor.ID {
			return pEnt, ppc, true
		}
	}
	return nil, modern.PersonComponent{}, false
}

func (e *Engine) reproductionNeedCashErr(cost kernel.Amount, ccy kernel.ResourceID, detail string) error {
	return &ActionBlockedError{
		Status:        wire.ActionStatusNeedCash,
		RequiredMinor: cost,
		RequiredCcy:   ccy,
		Detail:        detail,
	}
}

func (h *familyPlanHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p FamilyPlanPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	p.Kind = strings.ToLower(strings.TrimSpace(p.Kind))
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	modern.EnsurePersonIdentity(state.Seed, actor.ID, &pc)
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: fmt.Sprintf("family planning requires age 18+ (current age %d)", pc.AgeYears),
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated &&
		((p.Kind == "toggle_ttc" && !pc.TryingToConceive) ||
			p.Kind == "preserve_fertility" ||
			p.Kind == "start_ivf" ||
			p.Kind == "start_surrogacy" ||
			p.Kind == "start_adoption") {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot initiate clinical family planning while incarcerated",
		}
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	depth := max(city.MonthlyDepthUSD, 1_000_000_000)

	hp := modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy)
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	hasFormal := hasCar && car.EmployerID != 0
	agg := modern.AggregateActorItemEffects(state, h.eng.Components, h.eng.Bundle, actor.ID, &city, &cc, &pc, nil)
	oop := modern.EffectiveMedicalOOPFraction(hp, agg, hasFormal, false)

	partnerEnt, partnerPC, hasPartner := h.eng.resolveFamilyPartner(state, actor.ID, p.PartnerID)
	var partnerID kernel.EntityID
	if hasPartner {
		partnerID = partnerEnt.ID
	}

	internal := familyPlanInternal{
		Payload:     p,
		ActorID:     actor.ID,
		PartnerID:   partnerID,
		CountryID:   pc.ResidenceCountryID,
		CityID:      pc.ResidenceCityID,
		HHPoolID:    cc.HouseholdPoolID,
		Currency:    cc.Currency,
		DepthUSD:    depth,
		CountryISO3: cc.ISO3,
	}

	switch p.Kind {
	case "toggle_ttc":
		if pc.TryingToConceive {
			internal.EnableTTC = false
			return ActionPlan{
				CommandType: CmdFamilyPlan,
				GuaranteedDeltas: []PlanDelta{{
					Label:     kernel.NewTextRef("modern.delta.family_plan", nil),
					Before:    "TTC",
					BeforeRef: textRefPtr("ui.family_plan.ttc_active", nil),
					After:     "Paused",
					AfterRef:  textRefPtr("ui.family_plan.ttc_inactive", nil),
					Delta:     "Pause TTC",
					DeltaRef:  textRefPtr("ui.family_plan.ttc_inactive", nil),
				}},
				Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
				InternalData: internal,
			}, nil
		}
		if pc.AgeYears > 58 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, MaxAge: 58, Detail: fmt.Sprintf("age %d outside natural conception range", pc.AgeYears)}
		}
		if !hasPartner {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Partner", PrereqTextRU: "Партнёр", Detail: "requires a living spouse or partner"}
		}
		if pc.PregnancyMonthsLeft > 0 || partnerPC.PregnancyMonthsLeft > 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "already_pregnant"}
		}
		gestPC, otherPC := pc, partnerPC
		gestAlive, otherAlive := actor.Alive, partnerEnt.Alive
		if pc.BiologicalSex == modern.BioSexMale && partnerPC.BiologicalSex == modern.BioSexFemale {
			gestPC, otherPC = partnerPC, pc
			gestAlive, otherAlive = partnerEnt.Alive, actor.Alive
		}
		okC, reason := modern.CanConceive(gestPC, otherPC, gestAlive, otherAlive, state.Clock.Tick)
		if !okC {
			errKey := "modern.err.ttc_requires_fertile_partner"
			switch reason {
			case "postpartum_cooldown":
				errKey = "modern.err.postpartum_cooldown"
			case "medical_transition":
				errKey = "modern.err.ttc_disabled_medical"
			case "already_pregnant":
				errKey = "already_pregnant"
			}
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: errKey}
		}
		internal.EnableTTC = true
		pMonth := modern.MonthlyTTCConceptionProb(gestPC.AgeYears, actor.BaseStats["core:stat:health"], actor.BaseStats["core:stat:stress"])
		return ActionPlan{
			CommandType: CmdFamilyPlan,
			GuaranteedDeltas: []PlanDelta{{
				Label:     kernel.NewTextRef("modern.delta.family_plan", nil),
				Before:    modern.NormalizeContraceptionStance(pc.ContraceptionStance),
				BeforeRef: textRefPtr("modern.contraception."+modern.NormalizeContraceptionStance(pc.ContraceptionStance), nil),
				After:     "TTC",
				AfterRef:  textRefPtr("ui.family_plan.ttc_active", nil),
				Delta:     "Trying to Conceive",
				DeltaRef:  textRefPtr("ui.family_plan.ttc_active", nil),
			}},
			Odds:         &wire.OddsBreakdownDTO{BaseRate: pMonth, FinalOdds: pMonth, Deterministic: false},
			InternalData: internal,
		}, nil

	case "set_prenatal_prep":
		gestEnt, gestPC, hasPreg := h.eng.activePregnantGestator(state, actor, pc)
		if !hasPreg {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Pregnancy", PrereqTextRU: "Беременность", Detail: "modern.err.prenatal_not_pregnant"}
		}
		curTier := modern.NormalizePrenatalPrepTier(gestPC.PrenatalPrepTier)
		if curTier == modern.PrenatalPrepNone && gestEnt.ID != actor.ID {
			curTier = modern.NormalizePrenatalPrepTier(pc.PrenatalPrepTier)
		}
		if curTier == modern.PrenatalPrepComprehensive {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "modern.err.prenatal_already_comprehensive"}
		}
		targetTier := modern.NormalizePrenatalPrepTier(p.PrepTier)
		if targetTier == modern.PrenatalPrepNone {
			if curTier == modern.PrenatalPrepStandard {
				targetTier = modern.PrenatalPrepComprehensive
			} else {
				targetTier = modern.PrenatalPrepStandard
			}
		} else if curTier == targetTier {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "modern.err.prenatal_already_comprehensive"}
		}
		var pct int64 = 18
		if targetTier == modern.PrenatalPrepComprehensive {
			if curTier == modern.PrenatalPrepStandard {
				pct = 30
			} else {
				pct = 45
			}
		}
		rawFee, _ := kernel.MulDiv(scaledWage, pct, 100)
		cost := kernel.Amount(math.Round(float64(rawFee) * oop))
		if cost < 0 {
			cost = 0
		}
		if cost > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
			return ActionPlan{}, h.eng.reproductionNeedCashErr(cost, cc.Currency, fmt.Sprintf("insufficient cash for prenatal prep (%s)", h.eng.FormatDisplayMoney(cost, cc.Currency)))
		}
		internal.GestatorID = gestEnt.ID
		internal.TargetPrepTier = targetTier
		internal.Cost = cost
		deltas := []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.family_plan", nil),
			Before:    curTier,
			BeforeRef: textRefPtr("ui.family_plan.prep_"+curTier, nil),
			After:     targetTier,
			AfterRef:  textRefPtr("ui.family_plan.prep_"+targetTier, nil),
			Delta:     targetTier,
			DeltaRef:  textRefPtr("ui.family_plan.prep_"+targetTier, nil),
		}}
		if cost > 0 {
			deltas = append(deltas, PlanDelta{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, cc.Currency), cc.Currency),
				After:  "-" + h.eng.FormatDisplayMoney(cost, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(cost, cc.Currency),
			})
		}
		return ActionPlan{
			CommandType:      CmdFamilyPlan,
			GuaranteedDeltas: deltas,
			Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData:     internal,
		}, nil

	case "preserve_fertility":
		if pc.FertilityPreserved {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "modern.err.fertility_already_preserved"}
		}
		if pc.AgeYears > 48 || pc.TransitionState == modern.TransitionMedical || pc.HadMedicalTransition {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "modern.err.fertility_not_eligible"}
		}
		rawFee, _ := kernel.MulDiv(scaledWage, 120, 100)
		ageClinicMult := modern.FertilityPreservationCostMult(pc.AgeYears, cc.ISO3)
		cost := max(50_00, kernel.Amount(math.Round(float64(rawFee)*oop*ageClinicMult)))
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
			return ActionPlan{}, h.eng.reproductionNeedCashErr(cost, cc.Currency, fmt.Sprintf("insufficient cash for fertility preservation (%s)", h.eng.FormatDisplayMoney(cost, cc.Currency)))
		}
		internal.Cost = cost
		internal.EggAgeYears = pc.AgeYears
		return ActionPlan{
			CommandType: CmdFamilyPlan,
			GuaranteedDeltas: []PlanDelta{
				{
					Label:     kernel.NewTextRef("modern.delta.family_plan", nil),
					Before:    "unpreserved",
					BeforeRef: textRefPtr("modern.preview.unpreserved", nil),
					After:     "preserved",
					AfterRef:  textRefPtr("modern.preview.preserved", nil),
					Delta:     "Cryopreserved",
					DeltaRef:  textRefPtr("modern.preview.cryopreservation", nil),
				},
				{Label: kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}), Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, cc.Currency), cc.Currency), After: "-" + h.eng.FormatDisplayMoney(cost, cc.Currency), Delta: "-" + h.eng.FormatDisplayMoney(cost, cc.Currency)},
			},
			Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: internal,
		}, nil

	case "start_ivf":
		if soc.ActiveIVF != nil {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "modern.err.ivf_already_active"}
		}
		isSameSex := hasPartner && modern.IsSameSexCouple(pc, partnerPC)
		isMarried, _ := modern.HasActiveLegalMarriage(state, actor.ID)
		isSingleWoman := !hasPartner && modern.NormalizedGender(pc) == modern.GenderWoman
		if okLaw, errKey := modern.CanAccessIVF(cc.ISO3, isSameSex, isSingleWoman, isMarried); !okLaw {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: errKey}
		}
		gestEnt := actor
		gestPC := pc
		if hasPartner && pc.BiologicalSex != modern.BioSexFemale && partnerPC.BiologicalSex == modern.BioSexFemale {
			gestEnt = partnerEnt
			gestPC = partnerPC
		}
		useDonorEgg := p.UseDonorEgg || gestPC.FertilityPreserved
		if okCarry, reason := modern.CanCarryIVF(gestPC, gestEnt.Alive, state.Clock.Tick, useDonorEgg); !okCarry {
			errKey := "modern.err.ivf_carrier_ineligible"
			switch reason {
			case "already_pregnant":
				errKey = "already_pregnant"
			case "postpartum_cooldown":
				errKey = "modern.err.postpartum_cooldown"
			case "surgical_menopause":
				return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.ivf_surgical_menopause"), Status: wire.ActionStatusBlocked}
			case "menopause":
				return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.ivf_menopause"), Status: wire.ActionStatusBlocked}
			}
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: errKey}
		}
		eggAge := modern.EffectiveEggAgeForIVF(gestPC, p.UseDonorEgg)
		rawFee, _ := kernel.MulDiv(scaledWage, 35_000, 10_000) // 3.5x
		cost := kernel.Amount(math.Round(float64(rawFee) * modern.IVFSubsidyOOPMult(cc.ISO3)))
		if p.UseDonorEgg {
			addEgg, _ := kernel.MulDiv(scaledWage, 8_000, 10_000)
			cost += addEgg
		}
		if p.UseDonorSperm {
			addSperm, _ := kernel.MulDiv(scaledWage, 3_000, 10_000)
			cost += addSperm
		}
		if cost < 10_000 {
			cost = 10_000
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
			return ActionPlan{}, h.eng.reproductionNeedCashErr(cost, cc.Currency, fmt.Sprintf("insufficient cash for IVF cycle (%s)", h.eng.FormatDisplayMoney(cost, cc.Currency)))
		}
		internal.GestatorID = gestEnt.ID
		internal.EggAgeYears = eggAge
		internal.QueueMonths = 3
		internal.Cost = cost
		pIVF := modern.IVFCycleSuccessProb(eggAge, useDonorEgg, gestEnt.BaseStats["core:stat:health"], gestEnt.BaseStats["core:stat:stress"])
		return ActionPlan{
			CommandType: CmdFamilyPlan,
			GuaranteedDeltas: []PlanDelta{
				{
					Label:     kernel.NewTextRef("modern.delta.family_plan", nil),
					Before:    "idle",
					BeforeRef: textRefPtr("modern.preview.idle", nil),
					After:     "IVF (3m)",
					AfterRef:  textRefPtr("ui.family_plan.queue_ivf", map[string]kernel.ParamValue{"Months": kernel.IntParam(3)}),
					Delta:     "IVF Cycle",
					DeltaRef:  textRefPtr("modern.preview.ivf_cycle", nil),
				},
				{Label: kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}), Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, cc.Currency), cc.Currency), After: "-" + h.eng.FormatDisplayMoney(cost, cc.Currency), Delta: "-" + h.eng.FormatDisplayMoney(cost, cc.Currency)},
			},
			Odds:         &wire.OddsBreakdownDTO{BaseRate: pIVF, FinalOdds: pIVF, Deterministic: false},
			InternalData: internal,
		}, nil

	case "start_surrogacy":
		if soc.ActiveSurrogacy != nil {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "modern.err.surrogacy_already_active"}
		}
		isSameSex := hasPartner && modern.IsSameSexCouple(pc, partnerPC)
		isMarried, _ := modern.HasActiveLegalMarriage(state, actor.ID)
		isCitizen := pc.CitizenshipCountryID == pc.ResidenceCountryID
		allowed, _, reasonKey := modern.CanAccessSurrogacy(cc.ISO3, isSameSex, isMarried, isCitizen)
		if !p.CrossBorder && !allowed {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: reasonKey}
		}
		var exRisk bool
		if p.CrossBorder {
			law, okLaw := modern.IdentityFamilyLawFor(cc.ISO3)
			exRisk = okLaw && law.ExtraterritorialSurrBan
		}
		months, multBps := modern.SurrogacyTerms(cc.ISO3, p.CrossBorder)
		cost, _ := kernel.MulDiv(scaledWage, multBps, 10_000)
		if cost < 50_000 {
			cost = 50_000
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
			return ActionPlan{}, h.eng.reproductionNeedCashErr(cost, cc.Currency, fmt.Sprintf("insufficient cash for surrogacy (%s)", h.eng.FormatDisplayMoney(cost, cc.Currency)))
		}
		internal.QueueMonths = months
		internal.ExtraterritorialRisk = exRisk
		internal.Cost = cost
		return ActionPlan{
			CommandType: CmdFamilyPlan,
			GuaranteedDeltas: []PlanDelta{
				{
					Label:     kernel.NewTextRef("modern.delta.family_plan", nil),
					Before:    "idle",
					BeforeRef: textRefPtr("modern.preview.idle", nil),
					After:     fmt.Sprintf("Surrogacy (%dm)", months),
					AfterRef:  textRefPtr("ui.family_plan.queue_surrogacy", map[string]kernel.ParamValue{"Months": kernel.IntParam(int64(months))}),
					Delta:     fmt.Sprintf("%dm", months),
					DeltaRef:  ptrTextRef(FormatHumanDurationRef(months)),
				},
				{Label: kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}), Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, cc.Currency), cc.Currency), After: "-" + h.eng.FormatDisplayMoney(cost, cc.Currency), Delta: "-" + h.eng.FormatDisplayMoney(cost, cc.Currency)},
			},
			Odds:         &wire.OddsBreakdownDTO{BaseRate: 0.85, FinalOdds: 0.85, Deterministic: false},
			InternalData: internal,
		}, nil

	case "start_adoption":
		if soc.ActiveAdoption != nil {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "modern.err.adoption_already_active"}
		}
		isSameSex := hasPartner && modern.IsSameSexCouple(pc, partnerPC)
		isSingle := !hasPartner
		if okAdopt, errKey := modern.CanAdoptChild(cc.ISO3, isSameSex, isSingle); !okAdopt {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: errKey}
		}
		if pc.LegalStatus != "" && pc.LegalStatus != modern.LegalStatusClean {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "modern.err.adoption_legal_record"}
		}
		if pc.BankruptUntilTick > state.Clock.Tick {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "modern.err.adoption_unstable_finances"}
		}
		bracket := modern.NormalizeAdoptBracket(p.AdoptBracket)
		minM, maxM, multBps := modern.AdoptionWaitlistRange(bracket, p.International)
		waitM := minM
		if maxM > minM {
			waitM += kernel.SplitRNG(state.Seed, "adopt_wait_v132", actor.ID, state.Clock.Tick).IntN(maxM - minM + 1)
		}
		cost, _ := kernel.MulDiv(scaledWage, multBps, 10_000)
		if cost < 20_000 {
			cost = 20_000
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cost) {
			return ActionPlan{}, h.eng.reproductionNeedCashErr(cost, cc.Currency, fmt.Sprintf("insufficient cash for adoption (%s)", h.eng.FormatDisplayMoney(cost, cc.Currency)))
		}
		internal.Payload.AdoptBracket = bracket
		internal.QueueMonths = waitM
		internal.Cost = cost
		brKey := "ui.family_plan.adopt_" + bracket
		if p.International && bracket == modern.AdoptBracketInfant {
			brKey = "ui.family_plan.adopt_intl_infant"
		}
		return ActionPlan{
			CommandType: CmdFamilyPlan,
			GuaranteedDeltas: []PlanDelta{
				{
					Label:     kernel.NewTextRef("modern.delta.family_plan", nil),
					Before:    "idle",
					BeforeRef: textRefPtr("modern.preview.idle", nil),
					After:     fmt.Sprintf("Adoption (%s · %dm)", bracket, waitM),
					AfterRef:  textRefPtr("ui.family_plan.queue_adoption", map[string]kernel.ParamValue{"Months": kernel.IntParam(int64(waitM))}),
					Delta:     fmt.Sprintf("%dm", waitM),
					DeltaRef:  textRefPtr(brKey, nil),
				},
				{Label: kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}), Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, cc.Currency), cc.Currency), After: "-" + h.eng.FormatDisplayMoney(cost, cc.Currency), Delta: "-" + h.eng.FormatDisplayMoney(cost, cc.Currency)},
			},
			Odds:         &wire.OddsBreakdownDTO{BaseRate: 0.90, FinalOdds: 0.90, Deterministic: false},
			InternalData: internal,
		}, nil

	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown family_plan kind %q", ErrInvalidCommand, p.Kind)
	}
}

func (h *familyPlanHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(familyPlanInternal)
	if !ok {
		return fmt.Errorf("%w: invalid family_plan plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC {
		return ErrInvalidCommand
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)

	switch p.Payload.Kind {
	case "toggle_ttc":
		pc.TryingToConceive = p.EnableTTC
		if p.EnableTTC {
			pc.ContraceptionStance = modern.ContraceptionNone
			pc.ContraceptionExpiresTick = 0
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		if p.PartnerID != 0 {
			if pEnt := ws.Entities.Get(p.PartnerID); pEnt != nil && pEnt.Alive {
				if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP {
					ppc.TryingToConceive = p.EnableTTC
					if p.EnableTTC {
						ppc.ContraceptionStance = modern.ContraceptionNone
						ppc.ContraceptionExpiresTick = 0
					}
					_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompPerson, ppc)
				}
			}
		}
		chronKey := "modern.chron.ttc_paused"
		if p.EnableTTC {
			chronKey = "modern.chron.ttc_started"
		}
		ctx.RecordChronicle("social", kernel.NewTextRef(chronKey, nil), nil)
		return nil

	case "set_prenatal_prep":
		if p.Cost > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Cost, p.DepthUSD, "health:prenatal_prep"); err != nil {
				return err
			}
		}
		if gestEnt := ws.Entities.Get(p.GestatorID); gestEnt != nil && gestEnt.Alive {
			if gestPC, okG, _ := kernel.GetComponent[modern.PersonComponent](gestEnt, ctx.Components, modern.CompPerson); okG {
				gestPC.PrenatalPrepTier = p.TargetPrepTier
				_ = kernel.SetComponent(gestEnt, ctx.Components, modern.CompPerson, gestPC)
			}
		}
		if p.GestatorID != p.ActorID {
			pc.PrenatalPrepTier = p.TargetPrepTier
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.prenatal_prep", map[string]kernel.ParamValue{
			"Tier": kernel.RefParam(kernel.NewTextRef("ui.family_plan.prep_"+p.TargetPrepTier, nil)),
		}), nil)
		return nil

	case "preserve_fertility":
		if p.Cost > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Cost, p.DepthUSD, "health:cryopreservation"); err != nil {
				return err
			}
		}
		pc.FertilityPreserved = true
		if p.EggAgeYears > 0 {
			pc.FertilityCryoAge = p.EggAgeYears
		} else {
			pc.FertilityCryoAge = pc.AgeYears
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.fertility_preserved", nil), nil)
		return nil

	case "start_ivf":
		if p.Cost > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Cost, p.DepthUSD, "health:ivf_cycle"); err != nil {
				return err
			}
		}
		soc.ActiveIVF = &modern.IVFCycleState{
			MonthsLeft:  p.QueueMonths,
			TotalMonths: p.QueueMonths,
			PartnerID:   p.PartnerID,
			DonorEgg:    p.Payload.UseDonorEgg,
			DonorSperm:  p.Payload.UseDonorSperm,
			EggAgeYears: p.EggAgeYears,
			CountryISO3: p.CountryISO3,
			CostPaid:    p.Cost,
			Currency:    p.Currency,
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
			return err
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.ivf_started", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(p.QueueMonths)),
		}), nil)
		return nil

	case "start_surrogacy":
		if p.Cost > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Cost, p.DepthUSD, "social:surrogacy_fee"); err != nil {
				return err
			}
		}
		soc.ActiveSurrogacy = &modern.SurrogacyState{
			MonthsLeft:           p.QueueMonths,
			TotalMonths:          p.QueueMonths,
			PartnerID:            p.PartnerID,
			CrossBorder:          p.Payload.CrossBorder,
			ExtraterritorialRisk: p.ExtraterritorialRisk,
			CountryISO3:          p.CountryISO3,
			CostPaid:             p.Cost,
			Currency:             p.Currency,
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
			return err
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.surrogacy_started", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(p.QueueMonths)),
		}), nil)
		return nil

	case "start_adoption":
		if p.Cost > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Cost, p.DepthUSD, "social:adoption_fee"); err != nil {
				return err
			}
		}
		soc.ActiveAdoption = &modern.AdoptionState{
			Bracket:       p.Payload.AdoptBracket,
			International: p.Payload.International,
			MonthsLeft:    p.QueueMonths,
			TotalMonths:   p.QueueMonths,
			PartnerID:     p.PartnerID,
			CountryISO3:   p.CountryISO3,
			CostPaid:      p.Cost,
			Currency:      p.Currency,
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
			return err
		}
		brKey := "ui.family_plan.adopt_" + p.Payload.AdoptBracket
		if p.Payload.International && p.Payload.AdoptBracket == modern.AdoptBracketInfant {
			brKey = "ui.family_plan.adopt_intl_infant"
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.adoption_started", map[string]kernel.ParamValue{
			"Months":  kernel.IntParam(int64(p.QueueMonths)),
			"Bracket": kernel.RefParam(kernel.NewTextRef(brKey, nil)),
		}), nil)
		return nil
	}
	return ErrInvalidCommand
}

// --- EndParentalLeaveEarly ---

type EndParentalLeaveEarlyPayload struct{}

type endParentalLeaveEarlyPlan struct {
	ActorID    kernel.EntityID
	MonthsLeft int
}

type endParentalLeaveEarlyHandler struct{ eng *Engine }

func (h *endParentalLeaveEarlyHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.ParentalLeaveUntilTick <= state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "modern.err.parental_leave_not_active",
		}
	}
	left := int(pc.ParentalLeaveUntilTick - state.Clock.Tick)
	return ActionPlan{
		CommandType: CmdEndParentalLeaveEarly,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.parental_leave", nil),
			Before:    fmt.Sprintf("%dm left", left),
			BeforeRef: ptrTextRef(FormatHumanDurationRef(left)),
			After:     "Active Work",
			AfterRef:  textRefPtr("modern.preview.active_work", nil),
			Delta:     "Return to Work",
			DeltaRef:  textRefPtr("modern.preview.return_to_work", nil),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: endParentalLeaveEarlyPlan{ActorID: actor.ID, MonthsLeft: left},
	}, nil
}

func (h *endParentalLeaveEarlyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(endParentalLeaveEarlyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid end_parental_leave_early plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC {
		return ErrInvalidCommand
	}
	pc.ParentalLeaveUntilTick = 0
	pc.ParentalLeavePayRatio = 0
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.parental_leave_ended", nil), nil)
	return nil
}

// --- Interrupt Storylet Cost / Effects / Resolvers ---

func (e *Engine) reproductionInterruptCostLocal(state *kernel.WorldState, storyletID, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if state == nil || storyletID != modern.StoryletPrenatalScreening35 || choiceID != "comprehensive_screening" {
		return 0, "", 0
	}
	actor, pc, city, cc, err := e.activeActorContext(state)
	if err != nil || cc.HouseholdPoolID == 0 {
		return 0, "", 0
	}
	hp := modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy)
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	hasFormal := hasCar && car.EmployerID != 0
	agg := modern.AggregateActorItemEffects(state, e.Components, e.Bundle, actor.ID, &city, &cc, &pc, nil)
	oop := modern.EffectiveMedicalOOPFraction(hp, agg, hasFormal, false)
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	rawFee, _ := kernel.MulDiv(scaledWage, 35, 100)
	fee := kernel.Amount(math.Round(float64(rawFee) * oop))
	return fee, cc.Currency, cc.HouseholdPoolID
}

func (e *Engine) formatReproductionInterruptEffects(lang, storyletID, choiceID string) string {
	ru := lang == "ru"
	switch storyletID {
	case modern.StoryletPrenatalScreening35:
		switch choiceID {
		case "comprehensive_screening":
			cost, ccy, _ := e.reproductionInterruptCostLocal(e.State, storyletID, choiceID)
			prefix := ""
			if cost > 0 && ccy != "" {
				if ru {
					prefix = "Стоимость " + e.FormatDisplayMoney(cost, ccy) + " · "
				} else {
					prefix = "Cost " + e.FormatDisplayMoney(cost, ccy) + " · "
				}
			}
			if ru {
				return prefix + "Расширенный уход · Риск осложнений -45% · Здоровье +2 · Стресс -2"
			}
			return prefix + "Comprehensive Care · -45% Delivery Risk · Health +2 · Stress -2"
		case "standard_screening":
			if ru {
				return "Стандартный уход · Риск осложнений -22% · Здоровье +1 · Стресс -1"
			}
			return "Standard Care · -22% Delivery Risk · Health +1 · Stress -1"
		case "decline_screening":
			if ru {
				return "Без доп. скрининга · Стресс +2"
			}
			return "Skip Screening · Stress +2"
		}

	case modern.StoryletBirthParentalLeave:
		actor, pc, _, cc, err := e.activeActorContext(e.State)
		if err != nil {
			return ""
		}
		car, _, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		fullM, shortM, payRatio := modern.ParentalLeavePolicyFor(cc.ISO3, pc.BiologicalSex == modern.BioSexFemale, car.Rung)
		payPct := int(math.Round(payRatio * 100))
		switch choiceID {
		case "take_full_leave":
			if ru {
				return fmt.Sprintf("Отпуск %d мес. · Оплата %d%% · Защита ранга и стажа · Нагрузка работы снята", fullM, payPct)
			}
			return fmt.Sprintf("%dm Protected Leave · %d%% Pay · Rung & Tenure Preserved · Job Load Waived", fullM, payPct)
		case "take_short_leave":
			if ru {
				return fmt.Sprintf("Краткий отпуск %d мес. · Оплата %d%% · Защита ранга и стажа", shortM, payPct)
			}
			return fmt.Sprintf("%dm Short Bonding Leave · %d%% Pay · Rung & Tenure Preserved", shortM, payPct)
		case "keep_working":
			if ru {
				return "Продолжать работу без отпуска · Стресс +4"
			}
			return "Remain Working Without Leave · Stress +4"
		}

	case modern.StoryletFamilyAdoptionMatch:
		switch choiceID {
		case "welcome_child_home":
			if ru {
				return "Принять ребёнка в семью · Право на декрет · Счастье отцовства/материнства"
			}
			return "Welcome Child Into Family · Parental Leave Eligible · Joy Relief"
		case "request_prep_time":
			if ru {
				return "Отсрочить встречу на 3 мес. для подготовки дома"
			}
			return "Defer Placement 3 Months to Prepare Home"
		case "withdraw_match":
			if ru {
				return "Отозвать заявку на усыновление · Возврат 35% взноса"
			}
			return "Withdraw Adoption Application · 35% Fee Refund"
		}
	}
	return ""
}

func (e *Engine) resolveV0132ReproductionStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &pc)

	switch intr.StoryletID {
	case modern.StoryletPrenatalScreening35:
		gestEnt := actor
		gestPC := pc
		if intr.TargetID != 0 && intr.TargetID != actor.ID {
			if tEnt := ws.Entities.Get(intr.TargetID); tEnt != nil && tEnt.Alive {
				if tPC, okT, _ := kernel.GetComponent[modern.PersonComponent](tEnt, ctx.Components, modern.CompPerson); okT {
					gestEnt = tEnt
					gestPC = tPC
				}
			}
		} else if pc.PregnancyMonthsLeft <= 0 {
			if gE, gP, okG := e.activePregnantGestator(ws, actor, pc); okG {
				gestEnt = gE
				gestPC = gP
			}
		}
		switch choiceID {
		case "comprehensive_screening":
			fee, ccy, poolID := e.reproductionInterruptCostLocal(ws, intr.StoryletID, choiceID)
			if fee > 0 && poolID != 0 && canAffordWithAutoFX(ws, actor.ID, ccy, ccy, fee) {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, fee, max(city.MonthlyDepthUSD, 1_000_000_000), "health:prenatal_screening")
			}
			gestPC.PrenatalPrepTier = modern.PrenatalPrepComprehensive
			gestEnt.BaseStats["core:stat:health"] = clampFloat(gestEnt.BaseStats["core:stat:health"]+2, 0, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
			_ = kernel.SetComponent(gestEnt, ctx.Components, modern.CompPerson, gestPC)
			if gestEnt.ID != actor.ID {
				pc.PrenatalPrepTier = modern.PrenatalPrepComprehensive
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.prenatal_prep", map[string]kernel.ParamValue{
				"Tier": kernel.RefParam(kernel.NewTextRef("ui.family_plan.prep_comprehensive", nil)),
			}), nil)
		case "standard_screening":
			if modern.NormalizePrenatalPrepTier(gestPC.PrenatalPrepTier) == modern.PrenatalPrepNone {
				gestPC.PrenatalPrepTier = modern.PrenatalPrepStandard
				_ = kernel.SetComponent(gestEnt, ctx.Components, modern.CompPerson, gestPC)
				if gestEnt.ID != actor.ID {
					pc.PrenatalPrepTier = modern.PrenatalPrepStandard
					_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
				}
			}
			gestEnt.BaseStats["core:stat:health"] = clampFloat(gestEnt.BaseStats["core:stat:health"]+1, 0, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-1, 0, 100)
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.prenatal_prep", map[string]kernel.ParamValue{
				"Tier": kernel.RefParam(kernel.NewTextRef("ui.family_plan.prep_standard", nil)),
			}), nil)
		default: // decline_screening
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
		}

	case modern.StoryletBirthParentalLeave:
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
		if !hasCar || car.EmployerID == 0 {
			return
		}
		isGestational := pc.BiologicalSex == modern.BioSexFemale
		fullM, shortM, payRatio := modern.ParentalLeavePolicyFor(cc.ISO3, isGestational, car.Rung)
		months := 0
		switch choiceID {
		case "take_full_leave":
			months = max(1, fullM)
		case "take_short_leave":
			months = max(1, shortM)
		default: // keep_working
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
			return
		}
		pc.ParentalLeaveUntilTick = ws.Clock.Tick + kernel.Tick(months)
		pc.ParentalLeavePayRatio = payRatio
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.parental_leave_started", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(months)),
			"PayPct": kernel.IntParam(int64(math.Round(payRatio * 100))),
		}), nil)

	case modern.StoryletFamilyAdoptionMatch:
		soc, hasSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
		if !hasSoc || soc.ActiveAdoption == nil {
			return
		}
		ad := soc.ActiveAdoption
		switch choiceID {
		case "welcome_child_home":
			ageYears := 0
			switch modern.NormalizeAdoptBracket(ad.Bracket) {
			case modern.AdoptBracketYoung:
				ageYears = 5
			case modern.AdoptBracketOlder:
				ageYears = 10
			}
			childISO := cc.ISO3
			if childISO == "" {
				childISO = "USA"
			}
			chRNG := kernel.SplitRNG(ws.Seed, "adopt_child_v132", actor.ID, ws.Clock.Tick)
			chSex, chGender, chOrient := modern.SampleIdentity(chRNG)
			femaleChild := chSex == modern.BioSexFemale
			surParent := pc
			if ad.PartnerID != 0 {
				if pEnt := ws.Entities.Get(ad.PartnerID); pEnt != nil && pEnt.Alive {
					if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP {
						if modern.CountrySurnameNorm(childISO) != "matrilineal" && pc.BiologicalSex != modern.BioSexMale && ppc.BiologicalSex == modern.BioSexMale {
							surParent = ppc
						}
					}
				}
			}
			surnameEN := statsdb.ExtractSurname(surParent.FullNameEN)
			surnameRU := statsdb.ExtractSurname(surParent.FullNameRU)
			chPool := pc.CulturePoolID
			chDecl := ""
			if domEth := modern.PrimaryEthnicity(surParent.Heritage); domEth != "" {
				if spec, okSpec := statsdb.LookupEthnicity(domEth); okSpec {
					if spec.NamingPoolID != "" {
						chPool = spec.NamingPoolID
					}
					chDecl = spec.DeclensionClass
				}
			}
			isKafala := modern.UsesKafalaInsteadOfAdoption(childISO, pc.ReligionID)
			var chIdent statsdb.GeneratedIdentity
			if isKafala {
				// Kafala guardianship preserves the child's birth lineage and surname.
				chIdent = statsdb.GenerateIdentityForSex(chRNG, childISO, chSex)
			} else if chPool != "" && surnameEN != "" {
				chIdent = statsdb.GenerateRelativeIdentityForPool(chRNG, childISO, chPool, surnameEN, surnameRU, chDecl, &femaleChild)
			} else if surnameEN != "" {
				chIdent = statsdb.GenerateRelativeIdentity(chRNG, childISO, surnameEN, surnameRU, &femaleChild)
			} else {
				chIdent = statsdb.GenerateIdentityForSex(chRNG, childISO, chSex)
			}
			chApt := modern.InheritBirthAptitude(
				kernel.SplitRNG(ws.Seed, "adopt_apt_v132", actor.ID, ws.Clock.Tick),
				pc.Innate, modern.DefaultInnateAttributes(), nil, nil,
			)
			schoolStatus := modern.SchoolStatusNotEnrolled
			if ageYears >= 6 {
				schoolStatus = modern.SchoolStatusEnrolled
			}
			child := ws.Entities.Add(kernel.Entity{
				Kind:  kernel.KindPerson,
				DefID: "modern:person:child",
				NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
					"en": kernel.StrParam(chIdent.FullNameEN),
					"ru": kernel.StrParam(chIdent.FullNameRU),
				}),
				BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 6, "core:stat:education": float64(ageYears * 4), "core:stat:credit_score": 650},
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			_ = kernel.SetComponent(child, ctx.Components, modern.CompPerson, modern.PersonComponent{
				FullNameEN:            chIdent.FullNameEN,
				FullNameRU:            chIdent.FullNameRU,
				NationalityEN:         chIdent.NationalityEN,
				NationalityRU:         chIdent.NationalityRU,
				BiologicalSex:         chSex,
				GenderIdentity:        chGender,
				RomanticOrientation:   chOrient,
				TransitionState:       modern.TransitionNone,
				Heritage:              pc.Heritage,
				CulturePoolID:         chPool,
				BirthCityID:           pc.ResidenceCityID,
				BirthTick:             ws.Clock.Tick - kernel.Tick(ageYears*12),
				AgeYears:              ageYears,
				SchoolStatus:          schoolStatus,
				CitizenshipCountryID:  pc.ResidenceCountryID,
				ResidenceCountryID:    pc.ResidenceCountryID,
				ResidenceCityID:       pc.ResidenceCityID,
				TaxResidencyCountryID: pc.ResidenceCountryID,
				LifestyleTier:         modern.LifestyleModest,
				BandwidthCap:          modern.PersonalBandwidthCap(chApt.Innate, chApt.CongenitalTraits),
				Innate:                chApt.Innate,
				CongenitalTraits:      chApt.CongenitalTraits,
				RevealedCongenital:    chApt.RevealedCongenital,
				Traits:                []string{"curious"},
				IsKafalaWard:          isKafala,
			})
			adoptTags := []string{"origin:adopted"}
			if isKafala {
				adoptTags = append(adoptTags, modern.TagKafalaWard)
			}
			var actorMeta map[string]float64
			var otherMeta map[string]float64
			if ad.PartnerID != 0 {
				actorMeta = map[string]float64{"coparent_id": float64(ad.PartnerID)}
				otherMeta = map[string]float64{"coparent_id": float64(actor.ID)}
			}
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 82, Tags: adoptTags, Meta: actorMeta, CreatedAt: ws.Clock.Tick})
			ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 82, Tags: adoptTags, Meta: actorMeta, CreatedAt: ws.Clock.Tick})
			if ad.PartnerID != 0 {
				if pEnt := ws.Entities.Get(ad.PartnerID); pEnt != nil && pEnt.Alive {
					ws.Graph.Add(kernel.Relation{From: ad.PartnerID, To: child.ID, Kind: kernel.RelChild, Strength: 80, Tags: adoptTags, Meta: otherMeta, CreatedAt: ws.Clock.Tick})
					ws.Graph.Add(kernel.Relation{From: child.ID, To: ad.PartnerID, Kind: kernel.RelParent, Strength: 80, Tags: adoptTags, Meta: otherMeta, CreatedAt: ws.Clock.Tick})
				}
			}
			modern.WireExtendedKinEdges(ws, actor.ID, ad.PartnerID, child.ID)
			if ageYears < 2 {
				pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, modern.StressTrauma{
					ID:          fmt.Sprintf("newborn_adopt_%d", ws.Clock.Tick),
					Kind:        "newborn",
					SourceKey:   "modern.delta.family",
					TargetID:    child.ID,
					InitialLoad: 5.0,
					HalfLifeMo:  2.0,
					StartTick:   ws.Clock.Tick,
					ExpiresTick: ws.Clock.Tick + 4,
				}, ws.Clock.Tick)
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
			childOrd := len(ws.Graph.Outgoing(actor.ID, kernel.RelChild))
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventReliefShock,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: actor.ID,
				Payload: modern.ReliefShockPayload{
					PersonID: actor.ID,
					Key:      "child_birth",
					Shock:    modern.ReliefShockChildBirth(childOrd),
				},
			})
			soc.ActiveAdoption = nil
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.adoption_completed", map[string]kernel.ParamValue{
				"Child": kernel.EntityParam(child.ID),
				"Age":   kernel.IntParam(int64(ageYears)),
			}), nil)
			// Queue parental leave prompt if employed and eligible.
			car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
			hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
			if hasCar && car.EmployerID != 0 &&
				(!hasHC || (hc.SabbaticalUntilTick <= ws.Clock.Tick && hc.MedicalLeaveUntilTick <= ws.Clock.Tick)) &&
				pc.ParentalLeaveUntilTick <= ws.Clock.Tick &&
				ws.StoryletCooldowns[modern.StoryletBirthParentalLeave] <= ws.Clock.Tick &&
				len(ws.PendingInterrupts) == 0 {
				ws.StoryletCooldowns[modern.StoryletBirthParentalLeave] = ws.Clock.Tick + 6
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletBirthParentalLeave, ws.Clock.Tick),
					StoryletID: modern.StoryletBirthParentalLeave,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhasePlayer),
					EventSeq:   ws.NextEventSeq(),
					Title:      kernel.NewTextRef("modern.story.parental_leave.title", nil),
					Body:       kernel.NewTextRef("modern.story.parental_leave.body", nil),
					Choices: []kernel.InterruptChoice{
						{ID: "take_full_leave", Label: kernel.NewTextRef("modern.story.parental_leave.choice_full", nil)},
						{ID: "take_short_leave", Label: kernel.NewTextRef("modern.story.parental_leave.choice_short", nil)},
						{ID: "keep_working", Label: kernel.NewTextRef("modern.story.parental_leave.choice_work", nil)},
					},
				})
			}

		case "request_prep_time":
			ad.MonthsLeft = 3
			ad.MatchPending = false
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.adoption_prep", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(3),
			}), nil)

		default: // withdraw_match
			if ad.CostPaid > 0 && cc.HouseholdPoolID != 0 {
				if refund, rErr := kernel.MulDiv(ad.CostPaid, 35, 100); rErr == nil && refund > 0 {
					cur := ad.Currency
					if cur == "" {
						cur = cc.Currency
					}
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cur, refund, "social:adoption_refund", true)
				}
			}
			soc.ActiveAdoption = nil
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.adoption_withdrawn", nil), nil)
		}
	}
}
