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

// Canonical v2.21.0 Wave L Performing Arts (Idol / Symphony), Pro Team Leagues,
// Quadrennial Olympics/Paralympics, Go (1-9 Dan) & Chess (Elo/Titles), and Local Team Fandom commands.
const (
	CmdAuditionIdol            = "audition_idol"
	CmdIdolLifecycleAction     = "idol_lifecycle_action"
	CmdAuditionSymphony        = "audition_symphony"
	CmdEnterProDraft           = "enter_pro_draft"
	CmdNegotiateSportsContract = "negotiate_sports_contract"
	CmdCompeteOlympics         = "compete_olympics"
	CmdCompeteBoardTournament  = "compete_board_tournament"
	CmdAdoptFavoriteClub       = "adopt_favorite_club"
	CmdAttendClubMatch         = "attend_club_match"
)

func (e *Engine) registerV2210Commands() {
	e.RegisterCommand(CmdAuditionIdol, &auditionIdolHandler{eng: e})
	e.RegisterCommand(CmdIdolLifecycleAction, &idolLifecycleActionHandler{eng: e})
	e.RegisterCommand(CmdAuditionSymphony, &auditionSymphonyHandler{eng: e})
	e.RegisterCommand(CmdEnterProDraft, &enterProDraftHandler{eng: e})
	e.RegisterCommand(CmdNegotiateSportsContract, &negotiateSportsContractHandler{eng: e})
	e.RegisterCommand(CmdCompeteOlympics, &competeOlympicsHandler{eng: e})
	e.RegisterCommand(CmdCompeteBoardTournament, &competeBoardTournamentHandler{eng: e})
	e.RegisterCommand(CmdAdoptFavoriteClub, &adoptFavoriteClubHandler{eng: e})
	e.RegisterCommand(CmdAttendClubMatch, &attendClubMatchHandler{eng: e})
}

// --- 1. CmdAuditionIdol (K-Pop / Pop Idol Trainee Audition, ages 13-21) ---

type AuditionIdolPayload struct {
	AgencyTier string `json:"agency_tier,omitempty"` // indie | mid_tier | big_agency
}

type auditionIdolPlan struct {
	ActorID    kernel.EntityID
	AgencyTier string
	Odds       float64
	InitVocal  float64
	InitDance  float64
}

type auditionIdolHandler struct{ eng *Engine }

func (h *auditionIdolHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AuditionIdolPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 13 || pc.AgeYears > 21 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 13,
			MaxAge: 21,
			Detail: "idol trainee auditions are open ages 13-21",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot audition while incarcerated"}
	}
	if pc.IdolCareer != nil && pc.IdolCareer.Active {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "already enrolled in an active idol track"}
	}
	if until := pc.CommandCooldowns["idol:audition"]; until > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(until - state.Clock.Tick), Detail: "idol audition cooldown active"}
	}
	if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, modern.IdolTraineeBWCost) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "exceeds physical bandwidth ceiling"}
	}
	tier := p.AgencyTier
	if tier == "" {
		tier = modern.IdolAgencyMidTier
	}
	switch tier {
	case modern.IdolAgencyIndie, modern.IdolAgencyMidTier, modern.IdolAgencyBig:
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid agency_tier %q", ErrInvalidCommand, tier)
	}
	hob := h.eng.actorHobbies(state, actor)
	musSk := math.Max(modern.HobbySkill(hob, modern.HobbyMusic), modern.HobbyMaxSkillInDomain(hob, modern.HobbyDomainArts)*0.75)
	odds := modern.ComputeIdolAuditionOdds(pc.AgeYears, pc.Innate.Normalized().Charisma, musSk, tier)
	return ActionPlan{
		CommandType: CmdAuditionIdol,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", actor.BaseStats["core:stat:stress"]),
			After:  fmt.Sprintf("%.0f", clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)),
			Delta:  "+3",
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: false, BaseRate: odds, FinalOdds: odds},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.cmd.audition_idol", nil),
			Before: "-",
			After:  tier,
			Delta:  fmt.Sprintf("+%d Load/mo", modern.IdolTraineeBWCost),
		}},
		InternalData: auditionIdolPlan{
			ActorID:    actor.ID,
			AgencyTier: tier,
			Odds:       odds,
			InitVocal:  clampFloat(22+musSk*0.45, 20, 75),
			InitDance:  clampFloat(20+float64(pc.Innate.Normalized().Physique)*1.6, 20, 70),
		},
	}, nil
}

func (h *auditionIdolHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(auditionIdolPlan)
	if !ok {
		return fmt.Errorf("%w: invalid audition_idol plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
	setPersonCooldown(&pc, "idol:audition", ws.Clock.Tick+6)

	rng := kernel.SplitRNG(ws.Seed, "idol:audition", p.ActorID, ws.Clock.Tick)
	if rng.Float64() >= p.Odds {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.idol_audition_failed", map[string]kernel.ParamValue{
			"Agency": kernel.RefParam(kernel.NewTextRef("modern.idol.agency."+p.AgencyTier, nil)),
		}), nil)
		return nil
	}
	pc.IdolCareer = &modern.IdolCareerState{
		Active:         true,
		Stage:          modern.IdolStageTrainee,
		AgencyTier:     p.AgencyTier,
		VocalSkill:     p.InitVocal,
		DanceSkill:     p.InitDance,
		TraineeDebtUSD: 250_000, // initial agency onboarding/dorm debt ($2,500)
		LastActionTick: ws.Clock.Tick,
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.idol_trainee_signed", map[string]kernel.ParamValue{
		"Agency": kernel.RefParam(kernel.NewTextRef("modern.idol.agency."+p.AgencyTier, nil)),
	}), nil)
	return nil
}

// --- 2. CmdIdolLifecycleAction (Debut Eval, Comeback/Tour, 7-Yr Renewal, Solo Pivot, Post-Idol Transition) ---

type IdolLifecycleActionPayload struct {
	Mode          string `json:"mode"`                      // debut_eval | comeback_tour | renew_contract | solo_pivot | disband_transition
	PostIdolTrack string `json:"post_idol_track,omitempty"` // acting | producing | business
}

type idolLifecyclePlan struct {
	ActorID       kernel.EntityID
	HHPoolID      kernel.EntityID
	Currency      kernel.ResourceID
	Mode          string
	PostIdolTrack string
	Odds          float64
}

type idolLifecycleActionHandler struct{ eng *Engine }

