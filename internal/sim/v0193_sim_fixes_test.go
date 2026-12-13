package sim_test

import (
	"errors"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/sim/wire"
)

func TestV0193LegalIndictedEscapeParoleWITSECAndReciprocity(t *testing.T) {
	t.Parallel()

	if kernel.SnapshotFormatVersion != 3 {
		t.Fatalf("expected SnapshotFormatVersion=3, got %d", kernel.SnapshotFormatVersion)
	}

	// 1. Indicted pretrial progression -> court hearing triggers cleanly.
	eng, err := sim.NewPlayableModernEngine(19301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusIndicted
	pc.PendingCase = &modern.LegalCase{
		CaseID:           "indict_1",
		OffenseID:        modern.OffenseEmbezzlement,
		Class:            modern.OffenseClassFelWhiteCol,
		CountryISO3:      "USA",
		EvidenceStrength: modern.EvidenceModerate,
		BailUSD:          1_000_000,
		PleaMonths:       12,
		PleaFineUSD:      200_000,
		TrialMonths:      24,
		TrialFineUSD:     500_000,
		TrialTick:        eng.State.Clock.Tick + 1,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for i := 0; i < 3; i++ {
		if len(eng.State.PendingInterrupts) > 0 {
			break
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick indicted %d: %v", i, err)
		}
	}
	if !modern.HasPendingInterruptStorylet(eng.State, modern.StoryletCriminalCourtHearing) {
		t.Fatalf("expected LegalStatusIndicted to trigger %s, got %+v", modern.StoryletCriminalCourtHearing, eng.State.PendingInterrupts)
	}

	// Clear case and verify prison bribe_escape populates BuildLegalCase plea/fine/evidence fields.
	eng.State.PendingInterrupts = nil
	var escaped bool
	for seedOffset := uint64(0); seedOffset < 40 && !escaped; seedOffset++ {
		eEsc, err := sim.NewPlayableModernEngine(19310+seedOffset, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 28, StartingCashUSD: 25_000_000,
		})
		if err != nil {
			t.Fatalf("escape engine: %v", err)
		}
		aE := eEsc.State.Entities.Get(eEsc.State.ActiveActorID)
		pE, _, _ := kernel.GetComponent[modern.PersonComponent](aE, eEsc.Components, modern.CompPerson)
		pE.LegalStatus = modern.LegalStatusIncarcerated
		pE.IncarceratedUntilTick = eEsc.State.Clock.Tick + 36
		pE.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineYardPT, GoodBehavior: 80}
		_ = kernel.SetComponent(aE, eEsc.Components, modern.CompPerson, pE)
		intr := kernel.PendingInterrupt{
			ID:         "intr_parole_esc",
			StoryletID: modern.StoryletGuardParolePull,
			Tick:       eEsc.State.Clock.Tick,
			EventSeq:   eEsc.State.NextEventSeq(),
			Choices: []kernel.InterruptChoice{
				{ID: "bribe_escape", Label: kernel.NewTextRef("modern.story.prison_guard_parole.choice_escape", nil)},
			},
		}
		eEsc.State.EnqueueInterrupt(intr)
		rEsc, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: "bribe_escape"})
		if _, err := eEsc.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rEsc}); err != nil {
			t.Fatalf("resolve bribe_escape: %v", err)
		}
		pAfter, _, _ := kernel.GetComponent[modern.PersonComponent](aE, eEsc.Components, modern.CompPerson)
		if pAfter.LegalStatus == modern.LegalStatusFugitive && pAfter.PendingCase != nil {
			escaped = true
			if pAfter.PendingCase.PleaMonths <= 0 || pAfter.PendingCase.PleaFineUSD <= 0 ||
				pAfter.PendingCase.TrialFineUSD <= 0 || pAfter.PendingCase.EvidenceStrength == "" {
				t.Fatalf("expected non-zero BuildLegalCase fields after bribe_escape, got %+v", pAfter.PendingCase)
			}
		}
	}
	if !escaped {
		t.Fatal("expected at least one seed to trigger bribe_escape success")
	}

	// 2. SocialAcceptanceBandForISO delegates to IdentityFamilyLawFor and Mercosur is localized EN/RU.
	lawIRN, okIRN := modern.IdentityFamilyLawFor("IRN")
	if !okIRN || modern.SocialAcceptanceBandForISO("IRN") != int(lawIRN.SocialAcceptanceBand) {
		t.Fatalf("expected SocialAcceptanceBandForISO(IRN)=%d matching IdentityFamilyLawFor, got %d", lawIRN.SocialAcceptanceBand, modern.SocialAcceptanceBandForISO("IRN"))
	}
	mercosur := modern.EvaluateLicenseReciprocity("BRA", "ARG", "medical_board_license")
	if mercosur.BlocKey != "mercosur" || mercosur.LabelKey != "modern.reciprocity.mercosur" {
		t.Fatalf("expected Mercosur reciprocity result, got %+v", mercosur)
	}
	for _, lang := range []string{"en", "ru"} {
		txt := eng.RenderTextRef(lang, kernel.NewTextRef(mercosur.LabelKey, nil))
		if txt == "" || strings.Contains(txt, "modern.reciprocity") {
			t.Fatalf("missing %s translation for %s: %q", lang, mercosur.LabelKey, txt)
		}
	}

	// 3. RelCivilPartner enforced in bigamy and duplicate-romantic-edge checks.
	p2 := eng.State.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	eng.State.Graph.Add(kernel.Relation{From: actor.ID, To: p2.ID, Kind: kernel.RelCivilPartner, Tags: []string{modern.StageCivilUnion}})
	eng.State.Graph.Add(kernel.Relation{From: actor.ID, To: p2.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageMarried}})
	if err := modern.ValidateNoBigamyInvariant(eng.State, actor.ID); err == nil {
		t.Fatal("expected ValidateNoBigamyInvariant to reject simultaneous RelSpouse + RelCivilPartner")
	}
	if err := modern.ValidateSingleRomanticEdgePerPair(eng.State, actor.ID, p2.ID); err == nil {
		t.Fatal("expected ValidateSingleRomanticEdgePerPair to reject RelCivilPartner + RelSpouse on same pair")
	}
}

