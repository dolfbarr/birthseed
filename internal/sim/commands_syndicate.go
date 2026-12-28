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
)

// Canonical organized crime syndicate, bribery, buyout & WITSEC commands (v0.17.1).
const (
	CmdJoinSyndicate           = "join_syndicate"
	CmdFoundSyndicateCrew      = "found_syndicate_crew"
	CmdPromoteSyndicateRank    = "promote_syndicate_rank"
	CmdRecruitCrew             = "recruit_crew"
	CmdManageSyndicateRacket   = "manage_syndicate_racket"
	CmdBribeOfficial           = "bribe_official"
	CmdSyndicateBuyoutClean    = "syndicate_buyout_clean"
	CmdAcceptWitnessProtection = "accept_witness_protection"
)

// Crew roster sub-actions for CmdRecruitCrew.
const (
	CrewActionRecruit = "recruit"
	CrewActionBonus   = "bonus"
	CrewActionDismiss = "dismiss"
)

// JoinSyndicatePayload requests cold underworld or prison-sponsored syndicate entry.
type JoinSyndicatePayload struct {
	Archetype string          `json:"archetype,omitempty"`
	SponsorID kernel.EntityID `json:"sponsor_id,omitempty"`
}

// FoundSyndicateCrewPayload capitalizes an independent syndicate crew starting at Capo rank.
type FoundSyndicateCrewPayload struct {
	Archetype string `json:"archetype,omitempty"`
}

// PromoteSyndicateRankPayload attempts advancement along Associate -> Boss hierarchy.
type PromoteSyndicateRankPayload struct{}

// RecruitCrewPayload hires, rewards, or dismisses an O(1) scalar CrewMemberRecord.
type RecruitCrewPayload struct {
	Action   string `json:"action,omitempty"` // recruit, bonus, dismiss
	Role     string `json:"role,omitempty"`
	MemberID string `json:"member_id,omitempty"`
}

// ManageSyndicateRacketPayload binds/activates or stops a recurring racket on a player-owned front firm.
type ManageSyndicateRacketPayload struct {
	RacketID    string          `json:"racket_id"`
	FrontFirmID kernel.EntityID `json:"front_firm_id,omitempty"`
	Stop        bool            `json:"stop,omitempty"`
}

// BribeOfficialPayload retains or cancels one corrupt public-official hook (police/prosecutor/customs/civic).
type BribeOfficialPayload struct {
	Role   string `json:"role"`
	Cancel bool   `json:"cancel,omitempty"`
}

// SyndicateBuyoutCleanPayload cleanly exits syndicate life with severance/delegation & cold-case tail.
type SyndicateBuyoutCleanPayload struct{}

// AcceptWitnessProtectionPayload enters USMS WITSEC relocation under a clean alias.
type AcceptWitnessProtectionPayload struct {
	IncludeFamily bool            `json:"include_family,omitempty"`
	SafeCityID    kernel.EntityID `json:"safe_city_id,omitempty"`
}

func (e *Engine) registerSyndicateCommands() {
	e.RegisterCommand(CmdJoinSyndicate, &joinSyndicateHandler{eng: e})
	e.RegisterCommand(CmdFoundSyndicateCrew, &foundSyndicateCrewHandler{eng: e})
	e.RegisterCommand(CmdPromoteSyndicateRank, &promoteSyndicateRankHandler{eng: e})
	e.RegisterCommand(CmdRecruitCrew, &recruitCrewHandler{eng: e})
	e.RegisterCommand(CmdManageSyndicateRacket, &manageSyndicateRacketHandler{eng: e})
	e.RegisterCommand(CmdBribeOfficial, &bribeOfficialHandler{eng: e})
	e.RegisterCommand(CmdSyndicateBuyoutClean, &syndicateBuyoutCleanHandler{eng: e})
	e.RegisterCommand(CmdAcceptWitnessProtection, &acceptWitnessProtectionHandler{eng: e})
}

func loadSyndicate(ent *kernel.Entity, reg *kernel.ComponentRegistry) modern.SyndicateProfileComponent {
	if ent == nil || reg == nil {
		return modern.SyndicateProfileComponent{}
	}
	syn, ok, _ := kernel.GetComponent[modern.SyndicateProfileComponent](ent, reg, modern.CompSyndicate)
	if !ok {
		return modern.SyndicateProfileComponent{}
	}
	return syn
}

func findPrisonSyndicateSponsor(ws *kernel.WorldState, actorID kernel.EntityID, wantID kernel.EntityID) (kernel.EntityID, string) {
	if ws == nil || ws.Graph == nil || actorID == 0 {
		return 0, ""
	}
	for _, e := range ws.Graph.Outgoing(actorID, kernel.RelSyndicateContact) {
		if wantID != 0 && e.To != wantID {
			continue
		}
		other := ws.Entities.Get(e.To)
		if other == nil || !other.Alive {
			continue
		}
		for _, t := range e.Tags {
			if arch, ok := strings.CutPrefix(t, "syndicate:"); ok {
				return other.ID, arch
			}
		}
		return other.ID, ""
	}
	return 0, ""
}

func countOwnedActiveBusinessFronts(state *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID) (count int, firstID kernel.EntityID, bestID kernel.EntityID, bestRev kernel.Amount) {
	if state == nil || state.Graph == nil || actorID == 0 {
		return 0, 0, 0, 0
	}
	var ids []kernel.EntityID
	for _, e := range state.Graph.Outgoing(actorID, kernel.RelOwns) {
		bEnt := state.Entities.Get(e.To)
		if bEnt == nil || !bEnt.Alive || (bEnt.Kind != kernel.KindBusiness && bEnt.Kind != kernel.KindFirm) {
			continue
		}
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bEnt, reg, modern.CompFirm)
		if !ok || !fc.PlayerOwned {
			continue
		}
		ids = append(ids, bEnt.ID)
	}
	slices.Sort(ids)
	for _, id := range ids {
		bEnt := state.Entities.Get(id)
		fc, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, reg, modern.CompFirm)
		count++
		if firstID == 0 {
			firstID = id
		}
		if bestID == 0 || fc.MonthlyRevenue > bestRev {
			bestID = id
			bestRev = fc.MonthlyRevenue
		}
	}
	return count, firstID, bestID, bestRev
}

func countHighTrustUnderworldContacts(ws *kernel.WorldState, actorID kernel.EntityID) int {
	if ws == nil || ws.Graph == nil || actorID == 0 {
		return 0
	}
	count := 0
	for _, kind := range []string{kernel.RelSyndicateContact, kernel.RelFixer} {
		for _, e := range ws.Graph.Outgoing(actorID, kind) {
			if other := ws.Entities.Get(e.To); other != nil && other.Alive && e.Strength >= 60 {
				count++
			}
		}
	}
	return count
}

// --- 1. CmdJoinSyndicate ---

type joinSyndicatePlan struct {
	ActorID    kernel.EntityID
	Archetype  string
	HasSponsor bool
	Odds       float64
}