func (h *idolLifecycleActionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p IdolLifecycleActionPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.IdolCareer == nil || !pc.IdolCareer.Active {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "requires an active idol trainee or artist contract"}
	}
	ic := pc.IdolCareer
	mode := p.Mode
	if mode == "" {
		if ic.Stage == modern.IdolStageTrainee {
			mode = modern.IdolModeDebutEval
		} else {
			mode = modern.IdolModeComebackTour
		}
	}
	postTrack := p.PostIdolTrack
	if postTrack == "" {
		postTrack = modern.IdolPostProducing
	}
	odds := 1.0
	det := true
	switch mode {
	case modern.IdolModeDebutEval:
		if ic.Stage != modern.IdolStageTrainee {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "debut evaluation applies only to idol trainees"}
		}
		if ic.TraineeMonths < 3 && (ic.VocalSkill+ic.DanceSkill)/2 < 50 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "requires 3+ trainee months or vocal/dance average >= 50"}
		}
		odds = modern.ComputeIdolDebutOdds(ic, pc.Innate.Normalized().Charisma)
		det = false
	case modern.IdolModeComebackTour:
		if ic.Stage != modern.IdolStageGroupActive && ic.Stage != modern.IdolStageSoloActive {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "requires debuted group or solo idol status"}
		}
		if ic.LastActionTick > 0 && state.Clock.Tick < ic.LastActionTick+4 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(ic.LastActionTick + 4 - state.Clock.Tick), Detail: "comeback preparation cooldown active"}
		}
		odds = 0.85
		det = false
	case modern.IdolModeRenewContract:
		if ic.Stage != modern.IdolStageGroupActive && ic.Stage != modern.IdolStageSoloActive {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "requires active idol contract"}
		}
		if ic.ContractMonthsLeft > 18 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "7-year contract renewal opens within 18 months of expiry"}
		}
	case modern.IdolModeSoloPivot:
		if ic.Stage != modern.IdolStageGroupActive {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "solo pivot requires active idol group standing"}
		}
		if ic.ComebacksCount < 1 && ic.FanclubSize < 15_000 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "requires 1+ group comeback or 15k fanclub"}
		}
	case modern.IdolModeDisbandTransition:
		switch postTrack {
		case modern.IdolPostActing, modern.IdolPostProducing, modern.IdolPostBusiness:
		default:
			return ActionPlan{}, fmt.Errorf("%w: invalid post_idol_track %q", ErrInvalidCommand, postTrack)
		}
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid idol mode %q", ErrInvalidCommand, mode)
	}
	return ActionPlan{
		CommandType: CmdIdolLifecycleAction,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.cmd.idol_lifecycle_action", nil),
			Before: ic.Stage,
			After:  mode,
			Delta:  fmt.Sprintf("Fans %d", ic.FanclubSize),
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: det, BaseRate: odds, FinalOdds: odds},
		InternalData: idolLifecyclePlan{
			ActorID:       actor.ID,
			HHPoolID:      cc.HouseholdPoolID,
			Currency:      cc.Currency,
			Mode:          mode,
			PostIdolTrack: postTrack,
			Odds:          odds,
		},
	}, nil
}

func (h *idolLifecycleActionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(idolLifecyclePlan)
	if !ok {
		return fmt.Errorf("%w: invalid idol_lifecycle_action plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC || pc.IdolCareer == nil {
		return fmt.Errorf("%w: missing idol state", ErrInvalidCommand)
	}
	ic := pc.IdolCareer
	rng := kernel.SplitRNG(ws.Seed, "idol:"+p.Mode, p.ActorID, ws.Clock.Tick)

	switch p.Mode {
	case modern.IdolModeDebutEval:
		ic.LastActionTick = ws.Clock.Tick
		if rng.Float64() < p.Odds {
			ic.Stage = modern.IdolStageGroupActive
			ic.ContractMonthsLeft = modern.IdolContractTermM
			ic.FanclubSize = max(ic.FanclubSize, int64(8_000))
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+10, -100, 100)
			modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
				ID: fmt.Sprintf("idol_debut:%d", ws.Clock.Tick), Kind: modern.AnchorKindCreative,
				Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID, Tag: "idol_group_debut", Weight: 9,
			})
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.idol_debut_success", nil), nil)
		} else {
			ic.VocalSkill = clampFloat(ic.VocalSkill+3, 0, 100)
			ic.DanceSkill = clampFloat(ic.DanceSkill+3, 0, 100)
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.idol_debut_deferred", nil), nil)
		}
	case modern.IdolModeComebackTour:
		ic.LastActionTick = ws.Clock.Tick
		_, artistUSD, debtPaid, fanGain := modern.ComputeIdolComebackRevenueUSD(ic, actor.BaseStats["core:stat:reputation"], rng.Float64())
		if debtPaid > 0 {
			ic.TraineeDebtUSD = max(kernel.Amount(0), ic.TraineeDebtUSD-debtPaid)
		}
		localPay := convertUSDToLocalAmount(ws, artistUSD, p.Currency)
		if localPay > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, localPay, "idol:comeback_tour", true); err != nil {
				return err
			}
			ic.TouringRevenueUSD += artistUSD
		}
		ic.ComebacksCount++
		ic.FanclubSize += fanGain
		ic.ScrutinyHeat = clampFloat(ic.ScrutinyHeat+8.0, 0, 100)
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4.5, -100, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5.0, 0, 100)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.idol_comeback_complete", map[string]kernel.ParamValue{
			"Amount": kernel.MoneyValParam(localPay, p.Currency),
			"Fans":   kernel.IntParam(ic.FanclubSize),
		}), nil)
	case modern.IdolModeRenewContract:
		ic.ContractMonthsLeft = modern.IdolContractTermM
		ic.LastActionTick = ws.Clock.Tick
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.idol_contract_renewed", nil), nil)
	case modern.IdolModeSoloPivot:
		ic.Stage = modern.IdolStageSoloActive
		ic.ContractMonthsLeft = max(ic.ContractMonthsLeft, 36)
		ic.LastActionTick = ws.Clock.Tick
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+5, -100, 100)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.idol_solo_pivot", nil), nil)
	case modern.IdolModeDisbandTransition:
		ic.Active = false
		ic.Stage = modern.IdolStagePostIdol
		ic.PostIdolTrack = p.PostIdolTrack
		ic.LastActionTick = ws.Clock.Tick
		switch p.PostIdolTrack {
		case modern.IdolPostActing:
			if !slices.Contains(pc.JobBoardDefIDs, "actor_supporting_cast") {
				pc.JobBoardDefIDs = append(pc.JobBoardDefIDs, "actor_supporting_cast")
			}
		case modern.IdolPostProducing:
			if !slices.Contains(pc.JobBoardDefIDs, "idol_solo_producer") {
				pc.JobBoardDefIDs = append(pc.JobBoardDefIDs, "idol_solo_producer")
			}
		}
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4, -100, 100)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.idol_post_transition", map[string]kernel.ParamValue{
			"Track": kernel.RefParam(kernel.NewTextRef("modern.idol.post."+p.PostIdolTrack, nil)),
		}), nil)
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 3. CmdAuditionSymphony (Blind Orchestral Audition -> Section -> Principal -> Concertmaster / Conductor) ---

type AuditionSymphonyPayload struct {
	Instrument string `json:"instrument,omitempty"` // violin | cello | piano | flute | horn | conducting
}

type auditionSymphonyPlan struct {
	ActorID      kernel.EntityID
	Instrument   string
	NextChair    string
	NextTier     string
	Conservatory bool
	Odds         float64
	StipendUSD   kernel.Amount
}

type auditionSymphonyHandler struct{ eng *Engine }

