package sim

import (
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450CivilLawsuitsBucketListAndPsychMed(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(4581, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	ws.Clock.Tick = 12
	actor := ws.Entities.Get(ws.ActiveActorID)

	setPC := func(fn func(*modern.PersonComponent)) {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		fn(&pc)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}

	// 1. Helper unit checks: civilUSDToLocal & civilPlaintiffFilingCostUSD & evaluateCivilPlaintiffEligibility.
	if civilUSDToLocal(ws, eng.Components, 0, "usd") != 0 ||
		civilUSDToLocal(ws, eng.Components, 100_000, "eur") <= 0 ||
		civilPlaintiffFilingCostUSD(modern.CivilKindIPPatent, 1_000_000, true, true) != 0 ||
		civilPlaintiffFilingCostUSD(modern.CivilKindIPPatent, 1_000_000, false, true) <= 0 ||
		civilPlaintiffFilingCostUSD(modern.CivilKindIPPatent, 10_000, false, false) != 15_000 {
		t.Fatal("civil cost helper mismatch")
	}
	pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	for _, k := range []string{modern.CivilKindWrongfulTerm, modern.CivilKindLandlordTenant, modern.CivilKindIPPatent, modern.CivilKindDefamationNDA, "unknown"} {
		if el := evaluateCivilPlaintiffEligibility(ws, eng.Components, actor, pcCur, k); el.Eligible && k == "unknown" {
			t.Fatalf("unknown kind must not be eligible")
		}
	}

	// 2. ToggleBucketGoal: bad JSON, unknown goal, age<12, completed, max 5, min 3, add & remove.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleBucketGoal, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad bucket goal JSON must fail")
	}
	unkGoal, _ := MarshalPayload(ToggleBucketGoalPayload{GoalID: "bogus_goal"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleBucketGoal, Payload: unkGoal}); err == nil {
		t.Fatal("unknown bucket goal must fail")
	}
	allGoals := modern.BucketGoalCatalog()
	g0, g1, g2, g3, g4, g5 := allGoals[0].ID, allGoals[1].ID, allGoals[2].ID, allGoals[3].ID, allGoals[4].ID, allGoals[5].ID
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 10 })
	rawG0, _ := MarshalPayload(ToggleBucketGoalPayload{GoalID: g0})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdToggleBucketGoal, Payload: rawG0}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage bucket goal preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) {
		pc.AgeYears = 28
		pc.BucketList = []modern.BucketGoalRecord{
			{GoalID: g0, Completed: true},
			{GoalID: g1},
			{GoalID: g2},
		}
	})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdToggleBucketGoal, Payload: rawG0}); p.Valid || p.Status != wire.ActionStatusCompleted {
		t.Fatalf("completed bucket goal preview = %+v", p)
	}
	rawG1, _ := MarshalPayload(ToggleBucketGoalPayload{GoalID: g1})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdToggleBucketGoal, Payload: rawG1}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("min 3 bucket goal removal preview = %+v", p)
	}
	// Fill to BucketListMaxSelection to test full guard, then remove one.
	setPC(func(pc *modern.PersonComponent) {
		pc.BucketList = make([]modern.BucketGoalRecord, 0, modern.BucketListMaxSelection)
		for i := 0; i < modern.BucketListMaxSelection && i < len(allGoals); i++ {
			pc.BucketList = append(pc.BucketList, modern.BucketGoalRecord{GoalID: allGoals[i].ID})
		}
		for len(pc.BucketList) < modern.BucketListMaxSelection {
			pc.BucketList = append(pc.BucketList, modern.BucketGoalRecord{GoalID: "synthetic_goal"})
		}
	})
	rawG5, _ := MarshalPayload(ToggleBucketGoalPayload{GoalID: g5})
	if len(allGoals) > modern.BucketListMaxSelection {
		rawExtra, _ := MarshalPayload(ToggleBucketGoalPayload{GoalID: allGoals[modern.BucketListMaxSelection].ID})
		if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdToggleBucketGoal, Payload: rawExtra}); p.Valid || p.Status != wire.ActionStatusBlocked {
			t.Fatalf("max bucket goal preview = %+v", p)
		}
	}
	_ = rawG5
	setPC(func(pc *modern.PersonComponent) {
		pc.BucketList = []modern.BucketGoalRecord{{GoalID: g0}, {GoalID: g1}, {GoalID: g2}}
	})
	for _, gid := range []string{g3, g4} {
		raw, _ := MarshalPayload(ToggleBucketGoalPayload{GoalID: gid})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleBucketGoal, Payload: raw}); err != nil {
			t.Fatalf("add bucket goal %s: %v", gid, err)
		}
	}
	rawG4, _ := MarshalPayload(ToggleBucketGoalPayload{GoalID: g4})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleBucketGoal, Payload: rawG4}); err != nil {
		t.Fatalf("remove bucket goal g4: %v", err)
	}
	pcCheck, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcCheck.BucketList) != 4 {
		t.Fatalf("expected 4 bucket goals after add/remove, got %d", len(pcCheck.BucketList))
	}

	// 3. FileCivilLawsuit & SettleCivilLawsuit: guards, eligibility paths, plaintiff + defendant settle.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFileCivilLawsuit, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad file_civil_lawsuit JSON must fail")
	}
	rawWrongful, _ := MarshalPayload(FileCivilLawsuitPayload{Kind: modern.CivilKindWrongfulTerm, RetainCounsel: true})
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdFileCivilLawsuit, Payload: rawWrongful}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage civil preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 28; pc.LegalStatus = modern.LegalStatusIncarcerated })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdFileCivilLawsuit, Payload: rawWrongful}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("incarcerated civil preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.LegalStatus = modern.LegalStatusClean })
	rawMalp, _ := MarshalPayload(FileCivilLawsuitPayload{Kind: modern.CivilKindMalpractice})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFileCivilLawsuit, Payload: rawMalp}); err == nil {
		t.Fatal("plaintiff malpractice lawsuit must fail")
	}
	// Ineligible wrongful term (no layoff).
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdFileCivilLawsuit, Payload: rawWrongful}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("ineligible wrongful_term preview = %+v", p)
	}
	// Make eligible for wrongful_term AND defamation_nda (Reputation >= 45).
	actor.BaseStats["core:stat:reputation"] = 60
	setPC(func(pc *modern.PersonComponent) {
		pc.LastLayoffInvoluntary = true
		pc.LastLayoffTick = ws.Clock.Tick - 2
		pc.PublicationsCount = 1
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFileCivilLawsuit, Payload: rawWrongful}); err != nil {
		t.Fatalf("FileCivilLawsuit wrongful_term: %v", err)
	}
	// Cooldown on same kind.
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdFileCivilLawsuit, Payload: rawWrongful}); p.Valid || p.Status != wire.ActionStatusCooldown {
		t.Fatalf("cooldown civil preview = %+v", p)
	}
	// File 2nd lawsuit (IP patent pro se) -> docket full (2/2).
	rawIP, _ := MarshalPayload(FileCivilLawsuitPayload{Kind: modern.CivilKindIPPatent, RetainCounsel: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFileCivilLawsuit, Payload: rawIP}); err != nil {
		t.Fatalf("FileCivilLawsuit ip_patent: %v", err)
	}
	rawDefam, _ := MarshalPayload(FileCivilLawsuitPayload{Kind: modern.CivilKindDefamationNDA})
	var savedCases []modern.CivilLawsuit
	setPC(func(pc *modern.PersonComponent) {
		savedCases = append([]modern.CivilLawsuit(nil), pc.ActiveCivilCases...)
		for len(pc.ActiveCivilCases) < modern.MaxActiveCivilCases {
			pc.ActiveCivilCases = append(pc.ActiveCivilCases, modern.CivilLawsuit{CaseID: "pad"})
		}
	})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdFileCivilLawsuit, Payload: rawDefam}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("docket full preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.ActiveCivilCases = savedCases })

	// SettleCivilLawsuit: bad JSON, missing CaseID, happy plaintiff settlement, then defendant settlement!
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSettleCivilLawsuit, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad settle_civil JSON must fail")
	}
	rawMissCase, _ := MarshalPayload(SettleCivilLawsuitPayload{CaseID: "nonexistent_case"})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSettleCivilLawsuit, Payload: rawMissCase}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("missing case preview = %+v", p)
	}
	// Settle first plaintiff case (empty CaseID selects index 0).
	balBefore := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSettleCivilLawsuit}); err != nil {
		t.Fatalf("SettleCivilLawsuit plaintiff: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency) <= balBefore {
		t.Fatal("plaintiff settlement should increase cash")
	}
	// Convert remaining case to Defendant role and settle it (debiting cash).
	var defCaseID string
	setPC(func(pc *modern.PersonComponent) {
		pc.ActiveCivilCases[0].Role = modern.CivilRoleDefendant
		pc.ActiveCivilCases[0].SettlementUSD = 0 // tests fallback calculation
		defCaseID = pc.ActiveCivilCases[0].CaseID
	})
	rawDefSettle, _ := MarshalPayload(SettleCivilLawsuitPayload{CaseID: defCaseID})
	balBeforeDef := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSettleCivilLawsuit, Payload: rawDefSettle}); err != nil {
		t.Fatalf("SettleCivilLawsuit defendant: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency) >= balBeforeDef {
		t.Fatal("defendant settlement should debit cash")
	}
	// Empty docket settle fails cleanly.
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSettleCivilLawsuit}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("empty docket settle preview = %+v", p)
	}

	// 4. Defendant civil lawsuit interrupt helpers (cost, resolution for settle/litigate/pro_se, formatCivilInterruptEffects en/ru).
	intr := kernel.PendingInterrupt{
		ID:         "intr_civ_1",
		StoryletID: modern.StoryletCivilLawsuit,
		Resource:   kernel.ResourceID(modern.CivilKindLandlordTenant),
		Amount:     2_000_000,
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{intr}
	for _, lang := range []string{"en", "ru"} {
		for _, ch := range []string{modern.CivilChoiceSettle, modern.CivilChoiceLitigate, modern.CivilChoiceProSe} {
			if txt := eng.formatCivilInterruptEffects(lang, modern.StoryletCivilLawsuit, ch); txt == "" {
				t.Fatalf("empty civil interrupt effects for %s/%s", lang, ch)
			}
		}
	}
	// Retainer active -> $0 counsel fee text path.
	setPC(func(pc *modern.PersonComponent) { pc.TaxRetainerActive = true })
	if txt := eng.formatCivilInterruptEffects("en", modern.StoryletCivilLawsuit, modern.CivilChoiceLitigate); !strings.Contains(txt, "Retainer") {
		t.Fatalf("expected Retainer text, got %q", txt)
	}
	if txt := eng.formatCivilInterruptEffects("ru", modern.StoryletCivilLawsuit, modern.CivilChoiceLitigate); !strings.Contains(txt, "абонементом") {
		t.Fatalf("expected RU retainer text, got %q", txt)
	}
	setPC(func(pc *modern.PersonComponent) { pc.TaxRetainerActive = false })
	ws.PendingInterrupts = nil
	for _, lang := range []string{"en", "ru"} {
		for _, ch := range []string{modern.CivilChoiceSettle, modern.CivilChoiceLitigate, modern.CivilChoiceProSe} {
			if txt := eng.formatCivilInterruptEffects(lang, modern.StoryletCivilLawsuit, ch); txt == "" {
				t.Fatalf("empty fallback civil effects for %s/%s", lang, ch)
			}
		}
	}
	if eng.formatCivilInterruptEffects("en", "other_storylet", modern.CivilChoiceSettle) != "" ||
		eng.formatCivilInterruptEffects("en", modern.StoryletCivilLawsuit, "unknown") != "" {
		t.Fatal("invalid civil effects should return empty")
	}
	tctx := &kernel.TickContext{State: ws, Components: eng.Components}
	eng.resolveCivilLawsuitChoice(tctx, intr, modern.CivilChoiceSettle)
	eng.resolveCivilLawsuitChoice(tctx, intr, modern.CivilChoiceLitigate)
	eng.resolveCivilLawsuitChoice(tctx, intr, modern.CivilChoiceProSe)
	pcPost, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcPost.ActiveCivilCases) != 2 || len(pcPost.CivilHistory) < 3 {
		t.Fatalf("resolveCivilLawsuitChoice state unexpected: active=%d hist=%d", len(pcPost.ActiveCivilCases), len(pcPost.CivilHistory))
	}

	// 5. TogglePsychMed: age<16, incarcerated, no condition, start, pause.
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 14 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdTogglePsychMed}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage psych med preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 28; pc.LegalStatus = modern.LegalStatusIncarcerated })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdTogglePsychMed}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("incarcerated psych med preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.LegalStatus = modern.LegalStatusClean })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdTogglePsychMed}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("no-condition psych med preview = %+v", p)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Chronics = append(hc.Chronics, modern.ChronicCondition{Kind: modern.MHKindDepression, Stage: "uncontrolled"})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTogglePsychMed}); err != nil {
		t.Fatalf("start psych med: %v", err)
	}
	hcOn, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if !hcOn.PsychMedActive {
		t.Fatal("PsychMedActive should be true")
	}
	disable := false
	rawOff, _ := MarshalPayload(TogglePsychMedPayload{Enable: &disable})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTogglePsychMed, Payload: rawOff}); err != nil {
		t.Fatalf("pause psych med: %v", err)
	}
	hcOff, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if hcOff.PsychMedActive {
		t.Fatal("PsychMedActive should be false after pause")
	}
}
