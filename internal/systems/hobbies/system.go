package hobbies

import (
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	statHealth     kernel.StatID = "core:stat:health"
	statReputation kernel.StatID = "core:stat:reputation"
)

// System advances active hobbies, robotics hardware upkeep, sports injury pauses,
// gentle physical wellness gains, athletic scholarship tracking, and quarterly creative royalty decay.
type System struct{}

// New returns a stateless Hobbies System ready for kernel registration (runs before household.System).
func New() *System { return &System{} }

func (*System) Name() string        { return "hobbies" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Tick executes one atomic 1-month hobbies step across contracts and alive KindPerson entities.
func (s *System) Tick(ctx *kernel.TickContext) error {
	if ctx == nil || ctx.State == nil || ctx.State.Entities == nil {
		return nil
	}
	ws := ctx.State

	// 1. Quarterly 5% decay across active creative royalty inflow contracts (spec §4.3).
	if ws.Contracts != nil {
		for _, c := range ws.Contracts.ActiveInflows() {
			if c.Kind != "creative_royalty" || c.Amount <= 0 || ws.Clock.Tick <= c.CreatedAt {
				continue
			}
			if (ws.Clock.Tick-c.CreatedAt)%3 != 0 {
				continue
			}
			next, err := kernel.MulDiv(c.Amount, 95, 100)
			if err != nil || next < 100 {
				c.Active = false
			} else {
				c.Amount = next
			}
		}
	}

	// 2. Advance active hobbies for each alive KindPerson in canonical entity-ID order.
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		hob, hasHob, err := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)
		if err != nil || !hasHob || len(hob.Hobbies) == 0 {
			continue
		}
		pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if !hasPC || pc.LegalStatus == modern.LegalStatusIncarcerated {
			continue
		}
		hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth)
		injuredSports := hasHC && hc.Injury != nil && hc.Injury.PausesSports

		isActive := pid == ws.ActiveActorID
		var cityPtr *modern.CityComponent
		var ccPtr *modern.CountryComponent
		var carPtr *modern.CareerComponent
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC {
				ccPtr = &cc
			}
		}
		if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			if city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi {
				cityPtr = &city
			}
		}
		if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
			carPtr = &car
		}
		agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, pid, cityPtr, ccPtr, &pc, carPtr)
		roboticsPaused := false
		hasActiveRobotics := false
		for _, r := range hob.Hobbies {
			if r.Active && r.Discipline == modern.HobbyRobotics {
				hasActiveRobotics = true
				break
			}
		}
		if hasActiveRobotics && pc.AgeYears >= 18 && !pc.HasAnyEnrolledDegree() && ccPtr != nil && ccPtr.Currency != "" && ccPtr.HouseholdPoolID != 0 && cityPtr != nil {
			scaledWage := modern.ScaledNominalAmount(cityPtr.MedianFormalWage, ccPtr.CPIIndex, ws.RedenomFactor[ccPtr.Currency])
			upkeep, uErr := kernel.MulDiv(scaledWage, 300, 10_000)
			if uErr == nil && upkeep > 0 {
				if ws.Ledger.Balance(pid, ccPtr.Currency) >= upkeep &&
					ws.Ledger.Transfer(ws.Clock.Tick, pid, ccPtr.HouseholdPoolID, ccPtr.Currency, upkeep, "hobby:robotics_upkeep", false) == nil {
					roboticsPaused = false
				} else {
					roboticsPaused = true
					if isActive {
						ctx.RecordChronicle("hobby", kernel.NewTextRef("modern.chron.hobby_robotics_paused", nil), nil)
					}
				}
			}
		}

		changed := false
		pcChanged := false
		lat := modern.EffectiveLatentAptitudes(pc, ws.Seed, pid)
		sportsHealthDelta := 0.0
		civicHealthDelta := 0.0
		volRepDelta := 0.0
		activeRank := 0
		for i := range hob.Hobbies {
			r := &hob.Hobbies[i]
			if !r.Active {
				if r.InjuryPaused {
					r.InjuryPaused = false
					changed = true
				}
				continue
			}
			wantInjPause := r.Domain == modern.HobbyDomainSports && injuredSports && r.Discipline != modern.HobbyBowling
			if r.InjuryPaused != wantInjPause {
				r.InjuryPaused = wantInjPause
				changed = true
			}
			if r.InjuryPaused || (r.Discipline == modern.HobbyRobotics && roboticsPaused) {
				continue
			}
			// v2.21.0 K1: Monthly gear/club upkeep for adult paid pastimes (100% SFC via HouseholdPoolID).
			if r.Discipline != modern.HobbyRobotics && pc.AgeYears >= 18 && !pc.HasAnyEnrolledDegree() &&
				ccPtr != nil && ccPtr.Currency != "" && ccPtr.HouseholdPoolID != 0 && cityPtr != nil {
				if upkeepBps := modern.HobbyMonthlyUpkeepBps(r.Discipline); upkeepBps > 0 {
					scaledWage := modern.ScaledNominalAmount(cityPtr.MedianFormalWage, ccPtr.CPIIndex, ws.RedenomFactor[ccPtr.Currency])
					if upkeep, uErr := kernel.MulDiv(scaledWage, upkeepBps, 10_000); uErr == nil && upkeep > 0 {
						if ws.Ledger.Balance(pid, ccPtr.Currency) >= upkeep {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, pid, ccPtr.HouseholdPoolID, ccPtr.Currency, upkeep, "hobby:club_gear_upkeep", false)
						} else {
							continue
						}
					}
				}
			}

			activeRank++
			r.MonthsActive++
			baseGain := modern.HobbyTierMonthlySkillGain(r.Tier) * modern.HobbyRankSkillDR(activeRank)
			sleepQ := 72.0
			if hasHC && hc.RoutineHabits != nil {
				sleepQ = hc.RoutineHabits.EffectiveSleepQuality()
			}
			cogEff := modern.CognitiveLearningEfficiency(ent.BaseStats["core:stat:stress"], pc.BandwidthUsed, pc.BandwidthCap, sleepQ)
			rateMult := modern.HobbyDisciplineRateMult(r.Discipline, r.Domain, pc.Innate, pc.CongenitalTraits) *
				agg.HobbySpeedMultiplier(r.Domain, r.Discipline) *
				modern.HobbyVelocityMultFromAptitude(lat, r.Discipline) *
				(1.0 + modern.GiftHobbyVelocityBonus(pc.DiscoveredGifts, r.Discipline)) *
				cogEff
			ndUps := modern.ComputeNeurodivergenceUpsides(pc.Disability)
			ndSoftCapAdd := 0.0
			switch r.Domain {
			case modern.HobbyDomainTech:
				ndSoftCapAdd = ndUps.AnalyticalSystemsBonus
			case modern.HobbyDomainArts:
				ndSoftCapAdd = math.Max(ndUps.CreativeAgilityBonus, ndUps.SpatialNarrativeBonus)
			}
			softCap := modern.HobbyDisciplineSoftCap(r.Discipline, r.Domain, pc.Innate, pc.CongenitalTraits) +
				modern.SoftCapBonusFromAptitude(modern.HobbyAptitudeAffinity(lat, r.Discipline)) +
				ndSoftCapAdd
			delta := modern.ApplySoftCapGain(r.Skill, baseGain, rateMult, softCap)
			r.Skill = kernel.Clamp(r.Skill+delta, 0, 100)
			if isActive && (r.MonthsActive == 6 || r.MonthsActive == 18) {
				ax := modern.PrimaryAxisForHobby(r.Discipline)
				var adv bool
				pc.AptitudeDiscovery, _, adv = modern.AdvanceAptitudeDiscovery(pc.AptitudeDiscovery, ax)
				if adv {
					pcChanged = true
				}
			}
			if sf := modern.HobbyRecordScholarshipFrac(*r); sf > r.ScholarshipFrac {
				r.ScholarshipFrac = sf
			}
			if r.Domain == modern.HobbyDomainSports && pc.AgeYears >= 6 {
				sportsHealthDelta = 0.20
			}
			if pc.AgeYears >= 6 && r.Discipline == modern.HobbyHikingOutdoors && !r.InjuryPaused {
				if civicHealthDelta < 0.15 {
					civicHealthDelta = 0.15
				}
			}
			if pc.AgeYears >= 6 && (r.Discipline == modern.HobbySauna || r.Discipline == modern.HobbyWalking) && !r.InjuryPaused {
				if civicHealthDelta < 0.15 {
					civicHealthDelta = 0.15
				}
			}
			if pc.AgeYears >= 6 && (r.Discipline == modern.HobbyBirdwatching || r.Discipline == modern.HobbyCamping) && !r.InjuryPaused {
				if civicHealthDelta < 0.12 {
					civicHealthDelta = 0.12
				}
			}
			if pc.AgeYears >= 6 && r.Discipline == modern.HobbyGardening && !r.InjuryPaused {
				if civicHealthDelta < 0.10 {
					civicHealthDelta = 0.10
				}
			}
			if pc.AgeYears >= 12 && r.Discipline == modern.HobbyVolunteering {
				volRepDelta = math.Max(volRepDelta, 0.15)
			}
			if pc.AgeYears >= 12 && r.Discipline == modern.HobbyBowling {
				volRepDelta = math.Max(volRepDelta, 0.08)
			}
			if pc.AgeYears >= 18 && r.Discipline == modern.HobbyGolf {
				volRepDelta = math.Max(volRepDelta, 0.10)
			}
			changed = true
		}

		hpGain := math.Max(sportsHealthDelta, civicHealthDelta)
		if hpGain > 0 {
			if curHP, ok := ent.BaseStats[statHealth]; ok && curHP < 92.0 {
				nextHP := math.Min(92.0, curHP+hpGain)
				if nextHP > curHP {
					ent.BaseStats[statHealth] = nextHP
				}
			}
		}
		if volRepDelta > 0 {
			if curRep, ok := ent.BaseStats[statReputation]; ok && curRep < 40.0 {
				nextRep := math.Min(40.0, curRep+volRepDelta)
				if nextRep > curRep {
					ent.BaseStats[statReputation] = nextRep
				}
			}
		}
		if changed {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompHobbies, hob); err != nil {
				return err
			}
		}
		if pcChanged {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
		}
	}
	return s.tickCreativeStudios(ctx)
}
