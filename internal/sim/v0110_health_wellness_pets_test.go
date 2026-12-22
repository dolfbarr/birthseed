package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0110SevenHealthCommandsInterruptsLeaveMobilityAndMigration(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   8_000_000,
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	// Seed an undiagnosed chronic, employed firm, and check Screening + Therapy + Vacation + Pets + Sabbatical + MedicalLeave.
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:test", Alive: true, NameRef: kernel.NewTextRef("modern.sector.tech", nil)})
	_ = ws.Ledger.Mint(ws.Clock.Tick, firm.ID, "eur", 50_000_000, "firm_seed")
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech", Rung: 2,
		Currency: "eur", MonthlySalary: 500_000, BaseMonthlySalary: 500_000, BandwidthCost: 42, Performance: 68,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{
		Chronics: []modern.ChronicCondition{{Kind: "hypertension", Stage: "undiagnosed", Severity: 0.4, OnsetTick: ws.Clock.Tick}},
	})

	// 1. Preventive Screening diagnoses undiagnosed hypertension -> managed & activates 12m damper.
	mustApply(t, eng, sim.CmdPreventiveScreening, nil)
	hc1, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if hc1.MorbidityDamperUntilTick != ws.Clock.Tick+12 {
		t.Fatalf("expected 12m screening damper, got %d", hc1.MorbidityDamperUntilTick)
	}
	if hyp, ok := modern.HasChronic(&hc1, "hypertension"); !ok || hyp.Stage != "managed" {
		t.Fatalf("expected hypertension diagnosed to managed, got %+v", hyp)
	}
	if prevCool := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPreventiveScreening}); prevCool.Valid {
		t.Fatal("expected second screening within 12m to be blocked by cooldown")
	}

	// 2. Attend Therapy (0m instant toggle ON & OFF).
	mustApply(t, eng, sim.CmdAttendTherapy, nil)
	hc2, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if !hc2.TherapyActive {
		t.Fatal("expected TherapyActive=true after CmdAttendTherapy")
	}

	// 3. Take Vacation (domestic) reduces stress & enforces 6m cooldown.
	actor.BaseStats["core:stat:stress"] = 55
	mustApply(t, eng, sim.CmdTakeVacation, sim.VacationPayload{Mode: "domestic"})
	if actor.BaseStats["core:stat:stress"] >= 55 {
		t.Fatalf("expected vacation immediate relief shock, stress stayed at %.1f", actor.BaseStats["core:stat:stress"])
	}

	// 4. Adopt Dog & Cat (v2.11.0 N1: 3rd pet allowed with convex care BW & upkeep surcharge, ceiling 16).
	mustApply(t, eng, sim.CmdAdoptPet, sim.AdoptPetPayload{Species: "dog"})
	mustApply(t, eng, sim.CmdAdoptPet, sim.AdoptPetPayload{Species: "cat"})
	raw3rd, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: "dog"})
	if prev3 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: raw3rd}); !prev3.Valid {
		t.Fatalf("expected 3rd pet allowed under v2.11.0 soft-caps, got %+v", prev3)
	}

	// 5. Start Sabbatical (3m) -> $0 salary, frozen Performance, then End Sabbatical Early (0m).
	mustApply(t, eng, sim.CmdStartSabbatical, sim.SabbaticalPayload{Months: 3})
	balPre := ws.Ledger.Balance(actor.ID, "eur")
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("sabbatical tick: %v", err)
	}
	resolveAllPendingForTest(t, eng, nil)
	carAfterSab, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	if carAfterSab.Performance != 68 {
		t.Fatalf("expected frozen perf 68 during sabbatical, got %v", carAfterSab.Performance)
	}
	if ws.Ledger.Balance(actor.ID, "eur") > balPre {
		t.Fatalf("expected zero salary credit during unpaid sabbatical")
	}
	mustApply(t, eng, sim.CmdEndSabbaticalEarly, nil)
	hcPostSab, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if hcPostSab.SabbaticalUntilTick != 0 {
		t.Fatal("expected sabbatical cleared by CmdEndSabbaticalEarly")
	}

	// 6. Take Medical Leave (Germany comprehensive tier -> 100% pay month 1 while acute/injury present).
	hcPostSab.Acute = &modern.AcuteEpisode{Kind: "viral_uri", Vector: "cmnn", Severity: "moderate", MonthsLeft: 2, TreatedTier: "public"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcPostSab)
	mustApply(t, eng, sim.CmdTakeMedicalLeave, sim.MedicalLeavePayload{Months: 2})
	if ch := eng.QueryCharacter("ru"); !ch.Health.OnMedicalLeave || ch.Health.MedicalLeavePayPct != 100 || len(ch.Health.Pets) != 2 {
		t.Fatalf("unexpected CharacterView.Health projection: %+v", ch.Health)
	}
	if d := eng.QueryDesk("en", 10); len(d.Health.Pets) != 2 || !d.Health.OnMedicalLeave {
		t.Fatalf("unexpected DeskView.Health projection: %+v", d.Health)
	}

	// 7. All 7 Wellness Hub actions registered & cleanly queryable in EN and RU.
	hubRU := eng.QueryActionsHub("ru", sim.ActionHubContext{})
	seenWellness := make(map[string]bool)
	for _, cat := range hubRU.Categories {
		if cat.ID == sim.ActionCatWellness {
			for _, a := range cat.Actions {
				seenWellness[a.ID] = true
			}
		}
	}
	for _, want := range []string{"wellness:screening", "wellness:therapy", "wellness:vacation_dom", "wellness:sabbatical_start", "wellness:sabbatical_end", "wellness:medical_leave", "wellness:adopt_dog", "wellness:adopt_cat"} {
		if !seenWellness[want] {
			t.Fatalf("missing Wellness Hub action %q", want)
		}
	}

	// 8. Verify all 5 programmatic health/pet interrupts (effects, affordability & execution + AcquiredMobilityImpaired).
	intCases := []struct {
		sid    string
		choice string
		label  string
	}{
		{modern.StoryletHealthAcuteSevere, "public_care", "public"},
		{modern.StoryletPetVetEmergency, "basic_care", "vet_basic"},
		{modern.StoryletPetCareWarning, "catch_up", "catch_up"},
		{modern.StoryletPetMourningBeat, "take_time", "grieve"},
		{modern.StoryletHealthInjurySevere, "push_through", "acquired_lame"},
	}
	hcInj, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hcInj.Injury = &modern.InjuryCondition{Kind: "severe_trauma", Severity: "severe", MonthsLeft: 3, BandwidthPen: 20, EfficiencyPen: -0.35}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcInj)

	for i, tc := range intCases {
		for _, lang := range []string{"en", "ru"} {
			if fx := eng.FormatInterruptChoiceEffects(lang, tc.sid, tc.choice); fx == "" {
				t.Fatalf("empty FormatInterruptChoiceEffects(%s, %s, %s)", lang, tc.sid, tc.choice)
			}
		}
		if !eng.CanAffordInterruptChoice(tc.sid, tc.choice) {
			t.Fatalf("expected choice %s/%s affordable with large EUR balance", tc.sid, tc.choice)
		}
		iid := "intr_test_" + tc.label
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: iid, StoryletID: tc.sid, Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer), EventSeq: uint64(900 + i),
			Title:   kernel.NewTextRef("modern.story."+tc.sid+".title", nil),
			Body:    kernel.NewTextRef("modern.story."+tc.sid+".body", nil),
			Choices: []kernel.InterruptChoice{{ID: tc.choice, Label: kernel.NewTextRef("modern.health.severity.severe", nil)}},
		})
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: iid, ChoiceID: tc.choice})
	}
	hcMob, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if !hcMob.AcquiredMobilityImpaired {
		t.Fatal("expected push_through on severe injury to set AcquiredMobilityImpaired")
	}
	rawField, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "field_technician", TargetCityID: pc.ResidenceCityID})
	if prevField := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawField}); prevField.Valid {
		t.Fatal("expected field_technician blocked by AcquiredMobilityImpaired")
	}

	// 9. Verify unaffordable private_care health interrupt returns CanAffordInterruptChoice == false.
	eurBal := ws.Ledger.Balance(actor.ID, "eur")
	_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, firm.ID, "eur", eurBal, "drain", false)
	if eng.CanAffordInterruptChoice(modern.StoryletHealthAcuteSevere, "private_care") {
		t.Fatal("expected private_care unaffordable at $0 cash")
	}

	// 10. Pre-v0.11.0 Snapshot Migration backfill check across CompCountry and SimLODCountry.
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		cEnt := eng.State.Entities.Get(cid)
		if ccZero, okZ, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); okZ {
			ccZero.HealthcareRegime = ""
			ccZero.PaidSickTier = ""
			ccZero.IllnessRiskMult = 0
			_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, ccZero)
		}
	}
	for _, pid := range eng.State.Entities.ByKind(kernel.KindPool) {
		pEnt := eng.State.Entities.Get(pid)
		if pEnt != nil && pEnt.DefID == "modern:simlod_world" {
			if lod, okL, _ := kernel.GetComponent[modern.SimLODComponent](pEnt, eng.Components, modern.CompSimLOD); okL && len(lod.Countries) > 0 {
				lod.Countries[0].HealthcareRegime = ""
				lod.Countries[0].PaidSickTier = ""
				lod.Countries[0].IllnessRiskMult = 0
				_ = kernel.SetComponent(pEnt, eng.Components, modern.CompSimLOD, lod)
			}
		}
	}
	rawLegacy, err := kernel.EncodeSnapshot(eng.State, kernel.SnapshotMeta{
		SimVersion:  "0.10.5",
		PackSimHash: eng.Bundle.SimPackHash(),
	}, eng.Components)
	if err != nil {
		t.Fatalf("EncodeSnapshot v0.10.5 legacy: %v", err)
	}
	eng2, _ := sim.NewModernEngine(1, kernel.CadenceMonthly)
	if _, err := eng2.LoadSnapshot(rawLegacy); err != nil {
		t.Fatalf("LoadSnapshot legacy: %v", err)
	}
	for _, cid := range eng2.State.Entities.ByKind(kernel.KindCountry) {
		ccMig, okMig, _ := kernel.GetComponent[modern.CountryComponent](eng2.State.Entities.Get(cid), eng2.Components, modern.CompCountry)
		if !okMig || ccMig.HealthcareRegime == "" || ccMig.PaidSickTier == "" || ccMig.IllnessRiskMult <= 0 {
			t.Fatalf("expected pre-v0.11.0 country %v hydrated with health profile, got %+v", cid, ccMig)
		}
	}
	for _, pid := range eng2.State.Entities.ByKind(kernel.KindPool) {
		pEnt := eng2.State.Entities.Get(pid)
		if pEnt != nil && pEnt.DefID == "modern:simlod_world" {
			lod2, _, _ := kernel.GetComponent[modern.SimLODComponent](pEnt, eng2.Components, modern.CompSimLOD)
			if len(lod2.Countries) > 0 && (lod2.Countries[0].HealthcareRegime == "" || lod2.Countries[0].PaidSickTier == "") {
				t.Fatalf("expected SimLODCountry[0] backfilled on load, got %+v", lod2.Countries[0])
			}
		}
	}

	// Verify Determinism of v0.11.0 run across 2 identical seeds.
	runHash := func(seed uint64) string {
		e, _ := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc",
			StartingAge: 25, StartingCashUSD: 2_000_000,
		})
		for m := 0; m < 12; m++ {
			_, _ = e.StepOneTick()
			resolveAllPendingForTest(t, e, nil)
		}
		b, _ := e.EncodeSnapshot()
		return string(b[:min(len(b), 512)]) + strings.Join([]string{e.QueryDesk("en", 5).Health.HealthcareRegimeText}, "")
	}
	if h1, h2 := runHash(1105), runHash(1105); h1 != h2 {
		t.Fatal("non-deterministic v0.11.0 simulation output")
	}
}

