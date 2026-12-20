package tui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func testKeyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func testKeyRunes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestV0144ActionsHubWheelAndSGRSafety(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(14410, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 2_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	m.OpenActionsHub()
	_ = m.View()
	foundHubRect := false
	for _, r := range m.paneRects {
		if r.ID == "actions_hub_list" {
			foundHubRect = true
			break
		}
	}
	if !foundHubRect {
		t.Fatalf("expected RenderActionsHubModal to register actions_hub_list paneRect, got %+v", m.paneRects)
	}

	_, activeRows := m.currentHubActions()
	if len(activeRows) == 0 {
		t.Fatal("expected non-empty category rows in ActionsHub")
	}

	for i := 0; i < 50; i++ {
		_, _ = m.handleMouse(tea.MouseMsg{X: 60, Y: 16, Button: tea.MouseButtonWheelDown})
		if m.HubActionCursor < 0 || m.HubActionCursor >= len(activeRows) {
			t.Fatalf("HubActionCursor %d out of active category bounds [0, %d) after %d wheel downs", m.HubActionCursor, len(activeRows), i+1)
		}
	}
	for i := 0; i < 50; i++ {
		_, _ = m.handleMouse(tea.MouseMsg{X: 60, Y: 16, Button: tea.MouseButtonWheelUp})
		if m.HubActionCursor < 0 || m.HubActionCursor >= len(activeRows) {
			t.Fatalf("HubActionCursor %d out of active category bounds after wheel up", m.HubActionCursor)
		}
	}

	// Split SGR mouse escape fragments arriving as KeyRunes must never activate Hub search or pollute queries.
	for _, frag := range []string{"[<65;45;12M", "[<64;45;12m", ";45;12M", "65;45;12M"} {
		_, _ = m.Update(testKeyRunes(frag))
	}
	if !m.HasModal("actions_hub") || m.HubSearchMode || m.HubQuery != "" {
		t.Fatalf("expected SGR escape fragments ignored in ActionsHub, show=%v search=%v query=%q", m.HasModal("actions_hub"), m.HubSearchMode, m.HubQuery)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Same SGR fragment protection on GlobalSearch and LaunchSandbox search inputs.
	m.OpenGlobalSearch()
	for _, frag := range []string{"[<65;45;12M", ";45;12M", "65;45;12m"} {
		_, _ = m.Update(testKeyRunes(frag))
	}
	if m.GlobalSearchQuery != "" {
		t.Fatalf("expected GlobalSearchQuery to ignore SGR fragments, got %q", m.GlobalSearchQuery)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	engFork, err := sim.NewModernEngine(14411, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	mFork := NewModel(engFork, Options{Lang: "en", StartOnFork: true, Width: 120, Height: 36})
	_, _ = mFork.Update(tea.KeyMsg{Type: tea.KeyTab})
	for _, frag := range []string{"[<65;45;12M", ";12;4m", "64;10;20M"} {
		_, _ = mFork.Update(testKeyRunes(frag))
	}
	if mFork.LaunchSearchQuery != "" {
		t.Fatalf("expected LaunchSearchQuery to ignore SGR fragments, got %q", mFork.LaunchSearchQuery)
	}
}

func TestV0144IdentityTargetGenderLaunchGenderAndProfileUX(t *testing.T) {
	t.Parallel()

	engFork, err := sim.NewModernEngine(14412, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	m := NewModel(engFork, Options{Lang: "en", StartOnFork: true, ForceColorUnicode: true, Width: 120, Height: 36})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab}) // Custom Sandbox
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlG})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlG})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlG}) // "" -> woman -> man -> non_binary
	if m.LaunchGender != modern.GenderNonBinary {
		t.Fatalf("expected LaunchGender=%q after 3x Ctrl+G, got %q", modern.GenderNonBinary, m.LaunchGender)
	}
	launchPlain := ansi.Strip(m.View())
	if !strings.Contains(launchPlain, "[Ctrl+G] Gender:") || !strings.Contains(launchPlain, "Non-Binary") {
		t.Fatalf("expected Sandbox launch overlay to display [Ctrl+G] Gender selector:\n%s", launchPlain)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("launch_fork") || m.Engine.State.ActiveActorID == 0 {
		t.Fatalf("expected Sandbox Enter with LaunchGender to spawn active character")
	}
	chSpawn := m.Engine.QueryCharacter("en")
	if chSpawn.GenderLabel == "" || chSpawn.BioSexLabel == "" {
		t.Fatalf("expected spawned character BioSexLabel/GenderLabel populated, got %+v", chSpawn)
	}

	// Open IdentityModal and select Target Identity = Man (row 5) -> trigger Transition Step (row 6).
	actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson)
	pc.AgeYears = 24
	_ = kernel.SetComponent(actor, m.Engine.Components, modern.CompPerson, pc)

	m.OpenIdentityModal()
	m.IdentityModalCursor = 5
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // Woman -> Man
	if identityGenderCycle[m.IdentityModalGenderIdx].id != modern.GenderMan {
		t.Fatalf("expected Target Identity row to cycle to Man, got %q", identityGenderCycle[m.IdentityModalGenderIdx].id)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdTransitionStep {
		t.Fatalf("expected Transition row to queue CmdTransitionStep preview, pending=%+v notice=%q", m.PendingCmd, m.IdentityModalNotice)
	}
	var trPayload sim.TransitionStepPayload
	if uErr := json.Unmarshal(m.PendingCmd.Payload, &trPayload); uErr != nil {
		t.Fatalf("unmarshal TransitionStepPayload: %v", uErr)
	}
	if trPayload.TargetGender != modern.GenderMan {
		t.Fatalf("expected TargetGender=%q inside TransitionStepPayload, got %+v", modern.GenderMan, trPayload)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// [1] Life displays compact Gender + Inspector displays full Identity & Pets discovery hint.
	deskPlain := ansi.Strip(m.View())
	if !strings.Contains(deskPlain, "Gender:") {
		t.Fatalf("expected [1] Life to display Gender summary:\n%s", deskPlain)
	}
	m.ShowDrawer = true
	drawerPlain := ansi.Strip(m.View())
	if !strings.Contains(drawerPlain, "Identity:") || !strings.Contains(drawerPlain, "[/: Actions Hub ->") {
		t.Fatalf("expected Inspector drawer to show Identity and empty-state Pets hint:\n%s", drawerPlain)
	}
}

func TestV0144CravingNoticeAutoInvestJobSearchAndRetire(t *testing.T) {
	t.Parallel()

	// 1. PT-018: Tokyo JPY character uses FX-scaled reserve + 15% surplus sizing + fractional equities.
	engJPY, err := sim.NewPlayableModernEngine(14413, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "JPN", CityDefID: "modern:city:tokyo",
		StartingCashUSD: 2_000_000, // $20,000 USD in JPY well above $3,000*FX reserve
		BiologicalSex:   modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine JPN: %v", err)
	}
	mJPY := NewModel(engJPY, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mJPY.AutoInvestMode = 2 // Index Fund
	mJPY.AutoInvestBasis = config.AutoInvestBasisCashSurplus
	mJPY.runMonthlyAutoInvest()

	mktsAfterEq := engJPY.QueryMarkets("en", 0, 0)
	totalOwnedMillis := int64(0)
	for _, eq := range mktsAfterEq.Equities {
		totalOwnedMillis += eq.OwnedMillis
	}
	if totalOwnedMillis <= 0 {
		t.Fatalf("expected FX-scaled AutoInvest Index Fund to purchase shares for JPY character, status=%q", mJPY.StatusMsg)
	}

	mJPY.AutoInvestMode = 1 // Safe Bonds (15%)
	mJPY.runMonthlyAutoInvest()
	mktsAfterBond := engJPY.QueryMarkets("en", 0, 0)
	totalBonds := kernel.Amount(0)
	for _, b := range mktsAfterBond.Bonds {
		totalBonds += b.OwnedPrincipal
	}
	if totalBonds <= 0 {
		t.Fatalf("expected FX-scaled AutoInvest Safe Bonds to purchase bond principal, status=%q", mJPY.StatusMsg)
	}

	// 2. PT-020: JobSearchModal [T] refreshes target track without forcing JobSearchActive=true, and Space opens Preview.
	engJob, err := sim.NewPlayableModernEngine(14414, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 500_000, StartingEducation: 80, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA: %v", err)
	}
	mJob := NewModel(engJob, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	pauseRaw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: false})
	if _, err := engJob.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: pauseRaw}); err != nil {
		t.Fatalf("disable job search: %v", err)
	}
	mJob.OpenJobSearchModal()
	_, _ = mJob.Update(testKeyRune('t'))
	chJob := engJob.QueryCharacter("en")
	if chJob.JobSearchTargetTrack == "" || chJob.JobSearchActive {
		t.Fatalf("expected [T] to pick track filter %q while keeping JobSearchActive=false (got %v)", chJob.JobSearchTargetTrack, chJob.JobSearchActive)
	}
	for step := 0; step < len(chJob.CandidateTracks) && len(chJob.Careers) == 0; step++ {
		_, _ = mJob.Update(testKeyRune('t'))
		chJob = engJob.QueryCharacter("en")
	}
	if len(chJob.Careers) == 0 {
		t.Fatal("expected at least one unlocked career track in JobSearchModal")
	}
	// Space must not immediate-execute CmdApplyJob; Enter triggers the action preview.
	_, _ = mJob.Update(tea.KeyMsg{Type: tea.KeySpace})
	if mJob.ActivePreview != nil {
		t.Fatalf("expected Space in JobSearchModal not to immediate-execute CmdApplyJob, active=%+v", mJob.ActivePreview)
	}
	_, _ = mJob.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if mJob.ActivePreview == nil || mJob.ActivePreview.CommandType != sim.CmdApplyJob {
		t.Fatalf("expected Enter in JobSearchModal to open CmdApplyJob preview, active=%+v notice=%q", mJob.ActivePreview, mJob.JobModalNotice)
	}
	_, _ = mJob.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if mJob.HasModal("job_search") {
		_, _ = mJob.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}

	// 3. PT-017: resolveActiveInterrupt preserves engine notice (resist_craving outcome alert).
	wsJ := engJob.State
	actJ := wsJ.Entities.Get(wsJ.ActiveActorID)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actJ, engJob.Components, modern.CompHealth)
	hc.Habits = []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageRemission, MonthsSober: 1, ExposureMonths: 30}}
	_ = kernel.SetComponent(actJ, engJob.Components, modern.CompHealth, hc)
	actJ.BaseStats["core:stat:stress"] = 95
	intr := kernel.PendingInterrupt{
		ID: "intr_tui_crav", StoryletID: modern.StoryletHabitCravingAlcohol, Tick: wsJ.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "resist_craving"}, {ID: "give_in_lapse"}},
	}
	wsJ.EnqueueInterrupt(intr)
	mJob.InterruptCursor = 0
	mJob.resolveActiveInterrupt(intr)
	if mJob.StatusMsg == "" {
		t.Fatal("expected resolveActiveInterrupt on resist_craving to surface non-empty ConsumeNotice in m.StatusMsg")
	}

	// 4. PT-021: Confirming CmdRetire keeps ShowEndScreen=false & [1] Life renders Passive income!
	pcJ, _, _ := kernel.GetComponent[modern.PersonComponent](actJ, engJob.Components, modern.CompPerson)
	pcJ.AgeYears = 66
	_ = kernel.SetComponent(actJ, engJob.Components, modern.CompPerson, pcJ)
	retCmd := kernel.CommandEnvelope{Type: sim.CmdRetire}
	mJob.PendingCmd = &retCmd
	retPrev := engJob.Preview("en", retCmd)
	mJob.ActivePreview = &retPrev
	mJob.confirmPendingPreview()
	if mJob.HasModal("end_screen") {
		t.Fatal("expected CmdRetire NOT to force ShowEndScreen=true")
	}
	bondRaw, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: pcJ.ResidenceCountryID, Principal: 400_000})
	if _, err := engJob.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: bondRaw}); err != nil {
		t.Fatalf("buy retirement bond: %v", err)
	}
	deskRetired := ansi.Strip(mJob.View())
	if !strings.Contains(deskRetired, "Passive:") {
		t.Fatalf("expected retired [1] Life budget to show Passive income line:\n%s", deskRetired)
	}
}
