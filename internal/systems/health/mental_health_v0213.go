package health

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func countCloseLivingContacts(ws *kernel.WorldState, pid kernel.EntityID) int {
	if ws == nil || ws.Graph == nil || pid == 0 {
		return 0
	}
	kinds := []string{
		kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner,
		kernel.RelParent, kernel.RelChild, kernel.RelSibling,
		kernel.RelFriend, kernel.RelMentor,
	}
	seen := make([]kernel.EntityID, 0, 8)
	count := 0
	for _, rk := range kinds {
		for _, e := range ws.Graph.Outgoing(pid, rk) {
			if e.Strength < 55 {
				continue
			}
			otherID := e.OtherEnd(pid)
			dup := false
			for _, id := range seen {
				if id == otherID {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			seen = append(seen, otherID)
			if o := ws.Entities.Get(otherID); o != nil && o.Alive && o.Kind == kernel.KindPerson {
				count++
			}
		}
	}
	return count
}

func removeChronicKind(list []modern.ChronicCondition, kind string) []modern.ChronicCondition {
	out := make([]modern.ChronicCondition, 0, len(list))
	for _, c := range list {
		if c.Kind != kind {
			out = append(out, c)
		}
	}
	return out
}

func (s *System) tickPsychMedAndMentalHealth(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hc *modern.HealthComponent,
	cityPtr *modern.CityComponent,
	ccPtr *modern.CountryComponent,
	oopFrac float64,
	hasGeo, isActive bool,
) bool {
	ws := ctx.State
	pid := ent.ID
	changed := false

	// 1. Track adult SocialIsolationMonths for active protagonist (and close tie recovery).
	if isActive && pc.AgeYears >= 18 {
		closeCount := countCloseLivingContacts(ws, pid)
		prevIso := hc.SocialIsolationMonths
		switch {
		case closeCount == 0:
			hc.SocialIsolationMonths++
		case closeCount >= 2:
			hc.SocialIsolationMonths = 0
		default:
			if hc.SocialIsolationMonths > 0 {
				hc.SocialIsolationMonths--
			}
		}
		if hc.SocialIsolationMonths != prevIso {
			changed = true
		}
	}

	// 2. Psychiatric medication track (0 BW): monthly billing & symptom stabilization at streak >= 2.
	if hc.PsychMedActive {
		costLocal := kernel.Amount(0)
		if hasGeo && ccPtr != nil && ccPtr.Currency != "" && ccPtr.HouseholdPoolID != 0 {
			costLocal = modern.ComputeHealthServiceCostLocal(ws, ctx.Components, cityPtr, ccPtr, modern.PsychMedMonthlyUSD, oopFrac)
		}
		paid := true
		if costLocal > 0 {
			if ws.Ledger.Balance(pid, ccPtr.Currency) >= costLocal &&
				ws.Ledger.Transfer(ws.Clock.Tick, pid, ccPtr.HouseholdPoolID, ccPtr.Currency, costLocal, "health:psych_med", false) == nil {
				paid = true
			} else {
				paid = false
			}
		}
		if paid {
			hc.PsychMedStreakMonths++
			changed = true
			if hc.PsychMedStreakMonths >= 2 {
				for _, cond := range modern.ActiveMentalHealthConditions(hc) {
					if cond.Stage != "managed" {
						cond.Stage = "managed"
						cond.DiagnosedAtTick = ws.Clock.Tick
						hc.Chronics = modern.UpsertChronic(hc.Chronics, cond)
					}
				}
			}
		} else {
			hc.PsychMedActive = false
			hc.PsychMedStreakMonths = 0
			changed = true
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.psych_med_paused", nil), nil)
			}
		}
	}
	return changed
}

func (s *System) tickGranularMentalHealthRemissionAndOnset(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hc *modern.HealthComponent,
	isActive bool,
) bool {
	ws := ctx.State
	pid := ent.ID
	changed := false
	stress := ent.BaseStats[statStress]
	closeContacts := 1
	if isActive {
		closeContacts = countCloseLivingContacts(ws, pid)
	}
	onRecoveryFocus := isActive && ws.Focus == kernel.FocusRecover

	// 1. Stepwise remission progression for the 4 granular mental-health conditions.
	activeMH := modern.ActiveMentalHealthConditions(hc)
	if len(activeMH) > 0 {
		rng := kernel.SplitRNG(ws.Seed, "mh_remission", pid, ws.Clock.Tick)
		for _, mh := range activeMH {
			if mh.Kind == modern.MHKindLegacy {
				continue // Handled above for exact backward parity
			}
			// Chronic burnout requires overload to clear or active treatment before remitting past managed.
			if mh.Kind == modern.MHKindChronicBurnout && mh.Stage == "managed" && pc.ChronicBurnout && !hc.TherapyActive && !onRecoveryFocus {
				continue
			}
			odds := modern.MentalHealthMonthlyRemissionOdds(
				mh.Kind,
				mh.Stage,
				hc.TherapyActive,
				hc.TherapyStreakMonths,
				hc.PsychMedActive,
				hc.PsychMedStreakMonths,
				closeContacts,
				onRecoveryFocus,
				stress,
				hc.SocialIsolationMonths,
			)
			if rng.Float64() < odds {
				changed = true
				if mh.Stage == "managed" {
					hc.Chronics = removeChronicKind(hc.Chronics, mh.Kind)
					if isActive {
						ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.mh_condition_remitted", map[string]kernel.ParamValue{
							"Kind": kernel.RefParam(kernel.NewTextRef("modern.health.chronic."+mh.Kind, nil)),
						}), nil)
					}
				} else {
					mh.Stage = "managed"
					mh.DiagnosedAtTick = ws.Clock.Tick
					hc.Chronics = modern.UpsertChronic(hc.Chronics, mh)
				}
			}
		}
	}

	// 2. Quarterly onset for youth/adult anxiety, social-isolation depression & chronic_burnout (WHO WMH: 50% onset by age 14, 75% by 24).
	if isActive && pc.AgeYears >= 10 && ws.Clock.Tick > 0 && ws.Clock.Tick%3 == 0 {
		// Adolescent & young-adult anxiety onset peak (ages 10-24) under sustained high stress.
		if pc.AgeYears <= 24 && stress >= 68 {
			if _, exists := modern.HasChronic(hc, modern.MHKindAnxiety); !exists {
				rngAnx := kernel.SplitRNG(ws.Seed, "mh_youth_anx", pid, ws.Clock.Tick)
				anxAnn := 0.045
				if pc.AgeYears >= 12 && pc.AgeYears <= 18 {
					anxAnn = 0.075
				}
				if stress >= 80 {
					anxAnn *= 1.45
				}
				if rngAnx.Float64() < modern.AnnualToTickHazard(anxAnn, 4) {
					hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{
						Kind:      modern.MHKindAnxiety,
						Stage:     "undiagnosed",
						Severity:  0.40,
						OnsetTick: ws.Clock.Tick,
					})
					changed = true
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.mh_condition_onset", map[string]kernel.ParamValue{
						"Kind": kernel.RefParam(kernel.NewTextRef("modern.health.chronic."+modern.MHKindAnxiety, nil)),
					}), nil)
				}
			}
		}
		if pc.AgeYears >= 12 && hc.SocialIsolationMonths >= 6 {
			if _, exists := modern.HasChronic(hc, modern.MHKindDepression); !exists {
				rng := kernel.SplitRNG(ws.Seed, "mh_iso_dep", pid, ws.Clock.Tick)
				depAnn := 0.24
				if pc.AgeYears < 18 {
					depAnn = 0.14
				} else if pc.AgeYears <= 28 {
					depAnn = 0.28 // WHO WMH bimodal youth/young-adult peak
				}
				if rng.Float64() < modern.AnnualToTickHazard(depAnn, 4) {
					hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{
						Kind:      modern.MHKindDepression,
						Stage:     "undiagnosed",
						Severity:  0.45,
						OnsetTick: ws.Clock.Tick,
					})
					changed = true
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.mh_condition_onset", map[string]kernel.ParamValue{
						"Kind": kernel.RefParam(kernel.NewTextRef("modern.health.chronic."+modern.MHKindDepression, nil)),
					}), nil)
				}
			}
		}
		if pc.ChronicBurnout && pc.AgeYears >= 21 && stress >= 60 {
			if _, exists := modern.HasChronic(hc, modern.MHKindChronicBurnout); !exists {
				rng := kernel.SplitRNG(ws.Seed, "mh_burnout_chr", pid, ws.Clock.Tick)
				if rng.Float64() < modern.AnnualToTickHazard(0.36, 4) {
					hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{
						Kind:      modern.MHKindChronicBurnout,
						Stage:     "undiagnosed",
						Severity:  0.50,
						OnsetTick: ws.Clock.Tick,
					})
					changed = true
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.mh_condition_onset", map[string]kernel.ParamValue{
						"Kind": kernel.RefParam(kernel.NewTextRef("modern.health.chronic."+modern.MHKindChronicBurnout, nil)),
					}), nil)
				}
			}
		}
	}
	return changed
}

