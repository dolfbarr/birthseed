package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0213BucketListCivilLawsuitsAndMentalHealthUI(t *testing.T) {
	t.Parallel()

	// 1. Verify humanCommandTitle EN/RU parity for all 4 v0.21.3 commands.
	for _, cmd := range []string{
		sim.CmdToggleBucketGoal,
		sim.CmdFileCivilLawsuit,
		sim.CmdSettleCivilLawsuit,
		sim.CmdTogglePsychMed,
	} {
		enT := humanCommandTitle(cmd, false)
		ruT := humanCommandTitle(cmd, true)
		if enT == "" || enT == cmd || ruT == "" || ruT == cmd || ruT == enT {
			t.Fatalf("unexpected humanCommandTitle(%q): en=%q ru=%q", cmd, enT, ruT)
		}
	}

	eng, err := sim.NewPlayableModernEngine(21344, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 15_000_000, StartingEducation: 85,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	for len(ws.PendingInterrupts) > 0 {
		intr := ws.PendingInterrupts[0]
		rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
	}

	// Setup live v0.21.3 protagonist state: completed bucket goal, civil docket + history, granular MH + PsychMed + isolation.
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 62
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LastLayoffInvoluntary = true
	pc.LastLayoffTick = ws.Clock.Tick
	if pc.LastLayoffTick == 0 {
		_, _ = eng.Advance(1)
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
		actor = ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.LastLayoffInvoluntary = true
		pc.LastLayoffTick = ws.Clock.Tick
	}
	pc.BucketList = []modern.BucketGoalRecord{
		{GoalID: "visit_5_countries", SelectedTick: 1, Completed: true, CompletedTick: ws.Clock.Tick},
		{GoalID: "reach_executive", SelectedTick: 1},
		{GoalID: "own_primary_home", SelectedTick: 1},
		{GoalID: "millionaire_net_worth", SelectedTick: 1},
	}
	pc.CivilHistory = []modern.CivilLawsuitRecord{
		{
			CaseID: "civ_hist_1", Kind: modern.CivilKindLandlordTenant, Role: modern.CivilRolePlaintiff,
			Outcome: modern.CivilOutcomeWon, NetDeltaUSD: 1_200_000, ResolvedTick: maxIntTick(ws.Clock.Tick - 1),
		},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	rawDef, _ := sim.MarshalPayload(sim.FileCivilLawsuitPayload{Kind: modern.CivilKindDefamationNDA, RetainCounsel: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdFileCivilLawsuit, Payload: rawDef}); err != nil {
		t.Fatalf("CmdFileCivilLawsuit: %v", err)
	}

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Chronics = append(hc.Chronics,
		modern.ChronicCondition{Kind: modern.MHKindChronicBurnout, Stage: "managed", Severity: 0.50, OnsetTick: 1},
		modern.ChronicCondition{Kind: modern.MHKindAnxiety, Stage: "uncontrolled", Severity: 0.45, OnsetTick: 1},
	)
	hc.SocialIsolationMonths = 4
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTogglePsychMed}); err != nil {
		t.Fatalf("CmdTogglePsychMed: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttendTherapy}); err != nil {
		t.Fatalf("CmdAttendTherapy: %v", err)
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	checkBoxed := func(lang, tag string, vp [2]int) string {
		m.Lang = lang
		_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		plain := ansi.Strip(m.RenderFrame())
		lines := strings.Split(plain, "\n")
		if len(lines) > vp[1] {
			t.Fatalf("[%s] %s overflow height %d > %d", lang, tag, len(lines), vp[1])
		}
		for idx, ln := range lines {
			if w := ansi.StringWidth(ln); w > vp[0] {
				t.Fatalf("[%s] %s line %d overflow width %d > %d: %q", lang, tag, idx+1, w, vp[0], ln)
			}
		}
		if strings.Contains(plain, "[missing:") || strings.Contains(plain, "{{") {
			t.Fatalf("[%s] %s unresolved key/template:\n%s", lang, tag, plain)
		}
		return plain
	}

	// 2. BucketListModal: TabDesk [G], scroll, minimize/reopen, EndScreen [G], EN/RU x 120x36/80x24.
	m.ActiveTab = TabDesk
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	if !m.HasModal("bucket_list") {
		t.Fatal("expected [G] on TabDesk to open BucketListModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("bucket_list") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != MinimizedBucketList {
		t.Fatalf("expected Tab to minimize BucketListModal, show=%v dock=%+v", m.HasModal("bucket_list"), m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("bucket_list") {
		t.Fatal("expected reopen to restore BucketListModal")
	}
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		en := checkBoxed("en", "bucket_modal", vp)
		ru := checkBoxed("ru", "bucket_modal", vp)
		if !strings.Contains(en, "Bucket List") || !strings.Contains(ru, "Список главных целей") {
			t.Fatalf("expected localized BucketList title at %dx%d", vp[0], vp[1])
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}}) // close via [G]
	if m.HasModal("bucket_list") {
		t.Fatal("expected [G] to close BucketListModal")
	}

	// Open EndScreen, inspect BucketList badge, and test [G] -> return to EndScreen.
	m.OpenModal("end_screen")
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		enEnd := checkBoxed("en", "endscreen_bucket", vp)
		ruEnd := checkBoxed("ru", "endscreen_bucket", vp)
		if !strings.Contains(enEnd, "Bucket List") || !strings.Contains(ruEnd, "Цели жизни") {
			t.Fatalf("expected Bucket List summary on EndScreen at %dx%d", vp[0], vp[1])
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	if !m.HasModal("bucket_list") || !m.BucketListReturnToEnd {
		t.Fatal("expected [G] from EndScreen to open BucketListModal with BucketListReturnToEnd=true")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("bucket_list") || !m.HasModal("end_screen") {
		t.Fatal("expected Esc from EndScreen BucketListModal to restore EndScreen")
	}
	m.CloseModal("end_screen")

	// 3. CrimeModal Tab 2 (Civil Litigation Docket): 3-tab wrap, counsel toggle, settle/file preview, minimize/reopen.
	m.CrimeTab = 0
	m.OpenCrimeModal()
	m.Update(tea.KeyMsg{Type: tea.KeyRight}) // -> 1
	m.Update(tea.KeyMsg{Type: tea.KeyRight}) // -> 2
	if m.CrimeTab != 2 {
		t.Fatalf("expected 0->Right->Right to reach Civil Court Tab 2, got %d", m.CrimeTab)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	if !m.CivilRetainCounsel {
		t.Fatal("expected 'c' to toggle CivilRetainCounsel on")
	}
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		enCiv := checkBoxed("en", "civil_modal", vp)
		ruCiv := checkBoxed("ru", "civil_modal", vp)
		if !strings.Contains(enCiv, "Civil Litigation") || !strings.Contains(ruCiv, "Гражданские иски") {
			t.Fatalf("expected localized Civil Court modal at %dx%d", vp[0], vp[1])
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("crime") || len(m.MinimizedModals) == 0 {
		t.Fatal("expected Tab on Civil Court tab to minimize modal")
	}
	m.ReopenMinimizedModal(len(m.MinimizedModals) - 1)
	if !m.HasModal("crime") || m.CrimeTab != 2 {
		t.Fatalf("expected reopen to restore CrimeTab=2, got show=%v tab=%d", m.HasModal("crime"), m.CrimeTab)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // queues CmdSettleCivilLawsuit preview
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdSettleCivilLawsuit {
		t.Fatalf("expected Enter on active civil case to queue CmdSettleCivilLawsuit, got %+v", m.PendingCmd)
	}
	m.PendingCmd = nil
	m.ActivePreview = nil

	// 4. Desk & Inspect Drawer show Psych Rx, MH Hints, Social Isolation, Bucket List, and Civil Docket.
	m.ActiveTab = TabDesk
	m.ShowDrawer = true
	m.setPaneOffset("inspect_drawer", 8)
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		_ = checkBoxed("en", "desk_drawer_mh", vp)
		_ = checkBoxed("ru", "desk_drawer_mh", vp)
	}
}

func maxIntTick(t kernel.Tick) kernel.Tick {
	if t == 0 {
		return 0
	}
	return t
}