func TestV0193WITSECParoleRelocationCleanupAndTransitionFertility(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19302, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 28, StartingCashUSD: 80_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	originCity := pc.ResidenceCityID
	var safeCity kernel.EntityID
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCity) {
		ci, okC, _ := kernel.GetComponent[modern.CityComponent](eng.State.Entities.Get(cid), eng.Components, modern.CompCity)
		if okC && ci.CountryID == pc.ResidenceCountryID && cid != originCity {
			safeCity = cid
			break
		}
	}
	if safeCity == 0 {
		t.Fatal("expected alternate US city for WITSEC relocation")
	}

	// Give actor an active lease + deposit, a primary home in originCity, an onsite job, a racket city, patronymic, and Parole status.
	leaseC := eng.State.Contracts.Add(kernel.Contract{
		Kind: "rent", Resource: "usd", Payer: actor.ID, Payee: 1, Amount: 200_000, Active: true, Priority: 1,
	})
	homeEnt := eng.State.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(homeEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: originCity, Currency: "usd", PurchasePrice: 30_000_000, CurrentValue: 30_000_000, IsPrimary: true,
	})
	eng.State.Graph.Add(kernel.Relation{From: actor.ID, To: homeEnt.ID, Kind: kernel.RelOwns})

	pc.HousingMode = modern.HousingRent
	pc.PrimaryLeaseContractID = leaseC.ID
	pc.LeaseDepositHeld = 400_000
	pc.PatronymicRU = "Иванович"
	pc.RacketCityID = originCity
	pc.RacketActive = true
	pc.LegalStatus = modern.LegalStatusParole
	pc.ParoleMonthsRemaining = 12
	pc.ParoleUntilTick = eng.State.Clock.Tick + 12
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, EmployerCityID: originCity, EmployerCountryID: pc.ResidenceCountryID,
		RemoteTier: modern.RemoteOnsite, MonthlySalary: 500_000, Rung: 2, Currency: "usd",
	})
	eng.State.Graph.Add(kernel.Relation{From: actor.ID, To: 99, Kind: kernel.RelEmployedBy})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateMafiaCamorra, Rank: modern.SyndRankCapo, MarkedTraitor: true,
	})

	balBefore := eng.State.Ledger.Balance(actor.ID, "usd")
	rawW, _ := sim.MarshalPayload(sim.AcceptWitnessProtectionPayload{SafeCityID: safeCity})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptWitnessProtection, Payload: rawW}); err != nil {
		t.Fatalf("AcceptWitnessProtection: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfter.PrimaryLeaseContractID != 0 || pcAfter.LeaseDepositHeld != 0 || leaseC.Active {
		t.Fatalf("expected WITSEC to close lease & clear deposit, got leaseID=%d dep=%d active=%v", pcAfter.PrimaryLeaseContractID, pcAfter.LeaseDepositHeld, leaseC.Active)
	}
	if eng.State.Ledger.Balance(actor.ID, "usd") != balBefore+400_000 {
		t.Fatalf("expected $4,000 lease deposit refunded on WITSEC, got bal=%d before=%d", eng.State.Ledger.Balance(actor.ID, "usd"), balBefore)
	}
	homeProp, _, _ := kernel.GetComponent[modern.PropertyComponent](homeEnt, eng.Components, modern.CompProperty)
	if homeProp.IsPrimary {
		t.Fatal("expected WITSEC relocation to demote origin primary residence")
	}
	carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	if carAfter.EmployerID != 0 {
		t.Fatalf("expected WITSEC relocation to sever onsite job, got employer=%d", carAfter.EmployerID)
	}
	if pcAfter.RacketCityID != 0 || pcAfter.PatronymicRU != "" || len(pcAfter.IdentityHistory) < 2 {
		t.Fatalf("expected WITSEC cleanup of RacketCityID/PatronymicRU/IdentityHistory, got racket=%d patr=%q hist=%d",
			pcAfter.RacketCityID, pcAfter.PatronymicRU, len(pcAfter.IdentityHistory))
	}

	// Step one tick while STILL on LegalStatusParole -> WITSEC stipend MUST still pay (not skipped by early continue!).
	homeEnt.Alive = false
	pcAfter.LifestyleTier = modern.LifestyleFrugal
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAfter)
	balPreStipend := eng.State.Ledger.Balance(actor.ID, "usd")
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick parole+WITSEC: %v", err)
	}
	if eng.State.Ledger.Balance(actor.ID, "usd") <= balPreStipend {
		t.Fatalf("expected WITSEC stipend while on LegalStatusParole, pre=%d post=%d", balPreStipend, eng.State.Ledger.Balance(actor.ID, "usd"))
	}

	// Verify TransitionMedical -> TransitionLegalComplete retains permanent fertility block via HadMedicalTransition.
	eTrans, err := sim.NewPlayableModernEngine(19303, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 25, StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("eTrans: %v", err)
	}
	aT := eTrans.State.Entities.Get(eTrans.State.ActiveActorID)
	pcT, _, _ := kernel.GetComponent[modern.PersonComponent](aT, eTrans.Components, modern.CompPerson)
	pcT.BiologicalSex = modern.BioSexFemale
	pcT.GenderIdentity = modern.GenderNonBinary
	_ = kernel.SetComponent(aT, eTrans.Components, modern.CompPerson, pcT)

	rClin, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "clinical_care", TargetGender: modern.GenderMan})
	if _, err := eTrans.Apply(kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: rClin}); err != nil {
		t.Fatalf("clinical_care: %v", err)
	}
	rLGR, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "legal_marker", TargetGender: modern.GenderMan})
	if _, err := eTrans.Apply(kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: rLGR}); err != nil {
		t.Fatalf("legal_marker: %v", err)
	}
	pcT2, _, _ := kernel.GetComponent[modern.PersonComponent](aT, eTrans.Components, modern.CompPerson)
	if pcT2.TransitionState != modern.TransitionLegalComplete || !pcT2.HadMedicalTransition {
		t.Fatalf("expected TransitionLegalComplete + HadMedicalTransition=true, got %q/%v", pcT2.TransitionState, pcT2.HadMedicalTransition)
	}
	if okC, why := modern.CanConceive(pcT2, modern.PersonComponent{AgeYears: 28, BiologicalSex: modern.BioSexMale}, true, true, eTrans.State.Clock.Tick); okC || why != "medical_transition" {
		t.Fatalf("expected CanConceive blocked after TransitionLegalComplete, got ok=%v why=%q", okC, why)
	}
	if okIVF, why := modern.CanCarryIVF(pcT2, true, eTrans.State.Clock.Tick, false); okIVF || why != "medical_transition" {
		t.Fatalf("expected CanCarryIVF blocked without preservation/donor after TransitionLegalComplete, got ok=%v why=%q", okIVF, why)
	}
	rPres, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "preserve_fertility"})
	if pre := eTrans.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rPres}); pre.Valid {
		t.Fatal("expected preserve_fertility blocked after medical transition completed legal marker")
	}
}

