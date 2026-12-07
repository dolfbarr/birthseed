package health

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func setupHealthTestWorld(seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "USA",
		Currency:        "usd",
		CPIIndex:        1.0,
		LifeExpectancy:  79.1,
		HouseholdPoolID: hh.ID,
		Region:          "north_america",
		IllnessRiskMult: 0.92,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        country.ID,
		MedianFormalWage: 600_000,
		CostOfLivingMult: 1.0,
		RentIndex:        1.0,
	})
	return ws, reg, hh.ID, country.ID, city.ID
}

func TestGompertzMorbidityCohortLifeExpectancy(t *testing.T) {
	t.Parallel()

	cohortN := cohortTestN
	core6 := []struct {
		iso     string
		region  string
		le      float64
		illMult float64
	}{
		{"USA", "north_america", 79.1, 0.92},
		{"DEU", "europe", 81.4, 0.78},
		{"JPN", "east_asia", 84.8, 0.68},
		{"SGP", "southeast_asia", 84.1, 0.70},
		{"TUR", "mena", 78.2, 0.98},
		{"NGA", "sub_saharan_africa", 55.4, 1.85},
	}

	for cIdx, cSpec := range core6 {
		cIdx, cSpec := cIdx, cSpec
		t.Run(cSpec.iso, func(t *testing.T) {
			t.Parallel()
			cc := modern.CountryComponent{
				ISO3:            cSpec.iso,
				LifeExpectancy:  cSpec.le,
				Region:          cSpec.region,
				IllnessRiskMult: cSpec.illMult,
			}
			prof := modern.HealthProfileFor(cc)
			lambda, alpha := modern.SolveGompertzParams(cc.LifeExpectancy, prof.IllnessRiskMult)
			var totalYears float64
			for i := 0; i < cohortN; i++ {
				ent := kernel.Entity{
					ID:    kernel.EntityID(i + 1),
					Kind:  kernel.KindPerson,
					Alive: true,
					BaseStats: map[kernel.StatID]float64{
						statHealth: 88.0,
						statStress: 14.0,
					},
				}
				pc := modern.PersonComponent{
					AgeYears:     0,
					Innate:       modern.DefaultInnateAttributes(),
					IsPeer:       true,
					SchoolStatus: modern.SchoolStatusCompleted,
				}
				hc := modern.HealthComponent{}
				cohortRNG := kernel.SplitRNG(uint64(100_000+cIdx*1000+i), "health_cohort", ent.ID, 0)
				ageMonths := 0
				for tick := kernel.Tick(1); tick <= 120*12 && ent.Alive; tick++ {
					pc.AgeYears = ageMonths / 12
					if hc.Acute != nil {
						if hc.Acute.TreatedTier == "none" && prof.Regime != modern.HealthRegimeHOP {
							hc.Acute.TreatedTier = "public"
						}
						hpDelta := -0.2
						if hc.Acute.Severity == "severe" {
							hpDelta = -0.8
						}
						if hc.Acute.TreatedTier == "public" {
							hpDelta += 0.6
						}
						ent.BaseStats[statHealth] = clamp(ent.BaseStats[statHealth]+hpDelta, 0, 100)
						hc.Acute.MonthsLeft--
						if hc.Acute.MonthsLeft <= 0 {
							hc.Acute = nil
						}
					}
					if hc.Injury != nil {
						hc.Injury.MonthsLeft--
						if hc.Injury.MonthsLeft <= 0 {
							hc.Injury = nil
						}
					}
					out := stepMorbidityAndMortality(morbidityStepInput{
						Seed:          uint64(100_000 + cIdx*1000 + i),
						Tick:          tick,
						Entity:        &ent,
						Person:        &pc,
						Health:        &hc,
						Country:       cc,
						Profile:       prof,
						RollMorbidity: true,
						RNG:           cohortRNG,
						Lambda:        lambda,
						Alpha:         alpha,
					})
					if out.Died {
						ent.Alive = false
						break
					}
					ageMonths++
				}
				totalYears += float64(ageMonths) / 12.0
			}
			simMean := totalYears / float64(cohortN)
			diff := math.Abs(simMean - cSpec.le)
			t.Logf("%s WHO e0=%.2fy simMean=%.2fy (diff=%+.2fy)", cSpec.iso, cSpec.le, simMean, simMean-cSpec.le)
			if diff > 1.5 {
				t.Errorf("%s WHO cohort e0 mismatch (N=%d): simMean=%.2fy WHO=%.2fy (diff=%.2fy > 1.5y)",
					cSpec.iso, cohortN, simMean, cSpec.le, diff)
			}
		})
	}
}

