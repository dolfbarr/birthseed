package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450ActiveProcessesAndAutoInvestComprehensive(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45081, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     29,
		StartingCashUSD: 15_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// --- 1. active_processes.go: nil/missing guards + every multi-month process type ---
	var nilEng *Engine
	if got := nilEng.QueryActiveProcesses("en"); got != nil {
		t.Fatalf("nil QueryActiveProcesses = %v", got)
	}
	origActor := ws.ActiveActorID
	ws.ActiveActorID = 999999
	if got := eng.QueryActiveProcesses("en"); got != nil {
		t.Fatalf("missing actor QueryActiveProcesses = %v", got)
	}
	ws.ActiveActorID = origActor

	ws.Clock.Tick = 20
	ws.PlannedActions = []kernel.PlannedAction{
		{ID: "pa_skip", CommandType: CmdSetFocus, LeadMonths: 1, ExecuteAtTick: 21},
		{ID: "pa_house", CommandType: CmdChangeHousing, LeadMonths: 2, QueuedAtTick: 19, ExecuteAtTick: 21},
		{ID: "pa_mtg", CommandType: CmdTakeMortgage, LeadMonths: 3, QueuedAtTick: 18, ExecuteAtTick: 22},
		{ID: "pa_reloc", CommandType: CmdPromoteAndRelocate, LeadMonths: 3, QueuedAtTick: 18, ExecuteAtTick: 23},
	}

	// Property under renovation + business with active R&D + dead entity.
	propReno := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:reno", Alive: true})
	_ = kernel.SetComponent(propReno, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
		PropertyTier: modern.TierFamily, PendingRenovationLevel: 2, RenovationLockUntil: ws.Clock.Tick + 6,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propReno.ID, Kind: kernel.RelOwns})

	bizRD := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:rd", Alive: true})
	_ = kernel.SetComponent(bizRD, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true,
		RDPrograms: []modern.RDProgram{
			{ID: "rd_done", Completed: true, TargetTicks: 6, ProgressTicks: 6},
			{ID: "rd_act", Kind: modern.RDKindAdjacentSKU, TargetTicks: 12, ProgressTicks: 4},
		},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizRD.ID, Kind: kernel.RelOwns})

	// Creative active project (legacy ActiveProject ptr fallback).
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCreative, modern.CreativeStudioComponent{
		ActiveProject: &modern.CreativeProject{ID: "cp1", Medium: modern.CreativeMediumFilm, MonthsTotal: 10, MonthsDone: 4},
	})

	// Secrets covert op active + inactive.
	secPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: modern.SecretsPoolDefID, Alive: true})
	_ = kernel.SetComponent(secPool, eng.Components, modern.CompSecrets, modern.SecretsStoreComponent{
		ActiveOps: []modern.CovertOpRecord{
			{ID: "op_old", OperatorID: actor.ID, OpKind: modern.CovertOpPIBasic, StartedTick: 10, ResolveTick: 15},
			{ID: "op_act", OperatorID: actor.ID, OpKind: modern.CovertOpPIBasic, StartedTick: 18, ResolveTick: 28},
		},
	})

	// PersonComponent multi-month fields.
	pc.ActiveInterview = &modern.InterviewState{CareerDefID: "junior_developer", Stage: "offer", ScheduledTick: 19}
	pc.EnrolledDegrees = []modern.EnrolledDegree{
		{Tier: modern.DegreeBachelors, MajorID: "comp_sci", CountryISO3: "ZZZ", MonthsLeft: 0},
		{Tier: modern.DegreeBachelors, MajorID: "comp_sci", CountryISO3: "USA", MonthsLeft: 60},
	}
	pc.ExamRetakeMonthsLeft = 18
	pc.SemesterExchange = &modern.SemesterExchangeState{HostISO3: "DEU", MonthsLeft: 12, TotalMonths: 6}
	pc.LicenseAdaptations = []modern.LicenseAdaptationState{
		{ItemDefID: "med_license", MonthsLeft: 0},
		{ItemDefID: "bar_exam", TargetISO3: "DEU", MonthsLeft: 24, TotalMonths: 12},
	}
	pc.SponsoredRelatives = []modern.SponsorshipRecord{
		{RelativeID: 999, Status: "approved", ApproveTick: 25},
		{RelativeID: 998, Status: "queued", FiledTick: 18, ApproveTick: 35},
	}
	pc.Prototypes = []modern.PrototypeProject{
		{ID: "pr_ready", Stage: modern.ProtoStageReady},
		{ID: "pr_act", Domain: "ai_software", Stage: "prototyping", MonthsTotal: 6, MonthsDone: 8},
	}
	pc.PassionProjects = []modern.PassionProject{
		{ID: "pp_done", Completed: true, TargetMonths: 6, ProgressMonths: 6},
		{ID: "pp_act", Kind: "novel", TargetMonths: 12, ProgressMonths: 3},
	}
	pc.PregnancyMonthsLeft = 11
	pc.IncarceratedUntilTick = ws.Clock.Tick + 14
	pc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	procsEN := eng.QueryActiveProcesses("en")
	procsRU := eng.QueryActiveProcesses("ru")
	if len(procsEN) < 10 || len(procsRU) != len(procsEN) {
		t.Fatalf("QueryActiveProcesses len EN=%d RU=%d, expected >=10", len(procsEN), len(procsRU))
	}

	// --- 2. auto_invest.go: nil, off, modes (bonds, index, tech, balanced_50_50), defaults, broke/low-budget ---
	if envs := nilEng.RunMonthlyAutoInvestEnvelopes("en", AutoInvestConfig{Mode: "bonds"}); envs != nil {
		t.Fatalf("nil auto-invest = %v", envs)
	}
	if envs := eng.RunMonthlyAutoInvestEnvelopes("en", AutoInvestConfig{Mode: "off"}); envs != nil {
		t.Fatalf("off auto-invest = %v", envs)
	}
	// Clean actor for active auto-invest orders.
	pc.LegalStatus = modern.LegalStatusClean
	pc.IncarceratedUntilTick = 0
	pc.Autopilot.Enabled = false
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	ws.PlannedActions = nil

	for _, mode := range []string{"bonds", "index", "tech", "balanced_50_50"} {
		n := eng.RunMonthlyAutoInvest("en", AutoInvestConfig{Mode: mode, Basis: "cash_surplus", Pct: 0, ReserveMonths: 0})
		if n < 1 {
			t.Fatalf("RunMonthlyAutoInvest(%s) executed %d orders, want >=1", mode, n)
		}
	}
	// Net income basis (unemployed -> netCF <= 0 -> returns nil) + employed positive netCF.
	_ = eng.RunMonthlyAutoInvestEnvelopes("en", AutoInvestConfig{Mode: "index", Basis: "net_income", Pct: 20, ReserveMonths: 3})
	// Drain cash below reserve -> returns nil.
	curBal := ws.Ledger.Balance(actor.ID, cc.Currency)
	if curBal > 10_000 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, curBal-10_000, "test:drain_autoinv", false)
	}
	if envs := eng.RunMonthlyAutoInvestEnvelopes("en", AutoInvestConfig{Mode: "index", Basis: "cash_surplus"}); envs != nil {
		t.Fatalf("broke auto-invest expected nil, got %d", len(envs))
	}
}
