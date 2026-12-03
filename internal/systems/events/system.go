package events

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statHealth      kernel.StatID = "core:stat:health"
	statStress      kernel.StatID = "core:stat:stress"
	statEducation   kernel.StatID = "core:stat:education"
	statReputation  kernel.StatID = "core:stat:reputation"
	statCreditScore kernel.StatID = "core:stat:credit_score"

	autoPilotGuardStoryletID = "autopilot_guardrail"

	globalNarrativeCooldownKey             = "__global_narrative"
	globalNarrativeGapTicks    kernel.Tick = 12
)

// System is the Focus-only QBN Storylet Director and 12m Auto-Pilot Guardrail watcher.
// It evaluates pack storylets exclusively for ActiveActorID, emitting at most one blocking
// critical PendingInterrupt per tick (always with >= 1 free safe choice) or ambient chronicle notes.
type System struct {
	storylets []modern.StoryletDef
}

func New(storylets []modern.StoryletDef) *System {
	cp := slices.Clone(storylets)
	slices.SortFunc(cp, func(a, b modern.StoryletDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return &System{storylets: cp}
}

func (*System) Name() string        { return "events" }
func (*System) Phase() kernel.Phase { return kernel.PhaseEvents }

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !ok {
		return nil
	}

	stress := actor.BaseStats[statStress]
	health := actor.BaseStats[statHealth]
	nwUSD := estimateNetWorthUSD(ws, actor.ID)

	// 1. 12m Auto-Pilot Guardrail: pause cleanly before burnout, medical collapse, or debt spiral.
	if ws.Clock.Cadence == kernel.CadenceYearly && pc.AutoPilotGuardrails {
		if ws.StoryletCooldowns[autoPilotGuardStoryletID] <= ws.Clock.Tick {
			cash := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
			hasArrears := false
			for _, c := range ws.Contracts.ActiveOutflows() {
				if c.Payer == actor.ID && c.ArrearsAmount > 0 {
					hasArrears = true
					break
				}
			}
			if stress >= 85 || health <= 30 || (cash == 0 && hasArrears) {
				ws.StoryletCooldowns[autoPilotGuardStoryletID] = ws.Clock.Tick + 6
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d", autoPilotGuardStoryletID, ws.Clock.Tick),
					StoryletID: autoPilotGuardStoryletID,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhaseEvents),
					EventSeq:   ws.NextEventSeq(),
					Title:      kernel.NewTextRef("modern.story.autopilot_guard.title", nil),
					Body:       kernel.NewTextRef("modern.story.autopilot_guard.body", nil),
					Choices: []kernel.InterruptChoice{
						{ID: "ack", Label: kernel.NewTextRef("modern.story.autopilot_guard.choice_resume", nil)},
					},
				})
				return nil
			}
		}
	}

	// 2. Focus-only QBN evaluation in sorted ID order (at most 1 critical interrupt per tick,
	// with a 12-month global pacing gap between non-crisis/non-health narrative modals).
	isBankrupt := ws.Clock.Tick < pc.BankruptUntilTick
	isEmployed := isActorEmployedOrBusinessOwner(ctx, actor)
	careerRung := 0
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		careerRung = car.Rung
	}
	criticalFired := false
	for _, st := range s.storylets {
		if ws.StoryletCooldowns[st.ID] > ws.Clock.Tick {
			continue
		}
		if !matchesStorylet(st, pc.AgeYears, stress, health, nwUSD, isBankrupt, isEmployed, careerRung) {
			continue
		}
		if st.Critical && criticalFired {
			continue
		}
		if st.Critical && !isCrisisOrHealthStorylet(st) && ws.StoryletCooldowns[globalNarrativeCooldownKey] > ws.Clock.Tick {
			continue
		}
		weight := st.Weight
		if weight <= 0 {
			weight = 0.25
		}
		if !st.Critical && ws.RNG.Float64() >= weight*0.12 {
			continue
		}
		if st.Critical && ws.RNG.Float64() >= weight {
			continue
		}

		cooldown := st.CooldownTicks
		if cooldown <= 0 {
			cooldown = 12
		}
		ws.StoryletCooldowns[st.ID] = ws.Clock.Tick + cooldown

		if st.Critical {
			if !isCrisisOrHealthStorylet(st) {
				ws.StoryletCooldowns[globalNarrativeCooldownKey] = ws.Clock.Tick + globalNarrativeGapTicks
			}
			choices := make([]kernel.InterruptChoice, 0, len(st.Choices))
			for _, ch := range st.Choices {
				choices = append(choices, kernel.InterruptChoice{
					ID:    ch.ID,
					Label: kernel.NewTextRef(ch.LabelKey, nil),
				})
			}
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", st.ID, ws.Clock.Tick),
				StoryletID: st.ID,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhaseEvents),
				EventSeq:   ws.NextEventSeq(),
				Title:      kernel.NewTextRef(st.TitleKey, nil),
				Body:       kernel.NewTextRef(st.BodyKey, nil),
				Choices:    choices,
			})
			criticalFired = true
		} else {
			// Ambient storylet resolves immediately via its first choice and logs to Chronicle.
			if len(st.Choices) > 0 {
				ch := st.Choices[0]
				applyAmbientChoice(ctx, actor, pc, ch)
			}
			ctx.RecordChronicle(st.Category, kernel.NewTextRef("modern.chron.storylet", map[string]kernel.ParamValue{
				"Title": kernel.RefParam(kernel.NewTextRef(st.TitleKey, nil)),
			}), nil)
		}
	}

	// 3. World-reflects-character reactive events tied directly to the protagonist's home country, city, and sector.
	emitCharacterWorldEvents(ctx, actor, pc)
	return nil
}

