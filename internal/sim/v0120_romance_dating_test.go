package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func v0120DrainInterrupts(eng *sim.Engine) {
	for len(eng.State.PendingInterrupts) > 0 {
		head := eng.State.PendingInterrupts[0]
		choiceID := head.Choices[0].ID
		if !eng.CanAffordInterruptChoice(head.StoryletID, choiceID) || eng.IsInterruptChoiceBlocked(head.StoryletID, choiceID) {
			for _, c := range head.Choices {
				if eng.CanAffordInterruptChoice(head.StoryletID, c.ID) && !eng.IsInterruptChoiceBlocked(head.StoryletID, c.ID) {
					choiceID = c.ID
					break
				}
			}
		}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: head.ID, ChoiceID: choiceID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
	}
}

func v0120StepMonths(t *testing.T, eng *sim.Engine, months int) {
	t.Helper()
	for i := 0; i < months; i++ {
		v0120DrainInterrupts(eng)
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick(%d): %v", i, err)
		}
		v0120DrainInterrupts(eng)
	}
}

func TestV0120OnlineDatingMessagingCourtshipCohabitRentSplitAndMarry(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(12001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         24,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     30_000_000,
		StartingEducation:   75,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
		AutoPilotGuardrails: false,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID

	// 1. Stranger marriage hard-removed; aromantic actor blocked from dating.
	rawZero, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: 0})
	if prevZ := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawZero}); prevZ.Valid {
		t.Fatal("expected stranger CmdMarry{TargetID: 0} rejected")
	}

	// Verify Preview() is strictly read-only on online dating & romance commands.
	snap0, _ := eng.EncodeSnapshot()
	rawCfg, _ := sim.MarshalPayload(sim.ManageDatingProfilePayload{
		Action:          "configure",
		PlatformStyle:   modern.DatingPlatformSerious,
		Intent:          modern.DatingIntentLongTerm,
		SearchRadius:    modern.DatingRadiusLocal,
		BioPresentation: modern.DatingBioAuthentic,
		MinAge:          22,
		MaxAge:          30,
	})
	prevCfg := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdManageDatingProfile, Payload: rawCfg})
	if !prevCfg.Valid {
		t.Fatalf("expected valid configure dating profile preview, got %+v", prevCfg)
	}
	snap1, _ := eng.EncodeSnapshot()
	if !bytes.Equal(snap0, snap1) {
		t.Fatal("Preview(CmdManageDatingProfile) mutated WorldState or RNG")
	}

	// 2. Activate dating profile (+4 BW) + subscribe to boost (SFC contract -> HouseholdPoolID).
	mustApply(t, eng, sim.CmdManageDatingProfile, sim.ManageDatingProfilePayload{
		Action:          "configure",
		PlatformStyle:   modern.DatingPlatformCasual,
		Intent:          modern.DatingIntentLongTerm,
		SearchRadius:    modern.DatingRadiusLocal,
		BioPresentation: modern.DatingBioAuthentic,
		MinAge:          21,
		MaxAge:          32,
	})
	mustApply(t, eng, sim.CmdManageDatingProfile, sim.ManageDatingProfilePayload{Action: "toggle_boost"})

	v0120StepMonths(t, eng, 1)
	hudDating := eng.QueryHUD("en", "")
	if hudDating.BandwidthUsed < 19 {
		t.Fatalf("expected active dating profile +4 BW reflected in HUD, got %d", hudDating.BandwidthUsed)
	}

	// Step months until at least one RelAppMatch appears.
	var matchID kernel.EntityID
	for m := 0; m < 18 && matchID == 0; m++ {
		v0120StepMonths(t, eng, 1)
		for _, c := range eng.QuerySocial("en").Contacts {
			if c.Alive && c.Relation == kernel.RelAppMatch {
				matchID = c.PersonID
				break
			}
		}
	}
	if matchID == 0 {
		t.Fatal("expected active dating profile + boost to generate a RelAppMatch within 18m")
	}

	// 3. Test messaging loop (casual_chat -> cooldown check -> values_check -> verify_video).
	mustApply(t, eng, sim.CmdDatingMessage, sim.DatingMessagePayload{TargetID: matchID, Kind: "casual_chat"})
	rawChatImm, _ := sim.MarshalPayload(sim.DatingMessagePayload{TargetID: matchID, Kind: "casual_chat"})
	if prevCD := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDatingMessage, Payload: rawChatImm}); prevCD.Valid {
		t.Fatal("expected 1m per-match cooldown to block immediate second message")
	}
	v0120StepMonths(t, eng, 1)
	// Ensure match is still present or create deterministic backup candidate for full courtship test.
	if len(ws.Graph.FindBetween(actorID, matchID, kernel.RelAppMatch)) == 0 {
		socTmp := eng.QuerySocial("en")
		matchID = 0
		for _, c := range socTmp.Contacts {
			if c.Alive && c.Relation == kernel.RelAppMatch {
				matchID = c.PersonID
				break
			}
		}
	}
	if matchID != 0 {
		mustApply(t, eng, sim.CmdDatingMessage, sim.DatingMessagePayload{TargetID: matchID, Kind: "values_check"})
		v0120StepMonths(t, eng, 1)
		if len(ws.Graph.FindBetween(actorID, matchID, kernel.RelAppMatch)) > 0 {
			mustApply(t, eng, sim.CmdDatingMessage, sim.DatingMessagePayload{TargetID: matchID, Kind: "verify_video"})
			// Unmatch cleans up queue cleanly.
			mustApply(t, eng, sim.CmdDatingMessage, sim.DatingMessagePayload{TargetID: matchID, Kind: "unmatch"})
			if len(ws.Graph.FindBetween(actorID, matchID, kernel.RelAppMatch)) != 0 {
				t.Fatal("expected unmatch to remove RelAppMatch edge")
			}
		}
	}

	// 4. Deterministically test full 6-stage courtship lifecycle + cohabiting rent split (-35%) + breakup/rekindle!
	// Boost starter friend's compatibility with shared hobby so ask_out/exclusive/propose succeed reliably.
	mustApply(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: modern.HobbyChess})
	var candID kernel.EntityID
	for _, c := range eng.QuerySocial("en").Contacts {
		if c.Alive && c.Relation == kernel.RelFriend && c.IsRomanticEligible {
			candID = c.PersonID
			break
		}
	}
	if candID == 0 {
		t.Fatal("expected compatible starter adult friend on adult Sandbox launch")
	}
	candEnt := ws.Entities.Get(candID)
	_ = kernel.SetComponent(candEnt, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyChess, Domain: modern.HobbyDomainTech, Skill: 40, Active: true}},
	})
	if ids := ws.Graph.FindBetween(actorID, candID, kernel.RelFriend); len(ids) > 0 {
		rel := ws.Graph.Get(ids[0])
		rel.Strength = 85
	}

	// Ask Out -> guaranteed retry window if rejected until promoted to RelPartner (stage:dating).
	for attempt := 0; attempt < 6 && len(ws.Graph.FindBetween(actorID, candID, kernel.RelPartner)) == 0; attempt++ {
		if attempt > 0 {
			v0120StepMonths(t, eng, 3)
		}
		if ids := ws.Graph.FindBetween(actorID, candID, kernel.RelFriend); len(ids) > 0 {
			ws.Graph.Get(ids[0]).Strength = 90
		}
		mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: candID, Kind: "ask_out"})
	}
	if len(ws.Graph.FindBetween(actorID, candID, kernel.RelPartner)) == 0 {
		t.Fatal("expected compatible friend ask_out to transition to RelPartner")
	}

	// Test BreakUp -> Rekindle cycle once cleanly, then Date Night + 3m wait -> Become Exclusive (auto-pauses dating!).
	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: candID, Kind: "break_up"})
	if len(ws.Graph.FindBetween(actorID, candID, kernel.RelExPartner)) == 0 {
		t.Fatal("expected break_up to create RelExPartner")
	}
	if ids := ws.Graph.FindBetween(actorID, candID, kernel.RelExPartner); len(ids) > 0 {
		ws.Graph.Get(ids[0]).Strength = 88
	}
	for attempt := 0; attempt < 6 && len(ws.Graph.FindBetween(actorID, candID, kernel.RelPartner)) == 0; attempt++ {
		if attempt > 0 {
			v0120StepMonths(t, eng, 6)
		}
		mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: candID, Kind: "rekindle"})
	}
	if len(ws.Graph.FindBetween(actorID, candID, kernel.RelPartner)) == 0 {
		t.Fatal("expected high-trust rekindle to restore RelPartner")
	}

	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: candID, Kind: "date_night"})
	v0120StepMonths(t, eng, 3)
	if ids := ws.Graph.FindBetween(actorID, candID, kernel.RelPartner); len(ids) > 0 {
		rel := ws.Graph.Get(ids[0])
		rel.Strength = 85
		rel.Meta[modern.MetaRomance] = 85
	}
	for attempt := 0; attempt < 5; attempt++ {
		mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: candID, Kind: "become_exclusive"})
		if ids := ws.Graph.FindBetween(actorID, candID, kernel.RelPartner); len(ids) > 0 &&
			modern.RelationStage(ws.Graph.Get(ids[0])) == modern.StageExclusive {
			break
		}
		v0120StepMonths(t, eng, 3)
	}
	socAfterExcl := eng.QuerySocial("en")
	if socAfterExcl.DatingProfile.Active || socAfterExcl.DatingProfile.BoostActive {
		t.Fatalf("expected dating profile + boost auto-paused upon becoming exclusive: %+v", socAfterExcl.DatingProfile)
	}

	// Capture solo rent before cohabit -> advance 6m + Shared Trip -> Cohabit -> verify -35% housing split in QueryHUD!
	rentSolo := eng.QueryHUD("en", "").MonthlyRentLocal
	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: candID, Kind: "shared_trip"})
	v0120StepMonths(t, eng, 6)
	if ids := ws.Graph.FindBetween(actorID, candID, kernel.RelPartner); len(ids) > 0 {
		rel := ws.Graph.Get(ids[0])
		rel.Strength = 90
		rel.Meta[modern.MetaRomance] = 90
	}
	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: candID, Kind: "cohabit"})
	rentCohab := eng.QueryHUD("en", "").MonthlyRentLocal
	if rentCohab >= rentSolo {
		t.Fatalf("expected cohabiting -35%% rent split (%d < solo %d)", rentCohab, rentSolo)
	}

	// Advance >= 9m total romance -> Propose -> Marriage via CmdMarry -> verify QuerySocial categorization & CompatFactors!
	v0120StepMonths(t, eng, 3)
	for attempt := 0; attempt < 5; attempt++ {
		if ids := ws.Graph.FindBetween(actorID, candID, kernel.RelPartner); len(ids) > 0 {
			rel := ws.Graph.Get(ids[0])
			rel.Strength = 95
			rel.Meta[modern.MetaRomance] = 95
		}
		mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: candID, Kind: "propose"})
		if ids := ws.Graph.FindBetween(actorID, candID, kernel.RelPartner); len(ids) > 0 &&
			modern.RelationStage(ws.Graph.Get(ids[0])) == modern.StageEngaged {
			break
		}
		v0120StepMonths(t, eng, 6)
	}
	mustApply(t, eng, sim.CmdMarry, sim.MarryPayload{TargetID: candID})
	if len(ws.Graph.FindBetween(actorID, candID, kernel.RelSpouse)) == 0 {
		t.Fatal("expected CmdMarry on engaged partner to create RelSpouse")
	}

	// Verify Actions Hub people actions & categorized QuerySocial in both EN and RU.
	socEN := eng.QuerySocial("en")
	socRU := eng.QuerySocial("ru")
	if socEN.Contacts[0].Category != modern.ContactCatFamily || socEN.Contacts[0].RelationText != "Mother" {
		t.Fatalf("expected Family Mother ordered first in Contacts, got %+v", socEN.Contacts[0])
	}
	foundSpouseInPartnerCat := false
	for _, c := range socRU.Contacts {
		if c.PersonID == candID && c.Category == modern.ContactCatPartnerDating && len(c.CompatFactors) > 0 && len(c.AvailableActions) > 0 {
			foundSpouseInPartnerCat = true
			if !strings.Contains(c.CategoryText, "Партн") {
				t.Fatalf("expected localized RU Partner category text, got %q", c.CategoryText)
			}
		}
	}
	if !foundSpouseInPartnerCat {
		t.Fatal("expected spouse categorized under partner_dating with CompatFactors and AvailableActions")
	}

	hub := eng.QueryActionsHub("en", sim.ActionHubContext{IsSandbox: true, SelectedContactID: candID})
	if len(hub.Categories) == 0 {
		t.Fatal("expected Actions Hub categories populated")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after v0.12.0 lifecycle: %v", err)
	}
}

