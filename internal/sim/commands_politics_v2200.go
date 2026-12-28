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

// Canonical v2.20.0 Wave K Grand Political & Statecraft Overhaul two-phase commands (J1-J4).
const (
	CmdContestPrimary                  = "contest_primary"
	CmdFoundPoliticalParty             = "found_political_party"
	CmdSetPartyPlatform                = "set_party_platform"
	CmdRecruitPartyCandidate           = "recruit_party_candidate"
	CmdDraftLegislation                = "draft_legislation"
	CmdNegotiateAmendment              = "negotiate_amendment"
	CmdVetoLegislation                 = "veto_legislation"
	CmdSetNationalBudget               = "set_national_budget"
	CmdCastElectionVote                = "cast_election_vote"
	CmdPublishPoliticalMemoir          = "publish_political_memoir"
	CmdEstablishPresidentialFoundation = "establish_presidential_foundation"
	CmdAcceptEnvoyMission              = "accept_envoy_mission"
)

type commandBinding struct {
	name    string
	handler CommandHandler
}

func (e *Engine) registerCommandBindings(bindings []commandBinding) {
	for _, b := range bindings {
		e.RegisterCommand(b.name, b.handler)
	}
}

func (e *Engine) registerPoliticsV2200Commands() {
	e.registerCommandBindings([]commandBinding{
		{CmdContestPrimary, &contestPrimaryHandler{eng: e}},
		{CmdFoundPoliticalParty, &foundPoliticalPartyHandler{eng: e}},
		{CmdSetPartyPlatform, &setPartyPlatformHandler{eng: e}},
		{CmdRecruitPartyCandidate, &recruitPartyCandidateHandler{eng: e}},
		{CmdDraftLegislation, &draftLegislationHandler{eng: e}},
		{CmdNegotiateAmendment, &negotiateAmendmentHandler{eng: e}},
		{CmdVetoLegislation, &vetoLegislationHandler{eng: e}},
		{CmdSetNationalBudget, &setNationalBudgetHandler{eng: e}},
		{CmdCastElectionVote, &castElectionVoteHandler{eng: e}},
		{CmdPublishPoliticalMemoir, &publishPoliticalMemoirHandler{eng: e}},
		{CmdEstablishPresidentialFoundation, &establishPresidentialFoundationHandler{eng: e}},
		{CmdAcceptEnvoyMission, &acceptEnvoyMissionHandler{eng: e}},
	})
}

func ensureCountryPartiesHydrated(ws *kernel.WorldState, cc *modern.CountryComponent) bool {
	if cc == nil || len(cc.Parties) > 0 {
		return false
	}
	prof := modern.EffectiveCountryCivic(*cc)
	cc.Parties = modern.SeedCountryParties(cc.ISO3, prof.CivicTrack, prof.SemiConstMonarchy, ws.Seed)
	return true
}

func spawnPoliticalRivalNPCs(ws *kernel.WorldState, comps *kernel.ComponentRegistry, cid, cityID kernel.EntityID, cc *modern.CountryComponent, tag string, count int) []kernel.EntityID {
	if ws == nil || comps == nil || cc == nil || count <= 0 {
		return nil
	}
	var rivals []kernel.EntityID
	// Reuse existing alive party leaders first so rivals are authentic persistent KindPerson entities.
	for _, p := range cc.Parties {
		if p.Banned || p.LeaderID == 0 || p.LeaderID == ws.ActiveActorID {
			continue
		}
		if ent := ws.Entities.Get(p.LeaderID); ent != nil && ent.Alive {
			rivals = append(rivals, p.LeaderID)
			if len(rivals) >= count {
				return rivals
			}
		}
	}
	for i := len(rivals); i < count; i++ {
		rng := kernel.SplitRNG(ws.Seed, "civic_rival:"+tag, cid, ws.Clock.Tick+kernel.Tick(i+1))
		npc := ws.Entities.Add(kernel.Entity{
			Kind:    kernel.KindPerson,
			DefID:   fmt.Sprintf("modern:person:rival:%s:%d", strings.ToLower(cc.ISO3), i+1),
			NameRef: kernel.NewTextRef("modern.npc.civic_rival", map[string]kernel.ParamValue{"Num": kernel.IntParam(int64(i + 1))}),
			Alive:   true,
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":     78,
				"core:stat:stress":     25,
				"core:stat:education":  80,
				"core:stat:reputation": 55 + float64(rng.IntN(25)),
			},
		})
		_ = kernel.SetComponent(npc, comps, modern.CompPerson, modern.PersonComponent{
			AgeYears:             34 + rng.IntN(26),
			CitizenshipCountryID: cid,
			CitizenshipISO3s:     []string{cc.ISO3},
			ResidenceCountryID:   cid,
			ResidenceCityID:      cityID,
			LegalStatus:          modern.LegalStatusClean,
			Innate:               modern.InnateAttributes{Charisma: 11 + rng.IntN(6), Intellect: 11 + rng.IntN(5)},
		})
		rivals = append(rivals, npc.ID)
	}
	return rivals
}

// -----------------------------------------------------------------------------
// 1. CmdContestPrimary (J1: Internal Party Primary / Endorsement Contest)
// -----------------------------------------------------------------------------

type ContestPrimaryPayload struct {
	PartyID    string `json:"party_id"`
	TargetRole string `json:"target_role,omitempty"`
	TargetRung int    `json:"target_rung,omitempty"`
}

type contestPrimaryPlan struct {
	ActorID    kernel.EntityID
	CountryID  kernel.EntityID
	CityID     kernel.EntityID
	TreasuryID kernel.EntityID
	Currency   kernel.ResourceID
	DepthUSD   kernel.Amount
	PartyID    string
	PartyTier  string
	TargetRole string
	TargetRung int
	FeeLocal   kernel.Amount
	FinalOdds  float64
}

type contestPrimaryHandler struct{ eng *Engine }

func (h *contestPrimaryHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ContestPrimaryPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	prof := modern.EffectiveCountryCivic(cc)
	parties := cc.Parties
	if len(parties) == 0 {
		parties = modern.SeedCountryParties(cc.ISO3, prof.CivicTrack, prof.SemiConstMonarchy, state.Seed)
	}
	var chosen *modern.PartyState
	for i := range parties {
		if !parties[i].Banned && (p.PartyID == "" || parties[i].ID == p.PartyID) {
			chosen = &parties[i]
			break
		}
	}
	if chosen == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_party_not_found_or_banned"}
	}
	targetRung := p.TargetRung
	targetRole := strings.ToLower(strings.TrimSpace(p.TargetRole))
	if targetRole != "" {
		targetRung = modern.RoleToRung(targetRole, targetRung)
	}
	if targetRung < 1 || targetRung > 5 {
		targetRung = 1
	}
	if targetRole == "" {
		targetRole = modern.DefaultRoleForRung(prof.CivicTrack, targetRung)
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if err := checkCivicRoleEligibility(pc, syn, pc.ResidenceCountryID, cc, targetRole, targetRung); err != nil {
		return ActionPlan{}, err
	}
	// V32-SIM-04: Enforce 12-month primary cooldown and block duplicate primary runs for an already-won nomination.
	if pc.CivicOffice != nil {
		if pc.CivicOffice.PrimaryWon && pc.CivicOffice.PrimaryPartyID == chosen.ID && pc.CivicOffice.PrimaryTargetRole == targetRole {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "civic_primary_already_won"}
		}
		if pc.CivicOffice.LastPrimaryTick > 0 && state.Clock.Tick < pc.CivicOffice.LastPrimaryTick+12 {
			rem := int((pc.CivicOffice.LastPrimaryTick + 12) - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "civic_primary_cooldown"}
		}
	}

	wage := scaledCivicWage(state, city, cc)
	fee := kernel.Amount(math.Round(float64(wage) * 0.25))
	if fee < 15_000 {
		fee = 15_000
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, fee) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: fee, RequiredCcy: cc.Currency, Detail: "insufficient cash for primary contest"}
	}
	nomPath := modern.NominationMajor
	if chosen.Tier == modern.PartyTierMinor || chosen.Tier == modern.PartyTierOpposition {
		nomPath = modern.NominationMinor
	}
	hasPolicy, _, _ := actorCivicQualifications(state, h.eng.Components, actor.ID, pc)
	app := 50.0
	if pc.CivicOffice != nil && pc.CivicOffice.ApprovalRating > 0 {
		app = pc.CivicOffice.ApprovalRating
	}
	oddsRes := modern.ComputePrimaryContestOdds(float64(pc.Innate.Charisma), actor.BaseStats["core:stat:reputation"], app, hasPolicy, nomPath, 2)
	if chosen.FoundedByActor || chosen.LeaderID == actor.ID {
		oddsRes.FinalOdds = clampFloat(oddsRes.FinalOdds+0.25, 0.20, 0.96)
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)

	return ActionPlan{
		CommandType: CmdContestPrimary,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-fee, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(fee, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			Deterministic: false,
			BaseRate:      oddsRes.BaseRate,
			FinalOdds:     oddsRes.FinalOdds,
			Factors:       toWireOdds(h.eng, oddsRes).Factors,
		},
		InternalData: contestPrimaryPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, CityID: pc.ResidenceCityID,
			TreasuryID: cc.TreasuryID, Currency: cc.Currency, DepthUSD: city.MonthlyDepthUSD,
			PartyID: chosen.ID, PartyTier: nomPath, TargetRole: targetRole, TargetRung: targetRung,
			FeeLocal: fee, FinalOdds: oddsRes.FinalOdds,
		},
	}, nil
}