func (h *auditionSymphonyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AuditionSymphonyPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "symphony auditions require age 16+"}
	}
	if pc.Symphony != nil && pc.Symphony.LastAuditionTick > 0 && state.Clock.Tick < pc.Symphony.LastAuditionTick+6 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(pc.Symphony.LastAuditionTick + 6 - state.Clock.Tick), Detail: "symphony audition cooldown active"}
	}
	hob := h.eng.actorHobbies(state, actor)
	musicSk := modern.HobbySkill(hob, modern.HobbyMusic)
	hasConservatory := false
	for _, deg := range pc.EarnedDegrees {
		if deg.MajorID == "arts_media_journalism" || deg.MajorID == "humanities_languages" {
			hasConservatory = true
			break
		}
	}
	if musicSk < 40 && !hasConservatory {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.music_40", Detail: "requires music hobby skill >= 40 or conservatory degree"}
	}
	if (pc.Symphony == nil || !pc.Symphony.Active) && modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, modern.SymphonyActiveBWCost) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "exceeds physical bandwidth ceiling"}
	}
	inst := p.Instrument
	if inst == "" && pc.Symphony != nil && pc.Symphony.Instrument != "" {
		inst = pc.Symphony.Instrument
	}
	if inst == "" {
		inst = "violin"
	}
	curChair := ""
	curTier := modern.SymphonyTierRegional
	if pc.Symphony != nil && pc.Symphony.Active {
		curChair = pc.Symphony.ChairRank
		curTier = pc.Symphony.OrchestraTier
	}
	nextChair := modern.SymphonyNextChair(curChair)
	nextTier := curTier
	switch curChair {
	case modern.SymphonyChairPrincipal:
		nextTier = modern.SymphonyTierNational
	case modern.SymphonyChairConcertmaster, modern.SymphonyChairSoloist:
		nextTier = modern.SymphonyTierWorld
	}
	lat := modern.EffectiveLatentAptitudes(pc, state.Seed, actor.ID)
	odds := modern.ComputeSymphonyAuditionOdds(musicSk, hasConservatory, lat.Aesthetic, curChair)
	stipend := modern.SymphonyMonthlyStipendFor(nextChair, nextTier)
	return ActionPlan{
		CommandType: CmdAuditionSymphony,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", actor.BaseStats["core:stat:stress"]),
			After:  fmt.Sprintf("%.0f", clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)),
			Delta:  "+3",
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: false, BaseRate: odds, FinalOdds: odds},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.cmd.audition_symphony", nil),
			Before: curChair,
			After:  nextChair,
			Delta:  formatMoneyShort(stipend, state.ReserveCurrency()) + "/m",
		}},
		InternalData: auditionSymphonyPlan{
			ActorID:      actor.ID,
			Instrument:   inst,
			NextChair:    nextChair,
			NextTier:     nextTier,
			Conservatory: hasConservatory,
			Odds:         odds,
			StipendUSD:   stipend,
		},
	}, nil
}

func (h *auditionSymphonyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(auditionSymphonyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid audition_symphony plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
	if pc.Symphony == nil {
		pc.Symphony = &modern.SymphonyCareerState{Instrument: p.Instrument}
	}
	pc.Symphony.LastAuditionTick = ws.Clock.Tick
	rng := kernel.SplitRNG(ws.Seed, "symphony:audition", p.ActorID, ws.Clock.Tick)
	if rng.Float64() >= p.Odds {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.symphony_audition_missed", nil), nil)
		return nil
	}
	pc.Symphony.Active = true
	pc.Symphony.Instrument = p.Instrument
	pc.Symphony.ChairRank = p.NextChair
	pc.Symphony.OrchestraTier = p.NextTier
	pc.Symphony.ConservatoryBonus = p.Conservatory
	pc.Symphony.AuditionsPassed++
	pc.Symphony.MonthlyStipendUSD = p.StipendUSD
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+6, -100, 100)
	if p.NextChair == modern.SymphonyChairConcertmaster || p.NextChair == modern.SymphonyChairConductor {
		modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
			ID: fmt.Sprintf("symphony:%s:%d", p.NextChair, ws.Clock.Tick), Kind: modern.AnchorKindCreative,
			Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID, Tag: "symphony_" + p.NextChair, Weight: 8,
		})
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.symphony_chair_won", map[string]kernel.ParamValue{
		"Chair": kernel.RefParam(kernel.NewTextRef("modern.symphony.chair."+p.NextChair, nil)),
		"Tier":  kernel.RefParam(kernel.NewTextRef("modern.symphony.tier."+p.NextTier, nil)),
	}), nil)
	return nil
}

// --- 4. CmdEnterProDraft (Regional Pro Team Leagues: MLB/NPB/KBO, NFL, NBA/EuroLeague, NHL/KHL, Soccer Pyramid) ---

type EnterProDraftPayload struct {
	LeagueID string `json:"league_id"` // mlb | npb | kbo | nfl | nba | euroleague | nhl | khl | soccer_pyramid
}

type enterProDraftPlan struct {
	ActorID   kernel.EntityID
	Spec      modern.ProTeamLeagueSpec
	ClubID    string
	Odds      float64
	AnnualUSD kernel.Amount
}

type enterProDraftHandler struct{ eng *Engine }

func (h *enterProDraftHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EnterProDraftPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	leagueID := p.LeagueID
	if leagueID == "" {
		leagueID = modern.ProLeagueSoccerPyramid
	}
	spec, ok := modern.LookupProTeamLeague(leagueID)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown pro team league %q", ErrInvalidCommand, leagueID)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	cityDefID := "metro"
	if cEnt := state.Entities.Get(pc.ResidenceCityID); cEnt != nil && cEnt.DefID != "" {
		cityDefID = cEnt.DefID
	}
	if pc.AgeYears < spec.MinDraftAge || pc.AgeYears > spec.MaxDraftAge {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: spec.MinDraftAge,
			MaxAge: spec.MaxDraftAge,
			Detail: fmt.Sprintf("pro draft window is ages %d-%d", spec.MinDraftAge, spec.MaxDraftAge),
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot enter pro draft while incarcerated"}
	}
	if until := pc.CommandCooldowns["sports:draft"]; until > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(until - state.Clock.Tick), Detail: "draft cooldown active"}
	}
	hob := h.eng.actorHobbies(state, actor)
	spSk := modern.HobbyMaxSkillInDomain(hob, modern.HobbyDomainSports)
	if spSk < 55 && (pc.SportsProfile == nil || !pc.SportsProfile.Active) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.sports_55", Detail: "requires sports hobby skill >= 55 or active pro profile"}
	}
	if (pc.SportsProfile == nil || !pc.SportsProfile.Active) && modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, modern.SportsActiveBWCost) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "exceeds physical bandwidth ceiling"}
	}
	phys := pc.Innate.Normalized().Physique
	odds := clampFloat(0.32+(spSk-55)*0.011+float64(phys-10)*0.025, 0.16, 0.90)
	clubID := modern.DefaultLocalClubID(cityDefID, spec.Sport)
	return ActionPlan{
		CommandType: CmdEnterProDraft,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", actor.BaseStats["core:stat:stress"]),
			After:  fmt.Sprintf("%.0f", clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)),
			Delta:  "+4",
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: false, BaseRate: odds, FinalOdds: odds},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.cmd.enter_pro_draft", nil),
			Before: "-",
			After:  spec.ID,
			Delta:  formatMoneyShort(spec.RookieAnnualUSD, state.ReserveCurrency()) + "/y",
		}},
		InternalData: enterProDraftPlan{
			ActorID:   actor.ID,
			Spec:      spec,
			ClubID:    clubID,
			Odds:      odds,
			AnnualUSD: spec.RookieAnnualUSD,
		},
	}, nil
}