// tickSafeMHCrisisGuardrail evaluates prolonged severe untreated depression + extreme stress + isolation (v2.15.0 E5).
// Always emits >= 2 supportive intervention warnings first. In classroom mode, mortality is 100% disabled
// and replaced by protective medical-leave hospitalization. Returns (pcChanged, hcChanged, crisisFatal).
func (s *System) tickSafeMHCrisisGuardrail(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hc *modern.HealthComponent,
	isActive bool,
) (pcChanged, hcChanged, crisisFatal bool) {
	ws := ctx.State
	if !isActive || pc.AgeYears < 18 {
		return false, false, false
	}
	stress := ent.BaseStats[statStress]
	dep, hasDep := modern.HasChronic(hc, modern.MHKindDepression)
	severeUntreated := hasDep && dep.Stage != "managed" && !hc.TherapyActive && !hc.PsychMedActive && stress >= 90.0 && hc.SocialIsolationMonths >= 6
	if !severeUntreated {
		if pc.UntreatedSevereMHMonths > 0 {
			pc.UntreatedSevereMHMonths = 0
			return true, false, false
		}
		return false, false, false
	}

	pc.UntreatedSevereMHMonths++
	pcChanged = true

	// Emit up to 2 supportive intervention warnings with therapy / helpline / medical-leave off-ramps before any tail risk.
	if pc.UntreatedSevereMHMonths == 2 || pc.UntreatedSevereMHMonths == 4 {
		pc.MHCrisisWarnings++
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.mh_crisis_support_warning", nil), nil)
		if len(ws.PendingInterrupts) == 0 && !hasPendingInterrupt(ws, modern.StoryletMHCrisisIntervention) {
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         "intr_" + modern.StoryletMHCrisisIntervention + "_" + formatTickStr(ws.Clock.Tick),
				StoryletID: modern.StoryletMHCrisisIntervention,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer),
				EventSeq:   ws.NextEventSeq(),
				Title:      kernel.NewTextRef("modern.story.mh_crisis_intervention.title", nil),
				Body:       kernel.NewTextRef("modern.story.mh_crisis_intervention.body", nil),
				Choices: []kernel.InterruptChoice{
					{ID: "medical_leave", Label: kernel.NewTextRef("modern.story.mh_crisis_intervention.choice_leave", nil)},
					{ID: "reach_out", Label: kernel.NewTextRef("modern.story.mh_crisis_intervention.choice_reach_out", nil)},
					{ID: "defer", Label: kernel.NewTextRef("modern.story.mh_crisis_intervention.choice_defer", nil)},
				},
			})
		}
		return pcChanged, hcChanged, false
	}

	// After >= 2 warnings and >= 6 months severe untreated crisis:
	// - Classroom mode OR LeaveOutFrightening: 100% disabled for mortality -> protective medical-leave hospitalization.
	// - Standard mode: low involuntary statistical mortality tail phrased neutrally (converted via AnnualToTickHazard).
	if pc.MHCrisisWarnings >= 2 && pc.UntreatedSevereMHMonths >= 6 {
		if s.contentFilter == "classroom" || s.leaveOutFrightening {
			hc.MedicalLeaveUntilTick = ws.Clock.Tick + 3
			ent.BaseStats[statStress] = kernel.Clamp(stress-30.0, 0, 100)
			ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+10.0, 0, 100)
			pc.UntreatedSevereMHMonths = 0
			hcChanged = true
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.mh_classroom_medical_leave", nil), nil)
			return pcChanged, hcChanged, false
		}
		if modern.SafeMHCrisisMortalityEligible(s.contentFilter, pc.AgeYears, stress, *hc, *pc) {
			rng := kernel.SplitRNG(ws.Seed, "mh_crisis_tail", ent.ID, ws.Clock.Tick)
			if rng.Float64() < modern.AnnualToTickHazard(0.18, 12) {
				pc.DeathCauseKey = modern.DeathCauseSeverePersonalCrisis
				return true, hcChanged, true
			}
		}
	}
	return pcChanged, hcChanged, false
}

func formatTickStr(t kernel.Tick) string {
	if t <= 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	v := t
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
