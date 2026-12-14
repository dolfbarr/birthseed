package sim_test

import (
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func newV0213TestEngine(t *testing.T, seed uint64) *sim.Engine {
	t.Helper()
	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 8_000_000, // $80,000
		BiologicalSex:   modern.BioSexFemale,
		GenderIdentity:  modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	return eng
}

func TestV0213BucketListCommandsProgressionAndDynastySnapshot(t *testing.T) {
	t.Parallel()
	eng := newV0213TestEngine(t, 21301)

	bl0 := eng.QueryBucketList("en")
	if bl0.SelectedCount != modern.BucketListMinSelection {
		t.Fatalf("expected %d default bucket goals on spawn, got %d", modern.BucketListMinSelection, bl0.SelectedCount)
	}
	if len(bl0.Goals) != 16 {
		t.Fatalf("expected 16 canonical bucket goals, got %d", len(bl0.Goals))
	}

	// Cannot remove below MinSelection (3).
	var firstSelected string
	var unselectedIDs []string
	for _, g := range bl0.Goals {
		if g.Selected && firstSelected == "" {
			firstSelected = g.GoalID
		}
		if !g.Selected {
			unselectedIDs = append(unselectedIDs, g.GoalID)
		}
	}
	if len(unselectedIDs) != 16-modern.BucketListMinSelection {
		t.Fatalf("expected %d unselected goals initially, got %d", 16-modern.BucketListMinSelection, len(unselectedIDs))
	}
	rawDrop, _ := sim.MarshalPayload(sim.ToggleBucketGoalPayload{GoalID: firstSelected})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleBucketGoal, Payload: rawDrop}); prev.Valid {
		t.Fatalf("expected dropping below %d bucket goals to be blocked", modern.BucketListMinSelection)
	}

	// Add unselected goals up to MaxSelection (5).
	addedGoal := ""
	for _, g := range bl0.Goals {
		if !g.Selected && g.GoalID != "visit_5_countries" {
			addedGoal = g.GoalID
			rawAdd, _ := sim.MarshalPayload(sim.ToggleBucketGoalPayload{GoalID: g.GoalID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleBucketGoal, Payload: rawAdd}); err != nil {
				t.Fatalf("CmdToggleBucketGoal add %s: %v", g.GoalID, err)
			}
			blNow := eng.QueryBucketList("en")
			if blNow.SelectedCount >= modern.BucketListMaxSelection {
				break
			}
		}
	}
	blFull := eng.QueryBucketList("en")
	if blFull.SelectedCount != modern.BucketListMaxSelection {
		t.Fatalf("expected %d selected goals after additions, got %d", modern.BucketListMaxSelection, blFull.SelectedCount)
	}

	// Adding a 6th goal must be rejected cleanly with localized RU/EN preview error.
	extraGoal := ""
	for _, g := range blFull.Goals {
		if !g.Selected {
			extraGoal = g.GoalID
			break
		}
	}
	rawExtra, _ := sim.MarshalPayload(sim.ToggleBucketGoalPayload{GoalID: extraGoal})
	prevFull := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdToggleBucketGoal, Payload: rawExtra})
	if prevFull.Valid || !strings.Contains(prevFull.ErrorText, "5") {
		t.Fatalf("expected blocked preview at max 5 goals in RU, got %+v", prevFull)
	}

	// Ensure visit_5_countries is among the active selected goals without toggling it off if already default.
	hasVisit5 := false
	for _, g := range eng.QueryBucketList("en").Goals {
		if g.GoalID == "visit_5_countries" && g.Selected {
			hasVisit5 = true
			break
		}
	}
	if !hasVisit5 {
		rawSwapOut, _ := sim.MarshalPayload(sim.ToggleBucketGoalPayload{GoalID: addedGoal})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleBucketGoal, Payload: rawSwapOut}); err != nil {
			t.Fatalf("CmdToggleBucketGoal remove %s: %v", addedGoal, err)
		}
		rawVisit5, _ := sim.MarshalPayload(sim.ToggleBucketGoalPayload{GoalID: "visit_5_countries"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleBucketGoal, Payload: rawVisit5}); err != nil {
			t.Fatalf("CmdToggleBucketGoal add visit_5_countries: %v", err)
		}
	}

	// Satisfy visit_5_countries and elevate stress slightly so we can observe the -8 stress reward.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	actor.BaseStats["core:stat:stress"] = 45.0
	repBefore := actor.BaseStats["core:stat:reputation"]
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.VisitedISO3s = []string{"USA", "DEU", "JPN", "FRA", "BRA"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	advanceV0213Ticks(t, eng, 1)

	blDone := eng.QueryBucketList("en")
	if blDone.CompletedCount < 1 {
		t.Fatalf("expected visit_5_countries completed after tick, got %+v", blDone)
	}
	actorAfter := eng.State.Entities.Get(eng.State.ActiveActorID)
	if actorAfter.BaseStats["core:stat:reputation"] <= repBefore {
		t.Fatalf("expected reputation boost on goal completion: before=%.2f after=%.2f", repBefore, actorAfter.BaseStats["core:stat:reputation"])
	}

	// Completed goal cannot be toggled off.
	rawVisit5Check, _ := sim.MarshalPayload(sim.ToggleBucketGoalPayload{GoalID: "visit_5_countries"})
	if prevLock := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleBucketGoal, Payload: rawVisit5Check}); prevLock.Valid {
		t.Fatalf("expected completed bucket goal to be immutable, got %+v", prevLock)
	}

	// Verify LifeSummaryView, LifeReviewView, and ExportDossierMarkdown expose bucket list in EN/RU.
	lsRU := eng.QueryLifeSummary("ru")
	if lsRU.BucketCompleted < 1 || lsRU.BucketTotal != modern.BucketListMaxSelection || lsRU.BucketRatingText == "" {
		t.Fatalf("unexpected LifeSummaryView bucket fields: %+v", lsRU)
	}
	lrvEN, err := eng.BuildLifeReviewView("en")
	if err != nil || lrvEN.BucketCompleted < 1 || len(lrvEN.BucketGoals) != modern.BucketListMaxSelection {
		t.Fatalf("unexpected LifeReviewView bucket fields: err=%v view=%+v", err, lrvEN)
	}
	mdRU, err := eng.ExportDossierMarkdown("ru")
	if err != nil || !strings.Contains(mdRU, "Список желаний") {
		t.Fatalf("expected Russian dossier to contain Bucket List section, err=%v", err)
	}

	// Verify succession snapshots BucketCompleted/BucketTotal into AncestorRecord and resets heir's list.
	heir := eng.State.Entities.Add(kernel.Entity{
		Kind:    kernel.KindPerson,
		DefID:   "modern:person:child",
		Alive:   true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Leo Heir"), "ru": kernel.StrParam("Лео Наследник")}),
	})
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actorAfter, eng.Components, modern.CompPerson)
	pcNow.AgeYears = 60
	pcNow.Retired = true
	_ = kernel.SetComponent(actorAfter, eng.Components, modern.CompPerson, pcNow)
	_ = kernel.SetComponent(heir, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Leo Heir", FullNameRU: "Лео Наследник", AgeYears: 20, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		ResidenceCountryID: pcNow.ResidenceCountryID, ResidenceCityID: pcNow.ResidenceCityID,
	})
	eng.State.Graph.Add(kernel.Relation{From: actorAfter.ID, To: heir.ID, Kind: kernel.RelChild, Strength: 90, CreatedAt: 1})
	eng.State.Graph.Add(kernel.Relation{From: heir.ID, To: actorAfter.ID, Kind: kernel.RelParent, Strength: 90, CreatedAt: 1})

	rawHeir, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: heir.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: rawHeir}); err != nil {
		t.Fatalf("CmdPassToHeir: %v", err)
	}
	heirPC, _, _ := kernel.GetComponent[modern.PersonComponent](eng.State.Entities.Get(heir.ID), eng.Components, modern.CompPerson)
	if len(heirPC.DynastyLineage) == 0 || heirPC.DynastyLineage[len(heirPC.DynastyLineage)-1].BucketCompleted < 1 {
		t.Fatalf("expected predecessor BucketCompleted snapshotted into DynastyLineage, got %+v", heirPC.DynastyLineage)
	}
	if len(heirPC.BucketList) != modern.BucketListMinSelection {
		t.Fatalf("expected heir initialized with %d default bucket goals, got %d", modern.BucketListMinSelection, len(heirPC.BucketList))
	}
}

