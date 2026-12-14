package sim_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/systems/household"
)

// TestPostRedenominationWageAndOpportunityScaling guards against the Lagos millionaire bug:
// after a 1,000:1 currency redenomination, job_offer salaries, Open Positions display,
// and business seed floors MUST scale by CPI / RedenomFactor to stay proportional to living costs.
func TestPostRedenominationWageAndOpportunityScaling(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(7711, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "NGA",
		CityDefID:         "modern:city:lagos",
		StartingCashUSD:   500_000, // $5,000
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	city, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, eng.Components, modern.CompCountry)

	// Simulate post-1,000:1 Nigeria redenomination (CPI=22.0, RedenomFactor=1000 -> scale=0.022, FX=34 NGN/USD).
	cc.CPIIndex = 22.0
	_ = kernel.SetComponent(countryEnt, eng.Components, modern.CompCountry, cc)
	ws.CurrencyEpoch["ngn"] = 1
	ws.RedenomFactor["ngn"] = 1000.0
	ws.Ledger.FXRates["ngn"] = 34.0

	_, _, livingCost := household.EstimateMonthlyLivingCost(ws, city, cc, pc, false)
	expectedScaledMedian := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor["ngn"])

	// 1. Accepting a job_offer Opportunity post-redenomination must pay ~1.1x scaled median, NOT 1.1x raw 2026 wage!
	ws.Opportunities = []kernel.Opportunity{{
		ID:        "post_redenom_job",
		Kind:      "job_offer",
		Title:     kernel.NewTextRef("modern.opp.job_offer.title", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
		Detail:    kernel.NewTextRef("modern.opp.job_offer.detail", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
		TargetID:  pc.ResidenceCityID,
		Resource:  "ngn",
		Price:     0,
		ExpiresAt: ws.Clock.Tick + 6,
	}}
	rawAcc, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "post_redenom_job", ChoiceID: "full"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawAcc}); err != nil {
		t.Fatalf("accept job_offer: %v", err)
	}
	car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	if !ok || car.MonthlySalary <= 0 {
		t.Fatalf("expected active career after job_offer")
	}
	maxExpectedSal := expectedScaledMedian * 2
	if car.MonthlySalary > maxExpectedSal {
		t.Fatalf("post-redenomination job_offer salary exploded! salary=%d vs scaledMedian=%d living=%d",
			car.MonthlySalary, expectedScaledMedian, livingCost)
	}

	// 2. QueryCharacter Open Positions must display post-redenomination scaled salaries (no ₦450,000+ raw strings).
	ch := eng.QueryCharacter("en")
	for _, role := range ch.Careers {
		if strings.Contains(role.EstSalaryText, "M/month") || strings.Contains(role.EstSalaryText, "472,500") {
			t.Fatalf("unscaled pre-redenomination salary leaked into Open Positions: %+v", role)
		}
	}

	// 3. Business seed floor must use post-redenomination scaled median wage.
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		CityID:      pc.ResidenceCityID,
		SectorID:    "energy",
		SeedCapital: expectedScaledMedian * 2,
	})
	prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	if !prev.Valid {
		t.Fatalf("expected post-redenomination 2x scaled seed capital to be valid, got %+v", prev)
	}
}

func TestRunLoggerRecordsCommandsRedenomAndDeath(t *testing.T) {
	t.Parallel()

	// Verify file open/close helper and DefaultRunLogPath.
	if p := sim.DefaultRunLogPath(); !strings.HasSuffix(p, filepath.Join("birthseed", "logs", "latest.log")) {
		t.Fatalf("unexpected default log path: %q", p)
	}
	logFile := filepath.Join(t.TempDir(), "sub", "run.log")
	fl, err := sim.OpenRunLogger(logFile)
	if err != nil {
		t.Fatalf("OpenRunLogger: %v", err)
	}
	if fl.Path() != logFile {
		t.Fatalf("expected path %q, got %q", logFile, fl.Path())
	}
	fl.Logf("START", "seed=42")
	if err := fl.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	raw, err := os.ReadFile(logFile)
	if err != nil || !strings.Contains(string(raw), "seed=42") {
		t.Fatalf("expected log file output, err=%v raw=%q", err, string(raw))
	}

	// Verify passive engine telemetry (CMD, REDENOM, TICK, DEATH).
	var buf bytes.Buffer
	eng, err := sim.NewPlayableModernEngine(8801, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 25,
		CountryISO3: "NGA",
		CityDefID:   "modern:city:lagos",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.SetRunLogger(sim.NewWriterRunLogger(&buf))
	defer func() { _ = eng.CloseRunLogger() }()

	rawFocus, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: kernel.FocusUpskill})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: rawFocus})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: "unknown_cmd"})

	// Step to tick 12, simulate a redenomination epoch bump, then death.
	eng.State.CurrencyEpoch["ngn"] = 1
	eng.State.RedenomFactor["ngn"] = 1000
	eng.State.Clock.Tick = 11
	_, _ = eng.StepOneTick()
	eng.State.PendingInterrupts = nil
	eng.State.CurrencyEpoch["ngn"] = 2
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	actor.Alive = false
	_, _ = eng.StepOneTick()

	out := buf.String()
	for _, needle := range []string{"[CMD]", "status=ok", "status=err", "[REDENOM]", "[TICK]", "[DEATH]"} {
		if !strings.Contains(out, needle) {
			t.Errorf("run log missing %q:\n%s", needle, out)
		}
	}
}