type joinSyndicateHandler struct{ eng *Engine }

func (h *joinSyndicateHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeClassroomBlocked,
			Status: wire.ActionStatusBlocked,
			Detail: "syndicate actions are disabled in classroom mode",
		}
	}
	var p JoinSyndicatePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if isActiveSittingJudge(h.eng.Components, actor) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Judicial Separation of Powers",
			PrereqTextRU: "Ограничение статуса судьи",
			Detail:       "sitting judges cannot join criminal syndicates",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || pc.LegalStatus == modern.LegalStatusArrested {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "crime_requires_min_age_18"}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if syn.InWitnessProtection || syn.MarkedTraitor {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_witsec_barred"}
	}
	if syn.Rank > modern.SyndRankNone {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_already_member"}
	}

	sponsorID, sponsorArch := findPrisonSyndicateSponsor(state, actor.ID, p.SponsorID)
	hasSponsor := sponsorID != 0
	archID := p.Archetype
	if archID == "" {
		if sponsorArch != "" {
			archID = sponsorArch
		} else {
			archID = modern.RegionalSyndicateArchetype(cc.ISO3, cc.Region)
		}
	}
	if _, ok := modern.SyndicateArchetypeByID(archID); !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown syndicate archetype %q", ErrInvalidCommand, archID)
	}

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	whiteCollarTrack := hasCar && car.Rung >= 3 && (car.SectorID == "finance" || car.SectorID == "legal" || car.SectorID == "real_estate")
	if !hasSponsor && pc.UnderworldRep < 30 && (archID != modern.SyndicateWhiteCollar || !whiteCollarTrack) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Underworld Rep 30+",
			PrereqTextRU: "Авторитет 30+",
			Detail:       "syndicate_requires_rep_30",
		}
	}

	gov := modern.EffectiveCountryGovernance(cc)
	odds := modern.ComputeJoinSyndicateOdds(modern.JoinSyndicateInput{
		UnderworldRep:    pc.UnderworldRep,
		Innate:           pc.Innate,
		HasPrisonSponsor: hasSponsor,
		RuleOfLaw:        gov.RuleOfLaw,
		HeatSuspicion:    syn.HeatSuspicion,
	})
	startRank := modern.SyndRankAssociate
	if hasSponsor {
		startRank = modern.SyndRankSoldier
	}
	afterRankRef := kernel.NewTextRef(fmt.Sprintf("modern.syndicate.rank.%d", startRank), nil)
	noneEN := "None"
	noneRef := textRefPtr("modern.preview.none", nil)
	return ActionPlan{
		CommandType: CmdJoinSyndicate,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.syndicate_rank", nil),
			Before:    noneEN,
			BeforeRef: noneRef,
			After:     h.eng.RenderTextRef("en", afterRankRef),
			AfterRef:  &afterRankRef,
			Delta:     h.eng.RenderTextRef("en", afterRankRef),
			DeltaRef:  &afterRankRef,
		}},
		Odds:         toWireOdds(h.eng, odds),
		InternalData: joinSyndicatePlan{ActorID: actor.ID, Archetype: archID, HasSponsor: hasSponsor, Odds: odds.FinalOdds},
	}, nil
}

func (h *joinSyndicateHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(joinSyndicatePlan)
	if !ok {
		return fmt.Errorf("%w: invalid join_syndicate plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	rng := kernel.SplitRNG(ws.Seed, "synd_join_"+p.Archetype, actor.ID, ws.Clock.Tick)
	if !p.HasSponsor && rng.Float64() >= p.Odds {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
		pc.IllicitHeat = clampFloat(pc.IllicitHeat+4, 0, 100)
		return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}
	syn := loadSyndicate(actor, ctx.Components)
	syn.Archetype = p.Archetype
	syn.Rank = modern.SyndRankAssociate
	syn.BossTrust = 45
	syn.CrewLoyalty = 55
	if p.HasSponsor {
		syn.Rank = modern.SyndRankSoldier
		syn.BossTrust = 55
	}
	syn.MonthsInRank = 0
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn); err != nil {
		return err
	}
	archRef := kernel.NewTextRef("modern.syndicate.arch."+p.Archetype, nil)
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.syndicate_joined", map[string]kernel.ParamValue{
		"Syndicate": kernel.RefParam(archRef),
	}), nil)
	return nil
}

// --- 2. CmdFoundSyndicateCrew ---

type foundSyndicateCrewPlan struct {
	ActorID     kernel.EntityID
	HHPoolID    kernel.EntityID
	Currency    kernel.ResourceID
	DepthUSD    kernel.Amount
	Archetype   string
	EscrowLocal kernel.Amount
}

type foundSyndicateCrewHandler struct{ eng *Engine }

func (h *foundSyndicateCrewHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeClassroomBlocked,
			Status: wire.ActionStatusBlocked,
			Detail: "syndicate actions are disabled in classroom mode",
		}
	}
	var p FoundSyndicateCrewPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if isActiveSittingJudge(h.eng.Components, actor) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Judicial Separation of Powers",
			PrereqTextRU: "Ограничение статуса судьи",
			Detail:       "sitting judges cannot found criminal syndicates",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || pc.LegalStatus == modern.LegalStatusArrested {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	if pc.AgeYears < 23 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_found_requires_age_23"}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if syn.InWitnessProtection || syn.MarkedTraitor {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_witsec_barred"}
	}
	if syn.Rank > modern.SyndRankNone {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_already_member"}
	}
	if pc.UnderworldRep < 50 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_found_requires_rep_50"}
	}
	fronts, _, _, _ := countOwnedActiveBusinessFronts(state, h.eng.Components, actor.ID)
	contacts := countHighTrustUnderworldContacts(state, actor.ID)
	if fronts == 0 && contacts < 2 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_found_requires_front_or_contacts"}
	}
	archID := p.Archetype
	if archID == "" {
		archID = modern.RegionalSyndicateArchetype(cc.ISO3, cc.Region)
	}
	if _, ok := modern.SyndicateArchetypeByID(archID); !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown archetype %q", ErrInvalidCommand, archID)
	}

	wageLocal := city.MedianFormalWage
	if wageLocal <= 0 {
		fx := state.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		wageLocal = modern.USDToLocalRounded(350_000, fx)
	}
	escrowLocal := wageLocal * 8
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, escrowLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: escrowLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient cash for syndicate startup escrow",
		}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	after := maxAmountLocal(0, bal-escrowLocal)
	capoRef := kernel.NewTextRef("modern.syndicate.rank.3", nil)
	return ActionPlan{
		CommandType: CmdFoundSyndicateCrew,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(after, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(escrowLocal, cc.Currency),
			},
			{
				Label:    kernel.NewTextRef("modern.delta.syndicate_rank", nil),
				After:    h.eng.RenderTextRef("en", capoRef),
				AfterRef: &capoRef,
				Delta:    h.eng.RenderTextRef("en", capoRef),
				DeltaRef: &capoRef,
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: foundSyndicateCrewPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			DepthUSD: city.MonthlyDepthUSD, Archetype: archID, EscrowLocal: escrowLocal,
		},
	}, nil
}

