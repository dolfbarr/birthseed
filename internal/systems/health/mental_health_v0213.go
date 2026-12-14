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

	// 2. Quarterly onset for chronic_burnout & social-isolation depression on the active adult protagonist.
	if isActive && pc.AgeYears >= 18 && ws.Clock.Tick > 0 && ws.Clock.Tick%3 == 0 {
		if hc.SocialIsolationMonths >= 6 {
			if _, exists := modern.HasChronic(hc, modern.MHKindDepression); !exists {
				rng := kernel.SplitRNG(ws.Seed, "mh_iso_dep", pid, ws.Clock.Tick)
				if rng.Float64() < 0.08 {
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
				if rng.Float64() < 0.12 {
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