func TestV0213CivilLawsuitFilingSettlingTrialAndInterrupts(t *testing.T) {
	t.Parallel()
	eng := newV0213TestEngine(t, 21302)

	// Initially ineligible for wrongful_termination (no involuntary layoff).
	rawWT, _ := sim.MarshalPayload(sim.FileCivilLawsuitPayload{Kind: modern.CivilKindWrongfulTerm})
	prevBlocked := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdFileCivilLawsuit, Payload: rawWT})
	if prevBlocked.Valid || strings.Contains(prevBlocked.ErrorText, "Действие сейчас недоступно:") {
		t.Fatalf("expected specific localized prerequisite error for wrongful_termination, got %+v", prevBlocked)
	}

	// Simulate recent involuntary layoff & public standing for defamation.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 60
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LastLayoffInvoluntary = true
	pc.LastLayoffTick = eng.State.Clock.Tick
	if err := kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc); err != nil {
		t.Fatalf("SetComponent: %v", err)
	}
	// Guarantee LastLayoffTick > 0 if tick is 0 by advancing 1 tick cleanly first.
	if eng.State.Clock.Tick == 0 {
		_, _ = eng.Advance(1)
		actor = eng.State.Entities.Get(eng.State.ActiveActorID)
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.LastLayoffInvoluntary = true
		pc.LastLayoffTick = eng.State.Clock.Tick
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}

	cl := eng.QueryCivilLegal("en")
	if len(cl.FileOptions) != 4 {
		t.Fatalf("expected 4 plaintiff file options, got %d", len(cl.FileOptions))
	}

	// File wrongful_termination with retained counsel (1m duration), then check docket.
	rawWTCounsel, _ := sim.MarshalPayload(sim.FileCivilLawsuitPayload{Kind: modern.CivilKindWrongfulTerm, RetainCounsel: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdFileCivilLawsuit, Payload: rawWTCounsel}); err != nil {
		t.Fatalf("CmdFileCivilLawsuit wrongful_termination: %v", err)
	}
	if ch := eng.QueryCharacter("en"); ch.LegalStatus != modern.LegalStatusClean {
		t.Fatalf("civil filing must never pollute criminal LegalStatus, got %q", ch.LegalStatus)
	}
	clActive := eng.QueryCivilLegal("en")
	if len(clActive.ActiveCases) != 1 {
		t.Fatalf("expected 1 active civil lawsuit, got %d", len(clActive.ActiveCases))
	}
	caseID := clActive.ActiveCases[0].CaseID

	// Also test settling that active civil lawsuit cleanly (0m instant).
	cashBefore := eng.QueryHUD("en", "").CashLocal
	rawSettle, _ := sim.MarshalPayload(sim.SettleCivilLawsuitPayload{CaseID: caseID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSettleCivilLawsuit, Payload: rawSettle}); err != nil {
		t.Fatalf("CmdSettleCivilLawsuit: %v", err)
	}
	cashAfter := eng.QueryHUD("en", "").CashLocal
	if cashAfter <= cashBefore {
		t.Fatalf("expected positive plaintiff pretrial settlement payout: before=%d after=%d", cashBefore, cashAfter)
	}
	clPost := eng.QueryCivilLegal("ru")
	if len(clPost.ActiveCases) != 0 || len(clPost.History) != 1 || clPost.History[0].Outcome != modern.CivilOutcomeSettled {
		t.Fatalf("expected settled civil case archived in CivilHistory, got %+v", clPost)
	}

	// File defamation suit and let it run through 3-month verdict cleanly.
	rawDef, _ := sim.MarshalPayload(sim.FileCivilLawsuitPayload{Kind: modern.CivilKindDefamationNDA, RetainCounsel: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdFileCivilLawsuit, Payload: rawDef}); err != nil {
		t.Fatalf("CmdFileCivilLawsuit defamation: %v", err)
	}
	advanceV0213Ticks(t, eng, 4)
	clVerdict := eng.QueryCivilLegal("en")
	if len(clVerdict.ActiveCases) != 0 || len(clVerdict.History) != 2 {
		t.Fatalf("expected civil verdict archived after 3 ticks, active=%d hist=%d", len(clVerdict.ActiveCases), len(clVerdict.History))
	}
	if ch := eng.QueryCharacter("en"); ch.LegalStatus != modern.LegalStatusClean {
		t.Fatalf("verdict must preserve criminal LegalStatusClean, got %q", ch.LegalStatus)
	}

	// Defendant civil_lawsuit_served interrupt affordability & resolution.
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "test_civil_intr",
		StoryletID: modern.StoryletCivilLawsuit,
		Tick:       eng.State.Clock.Tick,
		Resource:   kernel.ResourceID(modern.CivilKindLandlordTenant),
		Amount:     1_200_000,
		Choices: []kernel.InterruptChoice{
			{ID: modern.CivilChoiceSettle, Label: kernel.NewTextRef("modern.story.civil_lawsuit.choice_settle", nil)},
			{ID: modern.CivilChoiceLitigate, Label: kernel.NewTextRef("modern.story.civil_lawsuit.choice_litigate", nil)},
			{ID: modern.CivilChoiceProSe, Label: kernel.NewTextRef("modern.story.civil_lawsuit.choice_prose", nil)},
		},
	})
	if !eng.CanAffordInterruptChoice(modern.StoryletCivilLawsuit, modern.CivilChoiceProSe) {
		t.Fatal("pro se option must always be affordable ($0 zero softlock)")
	}
	effRU := eng.FormatInterruptChoiceEffects("ru", modern.StoryletCivilLawsuit, modern.CivilChoiceLitigate)
	if effRU == "" || strings.Contains(effRU, "Retain") {
		t.Fatalf("expected localized RU civil interrupt effect text, got %q", effRU)
	}
	rawResolve, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "test_civil_intr", ChoiceID: modern.CivilChoiceLitigate})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawResolve}); err != nil {
		t.Fatalf("resolve civil interrupt: %v", err)
	}
	if len(eng.QueryCivilLegal("en").ActiveCases) != 1 {
		t.Fatal("expected contested defendant civil case added to docket")
	}
}

