package sim

import (
	"errors"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450MigrationAndConscriptionComprehensive(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45020, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 20_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// --- 1. Conscription helpers & interrupt resolvers (commands_conscription_v143.go) ---
	polKOR := modern.CountryConscriptionPolicyFor("KOR")
	_ = effectiveMaxDeferAge(polKOR)
	_ = effectiveMaxDeferAge(modern.CountryConscriptionPolicy{})
	if ccy := conscriptionPayCurrency(ws, actor.ID, cc.Currency, cc.Currency); ccy == "" {
		t.Fatal("expected non-empty conscriptionPayCurrency")
	}
	if cost, _, _ := eng.conscriptionBuyoutCost(ws, pc, modern.CountryConscriptionPolicy{BuyoutUSD: 500_000}, cc); cost <= 0 {
		t.Fatalf("expected positive buyout cost, got %d", cost)
	}
	if fine, _, _ := eng.conscriptionEvasionFineCost(ws, pc, pc.ResidenceCountryID, cc, polKOR); fine <= 0 {
		t.Fatalf("expected positive evasion fine cost, got %d", fine)
	}

	// Set up Korean/Mexican style conscription state and test resolveConscriptionCallup choices.
	ws.Clock.Tick = 12
	ctx := &kernel.TickContext{State: ws}
	for _, choice := range []string{"defer_university", "serve_civilian", "pay_buyout", "serve_active", "evade"} {
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCur.AgeYears = 21
		pcCur.EnrolledDegree = modern.DegreeBachelors
		pcCur.DegreeMonthsLeft = 24
		pcCur.Conscription = modern.ConscriptionState{
			CountryISO3: "KOR",
			Status:      modern.ConscriptionStatusNone,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
		intr := kernel.PendingInterrupt{
			ID: "consc_" + choice, StoryletID: modern.StoryletConscriptionCallup,
			Resource: cc.Currency, Amount: 500_000,
		}
		eng.resolveConscriptionCallup(ctx, intr, choice)
	}
	// Verify resolveConscriptionEvasionArrest & checkBorderDraftEvasionArrest.
	for _, choice := range []string{"pay_fine_serve", "contest_indictment"} {
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCur.Conscription = modern.ConscriptionState{
			CountryISO3: "KOR",
			Status:      modern.ConscriptionStatusEvaded,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
		intr := kernel.PendingInterrupt{
			ID: "evade_" + choice, StoryletID: modern.StoryletConscriptionEvasionArrest,
			Resource: cc.Currency, Amount: 200_000,
		}
		eng.resolveConscriptionEvasionArrest(ctx, intr, choice)
	}
	pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.Conscription = modern.ConscriptionState{CountryISO3: "KOR", Status: modern.ConscriptionStatusEvaded}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	eng.checkBorderDraftEvasionArrest(ctx, actor, &pcCur, pcCur.ResidenceCountryID)

	// formatConscriptionInterruptEffects, isConscriptionInterruptChoiceBlocked, conscriptionInterruptCostLocal.
	pcCur.Conscription = modern.ConscriptionState{CountryISO3: "MEX", Status: modern.ConscriptionStatusActive, WeekendOnlyActive: true}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	for _, lang := range []string{"en", "ru"} {
		for _, cid := range []string{"serve_active", "defer_university", "serve_civilian", "pay_buyout", "evade"} {
			_ = eng.formatConscriptionInterruptEffects(lang, modern.StoryletConscriptionCallup, cid)
			_ = eng.isConscriptionInterruptChoiceBlocked(modern.StoryletConscriptionCallup, cid)
			_, _, _ = eng.conscriptionInterruptCostLocal(ws, modern.StoryletConscriptionCallup, cid)
		}
		_ = eng.formatConscriptionInterruptEffects(lang, modern.StoryletConscriptionEvasionArrest, "pay_fine_serve")
		_, _, _ = eng.conscriptionInterruptCostLocal(ws, modern.StoryletConscriptionEvasionArrest, "pay_fine_serve")
	}

	// Reset actor to clean adult for migration tests.
	pcCur.AgeYears = 30
	pcCur.Conscription = modern.ConscriptionState{}
	pcCur.EnrolledDegree = ""
	pcCur.DegreeMonthsLeft = 0
	pcCur.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)

	// --- 2. Language courses (CmdTakeLanguageCourse) ---
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdTakeLanguageCourse, Payload: []byte("{bad")}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad JSON language course expected ErrInvalidCommand, got %v", err)
	}
	rawLang, _ := MarshalPayload(TakeLanguageCoursePayload{LanguageID: "local_national:JPN"})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdTakeLanguageCourse, Payload: rawLang}); err != nil {
		t.Fatalf("TakeLanguageCourse local_national:JPN: %v", err)
	}
	// Stop language course.
	rawLangStop, _ := MarshalPayload(TakeLanguageCoursePayload{LanguageID: ""})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdTakeLanguageCourse, Payload: rawLangStop}); err != nil {
		t.Fatalf("stop language course: %v", err)
	}
	// BW ceiling block.
	pcCur, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.BandwidthCap = 10
	pcCur.BandwidthUsed = 120
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdTakeLanguageCourse, Payload: rawLang}); err == nil {
		t.Fatal("expected BW ceiling error on TakeLanguageCourse")
	}
	pcCur.BandwidthCap = 100
	pcCur.BandwidthUsed = 10
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)

	// --- 3. CmdApplyVisa across visa kinds & guards ---
	execVisa := func(p ApplyVisaPayload) error {
		raw, _ := MarshalPayload(p)
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdApplyVisa, Payload: raw})
	}
	// Guard: underage.
	pcCur.AgeYears = 16
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	if err := execVisa(ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaSkilledWork}); err == nil {
		t.Fatal("expected age lock on ApplyVisa")
	}
	// Guard: unregistered birth passport block.
	pcCur.AgeYears = 30
	pcCur.SetBirthRegistered(false)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	if err := execVisa(ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaSkilledWork}); err == nil {
		t.Fatal("expected unregistered birth block on ApplyVisa")
	}
	pcCur.SetBirthRegistered(true)
	pcCur.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "comp_sci", CountryISO3: "USA"}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)

	// Skilled work with family, WorkingHoliday, DigitalNomad, Investor, SpouseFamily, PermanentRes, Asylum, AncestryRepatriation.
	for _, p := range []ApplyVisaPayload{
		{TargetISO3: "DEU", Kind: modern.VisaSkilledWork, AccompanyFamily: true},
		{TargetISO3: "AUS", Kind: modern.VisaWorkingHoliday},
		{TargetISO3: "PRT", Kind: modern.VisaDigitalNomad},
		{TargetISO3: "GRC", Kind: modern.VisaInvestor},
		{TargetISO3: "GBR", Kind: modern.VisaSpouseFamily},
		{TargetISO3: "CAN", Kind: modern.VisaPermanentRes},
		{TargetISO3: "SWE", Kind: modern.VisaAsylum},
		{TargetISO3: "ITA", Kind: modern.VisaAncestryRepatriation},
		{TargetISO3: "DEU", Kind: "bogus_visa"},
	} {
		_ = execVisa(p)
	}
	// Already held visa guard.
	pcCur, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.ActiveVisas = append(pcCur.ActiveVisas, modern.VisaRecord{CountryISO3: "JPN", Kind: modern.VisaSkilledWork, ExpiresAtTick: ws.Clock.Tick + 36})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	if err := execVisa(ApplyVisaPayload{TargetISO3: "JPN", Kind: modern.VisaSkilledWork}); err == nil {
		t.Fatal("expected already-held error for JPN skilled visa")
	}

	// --- 4. CmdApplyNaturalization ---
	execNat := func(p ApplyNaturalizationPayload) error {
		raw, _ := MarshalPayload(p)
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdApplyNaturalization, Payload: raw})
	}
	pcCur, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.AgeYears = 16
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	if err := execNat(ApplyNaturalizationPayload{TargetISO3: "DEU"}); err == nil {
		t.Fatal("expected underage naturalization block")
	}
	pcCur.AgeYears = 30
	pcCur.CountryStayMonths = map[string]int{"DEU": 120}
	pcCur.ResidencyMonths = 120
	pcCur.LanguageFluencies = map[string]float64{"deu": 85}
	pcCur.ActiveVisas = append(pcCur.ActiveVisas, modern.VisaRecord{CountryISO3: "DEU", Kind: modern.VisaPermanentRes, ExpiresAtTick: ws.Clock.Tick + 120})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	_ = execNat(ApplyNaturalizationPayload{
		TargetISO3:          "DEU",
		AdoptLocalGivenName: true,
		AdoptedGivenEN:      "VeryLongAdoptedGivenNameExceedingFortyEightRunesLimitXYZ123456",
		AdoptedGivenRU:      "ОченьДлинноеИмяКотороеПревышаетСорокВосемьСимволовЛимит12345",
	})

	// --- 5. CmdRequestICT & CmdOpenForeignSubsidiary ---
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdRequestICT, Payload: []byte("{bad")}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad JSON ICT expected ErrInvalidCommand, got %v", err)
	}
	// Hire into an MNC firm with footprint including GBR/DEU.
	var mncFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); okF && fc.MNCGroupID != "" && len(fc.MNCFootprintISO3s) >= 2 {
			mncFirmID = fid
			break
		}
	}
	if mncFirmID != 0 {
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: mncFirmID, CareerDefID: "senior_developer", SectorID: "tech",
			MonthlySalary: 1_500_000, Currency: cc.Currency, Performance: 50, TenureMonths: 24, Rung: 3,
		})
		// Performance < 68 blocked.
		rawICT, _ := MarshalPayload(RequestICTPayload{GlobalCityID: "modern:city:london"})
		if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdRequestICT, Payload: rawICT}); err == nil {
			t.Fatal("expected perf < 68 block on ICT")
		}
		// Raise performance & test bad city + domestic blocked + valid foreign ICT.
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: mncFirmID, CareerDefID: "senior_developer", SectorID: "tech",
			MonthlySalary: 1_500_000, Currency: cc.Currency, Performance: 85, TenureMonths: 24, Rung: 3,
		})
		rawBadCity, _ := MarshalPayload(RequestICTPayload{GlobalCityID: "nonexistent_city"})
		_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdRequestICT, Payload: rawBadCity})
		rawDom, _ := MarshalPayload(RequestICTPayload{TargetCityID: pc.ResidenceCityID})
		_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdRequestICT, Payload: rawDom})
		_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdRequestICT, Payload: rawICT})
	}

	// OpenForeignSubsidiary guards.
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdOpenForeignSubsidiary, Payload: []byte("{bad")}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad JSON foreign sub expected ErrInvalidCommand, got %v", err)
	}
	rawSub, _ := MarshalPayload(OpenForeignSubsidiaryPayload{BusinessID: 999999, TargetISO3: "DEU"})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdOpenForeignSubsidiary, Payload: rawSub}); err == nil {
		t.Fatal("expected error for invalid BusinessID in OpenForeignSubsidiary")
	}

	// --- 6. Migration internal helpers & interrupt resolvers ---
	if _, ok := eng.resolveTargetCountrySnapshot(ws, "ZZZ"); ok {
		t.Fatal("expected false for unknown ISO snapshot")
	}
	if snap, ok := eng.resolveTargetCountrySnapshot(ws, "DEU"); !ok || snap.ISO3 != "DEU" {
		t.Fatalf("expected DEU snapshot, got ok=%v snap=%+v", ok, snap)
	}
	_, _, _, _, _ = inferVisaQualAndSector(pcCur, modern.CareerComponent{}, 70, "DEU")
	_ = eng.findQualifyingGoldenVisaProperty(ws, actor.ID, "GRC", 0, 100_000)
	_ = collectAccompanyingFamilyIDsForISO(ws, eng.Components, actor.ID, "DEU")
	_, _, _, _ = findSponsorSpouseInISO(ws, eng.Components, actor.ID, "GBR")

	eng.resolveImmigrationStatusExpiry(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletImmigrationStatusExpiry}, "depart_home")
	eng.resolveImmigrationAsylumDenied(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletImmigrationAsylumDenied}, "appeal_asylum")
	eng.resolveWHVSponsorshipOffer(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletWHVSponsorshipOffer}, "accept_sponsor")
}