func (h *foundSyndicateCrewHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(foundSyndicateCrewPlan)
	if !ok {
		return fmt.Errorf("%w: invalid found_syndicate_crew plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.EscrowLocal > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.EscrowLocal, depth, "crime:found_crew_escrow"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	syn := loadSyndicate(actor, ctx.Components)
	syn.Archetype = p.Archetype
	syn.Rank = modern.SyndRankCapo
	syn.IsIndependentCrew = true
	syn.MonthsInRank = 0
	syn.BossTrust = 100
	syn.CrewLoyalty = 70
	spawnCrewEntity := func(nameEN, nameRU, role string) kernel.EntityID {
		pcAct, _, _ := kernel.BorrowComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
		var resCtyID, resCityID kernel.EntityID
		if pcAct != nil {
			resCtyID = pcAct.ResidenceCountryID
			resCityID = pcAct.ResidenceCityID
		}
		cEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(nameEN),
				"ru": kernel.StrParam(nameRU),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 84, "core:stat:stress": 28},
			Tags:      map[string]bool{"syndicate_crew": true, "role:" + role: true},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		_ = kernel.SetComponent(cEnt, ctx.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN:         nameEN,
			FullNameRU:         nameRU,
			AgeYears:           28,
			BirthTick:          ws.Clock.Tick - 28*12,
			ResidenceCountryID: resCtyID,
			ResidenceCityID:    resCityID,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: cEnt.ID, Kind: kernel.RelColleague, Symmetric: true, Strength: 70,
			Tags: []string{"origin:syndicate_crew"}, CreatedAt: ws.Clock.Tick,
		})
		return cEnt.ID
	}
	syn.Crew = []modern.CrewMemberRecord{
		{ID: fmt.Sprintf("cm_%d_1", ws.Clock.Tick), NameEN: "Marco V.", NameRU: "Марко В.", Role: modern.CrewRoleEnforcer, Loyalty: 72, Competence: 1.05},
		{ID: fmt.Sprintf("cm_%d_2", ws.Clock.Tick), NameEN: "Daria S.", NameRU: "Дарья С.", Role: modern.CrewRoleAccountant, Loyalty: 70, Competence: 1.10},
		{ID: fmt.Sprintf("cm_%d_3", ws.Clock.Tick), NameEN: "Tarek R.", NameRU: "Тарек Р.", Role: modern.CrewRoleSmuggler, Loyalty: 68, Competence: 1.00},
	}
	for i := range syn.Crew {
		syn.Crew[i].EntityID = spawnCrewEntity(syn.Crew[i].NameEN, syn.Crew[i].NameRU, syn.Crew[i].Role)
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn); err != nil {
		return err
	}
	archRef := kernel.NewTextRef("modern.syndicate.arch."+p.Archetype, nil)
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.syndicate_crew_founded", map[string]kernel.ParamValue{
		"Syndicate": kernel.RefParam(archRef),
	}), nil)
	return nil
}

// --- 3. CmdPromoteSyndicateRank ---

type promoteSyndicatePlan struct {
	ActorID  kernel.EntityID
	NextRank int
	Odds     float64
}

type promoteSyndicateRankHandler struct{ eng *Engine }

func (h *promoteSyndicateRankHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeClassroomBlocked,
			Status: wire.ActionStatusBlocked,
			Detail: "syndicate actions are disabled in classroom mode",
		}
	}
	if len(payload) > 0 {
		var tmp PromoteSyndicateRankPayload
		if err := json.Unmarshal(payload, &tmp); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if syn.Rank <= modern.SyndRankNone {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_requires_membership"}
	}
	if syn.Rank >= modern.SyndRankBoss {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_already_max_rank"}
	}

	nextRank := syn.Rank + 1
	spec := modern.GetSyndicateRankSpec(nextRank)
	fronts, _, _, _ := countOwnedActiveBusinessFronts(state, h.eng.Components, actor.ID)
	meetsFronts := nextRank != modern.SyndRankCapo || fronts >= 1
	if nextRank == modern.SyndRankUnderboss {
		meetsFronts = fronts >= 2 || len(syn.Bribes) >= 1
	}
	if syn.MonthsInRank < spec.MinMonths ||
		(!syn.IsIndependentCrew && syn.BossTrust < spec.MinBossTrust) ||
		pc.UnderworldRep < spec.MinRep ||
		syn.CrewLoyalty < spec.MinCrewLoyalty ||
		!meetsFronts {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_promotion_gates_unmet"}
	}

	odds := modern.ComputePromoteSyndicateOdds(modern.PromoteSyndicateInput{
		BossTrust:       syn.BossTrust,
		UnderworldRep:   pc.UnderworldRep,
		Innate:          pc.Innate,
		WiretapEvidence: syn.Investigation.WiretapEvidence,
	})
	beforeRef := kernel.NewTextRef(fmt.Sprintf("modern.syndicate.rank.%d", syn.Rank), nil)
	afterRef := kernel.NewTextRef(fmt.Sprintf("modern.syndicate.rank.%d", nextRank), nil)
	return ActionPlan{
		CommandType: CmdPromoteSyndicateRank,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.syndicate_rank", nil),
			Before:    h.eng.RenderTextRef("en", beforeRef),
			BeforeRef: &beforeRef,
			After:     h.eng.RenderTextRef("en", afterRef),
			AfterRef:  &afterRef,
			Delta:     h.eng.RenderTextRef("en", afterRef),
			DeltaRef:  &afterRef,
		}},
		Odds:         toWireOdds(h.eng, odds),
		InternalData: promoteSyndicatePlan{ActorID: actor.ID, NextRank: nextRank, Odds: odds.FinalOdds},
	}, nil
}

func (h *promoteSyndicateRankHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(promoteSyndicatePlan)
	if !ok {
		return fmt.Errorf("%w: invalid promote_syndicate_rank plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	syn := loadSyndicate(actor, ctx.Components)
	rankRef := kernel.NewTextRef(fmt.Sprintf("modern.syndicate.rank.%d", p.NextRank), nil)
	if kernel.SplitRNG(ws.Seed, "synd_promote", actor.ID, ws.Clock.Tick).Float64() < p.Odds {
		syn.Rank = p.NextRank
		syn.MonthsInRank = 0
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn); err != nil {
			return err
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.syndicate_promoted", map[string]kernel.ParamValue{
			"Rank": kernel.RefParam(rankRef),
		}), nil)
		return nil
	}
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.syndicate_promotion_failed", map[string]kernel.ParamValue{
		"Rank": kernel.RefParam(rankRef),
	}), nil)
	return nil
}

// --- 4. CmdRecruitCrew ---