func (h *contestPrimaryHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(contestPrimaryPlan)
	if !ok {
		return fmt.Errorf("%w: invalid contest_primary plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FeeLocal, maxAmountLocal(p.DepthUSD, 1_000_000_000), "politics:primary_filing"); err != nil {
		return err
	}
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	ensureCountryPartiesHydrated(ws, &cc)
	rivals := spawnPoliticalRivalNPCs(ws, ctx.Components, p.CountryID, p.CityID, &cc, "primary:"+p.PartyID, 2)
	_ = kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc)

	co := pc.CivicOffice
	if co == nil {
		co = &modern.CivicOfficeState{CountryID: p.CountryID, CountryISO3: cc.ISO3, CityID: p.CityID, Currency: p.Currency}
	}
	co.CampaignRivalIDs = rivals
	co.PartyID = p.PartyID
	co.NominationPath = p.PartyTier
	co.LastPrimaryTick = ws.Clock.Tick
	rng := kernel.SplitRNG(ws.Seed, "contest_primary:"+p.PartyID, p.ActorID, ws.Clock.Tick)
	if rng.Float64() < p.FinalOdds {
		co.PrimaryWon = true
		co.PrimaryPartyID = p.PartyID
		co.PrimaryTargetRole = p.TargetRole
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3.0, 0, 100)
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_primary_won", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(p.CountryID),
		}), nil)
	} else {
		co.PrimaryWon = false
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_primary_lost", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(p.CountryID),
		}), nil)
	}
	pc.CivicOffice = co
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// -----------------------------------------------------------------------------
// 2. CmdFoundPoliticalParty (J1)
// -----------------------------------------------------------------------------

type FoundPoliticalPartyPayload struct {
	Name              string        `json:"name"`
	EconAxis          float64       `json:"econ_axis"`
	InstAxis          float64       `json:"inst_axis"`
	SeedTreasuryLocal kernel.Amount `json:"seed_treasury_local,omitempty"`
}

type foundPartyPlan struct {
	ActorID      kernel.EntityID
	CountryID    kernel.EntityID
	TreasuryID   kernel.EntityID
	HouseholdID  kernel.EntityID
	Currency     kernel.ResourceID
	DepthUSD     kernel.Amount
	Name         string
	EconAxis     float64
	InstAxis     float64
	FilingFee    kernel.Amount
	SeedTreasury kernel.Amount
}

type foundPoliticalPartyHandler struct{ eng *Engine }

func (h *foundPoliticalPartyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p FoundPoliticalPartyPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	prof := modern.EffectiveCountryCivic(cc)
	if prof.CivicTrack == modern.CivicTrackOPB || (prof.CivicTrack == modern.CivicTrackMJA && !prof.SemiConstMonarchy) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_party_founding_banned_in_regime"}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if err := checkCivicRoleEligibility(pc, syn, pc.ResidenceCountryID, cc, modern.OfficeRoleCouncilor, 1); err != nil {
		return ActionPlan{}, err
	}
	rep := actor.BaseStats["core:stat:reputation"]
	hasPriorOffice := pc.CivicOffice != nil && (pc.CivicOffice.Rung >= 1 || pc.CivicOffice.PeakRung >= 1)
	if rep < 45 && !hasPriorOffice {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.civic_standing", PrereqTextEN: "Rep 45+ / Office", Detail: "civic_found_party_requires_standing"}
	}
	for _, existing := range cc.Parties {
		if existing.FoundedByActor {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_already_founded_party"}
		}
	}
	if len(cc.Parties) >= 8 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_party_limit_reached"}
	}
	name := strings.TrimSpace(p.Name)
	if name == "" {
		name = "Civic Renewal Movement"
	}
	if len([]rune(name)) > 48 {
		name = string([]rune(name)[:48])
	}
	wage := scaledCivicWage(state, city, cc)
	filingFee := wage * 2
	if filingFee < 100_000 {
		filingFee = 100_000
	}
	seedT := maxAmountLocal(p.SeedTreasuryLocal, 0)
	totalCost := filingFee + seedT
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, totalCost) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: totalCost, RequiredCcy: cc.Currency, Detail: "insufficient cash to found political party"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdFoundPoliticalParty,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-totalCost, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(totalCost, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: foundPartyPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, TreasuryID: cc.TreasuryID,
			HouseholdID: cc.HouseholdPoolID, Currency: cc.Currency, DepthUSD: city.MonthlyDepthUSD,
			Name: name, EconAxis: clampFloat(p.EconAxis, -1.0, 1.0), InstAxis: clampFloat(p.InstAxis, -1.0, 1.0),
			FilingFee: filingFee, SeedTreasury: seedT,
		},
	}, nil
}

func (h *foundPoliticalPartyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(foundPartyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid found_political_party plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := maxAmountLocal(p.DepthUSD, 1_000_000_000)
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FilingFee, depth, "politics:party_registration"); err != nil {
		return err
	}
	if p.SeedTreasury > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdID, p.Currency, p.Currency, p.SeedTreasury, depth, "politics:party_treasury_seed"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	ensureCountryPartiesHydrated(ws, &cc)

	partyID := fmt.Sprintf("%s_player_%d", strings.ToLower(cc.ISO3), ws.Clock.Tick)
	newParty := modern.PartyState{
		ID:              partyID,
		DefID:           "party_player_founded",
		NameRef:         kernel.NewTextRef("modern.party.player_founded", nil),
		CustomName:      p.Name,
		EconAxis:        p.EconAxis,
		InstAxis:        p.InstAxis,
		SeatShareBps:    0,
		ApprovalPct:     clampFloat(14.0+actor.BaseStats["core:stat:reputation"]*0.18, 12, 42),
		TreasuryBalance: p.SeedTreasury,
		LeaderID:        p.ActorID,
		Tier:            modern.PartyTierPlayer,
		FoundedByActor:  true,
	}
	cc.Parties = append(cc.Parties, newParty)
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}

	co := pc.CivicOffice
	if co == nil {
		co = &modern.CivicOfficeState{CountryID: p.CountryID, CountryISO3: cc.ISO3, CityID: pc.ResidenceCityID, Currency: p.Currency}
	}
	co.PartyID = partyID
	co.PrimaryPartyID = partyID
	co.PrimaryWon = true
	co.NominationPath = modern.NominationMinor
	pc.CivicOffice = co
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4.0, 0, 100)
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID:       fmt.Sprintf("civic_party_%d", ws.Clock.Tick),
		Kind:     modern.AnchorKindCareer,
		Tick:     ws.Clock.Tick,
		CityID:   pc.ResidenceCityID,
		AgeYears: pc.AgeYears,
		Weight:   3,
		Caption:  p.Name,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_party_founded", map[string]kernel.ParamValue{
		"Party":   kernel.StrParam(p.Name),
		"Country": kernel.EntityParam(p.CountryID),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 3. CmdSetPartyPlatform (J1)
// -----------------------------------------------------------------------------

type SetPartyPlatformPayload struct {
	PartyID  string  `json:"party_id,omitempty"`
	EconAxis float64 `json:"econ_axis"`
	InstAxis float64 `json:"inst_axis"`
}

type setPartyPlatformPlan struct {
	ActorID   kernel.EntityID
	CountryID kernel.EntityID
	PartyID   string
	EconAxis  float64
	InstAxis  float64
}

type setPartyPlatformHandler struct{ eng *Engine }