func (h *enterProDraftHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enterProDraftPlan)
	if !ok {
		return fmt.Errorf("%w: invalid enter_pro_draft plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
	setPersonCooldown(&pc, "sports:draft", ws.Clock.Tick+12)
	rng := kernel.SplitRNG(ws.Seed, "sports:draft", p.ActorID, ws.Clock.Tick)
	if rng.Float64() >= p.Odds {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.pro_draft_undrafted", map[string]kernel.ParamValue{
			"League": kernel.RefParam(kernel.NewTextRef("modern.sports.pro_league."+p.Spec.ID, nil)),
		}), nil)
		return nil
	}
	if pc.SportsProfile == nil {
		pc.SportsProfile = &modern.SportsCareerState{}
	}
	sp := pc.SportsProfile
	sp.Active = true
	sp.Retired = false
	sp.DisciplineID = modern.SportDisciplineTeamCircuit
	sp.LeagueID = modern.SportLeagueNational
	sp.ProTeamLeagueID = p.Spec.ID
	sp.TeamClubID = p.ClubID
	sp.ContractYearsLeft = 3
	sp.ContractAnnualUSD = p.AnnualUSD
	if sp.DivisionRank == 0 {
		sp.DivisionRank = 45
	}
	if p.Spec.HasPromoRelegation {
		sp.PyramidTier = 2 // debut in 2nd division with promotion/relegation race
	}
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+8, -100, 100)
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID: fmt.Sprintf("pro_draft:%s:%d", p.Spec.ID, ws.Clock.Tick), Kind: modern.AnchorKindCareer,
		Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID, Tag: "pro_draft_" + p.Spec.ID, Weight: 8,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.pro_draft_selected", map[string]kernel.ParamValue{
		"League": kernel.RefParam(kernel.NewTextRef("modern.sports.pro_league."+p.Spec.ID, nil)),
		"Amount": kernel.MoneyValParam(p.AnnualUSD, ws.ReserveCurrency()),
	}), nil)
	return nil
}

// --- 5. CmdNegotiateSportsContract (Free Agency / Transfer / Playoff Renewal / Promotion-Relegation) ---

type NegotiateSportsContractPayload struct {
	Mode string `json:"mode,omitempty"` // renew | transfer | playoff_push
}

type negotiateSportsContractPlan struct {
	ActorID      kernel.EntityID
	Mode         string
	NewAnnualUSD kernel.Amount
	NewYears     int
	NextPyramid  int
	BecomeLegend bool
}

type negotiateSportsContractHandler struct{ eng *Engine }

func (h *negotiateSportsContractHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p NegotiateSportsContractPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.SportsProfile == nil || !pc.SportsProfile.Active || pc.SportsProfile.Retired || pc.SportsProfile.ProTeamLeagueID == "" {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "requires an active pro team league contract"}
	}
	sp := pc.SportsProfile
	if until := pc.CommandCooldowns["sports:contract"]; until > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(until - state.Clock.Tick), Detail: "contract negotiation cooldown active"}
	}
	spec, ok := modern.LookupProTeamLeague(sp.ProTeamLeagueID)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown league %q", ErrInvalidCommand, sp.ProTeamLeagueID)
	}
	mode := p.Mode
	if mode == "" {
		mode = "renew"
	}
	peak := modern.ComputeAthleticPeakFactor(pc.AgeYears, float64(pc.Innate.Normalized().Physique), sp.PeakWear)
	rankBoost := 1.0
	if sp.DivisionRank > 0 && sp.DivisionRank <= 10 {
		rankBoost = 2.2
	} else if sp.DivisionRank > 0 && sp.DivisionRank <= 25 {
		rankBoost = 1.5
	}
	modeMult := 1.0
	if mode == "transfer" {
		modeMult = 1.15
	}
	annual := kernel.Amount(math.Round(float64(spec.RookieAnnualUSD) * rankBoost * peak * modeMult))
	if annual < spec.RookieAnnualUSD {
		annual = spec.RookieAnnualUSD
	}
	if annual > spec.MaxAnnualUSD {
		annual = spec.MaxAnnualUSD
	}
	nextTier := sp.PyramidTier
	if spec.HasPromoRelegation && sp.Wins >= 2 && nextTier > 1 {
		nextTier--
	}
	becomeLegend := sp.PlayoffRuns >= 2 || sp.ChampionshipTitles >= 1 || sp.Wins >= 5
	return ActionPlan{
		CommandType: CmdNegotiateSportsContract,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.cmd.negotiate_sports_contract", nil),
			Before: formatMoneyShort(sp.ContractAnnualUSD, state.ReserveCurrency()) + "/y",
			After:  formatMoneyShort(annual, state.ReserveCurrency()) + "/y",
			Delta:  "3y (" + mode + ")",
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData: negotiateSportsContractPlan{
			ActorID:      actor.ID,
			Mode:         mode,
			NewAnnualUSD: annual,
			NewYears:     3,
			NextPyramid:  nextTier,
			BecomeLegend: becomeLegend,
		},
	}, nil
}

func (h *negotiateSportsContractHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(negotiateSportsContractPlan)
	if !ok {
		return fmt.Errorf("%w: invalid negotiate_sports_contract plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC || pc.SportsProfile == nil {
		return fmt.Errorf("%w: missing sports profile", ErrInvalidCommand)
	}
	sp := pc.SportsProfile
	sp.ContractAnnualUSD = p.NewAnnualUSD
	sp.ContractYearsLeft = p.NewYears
	sp.PlayoffRuns++
	if p.NextPyramid > 0 {
		sp.PyramidTier = p.NextPyramid
	}
	if p.BecomeLegend && !sp.FranchiseLegend {
		sp.FranchiseLegend = true
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+8, -100, 100)
	}
	setPersonCooldown(&pc, "sports:contract", ws.Clock.Tick+12)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.sports_contract_signed", map[string]kernel.ParamValue{
		"League": kernel.RefParam(kernel.NewTextRef("modern.sports.pro_league."+sp.ProTeamLeagueID, nil)),
		"Amount": kernel.MoneyValParam(p.NewAnnualUSD, ws.ReserveCurrency()),
	}), nil)
	return nil
}

// --- 6. CmdCompeteOlympics (Quadrennial 48m Olympic & Paralympic Games + Country Medallist Pensions) ---

type CompeteOlympicsPayload struct {
	DisciplineID string `json:"discipline_id,omitempty"`
	Paralympic   bool   `json:"paralympic,omitempty"`
}

type competeOlympicsPlan struct {
	ActorID      kernel.EntityID
	TreasuryID   kernel.EntityID
	HHPoolID     kernel.EntityID
	Currency     kernel.ResourceID
	CountryISO3  string
	DisciplineID string
	Paralympic   bool
	Cycle        int
	MedalOdds    float64
}

type competeOlympicsHandler struct{ eng *Engine }

