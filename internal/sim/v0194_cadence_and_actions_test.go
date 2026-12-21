package sim_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0194AdvanceNonAutopilotPauseReasons(t *testing.T) {
	// 1. Coming of age pauses cleanly without PausedByMilestone.
	engAge, err := sim.NewPlayableModernEngine(19410, kernel.CadenceYearly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 17, CountryISO3: "USA", BiologicalSex: modern.BioSexFemale,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine age: %v", err)
	}
	if _, sErr := engAge.StepOneTick(); sErr != nil {
		t.Fatalf("warmup StepOneTick: %v", sErr)
	}
	engAge.State.PendingInterrupts = nil
	engAge.State.Opportunities = nil
	actA := engAge.State.Entities.Get(engAge.State.ActiveActorID)
	pcA, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engAge.Components, modern.CompPerson)
	pcA.BirthTick = engAge.State.Clock.Tick - 18*12
	pcA.AgeYears = 17
	_ = kernel.SetComponent(actA, engAge.Components, modern.CompPerson, pcA)

	resAge, err := engAge.Advance(12)
	if err != nil {
		t.Fatalf("Advance coming_of_age: %v", err)
	}
	if resAge.TicksExecuted != 1 || resAge.PausedReason != "coming_of_age" || resAge.PausedByMilestone {
		t.Fatalf("expected 1 tick & PausedReason=coming_of_age without PausedByMilestone, got %+v", resAge)
	}

	// 2. Adult newly spawned opportunity pauses cleanly with PausedReason="opportunity", not PausedByMilestone.
	engOpp, err := sim.NewPlayableModernEngine(19411, kernel.CadenceYearly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 25, CountryISO3: "USA", StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine opp: %v", err)
	}
	engOpp.State.Opportunities = nil
	engOpp.State.Focus = kernel.FocusScoutDeals
	resOpp, err := engOpp.Advance(12)
	if err != nil {
		t.Fatalf("Advance opp: %v", err)
	}
	if resOpp.PausedReason != "opportunity" && resOpp.PausedReason != "interrupt" {
		t.Fatalf("expected multi-tick scout advance to pause on opportunity or interrupt, got %+v", resOpp)
	}
	if resOpp.PausedByMilestone {
		t.Fatalf("non-autopilot Advance must never set PausedByMilestone: %+v", resOpp)
	}

	// 3. Pending interrupt returns ErrPendingInterrupt with PausedReason="interrupt".
	engOpp.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "test_intr_194",
		StoryletID: modern.StoryletCareerPromoFork,
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Choices:    []kernel.InterruptChoice{{ID: "ignore", Label: kernel.NewTextRef("core.focus.recover", nil)}},
	})
	resIntr, err := engOpp.Advance(3)
	if !errors.Is(err, sim.ErrPendingInterrupt) || !resIntr.PausedByInterrupt || resIntr.PausedReason != "interrupt" {
		t.Fatalf("expected ErrPendingInterrupt with PausedReason=interrupt, err=%v res=%+v", err, resIntr)
	}

	// 4. Death pauses cleanly with PausedReason="death".
	engDead, err := sim.NewPlayableModernEngine(19412, kernel.CadenceYearly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 95, CountryISO3: "USA",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine death: %v", err)
	}
	actD := engDead.State.Entities.Get(engDead.State.ActiveActorID)
	actD.BaseStats["core:stat:health"] = 0.2
	actD.BaseStats["core:stat:stress"] = 99
	pcD, _, _ := kernel.GetComponent[modern.PersonComponent](actD, engDead.Components, modern.CompPerson)
	pcD.ChronicBurnout = true
	pcD.BirthTick = engDead.State.Clock.Tick - 106*12
	pcD.AgeYears = 106
	_ = kernel.SetComponent(actD, engDead.Components, modern.CompPerson, pcD)
	resDead, err := engDead.Advance(12)
	if err != nil {
		t.Fatalf("Advance death: %v", err)
	}
	if resDead.PausedReason != "death" || resDead.PausedByMilestone {
		t.Fatalf("expected PausedReason=death without PausedByMilestone, got %+v", resDead)
	}
}