func (h *setPartyPlatformHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetPartyPlatformPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	var target *modern.PartyState
	for i := range cc.Parties {
		pt := &cc.Parties[i]
		if (p.PartyID == "" && (pt.LeaderID == actor.ID || pt.FoundedByActor)) ||
			(p.PartyID != "" && pt.ID == p.PartyID && (pt.LeaderID == actor.ID || pt.FoundedByActor)) {
			target = pt
			break
		}
	}
	if target == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_not_party_leader"}
	}
	econ := clampFloat(p.EconAxis, -1.0, 1.0)
	inst := clampFloat(p.InstAxis, -1.0, 1.0)
	return ActionPlan{
		CommandType: CmdSetPartyPlatform,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.party_platform", nil),
				Before: fmt.Sprintf("E:%+.2f I:%+.2f", target.EconAxis, target.InstAxis),
				After:  fmt.Sprintf("E:%+.2f I:%+.2f", econ, inst),
				Delta:  "Updated",
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: setPartyPlatformPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, PartyID: target.ID,
			EconAxis: econ, InstAxis: inst,
		},
	}, nil
}

func (h *setPartyPlatformHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setPartyPlatformPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_party_platform plan", ErrInvalidCommand)
	}
	ws := ctx.State
	cEnt := ws.Entities.Get(p.CountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	for i := range cc.Parties {
		if cc.Parties[i].ID == p.PartyID {
			cc.Parties[i].EconAxis = p.EconAxis
			cc.Parties[i].InstAxis = p.InstAxis
			break
		}
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_party_platform_updated", nil), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 4. CmdRecruitPartyCandidate (J1: Recruit real KindPerson NPC candidates)
// -----------------------------------------------------------------------------

type RecruitPartyCandidatePayload struct {
	PartyID string `json:"party_id,omitempty"`
}

type recruitCandidatePlan struct {
	ActorID     kernel.EntityID
	CountryID   kernel.EntityID
	CityID      kernel.EntityID
	HouseholdID kernel.EntityID
	Currency    kernel.ResourceID
	DepthUSD    kernel.Amount
	PartyID     string
	Stipend     kernel.Amount
}

type recruitPartyCandidateHandler struct{ eng *Engine }

func (h *recruitPartyCandidateHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RecruitPartyCandidatePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	var target *modern.PartyState
	for i := range cc.Parties {
		pt := &cc.Parties[i]
		if (p.PartyID == "" && (pt.LeaderID == actor.ID || pt.FoundedByActor)) ||
			(p.PartyID != "" && pt.ID == p.PartyID && (pt.LeaderID == actor.ID || pt.FoundedByActor)) {
			target = pt
			break
		}
	}
	if target == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_not_party_leader"}
	}
	if len(target.CandidateIDs) >= 8 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_party_roster_full"}
	}
	wage := scaledCivicWage(state, city, cc)
	stipend := kernel.Amount(math.Round(float64(wage) * 0.50))
	if stipend < 25_000 {
		stipend = 25_000
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, stipend) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: stipend, RequiredCcy: cc.Currency, Detail: "insufficient cash to recruit candidate"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdRecruitPartyCandidate,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-stipend, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(stipend, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: recruitCandidatePlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, CityID: pc.ResidenceCityID,
			HouseholdID: cc.HouseholdPoolID, Currency: cc.Currency, DepthUSD: city.MonthlyDepthUSD,
			PartyID: target.ID, Stipend: stipend,
		},
	}, nil
}

func (h *recruitPartyCandidateHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(recruitCandidatePlan)
	if !ok {
		return fmt.Errorf("%w: invalid recruit_party_candidate plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdID, p.Currency, p.Currency, p.Stipend, maxAmountLocal(p.DepthUSD, 1_000_000_000), "politics:recruit_candidate"); err != nil {
		return err
	}
	cEnt := ws.Entities.Get(p.CountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	rng := kernel.SplitRNG(ws.Seed, "recruit_party_cand:"+p.PartyID, p.ActorID, ws.Clock.Tick)
	candNum := 1
	for _, pt := range cc.Parties {
		if pt.ID == p.PartyID {
			candNum = len(pt.CandidateIDs) + 1
			break
		}
	}
	npc := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindPerson,
		DefID:   fmt.Sprintf("modern:person:party_cand:%s:%d", p.PartyID, candNum),
		NameRef: kernel.NewTextRef("modern.npc.party_candidate", map[string]kernel.ParamValue{"Num": kernel.IntParam(int64(candNum))}),
		Alive:   true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":     80,
			"core:stat:stress":     22,
			"core:stat:education":  78 + float64(rng.IntN(16)),
			"core:stat:reputation": 50 + float64(rng.IntN(22)),
		},
	})
	_ = kernel.SetComponent(npc, ctx.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:             30 + rng.IntN(24),
		CitizenshipCountryID: p.CountryID,
		CitizenshipISO3s:     []string{cc.ISO3},
		ResidenceCountryID:   p.CountryID,
		ResidenceCityID:      p.CityID,
		LegalStatus:          modern.LegalStatusClean,
		Innate:               modern.InnateAttributes{Charisma: 11 + rng.IntN(6), Intellect: 11 + rng.IntN(5)},
	})
	for i := range cc.Parties {
		if cc.Parties[i].ID == p.PartyID {
			cc.Parties[i].CandidateIDs = append(cc.Parties[i].CandidateIDs, npc.ID)
			cc.Parties[i].ApprovalPct = clampFloat(cc.Parties[i].ApprovalPct+2.5, 5, 85)
			break
		}
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_candidate_recruited", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(p.CountryID),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 5. CmdDraftLegislation (J3 Stage 1: Committee Draft)
// -----------------------------------------------------------------------------

type DraftLegislationPayload struct {
	PolicyID string `json:"policy_id"`
}

type draftLegislationPlan struct {
	ActorID    kernel.EntityID
	CountryID  kernel.EntityID
	PolicyID   string
	PartyID    string
	SupportBps int
}

type draftLegislationHandler struct{ eng *Engine }

func isValidLegislativePolicy(policyID string) bool {
	switch policyID {
	case modern.CivicPolicyTaxCut, modern.CivicPolicyTaxHike, modern.CivicPolicyEaseControls,
		modern.CivicPolicyEduFunding, modern.CivicPolicyHealthSubsidy, modern.CivicPolicyAntiCorruption,
		modern.CivicPolicyJudicialReform, modern.CivicPolicyDefenseAct, modern.CivicPolicyForeignTradeAct,
		modern.CivicPolicyLaborReform, modern.CivicPolicyCivicInfraBill:
		return true
	default:
		return false
	}
}

func (h *draftLegislationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DraftLegislationPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	if !isValidLegislativePolicy(p.PolicyID) {
		return ActionPlan{}, fmt.Errorf("%w: unsupported legislative policy %q", ErrInvalidCommand, p.PolicyID)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	co := pc.CivicOffice
	if co == nil || co.Rung < 3 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.civic_rung_3", PrereqTextEN: "Rung 3+", Detail: "civic_legislation_requires_rung_3"}
	}
	if cc.ActiveBill != nil && (cc.ActiveBill.Stage == modern.BillStageCommitteeDraft || cc.ActiveBill.Stage == modern.BillStageFloorAmendment || cc.ActiveBill.Stage == modern.BillStageExecutiveDesk || cc.ActiveBill.Stage == modern.BillStageVetoed) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "civic_bill_already_active"}
	}
	// Derive initial legislative support bps from coalition seat share, Speaker/Whip bonus, Charisma & Approval.
	coalSeats := 0
	for _, pt := range cc.Parties {
		if pt.InCoalition || pt.IsRuling {
			coalSeats += pt.SeatShareBps
		}
	}
	if coalSeats == 0 {
		coalSeats = 4800
	}
	support := int(math.Round(float64(coalSeats)*0.78)) + int(math.Round((co.ApprovalRating-50.0)*18.0)) + (pc.Innate.Charisma-10)*80
	if co.OfficeRole == modern.OfficeRoleSpeakerLead {
		support += 550
	} else if modern.IsHeadOfGovernment(co, cc.CivicTrack) {
		support += 450
	}
	if support < 2400 {
		support = 2400
	}
	if support > 7800 {
		support = 7800
	}
	return ActionPlan{
		CommandType: CmdDraftLegislation,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.civic_bill", nil),
				Before:   "-",
				After:    fmt.Sprintf("%.1f%%", float64(support)/100.0),
				Delta:    "Committee Draft",
				DeltaRef: textRefPtr("modern.civic.bill_stage.committee_draft", nil),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: draftLegislationPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, PolicyID: p.PolicyID,
			PartyID: co.PartyID, SupportBps: support,
		},
	}, nil
}