func (h *competeOlympicsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CompeteOlympicsPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 15 || pc.AgeYears > 44 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 15, MaxAge: 44, Detail: "Olympic/Paralympic trials require age 15-44"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot compete while incarcerated"}
	}
	cycle := int(state.Clock.Tick/modern.OlympicsCycleMonths) + 1
	if pc.SportsProfile != nil && pc.SportsProfile.LastOlympicsCycle >= cycle {
		rem := int(kernel.Tick(cycle*modern.OlympicsCycleMonths) - state.Clock.Tick)
		if rem < 1 {
			rem = 1
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: rem,
			Detail:         "already competed in current quadrennial Olympic cycle",
		}
	}
	hob := h.eng.actorHobbies(state, actor)
	disc := p.DisciplineID
	if disc == "" && pc.SportsProfile != nil && modern.IsOlympicDiscipline(pc.SportsProfile.DisciplineID) {
		disc = pc.SportsProfile.DisciplineID
	}
	if disc == "" {
		disc = modern.SportDisciplineSwimming
	}
	if !modern.IsOlympicDiscipline(disc) {
		return ActionPlan{}, fmt.Errorf("%w: discipline %q is not an Olympic/Paralympic event", ErrInvalidCommand, disc)
	}
	spSk := modern.HobbyMaxSkillInDomain(hob, modern.HobbyDomainSports)
	hasPro := pc.SportsProfile != nil && pc.SportsProfile.Active
	if spSk < 60 && !hasPro {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.sports_60", Detail: "requires sports skill >= 60 or active pro athlete standing"}
	}
	isPara := p.Paralympic || (pc.Disability != nil && (pc.Disability.MobilityGMFCS > 0 || pc.Disability.VisionTier != "" || pc.Disability.HearingTier != ""))
	peak := modern.ComputeAthleticPeakFactorForDiscipline(disc, pc.AgeYears, float64(pc.Innate.Normalized().Physique), 0)
	if pc.SportsProfile != nil {
		peak = modern.ComputeAthleticPeakFactorForDiscipline(disc, pc.AgeYears, float64(pc.Innate.Normalized().Physique), pc.SportsProfile.PeakWear)
	}
	medalOdds := clampFloat(0.24+(spSk-60)*0.01+(peak-0.85)*0.40, 0.14, 0.82)
	return ActionPlan{
		CommandType: CmdCompeteOlympics,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", actor.BaseStats["core:stat:stress"]),
			After:  fmt.Sprintf("%.0f", clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)),
			Delta:  "+6",
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: false, BaseRate: medalOdds, FinalOdds: medalOdds},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.cmd.compete_olympics", nil),
			Before: fmt.Sprintf("Cycle %d", cycle),
			After:  "Podium",
			Delta:  "Medal + National Pension",
		}},
		InternalData: competeOlympicsPlan{
			ActorID:      actor.ID,
			TreasuryID:   cc.TreasuryID,
			HHPoolID:     cc.HouseholdPoolID,
			Currency:     cc.Currency,
			CountryISO3:  cc.ISO3,
			DisciplineID: disc,
			Paralympic:   isPara,
			Cycle:        cycle,
			MedalOdds:    medalOdds,
		},
	}, nil
}

func (h *competeOlympicsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(competeOlympicsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid compete_olympics plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
	if pc.SportsProfile == nil {
		pc.SportsProfile = &modern.SportsCareerState{Active: true, DisciplineID: p.DisciplineID, DivisionRank: 25}
	}
	sp := pc.SportsProfile
	sp.LastOlympicsCycle = p.Cycle

	rng := kernel.SplitRNG(ws.Seed, "sports:olympics", p.ActorID, ws.Clock.Tick)
	roll := rng.Float64()
	if roll >= p.MedalOdds {
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4, -100, 100)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.olympics_finalist", map[string]kernel.ParamValue{
			"Discipline": kernel.RefParam(kernel.NewTextRef("modern.sports.discipline."+p.DisciplineID, nil)),
		}), nil)
		return nil
	}

	medal := "bronze"
	switch {
	case roll < p.MedalOdds*0.28:
		medal = "gold"
		sp.OlympicGold++
	case roll < p.MedalOdds*0.62:
		medal = "silver"
		sp.OlympicSilver++
	default:
		sp.OlympicBronze++
	}
	if p.Paralympic {
		sp.ParalympicMedals++
	}
	rew := modern.ComputeOlympicMedalReward(p.CountryISO3, medal, sp.OlympicPensionPoints)
	sp.OlympicPensionPoints += rew.PensionPointsAdd
	if rew.MonthlyStipendUSD > sp.OlympicPensionMonthlyUSD {
		sp.OlympicPensionMonthlyUSD = rew.MonthlyStipendUSD
	}
	payerID := p.TreasuryID
	if payerID == 0 {
		payerID = p.HHPoolID
	}
	bonusLocal := convertUSDToLocalAmount(ws, rew.OneTimeBonusUSD, p.Currency)
	if bonusLocal > 0 && payerID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, payerID, p.ActorID, p.Currency, bonusLocal, "sports:olympic_medal_bonus", true); err != nil {
			return err
		}
		sp.LifetimePurseUSD += rew.OneTimeBonusUSD
	}
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+14, -100, 100)
	anchorTag := "olympic_" + medal
	if p.Paralympic {
		anchorTag = "paralympic_" + medal
	}
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID: fmt.Sprintf("%s:%d", anchorTag, ws.Clock.Tick), Kind: modern.AnchorKindCareer,
		Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID, Tag: anchorTag, Weight: 10,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	chronKey := "modern.chron.olympics_medal_won"
	if p.Paralympic {
		chronKey = "modern.chron.paralympics_medal_won"
	}
	ctx.RecordChronicle("career", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
		"Medal":      kernel.RefParam(kernel.NewTextRef("modern.sports.medal."+medal, nil)),
		"Discipline": kernel.RefParam(kernel.NewTextRef("modern.sports.discipline."+p.DisciplineID, nil)),
		"Amount":     kernel.MoneyValParam(bonusLocal, p.Currency),
	}), nil)
	return nil
}

// --- 7. CmdCompeteBoardTournament (Chess Elo / FM-Super-GM & Go/Baduk 1-Dan..9-Dan) ---

type CompeteBoardTournamentPayload struct {
	Game string `json:"game,omitempty"` // chess | go_baduk
	Tier string `json:"tier,omitempty"` // local | national | international | title_match
}

type competeBoardPlan struct {
	ActorID    kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	Game       string
	Spec       modern.BoardTournamentSpec
	FeeLocal   kernel.Amount
	PrizeLocal kernel.Amount
	WinOdds    float64
}

type competeBoardTournamentHandler struct{ eng *Engine }