type recruitCrewPlan struct {
	ActorID    kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	DepthUSD   kernel.Amount
	Action     string
	Role       string
	MemberID   string
	BonusLocal kernel.Amount
}

type recruitCrewHandler struct{ eng *Engine }

func (h *recruitCrewHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeClassroomBlocked,
			Status: wire.ActionStatusBlocked,
			Detail: "syndicate actions are disabled in classroom mode",
		}
	}
	var p RecruitCrewPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	act := p.Action
	if act == "" {
		act = CrewActionRecruit
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if syn.Rank < modern.SyndRankCapo {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_crew_requires_capo"}
	}
	var bonusLocal kernel.Amount
	switch act {
	case CrewActionRecruit:
		if len(syn.Crew) >= modern.MaxSyndicateCrew {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_crew_at_cap"}
		}
		role := p.Role
		if role == "" {
			role = modern.CrewRoleEnforcer
		}
		if !slices.Contains(modern.AllCrewRoles(), role) {
			return ActionPlan{}, fmt.Errorf("%w: invalid crew role %q", ErrInvalidCommand, role)
		}
		return ActionPlan{
			CommandType: CmdRecruitCrew,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.crew_count", nil),
				Before: fmt.Sprintf("%d", len(syn.Crew)),
				After:  fmt.Sprintf("%d", len(syn.Crew)+1),
				Delta:  "+1",
			}},
			Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
			InternalData: recruitCrewPlan{
				ActorID: actor.ID, Action: CrewActionRecruit, Role: role,
			},
		}, nil
	case CrewActionBonus:
		if len(syn.Crew) == 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_crew_member_not_found"}
		}
		wageLocal := maxAmountLocal(100_000, city.MedianFormalWage)
		bonusLocal = kernel.Amount(math.Round(float64(wageLocal) * 0.35))
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, bonusLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: bonusLocal,
				RequiredCcy:   cc.Currency,
				Detail:        "insufficient cash for crew bonus",
			}
		}
		bal := state.Ledger.Balance(actor.ID, cc.Currency)
		after := maxAmountLocal(0, bal-bonusLocal)
		return ActionPlan{
			CommandType: CmdRecruitCrew,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(after, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(bonusLocal, cc.Currency),
			}},
			Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
			InternalData: recruitCrewPlan{
				ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
				DepthUSD: city.MonthlyDepthUSD, Action: CrewActionBonus, BonusLocal: bonusLocal,
			},
		}, nil
	case CrewActionDismiss:
		idx := findCrewMemberIndex(syn.Crew, p.MemberID)
		if idx < 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_crew_member_not_found"}
		}
		return ActionPlan{
			CommandType: CmdRecruitCrew,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.crew_count", nil),
				Before: fmt.Sprintf("%d", len(syn.Crew)),
				After:  fmt.Sprintf("%d", len(syn.Crew)-1),
				Delta:  "-1",
			}},
			Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
			InternalData: recruitCrewPlan{
				ActorID: actor.ID, Action: CrewActionDismiss, MemberID: syn.Crew[idx].ID,
			},
		}, nil
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid recruit_crew action %q", ErrInvalidCommand, act)
	}
}

func (h *recruitCrewHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(recruitCrewPlan)
	if !ok {
		return fmt.Errorf("%w: invalid recruit_crew plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	syn := loadSyndicate(actor, ctx.Components)
	switch p.Action {
	case CrewActionRecruit:
		rng := kernel.SplitRNG(ws.Seed, "recruit_crew", actor.ID, ws.Clock.Tick)
		idx := len(syn.Crew) + 1
		enNames := []string{"Victor K.", "Elena M.", "Carlos G.", "Kenji T.", "Roman B.", "Sonia L."}
		ruNames := []string{"Виктор К.", "Елена М.", "Карлос Г.", "Кенджи Т.", "Роман Б.", "Соня Л."}
		pick := (int(ws.Clock.Tick) + idx + rng.IntN(len(enNames))) % len(enNames)
		pcAct, _, _ := kernel.BorrowComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
		var resCtyID, resCityID kernel.EntityID
		if pcAct != nil {
			resCtyID = pcAct.ResidenceCountryID
			resCityID = pcAct.ResidenceCityID
		}
		crewEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(enNames[pick]),
				"ru": kernel.StrParam(ruNames[pick]),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 84, "core:stat:stress": 26},
			Tags:      map[string]bool{"syndicate_crew": true, "role:" + p.Role: true},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		_ = kernel.SetComponent(crewEnt, ctx.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN:         enNames[pick],
			FullNameRU:         ruNames[pick],
			AgeYears:           26 + rng.IntN(14),
			BirthTick:          ws.Clock.Tick - kernel.Tick((26+rng.IntN(14))*12),
			ResidenceCountryID: resCtyID,
			ResidenceCityID:    resCityID,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: crewEnt.ID, Kind: kernel.RelColleague, Symmetric: true, Strength: 65,
			Tags: []string{"origin:syndicate_crew"}, CreatedAt: ws.Clock.Tick,
		})
		syn.Crew = append(syn.Crew, modern.CrewMemberRecord{
			ID:         fmt.Sprintf("cm_%d_%d", ws.Clock.Tick, idx),
			EntityID:   crewEnt.ID,
			NameEN:     enNames[pick],
			NameRU:     ruNames[pick],
			Role:       p.Role,
			Loyalty:    65,
			Competence: 0.90 + rng.Float64()*0.35,
		})
	case CrewActionBonus:
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if p.BonusLocal > 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.BonusLocal, depth, "crime:crew_bonus"); err != nil {
				return err
			}
		}
		syn.CrewLoyalty = clampFloat(syn.CrewLoyalty+8, 0, 100)
		for i := range syn.Crew {
			syn.Crew[i].Loyalty = clampFloat(syn.Crew[i].Loyalty+8, 0, 100)
		}
	case CrewActionDismiss:
		idx := findCrewMemberIndex(syn.Crew, p.MemberID)
		if idx >= 0 {
			syn.Crew = append(syn.Crew[:idx], syn.Crew[idx+1:]...)
			syn.HeatSuspicion = clampFloat(syn.HeatSuspicion+6, 0, 100)
		}
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn)
}

func findCrewMemberIndex(crew []modern.CrewMemberRecord, id string) int {
	if len(crew) == 0 {
		return -1
	}
	if id == "" {
		return len(crew) - 1
	}
	for i := range crew {
		if crew[i].ID == id {
			return i
		}
	}
	return -1
}

// --- 5. CmdManageSyndicateRacket ---

type manageSyndicateRacketPlan struct {
	ActorID     kernel.EntityID
	RacketID    string
	FrontFirmID kernel.EntityID
	Stop        bool
}

type manageSyndicateRacketHandler struct{ eng *Engine }

