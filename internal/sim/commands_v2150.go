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

// Canonical v2.15.0 Wave F commands: late birth registration, non-kin foster care,
// kinship guardianship for orphaned minor kin, and explicit adult relative estrangement/reconciliation.
const (
	CmdRegisterBirth             = "register_birth"
	CmdBecomeFosterParent        = "become_foster_parent"
	CmdAcceptKinshipGuardianship = "accept_kinship_guardianship"
	CmdEstrangeRelative          = "estrange_relative"
)

func (e *Engine) registerV2150Commands() {
	e.RegisterCommand(CmdRegisterBirth, &registerBirthHandler{eng: e})
	e.RegisterCommand(CmdBecomeFosterParent, &becomeFosterParentHandler{eng: e})
	e.RegisterCommand(CmdAcceptKinshipGuardianship, &acceptKinshipGuardianshipHandler{eng: e})
	e.RegisterCommand(CmdEstrangeRelative, &estrangeRelativeHandler{eng: e})
}

// --- 1. register_birth (E3: UNICEF 2024 late civil registration & domestic statelessness amnesty) ---

type RegisterBirthPayload struct {
	UseLegalAid bool `json:"use_legal_aid,omitempty"`
}

type registerBirthPlan struct {
	ActorID       kernel.EntityID
	CountryID     kernel.EntityID
	CountryISO3   string
	Currency      kernel.ResourceID
	TreasuryID    kernel.EntityID
	DepthUSD      kernel.Amount
	FeeLocal      kernel.Amount
	UseLegalAid   bool
	ClearStateles bool
}

type registerBirthHandler struct{ eng *Engine }

func (h *registerBirthHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RegisterBirthPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	// PT-57: Self-filing late birth registration requires youth/adult agency (age 14+);
	// infants/children cannot self-click $0 legal-aid registration on tick 0.
	if pc.AgeYears < 14 {
		return ActionPlan{}, &ActionBlockedError{
			Code:      "modern.err.age_min_detail",
			Params:    map[string]kernel.ParamValue{"Min": kernel.IntParam(14)},
			Status:    wire.ActionStatusAgeLocked,
			MinAge:    14,
			PrereqKey: "modern.prereq.register_birth_age14",
			Detail:    "late birth registration self-filing requires age 14+",
		}
	}
	if pc.IsBirthRegistered() && pc.StatelessCohortID == "" {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.birth_already_registered",
			Status: wire.ActionStatusCompleted,
			Detail: "modern.err.birth_already_registered",
		}
	}
	clearStateless := false
	if pc.StatelessCohortID != "" {
		if coh, ok := modern.LookupStatelessCohort(pc.StatelessCohortID); ok {
			if !coh.CanRegisterLateDomestic && pc.IsBirthRegistered() {
				return ActionPlan{}, &ActionBlockedError{
					Code:   "modern.err.stateless_no_domestic_reg",
					Status: wire.ActionStatusBlocked,
					Detail: "modern.err.stateless_no_domestic_reg",
				}
			}
			clearStateless = coh.CanRegisterLateDomestic
		}
	}
	feeUSD := modern.BirthRegistrationFeeUSD(cc.ISO3, pc.StatelessCohortID, p.UseLegalAid)
	var feeLocal kernel.Amount
	if feeUSD > 0 {
		fx := state.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		feeLocal = modern.ScaleUSDReal2026ToLocal(feeUSD, modern.USCPIIndex(state, h.eng.Components), fx)
	}
	if feeLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: feeLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for late birth registration fee",
		}
	}
	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.birth_registration", nil),
		Before: "unregistered",
		After:  "registered",
		Delta:  "certified",
	}}
	if feeLocal > 0 {
		bal := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before:   h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:    h.eng.FormatDisplayMoney(bal-feeLocal, cc.Currency),
			Delta:    "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
			DeltaRef: signedMoneyBilingualRef(h.eng, -feeLocal, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdRegisterBirth,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: registerBirthPlan{
			ActorID:       actor.ID,
			CountryID:     pc.ResidenceCountryID,
			CountryISO3:   cc.ISO3,
			Currency:      cc.Currency,
			TreasuryID:    cc.TreasuryID,
			DepthUSD:      city.MonthlyDepthUSD,
			FeeLocal:      feeLocal,
			UseLegalAid:   p.UseLegalAid,
			ClearStateles: clearStateless,
		},
	}, nil
}