func (h *competeBoardTournamentHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CompeteBoardTournamentPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 10 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 10, Detail: "board tournaments require age 10+"}
	}
	if pc.BoardGames != nil && pc.BoardGames.LastBoardCompTick > 0 && state.Clock.Tick < pc.BoardGames.LastBoardCompTick+3 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(pc.BoardGames.LastBoardCompTick + 3 - state.Clock.Tick), Detail: "board tournament cooldown active"}
	}
	game := p.Game
	if game == "" {
		game = modern.BoardGameChess
	}
	if game != modern.BoardGameChess && game != modern.BoardGameGo {
		return ActionPlan{}, fmt.Errorf("%w: invalid board game %q", ErrInvalidCommand, game)
	}
	tier := p.Tier
	if tier == "" {
		tier = modern.BoardTierLocal
	}
	spec, ok := modern.LookupBoardTournamentSpec(tier)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid board tournament tier %q", ErrInvalidCommand, tier)
	}
	hob := h.eng.actorHobbies(state, actor)
	sk := modern.HobbySkill(hob, game)
	if sk < spec.MinSkill {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.board_skill",
			Detail:    fmt.Sprintf("%s %s tournament requires skill >= %.0f", game, tier, spec.MinSkill),
		}
	}
	feeLocal := convertUSDToLocalAmount(state, spec.EntryFeeUSD, cc.Currency)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	if bal < feeLocal {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency, Detail: "insufficient cash for tournament entry fee"}
	}
	prizeLocal := convertUSDToLocalAmount(state, spec.BasePrizeUSD, cc.Currency)
	winOdds := clampFloat(0.36+(sk-spec.MinSkill)*0.012+float64(pc.Innate.Normalized().Intellect-10)*0.018, 0.16, 0.88)
	return ActionPlan{
		CommandType: CmdCompeteBoardTournament,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: formatMoneyShort(bal, cc.Currency),
			After:  formatMoneyShort(bal-feeLocal, cc.Currency),
			Delta:  "-" + formatMoneyShort(feeLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: false, BaseRate: winOdds, FinalOdds: winOdds},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.prize", nil),
			Before: game,
			After:  formatMoneyShort(prizeLocal, cc.Currency),
			Delta:  "Elo/Dan +",
		}},
		InternalData: competeBoardPlan{
			ActorID:    actor.ID,
			HHPoolID:   cc.HouseholdPoolID,
			Currency:   cc.Currency,
			Game:       game,
			Spec:       spec,
			FeeLocal:   feeLocal,
			PrizeLocal: prizeLocal,
			WinOdds:    winOdds,
		},
	}, nil
}

func (h *competeBoardTournamentHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(competeBoardPlan)
	if !ok {
		return fmt.Errorf("%w: invalid compete_board_tournament plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.FeeLocal, "board:entry_fee", false); err != nil {
			return err
		}
	}
	if pc.BoardGames == nil {
		pc.BoardGames = &modern.BoardGameRatingState{}
	}
	bg := pc.BoardGames
	bg.LastBoardCompTick = ws.Clock.Tick
	rng := kernel.SplitRNG(ws.Seed, "board:"+p.Game, p.ActorID, ws.Clock.Tick)
	won := rng.Float64() < p.WinOdds

	if p.Game == modern.BoardGameChess {
		if bg.ChessElo == 0 {
			bg.ChessElo = 1500
		}
		bg.ChessTournaments++
		score := 0.25
		if won {
			score = 1.0
		}
		delta := modern.ComputeEloDelta(bg.ChessElo, p.Spec.TargetElo, score)
		if won && p.Spec.TargetElo > bg.ChessElo {
			// Accelerated tournament norm jump when outperforming stronger international/title fields.
			jump := (p.Spec.TargetElo - bg.ChessElo) / 3
			if jump > delta {
				delta = jump
			}
		}
		bg.ChessElo = kernel.ClampInt(bg.ChessElo+delta, 1000, 2850)
		if bg.ChessElo > bg.ChessPeakElo {
			bg.ChessPeakElo = bg.ChessElo
		}
		bg.ChessTitle = modern.ChessTitleForElo(bg.ChessPeakElo)
		if won {
			bg.ChessTitlesWon++
		}
	} else {
		bg.GoTournaments++
		if bg.GoRank == "" {
			bg.GoRank = "insei"
		}
		if won {
			if bg.GoDan < p.Spec.TargetGoDan {
				bg.GoDan = min(9, bg.GoDan+1)
			}
			if p.Spec.Tier == modern.BoardTierTitleMatch {
				bg.GoTitleMatchesWon++
			}
		}
		bg.GoRank = modern.GoRankForDan(bg.GoDan, true)
	}

	if won && p.PrizeLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, p.PrizeLocal, "board:tournament_prize", true); err != nil {
			return err
		}
		bg.LifetimePrizeUSD += p.Spec.BasePrizeUSD
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4, -100, 100)
		if (p.Game == modern.BoardGameChess && (bg.ChessTitle == "GM" || bg.ChessTitle == "Super-GM")) ||
			(p.Game == modern.BoardGameGo && bg.GoDan >= 9) {
			modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
				ID: fmt.Sprintf("board_master:%s:%d", p.Game, ws.Clock.Tick), Kind: modern.AnchorKindCareer,
				Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID, Tag: "board_master_" + p.Game, Weight: 9,
			})
		}
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	chronKey := "modern.chron.board_tournament_played"
	if won {
		chronKey = "modern.chron.board_tournament_won"
	}
	ctx.RecordChronicle("hobby", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
		"Game": kernel.RefParam(kernel.NewTextRef("modern.hobby.discipline."+p.Game, nil)),
	}), nil)
	return nil
}

// --- 8. CmdAdoptFavoriteClub (Local Sports Team Fandom + Season Ticket Toggle) ---

type AdoptFavoriteClubPayload struct {
	Sport               string `json:"sport,omitempty"` // football | basketball | baseball | ice_hockey
	InheritedFromFamily bool   `json:"inherited_from_family,omitempty"`
	SeasonTicket        *bool  `json:"season_ticket,omitempty"`
}

type adoptFavoriteClubPlan struct {
	ActorID             kernel.EntityID
	ClubID              string
	Sport               string
	CityDefID           string
	CountryISO3         string
	InheritedFromFamily bool
	SeasonTicket        bool
}

type adoptFavoriteClubHandler struct{ eng *Engine }

func (h *adoptFavoriteClubHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AdoptFavoriteClubPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	cityDefID := "metro"
	if cEnt := state.Entities.Get(pc.ResidenceCityID); cEnt != nil && cEnt.DefID != "" {
		cityDefID = cEnt.DefID
	}
	if pc.AgeYears < 6 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 6, Detail: "fandom available from age 6"}
	}
	sport := p.Sport
	if sport == "" && pc.FavoriteClub != nil && pc.FavoriteClub.Sport != "" {
		sport = pc.FavoriteClub.Sport
	}
	if sport == "" {
		sport = modern.ClubSportFootball
	}
	switch sport {
	case modern.ClubSportFootball, modern.ClubSportBasketball, modern.ClubSportBaseball, modern.ClubSportIceHockey:
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid club sport %q", ErrInvalidCommand, sport)
	}
	clubID := modern.DefaultLocalClubID(cityDefID, sport)
	stActive := false
	if pc.FavoriteClub != nil {
		stActive = pc.FavoriteClub.SeasonTicketActive
	}
	if p.SeasonTicket != nil {
		stActive = *p.SeasonTicket
	}
	if stActive && pc.AgeYears < 18 {
		stActive = false
	}
	return ActionPlan{
		CommandType: CmdAdoptFavoriteClub,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.cmd.adopt_favorite_club", nil),
			Before: "-",
			After:  strings.ToUpper(clubID),
			Delta:  sport,
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData: adoptFavoriteClubPlan{
			ActorID:             actor.ID,
			ClubID:              clubID,
			Sport:               sport,
			CityDefID:           cityDefID,
			CountryISO3:         cc.ISO3,
			InheritedFromFamily: p.InheritedFromFamily,
			SeasonTicket:        stActive,
		},
	}, nil
}

