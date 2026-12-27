package health

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450HealthMEPChronicStagingCalibrationContract(t *testing.T) {
	t.Parallel()

	// Verify MEP (USA, TUR) NPCs receive managed chronic staging while active player actors stay undiagnosed
	// and HOP (NGA) NPCs remain undiagnosed.
	cases := []struct {
		name      string
		iso3      string
		region    string
		isActive  bool
		wantStage string
	}{
		{name: "USA_MEP_NPC_managed", iso3: "USA", region: "north_america", isActive: false, wantStage: "managed"},
		{name: "TUR_MEP_NPC_managed", iso3: "TUR", region: "mena", isActive: false, wantStage: "managed"},
		{name: "USA_MEP_active_undiagnosed", iso3: "USA", region: "north_america", isActive: true, wantStage: "undiagnosed"},
		{name: "NGA_HOP_NPC_undiagnosed", iso3: "NGA", region: "sub_saharan_africa", isActive: false, wantStage: "undiagnosed"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cc := modern.CountryComponent{ISO3: tc.iso3, Region: tc.region, LifeExpectancy: 79.1, IllnessRiskMult: 0.92}
			prof := modern.HealthProfileFor(cc)
			ent := kernel.Entity{
				ID:        77,
				Kind:      kernel.KindPerson,
				Alive:     true,
				BaseStats: map[kernel.StatID]float64{statHealth: 70, statStress: 85},
			}
			pc := modern.PersonComponent{AgeYears: 62, ChronicBurnout: true, Innate: modern.DefaultInnateAttributes()}
			hc := modern.HealthComponent{}
			var gotStage string
			for tick := kernel.Tick(1); tick <= 300; tick++ {
				out := stepMorbidityAndMortality(morbidityStepInput{
					Seed:              4501,
					Tick:              tick,
					IsActiveActor:     tc.isActive,
					Entity:            &ent,
					Person:            &pc,
					Health:            &hc,
					Country:           &cc,
					Profile:           prof,
					ChronicHazardMult: 4.0,
					RollMorbidity:     true,
				})
				if out.ChronicOnsetKind != "" {
					if c, ok := modern.HasChronic(&hc, out.ChronicOnsetKind); ok {
						gotStage = c.Stage
						break
					}
				}
			}
			if gotStage != tc.wantStage {
				t.Fatalf("%s: expected chronic stage %q, got %q", tc.name, tc.wantStage, gotStage)
			}
		})
	}
}