func TestHealthSystemDeathCausesAndParityAgeZero(t *testing.T) {
	t.Parallel()

	ws, reg, _, countryID, cityID := setupHealthTestWorld(31)
	sys := New()
	if sys.Name() != "health" || sys.Phase() != kernel.PhasePlayer {
		t.Fatal("unexpected system metadata")
	}

	oldEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		statHealth: 0, statStress: 10,
	}})
	_ = kernel.SetComponent(oldEnt, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 86, ResidenceCountryID: countryID, ResidenceCityID: cityID,
	})

	burnEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		statHealth: 0, statStress: 98,
	}})
	ws.ActiveActorID = burnEnt.ID
	_ = kernel.SetComponent(burnEnt, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 42, ChronicBurnout: true, ResidenceCountryID: countryID, ResidenceCityID: cityID,
	})

	sickEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		statHealth: 0, statStress: 20,
	}})
	_ = kernel.SetComponent(sickEnt, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: countryID, ResidenceCityID: cityID,
	})

	traumaEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		statHealth: 0, statStress: 20,
	}})
	_ = kernel.SetComponent(traumaEnt, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 19, ResidenceCountryID: countryID, ResidenceCityID: cityID,
	})
	_ = kernel.SetComponent(traumaEnt, reg, modern.CompHealth, modern.HealthComponent{
		Injury: &modern.InjuryCondition{Kind: "severe_trauma", Severity: "severe", MonthsLeft: 2},
	})

	var diedEvents []modern.PersonDiedPayload
	bus := kernel.NewEventBus()
	bus.Subscribe(modern.EventPersonDied, func(_ *kernel.TickContext, e kernel.Event) error {
		diedEvents = append(diedEvents, e.Payload.(modern.PersonDiedPayload))
		return nil
	})
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("health tick: %v", err)
	}
	_ = bus.Drain(ctx)

	pcOld, _, _ := kernel.GetComponent[modern.PersonComponent](oldEnt, reg, modern.CompPerson)
	pcBurn, _, _ := kernel.GetComponent[modern.PersonComponent](burnEnt, reg, modern.CompPerson)
	pcSick, _, _ := kernel.GetComponent[modern.PersonComponent](sickEnt, reg, modern.CompPerson)
	pcTrauma, _, _ := kernel.GetComponent[modern.PersonComponent](traumaEnt, reg, modern.CompPerson)

	if oldEnt.Alive || pcOld.DeathCauseKey != modern.DeathCauseOldAge {
		t.Fatalf("expected old_age, alive=%v cause=%q", oldEnt.Alive, pcOld.DeathCauseKey)
	}
	if burnEnt.Alive || pcBurn.DeathCauseKey != modern.DeathCauseChronicBurnout {
		t.Fatalf("expected chronic_burnout, alive=%v cause=%q", burnEnt.Alive, pcBurn.DeathCauseKey)
	}
	if sickEnt.Alive || pcSick.DeathCauseKey != modern.DeathCauseHealthFailure {
		t.Fatalf("expected health_failure, alive=%v cause=%q", sickEnt.Alive, pcSick.DeathCauseKey)
	}
	if traumaEnt.Alive || pcTrauma.DeathCauseKey != modern.DeathCauseInjuryTrauma {
		t.Fatalf("expected injury_trauma, alive=%v cause=%q", traumaEnt.Alive, pcTrauma.DeathCauseKey)
	}
	if len(diedEvents) != 4 || len(ctx.NewChronicle) == 0 || ctx.NewChronicle[len(ctx.NewChronicle)-1].Cause.Key != "modern.death_cause.chronic_burnout" {
		t.Fatalf("expected 4 death events & chronic_burnout chronicle, got events=%d chron=%+v", len(diedEvents), ctx.NewChronicle)
	}
}