func (h *draftLegislationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(draftLegislationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid draft_legislation plan", ErrInvalidCommand)
	}
	ws := ctx.State
	cEnt := ws.Entities.Get(p.CountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	cc.ActiveBill = &modern.LegislativeBillState{
		ID:             fmt.Sprintf("bill_%s_%d", p.PolicyID, ws.Clock.Tick),
		PolicyID:       p.PolicyID,
		SponsorID:      p.ActorID,
		SponsorPartyID: p.PartyID,
		Stage:          modern.BillStageCommitteeDraft,
		SupportBps:     p.SupportBps,
		DraftedTick:    ws.Clock.Tick,
		LastActionTick: ws.Clock.Tick,
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_bill_drafted", map[string]kernel.ParamValue{
		"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+p.PolicyID, nil)),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 6. CmdNegotiateAmendment (J3 Stage 2: Floor Amendment & Floor Vote)
// -----------------------------------------------------------------------------

type NegotiateAmendmentPayload struct {
	Tactic       string `json:"tactic"` // fiscal_concession | union_backing | party_whip | bipartisan_compromise | call_floor_vote
	FinalizeVote bool   `json:"finalize_vote,omitempty"`
}

type negotiateAmendmentPlan struct {
	ActorID       kernel.EntityID
	CountryID     kernel.EntityID
	Tactic        string
	FinalizeVote  bool
	SupportDelta  int
	ApprovalDelta float64
	RepDelta      float64
	DeficitBump   float64
	ProjectedBps  int
}

type negotiateAmendmentHandler struct{ eng *Engine }

func (h *negotiateAmendmentHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p NegotiateAmendmentPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	co := pc.CivicOffice
	if co == nil || co.Rung < 3 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_legislation_requires_rung_3"}
	}
	bill := cc.ActiveBill
	if bill == nil || (bill.Stage != modern.BillStageCommitteeDraft && bill.Stage != modern.BillStageFloorAmendment) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_no_active_draft_bill"}
	}
	var supDelta int
	var appDelta, repDelta, defBump float64
	finalize := p.FinalizeVote
	switch p.Tactic {
	case modern.AmendFiscalConcession:
		supDelta = 750
		defBump = 0.004
	case modern.AmendUnionBacking:
		supDelta = 650
		appDelta = 1.5
	case modern.AmendPartyWhip:
		supDelta = 700
		if co.OfficeRole == modern.OfficeRoleSpeakerLead {
			supDelta = 950
		}
		appDelta = -2.0
	case modern.AmendBipartisanCompromise:
		supDelta = 850
		repDelta = 2.0
	case modern.AmendCallFloorVote:
		finalize = true
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown amendment tactic %q", ErrInvalidCommand, p.Tactic)
	}
	if !finalize && bill.AmendmentsUsed >= 3 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_bill_max_amendments_reached"}
	}
	proj := bill.SupportBps + supDelta
	if proj > 9200 {
		proj = 9200
	}
	// V32-SIM-05: Exact Gaussian survival probability matching Execute's SupportBps + N(0, 260) >= 5000 roll.
	passOdds := clampFloat(0.5*math.Erfc(float64(5000-proj)/(260.0*math.Sqrt2)), 0.001, 0.999)
	oddsDTO := &wire.OddsBreakdownDTO{Deterministic: !finalize, FinalOdds: 1.0}
	if finalize {
		oddsDTO.FinalOdds = passOdds
		oddsDTO.BaseRate = 0.50
	}
	return ActionPlan{
		CommandType: CmdNegotiateAmendment,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.civic_bill", nil),
				Before: fmt.Sprintf("%.1f%%", float64(bill.SupportBps)/100.0),
				After:  fmt.Sprintf("%.1f%%", float64(proj)/100.0),
				Delta:  fmt.Sprintf("%+.1f%%", float64(proj-bill.SupportBps)/100.0),
			},
		},
		Odds: oddsDTO,
		InternalData: negotiateAmendmentPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, Tactic: p.Tactic,
			FinalizeVote: finalize, SupportDelta: supDelta, ApprovalDelta: appDelta,
			RepDelta: repDelta, DeficitBump: defBump, ProjectedBps: proj,
		},
	}, nil
}

func (h *negotiateAmendmentHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(negotiateAmendmentPlan)
	if !ok {
		return fmt.Errorf("%w: invalid negotiate_amendment plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	bill := cc.ActiveBill
	if bill == nil {
		return fmt.Errorf("%w: missing active bill", ErrInvalidCommand)
	}
	if p.Tactic != modern.AmendCallFloorVote {
		bill.SupportBps = p.ProjectedBps
		bill.AmendmentsUsed++
		bill.ConcessionKind = p.Tactic
		bill.Stage = modern.BillStageFloorAmendment
	}
	bill.LastActionTick = ws.Clock.Tick
	if p.ApprovalDelta != 0 && pc.CivicOffice != nil {
		pc.CivicOffice.ApprovalRating = clampFloat(pc.CivicOffice.ApprovalRating+p.ApprovalDelta, 5, 95)
	}
	if p.RepDelta != 0 {
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+p.RepDelta, 0, 100)
	}
	if p.DeficitBump > 0 {
		cc.FiscalDeficitPct += p.DeficitBump
	}

	if p.FinalizeVote {
		rng := kernel.SplitRNG(ws.Seed, "bill_floor_vote:"+bill.ID, p.ActorID, ws.Clock.Tick)
		whipNoise := int(math.Round(rng.NormFloat64() * 260.0))
		finalVote := bill.SupportBps + whipNoise
		if finalVote >= 5000 {
			bill.Stage = modern.BillStageExecutiveDesk
			bill.SupportBps = clampIntLocal(finalVote, 5000, 9500)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_bill_passed_floor", map[string]kernel.ParamValue{
				"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+bill.PolicyID, nil)),
				"Vote":   kernel.IntParam(int64(bill.SupportBps / 100)),
			}), nil)
		} else {
			bill.Stage = modern.BillStageFailed
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_bill_failed_floor", map[string]kernel.ParamValue{
				"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+bill.PolicyID, nil)),
			}), nil)
		}
	}
	cc.ActiveBill = bill
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	return kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc)
}

// -----------------------------------------------------------------------------
// 7. CmdVetoLegislation (J3 Stage 3: Executive Sign, Veto, or Supermajority Override)
// -----------------------------------------------------------------------------

type VetoLegislationPayload struct {
	Action string `json:"action"` // sign | veto | override_veto
}

type vetoLegislationPlan struct {
	ActorID   kernel.EntityID
	CountryID kernel.EntityID
	CityID    kernel.EntityID
	Action    string
	PolicyID  string
	Rung      int
	CanPass   bool
}

type vetoLegislationHandler struct{ eng *Engine }

func (h *vetoLegislationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p VetoLegislationPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	co := pc.CivicOffice
	bill := cc.ActiveBill
	if co == nil || bill == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_no_bill_for_executive_action"}
	}
	prof := modern.EffectiveCountryCivic(cc)
	act := strings.ToLower(strings.TrimSpace(p.Action))
	switch act {
	case modern.VetoActionSign, modern.VetoActionVeto:
		if !modern.IsHeadOfGovernment(co, prof.CivicTrack) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.civic_head_of_gov", PrereqTextEN: "Head of Gov", Detail: "civic_sign_veto_requires_head_of_gov"}
		}
		if bill.Stage != modern.BillStageExecutiveDesk {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_bill_not_on_executive_desk"}
		}
	case modern.VetoActionOverride:
		if co.Rung < 3 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_override_requires_legislator"}
		}
		if bill.Stage != modern.BillStageVetoed || bill.OverrideAttempted {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_bill_not_vetoed"}
		}
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown veto_legislation action %q", ErrInvalidCommand, p.Action)
	}

	canPass := true
	oddsDTO := &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0}
	if act == modern.VetoActionOverride {
		// V32-SIM-05: Exact Gaussian survival probability matching Execute's SupportBps + N(0, 200) >= 6667 roll.
		overrideOdds := clampFloat(0.5*math.Erfc(float64(6667-bill.SupportBps)/(200.0*math.Sqrt2)), 0.001, 0.999)
		oddsDTO = &wire.OddsBreakdownDTO{Deterministic: false, BaseRate: 0.35, FinalOdds: overrideOdds}
		canPass = bill.SupportBps >= 6667
	}
	return ActionPlan{
		CommandType: CmdVetoLegislation,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.civic_bill", nil),
				Before: bill.Stage,
				After:  act,
				Delta:  act,
			},
		},
		Odds: oddsDTO,
		InternalData: vetoLegislationPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, CityID: pc.ResidenceCityID,
			Action: act, PolicyID: bill.PolicyID, Rung: co.Rung, CanPass: canPass,
		},
	}, nil
}