func TestV450BiologySurgicalMenopauseAndGuards(t *testing.T) {
	t.Parallel()
	ws, reg, _, countryID, cityID := setupHealthTestWorld(4510)
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	if sys.tickBiologicalMilestonesV2160(ctx, nil, nil, nil, nil, nil, 0.2, false, false) {
		t.Fatalf("expected false for nil entity")
	}

	// Cover tpy<=0 fallback, negative ageMonths fallback, and already-passed menopause sampling.
	ws.Clock.Calendar.TicksPerYear = 0
	ws.Clock.Tick = 10
	older := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pcOld := modern.PersonComponent{
		AgeYears:          60,
		BirthTick:         50, // tick < BirthTick triggers ageMonths < 0 fallback
		BiologicalSex:     modern.BioSexFemale,
		FamilyWealthClass: modern.FamilyClassExtremePoverty,
	}
	hcOld := modern.HealthComponent{
		Habits: []modern.HabitTrackState{{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent}},
	}
	ccLow := modern.CountryComponent{ISO3: "NGA", Region: "sub_saharan_africa", GDPPerCapitaUSD: 2_000}
	if !sys.tickBiologicalMilestonesV2160(ctx, older, &pcOld, &hcOld, nil, &ccLow, 0.5, true, false) {
		t.Fatalf("expected initial milestone sampling to mutate component")
	}
	if !pcOld.MenopauseOccurred || !pcOld.MenarcheOccurred {
		t.Fatalf("expected 60yo female to mark both menarche and menopause occurred")
	}

	// Surgical menopause sweep for age 44 female in USA.
	ws.Clock.Calendar.TicksPerYear = 12
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(countryID), reg, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)
	fem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pcFem := modern.PersonComponent{
		AgeYears:           44,
		BirthTick:          0,
		BiologicalSex:      modern.BioSexFemale,
		MenarcheAgeMonths:  144,
		MenarcheOccurred:   true,
		MenopauseAgeMonths: 99_999, // keep natural menopause beyond sweep window
	}
	hcFem := modern.HealthComponent{}
	var surgicalHit bool
	for tick := kernel.Tick(1); tick <= 12000; tick++ {
		ws.Clock.Tick = tick
		beforeChron := len(ctx.NewChronicle)
		sys.tickBiologicalMilestonesV2160(ctx, fem, &pcFem, &hcFem, &city, &cc, 0.2, true, true)
		if pcFem.SurgicalMenopause {
			surgicalHit = true
			if !pcFem.MenopauseOccurred || pcFem.TryingToConceive {
				t.Fatalf("expected MenopauseOccurred=true and TryingToConceive=false on surgical menopause")
			}
			found := false
			for _, ch := range ctx.NewChronicle[beforeChron:] {
				if ch.Text.Key == "modern.chron.menopause_surgical" {
					found = true
				}
			}
			if !found {
				t.Fatalf("expected modern.chron.menopause_surgical chronicle entry")
			}
			break
		}
	}
	if !surgicalHit {
		t.Fatalf("expected surgical menopause to trigger within 1500 ticks")
	}
}