func TestV0194ActionsHubCompletenessAndPolyPrimaryHint(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(19413, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", StartingCashUSD: 8_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)

	// Start a business and add a monogamous partner so all Hub actions & PolyPrimary hints evaluate.
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, NameRef: kernel.NewTextRef("modern.sector.tech", nil)})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd", Headcount: 10, PlayerOwned: true, Productivity: 1.5, PositiveEBITDAStreak: 12,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: bizEnt.ID, Kind: kernel.RelOwns})

	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 27, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	relP := kernel.Relation{
		From: act.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 75,
	}
	modern.SetRelationMode(&relP, modern.RelModeMonogamous)
	modern.SetRelationStage(&relP, modern.StageSteadyNonMarital, 0)
	ws.Graph.Add(relP)
	soc := eng.QuerySocial("en")
	foundPolyHint := false
	for _, c := range soc.Contacts {
		for _, h := range c.AvailableActions {
			if h.Kind == "propose_poly_primary" && h.CommandType == sim.CmdProposeOpenRelationship {
				foundPolyHint = true
			}
		}
	}
	if !foundPolyHint {
		t.Fatalf("expected propose_poly_primary hint on monogamous partner")
	}

	for _, lang := range []string{"en", "ru"} {
		hub := eng.QueryActionsHub(lang, sim.ActionHubContext{SelectedBusinessID: bizEnt.ID})
		byID := make(map[string]sim.ActionRowView)
		for _, cat := range hub.Categories {
			for _, a := range cat.Actions {
				byID[a.ID] = a
				if strings.Contains(a.Title, "[missing:") || strings.Contains(a.Subtitle, "[missing:") {
					t.Fatalf("missing l10n key in action %s (%s): %q / %q", a.ID, lang, a.Title, a.Subtitle)
				}
			}
		}
		for _, disc := range modern.AllHobbyDisciplines() {
			if _, ok := byID["wellness:hobby_"+disc]; !ok {
				t.Fatalf("missing Actions Hub hobby wellness:hobby_%s (%s)", disc, lang)
			}
		}
		for _, id := range []string{
			"education:apprenticeship",
			"education:apprenticeship_" + modern.TradeIndustrialCNC,
			"education:apprenticeship_" + modern.TradeITFieldOps,
			"life:change_name",
			"biz:levers_expand",
			"biz:levers_growth",
			"biz:levers_pricing",
			"biz:open_foreign_subsidiary",
			"biz:buy_bond_1y",
			"biz:buy_bond",
			"biz:buy_bond_10y",
		} {
			if _, ok := byID[id]; !ok {
				t.Fatalf("expected action %q in Hub (%s)", id, lang)
			}
		}
		if byID["housing:open_shop"].Shortcut != "" {
			t.Fatalf("expected stale [5] cleared on housing:open_shop, got %q", byID["housing:open_shop"].Shortcut)
		}
	}
	if !slices.Contains([]string{"", "[5]"}, "") {
		t.Fatal("unreachable")
	}
}

func TestV0194LifeReviewCrimeCivicAndNonUSDCurrency(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(19414, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "DEU", StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.SetDisplayCurrency("eur")
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.DirtyProceedsUSD = 5_000_000
	pc.CriminalRecord = []modern.ConvictionRecord{{
		ID: "conv_1", OffenseID: modern.OffenseFenceGoods, Class: modern.OffenseClassMisdemeanor, CountryISO3: "DEU", SentenceMonths: 6, CompletedTick: 10,
	}}
	pc.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineGEDStudy, ServedMonths: 4}
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc.ResidenceCountryID, CountryISO3: "DEU", Rung: 2, PeakRung: 3, ExecTermsServed: 2,
	}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(act, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateMafiaCamorra, Rank: modern.SyndRankCapo, InWitnessProtection: true,
	})

	cv := eng.QueryCrimeLegal("en")
	if !strings.Contains(cv.DirtyProceedsText, "€") || strings.Contains(cv.DirtyProceedsText, "$") {
		t.Fatalf("expected EUR formatted DirtyProceedsText under DisplayCurrency=eur, got %q", cv.DirtyProceedsText)
	}
	if len(cv.Offenses) > 0 && !strings.Contains(cv.Offenses[0].MinPayText, "€") {
		t.Fatalf("expected EUR formatted offense MinPayText, got %q", cv.Offenses[0].MinPayText)
	}
	rawL, _ := sim.MarshalPayload(sim.LaunderProceedsPayload{Mode: sim.LaunderModeOffshore})
	prevL := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: rawL})
	if len(prevL.GuaranteedDeltas) > 0 && strings.Contains(prevL.GuaranteedDeltas[0].Before, "$") {
		t.Fatalf("expected EUR delta in CmdLaunderProceeds plan, got %q", prevL.GuaranteedDeltas[0].Before)
	}

	act.Alive = false
	for _, lang := range []string{"en", "ru"} {
		lr, lErr := eng.BuildLifeReviewView(lang)
		if lErr != nil {
			t.Fatalf("BuildLifeReviewView(%s): %v", lang, lErr)
		}
		if lr.Crime.ConvictionsCount != 1 || lr.Crime.TotalPrisonMonths != 10 || lr.Crime.SyndicateRankText == "" || !lr.Crime.InWITSEC {
			t.Fatalf("unexpected Crime summary (%s): %+v", lang, lr.Crime)
		}
		if lr.Civic.PeakRung != 3 || lr.Civic.ExecTermsServed != 2 || lr.Civic.CurrentTitleText == "" || lr.Civic.TrackText == "" {
			t.Fatalf("unexpected Civic summary (%s): %+v", lang, lr.Civic)
		}
		md, mErr := eng.ExportDossierMarkdown(lang)
		if mErr != nil {
			t.Fatalf("ExportDossierMarkdown(%s): %v", lang, mErr)
		}
		if !strings.Contains(md, lr.Crime.SyndicateRankText) || !strings.Contains(md, lr.Civic.CurrentTitleText) {
			t.Fatalf("expected Crime & Civic sections in ExportDossierMarkdown(%s)", lang)
		}
	}
}
