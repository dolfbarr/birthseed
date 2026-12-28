package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV500TierAActionsHubParityENAndRU(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(500801, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     30,
		StartingCashUSD: 15_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	// Nil safety checks on helper.
	var nilModel *Model
	if _, ok := nilModel.FindHubActionByCommand(sim.CmdSetWorkSchedule); ok {
		t.Fatal("expected false on nil Model")
	}
	if m.TriggerV500HubAction("nonexistent_cmd") {
		t.Fatal("expected false for unknown command")
	}

	tierA := V500TierACommands()
	if len(tierA) != 10 {
		t.Fatalf("expected 10 Tier-A v5.0.0 commands, got %d", len(tierA))
	}

	// Verify all 10 Tier-A v5.0.0 commands appear in Actions Hub in both EN and RU with non-empty localized titles/subtitles.
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.OpenActionsHub()
		for _, cmd := range tierA {
			row, ok := m.FindHubActionByCommand(cmd)
			if !ok {
				t.Fatalf("[%s] missing Tier-A v5.0.0 command %q in Actions Hub", lang, cmd)
			}
			if strings.TrimSpace(row.Title) == "" || strings.Contains(row.Title, "modern.cmd.") {
				t.Fatalf("[%s] unresolved title for %q: %q", lang, cmd, row.Title)
			}
			if strings.TrimSpace(row.Subtitle) == "" || strings.Contains(row.Subtitle, "ui.cmd.") {
				t.Fatalf("[%s] unresolved subtitle for %q: %q", lang, cmd, row.Subtitle)
			}
		}
		out := ansi.Strip(m.RenderActionsHubModal(120, 36))
		if strings.TrimSpace(out) == "" {
			t.Fatalf("[%s] empty Actions Hub render", lang)
		}
		m.CloseModal("actions_hub")
	}
}