func (h *registerBirthHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(registerBirthPlan)
	if !ok {
		return fmt.Errorf("%w: invalid register_birth plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	if p.FeeLocal > 0 && p.TreasuryID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FeeLocal, depth, "legal:birth_registration"); err != nil {
			return err
		}
	}
	pc.SetBirthRegistered(true)
	if p.ClearStateles {
		pc.StatelessCohortID = ""
		if p.CountryISO3 != "" && !slices.Contains(pc.CitizenshipISO3s, p.CountryISO3) {
			pc.CitizenshipISO3s = append(pc.CitizenshipISO3s, p.CountryISO3)
		}
		if pc.CitizenshipCountryID == 0 && p.CountryID != 0 {
			pc.CitizenshipCountryID = p.CountryID
		}
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.birth_registered", nil), nil)
	return nil
}

// --- 2. become_foster_parent (E4: non-kin fostering on RelGuardian with state foster stipend) ---

type BecomeFosterParentPayload struct{}

type becomeFosterParentPlan struct {
	ActorID        kernel.EntityID
	CityID         kernel.EntityID
	CountryID      kernel.EntityID
	CountryISO3    string
	Currency       kernel.ResourceID
	StipendMonthly kernel.Amount
}

type becomeFosterParentHandler struct{ eng *Engine }

func (h *becomeFosterParentHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(payload) > 0 {
		var p BecomeFosterParentPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 25 || pc.LegalStatus == modern.LegalStatusIncarcerated || pc.HousingMode == modern.HousingEmergency {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.foster_ineligible",
			Status: wire.ActionStatusPrereq,
			MinAge: 25,
			Detail: "modern.err.foster_ineligible",
		}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	stipend := modern.FosterMonthlyStipendLocal(scaledWage, cc.GDPPerCapitaUSD)
	return ActionPlan{
		CommandType: CmdBecomeFosterParent,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.guardianship", nil),
				Before: "none",
				After:  "foster_parent",
				Delta:  "+1 ward",
			},
			{
				Label:    kernel.NewTextRef("modern.delta.foster_stipend", nil),
				Before:   h.eng.FormatDisplayMoney(0, cc.Currency),
				After:    h.eng.FormatDisplayMoney(stipend, cc.Currency),
				Delta:    "+" + h.eng.FormatDisplayMoney(stipend, cc.Currency),
				DeltaRef: signedMoneyBilingualRef(h.eng, stipend, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: becomeFosterParentPlan{
			ActorID:        actor.ID,
			CityID:         pc.ResidenceCityID,
			CountryID:      pc.ResidenceCountryID,
			CountryISO3:    cc.ISO3,
			Currency:       cc.Currency,
			StipendMonthly: stipend,
		},
	}, nil
}

func (h *becomeFosterParentHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(becomeFosterParentPlan)
	if !ok {
		return fmt.Errorf("%w: invalid foster plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	rng := kernel.SplitRNG(ws.Seed, "foster_child_v2150", actor.ID, ws.Clock.Tick)
	chSex, chGender, chOrient := modern.SampleIdentity(rng)
	ident := statsdb.GenerateIdentityForSex(rng, p.CountryISO3, chSex)
	ageYears := 4 + rng.IntN(10) // age 4..13 foster placement
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	child := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: "modern:person:foster_child",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       88,
			"core:stat:stress":       18,
			"core:stat:education":    float64(ageYears * 3),
			"core:stat:credit_score": 650,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	childPC := modern.PersonComponent{
		FullNameEN:            ident.FullNameEN,
		FullNameRU:            ident.FullNameRU,
		NationalityEN:         ident.NationalityEN,
		NationalityRU:         ident.NationalityRU,
		BiologicalSex:         chSex,
		GenderIdentity:        chGender,
		RomanticOrientation:   chOrient,
		BirthCityID:           p.CityID,
		BirthTick:             ws.Clock.Tick - kernel.Tick(int64(ageYears)*tpy),
		AgeYears:              ageYears,
		CitizenshipCountryID:  p.CountryID,
		CitizenshipISO3s:      []string{p.CountryISO3},
		ResidenceCountryID:    p.CountryID,
		ResidenceCityID:       p.CityID,
		TaxResidencyCountryID: p.CountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		IsFosterChild:         true,
	}
	if err := kernel.SetComponent(child, ctx.Components, modern.CompPerson, childPC); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        child.ID,
		Kind:      kernel.RelGuardian,
		Strength:  68,
		Tags:      []string{modern.TagFosterWard},
		CreatedAt: ws.Clock.Tick,
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.foster_parent_placed", map[string]kernel.ParamValue{
		"Child": kernel.EntityParam(child.ID),
	}), nil)
	return nil
}

// --- 3. accept_kinship_guardianship (E4: orphaned minor nieces/nephews/grandchildren/siblings) ---

type AcceptKinshipGuardianshipPayload struct {
	TargetChildID kernel.EntityID `json:"target_child_id,omitempty"`
}

type acceptKinshipGuardianshipPlan struct {
	ActorID kernel.EntityID
	ChildID kernel.EntityID
}

type acceptKinshipGuardianshipHandler struct{ eng *Engine }

func (h *acceptKinshipGuardianshipHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AcceptKinshipGuardianshipPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.no_orphaned_kin",
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "modern.err.no_orphaned_kin",
		}
	}

	isOrphanedMinor := func(cid kernel.EntityID) bool {
		cEnt := state.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive || cEnt.Kind != kernel.KindPerson {
			return false
		}
		cpc, okC, _ := kernel.BorrowComponent[modern.PersonComponent](cEnt, h.eng.Components, modern.CompPerson)
		if !okC || cpc.AgeYears >= 18 {
			return false
		}
		// Must have no living parents and not already be under actor's guardianship.
		for _, pe := range state.Graph.Outgoing(cid, kernel.RelParent) {
			if pEnt := state.Entities.Get(pe.OtherEnd(cid)); pEnt != nil && pEnt.Alive {
				return false
			}
		}
		for _, ge := range state.Graph.FindBetween(actor.ID, cid, kernel.RelGuardian) {
			if state.Graph.Get(ge) != nil {
				return false
			}
		}
		return true
	}

	targetID := p.TargetChildID
	if targetID != 0 {
		if !isOrphanedMinor(targetID) {
			return ActionPlan{}, &ActionBlockedError{
				Code:   "modern.err.no_orphaned_kin",
				Status: wire.ActionStatusPrereq,
				Detail: "modern.err.no_orphaned_kin",
			}
		}
	} else {
		kinKinds := []string{kernel.RelNieceNephew, kernel.RelGrandchild, kernel.RelSibling}
		var cands []kernel.EntityID
		for _, k := range kinKinds {
			for _, edge := range state.Graph.Outgoing(actor.ID, k) {
				otherID := edge.OtherEnd(actor.ID)
				if isOrphanedMinor(otherID) {
					cands = append(cands, otherID)
				}
			}
		}
		slices.Sort(cands)
		if len(cands) > 0 {
			targetID = cands[0]
		}
	}
	if targetID == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.no_orphaned_kin",
			Status: wire.ActionStatusPrereq,
			Detail: "modern.err.no_orphaned_kin",
		}
	}
	return ActionPlan{
		CommandType: CmdAcceptKinshipGuardianship,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.guardianship", nil),
			Before:   "orphaned_kin",
			After:    "kinship_guardian",
			AfterRef: entityNameRefPtr(state, targetID),
			Delta:    "+1 kinship ward",
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: acceptKinshipGuardianshipPlan{ActorID: actor.ID, ChildID: targetID},
	}, nil
}

func (h *acceptKinshipGuardianshipHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(acceptKinshipGuardianshipPlan)
	if !ok {
		return fmt.Errorf("%w: invalid kinship guardianship plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	child := ws.Entities.Get(p.ChildID)
	if actor == nil || !actor.Alive || child == nil || !child.Alive {
		return fmt.Errorf("%w: actor or child missing", ErrInvalidCommand)
	}
	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        child.ID,
		Kind:      kernel.RelGuardian,
		Strength:  80,
		Tags:      []string{modern.TagKinshipWard},
		CreatedAt: ws.Clock.Tick,
	})
	if apc, okA, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okA {
		if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](child, ctx.Components, modern.CompPerson); okC {
			cpc.ResidenceCityID = apc.ResidenceCityID
			cpc.ResidenceCountryID = apc.ResidenceCountryID
			_ = kernel.SetComponent(child, ctx.Components, modern.CompPerson, cpc)
		}
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.kinship_guardian_accepted", map[string]kernel.ParamValue{
		"Child": kernel.EntityParam(child.ID),
	}), nil)
	return nil
}

// --- 4. estrange_relative (E4: explicit adult parental/kin estrangement & reconciliation) ---

type EstrangeRelativePayload struct {
	TargetID  kernel.EntityID `json:"target_id"`
	Reconcile bool            `json:"reconcile,omitempty"`
}