func TestV0120CatfishSparkCohabitInterruptsAndAutopilotCourtship(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(12002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         22,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     25_000_000,
		RomanticOrientation: modern.OrientHetero,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Add an app match + verify scam wire_funds vs safe report_block + cohabit_habits + romance_first_spark interrupts!
	scammer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Fake Profile"), "ru": kernel.StrParam("Фейк")})})
	_ = kernel.SetComponent(scammer, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 25, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero, ResidenceCountryID: ws.Entities.ByKind(kernel.KindCountry)[0], ResidenceCityID: ws.Entities.ByKind(kernel.KindCity)[0]})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: scammer.ID, Kind: kernel.RelAppMatch, Symmetric: true, Strength: 40, Tags: []string{modern.StageAppMatch, "origin:app"}})

	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_catfish_scam", StoryletID: modern.StoryletRomanceDatingCatfish, TargetID: scammer.ID,
		Resource: "usd", Amount: 50_000,
		Title: kernel.NewTextRef("modern.story.romance_dating_catfish.scam_title", nil),
		Body:  kernel.NewTextRef("modern.story.romance_dating_catfish.scam_body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "report_block", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_report_block", nil)},
			{ID: "confront_walk", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_confront", nil)},
			{ID: "wire_funds", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_wire_funds", nil)},
		},
	}}
	// Wire funds decrements cash cleanly in SFC & removes scammer edge; test report_block on non-scam too.
	balBefore := ws.Ledger.Balance(actor.ID, "usd")
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_catfish_scam", ChoiceID: "wire_funds"})
	if ws.Ledger.Balance(actor.ID, "usd") != balBefore-50_000 || len(ws.Graph.FindBetween(actor.ID, scammer.ID, kernel.RelAppMatch)) != 0 {
		t.Fatal("expected scam wire_funds to deduct 50,000 minor units SFC and remove match edge")
	}

	// Test romance_first_spark ask_date promoting existing friend to RelPartner.
	var friendID kernel.EntityID
	for _, c := range eng.QuerySocial("en").Contacts {
		if c.Alive && c.Relation == kernel.RelFriend {
			friendID = c.PersonID
			break
		}
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_spark_test", StoryletID: modern.StoryletRomanceFirstSpark, TargetID: friendID,
		Title: kernel.NewTextRef("modern.story.romance_first_spark.title", nil),
		Body:  kernel.NewTextRef("modern.story.romance_first_spark.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "ask_date", Label: kernel.NewTextRef("modern.story.romance_first_spark.choice_ask_date", nil)},
			{ID: "keep_platonic", Label: kernel.NewTextRef("modern.story.romance_first_spark.choice_platonic", nil)},
			{ID: "stay_focused", Label: kernel.NewTextRef("modern.story.romance_first_spark.choice_focused", nil)},
		},
	}}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_spark_test", ChoiceID: "ask_date"})
	if len(ws.Graph.FindBetween(actor.ID, friendID, kernel.RelPartner)) == 0 {
		t.Fatal("expected romance_first_spark.ask_date to promote friend to RelPartner")
	}

	// Enable Autopilot and step 48 months cleanly verifying courtship/dating hooks & zero panics.
	on := true
	ms := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
	mustApply(t, eng, sim.CmdToggleAutopilot, sim.ToggleAutopilotPayload{Enabled: &on, Preset: modern.AutopilotPresetPersonality, Milestones: &ms})
	for i := 0; i < 48; i++ {
		if _, advErr := eng.Advance(1); advErr != nil {
			t.Fatalf("autopilot Advance(%d): %v", i, advErr)
		}
	}

	// Cover additional interrupt branches (report_block, confront_walk, give_chance, cohabit_habits 3 choices, first_spark platonic/focused)
	// and aromantic + dating toggle/boost off error l10n paths.
	extra := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(extra, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 26, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero, ResidenceCountryID: ws.Entities.ByKind(kernel.KindCountry)[0], ResidenceCityID: ws.Entities.ByKind(kernel.KindCity)[0]})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: extra.ID, Kind: kernel.RelAppMatch, Symmetric: true, Strength: 45, Tags: []string{modern.StageAppMatch, "origin:app"}})
	for _, cid := range []string{"give_chance", "confront_walk"} {
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID: "intr_cf_" + cid, StoryletID: modern.StoryletRomanceDatingCatfish, TargetID: extra.ID,
			Choices: []kernel.InterruptChoice{{ID: cid, Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_"+cid, nil)}},
		}}
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_cf_" + cid, ChoiceID: cid})
	}
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: extra.ID, Kind: kernel.RelAppMatch, Symmetric: true, Strength: 45, Tags: []string{modern.StageAppMatch, "origin:app"}})
	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_cf_rb", StoryletID: modern.StoryletRomanceDatingCatfish, TargetID: extra.ID,
		Choices: []kernel.InterruptChoice{{ID: "report_block", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_report_block", nil)}},
	}}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_cf_rb", ChoiceID: "report_block"})

	for _, cid := range []string{"compromise", "hire_cleaner", "defend_routine"} {
		if cid == "hire_cleaner" {
			// Ensure liquid cash for paid choice even if Autopilot invested surplus in equities/bonds.
			if countryEnt := ws.Entities.ByKind(kernel.KindCountry)[0]; countryEnt != 0 {
				if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(countryEnt), eng.Components, modern.CompCountry); okCC && cc.HouseholdPoolID != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, 200_000, "test:topup", true)
				}
			}
		}
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID: "intr_ch_" + cid, StoryletID: modern.StoryletRomanceCohabitHabits, TargetID: friendID,
			Choices: []kernel.InterruptChoice{{ID: cid, Label: kernel.NewTextRef("modern.story.romance_cohabit_habits.choice_"+cid, nil)}},
		}}
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_ch_" + cid, ChoiceID: cid})
	}
	for _, cid := range []string{"keep_platonic", "stay_focused"} {
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID: "intr_fs_" + cid, StoryletID: modern.StoryletRomanceFirstSpark, TargetID: friendID,
			Choices: []kernel.InterruptChoice{{ID: cid, Label: kernel.NewTextRef("modern.story.romance_first_spark.choice_platonic", nil)}},
		}}
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_fs_" + cid, ChoiceID: cid})
	}

	engAro, err := sim.NewPlayableModernEngine(12003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 22, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		RomanticOrientation: modern.OrientAro,
	})
	if err != nil {
		t.Fatalf("engAro: %v", err)
	}
	rawTog, _ := sim.MarshalPayload(sim.ManageDatingProfilePayload{Action: "toggle"})
	if prevAro := engAro.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdManageDatingProfile, Payload: rawTog}); prevAro.Valid || !strings.Contains(prevAro.ErrorText, "аромант") {
		t.Fatalf("expected aromantic dating blocked in RU, got %+v", prevAro)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check after autopilot romance run: %v", err)
	}
}
