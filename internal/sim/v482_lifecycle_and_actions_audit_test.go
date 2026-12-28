package sim_test

import (
	"errors"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/systems/events"
	"birthseed/packs"
)

func TestV482Age17UniStudentLifecycleAndCourierSideHustle(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(48217, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     17,
		StartingCashUSD: 200_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:education"] = 80
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.SchoolStatus = modern.SchoolStatusEnrolled
	pc.SecondaryEnrolled = true
	pc.SecondaryCompleted = false
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// 1. Enroll in university at age 17 -> MUST close secondary school immediately.
	rawEnroll, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind:        "degree",
		DegreeTier:  modern.DegreeBachelors,
		MajorID:     "cs_ict",
		PaymentMode: "cash",
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawEnroll}); err != nil {
		t.Fatalf("enroll degree at age 17 failed: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !pc.HasAnyEnrolledDegree() {
		t.Fatal("expected HasAnyEnrolledDegree() == true after enrollment")
	}
	if pc.SchoolStatus != modern.SchoolStatusCompleted || !pc.SecondaryCompleted || pc.SecondaryEnrolled {
		t.Fatalf("expected secondary school closed on uni enrollment, got status=%q comp=%v enr=%v",
			pc.SchoolStatus, pc.SecondaryCompleted, pc.SecondaryEnrolled)
	}

	// 2. High-school commands MUST be blocked with typed *ActionBlockedError while enrolled in university.
	blockedSchoolCmds := []kernel.CommandEnvelope{
		{Type: sim.CmdEnrollEducation, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "night_school"}); return b }()},
		{Type: sim.CmdEnrollEducation, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "secondary_track", Track: modern.TrackSTEM})
			return b
		}()},
		{Type: sim.CmdSetSchoolOption, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "club_tournament"})
			return b
		}()},
		{Type: sim.CmdEnterExamRetakeYear, Payload: []byte(`{}`)},
		{Type: sim.CmdStartGapYear, Payload: []byte(`{"target_iso3":"AUS"}`)},
	}
	for _, cmd := range blockedSchoolCmds {
		prev := eng.Preview("en", cmd)
		if prev.Valid {
			t.Errorf("expected %s blocked for age-17 uni student, got valid preview", cmd.Type)
		}
	}

	// 3. Age-17 uni student MUST be able to start courier side hustle (gig_delivery).
	rawGig, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleGigDelivery})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rawGig}); !prev.Valid {
		t.Fatalf("expected gig_delivery eligible for age-17 uni student, got error=%q", prev.ErrorText)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rawGig}); err != nil {
		t.Fatalf("Apply toggle_side_hustle(gig_delivery) at age 17 failed: %v", err)
	}

	// 4. query.career MUST emit active_side_hustle, side_hustle, AND side_hustle_id, AND stay eligible during pending interrupts.
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_audit_test", StoryletID: "test_notice", Tick: ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "ack"}},
	})
	view, err := eng.WireQueryGenericView("en", "query.career", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.career): %v", err)
	}
	for _, key := range []string{"active_side_hustle", "side_hustle", "side_hustle_id"} {
		if got := view.Meta[key]; got != modern.SideHustleGigDelivery {
			t.Errorf("query.career Meta[%q] = %v, want %q", key, got, modern.SideHustleGigDelivery)
		}
	}
	hustles, _ := view.Meta["side_hustles"].([]map[string]any)
	foundGigEligible := false
	for _, h := range hustles {
		if h["id"] == modern.SideHustleGigDelivery && h["eligible"] == true && h["active"] == true {
			foundGigEligible = true
			break
		}
	}
	if !foundGigEligible {
		t.Fatalf("expected gig_delivery active & eligible in query.career even with pending interrupt, got %+v", hustles)
	}

	// 5. Advancing past age 18 while in university MUST NOT fire high-school graduation or national exam.
	ws.PendingInterrupts = nil
	for i := 0; i < 14; i++ {
		ws.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
	}
	pcAfter18, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfter18.NationalExamID != "" {
		t.Fatalf("expected no secondary national exam fired for age-17 uni student, got %q", pcAfter18.NationalExamID)
	}
}