func (h *vetoLegislationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(vetoLegislationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid veto_legislation plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	cityEnt := ws.Entities.Get(p.CityID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	bill := cc.ActiveBill
	if bill == nil {
		return fmt.Errorf("%w: missing active bill", ErrInvalidCommand)
	}

	switch p.Action {
	case modern.VetoActionSign:
		bill.Stage = modern.BillStagePassed
		bill.LastActionTick = ws.Clock.Tick
		applyCivicPolicyEffects(ws, actor, &pc, &cc, &city, p.PolicyID, p.Rung)
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_bill_signed", map[string]kernel.ParamValue{
			"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+p.PolicyID, nil)),
		}), nil)
	case modern.VetoActionVeto:
		bill.Stage = modern.BillStageVetoed
		bill.VetoedByExec = true
		bill.LastActionTick = ws.Clock.Tick
		if pc.CivicOffice != nil {
			pc.CivicOffice.ApprovalRating = clampFloat(pc.CivicOffice.ApprovalRating-3.0, 5, 95)
		}
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_bill_vetoed", map[string]kernel.ParamValue{
			"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+p.PolicyID, nil)),
		}), nil)
	case modern.VetoActionOverride:
		bill.OverrideAttempted = true
		bill.LastActionTick = ws.Clock.Tick
		rng := kernel.SplitRNG(ws.Seed, "bill_override:"+bill.ID, p.ActorID, ws.Clock.Tick)
		effectiveVote := bill.SupportBps + int(math.Round(rng.NormFloat64()*200.0))
		if effectiveVote >= 6667 {
			bill.Stage = modern.BillStageOverridden
			applyCivicPolicyEffects(ws, actor, &pc, &cc, &city, p.PolicyID, max(p.Rung, 4))
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_veto_overridden", map[string]kernel.ParamValue{
				"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+p.PolicyID, nil)),
			}), nil)
		} else {
			bill.Stage = modern.BillStageFailed
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_veto_sustained", map[string]kernel.ParamValue{
				"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+p.PolicyID, nil)),
			}), nil)
		}
	}
	cc.ActiveBill = bill
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	return kernel.SetComponent(cityEnt, ctx.Components, modern.CompCity, city)
}

func applyCivicPolicyEffects(ws *kernel.WorldState, actor *kernel.Entity, pc *modern.PersonComponent, cc *modern.CountryComponent, city *modern.CityComponent, policyID string, rung int) {
	var countryID kernel.EntityID
	if pc != nil {
		countryID = pc.ResidenceCountryID
	}
	modern.ApplyCivicPolicyEffects(ws, countryID, actor, pc, cc, city, policyID, rung)
}

// -----------------------------------------------------------------------------
// 8. CmdSetNationalBudget (J3: Annual National Budget Allocation)
// -----------------------------------------------------------------------------

type SetNationalBudgetPayload struct {
	TaxRatePct      float64 `json:"tax_rate_pct"`
	HealthcareShare float64 `json:"healthcare_share"`
	EducationShare  float64 `json:"education_share"`
	WelfareShare    float64 `json:"welfare_share"`
	DefenseShare    float64 `json:"defense_share"`
	InfraShare      float64 `json:"infra_share"`
}

type setNationalBudgetPlan struct {
	ActorID       kernel.EntityID
	CountryID     kernel.EntityID
	Budget        modern.NationalBudgetState
	ApprovalDelta float64
}

type setNationalBudgetHandler struct{ eng *Engine }

func (h *setNationalBudgetHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetNationalBudgetPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	co := pc.CivicOffice
	prof := modern.EffectiveCountryCivic(cc)
	canBudget := co != nil && (modern.IsHeadOfGovernment(co, prof.CivicTrack) ||
		co.OfficeRole == modern.OfficeRoleVP ||
		(co.OfficeRole == modern.OfficeRoleCabinet && co.CabinetPortfolio == modern.CabinetFinance))
	if !canBudget {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.civic_exec_or_finance", PrereqTextEN: "Head of Gov / Finance Min", Detail: "civic_budget_requires_exec_or_finance"}
	}
	if cc.NationalBudget != nil && cc.NationalBudget.LastEnactedTick > 0 && state.Clock.Tick < cc.NationalBudget.LastEnactedTick+12 {
		rem := int((cc.NationalBudget.LastEnactedTick + 12) - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "civic_budget_annual_cooldown"}
	}

	b := modern.NationalBudgetState{
		TaxRatePct:       p.TaxRatePct,
		HealthcareShare:  p.HealthcareShare,
		EducationShare:   p.EducationShare,
		WelfareShare:     p.WelfareShare,
		DefenseShare:     p.DefenseShare,
		InfraShare:       p.InfraShare,
		LastEnactedTick:  state.Clock.Tick,
		EnactedByActorID: actor.ID,
	}
	// If all shares omitted, start from current defaults.
	sum := b.HealthcareShare + b.EducationShare + b.WelfareShare + b.DefenseShare + b.InfraShare
	if sum <= 0 {
		def := modern.DefaultNationalBudget(cc)
		b.HealthcareShare, b.EducationShare, b.WelfareShare, b.DefenseShare, b.InfraShare = def.HealthcareShare, def.EducationShare, def.WelfareShare, def.DefenseShare, def.InfraShare
		sum = 1.0
	}
	// V32-SIM-07: Preserve current income tax rate when omitted (TaxRatePct == 0) in non-zero-PIT countries.
	if b.TaxRatePct == 0 && !modern.IsZeroPITISO(cc.ISO3) && cc.IncomeTaxRate > 0 {
		b.TaxRatePct = cc.IncomeTaxRate
	}
	if sum < 0.90 || sum > 1.10 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_budget_shares_sum_invalid"}
	}
	// V32-SIM-07: Clamp each share to bounds and re-normalize so total strictly equals 1.00.
	normalizeNationalBudgetShares(&b, sum)
	minTax := 0.05
	if modern.IsZeroPITISO(cc.ISO3) || cc.IncomeTaxRate <= 0 {
		minTax = 0.00
	}
	b.TaxRatePct = clampFloat(b.TaxRatePct, minTax, 0.50)
	b.FiscalBalancePct = modern.ComputeNationalBudgetFiscalBalance(b, cc)

	taxDelta := b.TaxRatePct - cc.IncomeTaxRate
	appDelta := clampFloat(-taxDelta*65.0+(b.HealthcareShare-0.22)*25.0+(b.EducationShare-0.18)*20.0+(b.WelfareShare-0.28)*18.0, -8.0, 8.0)

	return ActionPlan{
		CommandType: CmdSetNationalBudget,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.national_budget", nil),
				Before: fmt.Sprintf("%.1f%% tax", cc.IncomeTaxRate*100),
				After:  fmt.Sprintf("%.1f%% tax · %+.1f%% bal", b.TaxRatePct*100, b.FiscalBalancePct*100),
				Delta:  fmt.Sprintf("%+.1f%% GDP", b.FiscalBalancePct*100),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: setNationalBudgetPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, Budget: b, ApprovalDelta: appDelta,
		},
	}, nil
}