func (h *adoptFavoriteClubHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(adoptFavoriteClubPlan)
	if !ok {
		return fmt.Errorf("%w: invalid adopt_favorite_club plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if pc.FavoriteClub == nil || pc.FavoriteClub.ClubID != p.ClubID {
		pc.FavoriteClub = &modern.FavoriteClubState{
			ClubID:              p.ClubID,
			Sport:               p.Sport,
			CityDefID:           p.CityDefID,
			CountryISO3:         p.CountryISO3,
			InheritedFromFamily: p.InheritedFromFamily,
			SeasonTicketActive:  p.SeasonTicket,
		}
	} else {
		pc.FavoriteClub.SeasonTicketActive = p.SeasonTicket
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("hobby", kernel.NewTextRef("modern.chron.favorite_club_adopted", map[string]kernel.ParamValue{
		"Club": kernel.StrParam(strings.ToUpper(p.ClubID)),
	}), nil)
	return nil
}

// --- 9. CmdAttendClubMatch (Derby / Championship Fandom Beat with Friends & Family) ---

type AttendClubMatchPayload struct {
	WithFriends bool   `json:"with_friends,omitempty"`
	MatchKind   string `json:"match_kind,omitempty"` // home | derby | championship
}

type attendClubMatchPlan struct {
	ActorID     kernel.EntityID
	HHPoolID    kernel.EntityID
	Currency    kernel.ResourceID
	TicketLocal kernel.Amount
	WithFriends bool
	MatchKind   string
}

type attendClubMatchHandler struct{ eng *Engine }

func (h *attendClubMatchHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AttendClubMatchPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.FavoriteClub == nil || pc.FavoriteClub.ClubID == "" {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "adopt a favorite local club first"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot attend matches while incarcerated"}
	}
	if pc.FavoriteClub.LastMatchTick > 0 && state.Clock.Tick < pc.FavoriteClub.LastMatchTick+3 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(pc.FavoriteClub.LastMatchTick + 3 - state.Clock.Tick), Detail: "match attendance cooldown active"}
	}
	kind := p.MatchKind
	if kind == "" {
		kind = "derby"
	}
	ticketUSD := kernel.Amount(6_500) // $65 match ticket
	if kind == "championship" {
		ticketUSD = 18_000
	}
	if pc.FavoriteClub.SeasonTicketActive {
		ticketUSD = 0
	}
	ticketLocal := convertUSDToLocalAmount(state, ticketUSD, cc.Currency)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	if ticketLocal > 0 && bal < ticketLocal {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: ticketLocal, RequiredCcy: cc.Currency, Detail: "insufficient cash for match ticket"}
	}
	// AUD-13: Elo win-probability model replacing hardcoded 0.52 magic float.
	clubElo := 1500.0 + float64(min(pc.FavoriteClub.MatchesAttended, 40))*2.0 + float64(pc.FavoriteClub.ChampionshipsWitnessed)*18.0
	if p.WithFriends {
		clubElo += 12.0 // home-crowd morale boost
	}
	oppElo := 1500.0
	if kind == "championship" {
		oppElo = 1560.0
	}
	winProb := clampFloat(1.0/(1.0+math.Pow(10.0, (oppElo-clubElo)/400.0)), 0.25, 0.78)
	return ActionPlan{
		CommandType: CmdAttendClubMatch,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: formatMoneyShort(bal, cc.Currency),
			After:  formatMoneyShort(bal-ticketLocal, cc.Currency),
			Delta:  "-" + formatMoneyShort(ticketLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: false, BaseRate: winProb, FinalOdds: winProb},
		InternalData: attendClubMatchPlan{
			ActorID:     actor.ID,
			HHPoolID:    cc.HouseholdPoolID,
			Currency:    cc.Currency,
			TicketLocal: ticketLocal,
			WithFriends: p.WithFriends,
			MatchKind:   kind,
		},
	}, nil
}

func (h *attendClubMatchHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(attendClubMatchPlan)
	if !ok {
		return fmt.Errorf("%w: invalid attend_club_match plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC || pc.FavoriteClub == nil {
		return fmt.Errorf("%w: missing favorite club", ErrInvalidCommand)
	}
	if p.TicketLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.TicketLocal, "fandom:match_ticket", false); err != nil {
			return err
		}
	}
	fc := pc.FavoriteClub
	clubElo := 1500.0 + float64(min(fc.MatchesAttended, 40))*2.0 + float64(fc.ChampionshipsWitnessed)*18.0
	if p.WithFriends {
		clubElo += 12.0
	}
	oppElo := 1500.0
	if p.MatchKind == "championship" {
		oppElo = 1560.0
	}
	winProb := clampFloat(1.0/(1.0+math.Pow(10.0, (oppElo-clubElo)/400.0)), 0.25, 0.78)
	fc.MatchesAttended++
	fc.LastMatchTick = ws.Clock.Tick
	rng := kernel.SplitRNG(ws.Seed, "fandom:match", p.ActorID, ws.Clock.Tick)
	won := rng.Float64() < winProb
	if won {
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-6.0, 0, 100)
		if p.MatchKind == "championship" {
			fc.ChampionshipsWitnessed++
			modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
				ID: fmt.Sprintf("fandom_title:%s:%d", fc.ClubID, ws.Clock.Tick), Kind: modern.AnchorKindFamily,
				Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID, Tag: "club_championship_" + fc.ClubID, Weight: 7,
			})
		}
	} else {
		fc.HeartbreaksWitnessed++
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2.0, 0, 100)
	}
	// Shared joy/heartbreak deepens local friend & family bonds.
	for _, edge := range ws.Graph.Outgoing(p.ActorID, kernel.RelFriend) {
		edge.Strength = clampFloat(edge.Strength+3.0, 0, 100)
		break
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	chronKey := "modern.chron.club_match_heartbreak"
	if won {
		chronKey = "modern.chron.club_match_win"
	}
	ctx.RecordChronicle("hobby", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
		"Club": kernel.StrParam(strings.ToUpper(fc.ClubID)),
	}), nil)
	return nil
}

// --- Read View Structs & Builders for Performing Arts (Idol / Symphony), Pro Leagues, Olympics, Go/Chess & Fandom ---

type IdolCareerView struct {
	Active             bool          `json:"active"`
	Stage              string        `json:"stage,omitempty"`
	StageLabel         string        `json:"stage_label,omitempty"`
	AgencyTier         string        `json:"agency_tier,omitempty"`
	AgencyLabel        string        `json:"agency_label,omitempty"`
	VocalSkill         float64       `json:"vocal_skill,omitempty"`
	DanceSkill         float64       `json:"dance_skill,omitempty"`
	TraineeDebtUSD     kernel.Amount `json:"trainee_debt_usd,omitempty"`
	TraineeMonths      int           `json:"trainee_months,omitempty"`
	ContractMonthsLeft int           `json:"contract_months_left,omitempty"`
	FanclubSize        int64         `json:"fanclub_size,omitempty"`
	ComebacksCount     int           `json:"comebacks_count,omitempty"`
	TouringRevenueUSD  kernel.Amount `json:"touring_revenue_usd,omitempty"`
	ScrutinyHeat       float64       `json:"scrutiny_heat,omitempty"`
	PostIdolTrack      string        `json:"post_idol_track,omitempty"`
	CanAudition        bool          `json:"can_audition"`
	CanDebut           bool          `json:"can_debut"`
	CanComeback        bool          `json:"can_comeback"`
}