func TestV450HabitsOverdoseCrisisClassroomAndWithdrawal(t *testing.T) {
	t.Parallel()
	ws, reg, _, countryID, cityID := setupHealthTestWorld(4511)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(countryID), reg, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// 1. Classroom mode transitions casual substance habit cleanly to remission.
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 80},
	})
	ws.ActiveActorID = actor.ID
	pc := modern.PersonComponent{
		AgeYears:           26,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		Innate:             modern.InnateAttributes{Willpower: 6},
		EarnedTraits:       []string{modern.EarnedAnxious},
	}
	hc := modern.HealthComponent{
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitSubstance, Stage: modern.HabitStageCasual, ExposureMonths: 10},
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageCasual, ExposureMonths: 80}, // >72 months late exposure
			{Kind: modern.HabitSmoking, Stage: modern.HabitStageRemission, MonthsSober: 120, WithdrawalLeft: 2, MedAssistedUntilTick: 50},
		},
	}
	ws.Clock.Tick = 5
	_, hcChg, odDied := tickHabitsAndYouth(ctx, actor, &pc, &hc, &city, &cc, true, true, true, false)
	if !hcChg || odDied {
		t.Fatalf("expected classroom transition without death: hcChg=%v odDied=%v", hcChg, odDied)
	}
	if hc.Habits[0].Stage != modern.HabitStageRemission {
		t.Fatalf("expected classroom mode to move casual substance habit to remission, got %q", hc.Habits[0].Stage)
	}
	if hc.Habits[2].WithdrawalLeft != 1 {
		t.Fatalf("expected med-assisted remission withdrawal decremented 2->1, got %d", hc.Habits[2].WithdrawalLeft)
	}

	// 2. Standard mode active actor dependent substance overdose -> enqueues StoryletHabitOverdoseCrisis.
	hc.Habits = []modern.HabitTrackState{{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent, ExposureMonths: 24}}
	var crisisEnqueued bool
	for tick := kernel.Tick(1); tick <= 600; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		tickHabitsAndYouth(ctx, actor, &pc, &hc, &city, &cc, true, true, false, false)
		if hasPendingInterrupt(ws, modern.StoryletHabitOverdoseCrisis) {
			crisisEnqueued = true
			break
		}
	}
	if !crisisEnqueued {
		t.Fatalf("expected StoryletHabitOverdoseCrisis interrupt in standard mode")
	}

	// 3. leaveOutFrightening mode replaces overdose crisis with protective medical leave & remission.
	hc.Habits = []modern.HabitTrackState{{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent, ExposureMonths: 24}}
	var protectiveLeave bool
	for tick := kernel.Tick(1); tick <= 2000; tick++ {
		ws.Clock.Tick = tick
		actor.BaseStats[statStress] = 85.0
		tickHabitsAndYouth(ctx, actor, &pc, &hc, &city, &cc, true, true, false, true)
		sub, _ := modern.GetHabit(&hc, modern.HabitSubstance)
		if sub.Stage == modern.HabitStageRemission && hc.MedicalLeaveUntilTick > tick {
			protectiveLeave = true
			break
		}
	}
	if !protectiveLeave {
		t.Fatalf("expected leaveOutFrightening to trigger protective medical leave and remission")
	}

	// 4. Non-active NPC overdose mortality branch (odDied=true).
	npc := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 85},
	})
	pcNPC := modern.PersonComponent{AgeYears: 30, ResidenceCountryID: countryID, ResidenceCityID: cityID}
	hcNPC := modern.HealthComponent{Habits: []modern.HabitTrackState{{Kind: modern.HabitSubstance, Stage: modern.HabitStageDependent}}}
	var npcDied bool
	for tick := kernel.Tick(1); tick <= 1200; tick++ {
		ws.Clock.Tick = tick
		_, _, died := tickHabitsAndYouth(ctx, npc, &pcNPC, &hcNPC, &city, &cc, true, false, false, false)
		if died && pcNPC.DeathCauseKey == modern.DeathCauseSubstanceOverdose {
			npcDied = true
			break
		}
	}
	if !npcDied {
		t.Fatalf("expected NPC overdose death within 1200 ticks")
	}

	// Helper checks: revertHabitToActive short exposure (<12 -> casual), bad-influence contact filter, tpy<=0 in spawnBadInfluenceFriend.
	shortHabit := modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageRemission, ExposureMonths: 6}
	revertHabitToActive(&shortHabit, 42)
	if shortHabit.Stage != modern.HabitStageCasual || shortHabit.LastRelapseTick != 42 {
		t.Fatalf("expected short-exposure revert to casual at tick 42, got %+v", shortHabit)
	}
	badPeer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: badPeer.ID, Kind: kernel.RelFriend, Strength: 90, Tags: []string{modern.RelTagBadInfluence}})
	if n := countSupportiveNonUsingContacts(ws, actor.ID); n != 0 {
		t.Fatalf("expected bad-influence friend excluded from supportive contacts, got %d", n)
	}
	if n := countBadInfluenceFriends(ws, actor.ID); n != 1 {
		t.Fatalf("expected 1 bad-influence friend, got %d", n)
	}
	ws.Clock.Calendar.TicksPerYear = 0
	spawnBadInfluenceFriend(ctx, actor, pc, "USA", 1)
	ws.Clock.Calendar.TicksPerYear = 12
}