type estrangeRelativePlan struct {
	ActorID   kernel.EntityID
	TargetID  kernel.EntityID
	RelIDs    []kernel.RelationID
	Reconcile bool
}

type estrangeRelativeHandler struct{ eng *Engine }

func (h *estrangeRelativeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EstrangeRelativePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "estrangement requires age 18+",
		}
	}
	if p.TargetID == 0 || p.TargetID == actor.ID {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.estrangement_target_invalid",
			Status: wire.ActionStatusPrereq,
			Detail: "modern.err.estrangement_target_invalid",
		}
	}
	familyKinds := []string{kernel.RelParent, kernel.RelChild, kernel.RelSibling, kernel.RelInLaw}
	var relIDs []kernel.RelationID
	for _, k := range familyKinds {
		relIDs = append(relIDs, state.Graph.FindBetween(actor.ID, p.TargetID, k)...)
	}
	if len(relIDs) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.estrangement_target_invalid",
			Status: wire.ActionStatusPrereq,
			Detail: "modern.err.estrangement_target_invalid",
		}
	}
	before := "active"
	after := "estranged"
	delta := "cut_ties"
	if p.Reconcile {
		before = "estranged"
		after = "reconciled"
		delta = "reopened"
	}
	return ActionPlan{
		CommandType: CmdEstrangeRelative,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.estrangement", nil),
			Before: before,
			After:  after,
			Delta:  delta,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: estrangeRelativePlan{
			ActorID:   actor.ID,
			TargetID:  p.TargetID,
			RelIDs:    relIDs,
			Reconcile: p.Reconcile,
		},
	}, nil
}

func (h *estrangeRelativeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(estrangeRelativePlan)
	if !ok {
		return fmt.Errorf("%w: invalid estrange_relative plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	for _, rid := range p.RelIDs {
		rel := ws.Graph.Get(rid)
		if rel == nil {
			continue
		}
		if p.Reconcile {
			modern.RemoveRelationTag(rel, modern.TagEstranged)
			rel.Strength = kernel.Clamp(math.Max(rel.Strength, 32), 0, 100)
		} else {
			if !modern.HasRelationTag(rel, modern.TagEstranged) {
				rel.Tags = append(rel.Tags, modern.TagEstranged)
				slices.Sort(rel.Tags)
			}
			rel.Strength = math.Min(rel.Strength, 10)
			if rel.Meta == nil {
				rel.Meta = make(map[string]float64)
			}
			rel.Meta["estranged_since"] = float64(ws.Clock.Tick)
		}
	}
	if !p.Reconcile {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP {
			// Pause any active ParentCarePlan targeting the estranged parent.
			if len(pc.ParentCarePlans) > 0 {
				kept := make([]modern.ParentCarePlan, 0, len(pc.ParentCarePlans))
				for _, cp := range pc.ParentCarePlans {
					if cp.ParentID != p.TargetID {
						kept = append(kept, cp)
					}
				}
				pc.ParentCarePlans = kept
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
		}
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.relative_estranged", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.TargetID),
		}), nil)
	} else {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.relative_reconciled", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.TargetID),
		}), nil)
	}
	return nil
}

// --- 5. Gender-Symmetric Marital / Civil-Union / Divorce Surname Choice Helper (E4) ---