func (h *manageSyndicateRacketHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeClassroomBlocked,
			Status: wire.ActionStatusBlocked,
			Detail: "syndicate actions are disabled in classroom mode",
		}
	}
	var p ManageSyndicateRacketPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	rDef, ok := modern.SyndicateRacketByID(p.RacketID)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown racket %q", ErrInvalidCommand, p.RacketID)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if syn.Rank < maxIntSim(modern.SyndRankSoldier, rDef.MinRank) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_racket_requires_soldier"}
	}
	if p.Stop {
		rRef := kernel.NewTextRef("modern.racket."+p.RacketID, nil)
		offRef := textRefPtr("modern.preview.off", nil)
		return ActionPlan{
			CommandType: CmdManageSyndicateRacket,
			GuaranteedDeltas: []PlanDelta{{
				Label:    rRef,
				After:    "Off",
				AfterRef: offRef,
				Delta:    "Off",
				DeltaRef: offRef,
			}},
			Odds:         &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
			InternalData: manageSyndicateRacketPlan{ActorID: actor.ID, RacketID: p.RacketID, FrontFirmID: p.FrontFirmID, Stop: true},
		}, nil
	}

	if rDef.MinEdu > 0 {
		edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		if edu < rDef.MinEdu {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_racket_requires_edu_50"}
		}
	}

	frontID := resolveEligibleRacketFront(state, h.eng.Components, actor.ID, p.FrontFirmID, rDef)
	if frontID == 0 {
		fronts, _, _, _ := countOwnedActiveBusinessFronts(state, h.eng.Components, actor.ID)
		if fronts == 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_racket_requires_owned_firm"}
		}
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_racket_sector_incompatible"}
	}
	rRef := kernel.NewTextRef("modern.racket."+p.RacketID, nil)
	actRef := textRefPtr("modern.preview.active_f", nil)
	return ActionPlan{
		CommandType: CmdManageSyndicateRacket,
		GuaranteedDeltas: []PlanDelta{{
			Label:    rRef,
			After:    "Active",
			AfterRef: actRef,
			Delta:    "Active",
			DeltaRef: actRef,
		}},
		Odds:         &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: manageSyndicateRacketPlan{ActorID: actor.ID, RacketID: p.RacketID, FrontFirmID: frontID, Stop: false},
	}, nil
}

func resolveEligibleRacketFront(state *kernel.WorldState, reg *kernel.ComponentRegistry, actorID, wantID kernel.EntityID, rDef modern.SyndicateRacketDef) kernel.EntityID {
	var ids []kernel.EntityID
	for _, e := range state.Graph.Outgoing(actorID, kernel.RelOwns) {
		if wantID != 0 && e.To != wantID {
			continue
		}
		fEnt := state.Entities.Get(e.To)
		if fEnt == nil || !fEnt.Alive || (fEnt.Kind != kernel.KindBusiness && fEnt.Kind != kernel.KindFirm) {
			continue
		}
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](fEnt, reg, modern.CompFirm)
		if ok && fc.PlayerOwned && rDef.AllowsSector(fc.SectorID) {
			ids = append(ids, fEnt.ID)
		}
	}
	if len(ids) == 0 {
		return 0
	}
	slices.Sort(ids)
	return ids[0]
}

func (h *manageSyndicateRacketHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(manageSyndicateRacketPlan)
	if !ok {
		return fmt.Errorf("%w: invalid manage_syndicate_racket plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	syn := loadSyndicate(actor, ctx.Components)
	if p.Stop {
		for i := range syn.Rackets {
			if syn.Rackets[i].RacketID == p.RacketID && (p.FrontFirmID == 0 || syn.Rackets[i].FrontFirmID == p.FrontFirmID) {
				syn.Rackets[i].Active = false
			}
		}
	} else {
		found := false
		for i := range syn.Rackets {
			if syn.Rackets[i].RacketID == p.RacketID && syn.Rackets[i].FrontFirmID == p.FrontFirmID {
				syn.Rackets[i].Active = true
				syn.Rackets[i].PausedUntilTick = 0
				if syn.Rackets[i].TurfBonusMult <= 0 {
					syn.Rackets[i].TurfBonusMult = 1.0
				}
				found = true
				break
			}
		}
		if !found {
			syn.Rackets = append(syn.Rackets, modern.ActiveRacket{
				RacketID:      p.RacketID,
				FrontFirmID:   p.FrontFirmID,
				StartedTick:   ws.Clock.Tick,
				TurfBonusMult: 1.0,
				Active:        true,
			})
		}
		if fEnt := ws.Entities.Get(p.FrontFirmID); fEnt != nil {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); hasF {
				fc.IsSyndicateFront = true
				_ = kernel.SetComponent(fEnt, ctx.Components, modern.CompFirm, fc)
			}
		}
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn); err != nil {
		return err
	}
	rRef := kernel.NewTextRef("modern.racket."+p.RacketID, nil)
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.syndicate_racket_updated", map[string]kernel.ParamValue{
		"Racket": kernel.RefParam(rRef),
	}), nil)
	return nil
}

// --- 6. CmdBribeOfficial ---

type bribeOfficialPlan struct {
	ActorID       kernel.EntityID
	HHPoolID      kernel.EntityID
	CountryISO3   string
	Currency      kernel.ResourceID
	DepthUSD      kernel.Amount
	Role          string
	RetainerLocal kernel.Amount
	Odds          float64
	Cancel        bool
}

type bribeOfficialHandler struct{ eng *Engine }

func (h *bribeOfficialHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeClassroomBlocked,
			Status: wire.ActionStatusBlocked,
			Detail: "syndicate actions are disabled in classroom mode",
		}
	}
	var p BribeOfficialPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	bDef, ok := modern.BribeRoleByID(p.Role)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown bribe role %q", ErrInvalidCommand, p.Role)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if p.Cancel {
		if !modern.HasActiveBribeRole(syn, p.Role) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_bribe_not_active"}
		}
		roleRef := kernel.NewTextRef("modern.bribe."+p.Role, nil)
		offRef := textRefPtr("modern.preview.canceled_n", nil)
		return ActionPlan{
			CommandType: CmdBribeOfficial,
			GuaranteedDeltas: []PlanDelta{{
				Label: roleRef, After: "Canceled", AfterRef: offRef, Delta: "Canceled", DeltaRef: offRef,
			}},
			Odds:         &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
			InternalData: bribeOfficialPlan{ActorID: actor.ID, Role: p.Role, Cancel: true},
		}, nil
	}

	if syn.Rank < modern.SyndRankSoldier && pc.UnderworldRep < 35 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_bribe_requires_soldier"}
	}
	if modern.HasActiveBribeRole(syn, p.Role) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_bribe_role_already_active"}
	}
	if len(syn.Bribes) >= modern.MaxCorruptOfficials {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_bribe_at_cap"}
	}

	gov := modern.EffectiveCountryGovernance(cc)
	eff := modern.BriberyEfficacyMult(gov.CorruptionIndex)
	arch, _ := modern.SyndicateArchetypeByID(syn.Archetype)
	wageLocal := maxAmountLocal(100_000, city.MedianFormalWage)
	mult := bDef.BaseRetainerWageMult * (2.0 - eff)
	if arch.BribeDiscountMult > 0 && gov.CorruptionIndex < 35 {
		mult *= arch.BribeDiscountMult
	}
	retainerLocal := kernel.Amount(math.Round(float64(wageLocal) * mult))
	if retainerLocal < 50_000 {
		retainerLocal = 50_000
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, retainerLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: retainerLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient cash for bribe retainer",
		}
	}
	odds := modern.ComputeBribeOfficialOdds(modern.BribeOfficialInput{
		BriberyEfficacyMult: eff,
		Innate:              pc.Innate,
		RetainerRatio:       float64(retainerLocal) / float64(wageLocal),
		CaseActive:          syn.Investigation.CaseStage != "" && syn.Investigation.CaseStage != modern.CaseStageNone,
	})
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	after := maxAmountLocal(0, bal-retainerLocal)
	return ActionPlan{
		CommandType: CmdBribeOfficial,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.bribe_retainer", nil),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(after, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(retainerLocal, cc.Currency),
		}},
		Odds: toWireOdds(h.eng, odds),
		InternalData: bribeOfficialPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, CountryISO3: cc.ISO3,
			Currency: cc.Currency, DepthUSD: city.MonthlyDepthUSD, Role: p.Role,
			RetainerLocal: retainerLocal, Odds: odds.FinalOdds,
		},
	}, nil
}