func TestV450MentalHealthCrisisFatalContactsAndYouthOnset(t *testing.T) {
	t.Parallel()
	ws, reg, _, countryID, cityID := setupHealthTestWorld(4512)
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// countCloseLivingContacts edge cases: nil ws, dead contact, living spouse, living parent.
	if countCloseLivingContacts(nil, 1) != 0 {
		t.Fatalf("expected 0 for nil ws")
	}
	if formatTickStr(0) != "0" {
		t.Fatalf("expected formatTickStr(0) == '0'")
	}
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 75, statStress: 95},
	})
	ws.ActiveActorID = actor.ID
	deadFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadFriend.ID, Kind: kernel.RelFriend, Strength: 80})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 75})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelFriend, Strength: 75}) // duplicate otherID
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 75})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelMentor, Strength: 20}) // strength < 55 skipped
	if c := countCloseLivingContacts(ws, actor.ID); c != 2 {
		t.Fatalf("expected 2 living close contacts (spouse + parent, skipping dead/weak/dup), got %d", c)
	}

	// Youth anxiety & depression onset (age 15, stress 90, isolation 8).
	youth := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 90},
	})
	pcY := modern.PersonComponent{AgeYears: 15, ResidenceCountryID: countryID, ResidenceCityID: cityID}
	hcY := modern.HealthComponent{SocialIsolationMonths: 8}
	var gotAnx, gotDep bool
	for tick := kernel.Tick(3); tick <= 360; tick += 3 {
		ws.Clock.Tick = tick
		sys.tickGranularMentalHealthRemissionAndOnset(ctx, youth, &pcY, &hcY, true)
		if _, ok := modern.HasChronic(&hcY, modern.MHKindAnxiety); ok {
			gotAnx = true
		}
		if _, ok := modern.HasChronic(&hcY, modern.MHKindDepression); ok {
			gotDep = true
		}
		if gotAnx && gotDep {
			break
		}
	}
	if !gotAnx || !gotDep {
		t.Fatalf("expected youth anxiety (%v) and depression (%v) onset", gotAnx, gotDep)
	}

	// Standard mode MH crisis fatality through full System.Tick (covers system.go:234-259 & mental_health_v0213.go:320-325).
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:                28,
		ResidenceCountryID:      countryID,
		ResidenceCityID:         cityID,
		UntreatedSevereMHMonths: 6,
		MHCrisisWarnings:        2,
		Innate:                  modern.DefaultInnateAttributes(),
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		SocialIsolationMonths: 12,
		Chronics:              []modern.ChronicCondition{{Kind: modern.MHKindDepression, Stage: "undiagnosed", Severity: 0.9}},
	})
	// Remove all close contacts (including RelFriend) so isolation remains >= 6 on Tick.
	for _, k := range []string{kernel.RelSpouse, kernel.RelParent, kernel.RelFriend, kernel.RelMentor} {
		for _, e := range ws.Graph.Outgoing(actor.ID, k) {
			ws.Graph.Remove(e.ID)
		}
	}
	var diedCrisis bool
	for tick := kernel.Tick(1); tick <= 300; tick++ {
		ws.Clock.Tick = tick
		actor.BaseStats[statHealth] = 85.0 // keep HP high so Gompertz/wear doesn't kill first
		actor.BaseStats[statStress] = 95.0
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d failed: %v", tick, err)
		}
		if !actor.Alive {
			pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
			if pcAfter.DeathCauseKey == modern.DeathCauseSeverePersonalCrisis {
				diedCrisis = true
			}
			break
		}
	}
	if !diedCrisis {
		t.Fatalf("expected standard-mode MH crisis mortality tail within 300 ticks")
	}
}