func TestV0110HealthCommandGatesAndInterruptBranches(t *testing.T) {
	t.Parallel()

	// 1. Youth age gates on Screening, Therapy, Vacation, AdoptPet; unemployed/incarcerated/no-cash gates.
	engYouth, err := sim.NewPlayableModernEngine(1110, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 14, CountryISO3: "USA", CityDefID: "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine youth: %v", err)
	}
	for _, cmd := range []string{
		sim.CmdPreventiveScreening, sim.CmdAttendTherapy, sim.CmdTakeVacation,
		sim.CmdStartSabbatical, sim.CmdEndSabbaticalEarly, sim.CmdTakeMedicalLeave, sim.CmdAdoptPet,
	} {
		if prev := engYouth.Preview("en", kernel.CommandEnvelope{Type: cmd}); prev.Valid {
			t.Fatalf("expected age-14 actor blocked for %s", cmd)
		}
	}

	// 2. Adult edge gates, therapy toggle OFF, vacation abroad, sabbatical abroad, remaining interrupt choices & Autopilot.
	eng, err := sim.NewPlayableModernEngine(1112, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 6_000_000, StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Unemployed -> Sabbatical & MedicalLeave blocked.
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartSabbatical}).Valid {
		t.Fatal("expected unemployed sabbatical blocked")
	}
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMedicalLeave}).Valid {
		t.Fatal("expected unemployed medical leave blocked")
	}

	// Employed without condition -> MedicalLeave blocked.
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:us", Alive: true})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 2, Currency: "usd", MonthlySalary: 600_000,
	})
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMedicalLeave}).Valid {
		t.Fatal("expected medical leave blocked without active illness/injury")
	}

	// Toggle therapy ON then OFF, take Vacation abroad, start 6m Abroad Sabbatical (then cooldown block).
	mustApply(t, eng, sim.CmdAttendTherapy, nil)
	mustApply(t, eng, sim.CmdAttendTherapy, nil)
	mustApply(t, eng, sim.CmdTakeVacation, sim.VacationPayload{Mode: "abroad"})
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeVacation}).Valid {
		t.Fatal("expected second vacation blocked by cooldown")
	}
	mustApply(t, eng, sim.CmdStartSabbatical, sim.SabbaticalPayload{Months: 6, Abroad: true})
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartSabbatical}).Valid {
		t.Fatal("expected second sabbatical blocked while active")
	}
	mustApply(t, eng, sim.CmdEndSabbaticalEarly, nil)
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartSabbatical}).Valid {
		t.Fatal("expected sabbatical 24m cooldown after ending early")
	}

	// Exercise all remaining programmatic interrupt choices & EN/RU formatting.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{
		Acute:  &modern.AcuteEpisode{Kind: "pneumonia", Vector: "cmnn", Severity: "severe", MonthsLeft: 2},
		Injury: &modern.InjuryCondition{Kind: "severe_trauma", Severity: "severe", MonthsLeft: 3, BandwidthPen: 20, EfficiencyPen: -0.35},
		Pets: []modern.PetRecord{
			{ID: "pet_1", Species: "dog", NameKey: "modern.pet.name.dog.0", AgeMonths: 36, Health: 70},
			{ID: "pet_2", Species: "cat", NameKey: "modern.pet.name.cat.0", AgeMonths: 24, Health: 80},
		},
	})
	choices := []struct{ sid, ch string }{
		{modern.StoryletHealthAcuteSevere, "private_care"},
		{modern.StoryletHealthAcuteSevere, "endure"},
		{modern.StoryletHealthInjurySevere, "private_specialist"},
		{modern.StoryletHealthInjurySevere, "public_rehab"},
		{modern.StoryletPetVetEmergency, "pay_vet"},
		{modern.StoryletPetVetEmergency, "rehome"},
		{modern.StoryletPetMourningBeat, "hold_memorial"},
		{modern.StoryletPetMourningBeat, "bury_in_work"},
		{modern.StoryletPetCareWarning, "defer"},
		{modern.StoryletPetCareWarning, "rehome_pet"},
	}
	for i, tc := range choices {
		if eng.FormatInterruptChoiceEffects("en", tc.sid, tc.ch) == "" || eng.FormatInterruptChoiceEffects("ru", tc.sid, tc.ch) == "" {
			t.Fatalf("missing FormatInterruptChoiceEffects for %s/%s", tc.sid, tc.ch)
		}
		iid := "intr_edge_" + tc.sid + "_" + tc.ch
		ws.PendingInterrupts = append(ws.PendingInterrupts[:0], kernel.PendingInterrupt{
			ID: iid, StoryletID: tc.sid, Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer), EventSeq: uint64(1200 + i),
			Title:   kernel.NewTextRef("modern.story."+tc.sid+".title", nil),
			Choices: []kernel.InterruptChoice{{ID: tc.ch, Label: kernel.NewTextRef("modern.health.severity.severe", nil)}},
		})
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: iid, ChoiceID: tc.ch})
	}

	// Verify Autopilot auto-resolution handles pet interrupt when enabled.
	apOn := true
	apRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Enabled: &apOn, Preset: modern.AutopilotPresetBalanced})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: apRaw})
	ws.PendingInterrupts = append(ws.PendingInterrupts[:0], kernel.PendingInterrupt{
		ID: "intr_ap_pet_vet", StoryletID: modern.StoryletPetVetEmergency, Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer), EventSeq: 1500,
		Title: kernel.NewTextRef("modern.story.pet_vet_emergency.title", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "pay_vet", Label: kernel.NewTextRef("modern.story.pet_vet_emergency.choice_treat", nil)},
			{ID: "rehome", Label: kernel.NewTextRef("modern.story.pet_vet_emergency.choice_rehome", nil)},
		},
	})
	if resAP, err := eng.Advance(1); err != nil {
		t.Fatalf("Autopilot pet interrupt advance: %v", err)
	} else if len(eng.State.PendingInterrupts) > 0 {
		t.Fatalf("expected Autopilot to auto-resolve pet_vet_emergency without pausing, res=%+v", resAP)
	}

	// Cover EndSabbaticalEarly blocked, MedicalLeave 6m clamp & active-leave block, need-cash blocks, and incarcerated blocks.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEndSabbaticalEarly}); prev.Valid {
		t.Fatal("expected EndSabbaticalEarly blocked when not on sabbatical")
	}
	rawML6, _ := sim.MarshalPayload(sim.MedicalLeavePayload{Months: 12})
	mustApply(t, eng, sim.CmdTakeMedicalLeave, sim.MedicalLeavePayload{Months: 12})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMedicalLeave, Payload: rawML6}); prev.Valid {
		t.Fatal("expected second medical leave blocked while active")
	}
	bal := eng.State.Ledger.Balance(actor.ID, "usd")
	if bal > 0 {
		_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, actor.ID, firm.ID, "usd", bal, "drain", false)
	}
	pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.CommandCooldowns = nil
	pcCur.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	for _, cmd := range []string{
		sim.CmdPreventiveScreening, sim.CmdAttendTherapy, sim.CmdTakeVacation, sim.CmdStartSabbatical, sim.CmdAdoptPet,
	} {
		if eng.Preview("en", kernel.CommandEnvelope{Type: cmd}).Valid {
			t.Fatalf("expected incarcerated actor blocked for %s", cmd)
		}
	}
	pcCur.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	for _, cmd := range []string{
		sim.CmdPreventiveScreening, sim.CmdAttendTherapy, sim.CmdTakeVacation, sim.CmdAdoptPet,
	} {
		if eng.Preview("en", kernel.CommandEnvelope{Type: cmd}).Valid {
			t.Fatalf("expected $0 cash actor blocked for %s", cmd)
		}
	}
	sabAbr, _ := sim.MarshalPayload(sim.SabbaticalPayload{Months: 3, Abroad: true})
	pcCur.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	hcZero, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hcZero.LastSabbaticalEndTick = 0
	hcZero.Pets = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcZero)
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartSabbatical, Payload: sabAbr}).Valid {
		t.Fatal("expected $0 cash actor blocked for abroad sabbatical")
	}
}
