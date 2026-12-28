package sim

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/storage"
	"birthseed/packs"
)

const SimVersion = "5.0.0"

var (
	ErrPendingInterrupt = errors.New("sim: cannot advance while pending interrupts remain unresolved")
	ErrUnknownCommand   = errors.New("sim: unknown command type")
	ErrInvalidCommand   = errors.New("sim: invalid command payload")
	ErrFutureSimVersion = errors.New("sim: snapshot sim_version is newer than running binary")
)

// TickResult summarizes one completed atomic 1-month simulation tick.
type TickResult struct {
	Tick               kernel.Tick
	NewChronicle       []kernel.ChronicleEntry
	TriggeredInterrupt bool
}

// AdvanceResult summarizes an outer multi-tick advance (1m/3m/12m) pausing cleanly at interrupt or milestone boundaries.
type AdvanceResult struct {
	RequestedTicks           int64
	TicksExecuted            int64
	PausedByInterrupt        bool
	PausedByMilestone        bool
	PausedReason             string
	AutopilotPausedReasonKey string
	AutopilotPausedNote      string
	NewChronicle             []kernel.ChronicleEntry
}

// EngineConfig configures Engine bootstrap.
type EngineConfig struct {
	Seed    uint64
	Cadence kernel.TurnCadence
	Bundle  *packs.LoadedBundle
	Systems []kernel.System
}

type registeredSystem struct {
	sys   kernel.System
	order int
}

// Engine orchestrates the headless simulation pipeline, two-phase command registry, and projections.
type Engine struct {
	State               *kernel.WorldState
	Bus                 *kernel.EventBus
	Bundle              *packs.LoadedBundle
	Components          *kernel.ComponentRegistry
	CapPoolID           kernel.EntityID
	systems             []registeredSystem
	handlers            map[string]CommandHandler
	actionProviders     []registeredActionProvider
	cmdSeq              uint64
	mutSeq              uint64
	deltaSeq            uint64
	runLog              *RunLogger
	displayCurrency     string // non-serialized presentation currency ("local", "usd", "eur", ...)
	displayPriceBasis   string // non-serialized presentation price basis ("nominal" | "real_2026")
	measurementUnits    string // non-serialized measurement system ("metric", "imperial")
	contentFilter       string // non-serialized content safety mode ("standard" | "classroom")
	leaveOutFrightening bool   // non-serialized safety filter independent of classroom mode
	pauseAndReflect     bool   // non-serialized optional in-life Pause & Reflect prompts (5/15/30/50/70)
	seenStorylets       []string
	blockedNames        []string
	ironmanStrict       bool
	pendingNotice       *kernel.TextRef
	timelineStore       *storage.TimelineStore
	timelineID          string
	worldDataDigest     string
	launchOpts          LaunchOptions
	hasLaunchOpts       bool
}

// SetLaunchOptions stores the non-serialized LaunchOptions used to bootstrap this engine for replay export.
func (e *Engine) SetLaunchOptions(opts LaunchOptions) {
	if e == nil {
		return
	}
	e.launchOpts = opts
	e.hasLaunchOpts = true
}

// LaunchOptions returns the LaunchOptions recorded when this engine was initialized or loaded, if any.
func (e *Engine) LaunchOptions() (LaunchOptions, bool) {
	if e == nil || !e.hasLaunchOpts {
		return LaunchOptions{}, false
	}
	return e.launchOpts, true
}

// EffectiveWorldDataDigest returns the schema digest for the active worlddata SQLite or default Earth dataset.
func (e *Engine) EffectiveWorldDataDigest() string {
	if e != nil && e.worldDataDigest != "" {
		return e.worldDataDigest
	}
	if e != nil && e.Bundle != nil && e.Bundle.DisableDefaultEarth && e.Bundle.WorldDataSQLitePath == "" {
		return ""
	}
	return storage.DefaultWorldDataDigest()
}

// AttachTimelineStore links a persistent SQLite archive and active timeline ID for deep history queries.
func (e *Engine) AttachTimelineStore(store *storage.TimelineStore, timelineID string) {
	if e == nil {
		return
	}
	e.timelineStore = store
	e.timelineID = timelineID
}

// SetNotice queues a non-serialized feedback banner for UI consumers after command resolution.
func (e *Engine) SetNotice(ref kernel.TextRef) {
	if e != nil {
		cp := ref
		e.pendingNotice = &cp
	}
}