func TestRunLoggerLogsLayoffInterruptAndResolution(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(8802, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 26,
		CountryISO3: "NGA",
		CityDefID:   "modern:city:lagos",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	var buf bytes.Buffer
	eng.SetRunLogger(sim.NewWriterRunLogger(&buf))
	defer func() { _ = eng.CloseRunLogger() }()

	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	firms := eng.State.Entities.ByKind(kernel.KindFirm)
	if len(firms) == 0 {
		t.Fatal("expected at least one firm entity in NGA engine")
	}
	firmID := firms[0]
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:        firmID,
		EmployerCityID:    pc.ResidenceCityID,
		EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID:       "software_engineer",
		TrackID:           "tech",
		Rung:              3,
		Currency:          "ngn",
		MonthlySalary:     500_000,
		BaseMonthlySalary: 500_000,
		TenureMonths:      12,
		BandwidthCost:     42,
		Performance:       70,
	})

	eng.Bus.Emit(kernel.Event{
		Type:    modern.EventFirmBankrupt,
		Payload: modern.FirmBankruptPayload{FirmID: firmID},
	})
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick triggering bankruptcy layoff: %v", err)
	}
	if len(eng.State.PendingInterrupts) == 0 || eng.State.PendingInterrupts[0].StoryletID != modern.StoryletCareerLayoffNotice {
		t.Fatalf("expected queued career_layoff_notice after firm bankruptcy tick, got %+v", eng.State.PendingInterrupts)
	}

	rawResolve, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
		InterruptID: eng.State.PendingInterrupts[0].ID,
		ChoiceID:    "accept_severance_hunt",
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawResolve}); err != nil {
		t.Fatalf("resolve layoff interrupt: %v", err)
	}

	out := buf.String()
	for _, needle := range []string{
		"[TICK]",
		"intr_ids=career_layoff_notice",
		"layoff=software_engineer@",
		"[INTR]",
		"storylet=career_layoff_notice",
		"choice=accept_severance_hunt",
		"sev=3m@",
	} {
		if !strings.Contains(out, needle) {
			t.Errorf("run log missing %q:\n%s", needle, out)
		}
	}
}

func TestLegacyDataDirAndNonDestructiveMigration(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdg)
	if got := sim.DefaultDataDir(); got != filepath.Join(xdg, "birthseed") {
		t.Fatalf("DefaultDataDir=%q", got)
	}
	if got := sim.LegacyDefaultDataDir(); got != filepath.Join(xdg, "worldline") {
		t.Fatalf("LegacyDefaultDataDir=%q", got)
	}

	legacyDir := filepath.Join(xdg, "worldline")
	primaryDir := filepath.Join(xdg, "birthseed")
	legacyDB := filepath.Join(legacyDir, "state", "timelines.sqlite")
	legacyWAL := legacyDB + "-wal"
	if err := os.MkdirAll(filepath.Dir(legacyDB), 0o750); err != nil {
		t.Fatalf("mkdir legacy: %v", err)
	}
	wantDB := []byte("sqlite-legacy-db-bytes")
	wantWAL := []byte("sqlite-legacy-wal-bytes")
	if err := os.WriteFile(legacyDB, wantDB, 0o600); err != nil {
		t.Fatalf("write legacy db: %v", err)
	}
	if err := os.WriteFile(legacyWAL, wantWAL, 0o600); err != nil {
		t.Fatalf("write legacy wal: %v", err)
	}

	migrated, err := sim.MigrateLegacyTimelineStoreIfNeeded(primaryDir, legacyDir)
	if err != nil || !migrated {
		t.Fatalf("expected initial migration true, got migrated=%v err=%v", migrated, err)
	}
	gotDB, err := os.ReadFile(filepath.Join(primaryDir, "state", "timelines.sqlite"))
	if err != nil || !bytes.Equal(gotDB, wantDB) {
		t.Fatalf("migrated db mismatch: err=%v len=%d", err, len(gotDB))
	}
	gotWAL, err := os.ReadFile(filepath.Join(primaryDir, "state", "timelines.sqlite-wal"))
	if err != nil || !bytes.Equal(gotWAL, wantWAL) {
		t.Fatalf("migrated wal mismatch: err=%v len=%d", err, len(gotWAL))
	}
	// Legacy files stay intact and untouched.
	if stillLeg, err := os.ReadFile(legacyDB); err != nil || !bytes.Equal(stillLeg, wantDB) {
		t.Fatalf("legacy db should remain unmodified: err=%v", err)
	}
	// Running migration again must be a no-op because primary now exists.
	if migratedAgain, err := sim.MigrateLegacyTimelineStoreIfNeeded(primaryDir, legacyDir); err != nil || migratedAgain {
		t.Fatalf("expected second migration false/nil, got %v err=%v", migratedAgain, err)
	}
}