func emitCharacterWorldEvents(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent) {
	ws := ctx.State
	if ws.Clock.Tick == 0 || ws.Clock.Tick%3 != 0 || pc.AgeYears < 14 {
		return
	}
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if countryEnt == nil {
		return
	}
	gdp := countryEnt.BaseStats["modern:stat:gdp_growth"]
	cpi := countryEnt.BaseStats["modern:stat:inflation"]

	// A. Home-country inflation squeeze felt directly in your city.
	if cpi >= 0.075 && ws.StoryletCooldowns["world_inflation_hit"] <= ws.Clock.Tick {
		ws.StoryletCooldowns["world_inflation_hit"] = ws.Clock.Tick + 18
		actor.BaseStats[statStress] = clamp(actor.BaseStats[statStress]+2.0, 0, 100)
		ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_inflation_hit", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(pc.ResidenceCountryID),
			"City":    kernel.EntityParam(pc.ResidenceCityID),
			"Pct":     kernel.StrParam(fmt.Sprintf("%.1f", cpi*100)),
		}), nil)
		return
	}

	// B. Home-country economic boom or slowdown affecting your career & city.
	if gdp >= 0.038 && ws.StoryletCooldowns["world_boom_hit"] <= ws.Clock.Tick {
		ws.StoryletCooldowns["world_boom_hit"] = ws.Clock.Tick + 24
		actor.BaseStats[statReputation] = clamp(actor.BaseStats[statReputation]+2.0, -100, 100)
		ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_boom_hit", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(pc.ResidenceCountryID),
			"City":    kernel.EntityParam(pc.ResidenceCityID),
		}), nil)
		return
	}
	if gdp <= -0.005 && ws.StoryletCooldowns["world_recession_hit"] <= ws.Clock.Tick {
		ws.StoryletCooldowns["world_recession_hit"] = ws.Clock.Tick + 24
		actor.BaseStats[statStress] = clamp(actor.BaseStats[statStress]+2.5, 0, 100)
		ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_recession_hit", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(pc.ResidenceCountryID),
			"City":    kernel.EntityParam(pc.ResidenceCityID),
		}), nil)
		return
	}

	// C. Structural tech wave matching your job's or owned business's sector.
	if ws.StoryletCooldowns["world_tech_hit"] > ws.Clock.Tick {
		return
	}
	var actorSector string
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		actorSector = car.SectorID
	}
	if actorSector == "" {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if target := ws.Entities.Get(edge.To); target != nil && target.Alive && target.Kind == kernel.KindBusiness {
				if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](target, ctx.Components, modern.CompFirm); ok && fc.SectorID != "" {
					actorSector = fc.SectorID
					break
				}
			}
		}
	}
	if actorSector == "" {
		return
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		tw, ok, _ := kernel.GetComponent[modern.TechWavesComponent](pEnt, ctx.Components, modern.CompTechWaves)
		if !ok {
			continue
		}
		for _, w := range tw.Waves {
			if w.Phase != modern.WavePhaseBoom {
				continue
			}
			if w.BoostSectorID == actorSector {
				ws.StoryletCooldowns["world_tech_hit"] = ws.Clock.Tick + 24
				actor.BaseStats[statReputation] = clamp(actor.BaseStats[statReputation]+3.0, -100, 100)
				ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_tech_tailwind", map[string]kernel.ParamValue{
					"Wave":   kernel.RefParam(kernel.NewTextRef("modern.techwave."+w.ID, nil)),
					"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+actorSector, nil)),
					"City":   kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
				return
			}
			if w.DisruptSectorID == actorSector {
				ws.StoryletCooldowns["world_tech_hit"] = ws.Clock.Tick + 24
				actor.BaseStats[statEducation] = clamp(actor.BaseStats[statEducation]+2.0, 0, 100)
				actor.BaseStats[statStress] = clamp(actor.BaseStats[statStress]+1.5, 0, 100)
				ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_tech_disrupt", map[string]kernel.ParamValue{
					"Wave":   kernel.RefParam(kernel.NewTextRef("modern.techwave."+w.ID, nil)),
					"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+actorSector, nil)),
					"City":   kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
				return
			}
		}
	}
}