func TestHealthSystemTherapySabbaticalLeavePetsAndSFC(t *testing.T) {
	t.Parallel()

	ws, reg, _, countryID, cityID := setupHealthTestWorld(99)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		statHealth: 82, statStress: 55,
	}})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 500_000, "cash")

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           30,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		Innate:             modern.DefaultInnateAttributes(),
		JournalHistory:     []modern.JournalPoint{{Tick: ws.Clock.Tick, AgeYears: 30, Health: 82}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		TherapyActive:           true,
		TherapyStreakMonths:     5,
		SabbaticalUntilTick:     ws.Clock.Tick + 1,
		SabbaticalStartedTick:   ws.Clock.Tick - 2,
		SabbaticalAbroad:        true,
		MedicalLeaveUntilTick:   ws.Clock.Tick + 3,
		MedicalLeaveStartedTick: ws.Clock.Tick,
		Acute:                   &modern.AcuteEpisode{Kind: "viral_uri", Vector: "cmnn", Severity: "mild", MonthsLeft: 1, TreatedTier: "public"},
		Injury:                  &modern.InjuryCondition{Kind: "sprain_minor", Severity: "minor", MonthsLeft: 1, BandwidthPen: 5, EfficiencyPen: -0.10},
		Chronics: []modern.ChronicCondition{
			{Kind: "hypertension", Stage: "managed", Severity: 0.4, OnsetTick: 1},
			{Kind: "mental_health", Stage: "uncontrolled", Severity: 0.5, OnsetTick: 1},
		},
		Pets: []modern.PetRecord{
			{ID: "pet_1_1", Species: "dog", NameKey: "modern.pet.name.dog.0", AgeMonths: 144, LifespanMonths: 145, Health: 80},
			{ID: "pet_1_2", Species: "cat", NameKey: "modern.pet.name.cat.0", AgeMonths: 24, LifespanMonths: 180, Health: 90, ShortfallMonths: 1},
		},
	})

	sys := New()
	bus := kernel.NewEventBus()
	reliefSeen := false
	bus.Subscribe(modern.EventReliefShock, func(_ *kernel.TickContext, e kernel.Event) error {
		p := e.Payload.(modern.ReliefShockPayload)
		if p.Key == "sabbatical_done" {
			reliefSeen = true
		}
		return nil
	})
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Advance past sabbatical expiry -> expires at tick 1.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 1: %v", err)
	}
	_ = bus.Drain(ctx)
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation failed: %v", err)
	}
	if !reliefSeen {
		t.Fatal("expected EventReliefShock when sabbatical completed")
	}

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, reg, modern.CompHealth)
	if hc.SabbaticalUntilTick != 0 {
		t.Fatalf("expected sabbatical cleared at expiry, got %d", hc.SabbaticalUntilTick)
	}
	if hc.Acute != nil || hc.Injury != nil {
		t.Fatalf("expected 1m acute & injury recovered, acute=%+v injury=%+v", hc.Acute, hc.Injury)
	}
	// Dog reached lifespan 145 and passed away -> only cat remains + StoryletPetMourningBeat queued!
	if len(hc.Pets) != 1 || hc.Pets[0].Species != "cat" {
		t.Fatalf("expected only cat remaining after dog end-of-life, got %+v", hc.Pets)
	}
	if !hasPendingInterrupt(ws, modern.StoryletPetMourningBeat) {
		t.Fatal("expected pet_mourning_beat interrupt after pet end-of-life")
	}

	// Drain actor cash to test therapy pause & chronic fallback to uncontrolled & pet shortfall warning.
	bal := ws.Ledger.Balance(actor.ID, "usd")
	_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, countryID, "usd", bal, "drain", false)
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 2: %v", err)
	}
	hc2, _, _ := kernel.GetComponent[modern.HealthComponent](actor, reg, modern.CompHealth)
	if hc2.TherapyActive {
		t.Fatal("expected therapy paused on insufficient cash")
	}
	if hyp, ok := modern.HasChronic(&hc2, "hypertension"); !ok || hyp.Stage != "uncontrolled" {
		t.Fatalf("expected managed hypertension to drop to uncontrolled when meds unaffordable, got %+v", hyp)
	}
	// Tick 3 advances cat from ShortfallMonths=1 (tick 2) to ShortfallMonths=2 and enqueues pet_care_warning + expires medical leave.
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 3: %v", err)
	}
	if !hasPendingInterrupt(ws, modern.StoryletPetCareWarning) {
		t.Fatal("expected pet_care_warning after 2 consecutive upkeep shortfalls")
	}
	hc3, _, _ := kernel.GetComponent[modern.HealthComponent](actor, reg, modern.CompHealth)
	if hc3.MedicalLeaveUntilTick != 0 || hc3.MedicalLeavePayRatio != 0 {
		t.Fatalf("expected medical leave cleared after expiry at tick 3, got %+v", hc3)
	}
}