func (h *setNationalBudgetHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setNationalBudgetPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_national_budget plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)

	b := p.Budget
	b.LastEnactedTick = ws.Clock.Tick
	cc.NationalBudget = &b
	cc.IncomeTaxRate = b.TaxRatePct
	cc.EducationFundingMult = clampFloat(0.85+b.EducationShare*1.65, 0.75, 1.35)
	baseOOP := modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy).OOPShare
	cc.HealthcareOOPShare = clampFloat(baseOOP-(b.HealthcareShare-0.22)*0.45, 0.05, 0.75)
	cc.FiscalDeficitPct = -b.FiscalBalancePct
	if pc.CivicOffice != nil {
		pc.CivicOffice.ApprovalRating = clampFloat(pc.CivicOffice.ApprovalRating+p.ApprovalDelta, 5, 95)
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_budget_enacted", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(p.CountryID),
		"TaxPct":  kernel.IntParam(int64(math.Round(b.TaxRatePct * 100))),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 9. CmdCastElectionVote (J3: Non-Politician Adult Citizen Voting)
// -----------------------------------------------------------------------------

type CastElectionVotePayload struct {
	PartyID string `json:"party_id,omitempty"`
}

type castElectionVotePlan struct {
	ActorID   kernel.EntityID
	CountryID kernel.EntityID
	PartyID   string
}

type castElectionVoteHandler struct{ eng *Engine }

func (h *castElectionVoteHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CastElectionVotePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "civic_vote_requires_age_18"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	if !actorHasCitizenshipIn(pc, pc.ResidenceCountryID, cc.ISO3) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.citizenship", PrereqTextEN: "Citizenship", Detail: "civic_requires_citizenship"}
	}
	prof := modern.EffectiveCountryCivic(cc)
	// V32-SIM-08: Gate OPB regimes (as well as non-semi-constitutional MJA) out of competitive multi-party ballot voting.
	if prof.CivicTrack == modern.CivicTrackOPB || (prof.CivicTrack == modern.CivicTrackMJA && !prof.SemiConstMonarchy) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_no_public_ballot_in_regime"}
	}
	// PT-17 / QA-26: Gate citizen voting strictly to active scheduled national election windows (within 3 months of election tick).
	// Uninitialized NextElectionTick <= 0 is never treated as an open election window.
	if cc.NextElectionTick <= 0 {
		waitMo := max(int(modern.DefaultNextElectionTick(cc, state.Clock.Tick)-state.Clock.Tick), 12)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: waitMo,
			PrereqKey:      "modern.prereq.election_window_open",
			PrereqParams:   map[string]kernel.ParamValue{"Months": kernel.IntParam(int64(waitMo))},
			Detail:         "civic_outside_election_window",
		}
	}
	rem := int(cc.NextElectionTick - state.Clock.Tick)
	if rem > 3 || state.Clock.Tick > cc.NextElectionTick {
		waitMo := rem - 3
		if waitMo < 1 {
			waitMo = max(int(prof.ElectionCycleTicks), 12)
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: waitMo,
			PrereqKey:      "modern.prereq.election_window_open",
			PrereqParams:   map[string]kernel.ParamValue{"Months": kernel.IntParam(int64(max(rem, 1)))},
			Detail:         "civic_outside_election_window",
		}
	}
	// V32-SIM-08: Key vote eligibility off LastVotedElectionTick != cc.NextElectionTick so snap elections remain votable.
	if pc.LastVotedElectionTick > 0 && pc.LastVotedElectionTick == cc.NextElectionTick {
		waitMo := max(rem+1, 1)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: waitMo, Detail: "civic_already_voted_cycle"}
	}
	if strings.TrimSpace(p.PartyID) == "" {
		return ActionPlan{}, fmt.Errorf("%w: party_id is required to cast an election ballot", ErrInvalidCommand)
	}
	parties := cc.Parties
	if len(parties) == 0 {
		parties = modern.SeedCountryParties(cc.ISO3, prof.CivicTrack, prof.SemiConstMonarchy, state.Seed)
	}
	chosenID := ""
	for _, pt := range parties {
		if !pt.Banned && pt.ID == p.PartyID {
			chosenID = pt.ID
			break
		}
	}
	if chosenID == "" {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_party_not_found_or_banned"}
	}
	rep := actor.BaseStats["core:stat:reputation"]
	return ActionPlan{
		CommandType: CmdCastElectionVote,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.reputation", nil),
				Before: fmt.Sprintf("%.0f", rep),
				After:  fmt.Sprintf("%.0f", clampFloat(rep+1.5, 0, 100)),
				Delta:  "+1.5",
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: castElectionVotePlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, PartyID: chosenID,
		},
	}, nil
}

func (h *castElectionVoteHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(castElectionVotePlan)
	if !ok {
		return fmt.Errorf("%w: invalid cast_election_vote plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	ensureCountryPartiesHydrated(ws, &cc)

	for i := range cc.Parties {
		if cc.Parties[i].ID == p.PartyID {
			cc.Parties[i].ApprovalPct = clampFloat(cc.Parties[i].ApprovalPct+0.6, 5, 85)
			break
		}
	}
	pc.LastElectionVoteTick = ws.Clock.Tick
	pc.LastVotedElectionTick = cc.NextElectionTick
	pc.VotesCastCount++
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1.5, 0, 100)
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2.0, 0, 100)

	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_citizen_voted", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(p.CountryID),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 10. CmdPublishPoliticalMemoir (J4: Post-Presidency Memoir -> CompCreative + Chronicle)
// -----------------------------------------------------------------------------

type PublishPoliticalMemoirPayload struct {
	Title string `json:"title,omitempty"`
}

type publishMemoirPlan struct {
	ActorID             kernel.EntityID
	CountryID           kernel.EntityID
	HouseholdID         kernel.EntityID
	Currency            kernel.ResourceID
	Title               string
	AdvanceLocal        kernel.Amount
	MonthlyRoyaltyLocal kernel.Amount
	MonthlyRoyaltyUSD   kernel.Amount
}

type publishPoliticalMemoirHandler struct{ eng *Engine }

func (h *publishPoliticalMemoirHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PublishPoliticalMemoirPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	co := pc.CivicOffice
	if co == nil || co.PostOffice == nil || !co.PostOffice.Eligible {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.former_leader", PrereqTextEN: "Former Leader", Detail: "civic_post_office_not_unlocked"}
	}
	if co.PostOffice.MemoirPublished {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_memoir_already_published"}
	}
	wage := scaledCivicWage(state, city, cc)
	rep := actor.BaseStats["core:stat:reputation"]
	mult := 5.0 + clampFloat(rep/25.0, 0, 4.0)
	if co.PeakRung >= 5 || co.PostOffice.PeakOfficeRole == modern.OfficeRoleHeadOfGov {
		mult += 4.0
	}
	advance := kernel.Amount(math.Round(float64(wage) * mult))
	royalty := kernel.Amount(math.Round(float64(wage) * 0.45))
	fx := 1.0
	if state.Ledger != nil && state.Ledger.FXRates[cc.Currency] > 0 {
		fx = state.Ledger.FXRates[cc.Currency]
	}
	royUSD := kernel.Amount(math.Round(float64(royalty) / fx))
	if royUSD < 50_000 {
		royUSD = 50_000
	}
	title := strings.TrimSpace(p.Title)
	if title == "" {
		title = "Memoirs of Public Service"
	}
	if len([]rune(title)) > 64 {
		title = string([]rune(title)[:64])
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdPublishPoliticalMemoir,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal+advance, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(advance, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: publishMemoirPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, HouseholdID: cc.HouseholdPoolID,
			Currency: cc.Currency, Title: title, AdvanceLocal: advance,
			MonthlyRoyaltyLocal: royalty, MonthlyRoyaltyUSD: royUSD,
		},
	}, nil
}

func (h *publishPoliticalMemoirHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(publishMemoirPlan)
	if !ok {
		return fmt.Errorf("%w: invalid publish_political_memoir plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdID, p.ActorID, p.Currency, p.AdvanceLocal, "politics:memoir_advance", true); err != nil {
		return err
	}
	modern.WithholdIncomeTaxWithReason(ws, ctx.Components, p.ActorID, pc, p.Currency, p.AdvanceLocal, true, p.CountryID, "tax:memoir_advance")

	po := pc.CivicOffice.PostOffice
	po.MemoirPublished = true
	po.MemoirTitle = p.Title
	po.MemoirAdvanceLocal = p.AdvanceLocal
	po.MemoirMonthlyRoyalty = p.MonthlyRoyaltyLocal
	po.MemoirRemainingMonths = 36

	// Integrate directly with CompCreative catalog (J4 spec).
	cs, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, ctx.Components, modern.CompCreative)
	cs.Catalog = append(cs.Catalog, modern.CreativeWorkRecord{
		ID:                fmt.Sprintf("memoir_%d", ws.Clock.Tick),
		Medium:            modern.CreativeMediumBookDoc,
		ReleasedTick:      ws.Clock.Tick,
		ReleaseAge:        pc.AgeYears,
		QualityScore:      clampFloat(72.0+actor.BaseStats["core:stat:reputation"]*0.22, 65, 96),
		AwardTier:         "bestseller",
		MonthlyRoyaltyUSD: p.MonthlyRoyaltyUSD,
	})
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompCreative, cs)

	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+6.0, 0, 100)
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID:       fmt.Sprintf("civic_memoir_%d", ws.Clock.Tick),
		Kind:     modern.AnchorKindCareer,
		Tick:     ws.Clock.Tick,
		CityID:   pc.ResidenceCityID,
		AgeYears: pc.AgeYears,
		Weight:   3,
		Caption:  p.Title,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_memoir_published", map[string]kernel.ParamValue{
		"Title": kernel.StrParam(p.Title),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 11. CmdEstablishPresidentialFoundation (J4: Presidential Library & Policy Foundation)
// -----------------------------------------------------------------------------

type EstablishPresidentialFoundationPayload struct {
	Focus          string        `json:"focus"` // scholarships | public_health | diplomacy
	EndowmentLocal kernel.Amount `json:"endowment_local,omitempty"`
}

type establishFoundationPlan struct {
	ActorID        kernel.EntityID
	CountryID      kernel.EntityID
	HouseholdID    kernel.EntityID
	Currency       kernel.ResourceID
	DepthUSD       kernel.Amount
	Focus          string
	EndowmentLocal kernel.Amount
}

