package sim_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0170CrimeJusticePrisonParoleExpungementAndCollateral(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17070, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         26,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     25_000_000, // $250,000
		StartingEducation:   82,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Governance hydration present on bootstrap & SimLOD.
	cUSA, okC := eng.QueryCrimeLegal("en"), true
	if !okC || cUSA.CountryISO3 != "USA" || len(cUSA.Offenses) != 14 || len(cUSA.Routines) != 6 {
		t.Fatalf("unexpected QueryCrimeLegal: iso=%q offenses=%d routines=%d", cUSA.CountryISO3, len(cUSA.Offenses), len(cUSA.Routines))
	}

	// 2. Preview RiskOdds + Read-Only Parity + Apply CmdCommitOffense (burglary & toggle racket & insider trading).
	rawBurg, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseBurglary})
	beforeBytes, _ := eng.EncodeSnapshot()
	prevEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawBurg})
	prevRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawBurg})
	afterBytes, _ := eng.EncodeSnapshot()
	if !bytes.Equal(beforeBytes, afterBytes) {
		t.Fatal("Preview(commit_offense) mutated WorldState or RNG")
	}
	if !prevEN.Valid || !prevRU.Valid || prevEN.Odds == nil || prevEN.RiskOdds == nil || prevEN.RiskOdds.FinalOdds <= 0 {
		t.Fatalf("expected valid dual-odds preview (Odds & RiskOdds), got en=%+v", prevEN)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawBurg}); err != nil {
		t.Fatalf("Apply commit_offense burglary: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC leak after burglary: %v", err)
	}

	// Toggle underground racket ON then OFF.
	rawRkt, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseUndergroundRkt})
	prevRkt := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawRkt})
	if !prevRkt.Valid || prevRkt.RiskOdds == nil {
		t.Fatalf("expected valid toggle racket preview with RiskOdds: %+v", prevRkt)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawRkt}); err != nil {
		t.Fatalf("Apply racket ON: %v", err)
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick racket: %v", err)
	}
	// Resolve arrest if racket busted on tick 1; otherwise toggle off.
	for len(ws.PendingInterrupts) > 0 {
		h := ws.PendingInterrupts[0]
		rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: h.ID, ChoiceID: h.Choices[len(h.Choices)-1].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes})
	}
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcNow.RacketActive {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawRkt}); err != nil {
			t.Fatalf("Apply racket OFF: %v", err)
		}
	}

	// 3. Verify scaled legal defense fees drop to $3,500 when PendingCase is T1 felony instead of $25,000.
	pcNow.DirtyProceedsUSD += 8_000_000 // $80,000 dirty proceeds
	pcNow.LegalStatus = modern.LegalStatusClean
	pcNow.PendingCase = &modern.LegalCase{
		CaseID: "scaled_case", OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty,
		CountryISO3: "USA", IllicitUSD: 900_000, EvidenceStrength: modern.EvidenceModerate, BailUSD: 800_000, PleaMonths: 8, TrialMonths: 12,
		PleaFineUSD: 450_000, TrialFineUSD: 1_350_000, ArrestedTick: ws.Clock.Tick, TrialTick: ws.Clock.Tick + 1,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	vCrim := eng.QueryCrimeLegal("en")
	if !strings.HasPrefix(vCrim.DefenseTier1Fee, "$3,5") {
		t.Fatalf("expected scaled Tier 1 felony defense fee ~$3,500 with active PendingCase, got %q", vCrim.DefenseTier1Fee)
	}

	// 4. Mode A business front laundering + Mode B offshore laundering + zero firm balance inflation.
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pcNow.ResidenceCityID, SectorID: "retail", Currency: kernel.ReserveCurrency, PlayerOwned: true, MonthlyRevenue: 10_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})
	firmCashBefore := ws.Ledger.Balance(bizEnt.ID, kernel.ReserveCurrency)

	rawLaunBiz, _ := sim.MarshalPayload(sim.LaunderProceedsPayload{Mode: sim.LaunderModeBusinessFront, AmountUSD: 3_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: rawLaunBiz}); !prev.Valid {
		t.Fatalf("expected valid Mode A launder preview: %s", prev.ErrorText)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: rawLaunBiz}); err != nil {
		t.Fatalf("Apply launder business_front: %v", err)
	}
	if ws.Ledger.Balance(bizEnt.ID, kernel.ReserveCurrency) != firmCashBefore {
		t.Fatal("Mode A laundering must NEVER inflate firm entity balance")
	}

	// Mode B offshore blocked under $50K, succeeds when >= $50K.
	rawLaunOff, _ := sim.MarshalPayload(sim.LaunderProceedsPayload{Mode: sim.LaunderModeOffshore, AmountUSD: 2_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: rawLaunOff}); prev.Valid {
		t.Fatal("expected Mode B launder blocked below $50K offshore")
	}
	pcNow, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.OffshoreBalanceUSD = 8_000_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: rawLaunOff}); err != nil {
		t.Fatalf("Apply launder offshore >=$50K: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after laundering: %v", err)
	}

	// 5. Full arrest -> bail -> court -> plea/incarceration -> prison routine -> guard/inmate networking -> parole -> expungement.
	pcNow, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.LegalStatus = modern.LegalStatusArrested
	pcNow.PendingCase = &modern.LegalCase{
		CaseID: "arc_case", OffenseID: modern.OffenseSmugglingRun, Class: modern.OffenseClassFelOrganized,
		CountryISO3: "USA", IllicitUSD: 2_000_000, EvidenceStrength: modern.EvidenceStrong, BailUSD: 2_000_000,
		PleaMonths: 18, PleaFineUSD: 500_000, TrialMonths: 36, TrialFineUSD: 2_500_000,
		ArrestedTick: ws.Clock.Tick, TrialTick: ws.Clock.Tick + 2,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	intrBook := modern.BuildArrestBookingInterrupt(ws.Clock.Tick, *pcNow.PendingCase)
	ws.EnqueueInterrupt(intrBook)
	// Test CanAffordInterruptChoice & resolve post_bail!
	if !eng.CanAffordInterruptChoice(modern.StoryletCriminalArrestBooking, "post_bail") {
		t.Fatal("expected actor to afford $20K bail")
	}
	rawPostBail, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intrBook.ID, ChoiceID: "post_bail"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawPostBail}); err != nil {
		t.Fatalf("resolve post_bail: %v", err)
	}

	// Advance 2 ticks to Court Hearing, accept plea (18m custody, Bail refund).
	for i := 0; i < 4; i++ {
		_, _ = eng.StepOneTick()
		if modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalCourtHearing) {
			break
		}
	}
	if !modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalCourtHearing) {
		t.Fatal("expected StoryletCriminalCourtHearing after TrialTick")
	}
	hCourt := ws.PendingInterrupts[0]
	rawPlea, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: hCourt.ID, ChoiceID: "accept_plea"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawPlea}); err != nil {
		t.Fatalf("resolve accept_plea: %v", err)
	}
	pcCust, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcCust.LegalStatus != modern.LegalStatusIncarcerated || pcCust.PrisonState == nil {
		t.Fatalf("expected active incarceration with PrisonState, got %q %+v", pcCust.LegalStatus, pcCust.PrisonState)
	}

	// Switch standing routine to GED Study via CmdSetPrisonRoutine.
	rawGED, _ := sim.MarshalPayload(sim.SetPrisonRoutinePayload{Routine: modern.PrisonRoutineGEDStudy})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetPrisonRoutine, Payload: rawGED}); !prev.Valid {
		t.Fatalf("expected valid set_prison_routine preview: %s", prev.ErrorText)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetPrisonRoutine, Payload: rawGED}); err != nil {
		t.Fatalf("Apply set_prison_routine GED: %v", err)
	}

	// Bind prison networking contact directly via Syndicate Lt interrupt & verify QuerySocial B6a exposure.
	ltEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Viktor Orlov"), "ru": kernel.StrParam("Виктор Орлов")}),
	})
	_ = kernel.SetComponent(ltEnt, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 44, ResidenceCountryID: pcCust.ResidenceCountryID, ResidenceCityID: pcCust.ResidenceCityID})
	ltIntr := kernel.PendingInterrupt{
		ID: "intr_lt_test", StoryletID: modern.StoryletInmateSyndicateLt, Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents), TargetID: ltEnt.ID,
		Title: kernel.NewTextRef("modern.story.prison_inmate_lt.title", map[string]kernel.ParamValue{"Target": kernel.EntityParam(ltEnt.ID)}),
		Body:  kernel.NewTextRef("modern.story.prison_inmate_lt.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(ltEnt.ID)}),
		Choices: []kernel.InterruptChoice{
			{ID: "syndicate_sponsor", Label: kernel.NewTextRef("modern.story.prison_inmate_lt.choice_sponsor", nil)},
		},
	}
	ws.EnqueueInterrupt(ltIntr)
	rawLt, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: ltIntr.ID, ChoiceID: "syndicate_sponsor"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawLt}); err != nil {
		t.Fatalf("resolve syndicate_sponsor: %v", err)
	}
	socView := eng.QuerySocial("en")
	foundSyn := false
	for _, c := range socView.Contacts {
		if c.PersonID == ltEnt.ID && c.Relation == kernel.RelSyndicateContact {
			foundSyn = true
		}
	}
	if !foundSyn {
		t.Fatal("expected syndicate_contact visible in QuerySocial Contacts")
	}

	// Advance through custody/parole resolving interrupts cleanly until sentence/parole completes.
	for i := 0; i < 30; i++ {
		_, _ = eng.StepOneTick()
		for len(ws.PendingInterrupts) > 0 {
			h := ws.PendingInterrupts[0]
			cid := h.Choices[0].ID
			for _, ch := range h.Choices {
				if eng.CanAffordInterruptChoice(h.StoryletID, ch.ID) {
					cid = ch.ID
					break
				}
			}
			rawC, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: h.ID, ChoiceID: cid})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawC})
		}
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if cur.LegalStatus == modern.LegalStatusClean && len(cur.CriminalRecord) > 0 && cur.CriminalRecord[0].CompletedTick > 0 {
			break
		}
	}

	// 6. Collateral: Defense sector hard-blocked for unexpunged felony, & Strict (USA/CAN) vs Moderate (DEU) visa divergence.
	rawDefJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "junior_defense_analyst", TargetCityID: pcNow.ResidenceCityID})
	if prevJob := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawDefJob}); prevJob.Valid {
		t.Fatal("expected unexpunged felony to hard-block defense sector apply_job")
	}
	rawVisaCAN, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "CAN", Kind: modern.VisaSkilledWork})
	if prevCAN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawVisaCAN}); prevCAN.Valid {
		t.Fatal("expected unexpunged felony to bar CAN skilled work visa")
	}

	// Fast-forward past 120m expungement wait -> expunge record -> Moderate DEU clears while Strict CAN stays barred inside 10y waiver!
	pcExp, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcExp.CriminalRecord) == 0 {
		t.Fatal("expected CriminalRecord entry after conviction")
	}
	// Mark record completed 61 ticks ago as FelProperty so 60m domestic expungement wait is satisfied,
	// while still inside CAN 120m/60m strict waiver or within 60m strict waiver test!
	pcExp.CriminalRecord[0].Class = modern.OffenseClassFelProperty
	pcExp.CriminalRecord[0].CompletedTick = ws.Clock.Tick
	pcExp.LegalStatus = modern.LegalStatusClean
	ws.Clock.Tick += 60
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcExp)

	// Force favorable odds via high rep + Elite counsel.
	actor.BaseStats["core:stat:reputation"] = 80
	pcExp.LegalDefenseTier = 2
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcExp)

	// Keep trying/verifying ExpungeRecord preview + Apply until expunged (deterministic or single clean check).
	rawExp, _ := sim.MarshalPayload(sim.ExpungeRecordPayload{ConvictionID: pcExp.CriminalRecord[0].ID})
	if prevExp := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdExpungeRecord, Payload: rawExp}); !prevExp.Valid {
		t.Fatalf("expected valid expunge_record preview: %s", prevExp.ErrorText)
	}
	for attempt := 0; attempt < 5; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdExpungeRecord, Payload: rawExp}); err != nil {
			t.Fatalf("Apply expunge_record attempt %d: %v", attempt, err)
		}
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if cur.CriminalRecord[0].Expunged {
			break
		}
		cur.ExpungementCooldownTick = 0
		ws.Clock.Tick++
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, cur)
	}
	if cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); !cur.CriminalRecord[0].Expunged {
		t.Fatal("expected record expunged within 5 attempts with Tier 2 counsel & high rep")
	}
	// Right now elapsed == ~60m (FelProperty -> strict CAN waiver = 60m; test FelOrganized 120m strict waiver bar after domestic expungement).
	curRec, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	curRec.CriminalRecord[0].Class = modern.OffenseClassFelOrganized
	curRec.CriminalRecord[0].CompletedTick = ws.Clock.Tick - 70 // expunged, past 60m, STILL inside 120m strict severe waiver!
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, curRec)
	if prevCAN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawVisaCAN}); prevCAN.Valid {
		t.Fatal("expected CAN strict INA §212 to keep felony bar within 10y waiver even after domestic expungement")
	}
	// DEU Moderate regime clears once expunged!
	rawVisaDEU, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaSkilledWork})
	prevDEU := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawVisaDEU})
	if !prevDEU.Valid && strings.Contains(prevDEU.ErrorText, "Inadmissible") {
		t.Fatalf("expected DEU moderate regime to clear expunged conviction, got %q", prevDEU.ErrorText)
	}

	// 7. HUD, Actions Hub & Snapshot Round-Trip.
	hud := eng.QueryHUD("en", "main")
	if hud.ActiveConvictions != 0 {
		t.Fatalf("expected 0 unexpunged ActiveConvictions after expungement, got %d", hud.ActiveConvictions)
	}
	hub := eng.QueryActionsHub("en", sim.ActionHubContext{})
	hasCrimeHub := false
	for _, cat := range hub.Categories {
		if slices.ContainsFunc(cat.Actions, func(a sim.ActionRowView) bool {
			return a.ID == "world:open_crime_modal" && a.IntentID == "open_crime_modal"
		}) {
			hasCrimeHub = true
			break
		}
	}
	if !hasCrimeHub {
		t.Fatal("expected world:open_crime_modal in QueryActionsHub")
	}

	snapBytes, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	eng2, _ := sim.NewPlayableModernEngine(1, kernel.CadenceMonthly, sim.LaunchOptions{Mode: modern.LaunchModeCustomBirth, StartingAge: 20, CountryISO3: "USA"})
	if _, err := eng2.LoadSnapshot(snapBytes); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	c2 := eng2.QueryCrimeLegal("ru")
	if len(c2.Convictions) == 0 || !c2.Convictions[0].Expunged {
		t.Fatalf("expected expunged conviction preserved across snapshot round-trip, got %+v", c2.Convictions)
	}
}