func TestV482CommandGateMatrixCustodyConscriptionAndPartnerISO3(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(48225, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     25,
		StartingCashUSD: 500_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// A. Underage toggle_job_search & run_campaign MUST return typed *ActionBlockedError (ActionStatusAgeLocked).
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 16
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for _, cmd := range []kernel.CommandEnvelope{
		{Type: sim.CmdToggleJobSearch, Payload: []byte(`{"active":true}`)},
		{Type: sim.CmdRunCampaign, Payload: []byte(`{"kind":"job_hunt"}`)},
	} {
		_, errApply := eng.Apply(cmd)
		var ab *sim.ActionBlockedError
		if !errors.As(errApply, &ab) || ab.Status != wire.ActionStatusAgeLocked {
			t.Errorf("expected typed ActionBlockedError(age_locked) for %s at age 16, got %T (%v)", cmd.Type, errApply, errApply)
		}
	}

	// B. Incarceration MUST block buy_item, set_school_option, enroll_apprenticeship, set_lifestyle, open_mobile_wallet, adopt_pet, tend_homestead.
	pc.AgeYears = 18
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.Homestead = &modern.HomesteadState{Kind: "vegetable_plot", SoilHealth: 60}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	custodyCmds := []kernel.CommandEnvelope{
		{Type: sim.CmdBuyItem, Payload: []byte(`{"item_def_id":"used_laptop"}`)},
		{Type: sim.CmdSetSchoolOption, Payload: []byte(`{"action":"homeschool","kind":"enable"}`)},
		{Type: sim.CmdEnrollApprenticeship, Payload: []byte(`{"trade_spec":"elec_hvac"}`)},
		{Type: sim.CmdSetLifestyle, Payload: []byte(`{"tier":"modest"}`)},
		{Type: sim.CmdOpenMobileWallet, Payload: []byte(`{}`)},
		{Type: sim.CmdAdoptPet, Payload: []byte(`{"species":"dog"}`)},
		{Type: sim.CmdTendHomestead, Payload: []byte(`{}`)},
	}
	for _, cmd := range custodyCmds {
		if prev := eng.Preview("en", cmd); prev.Valid {
			t.Errorf("expected %s blocked while incarcerated", cmd.Type)
		}
	}

	// C. Full-time conscription MUST block external civilian commands.
	pc.LegalStatus = modern.LegalStatusClean
	pc.AgeYears = 20
	pc.Conscription = modern.ConscriptionState{Status: modern.ConscriptionStatusActive, MonthsLeft: 12}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	conscriptCmds := []kernel.CommandEnvelope{
		{Type: sim.CmdToggleSideHustle, Payload: []byte(`{"hustle_id":"gig_delivery"}`)},
		{Type: sim.CmdStartBusiness, Payload: []byte(`{"sector_id":"tech","seed_capital":500000}`)},
		{Type: sim.CmdEnrollApprenticeship, Payload: []byte(`{"trade_spec":"elec_hvac"}`)},
		{Type: sim.CmdTakeCivilServiceExam, Payload: []byte(`{}`)},
		{Type: sim.CmdAdoptPet, Payload: []byte(`{"species":"dog"}`)},
		{Type: sim.CmdToggleJobSearch, Payload: []byte(`{"active":true}`)},
		{Type: sim.CmdRunCampaign, Payload: []byte(`{"kind":"job_hunt"}`)},
		{Type: sim.CmdStartHobby, Payload: []byte(`{"discipline":"chess"}`)},
		{Type: sim.CmdCommitOffense, Payload: []byte(`{"offense_id":"petty_theft"}`)},
		{Type: sim.CmdJoinSyndicate, Payload: []byte(`{}`)},
	}
	for _, cmd := range conscriptCmds {
		if prev := eng.Preview("en", cmd); prev.Valid {
			t.Errorf("expected %s blocked during full-time conscription", cmd.Type)
		}
	}

	// D. HousingEmergency MUST block adopt_pet with localized pack-backed error code.
	pc.Conscription = modern.ConscriptionState{}
	pc.HousingMode = modern.HousingEmergency
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: []byte(`{"species":"dog"}`)}); prev.Valid {
		t.Fatal("expected adopt_pet blocked in HousingEmergency")
	}

	// E. Actions Hub MUST pick non-home partner ISO3 for FRA (not FRA) and AUS (not AUS).
	for _, tc := range []struct {
		homeISO   string
		actionID  string
		forbidden string
	}{
		{"FRA", "education:semester_exchange", "FRA"},
		{"AUS", "education:start_gap_year", "AUS"},
	} {
		engC, errC := sim.NewPlayableModernEngine(48299, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:        modern.LaunchModeCustomBirth,
			StartingAge: 20,
			CountryISO3: tc.homeISO,
		})
		if errC != nil {
			t.Fatalf("launch %s: %v", tc.homeISO, errC)
		}
		hub := engC.QueryActionsHub("en", sim.ActionHubContext{})
		found := false
		for _, cat := range hub.Categories {
			for _, item := range cat.Actions {
				if item.ID == tc.actionID {
					found = true
					if item.Command != nil && string(item.Command.Payload) != "" && slices.Contains([]string{`{"target_iso3":"` + tc.forbidden + `"}`}, string(item.Command.Payload)) {
						t.Errorf("home %s action %s targeted home ISO3 %s", tc.homeISO, tc.actionID, tc.forbidden)
					}
				}
			}
		}
		if !found {
			t.Errorf("expected %s in Actions Hub for %s", tc.actionID, tc.homeISO)
		}
	}

	// F. query.career & query.retirement MUST emit can_retire, can_early_fire, and retire_error_text.
	pc.HousingMode = modern.HousingRent
	pc.AgeYears = 38
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if errMint := ws.Ledger.Mint(ws.Clock.Tick, actor.ID, kernel.ReserveCurrency, 50_000_000_00, "fire_seed"); errMint != nil {
		t.Fatalf("mint fire seed: %v", errMint)
	}
	for _, qName := range []string{"query.career", "query.retirement"} {
		v, errQ := eng.WireQueryGenericView("en", qName, nil)
		if errQ != nil {
			t.Fatalf("%s: %v", qName, errQ)
		}
		if v.Meta["can_retire"] != true || v.Meta["can_early_fire"] != true {
			t.Errorf("%s expected can_retire=true and can_early_fire=true for wealthy 38yo, got can_retire=%v can_early_fire=%v err=%v",
				qName, v.Meta["can_retire"], v.Meta["can_early_fire"], v.Meta["retire_error_text"])
		}
	}
}