// ConsumeNotice returns and clears any pending non-serialized feedback banner localized for lang.
func (e *Engine) ConsumeNotice(lang string) string {
	if e == nil || e.pendingNotice == nil {
		return ""
	}
	ref := *e.pendingNotice
	e.pendingNotice = nil
	return e.RenderTextRef(lang, ref)
}

// RegisteredCommands returns the sorted list of registered command types handled by Engine.
func (e *Engine) RegisteredCommands() []string {
	if e == nil || len(e.handlers) == 0 {
		return nil
	}
	out := make([]string, 0, len(e.handlers))
	for k := range e.handlers {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// RenderAutopilotPausedNote renders a non-empty AutopilotPausedReasonKey for the requested UI language.
func (e *Engine) RenderAutopilotPausedNote(lang, reasonKey string) string {
	if e == nil || reasonKey == "" {
		return ""
	}
	return e.RenderTextRef(lang, kernel.NewTextRef(reasonKey, nil))
}

// SetRunLogger attaches an optional passive telemetry logger for run debugging.
func (e *Engine) SetRunLogger(l *RunLogger) {
	e.runLog = l
}

// CloseRunLogger closes any attached run logger cleanly.
func (e *Engine) CloseRunLogger() error {
	if e.runLog == nil {
		return nil
	}
	return e.runLog.Close()
}

// NewEngine constructs a deterministic headless Engine from cfg (defaulting to embedded core pack).
func NewEngine(cfg EngineConfig) (*Engine, error) {
	bundle := cfg.Bundle
	if bundle == nil {
		var err error
		bundle, err = packs.LoadEmbeddedCore()
		if err != nil {
			return nil, fmt.Errorf("load embedded core pack: %w", err)
		}
	}
	HydratePackTables(bundle)
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		return nil, fmt.Errorf("register domain components: %w", err)
	}

	// Reserve canonical clearing entity IDs (1..3) so ledger clearing accounts are always present.
	const (
		fxPoolID       kernel.EntityID = 1
		fxSpreadRevID  kernel.EntityID = 2
		redenomRoundID kernel.EntityID = 3
	)
	ws := kernel.NewWorldState(cfg.Seed, bundle.Calendar, bundle.ResourceList(), fxPoolID, fxSpreadRevID, redenomRoundID)
	if resCur := bundle.EffectiveReserveCurrency(); resCur != "" {
		ws.Ledger.SetReserveCurrency(resCur)
	}
	ws.Entities.Add(kernel.Entity{ID: fxPoolID, Kind: kernel.KindPool, DefID: "core:pool:fx", NameRef: kernel.NewTextRef("core.pool.fx", nil), Alive: true})
	ws.Entities.Add(kernel.Entity{ID: fxSpreadRevID, Kind: kernel.KindPool, DefID: "core:pool:fx_spread", NameRef: kernel.NewTextRef("core.pool.fx_spread", nil), Alive: true})
	ws.Entities.Add(kernel.Entity{ID: redenomRoundID, Kind: kernel.KindPool, DefID: "core:pool:redenom", NameRef: kernel.NewTextRef("core.pool.redenom", nil), Alive: true})
	if cfg.Cadence > 0 {
		ws.Clock.Cadence = cfg.Cadence
	}

	e := &Engine{
		State:      ws,
		Bus:        kernel.NewEventBus(),
		Bundle:     bundle,
		Components: reg,
		handlers:   make(map[string]CommandHandler),
	}
	for _, s := range cfg.Systems {
		e.RegisterSystem(s)
	}
	e.registerBuiltinCommands()
	return e, nil
}

// RegisterSystem adds a domain system and keeps the pipeline sorted deterministically by (Phase, Order).
func (e *Engine) RegisterSystem(sys kernel.System) {
	e.systems = append(e.systems, registeredSystem{sys: sys, order: len(e.systems)})
	slices.SortFunc(e.systems, func(a, b registeredSystem) int {
		if n := cmp.Compare(a.sys.Phase(), b.sys.Phase()); n != 0 {
			return n
		}
		return cmp.Compare(a.order, b.order)
	})
}

// RegisterCommand binds a two-phase CommandHandler for cmdType.
func (e *Engine) RegisterCommand(cmdType string, h CommandHandler) {
	e.handlers[cmdType] = h
}

// StepOneTick executes exactly one atomic 1-month simulation tick across all phases,
// drains the EventBus, expires TTL items, enforces VerifyConservation(), and increments Clock.Tick.
func (e *Engine) StepOneTick() (TickResult, error) {
	if len(e.State.PendingInterrupts) > 0 {
		return TickResult{}, ErrPendingInterrupt
	}
	ctx := &kernel.TickContext{
		State:      e.State,
		Bus:        e.Bus,
		Catalog:    e.Bundle,
		Components: e.Components,
	}

	// PT-29: Drain planned actions due at the start of this tick in strict FIFO order.
	e.drainDuePlannedActions(ctx, e.State.Clock.Tick+1)
	if len(e.State.PendingInterrupts) > 0 {
		return TickResult{
			Tick:               e.State.Clock.Tick,
			NewChronicle:       ctx.NewChronicle,
			TriggeredInterrupt: true,
		}, nil
	}

	for _, rs := range e.systems {
		if err := rs.sys.Tick(ctx); err != nil {
			return TickResult{}, fmt.Errorf("system %s tick %d: %w", rs.sys.Name(), e.State.Clock.Tick, err)
		}
		if err := e.Bus.Drain(ctx); err != nil {
			return TickResult{}, fmt.Errorf("event bus after %s tick %d: %w", rs.sys.Name(), e.State.Clock.Tick, err)
		}
	}

	nextTick := e.State.Clock.Tick + 1
	e.State.Modifiers.Expire(nextTick)
	e.State.Graph.Expire(nextTick)
	e.State.Contracts.Expire(nextTick)
	e.State.Ledger.DecayFXFlows()

	if err := e.State.Ledger.VerifyConservation(); err != nil {
		return TickResult{}, fmt.Errorf("conservation check at tick %d: %w", nextTick, err)
	}
	e.State.Clock.Tick = nextTick
	if tpy := kernel.Tick(e.State.Clock.Calendar.TicksPerYear); nextTick > 0 && tpy > 0 && nextTick%tpy == 0 {
		e.runAnnualGC(nextTick)
	}
	e.evaluateScenarioProgress(ctx)
	e.filterClassroomInterrupts()
	e.filterFrighteningInterrupts()
	e.maybeEnqueuePauseAndReflect()
	e.mutSeq++
	e.runLog.LogTickSnapshot(e)

	return TickResult{
		Tick:               nextTick,
		NewChronicle:       ctx.NewChronicle,
		TriggeredInterrupt: len(e.State.PendingInterrupts) > 0,
	}, nil
}

// SetContentFilter configures the non-serialized content safety filter ("standard" | "classroom").
func (e *Engine) SetContentFilter(mode string) {
	if e == nil {
		return
	}
	if mode == "classroom" {
		e.contentFilter = "classroom"
	} else {
		e.contentFilter = "standard"
	}
	type contentFilterSetter interface{ SetContentFilter(string) }
	for _, rs := range e.systems {
		if cfs, ok := rs.sys.(contentFilterSetter); ok {
			cfs.SetContentFilter(e.contentFilter)
		}
	}
	if e.contentFilter == "classroom" {
		e.filterClassroomInterrupts()
	}
}

// ContentFilter returns the active content safety filter ("standard" | "classroom").
func (e *Engine) ContentFilter() string {
	if e == nil || e.contentFilter != "classroom" {
		return "standard"
	}
	return "classroom"
}

// SetLeaveOutFrightening toggles non-serialized suppression of frightening scenes independently of classroom mode.
func (e *Engine) SetLeaveOutFrightening(v bool) {
	if e == nil {
		return
	}
	e.leaveOutFrightening = v
	type frighteningSetter interface{ SetLeaveOutFrightening(bool) }
	for _, rs := range e.systems {
		if fs, ok := rs.sys.(frighteningSetter); ok {
			fs.SetLeaveOutFrightening(v)
		}
	}
	if v {
		e.filterFrighteningInterrupts()
	}
}

// LeaveOutFrightening reports whether frightening scenes are suppressed.
func (e *Engine) LeaveOutFrightening() bool {
	return e != nil && e.leaveOutFrightening
}

// SetPauseAndReflect toggles optional in-life Pause & Reflect milestone cards at ages 5/15/30/50/70.
func (e *Engine) SetPauseAndReflect(v bool) {
	if e != nil {
		e.pauseAndReflect = v
	}
}

// PauseAndReflect reports whether optional Pause & Reflect cards are enabled.
func (e *Engine) PauseAndReflect() bool {
	return e != nil && e.pauseAndReflect
}

// SetSeenStorylets supplies per-device cross-life storylet IDs for soft deduplication outside Ironman/Challenge runs.
func (e *Engine) SetSeenStorylets(ids []string, ironmanStrict bool) {
	if e == nil {
		return
	}
	e.seenStorylets = slices.Clone(ids)
	e.ironmanStrict = ironmanStrict
	type seenSetter interface{ SetSeenStorylets([]string, bool) }
	for _, rs := range e.systems {
		if ss, ok := rs.sys.(seenSetter); ok {
			ss.SetSeenStorylets(e.seenStorylets, ironmanStrict)
		}
	}
}

// SetBlockedNames configures the local blocked-name filter list (cap 64) used during character generation.
func (e *Engine) SetBlockedNames(names []string) {
	if e == nil {
		return
	}
	if len(names) > 64 {
		names = names[:64]
	}
	e.blockedNames = slices.Clone(names)
}

// BlockedNames returns a defensive copy of the local blocked-name list.
func (e *Engine) BlockedNames() []string {
	if e == nil {
		return nil
	}
	return slices.Clone(e.blockedNames)
}

func (e *Engine) filterFrighteningInterrupts() {
	if e == nil || e.State == nil || !e.leaveOutFrightening || len(e.State.PendingInterrupts) == 0 {
		return
	}
	kept := e.State.PendingInterrupts[:0]
	for _, intr := range e.State.PendingInterrupts {
		if isFrighteningInterrupt(intr) {
			continue
		}
		kept = append(kept, intr)
	}
	e.State.PendingInterrupts = kept
}

func isFrighteningInterrupt(intr kernel.PendingInterrupt) bool {
	check := intr.StoryletID + " " + intr.Title.Key + " " + intr.Body.Key
	for _, tok := range []string{"disaster", "tsunami", "earthquake", "war_", "kinetic_war", "overdose", "trauma", "assault", "retaliation", "violence", "fatal", "trafficking", "prk_defection", "irregular_crossing", "public_expression_citation", "harassment"} {
		if containsFoldASCII(check, tok) {
			return true
		}
	}
	return false
}

func (e *Engine) maybeEnqueuePauseAndReflect() {
	if e == nil || e.State == nil || !e.pauseAndReflect || len(e.State.PendingInterrupts) > 0 || e.State.ActiveActorID == 0 {
		return
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return
	}
	reflectAges := []int{5, 15, 30, 50, 70}
	if !slices.Contains(reflectAges, pc.AgeYears) || slices.Contains(pc.PauseReflectAgesSeen, pc.AgeYears) {
		return
	}
	pc.PauseReflectAgesSeen = append(pc.PauseReflectAgesSeen, pc.AgeYears)
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
	e.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletPauseReflect, pc.AgeYears, e.State.Clock.Tick),
		StoryletID: modern.StoryletPauseReflect,
		Tick:       e.State.Clock.Tick,
		PhaseOrder: int(kernel.PhaseEvents),
		EventSeq:   e.State.NextEventSeq(),
		Title: kernel.NewTextRef("modern.story.pause_reflect.title", map[string]kernel.ParamValue{
			"Age": kernel.IntParam(int64(pc.AgeYears)),
		}),
		Body: kernel.NewTextRef("modern.story.pause_reflect.body", map[string]kernel.ParamValue{
			"Age": kernel.IntParam(int64(pc.AgeYears)),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "savor_and_star", Label: kernel.NewTextRef("modern.story.pause_reflect.choice_star", nil)},
			{ID: "continue_forward", Label: kernel.NewTextRef("modern.story.pause_reflect.choice_continue", nil)},
		},
	})
}

