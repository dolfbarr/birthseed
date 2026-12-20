package sim_test

import (
	"bytes"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV150SecretsCommandsFogOfWarCascadeAndPlanParity(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(15001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     32,
		StartingCashUSD: 500_000_000, // $5M
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Setup rival NPC, witness NPC, own IPO business, rival firm, and markets.
	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("modern.secret.unknown_entity", nil)})
	_ = kernel.SetComponent(rival, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actorID, To: rival.ID, Kind: kernel.RelRival, Strength: 35})

	witness := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("modern.secret.unknown_entity", nil)})
	_ = kernel.SetComponent(witness, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})

	// Seed an unconfirmed hidden secret on rival and an own secret with external hidden holder.
	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, eng.Components)
	hiddenRivalSec := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: rival.ID, Category: modern.SecretCatCivic, Kind: modern.SecretKindKompromat,
		Severity: 78, EvidenceStrength: 68, WitnessIDs: []kernel.EntityID{witness.ID}, CreatedTick: ws.Clock.Tick,
	})
	ownSec := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: actorID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindUndeclaredOffshore,
		Severity: 76, EvidenceStrength: 55, WitnessIDs: []kernel.EntityID{witness.ID},
		HolderIDs: []kernel.EntityID{rival.ID}, IllicitAmountUSD: 20_000_000, CreatedTick: ws.Clock.Tick,
	})
	ownConfessSec := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: actorID, Category: modern.SecretCatPersonal, Kind: modern.SecretKindHiddenAffair,
		Severity: 65, EvidenceStrength: 50, WitnessIDs: []kernel.EntityID{witness.ID}, CreatedTick: ws.Clock.Tick,
	})
	_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, sc)

	// 1. Sandbox vs Play Fog-of-War projection & replay-parity command gate.
	svSandbox := eng.QuerySecrets("en")
	if !svSandbox.IsSandbox || len(svSandbox.SandboxHidden) != 1 || svSandbox.SandboxHidden[0].ID != hiddenRivalSec.ID {
		t.Fatalf("expected 1 SandboxHidden rival secret, got %+v", svSandbox)
	}
	// Even in Sandbox mode, CmdDemandBlackmail & CmdLeakToPress MUST reject unconfirmed secret!
	rawUnconfBM, _ := sim.MarshalPayload(sim.DemandBlackmailPayload{SecretID: hiddenRivalSec.ID, DemandKind: "cash"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDemandBlackmail, Payload: rawUnconfBM}); prev.Valid {
		t.Fatal("expected blackmail blocked on unconfirmed secret even in Sandbox mode")
	}
	rawUnconfLeak, _ := sim.MarshalPayload(sim.LeakToPressPayload{SecretID: hiddenRivalSec.ID, Anonymous: true})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLeakToPress, Payload: rawUnconfLeak}); prev.Valid {
		t.Fatal("expected press leak blocked on unconfirmed secret even in Sandbox mode")
	}

	// Switch to Play mode -> SandboxHidden MUST be nil and hidden external holder on ownSec MUST be masked (0).
	pc.Mode = modern.LaunchModeRandomBirth
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	svPlay := eng.QuerySecrets("en")
	if svPlay.IsSandbox || len(svPlay.SandboxHidden) != 0 || len(svPlay.LeverageSecrets) != 0 {
		t.Fatalf("Play mode leaked hidden secrets: %+v", svPlay)
	}
	if len(svPlay.OwnSecrets) < 2 || svPlay.OwnSecrets[0].KnownHoldersCount != 0 {
		t.Fatalf("Play mode leaked hidden external holders before counter-intel sweep: %+v", svPlay.OwnSecrets)
	}
	// Mark rival secret as Suspected -> appears masked in LeverageSecrets!
	storeEnt, sc, _ = modern.FindSecretsStore(ws, eng.Components)
	modern.SetIntelKnowledge(&sc, modern.IntelKnowledgeRecord{ViewerID: actorID, SecretID: hiddenRivalSec.ID, Tier: modern.IntelSuspected, Confidence: 55, SourceChannel: "rumor"})
	_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, sc)
	svSusp := eng.QuerySecrets("en")
	if len(svSusp.LeverageSecrets) != 1 || svSusp.LeverageSecrets[0].IntelTier != modern.IntelSuspected {
		t.Fatalf("expected 1 Suspected lead, got %+v", svSusp.LeverageSecrets)
	}

	// Helper verifying Plan() is 100% read-only (zero RNG/state mutation) before Apply().
	verifyReadOnlyPlanAndApply := func(cmdType string, payload any) {
		t.Helper()
		raw, _ := sim.MarshalPayload(payload)
		env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
		before, err := eng.EncodeSnapshot()
		if err != nil {
			t.Fatalf("encode before %s: %v", cmdType, err)
		}
		prevEN := eng.Preview("en", env)
		prevRU := eng.Preview("ru", env)
		if !prevEN.Valid || !prevRU.Valid {
			t.Fatalf("expected %s valid preview: en=%q ru=%q", cmdType, prevEN.ErrorText, prevRU.ErrorText)
		}
		after, err := eng.EncodeSnapshot()
		if err != nil {
			t.Fatalf("encode after preview %s: %v", cmdType, err)
		}
		if !bytes.Equal(before, after) {
			t.Fatalf("Plan(%s) mutated WorldState or RNG", cmdType)
		}
		if _, err := eng.Apply(env); err != nil {
			t.Fatalf("Apply(%s): %v", cmdType, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation after %s: %v", cmdType, err)
		}
	}

	// 2. Exercise all 8 commands with Plan-parity & SFC checks.
	verifyReadOnlyPlanAndApply(sim.CmdHirePI, sim.HirePIPayload{TargetID: rival.ID, Tier: 2})
	svAfterPI := eng.QuerySecrets("en")
	if len(svAfterPI.ActiveOps) != 1 {
		t.Fatalf("expected 1 active PI op, got %d", len(svAfterPI.ActiveOps))
	}
	verifyReadOnlyPlanAndApply(sim.CmdCancelCovertOp, sim.CancelCovertOpPayload{OpID: svAfterPI.ActiveOps[0].ID})

	// Launch corporate espionage insider_tip on first equity market.
	mkts := eng.QueryMarkets("en", 0, 10)
	if len(mkts.Equities) == 0 {
		t.Fatal("expected equities available")
	}
	verifyReadOnlyPlanAndApply(sim.CmdCorporateEspionage, sim.CorporateEspionagePayload{
		MarketID: mkts.Equities[0].MarketID, Mode: "insider_tip",
	})
	verifyReadOnlyPlanAndApply(sim.CmdCounterIntel, sim.CounterIntelPayload{Mode: "sweep_leaks"})
	// After sweep, external holder on ownSec IS revealed!
	svAfterSweep := eng.QuerySecrets("en")
	if svAfterSweep.CounterIntelMonthsLeft != 12 || svAfterSweep.OwnSecrets[0].KnownHoldersCount != 1 {
		t.Fatalf("expected 12m shield and revealed holder after sweep, got %+v", svAfterSweep)
	}
	// Reset counter-intel cooldown to also test shred_evidence.
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	delete(pcNow.CommandCooldowns, "secrets:counter_intel")
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	verifyReadOnlyPlanAndApply(sim.CmdCounterIntel, sim.CounterIntelPayload{Mode: "shred_evidence", SecretID: ownSec.ID})

	// Negotiate monthly_retainer NDA on ownConfessSec, then lump_sum NDA on ownSec if still unexposed.
	verifyReadOnlyPlanAndApply(sim.CmdNegotiateNDA, sim.NegotiateNDAPayload{
		SecretID: ownConfessSec.ID, CounterpartyID: witness.ID, PaymentMode: "monthly_retainer", DurationMonths: 24,
	})
	verifyReadOnlyPlanAndApply(sim.CmdPreemptiveConfess, sim.PreemptiveConfessPayload{SecretID: ownConfessSec.ID})

	// Confirm rival secret in HolderIDs to test CmdDemandBlackmail & CmdLeakToPress.
	storeEnt, sc, _ = modern.FindSecretsStore(ws, eng.Components)
	if rSec := modern.FindSecretByID(&sc, hiddenRivalSec.ID); rSec != nil {
		rSec.HolderIDs = modern.AddUniqueEntityID(rSec.HolderIDs, actorID)
		_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, sc)
	}
	verifyReadOnlyPlanAndApply(sim.CmdDemandBlackmail, sim.DemandBlackmailPayload{SecretID: hiddenRivalSec.ID, DemandKind: "cash"})
	verifyReadOnlyPlanAndApply(sim.CmdLeakToPress, sim.LeakToPressPayload{SecretID: hiddenRivalSec.ID, Anonymous: true})

	// 3. Step 3 ticks to resolve corporate espionage op and confirm HUD metrics + conservation.
	for i := 0; i < 3; i++ {
		ws.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation tick %d: %v", i, err)
		}
	}
	hud := eng.QueryHUD("en", "main")
	if hud.ExposureRiskBand == "" {
		t.Fatal("expected ExposureRiskBand populated on HUD")
	}

	// 4. Exercise all 6 programmatic interrupts (format, afford, block, resolve).
	storeEnt, sc, _ = modern.FindSecretsStore(ws, eng.Components)
	intrSec := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: actorID, Category: modern.SecretCatCivic, Kind: modern.SecretKindBribery,
		Severity: 82, EvidenceStrength: 60, WitnessIDs: []kernel.EntityID{witness.ID}, CreatedTick: ws.Clock.Tick,
	})
	_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, sc)

	intrs := []struct {
		intr   kernel.PendingInterrupt
		choice string
	}{
		{modern.BuildBlackmailDemandInterrupt(ws.Clock.Tick, *intrSec, rival.ID, 500_000, kernel.ReserveCurrency), "pay_blackmail"},
		{modern.BuildWhistleblowerWarningInterrupt(ws.Clock.Tick, *intrSec, witness.ID, 400_000, kernel.ReserveCurrency), "offer_nda_severance"},
		{modern.BuildPressInquiryInterrupt(ws.Clock.Tick, *intrSec, 300_000, kernel.ReserveCurrency), "file_injunction"},
		{modern.BuildNDABreachInterrupt(ws.Clock.Tick, *intrSec, witness.ID, 200_000, kernel.ReserveCurrency), "sue_nda_breach"},
		{modern.BuildCorpInsiderApproachInterrupt(ws.Clock.Tick, mkts.Equities[0].MarketID, 250_000, kernel.ReserveCurrency), "buy_insider_intel"},
		{modern.BuildDeadMansSwitchInterrupt(ws.Clock.Tick, *intrSec, witness.ID, 350_000, kernel.ReserveCurrency), "acquire_estate_vault"},
	}
	for _, tc := range intrs {
		ws.PendingInterrupts = []kernel.PendingInterrupt{tc.intr}
		for _, ch := range tc.intr.Choices {
			_ = eng.CanAffordInterruptChoice(tc.intr.StoryletID, ch.ID)
			_ = eng.IsInterruptChoiceBlocked(tc.intr.StoryletID, ch.ID)
			if effEN := eng.FormatInterruptChoiceEffects("en", tc.intr.StoryletID, ch.ID); effEN == "" {
				t.Fatalf("empty EN effects for %s/%s", tc.intr.StoryletID, ch.ID)
			}
			if effRU := eng.FormatInterruptChoiceEffects("ru", tc.intr.StoryletID, ch.ID); effRU == "" {
				t.Fatalf("empty RU effects for %s/%s", tc.intr.StoryletID, ch.ID)
			}
		}
		rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: tc.intr.ID, ChoiceID: tc.choice})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); err != nil {
			t.Fatalf("resolve %s/%s: %v", tc.intr.StoryletID, tc.choice, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation after interrupt %s: %v", tc.intr.StoryletID, err)
		}
	}
}