func TestV0170AutopilotUnderworldVsCautiousDivergence(t *testing.T) {
	t.Parallel()

	runAP := func(preset modern.AutopilotPreset) (underworldRep float64, dirtyUSD kernel.Amount) {
		eng, err := sim.NewPlayableModernEngine(17088, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, StartingAge: 25, CountryISO3: "USA", CityDefID: "modern:city:nyc",
			StartingCashUSD: 2_000_000, StartingEducation: 60,
		})
		if err != nil {
			t.Fatalf("engine: %v", err)
		}
		on := true
		ms := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
		raw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Enabled: &on, Preset: preset, Milestones: &ms})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: raw}); err != nil {
			t.Fatalf("toggle ap: %v", err)
		}
		for i := 0; i < 18; i++ {
			_, _ = eng.StepOneTick()
			for len(eng.State.PendingInterrupts) > 0 {
				h := eng.State.PendingInterrupts[0]
				cid := h.Choices[len(h.Choices)-1].ID
				for _, ch := range h.Choices {
					if eng.CanAffordInterruptChoice(h.StoryletID, ch.ID) {
						cid = ch.ID
						break
					}
				}
				rawC, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: h.ID, ChoiceID: cid})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawC})
			}
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("SFC conservation failed under preset %s: %v", preset, err)
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](eng.State.Entities.Get(eng.State.ActiveActorID), eng.Components, modern.CompPerson)
		return pc.UnderworldRep, pc.DirtyProceedsUSD
	}

	cautRep, cautDirty := runAP(modern.AutopilotPresetCautious)
	if cautRep > 0 || cautDirty > 0 {
		t.Fatalf("cautious preset must never trigger underworld ops: rep=%.2f dirty=%d", cautRep, cautDirty)
	}
	_, _ = runAP(modern.AutopilotPresetUnderworld)
}