type establishPresidentialFoundationHandler struct{ eng *Engine }

func (h *establishPresidentialFoundationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EstablishPresidentialFoundationPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	co := pc.CivicOffice
	if co == nil || co.PostOffice == nil || !co.PostOffice.Eligible {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_post_office_not_unlocked"}
	}
	if co.PostOffice.FoundationEstablished {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_foundation_already_established"}
	}
	focus := strings.ToLower(strings.TrimSpace(p.Focus))
	if focus == "" {
		focus = modern.FoundationFocusScholarships
	}
	switch focus {
	case modern.FoundationFocusScholarships, modern.FoundationFocusPublicHealth, modern.FoundationFocusDiplomacy:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown presidential foundation focus %q", ErrInvalidCommand, p.Focus)
	}
	wage := scaledCivicWage(state, city, cc)
	minEndow := wage * 4
	if minEndow < 200_000 {
		minEndow = 200_000
	}
	endow := p.EndowmentLocal
	if endow <= 0 {
		endow = minEndow
	}
	if endow < minEndow {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: minEndow, RequiredCcy: cc.Currency, Detail: "endowment below minimum"}
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, endow) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: endow, RequiredCcy: cc.Currency, Detail: "insufficient cash for presidential foundation"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdEstablishPresidentialFoundation,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-endow, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(endow, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: establishFoundationPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, HouseholdID: cc.HouseholdPoolID,
			Currency: cc.Currency, DepthUSD: city.MonthlyDepthUSD, Focus: focus, EndowmentLocal: endow,
		},
	}, nil
}

func (h *establishPresidentialFoundationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(establishFoundationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid establish_presidential_foundation plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdID, p.Currency, p.Currency, p.EndowmentLocal, maxAmountLocal(p.DepthUSD, 1_000_000_000), "politics:presidential_foundation"); err != nil {
		return err
	}
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)

	po := pc.CivicOffice.PostOffice
	po.FoundationEstablished = true
	po.FoundationFocus = p.Focus
	po.FoundationEndowment = p.EndowmentLocal

	switch p.Focus {
	case modern.FoundationFocusScholarships:
		if cc.EducationFundingMult <= 0 {
			cc.EducationFundingMult = 1.0
		}
		cc.EducationFundingMult = clampFloat(cc.EducationFundingMult+0.05, 0.75, 1.35)
	case modern.FoundationFocusPublicHealth:
		if cc.HealthcareOOPShare <= 0 {
			cc.HealthcareOOPShare = modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy).OOPShare
		}
		cc.HealthcareOOPShare = clampFloat(cc.HealthcareOOPShare-0.025, 0.05, 0.75)
	case modern.FoundationFocusDiplomacy:
		cc.SanctionRisk = clampFloat(cc.SanctionRisk-0.05, 0, 1.0)
		cEnt.BaseStats["modern:stat:stability"] = clampFloat(cEnt.BaseStats["modern:stat:stability"]+3.0, 0, 100)
	}
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+8.0, 0, 100)
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID:       fmt.Sprintf("civic_foundation_%d", ws.Clock.Tick),
		Kind:     modern.AnchorKindCareer,
		Tick:     ws.Clock.Tick,
		CityID:   pc.ResidenceCityID,
		AgeYears: pc.AgeYears,
		Weight:   4,
		Caption:  "Presidential Foundation (" + p.Focus + ")",
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_foundation_established", map[string]kernel.ParamValue{
		"Focus": kernel.RefParam(kernel.NewTextRef("modern.civic.foundation."+p.Focus, nil)),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 12. CmdAcceptEnvoyMission (J4: Special Diplomatic Envoy & RelHistoricalScar Mediation)
// -----------------------------------------------------------------------------

type AcceptEnvoyMissionPayload struct {
	MissionKind string `json:"mission_kind"` // scar_mediation | trade_pact | global_summit
	TargetISO3  string `json:"target_iso3,omitempty"`
}

type acceptEnvoyPlan struct {
	ActorID     kernel.EntityID
	CountryID   kernel.EntityID
	TreasuryID  kernel.EntityID
	Currency    kernel.ResourceID
	MissionKind string
	TargetISO3  string
	Honorarium  kernel.Amount
}

type acceptEnvoyMissionHandler struct{ eng *Engine }

func (h *acceptEnvoyMissionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AcceptEnvoyMissionPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	co := pc.CivicOffice
	if co == nil || co.PostOffice == nil || !co.PostOffice.Eligible {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_post_office_not_unlocked"}
	}
	if co.PostOffice.LastEnvoyTick > 0 && state.Clock.Tick < co.PostOffice.LastEnvoyTick+12 {
		rem := int((co.PostOffice.LastEnvoyTick + 12) - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "civic_envoy_cooldown"}
	}
	kind := strings.ToLower(strings.TrimSpace(p.MissionKind))
	if kind == "" {
		kind = modern.EnvoyMissionScarMediation
	}
	switch kind {
	case modern.EnvoyMissionScarMediation, modern.EnvoyMissionTradePact, modern.EnvoyMissionGlobalSummit:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown envoy mission kind %q", ErrInvalidCommand, p.MissionKind)
	}
	wage := scaledCivicWage(state, city, cc)
	honorarium := kernel.Amount(math.Round(float64(wage) * 1.50))
	if honorarium < 50_000 {
		honorarium = 50_000
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdAcceptEnvoyMission,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal+honorarium, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(honorarium, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: acceptEnvoyPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, TreasuryID: cc.TreasuryID,
			Currency: cc.Currency, MissionKind: kind, TargetISO3: strings.ToUpper(strings.TrimSpace(p.TargetISO3)),
			Honorarium: honorarium,
		},
	}, nil
}

func (h *acceptEnvoyMissionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(acceptEnvoyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid accept_envoy_mission plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)

	if p.TreasuryID != 0 && p.Honorarium > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, p.ActorID, p.Currency, p.Honorarium, "politics:envoy_honorarium", true); err != nil {
			return err
		}
		modern.WithholdIncomeTaxWithReason(ws, ctx.Components, p.ActorID, pc, p.Currency, p.Honorarium, true, p.CountryID, "tax:envoy_honorarium")
	}

	var targetCountryID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cid == p.CountryID {
			continue
		}
		otherEnt := ws.Entities.Get(cid)
		if otherEnt == nil || !otherEnt.Alive {
			continue
		}
		if occ, okO, _ := kernel.BorrowComponent[modern.CountryComponent](otherEnt, ctx.Components, modern.CompCountry); okO {
			if p.TargetISO3 != "" && occ.ISO3 == p.TargetISO3 {
				targetCountryID = cid
				break
			}
			if targetCountryID == 0 {
				targetCountryID = cid
			}
		}
	}

	switch p.MissionKind {
	case modern.EnvoyMissionScarMediation:
		// Attenuate bilateral RelHistoricalScar tension edge (v2.15.0 E1 integration).
		if ws.Graph != nil {
			mediated := false
			for _, edge := range ws.Graph.Outgoing(p.CountryID, kernel.RelHistoricalScar) {
				if edge.Strength < 0 && (targetCountryID == 0 || p.TargetISO3 == "" || edge.To == targetCountryID) {
					nextStr := clampFloat(edge.Strength+0.18, -1.0, 0.5)
					ws.Graph.Add(kernel.Relation{From: p.CountryID, To: edge.To, Kind: kernel.RelHistoricalScar, Strength: nextStr, Symmetric: true})
					mediated = true
					break
				}
			}
			if !mediated && targetCountryID != 0 {
				ws.Graph.Add(kernel.Relation{From: p.CountryID, To: targetCountryID, Kind: kernel.RelHistoricalScar, Strength: 0.15, Symmetric: true})
			}
		}
		cc.SanctionRisk = clampFloat(cc.SanctionRisk-0.04, 0, 1.0)
	case modern.EnvoyMissionTradePact:
		if ws.Graph != nil && targetCountryID != 0 {
			ws.Graph.Add(kernel.Relation{From: p.CountryID, To: targetCountryID, Kind: kernel.RelTradePact, Strength: 0.35, Symmetric: true})
		}
	case modern.EnvoyMissionGlobalSummit:
		cEnt.BaseStats["modern:stat:stability"] = clampFloat(cEnt.BaseStats["modern:stat:stability"]+2.0, 0, 100)
	}

	po := pc.CivicOffice.PostOffice
	po.EnvoyMissionsCompleted++
	po.LastEnvoyTick = ws.Clock.Tick
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4.0, 0, 100)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_envoy_completed", map[string]kernel.ParamValue{
		"Mission": kernel.RefParam(kernel.NewTextRef("modern.civic.envoy."+p.MissionKind, nil)),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// Programmatic Interrupt Resolvers for J3 Constitutional Impeachment, Recall & No Confidence