// StepUntilBoundary deterministically advances StepOneTick up to maxTicks (default 24) until a
// PendingInterrupt, milestone birthday (18/30/50/65/75), major life shock, death, or guardrail fires.
func (e *Engine) StepUntilBoundary(maxTicks int64) (AdvanceResult, error) {
	if maxTicks <= 0 {
		maxTicks = 24
	}
	if maxTicks > 120 {
		maxTicks = 120
	}
	res := AdvanceResult{RequestedTicks: maxTicks}
	if len(e.State.PendingInterrupts) > 0 {
		res.PausedByInterrupt = true
		res.PausedReason = "interrupt"
		return res, ErrPendingInterrupt
	}
	milestoneAges := []int{18, 30, 50, 65, 75}
	for i := int64(0); i < maxTicks; i++ {
		preAlive, preAge := e.activeActorSnapshot()
		var preStress, preHealth float64
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			preStress = actor.BaseStats["core:stat:stress"]
			preHealth = actor.BaseStats["core:stat:health"]
		}
		tr, err := e.StepOneTick()
		if err != nil {
			return res, err
		}
		res.TicksExecuted++
		res.NewChronicle = append(res.NewChronicle, tr.NewChronicle...)
		postAlive, postAge := e.activeActorSnapshot()
		if preAlive && !postAlive {
			res.PausedByInterrupt = tr.TriggeredInterrupt && len(e.State.PendingInterrupts) > 0
			res.PausedReason = "death"
			break
		}
		if tr.TriggeredInterrupt && len(e.State.PendingInterrupts) > 0 {
			res.PausedByInterrupt = true
			res.PausedReason = "interrupt"
			break
		}
		if postAge > preAge && slices.Contains(milestoneAges, postAge) {
			res.PausedByMilestone = true
			res.PausedReason = fmt.Sprintf("milestone_age_%d", postAge)
			break
		}
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			postStress := actor.BaseStats["core:stat:stress"]
			postHealth := actor.BaseStats["core:stat:health"]
			if (preStress < 80 && postStress >= 80) || (preHealth > 35 && postHealth <= 35) {
				res.PausedByMilestone = true
				res.PausedReason = "vital_guardrail"
				break
			}
		}
	}
	if !res.PausedByInterrupt && !res.PausedByMilestone && res.PausedReason == "" && res.TicksExecuted >= maxTicks {
		res.PausedReason = "cap_reached"
	}
	return res, nil
}