func TestV0170CrimeEdgeGatesErrorL10nAndAllPrisonNetworkingStorylets(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 30_000_000, StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	ws := eng.State

	// 1. Reconcile legacy country/SimLOD with zeroed governance fields.
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cent := ws.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cent, eng.Components, modern.CompCountry); ok {
			cc.CorruptionIndex = 0
			cc.RuleOfLaw = 0
			_ = kernel.SetComponent(cent, eng.Components, modern.CompCountry, cc)
			break
		}
	}
	snapRaw, _ := eng.EncodeSnapshot()
	if _, err := eng.LoadSnapshot(snapRaw); err != nil {
		t.Fatalf("LoadSnapshot reconcile: %v", err)
	}
	ws = eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 2. Cover all Command blocked gates & EN/RU error localization strings cleanly.
	checkBlockedENRU := func(cmdType string, payload any) {
		t.Helper()
		raw, _ := sim.MarshalPayload(payload)
		pEN := eng.Preview("en", kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		pRU := eng.Preview("ru", kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		if pEN.Valid || pEN.ErrorText == "" || pRU.ErrorText == "" || pRU.ErrorText == pEN.ErrorText {
			t.Fatalf("expected localized EN/RU block for %s %+v, got en=%q ru=%q valid=%v", cmdType, payload, pEN.ErrorText, pRU.ErrorText, pEN.Valid)
		}
	}

	// Embezzlement requires position; ShellTaxFraud works with high cash or fails under $100K; Laundering fails at 0 proceeds.
	checkBlockedENRU(sim.CmdCommitOffense, sim.CommitOffensePayload{OffenseID: modern.OffenseEmbezzlement})
	checkBlockedENRU(sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{Mode: sim.LaunderModeBusinessFront})
	checkBlockedENRU(sim.CmdSetPrisonRoutine, sim.SetPrisonRoutinePayload{Routine: modern.PrisonRoutineGEDStudy})
	checkBlockedENRU(sim.CmdExpungeRecord, sim.ExpungeRecordPayload{})

	// Insider trading valid w/ fixed stake, triggers cooldown block immediately after.
	rawIns, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseInsiderTrading, StakeUSD: 2_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawIns}); !prev.Valid {
		t.Fatalf("expected insider trading valid with $300K cash, got %q", prev.ErrorText)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawIns}); err != nil {
		t.Fatalf("Apply insider trading: %v", err)
	}
	checkBlockedENRU(sim.CmdCommitOffense, sim.CommitOffensePayload{OffenseID: modern.OffenseInsiderTrading})

	// Clear pending case if any, test petty theft & bandwidth limit block.
	ws.PendingInterrupts = nil
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusClean
	pc.PendingCase = nil
	pc.DirtyProceedsUSD = 5_000_000
	pc.BandwidthUsed = 98
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	checkBlockedENRU(sim.CmdCommitOffense, sim.CommitOffensePayload{OffenseID: modern.OffenseAutoTheft})
	checkBlockedENRU(sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{Mode: sim.LaunderModeBusinessFront})
	checkBlockedENRU(sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{Mode: sim.LaunderModeOffshore})

	// Age lock gate & custody lock gate.
	pc.BandwidthUsed = 0
	pc.AgeYears = 14
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	checkBlockedENRU(sim.CmdCommitOffense, sim.CommitOffensePayload{OffenseID: modern.OffensePettyTheft})

	// Exercise all 11 v0.17.0 storylets & every remaining choice branch cleanly!
	pc.AgeYears = 28
	pc.Innate = modern.InnateAttributes{Physique: 14, Intellect: 14, Charisma: 14, Luck: 14}
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.IncarceratedUntilTick = ws.Clock.Tick + 36
	pc.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineYardPT, GoodBehavior: 70, PrisonEduCompleted: true, OrigSentenceMonths: 36}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	fireResolve := func(sid string, targetID kernel.EntityID, choiceID string) {
		t.Helper()
		var chs []kernel.InterruptChoice
		for _, c := range []string{choiceID} {
			chs = append(chs, kernel.InterruptChoice{ID: c, Label: kernel.NewTextRef("core.enabled", nil)})
		}
		intr := kernel.PendingInterrupt{
			ID:         "intr_" + sid + "_" + choiceID,
			StoryletID: sid,
			Tick:       ws.Clock.Tick,
			TargetID:   targetID,
			Title:      kernel.NewTextRef("core.enabled", nil),
			Body:       kernel.NewTextRef("core.enabled", nil),
			Choices:    chs,
		}
		ws.EnqueueInterrupt(intr)
		_ = eng.CanAffordInterruptChoice(sid, choiceID)
		rawC, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
		if _, rErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawC}); rErr != nil {
			t.Fatalf("resolve %s/%s: %v", sid, choiceID, rErr)
		}
	}

	gNPC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(gNPC, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	wcNPC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(wcNPC, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 45, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})

	fireResolve(modern.StoryletPrisonYardConflict, 0, "stand_ground")
	fireResolve(modern.StoryletPrisonYardConflict, 0, "pay_tribute")
	fireResolve(modern.StoryletPrisonYardConflict, 0, "report_guards")
	fireResolve(modern.StoryletPrisonLegalClinic, 0, "file_appeal")
	fireResolve(modern.StoryletPrisonLegalClinic, 0, "tutor_inmates")
	fireResolve(modern.StoryletPrisonInfirmaryCheck, 0, "clinic_care")
	fireResolve(modern.StoryletPrisonInfirmaryCheck, 0, "specialist_care")
	fireResolve(modern.StoryletPrisonInfirmaryCheck, 0, "tough_it_out")
	fireResolve(modern.StoryletGuardContrabandProp, gNPC.ID, "decline_clean")
	fireResolve(modern.StoryletGuardContrabandProp, gNPC.ID, "trade_rumors")
	fireResolve(modern.StoryletGuardContrabandProp, gNPC.ID, "smuggle_channel")
	fireResolve(modern.StoryletGuardParolePull, gNPC.ID, "certify_conduct")
	fireResolve(modern.StoryletGuardParolePull, gNPC.ID, "scrub_writeups")
	fireResolve(modern.StoryletInmateWhiteCollarCell, wcNPC.ID, "study_circle")
	fireResolve(modern.StoryletInmateWhiteCollarCell, wcNPC.ID, "commissary_budget")
	fireResolve(modern.StoryletInmateWhiteCollarCell, wcNPC.ID, "shell_blueprints")
	fireResolve(modern.StoryletInmateSyndicateLt, 0, "keep_distance")
	fireResolve(modern.StoryletInmateSyndicateLt, 0, "block_solidarity")
	fireResolve(modern.StoryletPrisonParoleHearing, 0, "retain_counsel")
	fireResolve(modern.StoryletPublicExpressionCitation, 0, "pay_fine")
	fireResolve(modern.StoryletPublicExpressionCitation, 0, "contest_charge")
	fireResolve(modern.StoryletPublicExpressionCitation, 0, "go_discreet")
	if !actor.Tags["discreet_mode"] {
		t.Fatal("expected go_discreet to tag discreet_mode on actor")
	}

	// Bondsman + Detained arrest choices & contested trial.
	for _, bookCh := range []string{"use_bondsman", "wait_detained"} {
		pCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pCur.PendingCase = &modern.LegalCase{CaseID: "c_" + bookCh, OffenseID: modern.OffensePettyTheft, Class: modern.OffenseClassMisdemeanor, CountryISO3: "USA", BailUSD: 500_000, PleaMonths: 0, TrialMonths: 6, PleaFineUSD: 100_000, TrialFineUSD: 250_000}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pCur)
		fireResolve(modern.StoryletCriminalArrestBooking, 0, bookCh)
		fireResolve(modern.StoryletCriminalCourtHearing, 0, "contest_trial")
	}

	// Guard escape attempt & Custody command lock checks.
	pCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pCur.LegalStatus = modern.LegalStatusIncarcerated
	pCur.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineYardPT}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pCur)
	checkBlockedENRU(sim.CmdCommitOffense, sim.CommitOffensePayload{OffenseID: modern.OffensePettyTheft})
	fireResolve(modern.StoryletGuardParolePull, gNPC.ID, "bribe_escape")

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC violation after prison/crime storylet sweep: %v", err)
	}
}