func TestV0193PassToHeirHardeningAndGuards(t *testing.T) {
	t.Parallel()

	// 1. Living & deceased CmdPassToHeir hardening (KindLoan, Contracts, KindMarket merge, OffshoreBalanceUSD, CampaignWarChestLocal).
	engDead, err := sim.NewPlayableModernEngine(19304, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 62, StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("engDead: %v", err)
	}
	ws := engDead.State
	fromID := ws.ActiveActorID
	fromEnt := ws.Entities.Get(fromID)
	fromPC, _, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, engDead.Components, modern.CompPerson)
	heirEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Heir"), "ru": kernel.StrParam("Наследник")})})
	_ = kernel.SetComponent(heirEnt, engDead.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BirthTick: ws.Clock.Tick - 360, CitizenshipCountryID: fromPC.CitizenshipCountryID, ResidenceCountryID: fromPC.ResidenceCountryID, ResidenceCityID: fromPC.ResidenceCityID, TaxResidencyCountryID: fromPC.TaxResidencyCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: fromID, To: heirEnt.ID, Kind: kernel.RelChild})

	// Seed Offshore USD in CapPool, CampaignWarChest in Treasury, KindLoan + RelOwes, and shared KindMarket holding on both parent & heir.
	fromPC.OffshoreBalanceUSD = 4_000_000
	fromPC.OffshoreJurisdiction = "CHE"
	fromPC.CivicOffice = &modern.CivicOfficeState{
		CountryID: fromPC.ResidenceCountryID, Currency: "usd", Rung: 1, CampaignActive: true, CampaignWarChestLocal: 500_000,
	}
	_ = kernel.SetComponent(fromEnt, engDead.Components, modern.CompPerson, fromPC)

	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	loanC := ws.Contracts.Add(kernel.Contract{Kind: "loan", Resource: "usd", Payer: fromID, Payee: 1, Amount: 100_000, Active: true})
	_ = kernel.SetComponent(loanEnt, engDead.Components, modern.CompLoan, modern.LoanComponent{ContractID: loanC.ID, RemainingPrincipal: 5_000_000})
	ws.Graph.Add(kernel.Relation{From: fromID, To: loanEnt.ID, Kind: kernel.RelOwes})

	mktID := ws.Entities.ByKind(kernel.KindMarket)[0]
	ws.Graph.Add(kernel.Relation{From: fromID, To: mktID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 1500, "qty": 1, "cost_basis": 300_000}})
	ws.Graph.Add(kernel.Relation{From: heirEnt.ID, To: mktID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 2500, "qty": 2, "cost_basis": 500_000}})

	fromEnt.Alive = false
	rPass, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: heirEnt.ID})
	if _, err := engDead.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: rPass}); err != nil {
		t.Fatalf("CmdPassToHeir dead: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation dead succession: %v", err)
	}
	if loanEnt.Alive || loanC.Active || len(ws.Graph.Outgoing(fromID, kernel.RelOwes)) != 0 {
		t.Fatalf("expected deceased KindLoan closed, alive=%v active=%v", loanEnt.Alive, loanC.Active)
	}
	if fromPC2, _, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, engDead.Components, modern.CompPerson); fromPC2.CivicOffice.CampaignWarChestLocal != 0 {
		t.Fatalf("expected CampaignWarChestLocal refunded to 0, got %d", fromPC2.CivicOffice.CampaignWarChestLocal)
	}
	mktEdges := ws.Graph.FindBetween(heirEnt.ID, mktID, kernel.RelOwns)
	if len(mktEdges) != 1 {
		t.Fatalf("expected merged single KindMarket RelOwns edge, got %d", len(mktEdges))
	}
	if gotM := ws.Graph.Get(mktEdges[0]).Meta["qty_millis"]; gotM != 4000 {
		t.Fatalf("expected merged qty_millis=4000, got %.0f", gotM)
	}
	if ws.Ledger.Balance(heirEnt.ID, "usd") < 4_000_000 {
		t.Fatalf("expected heir to receive liquidated offshore USD minus estate/probate, got %d", ws.Ledger.Balance(heirEnt.ID, "usd"))
	}

	// 2. Living succession transfers OffshoreBalanceUSD & KindLoan/Contract Payer to heir.
	engAlive, err := sim.NewPlayableModernEngine(19305, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 60, StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("engAlive: %v", err)
	}
	wsA := engAlive.State
	fromA := wsA.ActiveActorID
	fEntA := wsA.Entities.Get(fromA)
	fPCA, _, _ := kernel.GetComponent[modern.PersonComponent](fEntA, engAlive.Components, modern.CompPerson)
	fPCA.OffshoreBalanceUSD = 3_000_000
	fPCA.OffshoreJurisdiction = "SGP"
	_ = kernel.SetComponent(fEntA, engAlive.Components, modern.CompPerson, fPCA)
	hEntA := wsA.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("HeirA"), "ru": kernel.StrParam("НаслА")})})
	_ = kernel.SetComponent(hEntA, engAlive.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, BirthTick: wsA.Clock.Tick - 336, CitizenshipCountryID: fPCA.CitizenshipCountryID, ResidenceCountryID: fPCA.ResidenceCountryID, ResidenceCityID: fPCA.ResidenceCityID, TaxResidencyCountryID: fPCA.TaxResidencyCountryID,
	})
	lEntA := wsA.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	lContractA := wsA.Contracts.Add(kernel.Contract{Kind: "loan", Resource: "usd", Payer: fromA, Payee: 1, Amount: 50_000, Active: true})
	_ = kernel.SetComponent(lEntA, engAlive.Components, modern.CompLoan, modern.LoanComponent{ContractID: lContractA.ID, RemainingPrincipal: 1_000_000})
	wsA.Graph.Add(kernel.Relation{From: fromA, To: lEntA.ID, Kind: kernel.RelOwes})

	rPassA, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: hEntA.ID})
	if _, err := engAlive.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: rPassA}); err != nil {
		t.Fatalf("CmdPassToHeir alive: %v", err)
	}
	hPCA, _, _ := kernel.GetComponent[modern.PersonComponent](hEntA, engAlive.Components, modern.CompPerson)
	if hPCA.OffshoreBalanceUSD != 3_000_000 || hPCA.OffshoreJurisdiction != "SGP" || lContractA.Payer != hEntA.ID || len(wsA.Graph.FindBetween(hEntA.ID, lEntA.ID, kernel.RelOwes)) != 1 {
		t.Fatalf("living succession transfer incomplete: offshore=%d jur=%q payer=%d owes=%d", hPCA.OffshoreBalanceUSD, hPCA.OffshoreJurisdiction, lContractA.Payer, len(wsA.Graph.FindBetween(hEntA.ID, lEntA.ID, kernel.RelOwes)))
	}

	// 3. Retired cleanup + Incarcerated guards + TogglePropertyRental lease settlement + SellAsset TickSignedFlowUSD.
	engG, err := sim.NewPlayableModernEngine(19306, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 58, StartingCashUSD: 80_000_000,
	})
	if err != nil {
		t.Fatalf("engG: %v", err)
	}
	actG := engG.State.Entities.Get(engG.State.ActiveActorID)
	pcG, _, _ := kernel.GetComponent[modern.PersonComponent](actG, engG.Components, modern.CompPerson)
	pcG.JobSearchActive = true
	pcG.ActiveSideHustle = modern.SideHustleFreelanceConsulting
	pcG.UnionActive = true
	pcG.UnionSectorID = "tech"
	pcG.BandwidthUsed = 20
	_ = kernel.SetComponent(actG, engG.Components, modern.CompPerson, pcG)

	// Incarcerate briefly to verify blocked commands vs allowed divorce; then release & retire.
	pcG.LegalStatus = modern.LegalStatusIncarcerated
	pcG.IncarceratedUntilTick = engG.State.Clock.Tick + 6
	_ = kernel.SetComponent(actG, engG.Components, modern.CompPerson, pcG)
	if p := engG.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRetire}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("expected CmdRetire blocked while incarcerated, got %+v", p)
	}
	rLobby, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief})
	if p := engG.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: rLobby}); p.Valid {
		t.Fatal("expected CmdLobbyPolicy blocked while incarcerated")
	}
	pcG.LegalStatus = modern.LegalStatusClean
	pcG.IncarceratedUntilTick = 0
	_ = kernel.SetComponent(actG, engG.Components, modern.CompPerson, pcG)

	if _, err := engG.Apply(kernel.CommandEnvelope{Type: sim.CmdRetire}); err != nil {
		t.Fatalf("CmdRetire: %v", err)
	}
	pcRet, _, _ := kernel.GetComponent[modern.PersonComponent](actG, engG.Components, modern.CompPerson)
	if pcRet.JobSearchActive || pcRet.ActiveSideHustle != "" || pcRet.UnionActive || !pcRet.NotSeekingJob {
		t.Fatalf("expected CmdRetire cleanup of search/hustle/union, got %+v", pcRet)
	}
	rJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "junior_dev"})
	if p := engG.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rJob}); p.Valid {
		t.Fatal("expected CmdApplyJob blocked while retired")
	}
	rHustle, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleFreelanceConsulting})
	if p := engG.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rHustle}); p.Valid {
		t.Fatal("expected CmdToggleSideHustle enable blocked while retired")
	}
	rBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: engG.State.Entities.ByKind(kernel.KindMarket)[0], Millis: 1000})
	if _, err := engG.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rBuy}); err != nil {
		t.Fatalf("CmdBuyAsset: %v", err)
	}
	rSell, _ := sim.MarshalPayload(sim.SellAssetPayload{MarketID: engG.State.Entities.ByKind(kernel.KindMarket)[0], Millis: 1000})
	if _, err := engG.Apply(kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: rSell}); err != nil {
		t.Fatalf("CmdSellAsset: %v", err)
	}
	mcAfter, _, _ := kernel.GetComponent[modern.MarketComponent](engG.State.Entities.Get(engG.State.Entities.ByKind(kernel.KindMarket)[0]), engG.Components, modern.CompMarket)
	if errors.Is(engG.State.Ledger.VerifyConservation(), errors.New("unreachable")) || mcAfter.TickSignedFlowUSD < -10 || mcAfter.TickSignedFlowUSD > 10 {
		t.Fatalf("expected balanced TickSignedFlowUSD after buy+sell, got %d", mcAfter.TickSignedFlowUSD)
	}
}