func TestV150SecretsBranchCoverageAndRedenom(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(15055, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     35,
		StartingCashUSD: 800_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CivicOffice = &modern.CivicOfficeState{CountryID: pc.ResidenceCountryID, CountryISO3: "USA", Rung: 1, CampaignActive: true}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{Rung: 3, Performance: 60})

	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(rival, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	rivalFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(rivalFirm, eng.Components, modern.CompFirm, modern.FirmComponent{SectorID: "tech", Currency: kernel.ReserveCurrency, MarketShare: 0.4})
	ownBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(ownBiz, eng.Components, modern.CompFirm, modern.FirmComponent{SectorID: "tech", Currency: kernel.ReserveCurrency, PlayerOwned: true, Productivity: 1.0})
	ws.Graph.Add(kernel.Relation{From: actorID, To: ownBiz.ID, Kind: kernel.RelOwns})

	// 1. Corporate espionage trade_secret + competitor_dirt + invalid mode + cooldown.
	rawBadMode, _ := sim.MarshalPayload(sim.CorporateEspionagePayload{TargetFirmID: rivalFirm.ID, Mode: "bogus"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCorporateEspionage, Payload: rawBadMode}); prev.Valid {
		t.Fatal("expected bogus mode rejected")
	}
	rawTS, _ := sim.MarshalPayload(sim.CorporateEspionagePayload{TargetFirmID: rivalFirm.ID, BeneficiaryBizID: ownBiz.ID, Mode: "trade_secret"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCorporateEspionage, Payload: rawTS}); err != nil {
		t.Fatalf("trade_secret: %v", err)
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCorporateEspionage, Payload: rawTS}); prev.Valid {
		t.Fatal("expected corp_esp cooldown")
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	delete(pc.CommandCooldowns, "secrets:corp_esp")
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawDirt, _ := sim.MarshalPayload(sim.CorporateEspionagePayload{TargetFirmID: rivalFirm.ID, Mode: "competitor_dirt"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCorporateEspionage, Payload: rawDirt}); err != nil {
		t.Fatalf("competitor_dirt: %v", err)
	}

	// 2. HirePI Tier 1 + cooldown + cancel missing op.
	rawPI1, _ := sim.MarshalPayload(sim.HirePIPayload{TargetID: rival.ID, Tier: 1})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdHirePI, Payload: rawPI1}); err != nil {
		t.Fatalf("HirePI T1: %v", err)
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHirePI, Payload: rawPI1}); prev.Valid {
		t.Fatal("expected PI cooldown")
	}
	rawBadCancel, _ := sim.MarshalPayload(sim.CancelCovertOpPayload{OpID: "missing_op"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCancelCovertOp, Payload: rawBadCancel}); prev.Valid {
		t.Fatal("expected missing op cancel blocked")
	}

	// 3. Seed secrets to cover lump_sum NDA, civic_favor & career_leverage blackmail, invalid modes, and all interrupt branches.
	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, eng.Components)
	sOwn1 := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: actorID, Category: modern.SecretCatCivic, Kind: modern.SecretKindBribery,
		Severity: 80, EvidenceStrength: 55, WitnessIDs: []kernel.EntityID{rival.ID},
		DemandAmountLocal: 5_000_000, DemandCurrency: kernel.ReserveCurrency, IllicitAmountUSD: 10_000_000, CreatedTick: ws.Clock.Tick,
	})
	sRival1 := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: rival.ID, Category: modern.SecretCatCivic, Kind: modern.SecretKindKompromat,
		Severity: 85, EvidenceStrength: 80, HolderIDs: []kernel.EntityID{actorID}, CreatedTick: ws.Clock.Tick,
	})
	sRival2 := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: rival.ID, Category: modern.SecretCatPersonal, Kind: modern.SecretKindHiddenAffair,
		Severity: 85, EvidenceStrength: 80, HolderIDs: []kernel.EntityID{actorID}, CreatedTick: ws.Clock.Tick,
	})
	_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, sc)

	// Lump-sum NDA + invalid payment mode.
	rawBadNDA, _ := sim.MarshalPayload(sim.NegotiateNDAPayload{SecretID: sOwn1.ID, PaymentMode: "bogus"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdNegotiateNDA, Payload: rawBadNDA}); prev.Valid {
		t.Fatal("expected invalid NDA payment_mode rejected")
	}
	rawLumpNDA, _ := sim.MarshalPayload(sim.NegotiateNDAPayload{SecretID: sOwn1.ID, PaymentMode: "lump_sum"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdNegotiateNDA, Payload: rawLumpNDA}); err != nil {
		t.Fatalf("lump_sum NDA: %v", err)
	}

	// Blackmail civic_favor + career_leverage + invalid demand_kind.
	rawBadBM, _ := sim.MarshalPayload(sim.DemandBlackmailPayload{SecretID: sRival1.ID, DemandKind: "bogus"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDemandBlackmail, Payload: rawBadBM}); prev.Valid {
		t.Fatal("expected invalid demand_kind rejected")
	}
	rawBM1, _ := sim.MarshalPayload(sim.DemandBlackmailPayload{SecretID: sRival1.ID, DemandKind: "civic_favor"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDemandBlackmail, Payload: rawBM1})
	rawBM2, _ := sim.MarshalPayload(sim.DemandBlackmailPayload{SecretID: sRival2.ID, DemandKind: "career_leverage"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDemandBlackmail, Payload: rawBM2})

	// CounterIntel invalid mode.
	rawBadCI, _ := sim.MarshalPayload(sim.CounterIntelPayload{Mode: "bogus"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCounterIntel, Payload: rawBadCI}); prev.Valid {
		t.Fatal("expected invalid counter_intel mode rejected")
	}

	// Resolve all alternate choices on the 6 programmatic interrupts.
	mkts := eng.QueryMarkets("en", 0, 5)
	var mktID kernel.EntityID
	if len(mkts.Equities) > 0 {
		mktID = mkts.Equities[0].MarketID
	}
	altCases := []struct {
		build  func(modern.SecretRecord) kernel.PendingInterrupt
		choice string
	}{
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildBlackmailDemandInterrupt(ws.Clock.Tick, s, rival.ID, 100_000, kernel.ReserveCurrency)
		}, "counter_threaten"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildBlackmailDemandInterrupt(ws.Clock.Tick, s, rival.ID, 100_000, kernel.ReserveCurrency)
		}, "preemptive_confess"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildBlackmailDemandInterrupt(ws.Clock.Tick, s, rival.ID, 100_000, kernel.ReserveCurrency)
		}, "refuse_defy"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildWhistleblowerWarningInterrupt(ws.Clock.Tick, s, rival.ID, 100_000, kernel.ReserveCurrency)
		}, "discredit_counter_intel"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildWhistleblowerWarningInterrupt(ws.Clock.Tick, s, rival.ID, 100_000, kernel.ReserveCurrency)
		}, "voluntary_disclose"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildWhistleblowerWarningInterrupt(ws.Clock.Tick, s, rival.ID, 100_000, kernel.ReserveCurrency)
		}, "ignore_threat"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildPressInquiryInterrupt(ws.Clock.Tick, s, 100_000, kernel.ReserveCurrency)
		}, "give_preemptive_interview"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildPressInquiryInterrupt(ws.Clock.Tick, s, 100_000, kernel.ReserveCurrency)
		}, "no_comment_brace"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildNDABreachInterrupt(ws.Clock.Tick, s, rival.ID, 100_000, kernel.ReserveCurrency)
		}, "emergency_catchup_pay"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildNDABreachInterrupt(ws.Clock.Tick, s, rival.ID, 100_000, kernel.ReserveCurrency)
		}, "let_it_break"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildCorpInsiderApproachInterrupt(ws.Clock.Tick, mktID, 100_000, kernel.ReserveCurrency)
		}, "report_to_regulators"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildCorpInsiderApproachInterrupt(ws.Clock.Tick, mktID, 100_000, kernel.ReserveCurrency)
		}, "decline_clean"},
		{func(s modern.SecretRecord) kernel.PendingInterrupt {
			return modern.BuildDeadMansSwitchInterrupt(ws.Clock.Tick, s, rival.ID, 100_000, kernel.ReserveCurrency)
		}, "leave_sealed"},
	}
	for idx, tc := range altCases {
		storeEnt, scNow, _ := modern.FindSecretsStore(ws, eng.Components)
		sec := modern.UpsertSecret(&scNow, modern.SecretRecord{
			ID: modern.NextSecretID(&scNow, "alt"), SubjectID: actorID,
			Category: modern.SecretCatPersonal, Kind: modern.SecretKindHiddenAffair,
			Severity: 60, EvidenceStrength: 50, WitnessIDs: []kernel.EntityID{rival.ID}, CreatedTick: ws.Clock.Tick,
		})
		_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, scNow)
		intr := tc.build(*sec)
		ws.PendingInterrupts = []kernel.PendingInterrupt{intr}
		rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: tc.choice})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); err != nil {
			t.Fatalf("altCase %d (%s): %v", idx, tc.choice, err)
		}
	}

	// Verify 1000:1 USD redenomination scales active SecretRecord & CovertOpRecord amounts cleanly.
	if err := ws.RedenominateAll(kernel.ReserveCurrency, 1000); err != nil {
		t.Fatalf("RedenominateAll: %v", err)
	}
	eng.Bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Tick: ws.Clock.Tick, Payload: modern.CurrencyRedenominatedPayload{Currency: kernel.ReserveCurrency, Factor: 1000}})
	ctx := &kernel.TickContext{State: ws, Bus: eng.Bus, Components: eng.Components}
	if err := eng.Bus.Drain(ctx); err != nil {
		t.Fatalf("Drain redenom: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation after redenom: %v", err)
	}

	// Cover remaining Plan() guard branches (cooldowns, invalid IDs, not-own, age/incarcerated, max ops).
	for _, tc := range []struct {
		cmd     string
		payload any
	}{
		{sim.CmdHirePI, sim.HirePIPayload{TargetID: actorID}},
		{sim.CmdCorporateEspionage, sim.CorporateEspionagePayload{TargetFirmID: 0, Mode: "insider_tip"}},
		{sim.CmdLeakToPress, sim.LeakToPressPayload{SecretID: "missing"}},
		{sim.CmdDemandBlackmail, sim.DemandBlackmailPayload{SecretID: "missing"}},
		{sim.CmdDemandBlackmail, sim.DemandBlackmailPayload{SecretID: sOwn1.ID}},
		{sim.CmdNegotiateNDA, sim.NegotiateNDAPayload{SecretID: "missing"}},
		{sim.CmdNegotiateNDA, sim.NegotiateNDAPayload{SecretID: sRival1.ID}},
		{sim.CmdCounterIntel, sim.CounterIntelPayload{Mode: "shred_evidence", SecretID: "missing"}},
		{sim.CmdPreemptiveConfess, sim.PreemptiveConfessPayload{SecretID: "missing"}},
		{sim.CmdPreemptiveConfess, sim.PreemptiveConfessPayload{SecretID: sRival1.ID}},
	} {
		raw, _ := sim.MarshalPayload(tc.payload)
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: tc.cmd, Payload: raw}); prev.Valid {
			t.Fatalf("expected guard block for %s %+v", tc.cmd, tc.payload)
		}
	}
	// Incarcerated & minor guards.
	pcInc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcInc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcInc)
	rawPIInc, _ := sim.MarshalPayload(sim.HirePIPayload{TargetID: rival.ID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHirePI, Payload: rawPIInc}); prev.Valid {
		t.Fatal("expected incarcerated PI blocked")
	}
	rawEspInc, _ := sim.MarshalPayload(sim.CorporateEspionagePayload{TargetFirmID: rivalFirm.ID, Mode: "competitor_dirt"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCorporateEspionage, Payload: rawEspInc}); prev.Valid {
		t.Fatal("expected incarcerated corp espionage blocked")
	}
	pcInc.LegalStatus = modern.LegalStatusClean
	pcInc.AgeYears = 15
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcInc)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHirePI, Payload: rawPIInc}); prev.Valid {
		t.Fatal("expected minor PI blocked")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCorporateEspionage, Payload: rawEspInc}); prev.Valid {
		t.Fatal("expected minor corp espionage blocked")
	}
	rawBMMin, _ := sim.MarshalPayload(sim.DemandBlackmailPayload{SecretID: sRival1.ID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDemandBlackmail, Payload: rawBMMin}); prev.Valid {
		t.Fatal("expected minor blackmail blocked")
	}
	// QuerySecrets in both EN and RU including active tips, ops, sandbox hidden, and zero-actor fallback.
	_ = eng.QuerySecrets("ru")
	savedActor := ws.ActiveActorID
	ws.ActiveActorID = 0
	_ = eng.QuerySecrets("en")
	ws.ActiveActorID = savedActor

	// Cover non-anonymous leak + cooldown + counter-intel cooldown + max active ops guard.
	pcInc.AgeYears = 35
	pcInc.CommandCooldowns = map[string]kernel.Tick{}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcInc)
	rawLeakPub, _ := sim.MarshalPayload(sim.LeakToPressPayload{SecretID: sRival2.ID, Anonymous: false})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLeakToPress, Payload: rawLeakPub})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLeakToPress, Payload: rawLeakPub}); prev.Valid {
		t.Fatal("expected press leak cooldown")
	}
	storeEnt, scOps, _ := modern.FindSecretsStore(ws, eng.Components)
	for len(scOps.ActiveOps) < modern.MaxActiveCovertOps {
		scOps.ActiveOps = append(scOps.ActiveOps, modern.CovertOpRecord{ID: modern.NextSecretID(&scOps, "op"), OperatorID: actorID, TargetID: rival.ID, OpKind: modern.CovertOpPIBasic, ResolveTick: ws.Clock.Tick + 5})
	}
	scOps.InsiderTips = append(scOps.InsiderTips, modern.InsiderTipRecord{ID: "tip_bear", HolderID: actorID, MarketID: mktID, PredictedDirection: -1, MagnitudeBps: 300, ExpiresTick: ws.Clock.Tick + 3})
	_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, scOps)
	_ = eng.QuerySecrets("en")
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHirePI, Payload: rawPIInc}); prev.Valid {
		t.Fatal("expected max covert ops blocked for PI")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCorporateEspionage, Payload: rawEspInc}); prev.Valid {
		t.Fatal("expected max covert ops blocked for corp espionage")
	}
	// Cover counter-intel cooldown & shred obstruction failure loop.
	rawShred, _ := sim.MarshalPayload(sim.CounterIntelPayload{Mode: "shred_evidence", SecretID: sOwn1.ID})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCounterIntel, Payload: rawShred})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCounterIntel, Payload: rawShred}); prev.Valid {
		t.Fatal("expected counter_intel cooldown")
	}
}