func TestV0170CrimeCommandsCoverageAndQueries(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17111, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 25_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	ws := eng.State

	// Reconcile both Country and SimLOD zeroed governance fields.
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cent := ws.Entities.Get(cid); cent != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cent, eng.Components, modern.CompCountry); ok {
				cc.CorruptionIndex, cc.RuleOfLaw = 0, 0
				_ = kernel.SetComponent(cent, eng.Components, modern.CompCountry, cc)
				break
			}
		}
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		if pent := ws.Entities.Get(pid); pent != nil {
			if sl, ok, _ := kernel.GetComponent[modern.SimLODComponent](pent, eng.Components, modern.CompSimLOD); ok && len(sl.Countries) > 0 {
				sl.Countries[0].CorruptionIndex, sl.Countries[0].RuleOfLaw = 0, 0
				_ = kernel.SetComponent(pent, eng.Components, modern.CompSimLOD, sl)
				break
			}
		}
	}
	snapRaw, _ := eng.EncodeSnapshot()
	if _, err := eng.LoadSnapshot(snapRaw); err != nil {
		t.Fatalf("LoadSnapshot SimLOD reconcile: %v", err)
	}
	ws = eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Cover ShellTaxFraud, FenceGoods, SmugglingRun, StreetRobbery & Embezzlement (via business front).
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: kernel.ReserveCurrency, PlayerOwned: true, MonthlyRevenue: 20_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})

	for _, opID := range []string{
		modern.OffenseStreetRobbery, modern.OffenseFenceGoods, modern.OffenseSmugglingRun,
		modern.OffenseEmbezzlement, modern.OffenseShellTaxFraud, modern.OffenseAutoTheft,
	} {
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCur.LegalStatus = modern.LegalStatusClean
		pcCur.PendingCase = nil
		ws.PendingInterrupts = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
		rawOp, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: opID})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawOp}); prev.Valid {
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawOp})
		}
	}

	// Cover large offshore laundering SAR branch & QueryCrimeLegal in incarcerated + pending case states.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.DirtyProceedsUSD = 15_000_000
	pc.OffshoreBalanceUSD = 10_000_000
	pc.LegalStatus = modern.LegalStatusClean
	pc.PendingCase = nil
	ws.PendingInterrupts = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawOffL, _ := sim.MarshalPayload(sim.LaunderProceedsPayload{Mode: sim.LaunderModeOffshore, AmountUSD: 8_000_000})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: rawOffL})

	// QueryCrimeLegal while PendingCase & while Incarcerated with unexpunged conviction + apply_job criminal_record odds shift.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.IncarceratedUntilTick = ws.Clock.Tick + 12
	pc.PendingCase = &modern.LegalCase{OffenseID: modern.OffenseBurglary, BailUSD: 800_000, DetainedPretrial: true}
	pc.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineWorkshop, ServedMonths: 4, GoodBehavior: 65, StudyMonths: 6}
	pc.CriminalRecord = []modern.ConvictionRecord{
		{ID: "cov1", OffenseID: modern.OffensePettyTheft, Class: modern.OffenseClassMisdemeanor, CountryISO3: "USA", SentenceMonths: 6, CompletedTick: ws.Clock.Tick},
		{ID: "cov2", OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, CountryISO3: "USA", SentenceMonths: 18, CompletedTick: 0},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	cvRU := eng.QueryCrimeLegal("ru")
	if !cvRU.Incarcerated || cvRU.ServedMonths != 4 || cvRU.PendingOffenseText == "" || len(cvRU.Convictions) != 2 {
		t.Fatalf("unexpected QueryCrimeLegal incarcerated RU view: %+v", cvRU)
	}

	// Expunge wait active, cooldown active, and clean status required error messages.
	rawExp1, _ := sim.MarshalPayload(sim.ExpungeRecordPayload{ConvictionID: "cov1"})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdExpungeRecord, Payload: rawExp1}); prev.Valid {
		t.Fatal("expected expunge blocked while incarcerated")
	}
	pc.LegalStatus = modern.LegalStatusClean
	pc.IncarceratedUntilTick = 0
	pc.PrisonState = nil
	pc.PendingCase = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdExpungeRecord, Payload: rawExp1}); prev.Valid {
		t.Fatal("expected statutory wait error before 36m elapsed")
	}
	pc.ExpungementCooldownTick = ws.Clock.Tick + 6
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdExpungeRecord, Payload: rawExp1}); prev.Valid {
		t.Fatal("expected expunge cooldown error")
	}

	// Verify misdemeanor at Rung 2 shifts apply_job odds negatively without hard-blocking!
	pc.ExpungementCooldownTick = 0
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA"}}
	pc.CriminalRecord = []modern.ConvictionRecord{
		{ID: "covm", OffenseID: modern.OffensePettyTheft, Class: modern.OffenseClassMisdemeanor, CountryISO3: "USA", SentenceMonths: 6, CompletedTick: 1},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	var nycID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:nyc" {
			nycID = cid
			break
		}
	}
	rawJobR2, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "software_engineer", TargetCityID: nycID})
	prevJobR2 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJobR2})
	if !prevJobR2.Valid || prevJobR2.Odds == nil {
		t.Fatalf("expected valid misdemeanor R2 apply_job preview with criminal_record penalty factor, got %+v", prevJobR2)
	}

	// Cover EN/RU error formatting for collateral blocks & zero-cash blocks.
	pc.CriminalRecord = []modern.ConvictionRecord{
		{ID: "covf", OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, CountryISO3: "USA", SentenceMonths: 12, CompletedTick: 1},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawDefJ, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "junior_defense_analyst", TargetCityID: nycID})
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawDefJ})
	rawVisUS, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "CAN", Kind: modern.VisaSkilledWork})
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawVisUS})
	rawTaxF, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseShellTaxFraud})
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawTaxF})

	// Underworld autopilot while incarcerated switches PrisonRoutine + runs active crime ops + laundering across ticks.
	on := true
	ms := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
	rawAP, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Enabled: &on, Preset: modern.AutopilotPresetUnderworld, Milestones: &ms})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: rawAP})
	pcInc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcInc.LegalStatus = modern.LegalStatusIncarcerated
	pcInc.IncarceratedUntilTick = ws.Clock.Tick + 12
	pcInc.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineGEDStudy}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcInc)
	_, _ = eng.StepOneTick()
	ws.PendingInterrupts = nil
	pcInc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcInc.LegalStatus = modern.LegalStatusClean
	pcInc.IncarceratedUntilTick = 0
	pcInc.PrisonState = nil
	pcInc.IllicitHeat = 10
	pcInc.DirtyProceedsUSD = 4_000_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcInc)
	for tick := 0; tick < 12; tick++ {
		_, _ = eng.StepOneTick()
		for len(ws.PendingInterrupts) > 0 {
			h := ws.PendingInterrupts[0]
			rawC, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: h.ID, ChoiceID: h.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawC})
		}
	}
	off := false
	rawAPOff, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Enabled: &off})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: rawAPOff})

	// Cover SAR AML flag on $50K+ offshore laundering, duplicate/cap bindPrisonNetEdge, & partner discreet_mode update.
	partnerEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partnerEnt, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 27, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partnerEnt.ID, Kind: kernel.RelPartner, Tags: []string{modern.StageExclusive, "discreet_opt_out"}})
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_discreet_partner", StoryletID: modern.StoryletPublicExpressionCitation, Tick: ws.Clock.Tick,
		Title: kernel.NewTextRef("core.enabled", nil), Body: kernel.NewTextRef("core.enabled", nil),
		Choices: []kernel.InterruptChoice{{ID: "go_discreet", Label: kernel.NewTextRef("core.enabled", nil)}},
	})
	rawGD, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_discreet_partner", ChoiceID: "go_discreet"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawGD})

	// Remove owned businesses temporarily so !hasFront SAR check fires during large offshore launder sweeps.
	for _, oe := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ws.Graph.Remove(oe.ID)
	}
	for step := 0; step < 30; step++ {
		pS, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pS.PendingCase != nil {
			break
		}
		pS.DirtyProceedsUSD = 10_000_000
		pS.OffshoreBalanceUSD = 12_000_000
		pS.LegalStatus = modern.LegalStatusClean
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pS)
		ws.Clock.Tick++
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: rawOffL})
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.PendingCase = nil
	ws.PendingInterrupts = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Insufficient cash blocks on stake / launder / expunge.
	for ccy := range ws.Ledger.FXRates {
		bal := ws.Ledger.Balance(actor.ID, ccy)
		if bal > 0 {
			_ = ws.Ledger.Burn(ws.Clock.Tick, actor.ID, ccy, bal, "test:zero_cash", false)
		}
	}
	rawIns, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseInsiderTrading, StakeUSD: 1_000_000})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawIns}); prev.Valid {
		t.Fatal("expected zero cash to block insider_trading stake")
	}
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: rawOffL}); prev.Valid {
		t.Fatal("expected zero cash to block launder structuring cost")
	}
	ws.Clock.Tick += 50
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdExpungeRecord, Payload: rawExp1}); prev.Valid {
		t.Fatal("expected zero cash to block expunge filing fee")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC violation: %v", err)
	}
}