func applySurnameToEntity(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	targetEnt *kernel.Entity,
	targetPC *modern.PersonComponent,
	nextSurEN, nextSurRU, decl string,
) bool {
	if targetEnt == nil || targetPC == nil || (nextSurEN == "" && nextSurRU == "") {
		return false
	}
	isFem := targetPC.BiologicalSex == modern.BioSexFemale || targetPC.GenderIdentity == modern.GenderWoman
	replace := func(full, sur string, inflect func(string, string, bool) string) (string, bool) {
		if full == "" || sur == "" {
			return full, false
		}
		curSur := statsdb.ExtractSurname(full)
		applied := sur
		if !strings.Contains(sur, "-") {
			applied = inflect(sur, decl, isFem)
		}
		if applied == "" || strings.EqualFold(curSur, applied) {
			return full, false
		}
		if curSur != "" && strings.HasSuffix(full, curSur) {
			prefix := strings.TrimSpace(strings.TrimSuffix(full, curSur))
			if prefix != "" {
				return prefix + " " + applied, true
			}
		}
		fields := strings.Fields(full)
		if len(fields) >= 2 {
			return strings.Join(fields[:len(fields)-1], " ") + " " + applied, true
		}
		return full, false
	}
	nextEN, chgEN := replace(targetPC.FullNameEN, nextSurEN, statsdb.InflectSurnameEN)
	nextRU, chgRU := replace(targetPC.FullNameRU, nextSurRU, statsdb.InflectSurnameRU)
	if !chgEN && !chgRU {
		return false
	}
	// Preserve birth name as initial entry in IdentityHistory so revert_birth always works.
	if len(targetPC.IdentityHistory) == 0 {
		targetPC.IdentityHistory = append(targetPC.IdentityHistory, modern.IdentityChangeRecord{
			Tick:           targetPC.BirthTick,
			FullNameEN:     targetPC.FullNameEN,
			FullNameRU:     targetPC.FullNameRU,
			PatronymicRU:   targetPC.PatronymicRU,
			GenderIdentity: targetPC.GenderIdentity,
		})
	}
	targetPC.FullNameEN = nextEN
	targetPC.FullNameRU = nextRU
	targetPC.IdentityHistory = append(targetPC.IdentityHistory, modern.IdentityChangeRecord{
		Tick:           ws.Clock.Tick,
		FullNameEN:     nextEN,
		FullNameRU:     nextRU,
		PatronymicRU:   targetPC.PatronymicRU,
		GenderIdentity: targetPC.GenderIdentity,
	})
	targetEnt.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam(nextEN),
		"ru": kernel.StrParam(nextRU),
	})
	_ = kernel.SetComponent(targetEnt, comps, modern.CompPerson, *targetPC)
	return true
}

func applyMaritalSurnameChoice(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorEnt *kernel.Entity,
	actorPC *modern.PersonComponent,
	partnerEnt *kernel.Entity,
	partnerPC *modern.PersonComponent,
	iso3 string,
	choice string,
) bool {
	norm := modern.NormalizeSurnameChoice(choice)
	if norm == modern.SurnameKeep {
		return false
	}
	aSurEN := statsdb.ExtractSurname(actorPC.FullNameEN)
	aSurRU := statsdb.ExtractSurname(actorPC.FullNameRU)
	pSurEN := statsdb.ExtractSurname(partnerPC.FullNameEN)
	pSurRU := statsdb.ExtractSurname(partnerPC.FullNameRU)
	declFor := func(h []modern.HeritageShare) string {
		if dom := modern.PrimaryEthnicity(h); dom != "" {
			if spec, ok := statsdb.LookupEthnicity(dom); ok {
				return spec.DeclensionClass
			}
		}
		return ""
	}
	switch norm {
	case modern.SurnameTakePartner:
		return applySurnameToEntity(ws, comps, actorEnt, actorPC, pSurEN, pSurRU, declFor(partnerPC.Heritage))
	case modern.SurnamePartnerTakesSelf:
		return applySurnameToEntity(ws, comps, partnerEnt, partnerPC, aSurEN, aSurRU, declFor(actorPC.Heritage))
	case modern.SurnameBothHyphenate:
		hyEN := strings.TrimSpace(aSurEN + "-" + pSurEN)
		hyRU := strings.TrimSpace(aSurRU + "-" + pSurRU)
		c1 := applySurnameToEntity(ws, comps, actorEnt, actorPC, hyEN, hyRU, "")
		c2 := applySurnameToEntity(ws, comps, partnerEnt, partnerPC, hyEN, hyRU, "")
		return c1 || c2
	case modern.SurnameRevertBirth:
		if len(actorPC.IdentityHistory) > 0 {
			orig := actorPC.IdentityHistory[0]
			oEN := statsdb.ExtractSurname(orig.FullNameEN)
			oRU := statsdb.ExtractSurname(orig.FullNameRU)
			return applySurnameToEntity(ws, comps, actorEnt, actorPC, oEN, oRU, declFor(actorPC.Heritage))
		}
		return false
	case modern.SurnameMatrilineal:
		if actorPC.BiologicalSex == modern.BioSexFemale && partnerPC.BiologicalSex != modern.BioSexFemale {
			return applySurnameToEntity(ws, comps, partnerEnt, partnerPC, aSurEN, aSurRU, declFor(actorPC.Heritage))
		}
		if partnerPC.BiologicalSex == modern.BioSexFemale && actorPC.BiologicalSex != modern.BioSexFemale {
			return applySurnameToEntity(ws, comps, actorEnt, actorPC, pSurEN, pSurRU, declFor(partnerPC.Heritage))
		}
		return false
	default:
		// Default fallback preserves traditional shared_family norm when unspecified.
		if iso3 != "" && modern.CountrySurnameNorm(iso3) == "shared_family" && actorPC.BiologicalSex != partnerPC.BiologicalSex {
			if actorPC.BiologicalSex == modern.BioSexFemale {
				return applySurnameToEntity(ws, comps, actorEnt, actorPC, pSurEN, pSurRU, declFor(partnerPC.Heritage))
			}
			return applySurnameToEntity(ws, comps, partnerEnt, partnerPC, aSurEN, aSurRU, declFor(actorPC.Heritage))
		}
		return false
	}
}