func TestV450HealthPetsLitterLostTherapyRemissionAndHelpers(t *testing.T) {
	t.Parallel()
	sys := New()
	if err := sys.Tick(nil); err != nil {
		t.Fatalf("expected nil on nil TickContext, got %v", err)
	}

	ws, reg, _, countryID, cityID := setupHealthTestWorld(4513)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Dead person skipped; active actor with 3 pets (convex surcharge i>=2 + CustomName),
	// medical leave pay ratio update, therapy remission of managed legacy MH, pro athlete career, water filter.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 25},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 50_000_000, "cash")

	filt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(filt, reg, modern.CompItem, modern.ItemComponent{DefID: "water_air_filtration"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: filt.ID, Kind: kernel.RelOwns})

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID:  firm.ID,
		CareerDefID: "pro_athlete_football",
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCasual, Active: true}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           30,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		Innate:             modern.DefaultInnateAttributes(),
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		MedicalLeaveStartedTick: 1,
		MedicalLeaveUntilTick:   20,
		MedicalLeavePayRatio:    0.1, // forces mismatch update on tick
		TherapyActive:           true,
		TherapyStreakMonths:     12,
		Chronics:                []modern.ChronicCondition{{Kind: modern.MHKindLegacy, Stage: "managed", Severity: 0.4}},
		Pets: []modern.PetRecord{
			{ID: "dog1", Species: modern.PetSpeciesDog, CustomName: "Rex", AgeMonths: 24, LifespanMonths: 500, Health: 90},
			{ID: "cat1", Species: modern.PetSpeciesCat, NameKey: "modern.pet.cat", AgeMonths: 24, LifespanMonths: 500, Health: 90},
			{ID: "dog2", Species: modern.PetSpeciesDog, NameKey: "modern.pet.dog", AgeMonths: 24, LifespanMonths: 500, Health: 90},
		},
	})

	var sawLitter, sawLost, sawLegacyCleared bool
	for tick := kernel.Tick(1); tick <= 900; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		actor.BaseStats[statHealth] = 85.0
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d failed: %v", tick, err)
		}
		if hasPendingInterrupt(ws, modern.StoryletPetLitter) {
			sawLitter = true
		}
		if hasPendingInterrupt(ws, modern.StoryletPetLostSearch) {
			sawLost = true
		}
		hcNow, _, _ := kernel.GetComponent[modern.HealthComponent](actor, reg, modern.CompHealth)
		if _, hasLeg := modern.HasChronic(&hcNow, modern.MHKindLegacy); !hasLeg {
			sawLegacyCleared = true
		}
		// Keep pet ages in litter-eligible range for sweep.
		if tick%40 == 0 {
			for i := range hcNow.Pets {
				hcNow.Pets[i].AgeMonths = 24
				hcNow.Pets[i].LitterBorn = false
			}
			_ = kernel.SetComponent(actor, reg, modern.CompHealth, hcNow)
		}
		if sawLitter && sawLost && sawLegacyCleared {
			break
		}
	}
	if !sawLitter || !sawLost || !sawLegacyCleared {
		t.Fatalf("expected pet litter (%v), pet lost (%v), and legacy MH cleared (%v)", sawLitter, sawLost, sawLegacyCleared)
	}

	// Direct coverage of pickChronicKind, petNameParam, emitReliefShock, personGeo, hasPrimaryHome, stepMorbidityAndMortality nil guard.
	if p := petNameParam(modern.PetRecord{CustomName: "Luna"}); p.Str != "Luna" {
		t.Fatalf("expected custom pet name Luna, got %+v", p)
	}
	emitReliefShock(nil, 0, "k", modern.ReliefEventShock{})
	if _, _, ok := personGeo(ctx, 99999, 99999); ok {
		t.Fatalf("expected false personGeo for missing city/country")
	}
	if hasPrimaryHome(ws, reg, actor.ID) {
		t.Fatalf("expected false hasPrimaryHome when actor owns no property")
	}
	if out := stepMorbidityAndMortality(morbidityStepInput{}); out.Died || out.HealthChanged {
		t.Fatalf("expected zero outcome on nil entity")
	}
	seenKinds := map[string]bool{}
	for s := uint64(1); s <= 100; s++ {
		rng := kernel.SplitRNG(s, "pick_chron", 1, kernel.Tick(s))
		seenKinds[pickChronicKind(rng, 58, 70, true)] = true
		seenKinds[pickChronicKind(rng, 40, 20, false)] = true
	}
	for _, want := range []string{"hypertension", "cardiovascular", "diabetes_t2", "copd"} {
		if !seenKinds[want] {
			t.Fatalf("expected pickChronicKind to produce %q", want)
		}
	}
}