func (e *Engine) filterClassroomInterrupts() {
	if e == nil || e.State == nil || e.contentFilter != "classroom" || len(e.State.PendingInterrupts) == 0 {
		return
	}
	kept := e.State.PendingInterrupts[:0]
	for _, intr := range e.State.PendingInterrupts {
		if isClassroomFilteredInterrupt(intr) {
			continue
		}
		kept = append(kept, intr)
	}
	e.State.PendingInterrupts = kept
}

func isClassroomFilteredInterrupt(intr kernel.PendingInterrupt) bool {
	check := intr.StoryletID + " " + intr.Title.Key + " " + intr.Body.Key
	for _, tok := range []string{"crime", "syndicate", "cartel", "heist", "drug", "substance", "overdose", "smuggl", "bribe", "blackmail", "gambl", "casino", "street_race", "trafficking", "harassment", "prk_defection", "irregular_crossing", "public_expression_citation"} {
		if containsFoldASCII(check, tok) {
			return true
		}
	}
	return false
}

func containsFoldASCII(s, sub string) bool {
	if len(sub) == 0 || len(s) < len(sub) {
		return false
	}
	for i := 0; i <= len(s)-len(sub); i++ {
		match := true
		for j := 0; j < len(sub); j++ {
			c := s[i+j]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != sub[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// Advance executes up to requestedTicks atomic 1-month ticks, stopping cleanly at any tick boundary
// where PendingInterrupts becomes non-empty (or running the Whole-Character Autopilot loop when armed).
func (e *Engine) Advance(requestedTicks int64) (AdvanceResult, error) {
	if requestedTicks <= 0 {
		requestedTicks = int64(e.State.Clock.Cadence)
	}
	res := AdvanceResult{RequestedTicks: requestedTicks}

	if !e.isAutopilotArmedAlive() {
		if len(e.State.PendingInterrupts) > 0 {
			res.PausedByInterrupt = true
			res.PausedReason = "interrupt"
			return res, ErrPendingInterrupt
		}
		for i := int64(0); i < requestedTicks; i++ {
			preAlive, preAgeYears := e.activeActorSnapshot()
			preOpps := make(map[string]struct{}, len(e.State.Opportunities))
			for _, o := range e.State.Opportunities {
				preOpps[o.ID] = struct{}{}
			}
			tr, err := e.StepOneTick()
			if err != nil {
				return res, err
			}
			res.TicksExecuted++
			res.NewChronicle = append(res.NewChronicle, tr.NewChronicle...)
			postAlive, postAgeYears := e.activeActorSnapshot()
			if preAlive && !postAlive {
				res.PausedByInterrupt = tr.TriggeredInterrupt
				res.PausedReason = "death"
				break
			}
			if tr.TriggeredInterrupt {
				res.PausedByInterrupt = true
				res.PausedReason = "interrupt"
				break
			}
			if preAgeYears < 18 && postAgeYears >= 18 {
				res.PausedReason = "coming_of_age"
				break
			}
			if postAgeYears >= 18 {
				hasNewOpp := false
				for _, o := range e.State.Opportunities {
					if _, existed := preOpps[o.ID]; !existed {
						hasNewOpp = true
						break
					}
				}
				if hasNewOpp {
					res.PausedReason = "opportunity"
					break
				}
			}
		}
		return res, nil
	}

	if paused, rKey := e.checkExistingAutopilotPause(); paused {
		res.PausedByMilestone = true
		res.PausedByInterrupt = len(e.State.PendingInterrupts) > 0
		res.AutopilotPausedReasonKey = rKey
		if rKey != "" {
			res.AutopilotPausedNote = e.RenderTextRef("en", kernel.NewTextRef(rKey, nil))
		}
		return res, nil
	}

	pauseStop := func(rKey string) {
		res.PausedByMilestone = true
		res.PausedByInterrupt = len(e.State.PendingInterrupts) > 0
		res.AutopilotPausedReasonKey = rKey
		if rKey != "" {
			res.AutopilotPausedNote = e.RenderTextRef("en", kernel.NewTextRef(rKey, nil))
		}
	}

	for i := int64(0); i < requestedTicks; i++ {
		if paused, rKey := e.checkExistingAutopilotPause(); paused {
			pauseStop(rKey)
			break
		}
		preSnap := e.captureMilestoneSnap()
		tickChronCount := 0
		lastChronSeq := e.State.ChronSeqCounter

		if len(e.State.PendingInterrupts) > 0 {
			paused, rKey := e.resolveAutopilotInterrupts(8, &tickChronCount)
			res.NewChronicle = appendChronicleSince(res.NewChronicle, e.State.Chronicle, &lastChronSeq)
			if paused {
				pauseStop(rKey)
				break
			}
		}
		if len(e.State.PendingInterrupts) > 0 {
			res.NewChronicle = appendChronicleSince(res.NewChronicle, e.State.Chronicle, &lastChronSeq)
			res.PausedByInterrupt = true
			break
		}

		pausedOpp, rKeyOpp := e.evaluateAutopilotOpportunities(&tickChronCount)
		if pausedOpp {
			res.NewChronicle = appendChronicleSince(res.NewChronicle, e.State.Chronicle, &lastChronSeq)
			pauseStop(rKeyOpp)
			break
		}
		pausedPro, rKeyPro := e.executeAutopilotProactive(2, &tickChronCount)
		res.NewChronicle = appendChronicleSince(res.NewChronicle, e.State.Chronicle, &lastChronSeq)
		if pausedPro {
			pauseStop(rKeyPro)
			break
		}
		if len(e.State.PendingInterrupts) > 0 {
			paused, rKey := e.resolveAutopilotInterrupts(8, &tickChronCount)
			res.NewChronicle = appendChronicleSince(res.NewChronicle, e.State.Chronicle, &lastChronSeq)
			if paused {
				pauseStop(rKey)
				break
			}
		}
		e.optimizeFocusAndLifestyle(&tickChronCount)
		res.NewChronicle = appendChronicleSince(res.NewChronicle, e.State.Chronicle, &lastChronSeq)

		tr, err := e.StepOneTick()
		if err != nil {
			return res, err
		}
		res.TicksExecuted++
		res.NewChronicle = append(res.NewChronicle, tr.NewChronicle...)
		if e.State.ChronSeqCounter > lastChronSeq {
			lastChronSeq = e.State.ChronSeqCounter
		}

		e.syncAutopilotHireTick(preSnap)

		if pausedPost, rKeyPost := e.checkPostTickMilestones(preSnap); pausedPost {
			res.NewChronicle = appendChronicleSince(res.NewChronicle, e.State.Chronicle, &lastChronSeq)
			pauseStop(rKeyPost)
			break
		}
		if tr.TriggeredInterrupt || len(e.State.PendingInterrupts) > 0 {
			pausedAfter, rKeyAfter := e.resolveAutopilotInterrupts(8, &tickChronCount)
			res.NewChronicle = appendChronicleSince(res.NewChronicle, e.State.Chronicle, &lastChronSeq)
			if pausedAfter {
				pauseStop(rKeyAfter)
				break
			}
		}
		if len(e.State.PendingInterrupts) > 0 {
			res.PausedByInterrupt = true
			break
		}
		if !e.isAutopilotArmedAlive() {
			break
		}
	}
	return res, nil
}

// AdvanceTurn advances by the active TurnCadence (1m/3m/12m) and produces a sequenced wire.TickDeltaDTO.
func (e *Engine) AdvanceTurn(lang string) (wire.TickDeltaDTO, error) {
	fromSeq := e.deltaSeq
	adv, err := e.Advance(int64(e.State.Clock.Cadence))
	if err != nil {
		return wire.TickDeltaDTO{}, err
	}
	e.deltaSeq++
	chron := make([]wire.LocalizedText, 0, len(adv.NewChronicle))
	for _, entry := range adv.NewChronicle {
		chron = append(chron, wire.LocalizedText{
			Key:  entry.Text.Key,
			Text: e.RenderTextRef(lang, entry.Text),
		})
	}
	var hp, stress float64
	var apEnabled bool
	var apPreset, apPausedNote string
	if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		hp = actor.BaseStats["core:stat:health"]
		stress = actor.BaseStats["core:stat:stress"]
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok && pc.Autopilot.Enabled {
			apEnabled = true
			apPreset = string(modern.NormalizeAutopilotPreset(string(pc.Autopilot.Preset)))
			if adv.AutopilotPausedReasonKey != "" {
				apPausedNote = e.RenderTextRef(lang, kernel.NewTextRef(adv.AutopilotPausedReasonKey, nil))
			}
		}
	}
	return wire.TickDeltaDTO{
		FromSeq:             fromSeq,
		ToSeq:               e.deltaSeq,
		Tick:                e.State.Clock.Tick,
		Date:                e.State.Clock.FormatLang(e.State.Clock.Tick, lang),
		TicksExecuted:       adv.TicksExecuted,
		PausedByInterrupt:   adv.PausedByInterrupt,
		PausedByMilestone:   adv.PausedByMilestone,
		AutopilotEnabled:    apEnabled,
		AutopilotPreset:     apPreset,
		AutopilotPausedNote: apPausedNote,
		PendingInterrupts:   len(e.State.PendingInterrupts),
		NewChronicle:        chron,
		NewChronicleEntries: e.WireChronicleEntries(lang, adv.NewChronicle),
		NetWorthUSD:         wire.NewMoneyDTO(e.NetWorthUSD(e.State.ActiveActorID), kernel.ReserveCurrency, e.currencySymbol(kernel.ReserveCurrency)),
		Health:              hp,
		Stress:              stress,
	}, nil
}

// EncodeSnapshot wraps WorldState into a verified SnapshotEnvelope.
func (e *Engine) EncodeSnapshot() ([]byte, error) {
	return kernel.EncodeSnapshot(e.State, kernel.SnapshotMeta{
		SimVersion:    SimVersion,
		PackSimHash:   e.Bundle.SimPackHash(),
		WorldDataHash: e.EffectiveWorldDataDigest(),
	}, e.Components)
}

// LoadSnapshot restores WorldState and RNG from a verified SnapshotEnvelope into this Engine.
func (e *Engine) LoadSnapshot(raw []byte) (kernel.SnapshotEnvelope, error) {
	ws, env, err := kernel.DecodeSnapshot(raw, e.Components)
	if err != nil {
		return env, err
	}
	if env.SimVersion != "" {
		if saveVer, errS := kernel.ParseSemVer(env.SimVersion); errS == nil {
			if curVer, errC := kernel.ParseSemVer(SimVersion); errC == nil {
				if saveVer.Major > curVer.Major || (saveVer.Major == curVer.Major && saveVer.Minor > curVer.Minor) {
					return env, fmt.Errorf("%w: save=%s running=%s", ErrFutureSimVersion, env.SimVersion, SimVersion)
				}
			}
		}
	}
	e.State = ws
	e.mutSeq++
	if pools := ws.Entities.ByDef("modern:pool:capital_markets"); len(pools) > 0 {
		e.CapPoolID = pools[0]
	}
	if e.State.MaxWorldNews <= 0 && (e.State.MaxChronicle == 0 || e.State.MaxChronicle == 500) {
		e.State.MaxWorldNews = 200
		e.State.MaxChronicle = 0
	}
	e.reconcileOwnedItemsOnLoad(env.SimVersion)
	e.reconcileCountriesForHealthOnLoad(env.SimVersion)
	e.reconcileIdentityLawAndBeliefOnLoad(env.SimVersion)
	e.reconcileHousingAndLoansOnLoad(env.SimVersion)
	e.reconcileMacroAndBondsOnLoad(env.SimVersion)
	e.reconcileWelfareAndBankruptcyOnLoad(env.SimVersion)
	e.reconcilePensionsOnLoad(env.SimVersion)
	e.reconcileCrimeGovernanceOnLoad(env.SimVersion)
	e.reconcileWorldDataV3OnLoad(env.SimVersion)
	e.reconcileLegacyMNCsOnLoad()
	e.reconcileV0204RealEstateOnLoad()
	e.reconcileV0205WealthOnLoad()
	e.reconcileV140OnLoad()
	e.reconcileWorldNewsOnLoad(env.SimVersion)
	if err := ensureGlobalBenchmarkMarketsForBundle(e.State, e.Components, e.Bundle); err != nil {
		return env, fmt.Errorf("ensure global benchmark markets on load: %w", err)
	}
	return env, nil
}

// LocaleCatalog returns a wire DTO snapshot for lang so future Web/Godot clients can mirror locales.
func (e *Engine) LocaleCatalog(lang string) wire.LocaleCatalogDTO {
	keys := e.Bundle.Catalog.Keys(lang)
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		entry := e.Bundle.Catalog.Bundles[lang][k]
		if entry.IsPlural() {
			out[k] = entry.Forms[i18n.PluralOther]
		} else {
			out[k] = entry.Text
		}
	}
	return wire.LocaleCatalogDTO{
		Lang:       lang,
		LocaleHash: e.Bundle.LocaleHash(),
		Strings:    out,
	}
}

// NextCommandSeq increments and returns the monotonic command sequence counter.
func (e *Engine) NextCommandSeq() uint64 {
	e.cmdSeq++
	e.mutSeq++
	return e.cmdSeq
}

// StateMutationSeq returns a monotonic counter bumped across ticks, commands, snapshot loads, and display settings.
func (e *Engine) StateMutationSeq() uint64 {
	if e == nil {
		return 0
	}
	return e.mutSeq
}

// MarshalPayload is a helper for encoding strongly typed command payloads into json.RawMessage.
func MarshalPayload(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal command payload: %w", err)
	}
	return b, nil
}

func appendChronicleSince(dst []kernel.ChronicleEntry, entries []kernel.ChronicleEntry, sinceSeq *uint64) []kernel.ChronicleEntry {
	prev := *sinceSeq
	if len(entries) == 0 || entries[len(entries)-1].Seq <= prev {
		return dst
	}
	start := len(entries) - 1
	for start > 0 && entries[start-1].Seq > prev {
		start--
	}
	dst = append(dst, entries[start:]...)
	*sinceSeq = entries[len(entries)-1].Seq
	return dst
}

func (e *Engine) reconcileLegacyMNCsOnLoad() {
	if e == nil || e.State == nil || e.State.Entities == nil || e.Bundle == nil {
		return
	}
	ws := e.State
	for _, kind := range []kernel.EntityKind{kernel.KindFirm, kernel.KindBusiness} {
		for _, eid := range ws.Entities.ByKind(kind) {
			ent := ws.Entities.Get(eid)
			if ent == nil {
				continue
			}
			if ent.NameRef.Key != "" {
				if nextKey := e.Bundle.CanonicalizeMNCNameKey(ent.NameRef.Key); nextKey != ent.NameRef.Key {
					ent.NameRef.Key = nextKey
				}
			}
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm); hasF && fc.MNCGroupID != "" {
				if nextID := e.Bundle.CanonicalizeMNCID(fc.MNCGroupID); nextID != fc.MNCGroupID {
					fc.MNCGroupID = nextID
					_ = kernel.SetComponent(ent, e.Components, modern.CompFirm, fc)
				}
			}
		}
	}
}

func (e *Engine) activeActorSnapshot() (alive bool, ageYears int) {
	if e.State == nil {
		return false, 0
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil {
		return false, 0
	}
	alive = actor.Alive
	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		ageYears = pc.AgeYears
	}
	return alive, ageYears
}