type SymphonyCareerView struct {
	Active              bool          `json:"active"`
	ChairRank           string        `json:"chair_rank,omitempty"`
	ChairLabel          string        `json:"chair_label,omitempty"`
	Instrument          string        `json:"instrument,omitempty"`
	OrchestraTier       string        `json:"orchestra_tier,omitempty"`
	TierLabel           string        `json:"tier_label,omitempty"`
	AuditionsPassed     int           `json:"auditions_passed,omitempty"`
	ConcertsPlayed      int           `json:"concerts_played,omitempty"`
	ConservatoryBonus   bool          `json:"conservatory_bonus,omitempty"`
	MonthlyStipendUSD   kernel.Amount `json:"monthly_stipend_usd,omitempty"`
	LifetimeEarningsUSD kernel.Amount `json:"lifetime_earnings_usd,omitempty"`
	CanAudition         bool          `json:"can_audition"`
}

type BoardGamesView struct {
	ChessElo          int           `json:"chess_elo,omitempty"`
	ChessPeakElo      int           `json:"chess_peak_elo,omitempty"`
	ChessTitle        string        `json:"chess_title,omitempty"`
	ChessTournaments  int           `json:"chess_tournaments,omitempty"`
	GoRank            string        `json:"go_rank,omitempty"`
	GoDan             int           `json:"go_dan,omitempty"`
	GoTournaments     int           `json:"go_tournaments,omitempty"`
	GoTitleMatchesWon int           `json:"go_title_matches_won,omitempty"`
	LifetimePrizeUSD  kernel.Amount `json:"lifetime_prize_usd,omitempty"`
}

type FavoriteClubView struct {
	ClubID                 string `json:"club_id,omitempty"`
	Sport                  string `json:"sport,omitempty"`
	InheritedFromFamily    bool   `json:"inherited_from_family,omitempty"`
	SeasonTicketActive     bool   `json:"season_ticket_active,omitempty"`
	MatchesAttended        int    `json:"matches_attended,omitempty"`
	ChampionshipsWitnessed int    `json:"championships_witnessed,omitempty"`
	HeartbreaksWitnessed   int    `json:"heartbreaks_witnessed,omitempty"`
	LoyaltyYears           int    `json:"loyalty_years,omitempty"`
}

type ProTeamLeagueOptionView struct {
	ID                 string        `json:"id"`
	Label              string        `json:"label"`
	Sport              string        `json:"sport"`
	RookieAnnualUSD    kernel.Amount `json:"rookie_annual_usd"`
	HasPromoRelegation bool          `json:"has_promo_relegation"`
}

func (e *Engine) buildIdolCareerView(lang string, pc modern.PersonComponent) IdolCareerView {
	v := IdolCareerView{
		CanAudition: pc.AgeYears >= 13 && pc.AgeYears <= 21 && (pc.IdolCareer == nil || !pc.IdolCareer.Active) && pc.LegalStatus != modern.LegalStatusIncarcerated,
	}
	if ic := pc.IdolCareer; ic != nil {
		v.Active = ic.Active
		v.Stage = ic.Stage
		if ic.Stage != "" {
			v.StageLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.idol.stage."+ic.Stage, nil))
		}
		v.AgencyTier = ic.AgencyTier
		if ic.AgencyTier != "" {
			v.AgencyLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.idol.agency."+ic.AgencyTier, nil))
		}
		v.VocalSkill = math.Round(ic.VocalSkill*10) / 10
		v.DanceSkill = math.Round(ic.DanceSkill*10) / 10
		v.TraineeDebtUSD = ic.TraineeDebtUSD
		v.TraineeMonths = ic.TraineeMonths
		v.ContractMonthsLeft = ic.ContractMonthsLeft
		v.FanclubSize = ic.FanclubSize
		v.ComebacksCount = ic.ComebacksCount
		v.TouringRevenueUSD = ic.TouringRevenueUSD
		v.ScrutinyHeat = math.Round(ic.ScrutinyHeat*10) / 10
		v.PostIdolTrack = ic.PostIdolTrack
		v.CanDebut = ic.Active && ic.Stage == modern.IdolStageTrainee && (ic.TraineeMonths >= 3 || (ic.VocalSkill+ic.DanceSkill)/2 >= 50)
		v.CanComeback = ic.Active && (ic.Stage == modern.IdolStageGroupActive || ic.Stage == modern.IdolStageSoloActive) &&
			(ic.LastActionTick == 0 || e.State.Clock.Tick >= ic.LastActionTick+4)
	}
	return v
}

func (e *Engine) buildSymphonyCareerView(lang string, actor *kernel.Entity, pc modern.PersonComponent) SymphonyCareerView {
	hob := e.actorHobbies(e.State, actor)
	v := SymphonyCareerView{
		CanAudition: pc.AgeYears >= 16 && pc.LegalStatus != modern.LegalStatusIncarcerated && modern.HobbySkill(hob, modern.HobbyMusic) >= 40,
	}
	if sym := pc.Symphony; sym != nil {
		v.Active = sym.Active
		v.ChairRank = sym.ChairRank
		if sym.ChairRank != "" {
			v.ChairLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.symphony.chair."+sym.ChairRank, nil))
		}
		v.Instrument = sym.Instrument
		v.OrchestraTier = sym.OrchestraTier
		if sym.OrchestraTier != "" {
			v.TierLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.symphony.tier."+sym.OrchestraTier, nil))
		}
		v.AuditionsPassed = sym.AuditionsPassed
		v.ConcertsPlayed = sym.ConcertsPlayed
		v.ConservatoryBonus = sym.ConservatoryBonus
		v.MonthlyStipendUSD = sym.MonthlyStipendUSD
		v.LifetimeEarningsUSD = sym.LifetimeEarningsUSD
		if sym.LastAuditionTick > 0 && e.State.Clock.Tick < sym.LastAuditionTick+6 {
			v.CanAudition = false
		}
	}
	return v
}

func buildBoardGamesView(pc modern.PersonComponent) *BoardGamesView {
	if pc.BoardGames == nil {
		return nil
	}
	bg := pc.BoardGames
	return &BoardGamesView{
		ChessElo:          bg.ChessElo,
		ChessPeakElo:      bg.ChessPeakElo,
		ChessTitle:        bg.ChessTitle,
		ChessTournaments:  bg.ChessTournaments,
		GoRank:            bg.GoRank,
		GoDan:             bg.GoDan,
		GoTournaments:     bg.GoTournaments,
		GoTitleMatchesWon: bg.GoTitleMatchesWon,
		LifetimePrizeUSD:  bg.LifetimePrizeUSD,
	}
}

func buildFavoriteClubView(pc modern.PersonComponent) *FavoriteClubView {
	if pc.FavoriteClub == nil || pc.FavoriteClub.ClubID == "" {
		return nil
	}
	fc := pc.FavoriteClub
	return &FavoriteClubView{
		ClubID:                 fc.ClubID,
		Sport:                  fc.Sport,
		InheritedFromFamily:    fc.InheritedFromFamily,
		SeasonTicketActive:     fc.SeasonTicketActive,
		MatchesAttended:        fc.MatchesAttended,
		ChampionshipsWitnessed: fc.ChampionshipsWitnessed,
		HeartbreaksWitnessed:   fc.HeartbreaksWitnessed,
		LoyaltyYears:           fc.LoyaltyMonths / 12,
	}
}