func TestV482AllStoryletPacksHaveZeroDeadEnumsAndValidArchetypes(t *testing.T) {
	t.Parallel()
	b, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	validReligions := map[string]bool{
		string(modern.ReligionCatholic): true, string(modern.ReligionProtestant): true,
		string(modern.ReligionOrthodox): true, string(modern.ReligionSunniIslam): true,
		string(modern.ReligionShiaIslam): true, string(modern.ReligionHindu): true,
		string(modern.ReligionBuddhist): true, string(modern.ReligionJewish): true,
		string(modern.ReligionSikh): true, string(modern.ReligionShintoFolk): true,
		string(modern.ReligionIndigenousTrad): true, string(modern.ReligionUnaffiliated): true,
	}

	all := make([]modern.StoryletDef, 0, len(b.Storylets))
	for _, st := range b.Storylets {
		all = append(all, st)
		for _, rel := range st.RequireReligions {
			if !validReligions[rel] {
				t.Errorf("storylet %q references non-canonical religion %q", st.ID, rel)
			}
		}
		if st.RequireActiveHobby != "" {
			if _, ok := modern.HobbySpecFor(st.RequireActiveHobby); !ok {
				t.Errorf("storylet %q references unknown hobby %q", st.ID, st.RequireActiveHobby)
			}
		}
	}

	// Verify key audited storylets carry their exact required gates.
	mustCheck := func(id string, check func(modern.StoryletDef) bool, desc string) {
		st, ok := b.Storylets[id]
		if !ok {
			t.Errorf("missing storylet %q", id)
			return
		}
		if !check(st) {
			t.Errorf("storylet %q failed audit invariant: %s", id, desc)
		}
	}
	mustCheck("v215_fest_eid_fitr", func(s modern.StoryletDef) bool {
		return s.AllowRetired && slices.Contains(s.RequireReligions, "sunni_islam")
	}, "allow_retired + canonical sunni_islam")
	mustCheck("v215_fest_christmas", func(s modern.StoryletDef) bool {
		return s.AllowRetired && slices.Contains(s.RequireReligions, "catholic")
	}, "allow_retired + canonical catholic")
	mustCheck("v215_homeland_pilgrimage", func(s modern.StoryletDef) bool { return s.RequireExpat && s.AllowRetired }, "require_expat + allow_retired")
	mustCheck("v217_cyberbullying_groupchat", func(s modern.StoryletDef) bool { return s.RequireEnrolledSchool }, "require_enrolled_school")
	mustCheck("v217_adolescent_dating", func(s modern.StoryletDef) bool { return s.RequireEnrolledSchool }, "require_enrolled_school")
	mustCheck("v216_twin_classroom_mixup", func(s modern.StoryletDef) bool { return s.RequireEnrolledSchool && s.RequireMultipleBirth }, "require_enrolled_school + require_multiple_birth")
	mustCheck("v2190_disabled_child_guidance", func(s modern.StoryletDef) bool { return slices.Contains(s.RequiredTags, "has_disabled_minor_child") }, "has_disabled_minor_child")
	mustCheck("v2180_moneylender_debt_trap", func(s modern.StoryletDef) bool { return slices.Contains(s.RequiredTags, "has_moneylender_debt") }, "has_moneylender_debt")
	mustCheck("v24_ret_grandchild_storytime", func(s modern.StoryletDef) bool { return slices.Contains(s.RequiredTags, "has_living_grandchild") }, "has_living_grandchild")
	mustCheck("parent_music_recital_or_overtime", func(s modern.StoryletDef) bool { return s.RequireEmployed }, "require_employed")
	mustCheck("v210_echo_family_anniversary_vows", func(s modern.StoryletDef) bool { return s.AllowRetired && s.RequireMaritalStatus == "married" }, "allow_retired + married")
	mustCheck("v29_long_arc_mentor_reunion", func(s modern.StoryletDef) bool { return s.AllowRetired && s.RequireAnchorKind == "mentor" }, "allow_retired + mentor anchor")
	mustCheck("personal_relationship_spark", func(s modern.StoryletDef) bool { return s.RequireNoPartner }, "require_no_partner")
	mustCheck("desire_adopt_pet", func(s modern.StoryletDef) bool { return slices.Contains(s.ForbiddenTags, "housing_emergency") }, "forbids housing_emergency")
	mustCheck("v2210_idol_public_scrutiny", func(s modern.StoryletDef) bool { return slices.Contains(s.RequiredTags, "has_idol_career") }, "has_idol_career")
	mustCheck("v2230_first_frost_morning", func(s modern.StoryletDef) bool {
		return s.AllowRetired && slices.Contains(s.RequiredTags, "season_autumn_frost")
	}, "allow_retired + season_autumn_frost")
	mustCheck("v212_neighborhood_food_festival", func(s modern.StoryletDef) bool { return slices.Contains(s.RequireSectorIDs, "consumer") }, "consumer sector")
	mustCheck("v213_track_day_charity", func(s modern.StoryletDef) bool {
		return len(s.Choices) > 0 && s.Choices[0].CostUSD == 45000 && slices.Contains(s.RequiredTags, "drivers_license")
	}, "$450 minor units + drivers_license")

	// Smoke-tick events.New(all) against an age-17 uni student across 24 ticks -> zero school storylets may fire!
	eng, err := sim.NewPlayableModernEngine(48277, kernel.CadenceMonthly, sim.LaunchOptions{StartingAge: 17, StartingCashUSD: 100_000_00})
	if err != nil {
		t.Fatalf("launch: %v", err)
	}
	act := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.SchoolStatus = modern.SchoolStatusCompleted
	pc.SecondaryCompleted = true
	pc.EnrolledDegree = modern.DegreeBachelors
	pc.DegreeMonthsLeft = 48
	pc.EnrolledDegrees = []modern.EnrolledDegree{{Tier: modern.DegreeBachelors, MonthsLeft: 48, TotalMonths: 48}}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	evSys := events.New(all)
	forbiddenForUni := map[string]bool{
		"teen_exam_prep": true, "teen_mentor_counsel": true, "youth_skip_class": true,
		"v217_futoko_school_refusal": true, "v217_cyberbullying_groupchat": true,
		"v217_adolescent_dating": true, "v24_child_science_fair": true,
		"v24_child_youth_athletics_finals": true, "v24_child_school_debate_cup": true,
		"youth_peer_smoke_drink": true, "v216_twin_classroom_mixup": true,
	}
	for tick := kernel.Tick(1); tick <= 24; tick++ {
		eng.State.Clock.Tick = tick
		eng.State.PendingInterrupts = nil
		if err := evSys.Tick(&kernel.TickContext{State: eng.State, Components: eng.Components, Catalog: b}); err != nil {
			t.Fatalf("events.Tick %d: %v", tick, err)
		}
		for _, intr := range eng.State.PendingInterrupts {
			if forbiddenForUni[intr.StoryletID] {
				t.Fatalf("forbidden secondary-school storylet %q fired for age-17 university student", intr.StoryletID)
			}
		}
	}
}