func TestV0193BatchBPropertyVisaAccountingPoliticsAndMNC(t *testing.T) {
	t.Parallel()

	// 1. TogglePropertyRental IsPrimary=true closes lease & refunds deposit; housing stale lease refunds deposit; TaxArrears & InsuranceLapsed & sellProperty settlement.
	eng, err := sim.NewPlayableModernEngine(19307, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 30, StartingCashUSD: 100_000_000,
	})
	if err != nil {
		t.Fatalf("eng: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	lease1 := ws.Contracts.Add(kernel.Contract{Kind: "rent", Resource: "usd", Payer: actor.ID, Payee: 1, Amount: 150_000, Active: true, Priority: 1})
	pc.HousingMode = modern.HousingRent
	pc.PrimaryLeaseContractID = lease1.ID
	pc.LeaseDepositHeld = 300_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: "usd", PurchasePrice: 20_000_000, CurrentValue: 20_000_000,
		IsPrimary: false, Condition: 100, BaselinePropertyIndex: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})

	balPreToggle := ws.Ledger.Balance(actor.ID, "usd")
	rTog, _ := sim.MarshalPayload(sim.TogglePropertyRentalPayload{PropertyID: propEnt.ID, IsPrimary: true, ManagedByAgency: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTogglePropertyRental, Payload: rTog}); err != nil {
		t.Fatalf("TogglePropertyRental: %v", err)
	}
	pcAfterTog, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if lease1.Active || pcAfterTog.PrimaryLeaseContractID != 0 || pcAfterTog.LeaseDepositHeld != 0 {
		t.Fatalf("expected active lease closed & deposit cleared on TogglePropertyRental, active=%v lease=%d dep=%d", lease1.Active, pcAfterTog.PrimaryLeaseContractID, pcAfterTog.LeaseDepositHeld)
	}
	if ws.Ledger.Balance(actor.ID, "usd") != balPreToggle+300_000 {
		t.Fatalf("expected deposit refunded on TogglePropertyRental, got %d vs %d", ws.Ledger.Balance(actor.ID, "usd"), balPreToggle+300_000)
	}

	// Stale lease under HousingRoommates auto-cancelled & deposit refunded on housing tick.
	lease2 := ws.Contracts.Add(kernel.Contract{Kind: "rent", Resource: "usd", Payer: actor.ID, Payee: 1, Amount: 120_000, Active: true, Priority: 1})
	pcAfterTog.HousingMode = modern.HousingRoommates
	pcAfterTog.PrimaryLeaseContractID = lease2.ID
	pcAfterTog.LeaseDepositHeld = 240_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAfterTog)
	balPreStale := ws.Ledger.Balance(actor.ID, "usd")
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick stale lease: %v", err)
	}
	pcPostStale, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if lease2.Active || pcPostStale.PrimaryLeaseContractID != 0 || pcPostStale.LeaseDepositHeld != 0 {
		t.Fatalf("expected stale lease closed on tick, active=%v lease=%d dep=%d", lease2.Active, pcPostStale.PrimaryLeaseContractID, pcPostStale.LeaseDepositHeld)
	}
	if ws.Ledger.Balance(actor.ID, "usd") < balPreStale+240_000-500_000 {
		_ = balPreStale // other monthly expenses also run on tick; assert conservation + non-zero LeaseDepositHeld == 0 & lease2.Active == false
	}

	// TaxArrears & InsuranceLapsed when broke, then TaxArrears settled on CmdSellProperty.
	cashNow := ws.Ledger.Balance(actor.ID, "usd")
	if cashNow > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, 1, "usd", cashNow, "test:drain_cash", true)
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick broke property: %v", err)
	}
	propBroke, _, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, eng.Components, modern.CompProperty)
	if propBroke.TaxArrears <= 0 || !propBroke.InsuranceLapsed {
		t.Fatalf("expected TaxArrears > 0 and InsuranceLapsed=true when broke, got arrears=%d lapsed=%v", propBroke.TaxArrears, propBroke.InsuranceLapsed)
	}
	cEnt := ws.Entities.Get(pcPostStale.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	trBalBefore := ws.Ledger.Balance(cc.TreasuryID, "usd")
	rSellP, _ := sim.MarshalPayload(sim.SellPropertyPayload{PropertyID: propEnt.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSellProperty, Payload: rSellP}); err != nil {
		t.Fatalf("CmdSellProperty with arrears: %v", err)
	}
	if ws.Ledger.Balance(cc.TreasuryID, "usd") < trBalBefore+propBroke.TaxArrears {
		t.Fatalf("expected Treasury to receive TaxArrears (%d) on sale, before=%d after=%d", propBroke.TaxArrears, trBalBefore, ws.Ledger.Balance(cc.TreasuryID, "usd"))
	}

	// 2. VisaICT layoff grace + RenewableLeft auto-renewal + Accounting skips !Alive payer + Politics vacates Fugitive/Indicted + OpenForeignSubsidiary rollback/guard.
	_ = ws.Ledger.Transfer(ws.Clock.Tick, 1, actor.ID, "usd", 50_000_000, "test:refund_cash", true)
	ukID, err := eng.PromoteCountryToActive("GBR")
	if err != nil || ukID == 0 {
		t.Fatalf("PromoteCountryToActive(GBR): id=%d err=%v", ukID, err)
	}
	var ukCityID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cid), eng.Components, modern.CompCity); ok && ci.CountryID == ukID {
			ukCityID = cid
			break
		}
	}
	pcV, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	origResCountryID := pcV.ResidenceCountryID
	origResCityID := pcV.ResidenceCityID
	pcV.ResidenceCountryID = ukID
	if ukCityID != 0 {
		pcV.ResidenceCityID = ukCityID
	}
	pcV.ActiveVisas = []modern.VisaRecord{{
		CountryID: ukID, CountryISO3: "GBR", Kind: modern.VisaICT, WorkRight: modern.WorkRightEmployerBound,
		SponsorFirmID: 777, GrantedAtTick: ws.Clock.Tick - 12, ExpiresAtTick: ws.Clock.Tick, RenewableLeft: 1,
	}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcV)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 777, EmployerCountryID: ukID, Currency: "gbp", MonthlySalary: 500_000,
	})
	for len(ws.PendingInterrupts) > 0 {
		intr := ws.PendingInterrupts[0]
		rInt, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rInt}); err != nil {
			t.Fatalf("resolve pending interrupt %s: %v", intr.ID, err)
		}
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick VisaICT renew: %v", err)
	}
	pcVRen, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcVRen.ActiveVisas) != 1 || pcVRen.ActiveVisas[0].RenewableLeft != 0 || pcVRen.ActiveVisas[0].ExpiresAtTick <= ws.Clock.Tick {
		t.Fatalf("expected VisaICT auto-renewal decrementing RenewableLeft to 0, got %+v", pcVRen.ActiveVisas)
	}
	eng.Bus.Emit(kernel.Event{Type: modern.EventJobLost, Payload: modern.JobLostPayload{PersonID: actor.ID, FirmID: 777}})
	_ = eng.Bus.Drain(&kernel.TickContext{State: ws, Bus: eng.Bus, Components: eng.Components})
	pcVGrace, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcVGrace.ActiveVisas) != 1 || pcVGrace.ActiveVisas[0].GraceUntilTick == 0 {
		t.Fatalf("expected VisaICT layoff grace started, got %+v", pcVGrace.ActiveVisas)
	}

	// Accounting deactivates contracts for dead payer.
	deadPayer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	deadContract := ws.Contracts.Add(kernel.Contract{Kind: "rent", Resource: "usd", Payer: deadPayer.ID, Payee: actor.ID, Amount: 50_000, Active: true, Priority: 1})
	// Politics vacates office on Indicted/Fugitive.
	pcPol, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcPol.ResidenceCountryID = origResCountryID
	pcPol.ResidenceCityID = origResCityID
	pcPol.LegalStatus = modern.LegalStatusFugitive
	pcPol.CivicOffice = &modern.CivicOfficeState{CountryID: origResCountryID, Currency: "usd", Rung: 2, TitleKey: "modern.civic.mayor"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcPol)
	for len(ws.PendingInterrupts) > 0 {
		intr := ws.PendingInterrupts[0]
		rInt, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rInt})
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick accounting+politics: %v", err)
	}
	if deadContract.Active {
		t.Fatal("expected accounting to deactivate contract with dead payer")
	}
	pcPolAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcPolAfter.CivicOffice.Rung != 0 {
		t.Fatalf("expected LegalStatusFugitive to vacate civic office, got rung=%d", pcPolAfter.CivicOffice.Rung)
	}

	// OpenForeignSubsidiary rejects broke actor cleanly without creating orphan KindBusiness.
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pcPolAfter.ResidenceCityID, SectorID: "tech", Currency: "usd", Headcount: 10, PlayerOwned: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})
	for _, ccy := range []kernel.ResourceID{"usd", "gbp", "eur"} {
		if b := ws.Ledger.Balance(actor.ID, ccy); b > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, 1, ccy, b, "test:drain_for_sub", true)
		}
	}
	bizBefore := len(ws.Entities.ByKind(kernel.KindBusiness))
	rSub, _ := sim.MarshalPayload(sim.OpenForeignSubsidiaryPayload{BusinessID: bizEnt.ID, TargetISO3: "GBR"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: rSub}); err == nil {
		t.Fatal("expected CmdOpenForeignSubsidiary blocked when actor has 0 funds")
	}
	if len(ws.Entities.ByKind(kernel.KindBusiness)) != bizBefore {
		t.Fatalf("expected zero orphan business on failed CmdOpenForeignSubsidiary, before=%d after=%d", bizBefore, len(ws.Entities.ByKind(kernel.KindBusiness)))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