// --- 6. Programmatic v2.15.0 Interrupt Resolvers ---

func (e *Engine) resolveV2150ProgrammaticInterrupt(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) bool {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return false
	}
	switch intr.StoryletID {
	case modern.StoryletFosterAgingOut:
		pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
		if !ok {
			return true
		}
		switch choiceID {
		case "transition_stipend":
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC && cc.HouseholdPoolID != 0 {
					fx := ws.Ledger.FXRates[cc.Currency]
					if fx <= 0 {
						fx = 1.0
					}
					grant := modern.ScaleUSDReal2026ToLocal(250_000, modern.USCPIIndex(ws, ctx.Components), fx)
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, grant, "welfare:foster_transition", true)
				}
			}
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]-4, 0, 100)
		case "independent_housing":
			actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+4, 0, 100)
		default: // adult_adoption_tie
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]-5, 0, 100)
		}
		return true

	case modern.StoryletInLawElderCare:
		switch choiceID {
		case "share_care_cost":
			if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC && cc.HouseholdPoolID != 0 {
						fx := ws.Ledger.FXRates[cc.Currency]
						if fx <= 0 {
							fx = 1.0
						}
						fee := modern.ScaleUSDReal2026ToLocal(50_000, modern.USCPIIndex(ws, ctx.Components), fx)
						_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, fee, 1_000_000_000, "life:inlaw_care")
					}
				}
			}
			for _, rid := range ws.Graph.FindBetween(actor.ID, intr.TargetID, kernel.RelInLaw) {
				if rel := ws.Graph.Get(rid); rel != nil {
					rel.Strength = kernel.Clamp(rel.Strength+5, 0, 100)
				}
			}
		case "hands_on_support":
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+5, 0, 100)
			for _, rid := range ws.Graph.FindBetween(actor.ID, intr.TargetID, kernel.RelInLaw) {
				if rel := ws.Graph.Get(rid); rel != nil {
					rel.Strength = kernel.Clamp(rel.Strength+6, 0, 100)
				}
			}
		default: // decline_politely
			for _, rid := range ws.Graph.FindBetween(actor.ID, intr.TargetID, kernel.RelInLaw) {
				if rel := ws.Graph.Get(rid); rel != nil {
					rel.Strength = kernel.Clamp(rel.Strength-4, 0, 100)
				}
			}
		}
		return true

	case modern.StoryletMHCrisisIntervention:
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
		pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
		switch choiceID {
		case "medical_leave":
			hc.MedicalLeaveUntilTick = ws.Clock.Tick + 3
			hc.TherapyActive = true
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]-25, 0, 100)
			actor.BaseStats["core:stat:health"] = kernel.Clamp(actor.BaseStats["core:stat:health"]+8, 0, 100)
			if okP {
				pc.UntreatedSevereMHMonths = 0
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc)
		case "reach_out":
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]-15, 0, 100)
			if okP {
				pc.UntreatedSevereMHMonths = 0
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
		default:
			// defer
		}
		return true
	}
	return false
}