func (h *bribeOfficialHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(bribeOfficialPlan)
	if !ok {
		return fmt.Errorf("%w: invalid bribe_official plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	syn := loadSyndicate(actor, ctx.Components)
	if p.Cancel {
		kept := make([]modern.BribeHook, 0, len(syn.Bribes))
		for _, b := range syn.Bribes {
			if b.Role != p.Role {
				kept = append(kept, b)
			}
		}
		syn.Bribes = kept
		for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelCorruptOfficial) {
			if slices.Contains(e.Tags, "role:"+p.Role) {
				ws.Graph.Remove(e.ID)
			}
		}
		return kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn)
	}

	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.RetainerLocal > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.RetainerLocal, depth, "crime:bribe_initial"); err != nil {
			return err
		}
	}
	if kernel.SplitRNG(ws.Seed, "bribe_"+p.Role, actor.ID, ws.Clock.Tick).Float64() < p.Odds {
		var offID kernel.EntityID
		if modern.CountCorruptOfficials(ws, actor.ID) < modern.MaxCorruptOfficials && modern.CountNonFamilyLivingContacts(ws, actor.ID) < modern.MaxNonFamilyLivingContacts {
			apPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
			enSurs := []string{"Vance", "Gallo", "Volkov", "Kovac", "Moreau", "Sato"}
			ruSurs := []string{"Вэнс", "Галло", "Волков", "Ковач", "Моро", "Сато"}
			rngO := kernel.SplitRNG(ws.Seed, "bribe_npc_"+p.Role, actor.ID, ws.Clock.Tick)
			pick := rngO.IntN(len(enSurs))
			offEN := "Official " + enSurs[pick]
			offRU := "Чиновник " + ruSurs[pick]
			offEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindPerson,
				DefID:     "modern:person:corrupt_official",
				Alive:     true,
				CreatedAt: ws.Clock.Tick,
				NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
					"en": kernel.StrParam(offEN),
					"ru": kernel.StrParam(offRU),
				}),
			})
			_ = kernel.SetComponent(offEnt, ctx.Components, modern.CompPerson, modern.PersonComponent{
				FullNameEN:            offEN,
				FullNameRU:            offRU,
				AgeYears:              44,
				ResidenceCountryID:    apPC.ResidenceCountryID,
				ResidenceCityID:       apPC.ResidenceCityID,
				TaxResidencyCountryID: apPC.ResidenceCountryID,
			})
			ws.Graph.Add(kernel.Relation{
				From:      actor.ID,
				To:        offEnt.ID,
				Kind:      kernel.RelCorruptOfficial,
				Strength:  62,
				Tags:      []string{"role:" + p.Role, "bribed"},
				CreatedAt: ws.Clock.Tick,
				Meta: map[string]float64{
					modern.MetaInfluence:      0.70,
					modern.MetaLastActionTick: float64(ws.Clock.Tick),
				},
			})
			offID = offEnt.ID
		}
		syn.Bribes = append(syn.Bribes, modern.BribeHook{
			Role:            p.Role,
			OfficialID:      offID,
			CountryISO3:     p.CountryISO3,
			Currency:        p.Currency,
			MonthlyRetainer: p.RetainerLocal,
			EstablishedTick: ws.Clock.Tick,
		})
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn); err != nil {
			return err
		}
		roleRef := kernel.NewTextRef("modern.bribe."+p.Role, nil)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.bribe_established", map[string]kernel.ParamValue{
			"Role": kernel.RefParam(roleRef),
		}), nil)
	}
	return nil
}

// --- 7. CmdSyndicateBuyoutClean ---

type syndicateBuyoutPlan struct {
	ActorID        kernel.EntityID
	HHPoolID       kernel.EntityID
	Currency       kernel.ResourceID
	DepthUSD       kernel.Amount
	SeveranceLocal kernel.Amount
}

type syndicateBuyoutCleanHandler struct{ eng *Engine }

func (h *syndicateBuyoutCleanHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeClassroomBlocked,
			Status: wire.ActionStatusBlocked,
			Detail: "syndicate actions are disabled in classroom mode",
		}
	}
	if len(payload) > 0 {
		var tmp SyndicateBuyoutCleanPayload
		if err := json.Unmarshal(payload, &tmp); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if syn.Rank < modern.SyndRankCapo {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_buyout_requires_capo"}
	}
	if (syn.Investigation.CaseStage != "" && syn.Investigation.CaseStage != modern.CaseStageNone) || syn.Investigation.WiretapEvidence >= 30 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "syndicate_buyout_requires_clean_case"}
	}
	if pc.DirtyProceedsUSD > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "syndicate_buyout_requires_zero_dirty"}
	}
	wageLocal := maxAmountLocal(100_000, city.MedianFormalWage)
	var sevLocal kernel.Amount
	switch syn.Rank {
	case modern.SyndRankCapo:
		sevLocal = wageLocal * 12
	case modern.SyndRankUnderboss:
		sevLocal = wageLocal * 20
	case modern.SyndRankBoss:
		if syn.CrewLoyalty < 75 {
			sevLocal = wageLocal * 10
		}
	}
	if sevLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, sevLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: sevLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient cash for buyout severance",
		}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	after := maxAmountLocal(0, bal-sevLocal)
	noneRef := textRefPtr("modern.preview.clean_exit", nil)
	return ActionPlan{
		CommandType: CmdSyndicateBuyoutClean,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(after, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(sevLocal, cc.Currency),
			},
			{
				Label:    kernel.NewTextRef("modern.delta.syndicate_rank", nil),
				After:    "Clean Exit",
				AfterRef: noneRef,
				Delta:    "Clean Exit",
				DeltaRef: noneRef,
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: syndicateBuyoutPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			DepthUSD: city.MonthlyDepthUSD, SeveranceLocal: sevLocal,
		},
	}, nil
}

func (h *syndicateBuyoutCleanHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(syndicateBuyoutPlan)
	if !ok {
		return fmt.Errorf("%w: invalid syndicate_buyout_clean plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.SeveranceLocal > 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.SeveranceLocal, depth, "crime:syndicate_buyout"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	syn := loadSyndicate(actor, ctx.Components)
	wasBoss := syn.Rank == modern.SyndRankBoss
	syn.Archetype = ""
	syn.Rank = modern.SyndRankNone
	syn.IsIndependentCrew = false
	syn.MonthsInRank = 0
	syn.Rackets = nil
	syn.Crew = nil
	syn.Bribes = nil
	syn.Investigation.LegacyTailUntilTick = ws.Clock.Tick + 24
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn); err != nil {
		return err
	}
	for _, fid := range ownedFirmIDs(ws, ctx.Components, actor.ID) {
		fEnt := ws.Entities.Get(fid)
		if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF && fc.TaintedProceedsUSD == 0 && fc.IsSyndicateFront {
			fc.IsSyndicateFront = false
			_ = kernel.SetComponent(fEnt, ctx.Components, modern.CompFirm, fc)
		}
	}
	chronKey := "modern.chron.syndicate_buyout_done"
	if wasBoss && p.SeveranceLocal == 0 {
		chronKey = "modern.chron.syndicate_retired"
	}
	ctx.RecordChronicle("legal", kernel.NewTextRef(chronKey, nil), nil)
	return nil
}

// --- 8. CmdAcceptWitnessProtection ---

type witnessProtectionPlan struct {
	ActorID       kernel.EntityID
	CountryID     kernel.EntityID
	SafeCityID    kernel.EntityID
	SafeCityName  string
	TreasuryID    kernel.EntityID
	Currency      kernel.ResourceID
	IncludeFamily bool
}

type acceptWitnessProtectionHandler struct{ eng *Engine }

func (h *acceptWitnessProtectionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeClassroomBlocked,
			Status: wire.ActionStatusBlocked,
			Detail: "syndicate actions are disabled in classroom mode",
		}
	}
	var p AcceptWitnessProtectionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if !syn.MarkedTraitor || syn.InWitnessProtection {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "witsec_requires_cooperation"}
	}
	safeCityID, safeCountryID, safeCityName := h.eng.pickWitnessSafeCity(state, pc.ResidenceCountryID, pc.ResidenceCityID, p.SafeCityID)
	if safeCityID == 0 {
		safeCityID = pc.ResidenceCityID
		safeCountryID = pc.ResidenceCountryID
	}
	var curCityName string
	if ci := state.Entities.Get(pc.ResidenceCityID); ci != nil {
		curCityName = h.eng.RenderTextRef("en", ci.NameRef)
	}
	return ActionPlan{
		CommandType: CmdAcceptWitnessProtection,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.city", nil),
			Before: curCityName,
			After:  safeCityName,
			Delta:  safeCityName,
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: witnessProtectionPlan{
			ActorID: actor.ID, CountryID: safeCountryID, SafeCityID: safeCityID,
			SafeCityName: safeCityName, TreasuryID: cc.TreasuryID, Currency: cc.Currency, IncludeFamily: p.IncludeFamily,
		},
	}, nil
}

func (e *Engine) pickWitnessSafeCity(ws *kernel.WorldState, countryID, originCityID, wantCityID kernel.EntityID) (kernel.EntityID, kernel.EntityID, string) {
	if ws == nil {
		return 0, 0, "Safe Haven"
	}
	if wantCityID != 0 && wantCityID != originCityID {
		if ce := ws.Entities.Get(wantCityID); ce != nil && ce.Alive && ce.Kind == kernel.KindCity {
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ce, e.Components, modern.CompCity); ok {
				return ce.ID, ci.CountryID, e.RenderTextRef("en", ce.NameRef)
			}
		}
	}
	var domestic, foreign []kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if cid == originCityID {
			continue
		}
		ce := ws.Entities.Get(cid)
		if ce == nil || !ce.Alive {
			continue
		}
		ci, ok, _ := kernel.GetComponent[modern.CityComponent](ce, e.Components, modern.CompCity)
		if !ok {
			continue
		}
		if ci.CountryID == countryID {
			domestic = append(domestic, cid)
		} else {
			foreign = append(foreign, cid)
		}
	}
	slices.Sort(domestic)
	slices.Sort(foreign)
	pickID := originCityID
	if len(domestic) > 0 {
		pickID = domestic[0]
	} else if len(foreign) > 0 {
		pickID = foreign[0]
	}
	ce := ws.Entities.Get(pickID)
	if ce == nil {
		return 0, 0, "Safe Haven"
	}
	ci, _, _ := kernel.GetComponent[modern.CityComponent](ce, e.Components, modern.CompCity)
	name := e.RenderTextRef("en", ce.NameRef)
	if name == "" {
		name = fmt.Sprintf("City-%d", ce.ID)
	}
	return ce.ID, ci.CountryID, name
}

func (h *acceptWitnessProtectionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(witnessProtectionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid accept_witness_protection plan", ErrInvalidCommand)
	}
	return h.eng.executeWitnessProtectionTransfer(ctx, p)
}