func isCrisisOrHealthStorylet(st modern.StoryletDef) bool {
	return st.Category == "health" || st.RequireBankrupt || st.MinStress > 0 || st.MaxHealth > 0 || st.MinNetWorthUSD > 0
}

func isActorEmployedOrBusinessOwner(ctx *kernel.TickContext, actor *kernel.Entity) bool {
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		return true
	}
	for _, edge := range ctx.State.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if target := ctx.State.Entities.Get(edge.To); target != nil && target.Alive &&
			(target.Kind == kernel.KindBusiness || target.Kind == kernel.KindFirm) {
			return true
		}
	}
	return false
}

func matchesStorylet(st modern.StoryletDef, age int, stress, health float64, nwUSD kernel.Amount, isBankrupt, isEmployed bool, careerRung int) bool {
	if st.MinAge > 0 && age < st.MinAge {
		return false
	}
	if st.MaxAge > 0 && age > st.MaxAge {
		return false
	}
	if st.MinStress > 0 && stress < st.MinStress {
		return false
	}
	if st.MaxHealth > 0 && health > st.MaxHealth {
		return false
	}
	if st.MinNetWorthUSD > 0 && nwUSD < st.MinNetWorthUSD {
		return false
	}
	if st.RequireBankrupt && !isBankrupt {
		return false
	}
	if st.RequireEmployed && !isEmployed {
		return false
	}
	if st.MaxCareerRung > 0 && careerRung > st.MaxCareerRung {
		return false
	}
	return true
}

func applyAmbientChoice(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent, ch modern.StoryletChoiceDef) {
	ws := ctx.State
	actor.BaseStats[statStress] = clamp(actor.BaseStats[statStress]+ch.StressDelta, 0, 100)
	actor.BaseStats[statHealth] = clamp(actor.BaseStats[statHealth]+ch.HealthDelta, 0, 100)
	actor.BaseStats[statEducation] = clamp(actor.BaseStats[statEducation]+ch.EducationDelta, 0, 100)
	actor.BaseStats[statReputation] = clamp(actor.BaseStats[statReputation]+ch.ReputationDelta, -100, 100)
	actor.BaseStats[statCreditScore] = clamp(actor.BaseStats[statCreditScore]+ch.CreditDelta, 300, 850)

	if ch.CashDeltaUSD > 0 {
		if countryEnt := ws.Entities.Get(pc.ResidenceCountryID); countryEnt != nil {
			if cc, ok, err := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry); err == nil && ok && cc.HouseholdPoolID != 0 {
				fx := ws.Ledger.FXRates[cc.Currency]
				if fx <= 0 {
					fx = 1.0
				}
				amt := kernel.Amount(math.Round(float64(ch.CashDeltaUSD) * fx))
				if amt > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, amt, "storylet:windfall", true)
				}
			}
		}
	}
}

func estimateNetWorthUSD(ws *kernel.WorldState, pid kernel.EntityID) kernel.Amount {
	ccys := make([]kernel.ResourceID, 0, len(ws.Ledger.FXRates))
	for ccy := range ws.Ledger.FXRates {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)
	var total kernel.Amount
	for _, ccy := range ccys {
		fx := ws.Ledger.FXRates[ccy]
		bal := ws.Ledger.Balance(pid, ccy)
		if bal <= 0 || fx <= 0 {
			continue
		}
		if sum, err := kernel.SafeAdd(total, kernel.Amount(math.Round(float64(bal)/fx))); err == nil {
			total = sum
		}
	}
	return total
}

func clamp(v, lo, hi float64) float64 {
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