func TestHealthSystemMorbiditySevereInterruptsTherapyRemissionAndDeterminism(t *testing.T) {
	t.Parallel()

	runScenario := func(seed uint64) (alive bool, hp float64, chronics int, pending []string) {
		ws, reg, _, countryID, cityID := setupHealthTestWorld(seed)
		actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
			statHealth: 42, statStress: 85,
		}})
		ws.ActiveActorID = actor.ID
		_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000, "cash")
		prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
		_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{IsPrimary: true, CityID: cityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns, Strength: 100})
		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
		_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
			EmployerID: firm.ID, SectorID: "manufacturing", MonthlySalary: 500_000,
		})
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears:              48,
			ChronicBurnout:        true,
			ResidenceCountryID:    countryID,
			ResidenceCityID:       cityID,
			BandwidthUsed:         120,
			BandwidthCap:          100,
			UpkeepShortfallStreak: 1,
		})
		_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
			TherapyActive:            true,
			TherapyStreakMonths:      6,
			MorbidityDamperUntilTick: 4,
			Acute:                    &modern.AcuteEpisode{Kind: "pneumonia", Vector: "cmnn", Severity: "severe", MonthsLeft: 2, TreatedTier: "private"},
			Injury:                   &modern.InjuryCondition{Kind: "severe_trauma", Severity: "severe", MonthsLeft: 2, BandwidthPen: 20, EfficiencyPen: -0.35},
			Chronics:                 []modern.ChronicCondition{{Kind: "mental_health", Stage: "uncontrolled", Severity: 0.6, OnsetTick: 0}},
			Pets: []modern.PetRecord{
				{ID: "pet_1_vet", Species: "cat", NameKey: "modern.pet.name.cat.1", AgeMonths: 48, LifespanMonths: 190, Health: 95},
			},
		})
		sys := New()
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		for tick := kernel.Tick(1); tick <= 36; tick++ {
			ws.Clock.Tick = tick
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("tick %d: %v", tick, err)
			}
		}
		hcOut, _, _ := kernel.GetComponent[modern.HealthComponent](actor, reg, modern.CompHealth)
		for _, pi := range ws.PendingInterrupts {
			pending = append(pending, pi.StoryletID)
		}
		return actor.Alive, actor.BaseStats[statHealth], len(hcOut.Chronics), pending
	}

	a1, hp1, c1, p1 := runScenario(777)
	a2, hp2, c2, p2 := runScenario(777)
	if a1 != a2 || math.Abs(hp1-hp2) > 1e-12 || c1 != c2 || len(p1) != len(p2) {
		t.Fatalf("non-deterministic health trajectory: (%v,%v,%d,%v) vs (%v,%v,%d,%v)", a1, hp1, c1, p1, a2, hp2, c2, p2)
	}

	// Verify direct severe interrupt enqueue helpers cleanly cover all 5 programmatic health/pet interrupts.
	wsInt, _, _, _, _ := setupHealthTestWorld(1)
	petSample := modern.PetRecord{ID: "pet_1", NameKey: "modern.pet.name.dog.0"}
	enqueueSevereAcuteInterrupt(wsInt)
	enqueueSevereInjuryInterrupt(wsInt)
	enqueuePetVetEmergencyInterrupt(wsInt, petSample)
	enqueuePetMourningInterrupt(wsInt, petSample)
	enqueuePetCareWarningInterrupt(wsInt, petSample)
	if len(wsInt.PendingInterrupts) != 5 {
		t.Fatalf("expected 5 distinct health/pet interrupts enqueued, got %d", len(wsInt.PendingInterrupts))
	}
}