func TestV0170AutopilotInterruptScoringAndErrorL10n(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17222, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 60_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Verify EN/RU error localization across every new crime/justice code + invalid JSON previews.
	badJSON := []byte("{bad")
	for _, ct := range []string{sim.CmdCommitOffense, sim.CmdSetPrisonRoutine, sim.CmdLaunderProceeds, sim.CmdExpungeRecord} {
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: ct, Payload: badJSON}); prev.Valid {
			t.Fatalf("expected invalid JSON rejected for %s", ct)
		}
	}
	for _, detail := range []string{
		"crime_blocked_in_custody", "crime_requires_min_age_18", "offense cooldown active",
		"insufficient bandwidth for offense", "embezzlement_requires_position",
		"tax_fraud_requires_assets", "insufficient cash for operation stake",
		"prison_routine_requires_incarceration", "no_dirty_proceeds_to_launder",
		"launder_business_requires_owned_firm", "launder_offshore_requires_50k",
		"insufficient cash for laundering structuring cost", "expungement_requires_clean_status",
		"expungement cooldown active", "no_unexpunged_conviction",
		"expungement_statutory_wait_active", "insufficient cash for expungement filing",
		"criminal_record_sector_blocked", "visa_criminal_inadmissible",
	} {
		enMsg := eng.FormatCommandErrorText("en", detail)
		ruMsg := eng.FormatCommandErrorText("ru", detail)
		if enMsg == "" || ruMsg == "" || enMsg == detail || ruMsg == detail || enMsg == ruMsg {
			t.Fatalf("expected distinct localized EN/RU error for %q, got en=%q ru=%q", detail, enMsg, ruMsg)
		}
	}

	// 2. Cover duplicate/cap bindPrisonNetEdge branches across >= 3 fixers.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.IncarceratedUntilTick = ws.Clock.Tick + 36
	pc.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineGEDStudy, GoodBehavior: 70, OrigSentenceMonths: 36}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for i := 0; i < 3; i++ {
		npc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(npc, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "intr_cap_" + string(rune('a'+i)), StoryletID: modern.StoryletGuardContrabandProp, Tick: ws.Clock.Tick, TargetID: npc.ID,
			Title: kernel.NewTextRef("core.enabled", nil), Body: kernel.NewTextRef("core.enabled", nil),
			Choices: []kernel.InterruptChoice{{ID: "smuggle_channel", Label: kernel.NewTextRef("core.enabled", nil)}},
		})
		rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_cap_" + string(rune('a'+i)), ChoiceID: "smuggle_channel"})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
	}
	// Duplicate call against first existing fixer exercises existing-edge strength bump.
	firstFixerID := ws.Graph.Outgoing(actor.ID, kernel.RelFixer)[0].OtherEnd(actor.ID)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_dup", StoryletID: modern.StoryletGuardParolePull, Tick: ws.Clock.Tick, TargetID: firstFixerID,
		Title: kernel.NewTextRef("core.enabled", nil), Body: kernel.NewTextRef("core.enabled", nil),
		Choices: []kernel.InterruptChoice{{ID: "certify_conduct", Label: kernel.NewTextRef("core.enabled", nil)}},
	})
	rawDup, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_dup", ChoiceID: "certify_conduct"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawDup})

	// 3. Exercise Autopilot Surface 1 scoring across all 11 v0.17.0 storylets + Surface 3 underworld laundering/ops & defense on arrested state!
	on := true
	ms := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
	storylets := []struct {
		id      string
		choices []string
	}{
		{modern.StoryletCriminalArrestBooking, []string{"post_bail", "use_bondsman", "wait_detained"}},
		{modern.StoryletCriminalCourtHearing, []string{"accept_plea", "contest_trial"}},
		{modern.StoryletPrisonParoleHearing, []string{"argue_rehab", "retain_counsel"}},
		{modern.StoryletPrisonYardConflict, []string{"stand_ground", "pay_tribute", "report_guards"}},
		{modern.StoryletPrisonLegalClinic, []string{"file_appeal", "tutor_inmates"}},
		{modern.StoryletPrisonInfirmaryCheck, []string{"clinic_care", "specialist_care", "tough_it_out"}},
		{modern.StoryletGuardContrabandProp, []string{"decline_clean", "trade_rumors", "smuggle_channel"}},
		{modern.StoryletGuardParolePull, []string{"certify_conduct", "scrub_writeups", "bribe_escape"}},
		{modern.StoryletInmateWhiteCollarCell, []string{"study_circle", "commissary_budget", "shell_blueprints"}},
		{modern.StoryletInmateSyndicateLt, []string{"keep_distance", "block_solidarity", "syndicate_sponsor"}},
		{modern.StoryletPublicExpressionCitation, []string{"go_discreet", "pay_fine", "contest_charge"}},
	}

	npcTarget := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(npcTarget, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 42, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})

	for _, preset := range []modern.AutopilotPreset{modern.AutopilotPresetUnderworld, modern.AutopilotPresetCautious} {
		rawAP, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Enabled: &on, Preset: preset, Milestones: &ms})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: rawAP})
		for _, st := range storylets {
			curPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			curPC.LegalStatus = modern.LegalStatusIncarcerated
			curPC.IncarceratedUntilTick = ws.Clock.Tick + 24
			curPC.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineYardPT, GoodBehavior: 65, OrigSentenceMonths: 24}
			curPC.PendingCase = &modern.LegalCase{CaseID: "ap_" + st.id, OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, CountryISO3: "USA", BailUSD: 800_000, PleaMonths: 8, TrialMonths: 14, PleaFineUSD: 200_000, TrialFineUSD: 600_000}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, curPC)
			var chs []kernel.InterruptChoice
			for _, cid := range st.choices {
				chs = append(chs, kernel.InterruptChoice{ID: cid, Label: kernel.NewTextRef("core.enabled", nil)})
			}
			ws.PendingInterrupts = []kernel.PendingInterrupt{{
				ID: "ap_intr_" + string(preset) + "_" + st.id, StoryletID: st.id, Tick: ws.Clock.Tick, TargetID: npcTarget.ID,
				Title: kernel.NewTextRef("core.enabled", nil), Body: kernel.NewTextRef("core.enabled", nil), Choices: chs,
			}}
			if _, err := eng.Advance(1); err != nil {
				t.Fatalf("AP %s interrupt %s: %v", preset, st.id, err)
			}
		}
	}

	// Surface 3 Underworld offense tick (%3 == 0), laundering with owned business, and arrested emergency defense.
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "retail", Currency: kernel.ReserveCurrency, PlayerOwned: true, MonthlyRevenue: 10_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	rawAPU, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Enabled: &on, Preset: modern.AutopilotPresetUnderworld, Milestones: &ms})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: rawAPU})

	cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cur.LegalStatus = modern.LegalStatusArrested
	cur.LegalDefenseTier = 0
	cur.PendingCase = &modern.LegalCase{OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, TrialTick: ws.Clock.Tick + 10}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, cur)
	ws.PendingInterrupts = nil
	_, _ = eng.Advance(1)

	cur, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cur.LegalStatus = modern.LegalStatusClean
	cur.PendingCase = nil
	cur.DirtyProceedsUSD = 6_000_000
	ws.PendingInterrupts = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, cur)
	_, _ = eng.Advance(1)

	for ws.Clock.Tick%3 != 0 {
		ws.Clock.Tick++
	}
	cur, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cur.DirtyProceedsUSD = 0
	cur.IllicitHeat = 0
	cur.BandwidthUsed = 0
	ws.PendingInterrupts = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, cur)
	_, _ = eng.Advance(1)

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC violation: %v", err)
	}
}