func TestV450ClinicalDisabilityEndoPCOSOncologyOrganFailureAndHelpers(t *testing.T) {
	t.Parallel()
	ws, reg, _, countryID, cityID := setupHealthTestWorld(4514)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(countryID), reg, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Direct helper checks: symptomKindForChronic, hasActiveSymptom, hasLivingKinDonor, settleClinicalBillOrAccrueDebt, tickCitySEIREpidemics.
	tickCitySEIREpidemics(&kernel.TickContext{})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true}) // city without CompCity
	tickCitySEIREpidemics(ctx)
	if symptomKindForChronic("cardiovascular") != modern.SymptomChestTightness ||
		symptomKindForChronic(modern.ChronicEndometriosis) != modern.SymptomPelvicPain ||
		symptomKindForChronic("diabetes_t2") != modern.SymptomVisualBlur ||
		symptomKindForChronic("copd") != modern.SymptomUnexplainedWeightLoss ||
		symptomKindForChronic("other") != modern.SymptomFatigue {
		t.Fatalf("unexpected symptomKindForChronic mapping")
	}
	if hasActiveSymptom(nil, modern.SymptomFatigue) {
		t.Fatalf("expected false for nil health component")
	}
	hcSym := &modern.HealthComponent{
		ActiveSymptoms: []modern.SymptomCue{
			{Kind: modern.SymptomFatigue, WorkedUp: true},
			{Kind: modern.SymptomPelvicPain, WorkedUp: false},
		},
	}
	if hasActiveSymptom(hcSym, modern.SymptomFatigue) || !hasActiveSymptom(hcSym, modern.SymptomPelvicPain) {
		t.Fatalf("unexpected hasActiveSymptom result")
	}
	if hasLivingKinDonor(nil, 1) {
		t.Fatalf("expected false hasLivingKinDonor for nil ws")
	}
	if p, u := settleClinicalBillOrAccrueDebt(ctx, nil, cc, 1000, "test"); p != 0 || u != 0 {
		t.Fatalf("expected 0,0 for nil entity bill")
	}

	sys := New()
	// 1. Female age 28 sweep for Endometriosis and PCOS organic onset.
	fem := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 30},
	})
	pcFem := modern.PersonComponent{AgeYears: 28, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: countryID, ResidenceCityID: cityID}
	hcFem := modern.HealthComponent{}
	var gotEndo, gotPCOS bool
	for tick := kernel.Tick(1); tick <= 6000; tick++ {
		ws.Clock.Tick = tick
		sys.tickClinicalAndDisabilityV2190(ctx, fem, &pcFem, &hcFem, &city, &cc, modern.ItemAggregateEffects{}, 0.2, true, true, true)
		if _, ok := modern.HasChronic(&hcFem, modern.ChronicEndometriosis); ok {
			gotEndo = true
		}
		if _, ok := modern.HasChronic(&hcFem, modern.ChronicPCOS); ok {
			gotPCOS = true
		}
		if gotEndo && gotPCOS {
			break
		}
	}
	if !gotEndo || !gotPCOS {
		t.Fatalf("expected Endometriosis (%v) and PCOS (%v) onset", gotEndo, gotPCOS)
	}

	// 2. Active age 58 male & age 50 female sweeps for Acute MI interrupt, organic Oncology (PSA + Mammography),
	// 5-year oncology survivor & relapse, organic OrganFailure onset, and Palliative DNR + Hospice!
	male := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 15, statStress: 60, "core:stat:credit_score": 700},
	})
	pcM := modern.PersonComponent{AgeYears: 76, BiologicalSex: modern.BioSexMale, ResidenceCountryID: countryID, ResidenceCityID: cityID}
	hcM := modern.HealthComponent{
		AllostaticLoad: 95,
		Chronics: []modern.ChronicCondition{
			{Kind: "cardiovascular", Stage: "undiagnosed", Severity: 0.7},
			{Kind: "diabetes", Stage: "undiagnosed", Severity: 0.7},
			{Kind: "hypertension", Stage: "undiagnosed", Severity: 0.7},
		},
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent, ExposureMonths: 96},
		},
		Palliative: &modern.PalliativeCareState{
			TerminalPrognosis:   false,
			AdvanceDirectiveDNR: true,
			ElectedHospice:      true,
		},
	}
	var gotMI, gotOncMale, gotOrganFail bool
	for tick := kernel.Tick(1); tick <= 3500; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ws.StoryletCooldowns[modern.StoryletClinicalAcuteMI] = 0
		male.BaseStats[statHealth] = 15.0
		sys.tickClinicalAndDisabilityV2190(ctx, male, &pcM, &hcM, &city, &cc, modern.ItemAggregateEffects{}, 0.2, true, true, true)
		if hasPendingInterrupt(ws, modern.StoryletClinicalAcuteMI) {
			gotMI = true
		}
		if hcM.Oncology != nil {
			gotOncMale = true
		}
		if hcM.OrganFailure != nil {
			gotOrganFail = true
		}
		if gotMI && gotOncMale && gotOrganFail {
			break
		}
	}
	if !gotMI || !gotOncMale || !gotOrganFail {
		t.Fatalf("expected MI (%v), male oncology (%v), and organ failure (%v)", gotMI, gotOncMale, gotOrganFail)
	}
	if !hcM.Palliative.TerminalPrognosis {
		t.Fatalf("expected TerminalPrognosis set to true on existing Palliative struct")
	}

	// Female >= 40 mammography site + 5yr survivor + relapse check.
	fem50 := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 40},
	})
	pcF50 := modern.PersonComponent{AgeYears: 76, BiologicalSex: modern.BioSexFemale}
	hcF50 := modern.HealthComponent{AllostaticLoad: 95}
	var gotMammo bool
	for tick := kernel.Tick(1); tick <= 3500; tick++ {
		ws.Clock.Tick = tick
		sys.tickClinicalAndDisabilityV2190(ctx, fem50, &pcF50, &hcF50, &city, &cc, modern.ItemAggregateEffects{}, 0.2, true, true, true)
		if hcF50.Oncology != nil {
			if hcF50.Oncology.Site == modern.ScreenMammography {
				gotMammo = true
			}
			break
		}
	}
	if !gotMammo {
		t.Fatalf("expected female >=40 non-smoker organic oncology site to be ScreenMammography")
	}

	// Oncology 5-year survivor milestone (RemissionMonths 59 -> 60) + relapse.
	hcF50.Oncology = &modern.OncologyState{
		Active:          false,
		InRemission:     true,
		RemissionMonths: 59,
		RelapseRisk:     0.20,
		Stage:           modern.OncologyStage3,
	}
	ws.Clock.Tick = 100
	beforeChron := len(ctx.NewChronicle)
	sys.tickClinicalAndDisabilityV2190(ctx, fem50, &pcF50, &hcF50, &city, &cc, modern.ItemAggregateEffects{}, 0.2, true, true, true)
	found5Yr := false
	for _, ch := range ctx.NewChronicle[beforeChron:] {
		if ch.Text.Key == "modern.chron.v2190_oncology_5yr_survivor" {
			found5Yr = true
		}
	}
	if !found5Yr {
		t.Fatalf("expected 5-year oncology survivor chronicle at RemissionMonths==60")
	}
	// Reset RemissionMonths < 60 so relapse probability is active (post-60m is 5yr cure).
	hcF50.Oncology.RemissionMonths = 6
	var relapsed bool
	for tick := kernel.Tick(101); tick <= 600; tick++ {
		ws.Clock.Tick = tick
		sys.tickClinicalAndDisabilityV2190(ctx, fem50, &pcF50, &hcF50, &city, &cc, modern.ItemAggregateEffects{}, 0.2, true, true, true)
		if hcF50.Oncology.Active && !hcF50.Oncology.InRemission {
			relapsed = true
			break
		}
	}
	if !relapsed {
		t.Fatalf("expected oncology relapse within 500 ticks")
	}
}