// -----------------------------------------------------------------------------

func (e *Engine) resolveV2200CivicInterrupt(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC || pc.CivicOffice == nil {
		return
	}
	co := pc.CivicOffice
	cEnt := ws.Entities.Get(co.CountryID)
	var cc modern.CountryComponent
	if cEnt != nil {
		cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	}
	prof := modern.EffectiveCountryCivic(cc)
	titleKey := co.TitleKey
	if titleKey == "" {
		titleKey = modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, max(co.Rung, 1), co.OfficeRole, co.CabinetPortfolio)
	}

	switch intr.StoryletID {
	case modern.StoryletConstitutionalImpeachment:
		// Distinct political constitutional outcome — NEVER files criminal embezzlement indictment on its own!
		switch choiceID {
		case "accept_censure":
			co.CensuredCount++
			co.ApprovalRating = clampFloat(co.ApprovalRating-12.0, 5, 95)
			co.ScandalHeat = clampFloat(co.ScandalHeat-20.0, 0, 100)
			co.ConstitutionalOverreach = 0
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-10.0, 0, 100)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_censured", map[string]kernel.ParamValue{
				"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
			}), nil)
		case "resign_gracefully":
			clearCivicOfficePolitical(ws, cc, co)
			co.ScandalHeat = clampFloat(co.ScandalHeat-25.0, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-15.0, 0, 100)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_resigned", map[string]kernel.ParamValue{
				"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				"Country": kernel.EntityParam(co.CountryID),
			}), nil)
		default: // defend_floor_vote (requires supermajority to remove)
			surv := clampFloat(0.58+(co.ApprovalRating-30.0)*0.008+(actor.BaseStats["core:stat:reputation"]-50.0)*0.005-co.ScandalHeat*0.005, 0.15, 0.88)
			if kernel.SplitRNG(ws.Seed, "v2200_impeach_vote", actor.ID, ws.Clock.Tick).Float64() < surv {
				co.ScandalHeat = clampFloat(co.ScandalHeat-20.0, 0, 100)
				co.ConstitutionalOverreach = 0
				co.ApprovalRating = clampFloat(co.ApprovalRating+4.0, 5, 95)
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_impeachment_acquitted", map[string]kernel.ParamValue{
					"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				}), nil)
			} else {
				clearCivicOfficePolitical(ws, cc, co)
				co.ImpeachedCount++
				actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-22.0, 0, 100)
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_impeachment_removed", map[string]kernel.ParamValue{
					"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				}), nil)
			}
		}

	case modern.StoryletVoterRecall:
		switch choiceID {
		case "resign_office":
			clearCivicOfficePolitical(ws, cc, co)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_resigned", map[string]kernel.ParamValue{
				"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				"Country": kernel.EntityParam(co.CountryID),
			}), nil)
		default: // campaign_retain
			retain := clampFloat(0.32+co.ApprovalRating*0.012+(actor.BaseStats["core:stat:reputation"]-45.0)*0.005, 0.12, 0.82)
			if kernel.SplitRNG(ws.Seed, "v2200_recall_vote", actor.ID, ws.Clock.Tick).Float64() < retain {
				co.ApprovalRating = clampFloat(co.ApprovalRating+10.0, 5, 95)
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_recall_survived", map[string]kernel.ParamValue{
					"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				}), nil)
			} else {
				clearCivicOfficePolitical(ws, cc, co)
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_recall_removed", map[string]kernel.ParamValue{
					"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				}), nil)
			}
		}

	case modern.StoryletVoteOfNoConfidence:
		switch choiceID {
		case "step_down":
			clearCivicOfficePolitical(ws, cc, co)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_resigned", map[string]kernel.ParamValue{
				"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				"Country": kernel.EntityParam(co.CountryID),
			}), nil)
		case "call_snap_election":
			if cEnt != nil {
				cc.NextElectionTick = ws.Clock.Tick + 3
				_ = kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc)
			}
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_snap_election_called", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(co.CountryID),
			}), nil)
		default: // whip_coalition
			surv := clampFloat(0.55+(co.ApprovalRating-50.0)*0.008-cc.CoalitionDiameter*0.18, 0.12, 0.85)
			if kernel.SplitRNG(ws.Seed, "v2200_noconf_vote", actor.ID, ws.Clock.Tick).Float64() < surv {
				co.ApprovalRating = clampFloat(co.ApprovalRating+5.0, 5, 95)
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_noconf_survived", nil), nil)
			} else {
				clearCivicOfficePolitical(ws, cc, co)
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_noconf_lost", nil), nil)
			}
		}
	}

	pc.CivicOffice = co
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

func clearCivicOfficePolitical(ws *kernel.WorldState, cc modern.CountryComponent, co *modern.CivicOfficeState) {
	if co.CampaignWarChestLocal > 0 && cc.TreasuryID != 0 && cc.HouseholdPoolID != 0 {
		amt := co.CampaignWarChestLocal
		co.CampaignWarChestLocal = 0
		_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, cc.HouseholdPoolID, cc.Currency, amt, "politics:campaign_refund_pool", true)
	}
	co.Rung = 0
	co.OfficeRole = ""
	co.CabinetPortfolio = ""
	co.TitleKey = ""
	co.CampaignActive = false
	co.CampaignTargetRung = 0
	co.CampaignTargetRole = ""
	co.CampaignTargetPortfolio = ""
	co.CampaignResolveTick = 0
	co.CampaignRivalIDs = nil
}

func clampIntLocal(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func checkCivicRoleEligibility(pc modern.PersonComponent, syn modern.SyndicateProfileComponent, countryID kernel.EntityID, cc modern.CountryComponent, role string, rung int) error {
	effRung := modern.RoleToRung(role, rung)
	if effRung < 1 || effRung > 5 {
		return fmt.Errorf("%w: target civic rung must be 1..5", ErrInvalidCommand)
	}
	if modern.IsInCustody(pc) {
		return &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	if syn.InWitnessProtection {
		return &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_witsec_barred"}
	}
	if !actorHasCitizenshipIn(pc, countryID, cc.ISO3) {
		return &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.citizenship", PrereqTextEN: "Citizenship", Detail: "civic_requires_citizenship"}
	}
	minAge := modern.CivicRoleMinAge(role, effRung)
	if pc.AgeYears < minAge {
		return &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: minAge, Detail: fmt.Sprintf("civic_requires_min_age_%d", minAge)}
	}
	_, fel := modern.CountActiveConvictions(pc.CriminalRecord)
	if fel > 0 {
		return &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.clean_record", PrereqTextEN: "Clean Record", Detail: "civic_felony_barred"}
	}
	return nil
}

// normalizeNationalBudgetShares clamps each spending share to statutory bounds and re-normalizes
// unclamped shares so the 5-share vector strictly sums to 1.00 (V32-SIM-07).
func normalizeNationalBudgetShares(b *modern.NationalBudgetState, sum float64) {
	if b == nil || sum <= 0 {
		return
	}
	vals := [5]float64{
		b.HealthcareShare / sum,
		b.EducationShare / sum,
		b.WelfareShare / sum,
		b.DefenseShare / sum,
		b.InfraShare / sum,
	}
	mins := [5]float64{0.05, 0.05, 0.05, 0.02, 0.05}
	maxs := [5]float64{0.40, 0.35, 0.45, 0.30, 0.30}
	for iter := 0; iter < 8; iter++ {
		total := 0.0
		for i := range vals {
			vals[i] = clampFloat(vals[i], mins[i], maxs[i])
			total += vals[i]
		}
		diff := 1.0 - total
		if math.Abs(diff) < 1e-9 {
			break
		}
		freeWeight := 0.0
		for i := range vals {
			if (diff > 0 && vals[i] < maxs[i]-1e-9) || (diff < 0 && vals[i] > mins[i]+1e-9) {
				freeWeight += vals[i]
			}
		}
		if freeWeight <= 1e-9 {
			break
		}
		for i := range vals {
			if (diff > 0 && vals[i] < maxs[i]-1e-9) || (diff < 0 && vals[i] > mins[i]+1e-9) {
				vals[i] = clampFloat(vals[i]+diff*(vals[i]/freeWeight), mins[i], maxs[i])
			}
		}
	}
	b.HealthcareShare = vals[0]
	b.EducationShare = vals[1]
	b.WelfareShare = vals[2]
	b.DefenseShare = vals[3]
	b.InfraShare = vals[4]
}

// Keep slices import used for potential party lookup helpers.
var _ = slices.Contains[[]string, string]