func (e *Engine) executeWitnessProtectionTransfer(ctx *kernel.TickContext, p witnessProtectionPlan) error {
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return nil
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	syn := loadSyndicate(actor, ctx.Components)
	originCityID := pc.ResidenceCityID
	originCountryID := pc.ResidenceCountryID
	var origHHPool kernel.EntityID
	origCcy := p.Currency
	if cEnt := ws.Entities.Get(originCountryID); cEnt != nil {
		if origCC, okOC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okOC {
			origHHPool = origCC.HouseholdPoolID
			if origCC.Currency != "" {
				origCcy = origCC.Currency
			}
		}
	}
	var depth kernel.Amount = 1_000_000_000
	if ciEnt := ws.Entities.Get(originCityID); ciEnt != nil {
		if ciC, okCI, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); okCI && ciC.MonthlyDepthUSD > 0 {
			depth = ciC.MonthlyDepthUSD
		}
	}

	// 1. Forfeit dirty proceeds & liquidate tainted fronts at 65% distress valuation.
	fx := ws.Ledger.FXRates[p.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	if pc.DirtyProceedsUSD > 0 && p.TreasuryID != 0 {
		dirtyLocal := modern.USDToLocalRounded(pc.DirtyProceedsUSD, fx)
		bal := ws.Ledger.Balance(actor.ID, p.Currency)
		forfeit := minAmt(bal, dirtyLocal)
		if forfeit > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, p.TreasuryID, p.Currency, forfeit, "legal:rico_forfeiture", false)
		}
	}
	pc.DirtyProceedsUSD = 0

	for _, fid := range ownedFirmIDs(ws, ctx.Components, actor.ID) {
		fEnt := ws.Entities.Get(fid)
		fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
		if !hasF || (!fc.IsSyndicateFront && fc.TaintedProceedsUSD <= 0 && !modern.IsFirmSyndicateFrontBound(syn, fid)) {
			continue
		}
		bizCash := ws.Ledger.Balance(fid, fc.Currency)
		if bizCash > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, fid, e.CapPoolID, fc.Currency, bizCash, "crime:witsec_front_sweep", false)
		}
		valBase := maxAmountLocal(fc.SeedCapital, bizCash)
		if fc.MonthlyRevenue*12 > valBase {
			valBase = fc.MonthlyRevenue * 12
		}
		distress := (valBase * 65) / 100
		if distress > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, e.CapPoolID, actor.ID, fc.Currency, distress, "crime:witsec_front_liquidation", true)
		}
		fEnt.Alive = false
		for _, rid := range slices.Clone(ws.Graph.FindBetween(actor.ID, fid, kernel.RelOwns)) {
			ws.Graph.Remove(rid)
		}
	}

	// 2. Relocate actor (and consenting family) under new alias cleanly, closing leases, demoting origin homes, and severing incompatible jobs.
	if p.SafeCityID != 0 && p.SafeCityID != originCityID {
		targetCountryID := p.CountryID
		if targetCountryID == 0 {
			targetCountryID = pc.ResidenceCountryID
		}
		pc.ResidenceCityID = p.SafeCityID
		pc.SettledMonthsInCity = 0
		if p.CountryID != 0 {
			pc.ResidenceCountryID = p.CountryID
			pc.TaxResidencyCountryID = p.CountryID
		}
		for _, le := range slices.Clone(ws.Graph.Outgoing(actor.ID, kernel.RelLocatedIn)) {
			ws.Graph.Remove(le.ID)
		}
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: p.SafeCityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})

		oldLeaseID := pc.PrimaryLeaseContractID
		leaseRefund := -pc.LeaseDepositHeld
		cleanupActorCityRelocationHousingAndJob(ws, ctx.Components, e, actor, &pc, p.SafeCityID, targetCountryID, oldLeaseID, leaseRefund, origHHPool, origCcy, depth)

		if p.IncludeFamily {
			for _, k := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelChild} {
				for _, edge := range slices.Clone(ws.Graph.Outgoing(actor.ID, k)) {
					fEnt := ws.Entities.Get(edge.To)
					if fEnt == nil || !fEnt.Alive {
						continue
					}
					if fpc, hasFPC, _ := kernel.GetComponent[modern.PersonComponent](fEnt, ctx.Components, modern.CompPerson); hasFPC {
						if k == kernel.RelChild && fpc.AgeYears >= 18 {
							continue
						}
						fpc.ResidenceCityID = p.SafeCityID
						if p.CountryID != 0 {
							fpc.ResidenceCountryID = p.CountryID
							fpc.TaxResidencyCountryID = p.CountryID
						}
						_ = kernel.SetComponent(fEnt, ctx.Components, modern.CompPerson, fpc)
						for _, fle := range slices.Clone(ws.Graph.Outgoing(fEnt.ID, kernel.RelLocatedIn)) {
							ws.Graph.Remove(fle.ID)
						}
						ws.Graph.Add(kernel.Relation{From: fEnt.ID, To: p.SafeCityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
					}
				}
			}
		}
	}

	// 3. Issue alias, append IdentityHistory, reset reputation/heat/racket, sever prior underworld & non-family friend edges.
	aliasEN := "Alex Mercer"
	aliasRU := "Алексей Мерсер"
	if pc.GenderIdentity == modern.GenderWoman {
		aliasEN = "Claire Mercer"
		aliasRU = "Елена Мерсер"
	}
	if len(pc.IdentityHistory) == 0 {
		pc.IdentityHistory = append(pc.IdentityHistory, modern.IdentityChangeRecord{
			Tick:           0,
			FullNameEN:     pc.FullNameEN,
			FullNameRU:     pc.FullNameRU,
			PatronymicRU:   pc.PatronymicRU,
			GenderIdentity: pc.GenderIdentity,
		})
	}
	pc.FullNameEN = aliasEN
	pc.FullNameRU = aliasRU
	pc.PatronymicRU = ""
	pc.IdentityHistory = append(pc.IdentityHistory, modern.IdentityChangeRecord{
		Tick:           ws.Clock.Tick,
		FullNameEN:     pc.FullNameEN,
		FullNameRU:     pc.FullNameRU,
		PatronymicRU:   "",
		GenderIdentity: pc.GenderIdentity,
	})
	actor.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam(aliasEN),
		"ru": kernel.StrParam(aliasRU),
	})
	pc.UnderworldRep = 0
	pc.IllicitHeat = 0
	pc.RacketActive = false
	pc.RacketCityID = 0
	actor.BaseStats["core:stat:reputation"] = 0

	for _, kind := range []string{kernel.RelSyndicateContact, kernel.RelFixer, kernel.RelCorruptOfficial, kernel.RelFriend, kernel.RelAcquaintance} {
		for _, re := range slices.Clone(ws.Graph.Outgoing(actor.ID, kind)) {
			ws.Graph.Remove(re.ID)
		}
	}

	syn.Archetype = ""
	syn.Rank = modern.SyndRankNone
	syn.IsIndependentCrew = false
	syn.Rackets = nil
	syn.Crew = nil
	syn.Bribes = nil
	syn.InWitnessProtection = true
	syn.ProtocolBroken = false
	syn.WitnessOriginCityID = originCityID
	syn.WitnessStipendUntil = ws.Clock.Tick + 18
	syn.Investigation = modern.InvestigationState{}

	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn); err != nil {
		return err
	}
	cityParam := kernel.StrParam(p.SafeCityName)
	if p.SafeCityID != 0 {
		cityParam = kernel.EntityParam(p.SafeCityID)
	}
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.witness_protection_active", map[string]kernel.ParamValue{
		"Alias": kernel.RefParam(actor.NameRef),
		"City":  cityParam,
	}), nil)
	return nil
}

func ownedFirmIDs(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID) []kernel.EntityID {
	var ids []kernel.EntityID
	if ws == nil || ws.Graph == nil || actorID == 0 {
		return nil
	}
	for _, e := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		ent := ws.Entities.Get(e.To)
		if ent != nil && ent.Alive && (ent.Kind == kernel.KindBusiness || ent.Kind == kernel.KindFirm) {
			if _, ok, _ := kernel.GetComponent[modern.FirmComponent](ent, reg, modern.CompFirm); ok {
				ids = append(ids, ent.ID)
			}
		}
	}
	slices.Sort(ids)
	return ids
}