type healthHookCatalog map[string]kernel.ItemDef

func (c healthHookCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (c healthHookCatalog) ItemDef(id string) (kernel.ItemDef, bool) { v, ok := c[id]; return v, ok }

func (c healthHookCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}
func (c healthHookCatalog) SimPackHash() string { return "health-hook-test" }

func TestHealthHomeCookingClimateAndActiveCommuteHazardReduction(t *testing.T) {
	t.Parallel()

	cat := healthHookCatalog{
		"kitchen_appliance_set": {ID: "kitchen_appliance_set", Surface: kernel.SurfaceStore, Slot: "appliance", GrantedTags: []string{"home_cooking"}},
		"smart_hvac_kit":        {ID: "smart_hvac_kit", Surface: kernel.SurfaceStore, Slot: "climate", GrantedTags: []string{"climate_controlled"}},
		"athletic_training_kit": {ID: "athletic_training_kit", Surface: kernel.SurfaceStore, Slot: "fitness_gear", GrantedTags: []string{"fitness_gear"}},
	}

	acuteCount, chronicCount := 0, 0
	acuteWithGear, chronicWithGear := 0, 0
	for seed := uint64(1); seed <= 600; seed++ {
		setupHighRisk := func(s uint64, withGear bool) (bool, bool) {
			wsX, regX, _, ctryX, cityX := setupHealthTestWorld(s)
			ctryEnt := wsX.Entities.Get(ctryX)
			_ = kernel.SetComponent(ctryEnt, regX, modern.CompCountry, modern.CountryComponent{
				ISO3: "NGA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 62.0,
				HouseholdPoolID: ctryX, Region: "sub_saharan_africa", IllnessRiskMult: 1.85, GDPPerCapitaUSD: 2_200,
			})
			pX := wsX.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 35, statStress: 85}})
			_ = kernel.SetComponent(pX, regX, modern.CompPerson, modern.PersonComponent{
				AgeYears: 62, ResidenceCountryID: ctryX, ResidenceCityID: cityX, ChronicBurnout: true, UpkeepShortfallStreak: 1,
			})
			_ = kernel.SetComponent(pX, regX, modern.CompHealth, modern.HealthComponent{
				Habits: []modern.HabitTrackState{{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent}},
			})
			if withGear {
				for _, id := range []string{"kitchen_appliance_set", "smart_hvac_kit", "athletic_training_kit"} {
					it := wsX.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: id, Alive: true})
					_ = kernel.SetComponent(it, regX, modern.CompItem, modern.ItemComponent{DefID: id, Surface: "store", Slot: cat[id].Slot})
					wsX.Graph.Add(kernel.Relation{From: pX.ID, To: it.ID, Kind: kernel.RelOwns, Strength: 100})
				}
			}
			wsX.Clock.Tick = 6 // summer tick (tick%12 in 5..7)
			_ = New().Tick(&kernel.TickContext{State: wsX, Bus: kernel.NewEventBus(), Components: regX, Catalog: cat})
			hcX, _, _ := kernel.GetComponent[modern.HealthComponent](pX, regX, modern.CompHealth)
			return hcX.Acute != nil, len(hcX.Chronics) > 0
		}
		aBase, cBase := setupHighRisk(seed, false)
		if aBase {
			acuteCount++
		}
		if cBase {
			chronicCount++
		}
		aGear, cGear := setupHighRisk(seed, true)
		if aGear {
			acuteWithGear++
		}
		if cGear {
			chronicWithGear++
		}
	}
	if acuteCount == 0 || acuteWithGear >= acuteCount {
		t.Fatalf("expected home_cooking + smart_hvac_kit to strictly lower acute onsets (base=%d gear=%d)", acuteCount, acuteWithGear)
	}
	if chronicCount == 0 || chronicWithGear > chronicCount {
		t.Fatalf("expected athletic_training_kit to lower or bound chronic onsets (base=%d gear=%d)", chronicCount, chronicWithGear)
	}
}