func TestV0213GranularMentalHealthScreeningAndPsychMed(t *testing.T) {
	t.Parallel()
	eng := newV0213TestEngine(t, 21303)

	// PsychMed requires an active mental health condition.
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdTogglePsychMed}); prev.Valid {
		t.Fatalf("expected PsychMed blocked when healthy, got %+v", prev)
	}

	// Inject undiagnosed depression + asthma (physical).
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Chronics = []modern.ChronicCondition{
		{Kind: modern.MHKindDepression, Stage: "undiagnosed", Severity: 0.55, OnsetTick: 1},
		{Kind: "asthma", Stage: "undiagnosed", Severity: 0.45, OnsetTick: 1},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	// Preventive screening reveals physical -> managed, granular MH -> uncontrolled (clinical path).
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPreventiveScreening}); err != nil {
		t.Fatalf("CmdPreventiveScreening: %v", err)
	}
	hcPostScreen, _, _ := kernel.GetComponent[modern.HealthComponent](eng.State.Entities.Get(eng.State.ActiveActorID), eng.Components, modern.CompHealth)
	asthma, okA := modern.HasChronic(&hcPostScreen, "asthma")
	dep, okD := modern.HasChronic(&hcPostScreen, modern.MHKindDepression)
	if !okA || asthma.Stage != "managed" || !okD || dep.Stage != "uncontrolled" {
		t.Fatalf("expected physical managed and depression uncontrolled post-screening, asthma=%+v dep=%+v", asthma, dep)
	}

	// Enroll in Psychiatric Medication and Therapy -> check HealthSummaryView & hints.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTogglePsychMed}); err != nil {
		t.Fatalf("CmdTogglePsychMed on: %v", err)
	}
	chEN := eng.QueryCharacter("en")
	chRU := eng.QueryCharacter("ru")
	if !chEN.Health.PsychMedActive || len(chEN.Health.MentalHealthHints) == 0 || len(chRU.Health.MentalHealthHints) == 0 {
		t.Fatalf("expected PsychMedActive & localized MH hints, en=%+v ru=%+v", chEN.Health, chRU.Health)
	}

	// Advance 2 ticks -> PsychMed streak >= 2 promotes uncontrolled depression -> managed.
	advanceV0213Ticks(t, eng, 2)
	hcMatured, _, _ := kernel.GetComponent[modern.HealthComponent](eng.State.Entities.Get(eng.State.ActiveActorID), eng.Components, modern.CompHealth)
	if depNow, still := modern.HasChronic(&hcMatured, modern.MHKindDepression); still && depNow.Stage != "managed" {
		t.Fatalf("expected depression stabilized to managed after PsychMed streak, got %+v", depNow)
	}
}

func advanceV0213Ticks(t *testing.T, eng *sim.Engine, ticks int) {
	t.Helper()
	for i := 0; i < ticks; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			chID := ""
			for _, ch := range intr.Choices {
				if eng.CanAffordInterruptChoice(intr.StoryletID, ch.ID) {
					chID = ch.ID
					break
				}
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: chID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
				t.Fatalf("resolve interrupt %s (%s): %v", intr.ID, chID, err)
			}
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick (%d/%d): %v", i+1, ticks, err)
		}
	}
}