func TestV500TierACommandsEndToEndExecutionViaTUIHub(t *testing.T) {
	t.Parallel()

	// 1. USA adult: set_work_schedule, file_discrimination_claim, manage_health_coverage,
	//    set_student_loan_plan, withdraw_frozen_deposit, request_spouse_ead, request_hague_consent.
	engUS, err := sim.NewPlayableModernEngine(500802, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     32,
		StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(USA): %v", err)
	}
	ws := engUS.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		firmID = fid
		break
	}
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmID, SectorID: "tech", Rung: 2, MonthlySalary: 600_000, Currency: "usd", TenureMonths: 18,
	})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
	pc.PendingStudentLoans = []modern.DeferredStudentLoan{{Principal: 1_500_000, Currency: "usd", AnnualRate: 0.05}}
	pc.FrozenDepositLocal = 400_000
	pc.FrozenDepositCurrency = "usd"
	pc.ActiveVisas = []modern.VisaRecord{{CountryISO3: "USA", Kind: modern.VisaSpouseFamily, ExpiresAtTick: ws.Clock.Tick + 36}}
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)

	coParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, engUS.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 7})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: coParent.ID, Kind: kernel.RelSpouse, Strength: 95})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90, Meta: map[string]float64{"coparent_id": float64(coParent.ID)}})

	mUS := NewModel(engUS, Options{Lang: "en", Width: 120, Height: 36})
	mUS.CloseModal("launch_fork")

	confirmReady := func(m *Model, cmd string) {
		t.Helper()
		if !m.TriggerV500HubAction(cmd) {
			row, _ := m.FindHubActionByCommand(cmd)
			t.Fatalf("expected %q ready in TUI hub, status=%v reason=%q", cmd, row.Status, row.BlockReason)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}

	for _, cmd := range []string{
		sim.CmdSetWorkSchedule,
		sim.CmdFileDiscriminationClaim,
		sim.CmdManageHealthCoverage,
		sim.CmdSetStudentLoanPlan,
		sim.CmdWithdrawFrozenDeposit,
		sim.CmdRequestSpouseEAD,
		sim.CmdRequestHagueConsent,
	} {
		confirmReady(mUS, cmd)
	}

	// Cycle FTE again (80 -> 60 -> 50 -> 100) and loan plan (idr -> pslf -> standard) & coverage (aca -> uninsured).
	confirmReady(mUS, sim.CmdSetWorkSchedule)
	confirmReady(mUS, sim.CmdSetWorkSchedule)
	confirmReady(mUS, sim.CmdSetWorkSchedule)
	confirmReady(mUS, sim.CmdSetStudentLoanPlan)
	confirmReady(mUS, sim.CmdSetStudentLoanPlan)
	confirmReady(mUS, sim.CmdManageHealthCoverage)

	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
	if pcAfter.WorkFTEBps != 10_000 || !pcAfter.TrailingSpouseEADActive || pcAfter.FrozenDepositLocal != 0 {
		t.Fatalf("unexpected post-TUI state: fte=%d ead=%v frozen=%d", pcAfter.WorkFTEBps, pcAfter.TrailingSpouseEADActive, pcAfter.FrozenDepositLocal)
	}

	// 2. AFG female: underground_study via TUI Actions Hub.
	engAFG, err := sim.NewPlayableModernEngine(500803, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "AFG", StartingAge: 18, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(AFG): %v", err)
	}
	mAFG := NewModel(engAFG, Options{Lang: "en", Width: 120, Height: 36})
	mAFG.CloseModal("launch_fork")
	confirmReady(mAFG, sim.CmdUndergroundStudy)
	if ov := engAFG.WireOverview("en", ""); ov.UndergroundStudyCount < 1 {
		t.Fatalf("expected UndergroundStudyCount >= 1, got %d", ov.UndergroundStudyCount)
	}

	// 3. SGP married/35+: apply_public_housing_queue via TUI Actions Hub.
	engSGP, err := sim.NewPlayableModernEngine(500804, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "SGP", StartingAge: 36,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(SGP): %v", err)
	}
	mSGP := NewModel(engSGP, Options{Lang: "en", Width: 120, Height: 36})
	mSGP.CloseModal("launch_fork")
	confirmReady(mSGP, sim.CmdApplyPublicHousingQueue)
	if ov := engSGP.WireOverview("en", ""); ov.PublicHousingQueue != modern.PublicHousingSGPBTO {
		t.Fatalf("expected PublicHousingQueue=%q, got %q", modern.PublicHousingSGPBTO, ov.PublicHousingQueue)
	}

	// 4. CHN rural hukou: apply_hukou_points via TUI Actions Hub (plus blocked check before eligible).
	engCHN, err := sim.NewPlayableModernEngine(500805, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "CHN", StartingAge: 28, StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(CHN): %v", err)
	}
	actorC := engCHN.State.Entities.Get(engCHN.State.ActiveActorID)
	pcC, _, _ := kernel.GetComponent[modern.PersonComponent](actorC, engCHN.Components, modern.CompPerson)
	pcC.SocialStratum = modern.StratumCHNHukouRural
	pcC.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors}, {Tier: modern.DegreeMasters}}
	_ = kernel.SetComponent(actorC, engCHN.Components, modern.CompPerson, pcC)
	_ = kernel.SetComponent(actorC, engCHN.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 1, SectorID: "tech", Rung: 2, TenureMonths: 60,
	})
	actorC.BaseStats["core:stat:education"] = 90
	mCHN := NewModel(engCHN, Options{Lang: "en", Width: 120, Height: 36})
	mCHN.CloseModal("launch_fork")
	rowHukou, ok := mCHN.FindHubActionByCommand(sim.CmdApplyHukouPoints)
	if !ok || rowHukou.Status != wire.ActionStatusReady {
		t.Fatalf("expected apply_hukou_points ready in CHN, ok=%v status=%v reason=%q", ok, rowHukou.Status, rowHukou.BlockReason)
	}
	confirmReady(mCHN, sim.CmdApplyHukouPoints)
	pcCAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actorC, engCHN.Components, modern.CompPerson)
	if pcCAfter.SocialStratum != modern.StratumCHNHukouUrban {
		t.Fatalf("expected urban hukou after TUI apply, got %q", pcCAfter.SocialStratum)
	}
}
